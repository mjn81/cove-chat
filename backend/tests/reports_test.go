package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
	"cove/backend/internal/ws"

	"github.com/coder/websocket"
)

// repEnv is a server with: adm (the first account, so the server owner, in no channel), own (owner of the group
// channel), ca (a channel admin), rep (the reporter), tgt (the reported member) and eve (not in the channel).
type repEnv struct {
	srv                               *httptest.Server
	st                                *store.Store
	hub                               *ws.Hub
	adm, own, ca, rep, tgt, eve       string // tokens
	admU, ownU, caU, repU, tgtU, eveU models.User
	ch                                string
}

func newRepEnv(t *testing.T, tag string) (*repEnv, func()) {
	t.Helper()
	srv, st, hub, cleanup := setupWhisperTestServerHub(t)
	e := &repEnv{srv: srv, st: st, hub: hub}
	reg := func(name string) (string, models.User) {
		tok := registerAndLogin(t, srv, tag+"_"+name, "Password123!")
		return tok, getUser(t, srv, tok)
	}
	e.adm, e.admU = reg("adm")
	e.own, e.ownU = reg("own")
	e.ca, e.caU = reg("ca")
	e.rep, e.repU = reg("rep")
	e.tgt, e.tgtU = reg("tgt")
	e.eve, e.eveU = reg("eve")
	for _, u := range []models.User{e.caU, e.repU, e.tgtU} {
		befriend(t, st, e.ownU.ID, u.ID)
	}
	e.ch = createGroupChannel(t, srv, e.own, "g", e.caU.ID, e.repU.ID, e.tgtU.ID)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodPatch, srv.URL+"/api/channels/"+e.ch+"/members/"+e.caU.ID, e.own,
		jsonBody(t, map[string]any{"role": models.RoleAdmin}))), http.StatusOK)
	return e, cleanup
}

func (e *repEnv) report(t *testing.T, tok string, body map[string]any) *http.Response {
	t.Helper()
	return mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/reports", tok, jsonBody(t, body)))
}

func (e *repEnv) reportMsg(t *testing.T, tok, channel, msgID string) *http.Response {
	t.Helper()
	return e.report(t, tok, map[string]any{"kind": "message", "channel_id": channel, "message_id": msgID, "reason": "spam"})
}

func (e *repEnv) created(t *testing.T, resp *http.Response) string {
	t.Helper()
	wantStatus(t, resp, http.StatusCreated)
	var out api.CreateReportResponse
	decodeJSON(t, resp, &out)
	return out.ID
}

func (e *repEnv) queue(t *testing.T, tok, path string) api.ReportListResponse {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+path, tok, nil))
	wantStatus(t, resp, http.StatusOK)
	var out api.ReportListResponse
	decodeJSON(t, resp, &out)
	return out
}

func (e *repEnv) adminQueue(t *testing.T, status string) api.ReportListResponse {
	return e.queue(t, e.adm, "/api/admin/reports?status="+status)
}

func (e *repEnv) chanQueue(t *testing.T, tok, channel, status string) api.ReportListResponse {
	return e.queue(t, tok, "/api/channels/"+channel+"/reports?status="+status)
}

func (e *repEnv) closeReport(t *testing.T, tok, id, action string) *http.Response {
	t.Helper()
	return mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/reports/"+id+"/close", tok, jsonBody(t, map[string]any{"action": action})))
}

func ids(items []api.ReportResponse) []string {
	var out []string
	for _, i := range items {
		out = append(out, i.ID)
	}
	return out
}

