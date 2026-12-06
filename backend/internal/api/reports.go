package api

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"cove/backend/internal/apistd"
	"cove/backend/internal/auth"
	"cove/backend/internal/db"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Reports: any member can report a message or a user. Message bodies are end-to-end encrypted, so the reporter's
// client may attach the text it decrypted (the reported message and a few around it) when the reporter chose to; it is
// stored only with the report and removed when the report is closed. Server admins see every report, the owners and
// admins of a group channel see the reports filed in it. Reports never leave this server, also for a channel shared
// with other servers. A report can be dismissed, resolved, or resolved by deleting the message or warning the person;
// removing someone from the channel uses the existing member endpoint. Moderators' open queues update live through the
// `report_update` event.

// reportHub is what the WebSocket hub offers the report endpoints. Optional, like scheduledHub.
type reportHub interface {
	// PublishToReportModerators sends a `report_update` event with payload to everyone who may handle r.
	PublishToReportModerators(r *models.Report, payload any)
}

// reportBodyLimit leaves room for the attached text: up to 6 messages of MaxReportTextRunes runes of 4 bytes.
const reportBodyLimit = 256 << 10

// ReportLineRequest is one decrypted message the reporter chose to share.
type ReportLineRequest struct {
	MessageID string    `json:"message_id,omitempty"`
	SenderID  string    `json:"sender_id,omitempty"`
	SentAt    time.Time `json:"sent_at,omitzero"`
	Text      string    `json:"text"`
}

// ReportEvidenceRequest is the text the reporter explicitly chose to share with the moderators.
type ReportEvidenceRequest struct {
	Message *ReportLineRequest  `json:"message,omitempty"`
	Context []ReportLineRequest `json:"context,omitempty"`
}

// CreateReportRequest files a report. `kind` is `message` (needs `channel_id` and `message_id`) or `user` (needs
// `user_id`; `channel_id` is optional and, when both people are active members of it, lets that channel's admins see
// the report too).
type CreateReportRequest struct {
	Kind      string `json:"kind"`
	ChannelID string `json:"channel_id,omitempty"`
	MessageID string `json:"message_id,omitempty"`
	UserID    string `json:"user_id,omitempty"`
	// Reason is spam, harassment, illegal or other.
	Reason string `json:"reason"`
	// Note is optional, up to 500 characters.
	Note string `json:"note,omitempty"`
	// Evidence is the decrypted text the reporter chose to share (message reports only). Absent when they did not.
	Evidence *ReportEvidenceRequest `json:"evidence,omitempty"`
}

