package models

import "time"

// Report reasons a member can pick.
const (
	ReportReasonSpam       = "spam"
	ReportReasonHarassment = "harassment"
	ReportReasonIllegal    = "illegal"
	ReportReasonOther      = "other"
)

// ValidReportReason reports whether r is one of the reasons a report can carry.
func ValidReportReason(r string) bool {
	switch r {
	case ReportReasonSpam, ReportReasonHarassment, ReportReasonIllegal, ReportReasonOther:
		return true
	}
	return false
}

// What a report is about.
const (
	ReportKindMessage = "message"
	ReportKindUser    = "user"
)

// Report states. A report is open until a moderator closes it; closing is final.
const (
	ReportStatusOpen      = "open"
	ReportStatusResolved  = "resolved"
	ReportStatusDismissed = "dismissed"
)

// Report limits, enforced by the server.
const (
	// MaxReportsPerHour is how many reports one user can file in any rolling hour.
	MaxReportsPerHour = 20
	// MaxReportNoteRunes bounds the optional free-text note.
	MaxReportNoteRunes = 500
	// MaxReportContext is how many messages of context can ride along with the reported message.
	MaxReportContext = 5
	// MaxReportTextRunes bounds the decrypted text the reporter attaches for one message.
	MaxReportTextRunes = 4000
)

// ReportLine is one message of the text a reporter chose to share with the moderators.
type ReportLine struct {
	MessageID string    `json:"message_id,omitempty"`
	SenderID  string    `json:"sender_id,omitempty"`
	SentAt    time.Time `json:"sent_at,omitzero"`
	Text      string    `json:"text"`
}

// ReportEvidence is the decrypted text a reporter explicitly chose to share. Bodies are end-to-end encrypted, so the
// server cannot read them; without this the moderators would see a message id and nothing else. It is stored only
// with the report and removed when the report is closed.
type ReportEvidence struct {
	// Message is the reported message itself (nil for a report about a user).
	Message *ReportLine `json:"message,omitempty"`
	// Context is up to MaxReportContext messages around it, oldest first.
	Context []ReportLine `json:"context,omitempty"`
}

// Report is a member's complaint about a message or a user. Reports stay on the server they were filed on, also for
// a channel shared with other servers.
type Report struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// ReporterID filed it; TargetUserID is the reported person (the sender of a reported message).
	ReporterID   string `json:"reporter_id"`
	TargetUserID string `json:"target_user_id"`
	// ChannelID is the chat of a message report, or the chat a profile report was filed from (optional). Channel
	// owners and admins of that chat see the report; a report without one is for the server admins only.
	ChannelID string `json:"channel_id,omitempty"`
	MessageID string `json:"message_id,omitempty"`
	Reason    string `json:"reason"`
	Note      string `json:"note,omitempty"`
	// Evidence is nil when the reporter did not share any text, and after the report was closed.
	Evidence *ReportEvidence `json:"evidence,omitempty"`
	Status   string          `json:"status"`
	// Action is what the moderator did when closing it: dismissed, resolved, message_deleted, warned.
	Action     string    `json:"action,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	ResolvedBy string    `json:"resolved_by,omitempty"`
	ResolvedAt time.Time `json:"resolved_at,omitzero"`
}

// SlowModeSeconds lists the allowed slow mode intervals in seconds; 0 is off.
var SlowModeSeconds = []int{0, 10, 30, 60, 300, 900, 3600}

// ValidSlowMode reports whether sec is one of the allowed slow mode intervals.
func ValidSlowMode(sec int) bool {
	for _, s := range SlowModeSeconds {
		if s == sec {
			return true
		}
	}
	return false
}