func TestReports_CreateValidation(t *testing.T) {
	t.Parallel()
	e, cleanup := newRepEnv(t, "rv")
	defer cleanup()
	msg := saveTextMessage(t, e.st, e.ch, e.tgtU.ID)
	own := saveTextMessage(t, e.st, e.ch, e.repU.ID)

	bad := func(body map[string]any, status int) {
		t.Helper()
		wantStatus(t, e.report(t, e.rep, body), status)
	}
	bad(map[string]any{"kind": "message", "channel_id": e.ch, "message_id": msg, "reason": "nonsense"}, http.StatusBadRequest)
	bad(map[string]any{"kind": "message", "channel_id": e.ch, "message_id": msg}, http.StatusBadRequest)
	bad(map[string]any{"kind": "other", "reason": "spam"}, http.StatusBadRequest)
	bad(map[string]any{"kind": "message", "channel_id": e.ch, "reason": "spam"}, http.StatusBadRequest)
	bad(map[string]any{"kind": "message", "channel_id": e.ch, "message_id": msg, "reason": "spam", "note": strings.Repeat("x", 501)}, http.StatusBadRequest)
	bad(map[string]any{"kind": "message", "channel_id": e.ch, "message_id": msg, "reason": "spam",
		"evidence": map[string]any{"context": make([]map[string]any, 6)}}, http.StatusBadRequest)
	bad(map[string]any{"kind": "message", "channel_id": e.ch, "message_id": msg, "reason": "spam",
		"evidence": map[string]any{"message": map[string]any{"text": strings.Repeat("y", 4001)}}}, http.StatusBadRequest)
	// A missing message and a chat the reporter is not in both look like "not found".
	bad(map[string]any{"kind": "message", "channel_id": e.ch, "message_id": "nope", "reason": "spam"}, http.StatusNotFound)
	wantStatus(t, e.reportMsg(t, e.eve, e.ch, msg), http.StatusNotFound)
	// You cannot report yourself, as a message author or as a user.
	wantCode(t, e.reportMsg(t, e.rep, e.ch, own), http.StatusBadRequest, "validation_failed")
	wantCode(t, e.report(t, e.rep, map[string]any{"kind": "user", "user_id": e.repU.ID, "reason": "spam"}), http.StatusBadRequest, "validation_failed")
	bad(map[string]any{"kind": "user", "user_id": "nobody", "reason": "spam"}, http.StatusNotFound)
	bad(map[string]any{"kind": "user", "user_id": models.SystemUserID, "reason": "spam"}, http.StatusBadRequest)
	if got := e.adminQueue(t, "").Items; len(got) != 0 {
		t.Fatalf("refused reports were stored: %v", ids(got))
	}

	// A good report, then the same again while it is open.
	id := e.created(t, e.report(t, e.rep, map[string]any{"kind": "message", "channel_id": e.ch, "message_id": msg, "reason": "harassment", "note": " rude "}))
	wantCode(t, e.reportMsg(t, e.rep, e.ch, msg), http.StatusConflict, "report_duplicate")
	// Someone else may report the same message, and the same person a different one.
	e.created(t, e.reportMsg(t, e.ca, e.ch, msg))
	e.created(t, e.reportMsg(t, e.rep, e.ch, saveTextMessage(t, e.st, e.ch, e.tgtU.ID)))
	// The server fixes who and what is reported, whatever the client says.
	got := e.adminQueue(t, "open")
	if got.OpenCount != 3 || len(got.Items) != 3 {
		t.Fatalf("queue = %d items, %d open", len(got.Items), got.OpenCount)
	}
	for _, it := range got.Items {
		if it.ID == id && (it.Target.ID != e.tgtU.ID || it.Reporter.ID != e.repU.ID || it.Note != "rude" || it.Reason != "harassment" || it.ChannelName != "g") {
			t.Fatalf("report = %+v", it)
		}
	}
	// Once it is closed the same person can report it again.
	wantStatus(t, e.closeReport(t, e.adm, id, "dismiss"), http.StatusOK)
	e.created(t, e.reportMsg(t, e.rep, e.ch, msg))

	// A profile report: from the profile with the chat it was opened from, a chat the reporter shares with the person
	// and one that does not count.
	uid := e.created(t, e.report(t, e.rep, map[string]any{"kind": "user", "user_id": e.tgtU.ID, "channel_id": e.ch, "reason": "other"}))
	wantCode(t, e.report(t, e.rep, map[string]any{"kind": "user", "user_id": e.tgtU.ID, "reason": "spam"}), http.StatusConflict, "report_duplicate")
	if r, _ := e.st.GetReport(uid); r.ChannelID != e.ch || r.Kind != "user" || r.TargetUserID != e.tgtU.ID {
		t.Fatalf("user report = %+v", r)
	}
	evid := e.created(t, e.report(t, e.eve, map[string]any{"kind": "user", "user_id": e.tgtU.ID, "channel_id": e.ch, "reason": "spam"}))
	if r, _ := e.st.GetReport(evid); r.ChannelID != "" {
		t.Fatalf("a channel the reporter is not in was kept: %+v", r)
	}
}

