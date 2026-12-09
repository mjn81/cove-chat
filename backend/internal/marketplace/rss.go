package marketplace

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

const (
	maxFeedBytes    = 2 << 20
	defaultInterval = 60 // minutes
	minInterval     = 5
	defaultItems    = 3
	maxItemsPerPoll = 5
	maxSeen         = 300
)

type feedItem struct {
	ID, Title, Link, Summary string
}

// feedDoc reads both RSS 2.0 and Atom.
type feedDoc struct {
	Items []struct {
		Title string `xml:"title"`
		Link  string `xml:"link"`
		GUID  string `xml:"guid"`
		Desc  string `xml:"description"`
	} `xml:"channel>item"`
	Entries []struct {
		Title string `xml:"title"`
		ID    string `xml:"id"`
		Links []struct {
			Href string `xml:"href,attr"`
			Rel  string `xml:"rel,attr"`
		} `xml:"link"`
		Summary string `xml:"summary"`
		Content string `xml:"content"`
	} `xml:"entry"`
}

var (
	tagRe   = regexp.MustCompile(`<[^>]*>`)
	spaceRe = regexp.MustCompile(`\s+`)
)

func plain(s string) string {
	s = html.UnescapeString(tagRe.ReplaceAllString(s, " "))
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

func safeLink(s string) string {
	s = strings.TrimSpace(s)
	if u, err := url.Parse(s); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return s
	}
	return ""
}

// parseFeed returns the items of an RSS or Atom document, newest first as the feed lists them.
func parseFeed(r io.Reader) ([]feedItem, error) {
	dec := xml.NewDecoder(io.LimitReader(r, maxFeedBytes))
	dec.Strict = false
	var doc feedDoc
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	var out []feedItem
	for _, it := range doc.Items {
		f := feedItem{Title: plain(it.Title), Link: safeLink(it.Link), Summary: truncateRunes(plain(it.Desc), 200)}
		f.ID = strings.TrimSpace(it.GUID)
		if f.ID == "" {
			f.ID = f.Link
		}
		if f.ID == "" {
			f.ID = f.Title
		}
		out = append(out, f)
	}
	for _, en := range doc.Entries {
		f := feedItem{Title: plain(en.Title), ID: strings.TrimSpace(en.ID)}
		for _, l := range en.Links {
			if l.Rel == "" || l.Rel == "alternate" {
				f.Link = safeLink(l.Href)
				break
			}
		}
		sum := en.Summary
		if sum == "" {
			sum = en.Content
		}
		f.Summary = truncateRunes(plain(sum), 200)
		if f.ID == "" {
			f.ID = f.Link
		}
		if f.ID == "" {
			f.ID = f.Title
		}
		out = append(out, f)
	}
	return out, nil
}

func (e *Engine) fetchFeed(ctx context.Context, feedURL string) ([]feedItem, error) {
	if e.Client == nil {
		return nil, errors.New("no HTTP client")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Cove-Marketplace-RSS/1")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml;q=0.9, */*;q=0.5")
	resp, err := e.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed answered %d", resp.StatusCode)
	}
	return parseFeed(resp.Body)
}

// runRSS polls the feed when its interval has passed and posts the items it has not posted before: the newest few the
// first time, then at most maxItems per poll (the rest are marked as seen so a long feed never floods a chat).
func (e *Engine) runRSS(ctx context.Context, in *models.MarketplaceInstall, def *Definition, now time.Time) {
	feedURL, _ := in.Config["feed_url"].(string)
	if feedURL == "" {
		return
	}
	interval := defaultInterval
	if v, ok := in.Config["interval_minutes"].(float64); ok {
		interval = int(v)
	}
	interval = max(interval, minInterval)
	if !in.State.LastPoll.IsZero() && now.Sub(in.State.LastPoll) < time.Duration(interval)*time.Minute {
		return
	}
	targets := e.targets(in)
	if len(targets) == 0 {
		return
	}
	// Record the attempt first, so a feed that is down is not hammered every pass.
	cur, err := e.Store.GetMarketplaceInstall(in.BotID)
	if err != nil || (!cur.State.LastPoll.IsZero() && now.Sub(cur.State.LastPoll) < time.Duration(interval)*time.Minute) {
		return
	}
	cur.State.LastPoll = now
	if err := e.Store.SaveMarketplaceInstall(cur); err != nil {
		return
	}
	items, err := e.fetchFeed(ctx, feedURL)
	if err != nil {
		logger.Warnf("marketplace: feed of bot %s could not be read: %v", in.BotID, err)
		return
	}
	limit := defaultItems
	if v, ok := in.Config["max_items"].(float64); ok {
		limit = int(v)
	}
	limit = min(max(limit, 1), maxItemsPerPoll)

	seen := map[string]bool{}
	for _, id := range cur.State.Seen {
		seen[id] = true
	}
	var fresh []feedItem
	for _, it := range items {
		if !seen[it.ID] {
			fresh = append(fresh, it)
		}
	}
	first := len(cur.State.Seen) == 0
	var post []feedItem
	if first {
		post = fresh[:min(limit, len(fresh))] // the feed's newest
	} else {
		for i := len(fresh) - 1; i >= 0 && len(post) < limit; i-- { // the oldest new ones, in order
			post = append(post, fresh[i])
		}
	}
	for _, it := range items {
		if !seen[it.ID] {
			cur.State.Seen = append(cur.State.Seen, it.ID)
			seen[it.ID] = true
		}
	}
	if len(cur.State.Seen) > maxSeen {
		cur.State.Seen = cur.State.Seen[len(cur.State.Seen)-maxSeen:]
	}
	if err := e.Store.SaveMarketplaceInstall(cur); err != nil {
		return
	}
	if first {
		for i, j := 0, len(post)-1; i < j; i, j = i+1, j-1 { // oldest of the newest first
			post[i], post[j] = post[j], post[i]
		}
	}
	for _, it := range post {
		for _, ch := range targets {
			c := Context{Title: it.Title, Link: it.Link, Summary: it.Summary, Channel: e.channelName(ch), Config: in.Config}
			e.say(in.BotID, ch, Expand(def.Template, c, e.rnd), "")
		}
	}
}
