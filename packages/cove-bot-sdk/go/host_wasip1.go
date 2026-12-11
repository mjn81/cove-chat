//go:build wasip1

package covebot

import (
	"errors"
	"unsafe"
)

// The imports of the host API. Every function is (req_ptr, req_len, out_ptr, out_cap) -> reply length.

//go:wasmimport cove_v1 send_message
func hostSendMessage(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 edit_message
func hostEditMessage(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 delete_message
func hostDeleteMessage(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 react
func hostReact(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 pin_message
func hostPinMessage(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 create_sub_bot
func hostCreateSubBot(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 kv_get
func hostKVGet(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 kv_set
func hostKVSet(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 kv_delete
func hostKVDelete(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 kv_list
func hostKVList(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 http_fetch
func hostHTTPFetch(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 set_timer
func hostSetTimer(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 cancel_timer
func hostCancelTimer(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 get_settings
func hostGetSettings(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 get_info
func hostGetInfo(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 log
func hostLog(reqPtr, reqLen, outPtr, outCap uint32) int32

//go:wasmimport cove_v1 result
func hostResult(outPtr, outCap uint32) int32

var imports = map[string]func(reqPtr, reqLen, outPtr, outCap uint32) int32{
	"send_message": hostSendMessage, "edit_message": hostEditMessage, "delete_message": hostDeleteMessage,
	"react": hostReact, "pin_message": hostPinMessage, "create_sub_bot": hostCreateSubBot,
	"kv_get": hostKVGet, "kv_set": hostKVSet, "kv_delete": hostKVDelete, "kv_list": hostKVList,
	"http_fetch": hostHTTPFetch, "set_timer": hostSetTimer, "cancel_timer": hostCancelTimer,
	"get_settings": hostGetSettings, "get_info": hostGetInfo, "log": hostLog,
}

func ptr(b []byte) uint32 {
	if len(b) == 0 {
		return 0
	}
	return uint32(uintptr(unsafe.Pointer(&b[0])))
}

func init() { hostCall = wasmCall }

// wasmCall calls the host function and reads its reply, asking again with a bigger buffer through result() when the
// first one was too small (the call itself is never repeated).
func wasmCall(name string, req []byte) ([]byte, error) {
	fn, ok := imports[name]
	if !ok {
		return nil, errors.New("unknown host function " + name)
	}
	out := make([]byte, 4096)
	n := fn(ptr(req), uint32(len(req)), ptr(out), uint32(len(out)))
	if n < 0 {
		return nil, errors.New("the host rejected the call")
	}
	if int(n) <= len(out) {
		return out[:n], nil
	}
	out = make([]byte, n)
	if got := hostResult(ptr(out), uint32(len(out))); got != n {
		return nil, errors.New("the host reply was lost")
	}
	return out, nil
}

// The exports the server calls. They are kept alive by this map until freed.
var pinned = map[uint32][]byte{}

//go:wasmexport cove_alloc
func coveAlloc(size uint32) uint32 {
	if size == 0 {
		size = 1
	}
	b := make([]byte, size)
	p := ptr(b)
	pinned[p] = b
	return p
}

//go:wasmexport cove_free
func coveFree(p uint32) { delete(pinned, p) }

//go:wasmexport cove_on_event
func coveOnEvent(p, length uint32) int32 {
	b, ok := pinned[p]
	if !ok || uint32(len(b)) < length {
		return 4
	}
	return dispatch(b[:length])
}

//go:wasmexport cove_init
func coveInit() int32 { return runInit() }