func TestReports_RateLimitPerUser(t *testing.T) {
	t.Parallel()
	e, cleanup := newRepEnv(t, "rr")
	defer cleanup()
	for i := 0; i < models.MaxReportsPerHour; i++ {
		e.created(t, e.reportMsg(t, e.rep, e.ch, saveTextMessage(t, e.st, e.ch, e.tgtU.ID)))
	}
	resp := e.reportMsg(t, e.rep, e.ch, saveTextMessage(t, e.st, e.ch, e.tgtU.ID))
	if resp.Header.Get("Retry-After") == "" {
		t.Fatal("no Retry-After on the rate limit")
	}
	wantCode(t, resp, http.StatusTooManyRequests, "report_rate_limited")
	// The limit is per user.
	e.created(t, e.reportMsg(t, e.ca, e.ch, saveTextMessage(t, e.st, e.ch, e.tgtU.ID)))
	// A refused report does not use up the allowance of the next hour: the window is rolling, so after it passes the
	// reporter can file again.
	r := &models.Report{Kind: "user", ReporterID: e.repU.ID, TargetUserID: e.ownU.ID, Reason: "spam"}
	if err := e.st.CreateReport(r); err == nil {
		t.Fatal("report accepted past the limit")
	}
}

func TestReports_WhoSeesWhat(t *testing.T) {
	t.Parallel()
	e, cleanup := newRepEnv(t, "rw")
	defer cleanup()

	// A second channel, its own admin, and a DM.
	befriend(t, e.st, e.eveU.ID, e.repU.ID)
	befriend(t, e.st, e.eveU.ID, e.tgtU.ID)
	other := createGroupChannel(t, e.srv, e.eve, "other", e.repU.ID, e.tgtU.ID)
	dm := createGroupChannel(t, e.srv, e.rep, "", e.tgtU.ID)

	inG := e.created(t, e.reportMsg(t, e.rep, e.ch, saveTextMessage(t, e.st, e.ch, e.tgtU.ID)))
	inOther := e.created(t, e.reportMsg(t, e.rep, other, saveTextMessage(t, e.st, other, e.tgtU.ID)))
	toOwn := e.created(t, e.reportMsg(t, e.rep, e.ch, saveTextMessage(t, e.st, e.ch, e.ownU.ID)))
	toAdmin := e.created(t, e.reportMsg(t, e.tgt, e.ch, saveTextMessage(t, e.st, e.ch, e.caU.ID)))
	inDM := e.created(t, e.report(t, e.rep, map[string]any{"kind": "message", "channel_id": dm, "reason": "spam",
		"message_id": saveTextMessage(t, e.st, dm, e.tgtU.ID)}))
	profile := e.created(t, e.report(t, e.tgt, map[string]any{"kind": "user", "user_id": e.repU.ID, "channel_id": e.ch, "reason": "spam"}))
	noChannel := e.created(t, e.report(t, e.ca, map[string]any{"kind": "user", "user_id": e.tgtU.ID, "reason": "spam"}))

	// The server's admin sees everything, including a direct chat.
	all := e.adminQueue(t, "open")
	if all.OpenCount != 7 || len(all.Items) != 7 {
		t.Fatalf("server admin sees %v", ids(all.Items))
	}
	// A plain account is refused the server queue and a plain member the channel queue.
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/admin/reports", e.rep, nil)), http.StatusForbidden)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/channels/"+e.ch+"/reports", e.rep, nil)), http.StatusForbidden)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/channels/"+e.ch+"/reports", e.eve, nil)), http.StatusNotFound)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/channels/"+dm+"/reports", e.rep, nil)), http.StatusForbidden)

	has := func(list []api.ReportResponse, want ...string) {
		t.Helper()
		got := map[string]bool{}
		for _, id := range ids(list) {
			got[id] = true
		}
		if len(got) != len(want) {
			t.Fatalf("got %d reports, want %d (%v)", len(got), len(want), ids(list))
		}
		for _, w := range want {
			if !got[w] {
				t.Fatalf("report %s missing from %v", w, ids(list))
			}
		}
	}
	// The channel's owner sees what was filed in the channel (message reports and the profile report made from it),
	// but not the report about themselves, a direct chat or another channel.
	has(e.chanQueue(t, e.own, e.ch, "open").Items, inG, toAdmin, profile)
	// The channel admin: not the one about themselves either.
	has(e.chanQueue(t, e.ca, e.ch, "open").Items, inG, toOwn, profile)
	if n := e.chanQueue(t, e.own, e.ch, "open").OpenCount; n != 3 {
		t.Fatalf("owner's open count = %d, want 3", n)
	}
	// Another channel's owner sees only theirs.
	has(e.chanQueue(t, e.eve, other, "open").Items, inOther)
	_, _ = inDM, noChannel
	// A channel admin cannot act on a report outside their channel, nor on one about themselves; they see "not found".
	wantStatus(t, e.closeReport(t, e.ca, inOther, "dismiss"), http.StatusNotFound)
	wantStatus(t, e.closeReport(t, e.ca, toAdmin, "dismiss"), http.StatusNotFound)
	wantStatus(t, e.closeReport(t, e.ca, inDM, "dismiss"), http.StatusNotFound)
	wantStatus(t, e.closeReport(t, e.ca, noChannel, "dismiss"), http.StatusNotFound)
	wantStatus(t, e.closeReport(t, e.rep, inG, "dismiss"), http.StatusNotFound)
	wantStatus(t, e.closeReport(t, e.ca, "missing", "dismiss"), http.StatusNotFound)
	wantStatus(t, e.closeReport(t, e.ca, inG, "dismiss"), http.StatusOK)
	// Closed reports are listed separately.
	has(e.chanQueue(t, e.own, e.ch, "closed").Items, inG)
	has(e.chanQueue(t, e.own, e.ch, "open").Items, toAdmin, profile)
	if n := len(e.adminQueue(t, "closed").Items); n != 1 {
		t.Fatalf("server closed list has %d", n)
	}
	// Demoting the channel admin takes the queue away.
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodPatch, e.srv.URL+"/api/channels/"+e.ch+"/members/"+e.caU.ID, e.own,
		jsonBody(t, map[string]any{"role": models.RoleMember}))), http.StatusOK)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/channels/"+e.ch+"/reports", e.ca, nil)), http.StatusForbidden)
	// Paging.
	page := e.queue(t, e.adm, "/api/admin/reports?limit=3")
	if len(page.Items) != 3 || page.NextCursor == "" {
		t.Fatalf("page = %d items, cursor %q", len(page.Items), page.NextCursor)
	}
	rest := e.queue(t, e.adm, "/api/admin/reports?limit=10&cursor="+page.NextCursor)
	if len(rest.Items) != 4 || rest.NextCursor != "" {
		t.Fatalf("rest = %d items, cursor %q", len(rest.Items), rest.NextCursor)
	}
}

