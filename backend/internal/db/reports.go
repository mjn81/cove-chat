package db

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	"cove/backend/internal/db/engine"
	"cove/backend/internal/models"
)

// Reports (see models.Report) are stored under these keys:
//
//	rp:{id}                       the report (JSON)
//	rpo:{id}                      index of the OPEN reports (value "1"), for the admin queue
//	rpc:{channel}:{id}            index of the reports of one chat (any state), for the channel's admins
//	rpd:{reporter}:{kind}:{what}  the open report of that reporter about that message / user (value: report id)
//	rpl:{reporter}                the times of the reporter's recent reports (JSON array of unix ms), for the rate limit
//
// Everything a change touches is written in one transaction, so with several servers on one database two requests
// racing for the duplicate check or the hourly limit cannot both pass. Ids are time-ordered, so scanning an index
// backwards lists the newest first.

const (
	prefixReport        = "rp:"
	prefixReportOpen    = "rpo:"
	prefixReportChannel = "rpc:"
	prefixReportDup     = "rpd:"
	prefixReportRate    = "rpl:"
)

var (
	// ErrReportDuplicate means the reporter already has an open report about the same message or user.
	ErrReportDuplicate = errors.New("db: report already open")
	// ErrReportRateLimited means the reporter filed too many reports in the last hour.
	ErrReportRateLimited = errors.New("db: too many reports")
	// ErrReportClosed means the report was already resolved or dismissed.
	ErrReportClosed = errors.New("db: report already closed")
)

func reportKey(id string) string            { return prefixReport + id }
func reportOpenKey(id string) string        { return prefixReportOpen + id }
func reportChannelKey(ch, id string) string { return prefixReportChannel + ch + ":" + id }
func reportRateKey(user string) string      { return prefixReportRate + user }

// ReportDupKey is the key that stops one reporter from filing the same report twice while it is open. what is the
// message id (kind "message") or the reported user's id (kind "user").
func reportDupKey(reporter, kind, what string) string {
	return prefixReportDup + reporter + ":" + kind + ":" + what
}

func reportTarget(r *models.Report) string {
	if r.Kind == models.ReportKindMessage {
		return r.MessageID
	}
	return r.TargetUserID
}

// CreateReport stores a new open report unless the reporter already has one open about the same thing
// (ErrReportDuplicate) or has filed limit reports within the last window (ErrReportRateLimited).
func (d *DB) CreateReport(r *models.Report, now time.Time, limit int, window time.Duration) error {
	return d.eng.Update(func(txn engine.Txn) error {
		if _, err := txn.Get([]byte(reportDupKey(r.ReporterID, r.Kind, reportTarget(r)))); err == nil {
			return ErrReportDuplicate
		} else if !errors.Is(err, engine.ErrNotFound) {
			return err
		}
		var recent []int64
		switch val, err := txn.Get([]byte(reportRateKey(r.ReporterID))); {
		case err == nil:
			if err := json.Unmarshal(val, &recent); err != nil {
				return err
			}
		case !errors.Is(err, engine.ErrNotFound):
			return err
		}
		cutoff := now.Add(-window).UnixMilli()
		recent = slices.DeleteFunc(recent, func(t int64) bool { return t <= cutoff })
		if len(recent) >= limit {
			return ErrReportRateLimited
		}
		recent = append(recent, now.UnixMilli())
		rate, err := json.Marshal(recent)
		if err != nil {
			return err
		}
		data, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if err := txn.Set([]byte(reportRateKey(r.ReporterID)), rate); err != nil {
			return err
		}
		if err := txn.Set([]byte(reportKey(r.ID)), data); err != nil {
			return err
		}
		if err := txn.Set([]byte(reportOpenKey(r.ID)), []byte("1")); err != nil {
			return err
		}
		if r.ChannelID != "" {
			if err := txn.Set([]byte(reportChannelKey(r.ChannelID, r.ID)), []byte("1")); err != nil {
				return err
			}
		}
		return txn.Set([]byte(reportDupKey(r.ReporterID, r.Kind, reportTarget(r))), []byte(r.ID))
	})
}

