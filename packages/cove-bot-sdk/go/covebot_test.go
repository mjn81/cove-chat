package covebot

import (
	"testing"
)

func TestReplyAndKV(t *testing.T) {
	kv := map[string]string{}
	var sent []map[string]any
	restore := SetTestHost(func(name string, req map[string]any) (any, *Error) {
		switch name {
		case "send_message":
			sent = append(sent, req)
			return map[string]any{"message_id": "m1"}, nil
		case "kv_set":
			kv[req["key"].(string)] = req["value"].(string)
			return map[string]any{}, nil
		case "kv_get":
			v, ok := kv[req["key"].(string)]
			if !ok {
				return map[string]any{"found": false}, nil
			}
			return map[string]any{"found": true, "value": v}, nil
		}
		return nil, &Error{Code: "invalid_request", Message: "unknown " + name}
	})
	defer restore()

	OnEvent(func(ev *Event) error {
		if err := KVSet("last", ev.Command.Args); err != nil {
			return err
		}
		_, err := Reply(ev, "got "+ev.Command.Args)
		return err
	})
	rc := Dispatch([]byte(`{"v":1,"type":"command","channel_id":"c1","command":{"name":"x","args":"hello"},"message":{"id":"m0"}}`))
	if rc != 0 {
		t.Fatalf("handler returned %d", rc)
	}
	if len(sent) != 1 || sent[0]["text"] != "got hello" || sent[0]["channel_id"] != "c1" {
		t.Fatalf("sent = %+v", sent)
	}
	if v, found, err := KVGet("last"); err != nil || !found || v != "hello" {
		t.Fatalf("kv = %q %v %v", v, found, err)
	}
}

func TestHostErrorsAreTyped(t *testing.T) {
	restore := SetTestHost(func(string, map[string]any) (any, *Error) {
		return nil, &Error{Code: "permission_denied", Message: "no"}
	})
	defer restore()
	_, err := SendMessage("c1", "x")
	if !IsCode(err, "permission_denied") {
		t.Fatalf("err = %v", err)
	}
}
