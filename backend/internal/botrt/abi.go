package botrt

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/config"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// HostModule is the import module name of the host API. The suffix is the ABI version: a breaking change gets a new
// module (cove_v2) that the server offers next to this one, so bots built for v1 keep running.
const HostModule = "cove_v1"

// ABIVersion is the host API version this file implements.
const ABIVersion = 1

func encodeBase64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// HostError is a refusal the guest sees as {"ok":false,"error":{"code":...,"message":...}}.
type HostError struct {
	Code    string
	Message string
}

func (e *HostError) Error() string { return e.Code + ": " + e.Message }

// Codes of a HostError.
const (
	ErrInvalid    = "invalid_request"
	ErrDenied     = "permission_denied"
	ErrNotFound   = "not_found"
	ErrRateLimit  = "rate_limited"
	ErrQuota      = "quota_exceeded"
	ErrForbidden  = "forbidden_host"
	ErrNetwork    = "network_error"
	ErrNotInChat  = "not_in_channel"
	ErrInternal   = "internal"
	ErrNoSettings = "no_such_setting"
	ErrTooLarge   = "reply_too_large"
)

func herr(code, format string, args ...any) *HostError {
	return &HostError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// SubBot is the result of create_sub_bot.
type SubBot struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Token    string `json:"token"`
}

// Services are the effects a bot has on the chat. The Manager implements them with the same checks the Bot API
// applies (the bot must be installed in the channel with the scope, rate limits, content rules).
type Services interface {
	Send(botID, channelID, text, replyTo string) (messageID string, err error)
	Edit(botID, channelID, messageID, text string) error
	Delete(botID, channelID, messageID string) error
	React(botID, channelID, messageID, emoji string, add bool) error
	Pin(botID, channelID, messageID string, pin bool) error
	CreateSubBot(botID, username, description string) (SubBot, error)
}

// hostState is everything the host functions of one bot instance can reach. A bot instance runs one call at a time,
// so the per-call fields need no lock of their own.
type hostState struct {
	botID    string
	botName  string
	perm     models.BotPermissions
	limits   models.BotLimits
	settings map[string]any
	svc      Services
	store    *store.Store
	client   *http.Client

	// logf records a line in the bot's log (rate limited by the caller).
	logf func(level, msg string)
	// httpAllowed spends one of the bot's http_fetch calls of this minute.
	httpAllowed func() bool

	// policy is the live uploads policy (fetch limits); nil means the defaults.
	policy func() config.BotUploadsConfig
	// yield lets the manager give up the bot's concurrency slot while the guest waits on the network (true) and take
	// one again afterwards (false). Nil does nothing.
	yield func(release bool)

	// per call
	budget   *execBudget
	ctx      context.Context
	hostTime time.Duration
	last     []byte
	// kvBytes caches the store usage so a write does not rescan; -1 means unknown.
	kvMu sync.Mutex
}

type handler func(ctx context.Context, st *hostState, req []byte) (any, *HostError)

var handlers = map[string]handler{
	"send_message":   hSend,
	"edit_message":   hEdit,
	"delete_message": hDelete,
	"react":          hReact,
	"pin_message":    hPin,
	"create_sub_bot": hSubBot,
	"kv_get":         hKVGet,
	"kv_set":         hKVSet,
	"kv_delete":      hKVDelete,
	"kv_list":        hKVList,
	"http_fetch":     hFetch,
	"set_timer":      hSetTimer,
	"cancel_timer":   hCancelTimer,
	"get_settings":   hSettings,
	"get_info":       hInfo,
	"log":            hLog,
}

// HostFunctionNames lists the functions of the cove_v1 module (documented in docs/design/bot-packages.md).
func HostFunctionNames() []string {
	out := make([]string, 0, len(handlers)+1)
	for n := range handlers {
		out = append(out, n)
	}
	return append(out, "result")
}

// minRequestBytes is the largest request any host function reads; http_fetch may send more (max_fetch_request_mb).
const minRequestBytes = 1 << 20

func (st *hostState) uploads() config.BotUploadsConfig {
	if st.policy != nil {
		return st.policy()
	}
	return config.DefaultBotUploads()
}

// maxRequestBytes is the largest request the guest may hand to the host: a fetch body of the most max_fetch_request_mb
// allows, plus what the rest of the JSON needs.
func (st *hostState) maxRequestBytes() uint32 {
	return uint32(max(minRequestBytes, (st.uploads().MaxFetchRequestMB<<20)+minRequestBytes))
}