// GetReport returns one report, or ErrNotFound.
func (d *DB) GetReport(id string) (*models.Report, error) {
	var r models.Report
	if err := d.get(reportKey(id), &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// CloseReport marks an open report closed in one transaction: fn sets the outcome (status, action, who and when) and
// the evidence text is dropped. A report that is already closed is ErrReportClosed, so two moderators acting at
// once cannot both close it.
func (d *DB) CloseReport(id string, fn func(r *models.Report)) (*models.Report, error) {
	var out *models.Report
	err := d.eng.Update(func(txn engine.Txn) error {
		val, err := txn.Get([]byte(reportKey(id)))
		if errors.Is(err, engine.ErrNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var r models.Report
		if err := json.Unmarshal(val, &r); err != nil {
			return err
		}
		if r.Status != models.ReportStatusOpen {
			return ErrReportClosed
		}
		fn(&r)
		r.Evidence = nil
		data, err := json.Marshal(&r)
		if err != nil {
			return err
		}
		if err := txn.Set([]byte(reportKey(id)), data); err != nil {
			return err
		}
		if err := txn.Delete([]byte(reportOpenKey(id))); err != nil {
			return err
		}
		if err := txn.Delete([]byte(reportDupKey(r.ReporterID, r.Kind, reportTarget(&r)))); err != nil {
			return err
		}
		out = &r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ReportFilter selects reports for a listing. Status is "open", "closed" (resolved or dismissed) or "" for all.
// ChannelID limits the listing to one chat. Before is a report id: only older reports are returned.
type ReportFilter struct {
	Status    string
	ChannelID string
	Before    string
	Limit     int
}

func (f ReportFilter) matches(r *models.Report) bool {
	switch f.Status {
	case "open":
		return r.Status == models.ReportStatusOpen
	case "closed":
		return r.Status != models.ReportStatusOpen
	}
	return true
}

// ListReports returns the reports that match f, newest first.
func (d *DB) ListReports(f ReportFilter) ([]*models.Report, error) {
	if f.Limit <= 0 {
		return nil, nil
	}
	prefix := prefixReport
	switch {
	case f.ChannelID != "":
		prefix = prefixReportChannel + f.ChannelID + ":"
	case f.Status == "open":
		prefix = prefixReportOpen
	}
	// Walk the index backwards in chunks of ids (cheap, keys only), loading the records of one chunk at a time, until
	// enough matching reports were found.
	var out []*models.Report
	cursor := f.Before
	chunk := f.Limit * 3
	for {
		o := engine.ScanOpts{Reverse: true, KeysOnly: true, Limit: chunk + 1}
		if cursor != "" {
			o.From = []byte(prefix + cursor)
		}
		var ids []string
		err := d.eng.Scan([]byte(prefix), o, func(k, _ []byte) error {
			if id := string(k[len(prefix):]); id != cursor {
				ids = append(ids, id)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			r, err := d.GetReport(id)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !f.matches(r) {
				continue
			}
			out = append(out, r)
			if len(out) >= f.Limit {
				return out, nil
			}
		}
		if len(ids) < chunk {
			return out, nil
		}
		cursor = ids[len(ids)-1]
	}
}

// CountOpenReports returns how many open reports exist, optionally only those of one chat.
func (d *DB) CountOpenReports(channelID string) (int, error) {
	n := 0
	if channelID == "" {
		err := d.eng.Scan([]byte(prefixReportOpen), engine.ScanOpts{KeysOnly: true}, func(_, _ []byte) error {
			n++
			return nil
		})
		return n, err
	}
	list, err := d.ListReports(ReportFilter{Status: "open", ChannelID: channelID, Limit: 1 << 20})
	return len(list), err
}
