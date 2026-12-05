package main

import (
	"testing"
	"time"
)

func TestDeliveryIsCountedOncePerUser(t *testing.T) {
	tr := &tracker{seen: map[int64]bool{}, failed: map[int]bool{}, firstSeq: 1}
	tr.sentAt = timesFor(1, 2)
	// A frame that carries the same message twice (text and formatted text) counts once per user.
	tr.deliver(0, []byte(`{"body":"bm-000000001-xx","html":"bm-000000001-xx"}`))
	tr.deliver(1, []byte(`bm-000000001-`))
	tr.deliver(0, []byte(`bm-000000001- bm-000000002-`))
	// Unknown messages (an earlier step) are ignored.
	tr.deliver(0, []byte(`bm-000000009-`))
	if n := len(tr.latencies()); n != 3 {
		t.Fatalf("deliveries = %d, want 3", n)
	}
	// A message whose send failed does not count, even if it arrived.
	tr.fail(1, "timeout")
	if n := len(tr.latencies()); n != 1 {
		t.Fatalf("deliveries after a failed send = %d, want 1", n)
	}
}

func TestPercentile(t *testing.T) {
	v := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if percentile(v, 0.5) != 5 || percentile(v, 0.95) != 10 || percentile(nil, 0.5) != 0 {
		t.Fatal(percentile(v, 0.5), percentile(v, 0.95))
	}
}

func TestSustained(t *testing.T) {
	good := Step{OfferedRate: 10, AchievedRate: 10, Sent: 300, Delivered: 1, P95ms: 50}
	if !sustained(good) {
		t.Fatal("good step rejected")
	}
	for name, change := range map[string]func(*Step){
		"slow":    func(s *Step) { s.P95ms = 2500 },
		"missing": func(s *Step) { s.Delivered = 0.9 },
		"errors":  func(s *Step) { s.SendErrors = 10 },
		"behind":  func(s *Step) { s.AchievedRate = 8 },
	} {
		s := good
		change(&s)
		if sustained(s) {
			t.Errorf("%s step accepted", name)
		}
	}
}

func timesFor(ids ...int) map[int]time.Time {
	m := map[int]time.Time{}
	for _, id := range ids {
		m[id] = time.Now()
	}
	return m
}
