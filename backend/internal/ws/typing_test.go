package ws

import (
	"testing"
	"time"
)

func TestAllowTyping_RateLimitPerUserAndChannel(t *testing.T) {
	t.Parallel()
	h := &Hub{}
	now := time.Now()
	if !h.allowTyping("u1", "c1", now) {
		t.Fatal("the first event must pass")
	}
	if h.allowTyping("u1", "c1", now.Add(typingMinInterval-time.Millisecond)) {
		t.Error("an event inside the interval must be dropped")
	}
	if !h.allowTyping("u1", "c2", now) || !h.allowTyping("u2", "c1", now) {
		t.Error("another channel or user has its own allowance")
	}
	if !h.allowTyping("u1", "c1", now.Add(typingMinInterval)) {
		t.Error("an event after the interval must pass")
	}
}

func TestAllowTypingStop_OnlyAfterTyping(t *testing.T) {
	t.Parallel()
	h := &Hub{}
	now := time.Now()
	if h.allowTypingStop("u1", "c1", now) {
		t.Error("a stop with no typing before it must be dropped")
	}
	h.allowTyping("u1", "c1", now)
	if !h.allowTypingStop("u1", "c1", now.Add(time.Second)) {
		t.Error("a stop right after typing must pass")
	}
	if h.allowTypingStop("u1", "c1", now.Add(time.Second)) {
		t.Error("a second stop must be dropped")
	}
	if !h.allowTyping("u1", "c1", now.Add(time.Second)) {
		t.Error("typing right after a stop must pass at once")
	}
}