func TestReports_ActionsAndPrivacyOfAttachedText(t *testing.T) {
	t.Parallel()
	e, cleanup := newRepEnv(t, "ra")
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cTgt := wsDial(t, ctx, e.srv, e.tgt)
	wsSync(t, ctx, cTgt)

	evidence := map[string]any{
		"message": map[string]any{"text": "the offending words", "sender_id": "forged", "message_id": "forged"},
		"context": []map[string]any{{"text": "before", "sender_id": e.repU.ID}, {"text": "after", "sender_id": e.ownU.ID}},
	}
	report := func(msgID string, withText bool) string {
		body := map[string]any{"kind": "message", "channel_id": e.ch, "message_id": msgID, "reason": "illegal"}
		if withText {
			body["evidence"] = evidence
		}
		return e.created(t, e.report(t, e.rep, body))
	}

	// The text rides along only when the reporter chose to, is visible to the moderators and nobody else.
	msg1 := saveTextMessage(t, e.st, e.ch, e.tgtU.ID)
	id1 := report(msg1, true)
	item := e.adminQueue(t, "open").Items[0]
	if item.Evidence == nil || item.Evidence.Message == nil || item.Evidence.Message.Text != "the offending words" || len(item.Evidence.Context) != 2 {
		t.Fatalf("evidence = %+v", item.Evidence)
	}
	if item.Evidence.Message.MessageID != msg1 || item.Evidence.Message.SenderID != e.tgtU.ID {
		t.Fatalf("the server must fix the reported message and sender, got %+v", item.Evidence.Message)
	}
	if ev := e.chanQueue(t, e.ca, e.ch, "open").Items[0].Evidence; ev == nil || ev.Message.Text != "the offending words" {
		t.Fatalf("the channel admin sees %+v", ev)
	}
	msg2 := saveTextMessage(t, e.st, e.ch, e.tgtU.ID)
	id2 := report(msg2, false)
	for _, it := range e.adminQueue(t, "open").Items {
		if it.ID == id2 && it.Evidence != nil {
			t.Fatalf("a report without shared text has evidence: %+v", it.Evidence)
		}
	}

	// delete_message: the message goes for everyone, the members are told, the attached text is wiped.
	before := time.Now().Add(-time.Second)
	wantStatus(t, e.closeReport(t, e.ca, id1, "delete_message"), http.StatusOK)
	if p := wsWait(t, ctx, cTgt, "message_delete"); p["message_id"] != msg1 || p["channel_id"] != e.ch {
		t.Fatalf("message_delete = %v", p)
	}
	if _, err := e.st.GetMessage(e.ch, msg1); err == nil {
		t.Fatal("reported message still exists")
	}
	r1, _ := e.st.GetReport(id1)
	if r1.Status != models.ReportStatusResolved || r1.Action != "message_deleted" || r1.ResolvedBy != e.caU.ID || r1.ResolvedAt.Before(before) || r1.Evidence != nil {
		t.Fatalf("closed report = %+v", r1)
	}
	closed := e.adminQueue(t, "closed").Items[0]
	if closed.ResolvedBy == nil || closed.ResolvedBy.Username != e.caU.Username || closed.ResolvedAt == nil || closed.Evidence != nil {
		t.Fatalf("closed item = %+v", closed)
	}
	// Closing twice, and closing another way, is refused.
	wantCode(t, e.closeReport(t, e.adm, id1, "dismiss"), http.StatusConflict, "report_closed")

	// warn: the reported person gets a note from the Cove account; the report is resolved.
	wantStatus(t, e.closeReport(t, e.adm, id2, "warn"), http.StatusOK)
	var warned bool
	chs, _ := e.st.ListUserChannels(e.tgtU.ID)
	for _, ch := range chs {
		msgs, _ := e.st.ListMessages(ch.ID, "", 10)
		for _, m := range msgs {
			warned = warned || m.SenderID == models.SystemUserID
		}
	}
	if !warned {
		t.Fatal("no warning reached the reported person")
	}
	if r, _ := e.st.GetReport(id2); r.Action != "warned" || r.Status != models.ReportStatusResolved {
		t.Fatalf("warned report = %+v", r)
	}

	// dismiss and resolve, bad actions, and delete_message on a profile report.
	id3 := report(saveTextMessage(t, e.st, e.ch, e.tgtU.ID), true)
	wantStatus(t, e.closeReport(t, e.adm, id3, "explode"), http.StatusBadRequest)
	wantStatus(t, e.closeReport(t, e.adm, id3, "resolve"), http.StatusOK)
	if r, _ := e.st.GetReport(id3); r.Action != "resolved" || r.Evidence != nil {
		t.Fatalf("resolved report = %+v", r)
	}
	idU := e.created(t, e.report(t, e.rep, map[string]any{"kind": "user", "user_id": e.tgtU.ID, "reason": "spam"}))
	wantStatus(t, e.closeReport(t, e.adm, idU, "delete_message"), http.StatusBadRequest)
	wantStatus(t, e.closeReport(t, e.adm, idU, "dismiss"), http.StatusOK)
	if r, _ := e.st.GetReport(idU); r.Status != models.ReportStatusDismissed {
		t.Fatalf("dismissed report = %+v", r)
	}
	// A server admin can delete a message in a chat they are not in.
	id4 := report(saveTextMessage(t, e.st, e.ch, e.tgtU.ID), false)
	wantStatus(t, e.closeReport(t, e.adm, id4, "delete_message"), http.StatusOK)

	// Every action is in the audit log, without any text.
	resp := mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/admin/audit/export", e.adm, nil))
	wantStatus(t, resp, http.StatusOK)
	var sb strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		sb.Write(buf[:n])
		if err != nil {
			break
		}
	}
	log := sb.String()
	for _, want := range []string{"report.message_deleted", "report.warned", "report.resolved", "report.dismissed"} {
		if !strings.Contains(log, want) {
			t.Errorf("audit log has no %s", want)
		}
	}
	if strings.Contains(log, "offending") {
		t.Error("attached text reached the audit log")
	}
}