// register builds the cove_v1 module for one bot runtime. Every function has the same shape:
//
//	(req_ptr, req_len, out_ptr, out_cap) -> i32
//
// The request is JSON in the guest's memory. The reply is JSON written to out_ptr; the return value is the reply's
// full length. When that is larger than out_cap nothing is written and the guest calls result(out_ptr, n) with a
// buffer of that size to read the same reply, so a call is never repeated. A negative return means a bad pointer.
func register(ctx context.Context, rt wazero.Runtime, st *hostState) error {
	i32 := api.ValueTypeI32
	b := rt.NewHostModuleBuilder(HostModule)
	for name, h := range handlers {
		h := h
		b.NewFunctionBuilder().WithGoModuleFunction(api.GoModuleFunc(func(ctx context.Context, m api.Module, stack []uint64) {
			stack[0] = uint64(uint32(st.call(ctx, m, name, h, uint32(stack[0]), uint32(stack[1]), uint32(stack[2]), uint32(stack[3]))))
		}), []api.ValueType{i32, i32, i32, i32}, []api.ValueType{i32}).Export(name)
	}
	b.NewFunctionBuilder().WithGoModuleFunction(api.GoModuleFunc(func(_ context.Context, m api.Module, stack []uint64) {
		out, capacity := uint32(stack[0]), uint32(stack[1])
		n := len(st.last)
		if uint32(n) > capacity || !m.Memory().Write(out, st.last) {
			stack[0] = uint64(uint32(0xFFFFFFFF)) // -1
			return
		}
		stack[0] = uint64(uint32(n))
	}), []api.ValueType{i32, i32}, []api.ValueType{i32}).Export("result")
	_, err := b.Instantiate(ctx)
	return err
}

func (st *hostState) call(ctx context.Context, m api.Module, name string, h handler, reqPtr, reqLen, outPtr, outCap uint32) int32 {
	start := time.Now()
	defer func() { st.hostTime += time.Since(start) }()
	if name == "http_fetch" {
		// The guest is only waiting: stop its stopwatch (call_ms) and let another bot use its CPU slot. The total time
		// of the event is still bounded by its wall-clock deadline, which cancels st.ctx and with it the request.
		resume := st.budget.pause()
		if st.yield != nil {
			st.yield(true)
			defer func() { st.yield(false); resume() }()
		} else {
			defer resume()
		}
	}
	mem := m.Memory()
	var req []byte
	if reqLen > 0 {
		if reqLen > st.maxRequestBytes() {
			return -1
		}
		raw, ok := mem.Read(reqPtr, reqLen)
		if !ok {
			return -1
		}
		req = append([]byte(nil), raw...)
	}
	cctx := ctx
	if st.ctx != nil {
		cctx = st.ctx
	}
	res, he := h(cctx, st, req)
	var out []byte
	if he != nil {
		out, _ = json.Marshal(map[string]any{"ok": false, "error": map[string]string{"code": he.Code, "message": he.Message}})
	} else {
		out, _ = json.Marshal(map[string]any{"ok": true, "result": res})
	}
	if uint64(len(out)) > st.memoryBytes()/2 && uint32(len(out)) > outCap {
		// The guest would have to allocate a buffer this size next to what it already holds and then parse it:
		// it cannot. Say so instead of letting it run out of memory, which counts as a crash.
		out, _ = json.Marshal(map[string]any{"ok": false, "error": map[string]string{"code": ErrTooLarge, "message": fmt.Sprintf("the reply is %d bytes, too large for the bot's memory; ask for less (max_bytes, a Range header)", len(out))}})
	}
	st.last = out
	if uint32(len(out)) <= outCap && outCap > 0 {
		if !mem.Write(outPtr, out) {
			return -1
		}
	}
	return int32(len(out))
}

func decode(req []byte, v any) *HostError {
	if len(req) == 0 {
		return herr(ErrInvalid, "the request is empty")
	}
	if err := json.Unmarshal(req, v); err != nil {
		return herr(ErrInvalid, "the request is not valid JSON for this call")
	}
	return nil
}

func (st *hostState) can(action string) *HostError {
	for _, a := range st.perm.Actions {
		if a == action {
			return nil
		}
	}
	return herr(ErrDenied, "the bot was not given the %q permission", action)
}

