// Package retention implements message retention: how long a channel keeps its messages and the job that deletes
// expired ones together with their files.
package retention

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"time"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Channel retention values. Any positive number of days is stored as is, but only the Choices are offered.
const (
	// Inherit means the channel follows the server default.
	Inherit = 0
	// Forever keeps the channel's messages for ever. It only matters when the server default is also "forever";
	// a server default always wins when it is stricter.
	Forever = -1
)

// Choices are the values a channel may be set to.
var Choices = []int{Inherit, Forever, 30, 90, 180, 365}

// ValidChannelDays reports whether d is one of the allowed channel values.
func ValidChannelDays(d int) bool {
	for _, c := range Choices {
		if c == d {
			return true
		}
	}
	return false
}

// Effective returns how many days a channel keeps its messages, where 0 means for ever. The stricter of the server
// default (0 = forever) and the channel's own value wins: a channel can shorten retention but never extend it past
// a server default.
func Effective(serverDays, channelDays int) int {
	ch := channelDays
	if ch <= 0 { // inherit or forever: nothing stricter than the server default
		ch = 0
	}
	switch {
	case serverDays <= 0:
		return ch
	case ch == 0:
		return serverDays
	}
	return min(serverDays, ch)
}

// Purger deletes expired messages and their files. The zero values of the optional fields give sensible defaults.
type Purger struct {
	Store   *store.Store
	Storage interface{ Delete(path string) error }
	// ServerDays returns the server-wide default in days (0 = keep forever); read on every run.
	ServerDays func() int
	// Now is the clock (injectable for tests); defaults to time.Now.
	Now func() time.Time
	// BatchSize bounds how many messages and files one database pass handles; defaults to 500.
	BatchSize int
	// Audit records the one summary entry per run; nil skips it.
	Audit func(action, target string)
	// Notify is told about the messages a purge deleted from one channel, after they are gone. The home server of
	// a channel shared with other servers uses this to pass the deletes on; nil skips it.
	Notify func(channelID string, deleted []*models.Message)
}

// ChannelResult is what one run deleted from one channel.
type ChannelResult struct {
	ChannelID string
	Messages  int
	Files     int
}

// Result is the outcome of a run.
type Result struct {
	Channels []ChannelResult
	Messages int
	Files    int
}

func (p *Purger) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// RunOnce purges every channel once and writes a single summary audit entry when anything was deleted. The summary
// holds counts per channel only: no message content, names or senders.
func (p *Purger) RunOnce(ctx context.Context) (Result, error) {
	var res Result
	server := 0
	if p.ServerDays != nil {
		server = p.ServerDays()
	}
	chans, err := p.Store.ListAllChannels()
	if err != nil {
		return res, fmt.Errorf("retention: list channels: %w", err)
	}
	batch := p.BatchSize
	if batch <= 0 {
		batch = 500
	}
	now := p.now()
	for _, ch := range chans {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		days := Effective(server, ch.RetentionDays)
		if days <= 0 {
			continue
		}
		cutoff := now.AddDate(0, 0, -days)
		cr := ChannelResult{ChannelID: ch.ID}
		if err := p.purgeChannel(ctx, ch, cutoff, batch, &cr); err != nil {
			logger.Warnf("retention: channel %s: %v", ch.ID, err)
		}
		if cr.Messages > 0 || cr.Files > 0 {
			res.Channels = append(res.Channels, cr)
			res.Messages += cr.Messages
			res.Files += cr.Files
		}
	}
	if len(res.Channels) > 0 && p.Audit != nil {
		p.Audit("retention.purge", summary(res))
	}
	return res, nil
}

func (p *Purger) purgeChannel(ctx context.Context, ch *models.Channel, cutoff time.Time, batch int, cr *ChannelResult) error {
	var deleted []*models.Message
	for {
		msgs, err := p.Store.ExpiredMessages(ch.ID, cutoff, batch)
		if err != nil {
			return err
		}
		for _, m := range msgs {
			if err := p.Store.DeleteMessageRecord(ch.ID, m.ID); err != nil {
				return err
			}
			deleted = append(deleted, m)
			cr.Messages++
		}
		if len(msgs) < batch || ctx.Err() != nil {
			break
		}
	}
	// The mirrors of a shared channel keep at most what the home keeps.
	if len(deleted) > 0 && p.Notify != nil {
		p.Notify(ch.ID, deleted)
	}
	// With the messages gone, the files they carried (and any upload that was never sent) are orphans older than the
	// cutoff: remove the blob first, then the record and its index entry.
	for {
		files, err := p.Store.ExpiredFiles(ch.ID, cutoff, batch)
		if err != nil {
			return err
		}
		for _, f := range files {
			if p.Storage != nil && f.StoragePath != "" {
				if err := p.Storage.Delete(f.StoragePath); err != nil && !isNotExist(err) {
					logger.Warnf("retention: could not delete the blob of file %s: %v", f.ID, err)
				}
			}
			if _, err := p.Store.DeleteFileRecord(f.ID); err != nil {
				return err
			}
			cr.Files++
		}
		if len(files) < batch || ctx.Err() != nil {
			return nil
		}
	}
}

// summary renders the audit target: totals, then up to 20 channels as id=messages/files.
func summary(r Result) string {
	sort.Slice(r.Channels, func(i, j int) bool { return r.Channels[i].Messages > r.Channels[j].Messages })
	parts := make([]string, 0, 21)
	for i, c := range r.Channels {
		if i == 20 {
			parts = append(parts, fmt.Sprintf("+%d more", len(r.Channels)-20))
			break
		}
		parts = append(parts, fmt.Sprintf("%s=%d/%d", c.ChannelID, c.Messages, c.Files))
	}
	return fmt.Sprintf("messages=%d files=%d channels=%d [%s]", r.Messages, r.Files, len(r.Channels), strings.Join(parts, " "))
}

// Run purges once now and then every interval (an hour when interval is 0) until ctx is cancelled.
func (p *Purger) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Hour
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if _, err := p.RunOnce(ctx); err != nil && ctx.Err() == nil {
			logger.Warnf("retention: purge failed: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func isNotExist(err error) bool { return os.IsNotExist(err) || errors.Is(err, fs.ErrNotExist) }
