package covebot

import "encoding/json"

// hostCall performs one host call with a JSON request and returns the JSON reply envelope. The wasm build sets it to
// the real host API; SetTestHost replaces it so a bot's logic can be unit tested with `go test` on your own machine.
var hostCall func(name string, req []byte) ([]byte, error)

// SetTestHost replaces the host with fn for a test: fn gets the function name (send_message, kv_get, ...) and the
// request, and returns the value of the reply's "result" (or an *Error to refuse the call). It returns a function
// that puts the previous host back.
func SetTestHost(fn func(name string, req map[string]any) (any, *Error)) (restore func()) {
	prev := hostCall
	hostCall = func(name string, req []byte) ([]byte, error) {
		m := map[string]any{}
		if len(req) > 0 {
			if err := json.Unmarshal(req, &m); err != nil {
				return nil, err
			}
		}
		res, herr := fn(name, m)
		if herr != nil {
			return json.Marshal(map[string]any{"ok": false, "error": herr})
		}
		return json.Marshal(map[string]any{"ok": true, "result": res})
	}
	return func() { hostCall = prev }
}

// Dispatch delivers a raw event JSON to the registered handler, as the server does. For tests.
func Dispatch(raw []byte) int32 { return dispatch(raw) }