// classify turns an error from a service into a HostError.
func classify(err error) *HostError {
	var he *HostError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &he):
		return he
	case errors.Is(err, store.ErrBotKVQuota):
		return herr(ErrQuota, "the bot's storage or timer quota is used up")
	case errors.Is(err, store.ErrBotKVKey):
		return herr(ErrInvalid, "the key or value is not allowed")
	}
	return herr(ErrInternal, "something went wrong on the server")
}

// ---- Chat ---------------------------------------------------------------------------------------------------------- //

type sendReq struct {
	ChannelID string `json:"channel_id"`
	Text      string `json:"text"`
	ReplyTo   string `json:"reply_to"`
}

func hSend(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r sendReq
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if he := st.can(botpkg.ActionSendMessage); he != nil {
		return nil, he
	}
	id, err := st.svc.Send(st.botID, r.ChannelID, r.Text, r.ReplyTo)
	if err != nil {
		return nil, classify(err)
	}
	return map[string]string{"message_id": id}, nil
}

type editReq struct {
	ChannelID string `json:"channel_id"`
	MessageID string `json:"message_id"`
	Text      string `json:"text"`
}

func hEdit(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r editReq
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if he := st.can(botpkg.ActionEditOwnMessages); he != nil {
		return nil, he
	}
	return struct{}{}, classify(st.svc.Edit(st.botID, r.ChannelID, r.MessageID, r.Text))
}

type msgRef struct {
	ChannelID string `json:"channel_id"`
	MessageID string `json:"message_id"`
}

func hDelete(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r msgRef
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if he := st.can(botpkg.ActionDeleteOwnMessage); he != nil {
		return nil, he
	}
	return struct{}{}, classify(st.svc.Delete(st.botID, r.ChannelID, r.MessageID))
}

func hReact(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		msgRef
		Emoji  string `json:"emoji"`
		Remove bool   `json:"remove"`
	}
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if he := st.can(botpkg.ActionReact); he != nil {
		return nil, he
	}
	return struct{}{}, classify(st.svc.React(st.botID, r.ChannelID, r.MessageID, r.Emoji, !r.Remove))
}

func hPin(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		msgRef
		Unpin bool `json:"unpin"`
	}
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if he := st.can(botpkg.ActionManagePins); he != nil {
		return nil, he
	}
	return struct{}{}, classify(st.svc.Pin(st.botID, r.ChannelID, r.MessageID, !r.Unpin))
}

func hSubBot(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		Username    string `json:"username"`
		Description string `json:"description"`
	}
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if he := st.can(botpkg.ActionCreateSubBots); he != nil {
		return nil, he
	}
	sb, err := st.svc.CreateSubBot(st.botID, r.Username, r.Description)
	if err != nil {
		return nil, classify(err)
	}
	return sb, nil
}

// ---- Storage ------------------------------------------------------------------------------------------------------- //

func (st *hostState) needStorage() *HostError {
	if st.limits.StorageKB <= 0 {
		return herr(ErrDenied, "the bot was not given any storage")
	}
	return nil
}

func hKVGet(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		Key string `json:"key"`
	}
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if he := st.needStorage(); he != nil {
		return nil, he
	}
	v, ok, err := st.store.BotKVGet(st.botID, r.Key)
	if err != nil {
		return nil, classify(err)
	}
	if !ok {
		return map[string]any{"found": false, "value": ""}, nil
	}
	return map[string]any{"found": true, "value": string(v)}, nil
}

func hKVSet(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if he := st.needStorage(); he != nil {
		return nil, he
	}
	st.kvMu.Lock()
	defer st.kvMu.Unlock()
	return struct{}{}, classify(st.store.BotKVSet(st.botID, r.Key, []byte(r.Value), int64(st.limits.StorageKB)<<10))
}

func hKVDelete(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		Key string `json:"key"`
	}
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if he := st.needStorage(); he != nil {
		return nil, he
	}
	return struct{}{}, classify(st.store.BotKVDelete(st.botID, r.Key))
}

func hKVList(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		Prefix string `json:"prefix"`
		After  string `json:"after"`
		Limit  int    `json:"limit"`
	}
	if len(req) > 0 {
		if he := decode(req, &r); he != nil {
			return nil, he
		}
	}
	if he := st.needStorage(); he != nil {
		return nil, he
	}
	limit := r.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	keys, err := st.store.BotKVList(st.botID, r.Prefix, r.After, limit)
	if err != nil {
		return nil, classify(err)
	}
	return map[string]any{"keys": keys}, nil
}