// ReportPerson is a user named in a report.
type ReportPerson struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// ReportResponse is a report as the moderators see it.
type ReportResponse struct {
	ID          string                 `json:"id"`
	Kind        string                 `json:"kind"`
	Reporter    ReportPerson           `json:"reporter"`
	Target      ReportPerson           `json:"target"`
	ChannelID   string                 `json:"channel_id,omitempty"`
	ChannelName string                 `json:"channel_name,omitempty"`
	MessageID   string                 `json:"message_id,omitempty"`
	Reason      string                 `json:"reason"`
	Note        string                 `json:"note,omitempty"`
	Evidence    *models.ReportEvidence `json:"evidence,omitempty"`
	Status      string                 `json:"status"`
	Action      string                 `json:"action,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	ResolvedBy  *ReportPerson          `json:"resolved_by,omitempty"`
	ResolvedAt  *time.Time             `json:"resolved_at,omitempty"`
}

// ReportListResponse is a page of reports, newest first.
type ReportListResponse struct {
	Items []ReportResponse `json:"items"`
	// NextCursor is set when there are more; pass it as `cursor`.
	NextCursor string `json:"next_cursor,omitempty"`
	// OpenCount is how many open reports the queue has in all.
	OpenCount int `json:"open_count"`
}

// CreateReportResponse answers a filed report.
type CreateReportResponse struct {
	Status string `json:"status"`
	ID     string `json:"id"`
}

// ReportActionRequest closes a report. `action` is dismiss, resolve, delete_message (message reports: removes the
// reported message for everyone) or warn (the Cove account sends the reported person a warning, with `note` added).
type ReportActionRequest struct {
	Action string `json:"action"`
	Note   string `json:"note,omitempty"`
}

// Actions of a report.
const (
	reportActDismiss       = "dismiss"
	reportActResolve       = "resolve"
	reportActDeleteMessage = "delete_message"
	reportActWarn          = "warn"
)

// person describes a user for a report; a user that no longer exists keeps its id.
func (h *Handler) reportPerson(id string, names map[string]string) ReportPerson {
	if id == "" {
		return ReportPerson{}
	}
	if n, ok := names[id]; ok {
		return ReportPerson{ID: id, Username: n}
	}
	name := ""
	if u, err := h.Store.GetUser(id); err == nil {
		name = u.Username
		if u.IsSystem {
			name = h.systemDisplayName()
		}
	}
	names[id] = name
	return ReportPerson{ID: id, Username: name}
}

func (h *Handler) toReportResponse(r *models.Report, names map[string]string) ReportResponse {
	out := ReportResponse{
		ID: r.ID, Kind: r.Kind, Reporter: h.reportPerson(r.ReporterID, names), Target: h.reportPerson(r.TargetUserID, names),
		ChannelID: r.ChannelID, MessageID: r.MessageID, Reason: r.Reason, Note: r.Note, Evidence: r.Evidence,
		Status: r.Status, Action: r.Action, CreatedAt: r.CreatedAt,
	}
	if r.ChannelID != "" {
		if ch, err := h.Store.GetChannel(r.ChannelID); err == nil {
			out.ChannelName = ch.Name
		}
	}
	if r.ResolvedBy != "" {
		p := h.reportPerson(r.ResolvedBy, names)
		out.ResolvedBy = &p
		t := r.ResolvedAt
		out.ResolvedAt = &t
	}
	return out
}

// publishReport announces a change of a report to the moderators who can see it.
func (h *Handler) publishReport(action string, r *models.Report) {
	if rh, ok := h.Hub.(reportHub); ok {
		resp := h.toReportResponse(r, map[string]string{})
		rh.PublishToReportModerators(r, map[string]any{"action": action, "report": resp})
	}
}

func reportInvalid(w http.ResponseWriter) {
	writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.report_invalid")
}

// cleanReportLine validates one shared line; ok is false when it is out of bounds.
func cleanReportLine(l ReportLineRequest) (models.ReportLine, bool) {
	text := strings.TrimSpace(l.Text)
	if text == "" || utf8.RuneCountInString(text) > models.MaxReportTextRunes || len(l.MessageID) > 64 || len(l.SenderID) > 64 {
		return models.ReportLine{}, false
	}
	return models.ReportLine{MessageID: l.MessageID, SenderID: l.SenderID, SentAt: l.SentAt.UTC(), Text: text}, true
}

// cleanEvidence validates the attached text; ok is false when it is out of bounds. nil in, nil out.
func cleanEvidence(e *ReportEvidenceRequest) (*models.ReportEvidence, bool) {
	if e == nil || (e.Message == nil && len(e.Context) == 0) {
		return nil, true
	}
	if len(e.Context) > models.MaxReportContext {
		return nil, false
	}
	out := &models.ReportEvidence{}
	if e.Message != nil {
		line, ok := cleanReportLine(*e.Message)
		if !ok {
			return nil, false
		}
		out.Message = &line
	}
	for _, c := range e.Context {
		line, ok := cleanReportLine(c)
		if !ok {
			return nil, false
		}
		out.Context = append(out.Context, line)
	}
	return out, true
}

// CreateReport godoc
//
//	@Summary     Report a message or a user
//	@Description Files a report for the moderators. `kind` is `message` (with `channel_id` and `message_id`; the caller must be an
//	@Description active member and the message must be in that chat) or `user` (with `user_id`, and optionally the `channel_id`
//	@Description the profile was opened from). `reason` is `spam`, `harassment`, `illegal` or `other`; `note` is optional (500
//	@Description characters). Message bodies are end-to-end encrypted, so the server cannot read the reported message: the client
//	@Description may attach the text it decrypted in `evidence` (the message and up to 5 around it), but only when the reporter
//	@Description chose to share it. It is stored only with the report, shown only to the moderators and deleted when the report is
//	@Description closed; the server cannot check that it is genuine. Server admins see every report; the owners and admins of a
//	@Description group channel see the reports filed in it. A report stays on this server, also for a channel shared with other
//	@Description servers. Errors: 400 `validation_failed` (bad input, or reporting yourself), 409 `report_duplicate` (you already
//	@Description have an open report about it), 429 `report_rate_limited` (20 reports per hour).
//	@Description **Access:** Authenticated (message reports: Channel Member).
//	@Tags        reports
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body CreateReportRequest true "Report"
//	@Success     201 {object} CreateReportResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/reports [post]
func (h *Handler) CreateReport(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	var req CreateReportRequest
	if !decodeJSONLimit(w, r, &req, reportBodyLimit, "apiErrors.invalid_json") {
		return
	}
	note := strings.TrimSpace(req.Note)
	if !models.ValidReportReason(req.Reason) || utf8.RuneCountInString(note) > models.MaxReportNoteRunes {
		reportInvalid(w)
		return
	}
	evidence, ok := cleanEvidence(req.Evidence)
	if !ok {
		reportInvalid(w)
		return
	}
	rep := &models.Report{Kind: req.Kind, ReporterID: session.UserID, Reason: req.Reason, Note: note}
	switch req.Kind {
	case models.ReportKindMessage:
		if req.ChannelID == "" || req.MessageID == "" {
			reportInvalid(w)
			return
		}
		uc, err := h.Store.GetUserChannel(session.UserID, req.ChannelID)
		if err != nil || uc.Status != models.StatusActive {
			writeError(w, http.StatusNotFound, "apiErrors.channel_not_found")
			return
		}
		msg, err := h.Store.GetMessage(req.ChannelID, req.MessageID)
		if err != nil || msg.ChannelID != req.ChannelID {
			writeError(w, http.StatusNotFound, "apiErrors.message_not_found")
			return
		}
		rep.ChannelID, rep.MessageID, rep.TargetUserID = req.ChannelID, req.MessageID, msg.SenderID
		rep.Evidence = evidence
		if rep.Evidence != nil && rep.Evidence.Message != nil {
			// What the report is about is fixed by the server; the client only supplies the text.
			rep.Evidence.Message.MessageID, rep.Evidence.Message.SenderID, rep.Evidence.Message.SentAt = msg.ID, msg.SenderID, msg.SentAt.UTC()
		}
	case models.ReportKindUser:
		if req.UserID == "" || req.UserID == models.SystemUserID {
			reportInvalid(w)
			return
		}
		if _, err := h.Store.GetUser(req.UserID); err != nil {
			if errors.Is(err, db.ErrNotFound) {
				writeError(w, http.StatusNotFound, "apiErrors.user_not_found")
			} else {
				writeInternal(w, "report: load user", err, "apiErrors.report_failed")
			}
			return
		}
		rep.TargetUserID = req.UserID
		if req.ChannelID != "" {
			ucA, errA := h.Store.GetUserChannel(session.UserID, req.ChannelID)
			ucB, errB := h.Store.GetUserChannel(req.UserID, req.ChannelID)
			if errA == nil && errB == nil && ucA.Status == models.StatusActive && ucB.Status == models.StatusActive {
				rep.ChannelID = req.ChannelID
			}
		}
	default:
		reportInvalid(w)
		return
	}
	if rep.TargetUserID == session.UserID {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.report_self")
		return
	}
	if rep.TargetUserID == models.SystemUserID {
		reportInvalid(w)
		return
	}
	switch err := h.Store.CreateReport(rep); {
	case errors.Is(err, store.ErrReportDuplicate):
		writeErrorCode(w, http.StatusConflict, apistd.CodeReportDuplicate, "apiErrors.report_duplicate")
		return
	case errors.Is(err, store.ErrReportRateLimited):
		w.Header().Set("Retry-After", "60")
		writeErrorCode(w, http.StatusTooManyRequests, apistd.CodeReportRateLimited, "apiErrors.report_rate_limited")
		return
	case err != nil:
		writeInternal(w, "create report", err, "apiErrors.report_failed")
		return
	}
	h.publishReport("created", rep)
	writeJSON(w, http.StatusCreated, CreateReportResponse{Status: "success", ID: rep.ID})
}

// reportQuery reads status, cursor and limit from the query; it answers a bad request itself.
func reportQuery(w http.ResponseWriter, r *http.Request) (f db.ReportFilter, ok bool) {
	q := r.URL.Query()
	switch s := q.Get("status"); s {
	case "", "open", "closed":
		f.Status = s
	default:
		writeError(w, http.StatusBadRequest, "apiErrors.report_invalid")
		return f, false
	}
	limit, err := apistd.ParsePageLimit(q.Get("limit"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return f, false
	}
	f.Limit = limit
	if c := q.Get("cursor"); c != "" {
		id, err := apistd.DecodeCursor("report", c)
		if err != nil {
			writeBadCursor(w, err)
			return f, false
		}
		f.Before = id
	}
	return f, true
}

func (h *Handler) writeReportPage(w http.ResponseWriter, f db.ReportFilter) {
	// One more than the page, to know whether there is a next one.
	f.Limit++
	list, err := h.Store.ListReports(f)
	if err != nil {
		writeInternal(w, "list reports", err, "apiErrors.report_failed")
		return
	}
	next := ""
	if len(list) == f.Limit {
		list = list[:f.Limit-1]
		next = apistd.EncodeCursor("report", list[len(list)-1].ID)
	}
	open, err := h.Store.CountOpenReports(f.ChannelID)
	if err != nil {
		writeInternal(w, "count reports", err, "apiErrors.report_failed")
		return
	}
	names := map[string]string{}
	items := make([]ReportResponse, 0, len(list))
	for _, rep := range list {
		items = append(items, h.toReportResponse(rep, names))
	}
	writeJSON(w, http.StatusOK, ReportListResponse{Items: items, NextCursor: next, OpenCount: open})
}

// AdminListReports godoc
//
//	@Summary     List all reports
//	@Description The moderation queue of the whole server, newest first, paged (`{items, next_cursor, open_count}`). `status` is
//	@Description `open`, `closed` (resolved or dismissed) or empty for all. Open reports carry the text the reporter chose to share;
//	@Description it is removed when a report is closed.
//	@Description **Access:** Server Admin.
//	@Tags        reports
//	@Produce     json
//	@Security    BearerAuth
//	@Param       status query string false "open, closed or empty"
//	@Param       limit  query int    false "Page size"
//	@Param       cursor query string false "Cursor from a previous page"
//	@Success     200 {object} ReportListResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/admin/reports [get]
func (h *Handler) AdminListReports(w http.ResponseWriter, r *http.Request) {
	f, ok := reportQuery(w, r)
	if !ok {
		return
	}
	h.writeReportPage(w, f)
}

// ListChannelReports godoc
//
//	@Summary     List the reports of a channel
//	@Description The reports filed in a group channel (about its messages, or about a member from their profile in it), newest
//	@Description first, paged like the server queue. A report about the caller themselves is not listed. Direct chats have no
//	@Description channel queue: only server admins see those reports.
//	@Description **Access:** Channel Admin (owner or admin of a group channel).
//	@Tags        reports
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id     path  string true  "Channel ID"
//	@Param       status query string false "open, closed or empty"
//	@Param       limit  query int    false "Page size"
//	@Param       cursor query string false "Cursor from a previous page"
//	@Success     200 {object} ReportListResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/reports [get]
func (h *Handler) ListChannelReports(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	ok, err := h.Store.CanModerateChannel(session.UserID, ch.ID)
	if err != nil {
		writeInternal(w, "reports of "+ch.ID, err, "apiErrors.report_failed")
		return
	}
	if !ok {
		writeError(w, http.StatusForbidden, "apiErrors.insufficient_permissions")
		return
	}
	f, qok := reportQuery(w, r)
	if !qok {
		return
	}
	f.ChannelID = ch.ID
	// The page is filtered below, so ask for the whole channel and cut afterwards.
	list, lerr := h.Store.ListReports(db.ReportFilter{Status: f.Status, ChannelID: ch.ID, Before: f.Before, Limit: 1 << 20})
	if lerr != nil {
		writeInternal(w, "list reports of "+ch.ID, lerr, "apiErrors.report_failed")
		return
	}
	visible := list[:0]
	for _, rep := range list {
		if rep.TargetUserID != session.UserID {
			visible = append(visible, rep)
		}
	}
	next := ""
	if len(visible) > f.Limit {
		visible = visible[:f.Limit]
		next = apistd.EncodeCursor("report", visible[len(visible)-1].ID)
	}
	open := 0
	if all, err := h.Store.ListReports(db.ReportFilter{Status: "open", ChannelID: ch.ID, Limit: 1 << 20}); err == nil {
		for _, rep := range all {
			if rep.TargetUserID != session.UserID {
				open++
			}
		}
	}
	names := map[string]string{}
	items := make([]ReportResponse, 0, len(visible))
	for _, rep := range visible {
		items = append(items, h.toReportResponse(rep, names))
	}
	writeJSON(w, http.StatusOK, ReportListResponse{Items: items, NextCursor: next, OpenCount: open})
}

// reportWarning is the text of the warning the Cove account sends.
func reportWarning(rep *models.Report, note string) string {
	what := "your account"
	if rep.Kind == models.ReportKindMessage {
		what = "one of your messages"
	}
	text := "A moderator reviewed a report about " + what + " (reason: " + rep.Reason + ") and is warning you: please follow the rules of this server."
	if note = strings.TrimSpace(note); note != "" {
		text += "\n\n" + note
	}
	return text
}

// CloseReport godoc
//
//	@Summary     Handle a report
//	@Description Closes an open report. `action` is `dismiss` (nothing to do), `resolve` (handled elsewhere, for example by
//	@Description removing the member through `DELETE /api/channels/{id}/members/{uid}`), `delete_message` (removes the reported
//	@Description message for everyone, message reports only) or `warn` (the Cove account sends the reported person a warning
//	@Description with `note` added; not for bots, system or other servers' users). The report records who closed it and when, the
//	@Description text the reporter attached is deleted, and the action is written to the audit log. A report that someone already
//	@Description closed answers 409 `report_closed`; one the caller cannot see, 404.
//	@Description **Access:** Server Admin, or owner/admin of the report's group channel.
//	@Tags        reports
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       rid  path string              true "Report ID"
//	@Param       body body ReportActionRequest true "Action"
//	@Success     200 {object} ReportResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/reports/{rid}/close [post]
func (h *Handler) CloseReport(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	var req ReportActionRequest
	if !decodeJSON(w, r, &req, "apiErrors.invalid_json") {
		return
	}
	rep, err := h.Store.GetReport(r.PathValue("rid"))
	if err != nil {
		if store.IsReportNotFound(err) {
			writeError(w, http.StatusNotFound, "apiErrors.report_not_found")
		} else {
			writeInternal(w, "close report: load", err, "apiErrors.report_failed")
		}
		return
	}
	// A report the caller may not see does not exist for them.
	if ok, err := h.Store.CanModerateReport(session.UserID, rep); err != nil {
		writeInternal(w, "close report: permission", err, "apiErrors.report_failed")
		return
	} else if !ok {
		writeError(w, http.StatusNotFound, "apiErrors.report_not_found")
		return
	}
	if rep.Status != models.ReportStatusOpen {
		writeErrorCode(w, http.StatusConflict, apistd.CodeReportClosed, "apiErrors.report_closed")
		return
	}
	note := strings.TrimSpace(req.Note)
	if utf8.RuneCountInString(note) > 300 {
		reportInvalid(w)
		return
	}
	status, action := models.ReportStatusResolved, "resolved"
	switch req.Action {
	case reportActDismiss:
		status, action = models.ReportStatusDismissed, "dismissed"
	case reportActResolve:
	case reportActDeleteMessage:
		if rep.Kind != models.ReportKindMessage {
			reportInvalid(w)
			return
		}
		action = "message_deleted"
		h.moderatorDeleteMessage(rep, session.UserID)
	case reportActWarn:
		target, terr := h.Store.GetUser(rep.TargetUserID)
		if terr != nil || target.IsBot() || target.IsSystem || target.IsRemote() {
			reportInvalid(w)
			return
		}
		if msg, ch, created, perr := h.Store.PostSystemMessage(target.ID, reportWarning(rep, note), h.KEK); perr != nil {
			writeInternal(w, "report warn", perr, "apiErrors.report_failed")
			return
		} else if h.Hub != nil {
			if created {
				h.Hub.BroadcastChannelCreated(ch)
			}
			h.Hub.PublishMessage("message", msg)
		}
		action = "warned"
	default:
		reportInvalid(w)
		return
	}
	closed, err := h.Store.CloseReport(rep.ID, status, action, session.UserID)
	switch {
	case errors.Is(err, store.ErrReportClosed):
		writeErrorCode(w, http.StatusConflict, apistd.CodeReportClosed, "apiErrors.report_closed")
		return
	case err != nil:
		writeInternal(w, "close report", err, "apiErrors.report_failed")
		return
	}
	if actor, uerr := h.Store.GetUser(session.UserID); uerr == nil {
		h.audit(actor, "report."+action, closed.ID)
	}
	h.publishReport("closed", closed)
	writeJSON(w, http.StatusOK, h.toReportResponse(closed, map[string]string{}))
}

// moderatorDeleteMessage removes a reported message the way its author deleting it would: the record goes, the
// channel's members are told and a shared channel's other server is queued. A message that is already gone is fine.
func (h *Handler) moderatorDeleteMessage(rep *models.Report, actorID string) {
	msg, err := h.Store.GetMessage(rep.ChannelID, rep.MessageID)
	if err != nil || msg.ChannelID != rep.ChannelID {
		return
	}
	if err := h.Store.DeleteMessage(rep.ChannelID, rep.MessageID); err != nil {
		return
	}
	if h.Hub != nil {
		h.Hub.PublishChannelEvent(rep.ChannelID, "message_delete", map[string]string{"channel_id": rep.ChannelID, "message_id": rep.MessageID})
	}
	if ch, err := h.Store.GetChannel(rep.ChannelID); err == nil && ch.IsFederated() && h.Federation != nil {
		h.Federation.Queue(store.FedMessageDelete, ch, msg)
	}
	if h.Bots != nil {
		h.Bots.EmitMessageDelete(rep.ChannelID, rep.MessageID, actorID)
	}
}