func TestReports_LiveEventsReachOnlyModerators(t *testing.T) {
	t.Parallel()
	e, cleanup := newRepEnv(t, "rl")
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	mods := map[string]*websocket.Conn{
		"server admin": wsDial(t, ctx, e.srv, e.adm), "channel owner": wsDial(t, ctx, e.srv, e.own), "channel admin": wsDial(t, ctx, e.srv, e.ca),
	}
	others := map[string]*websocket.Conn{
		"reporter": wsDial(t, ctx, e.srv, e.rep), "reported": wsDial(t, ctx, e.srv, e.tgt), "stranger": wsDial(t, ctx, e.srv, e.eve),
	}
	for _, c := range mods {
		wsSync(t, ctx, c)
	}
	for _, c := range others {
		wsSync(t, ctx, c)
	}

	id := e.created(t, e.reportMsg(t, e.rep, e.ch, saveTextMessage(t, e.st, e.ch, e.tgtU.ID)))
	for name, c := range mods {
		p := wsWait(t, ctx, c, "report_update")
		rep, _ := p["report"].(map[string]any)
		if p["action"] != "created" || rep["id"] != id || rep["status"] != "open" {
			t.Fatalf("%s got %v", name, p)
		}
	}
	_ = e.closeReport(t, e.own, id, "dismiss").Body.Close()
	for name, c := range mods {
		p := wsWait(t, ctx, c, "report_update")
		rep, _ := p["report"].(map[string]any)
		if p["action"] != "closed" || rep["id"] != id || rep["status"] != "dismissed" {
			t.Fatalf("%s got %v", name, p)
		}
	}
	// Nobody else heard anything (not the reporter, the reported member or a stranger).
	for name, c := range others {
		if hasType(wsSync(t, ctx, c), "report_update") {
			t.Fatalf("%s received a report event", name)
		}
	}
}