// ---- Network ------------------------------------------------------------------------------------------------------- //

// replyMemoryFactor is how many times the size of a fetched answer a guest needs: the reply buffer, the parsed copy
// and, for a file that is not text, the decoded bytes.
const replyMemoryFactor = 3

func (st *hostState) memoryBytes() uint64 { return uint64(max(st.limits.MemoryMB, 1)) << 20 }

func hFetch(ctx context.Context, st *hostState, req []byte) (any, *HostError) {
	var r fetchRequest
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if len(st.perm.NetworkAllow) == 0 {
		return nil, herr(ErrDenied, "the bot was not given any network access")
	}
	if st.httpAllowed != nil && !st.httpAllowed() {
		return nil, herr(ErrRateLimit, "too many http_fetch calls this minute")
	}
	lim := fetchLimitsOf(st.uploads())
	// A reply is copied into the guest and parsed there, which takes a few times its size. Keep it to what the bot's
	// memory can hold; the rest can be read in parts (max_bytes and a Range header). truncated says so.
	lim.MaxResponse = min(lim.MaxResponse, int(st.memoryBytes()/replyMemoryFactor))
	resp, err := doFetch(ctx, st.client, st.perm.NetworkAllow, st.botName, lim, r)
	if err != nil {
		code := ErrNetwork
		if errors.Is(err, errHostNotAllowed) || errors.Is(err, errNotHTTPS) || errors.Is(err, errBadPort) || errors.Is(err, errBlockedAddress) {
			code = ErrForbidden
		}
		return nil, herr(code, "%s", err.Error())
	}
	return resp, nil
}

// ---- Timers -------------------------------------------------------------------------------------------------------- //

const (
	minTimerDelay    = time.Second
	minTimerEvery    = 10 * time.Second
	maxTimerDelay    = 90 * 24 * time.Hour
	maxTimerPayload  = 1024
	maxTimerNameSize = 64
)

func hSetTimer(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		Name    string `json:"name"`
		DelayMS int64  `json:"delay_ms"`
		EveryMS int64  `json:"every_ms"`
		Payload string `json:"payload"`
	}
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	if !containsStr(st.perm.Events, botpkg.EventSchedule) {
		return nil, herr(ErrDenied, "the bot was not given the %q event", botpkg.EventSchedule)
	}
	if r.Name == "" || len(r.Name) > maxTimerNameSize || len(r.Payload) > maxTimerPayload || strings.ContainsAny(r.Name, ":\x00") {
		return nil, herr(ErrInvalid, "the timer name or payload is not valid")
	}
	delay := time.Duration(r.DelayMS) * time.Millisecond
	every := time.Duration(r.EveryMS) * time.Millisecond
	if delay == 0 {
		delay = every
	}
	if delay < minTimerDelay || delay > maxTimerDelay || (every != 0 && every < minTimerEvery) {
		return nil, herr(ErrInvalid, "a timer needs a delay of 1 s to 90 days and, if it repeats, an interval of at least 10 s")
	}
	t := &models.BotTimer{BotID: st.botID, Name: r.Name, At: time.Now().UTC().Add(delay), EveryMS: every.Milliseconds(), Payload: r.Payload}
	return struct{}{}, classify(st.store.SetBotTimer(t))
}

func hCancelTimer(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		Name string `json:"name"`
	}
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	return struct{}{}, classify(st.store.DeleteBotTimer(st.botID, r.Name))
}

// ---- Info, settings, log ------------------------------------------------------------------------------------------- //

func hSettings(_ context.Context, st *hostState, _ []byte) (any, *HostError) {
	return st.settings, nil
}

func hInfo(_ context.Context, st *hostState, _ []byte) (any, *HostError) {
	return map[string]any{
		"abi": ABIVersion, "bot_id": st.botID, "username": st.botName,
		"limits": st.limits, "permissions": st.perm,
	}, nil
}

func hLog(_ context.Context, st *hostState, req []byte) (any, *HostError) {
	var r struct {
		Level   string `json:"level"`
		Message string `json:"message"`
	}
	if he := decode(req, &r); he != nil {
		return nil, he
	}
	switch r.Level {
	case "debug", "info", "warn", "error":
	default:
		r.Level = "info"
	}
	if !utf8.ValidString(r.Message) {
		r.Message = strings.ToValidUTF8(r.Message, "?")
	}
	if st.logf != nil {
		st.logf(r.Level, r.Message)
	}
	return struct{}{}, nil
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
