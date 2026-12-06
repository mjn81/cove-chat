package store

import (
	"errors"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

// Errors of the report store, re-exported for callers.
var (
	ErrReportDuplicate   = db.ErrReportDuplicate
	ErrReportRateLimited = db.ErrReportRateLimited
	ErrReportClosed      = db.ErrReportClosed
)

// ReportWindow is the rolling period models.MaxReportsPerHour applies to.
const ReportWindow = time.Hour

// CreateReport stores a new open report, assigning its id, state and time. It fails with ErrReportDuplicate when the
// reporter already has an open report about the same message or user, and with ErrReportRateLimited past the hourly
// limit.
func (s *Store) CreateReport(r *models.Report) error {
	now := time.Now().UTC()
	r.ID = NewMessageID()
	r.Status = models.ReportStatusOpen
	r.CreatedAt = now
	return s.db.CreateReport(r, now, models.MaxReportsPerHour, ReportWindow)
}

// GetReport returns one report.
func (s *Store) GetReport(id string) (*models.Report, error) { return s.db.GetReport(id) }

// CloseReport closes an open report with the given outcome (status, action, who and when) and removes the text the
// reporter attached. ErrReportClosed when someone else closed it first.
func (s *Store) CloseReport(id, status, action, byUserID string) (*models.Report, error) {
	return s.db.CloseReport(id, func(r *models.Report) {
		r.Status, r.Action, r.ResolvedBy, r.ResolvedAt = status, action, byUserID, time.Now().UTC()
	})
}

// ListReports lists reports, newest first (see db.ReportFilter).
func (s *Store) ListReports(f db.ReportFilter) ([]*models.Report, error) { return s.db.ListReports(f) }

// CountOpenReports counts the open reports, of one chat or (channelID "") of the whole server.
func (s *Store) CountOpenReports(channelID string) (int, error) { return s.db.CountOpenReports(channelID) }

// IsReportNotFound reports whether err means the report does not exist.
func IsReportNotFound(err error) bool { return errors.Is(err, db.ErrNotFound) }

// channelModeratorIDs returns the active owners and admins of a group channel: the people who handle the reports
// filed in it. A direct chat and Saved Messages have none (only the server's admins handle those), and neither does a
// chat that is only a mirror of another server's channel.
func (s *Store) channelModeratorIDs(channelID string) ([]string, error) {
	if channelID == "" {
		return nil, nil
	}
	ch, err := s.db.GetChannel(channelID)
	if errors.Is(err, db.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	members, err := s.db.ListChannelMembers(channelID)
	if err != nil {
		return nil, err
	}
	if ch.IsSaved() || ch.IsDM(len(members)) || ch.IsFedMirror() {
		return nil, nil
	}
	var out []string
	for _, m := range members {
		if m.Status == models.StatusActive && m.Role >= models.RoleAdmin {
			out = append(out, m.UserID)
		}
	}
	return out, nil
}

// ReportModerators returns the ids of everyone who may see and handle r: the server's owner and admins, and the
// owners and admins of its channel, except the reported person (nobody judges a complaint about themselves, unless
// they are a server admin: the server's admins see every report).
func (s *Store) ReportModerators(r *models.Report) ([]string, error) {
	admins, err := s.ListAdmins()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, a := range admins {
		if !seen[a.ID] {
			seen[a.ID] = true
			out = append(out, a.ID)
		}
	}
	chIDs, err := s.channelModeratorIDs(r.ChannelID)
	if err != nil {
		return nil, err
	}
	for _, id := range chIDs {
		if id != r.TargetUserID && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

// CanModerateReport reports whether the user may see and handle r.
func (s *Store) CanModerateReport(userID string, r *models.Report) (bool, error) {
	u, err := s.db.GetUser(userID)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if models.IsServerAdmin(u.ServerRole) {
		return true, nil
	}
	if userID == r.TargetUserID {
		return false, nil
	}
	return s.CanModerateChannel(userID, r.ChannelID)
}

// CanModerateChannel reports whether the user is an active owner or admin of a group channel, so may handle the
// reports filed in it.
func (s *Store) CanModerateChannel(userID, channelID string) (bool, error) {
	ids, err := s.channelModeratorIDs(channelID)
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		if id == userID {
			return true, nil
		}
	}
	return false, nil
}
