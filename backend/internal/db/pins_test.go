package db_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/db/engine"
)

func pinMsg(t *testing.T, d *db.DB, ch, msg, user string, pin bool, limit int) db.MessagePinResult {
	t.Helper()
	res, err := d.SetPin(ch, msg, user, pin, limit, time.Now())
	if err != nil {
		t.Fatalf("SetPin(%s %s pin=%v): %v", user, msg, pin, err)
	}
	return res
}

func pinnedIDs(t *testing.T, d *db.DB, ch string) []string {
	t.Helper()
	pins, err := d.ListPins(ch)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(pins))
	for _, p := range pins {
		ids = append(ids, p.MessageID)
	}
	return ids
}

func TestPins_PinUnpinAndOrder(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	for _, m := range []string{"m1", "m2", "m3"} {
		putMessage(t, d, "c1", m)
	}
	putMessage(t, d, "c2", "m1")

	if r := pinMsg(t, d, "c1", "m1", "alice", true, 50); !r.Changed || r.Pin.PinnedBy != "alice" || r.Pin.PinnedAt.IsZero() {
		t.Fatalf("first pin = %+v", r)
	}
	if r := pinMsg(t, d, "c1", "m1", "bob", true, 50); r.Changed || r.Pin.PinnedBy != "alice" {
		t.Fatalf("pinning a pinned message = %+v, want unchanged and still alice's", r)
	}
	pinMsg(t, d, "c1", "m3", "bob", true, 50)
	pinMsg(t, d, "c1", "m2", "alice", true, 50)
	pinMsg(t, d, "c2", "m1", "alice", true, 50)

	got := pinnedIDs(t, d, "c1")
	if len(got) != 3 || got[0] != "m2" || got[1] != "m3" || got[2] != "m1" {
		t.Fatalf("pins newest first = %v, want [m2 m3 m1]", got)
	}
	if r := pinMsg(t, d, "c1", "m3", "alice", false, 50); !r.Changed || r.Pin.PinnedBy != "bob" {
		t.Fatalf("unpin = %+v", r)
	}
	if r := pinMsg(t, d, "c1", "m3", "alice", false, 50); r.Changed {
		t.Fatalf("unpinning what is not pinned = %+v", r)
	}
	if got := pinnedIDs(t, d, "c1"); len(got) != 2 {
		t.Fatalf("after unpin = %v", got)
	}
	if got := pinnedIDs(t, d, "c2"); len(got) != 1 {
		t.Fatalf("other chat = %v", got)
	}
	if got := pinnedIDs(t, d, "none"); len(got) != 0 {
		t.Fatalf("chat without pins = %v", got)
	}
}

func TestPins_MissingMessageAndLimit(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	if _, err := d.SetPin("c1", "ghost", "u", true, 50, time.Now()); !errors.Is(err, engine.ErrNotFound) {
		t.Fatalf("pinning a missing message: %v, want not found", err)
	}
	for i := range 3 {
		putMessage(t, d, "c1", fmt.Sprintf("m%d", i))
	}
	pinMsg(t, d, "c1", "m0", "u", true, 2)
	pinMsg(t, d, "c1", "m1", "u", true, 2)
	if _, err := d.SetPin("c1", "m2", "u", true, 2, time.Now()); !errors.Is(err, db.ErrMessagePinLimit) {
		t.Fatalf("third pin with limit 2: %v, want ErrMessagePinLimit", err)
	}
	// Re-pinning one that is there is not "one more", and unpinning makes room.
	if r := pinMsg(t, d, "c1", "m1", "u", true, 2); r.Changed {
		t.Fatalf("repin = %+v", r)
	}
	pinMsg(t, d, "c1", "m0", "u", false, 2)
	pinMsg(t, d, "c1", "m2", "u", true, 2)
}

func TestPins_DeletingMessageRemovesPin(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	for _, m := range []string{"m1", "m2"} {
		putMessage(t, d, "c1", m)
		pinMsg(t, d, "c1", m, "u", true, 50)
	}
	if err := d.DeleteMessage("c1", "m1"); err != nil {
		t.Fatal(err)
	}
	if got := pinnedIDs(t, d, "c1"); len(got) != 1 || got[0] != "m2" {
		t.Fatalf("pins after deleting m1 = %v", got)
	}
	// Deleting an unpinned message leaves the pins alone.
	putMessage(t, d, "c1", "m3")
	if err := d.DeleteMessage("c1", "m3"); err != nil {
		t.Fatal(err)
	}
	if got := pinnedIDs(t, d, "c1"); len(got) != 1 {
		t.Fatalf("pins = %v", got)
	}
	// Clearing the whole chat drops every pin.
	if err := d.DeleteChannelMessages("c1"); err != nil {
		t.Fatal(err)
	}
	if got := pinnedIDs(t, d, "c1"); len(got) != 0 {
		t.Fatalf("pins after DeleteChannelMessages = %v", got)
	}
}

// Many writers pinning different messages at once can never push the chat over the cap, and every refused pin is
// reported as ErrMessagePinLimit rather than lost silently.
func TestPins_ConcurrentPinsRespectLimit(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	const limit, writers = 5, 20
	for i := range writers {
		putMessage(t, d, "c1", fmt.Sprintf("m%02d", i))
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, refused := 0, 0
	for i := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := d.SetPin("c1", fmt.Sprintf("m%02d", i), "u", true, limit, time.Now())
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, db.ErrMessagePinLimit):
				refused++
			default:
				t.Errorf("pin %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
	if got := pinnedIDs(t, d, "c1"); len(got) != limit || ok != limit || refused != writers-limit {
		t.Fatalf("pinned %d (ok=%d refused=%d), want exactly %d pinned", len(got), ok, refused, limit)
	}
}

// Pinning, unpinning and deleting the same message from different goroutines leaves a consistent record.
func TestPins_ConcurrentPinUnpinDelete(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	for round := range 10 {
		msg := fmt.Sprintf("r%d", round)
		putMessage(t, d, "c1", msg)
		var wg sync.WaitGroup
		for range 4 {
			wg.Add(2)
			go func() {
				defer wg.Done()
				_, _ = d.SetPin("c1", msg, "u", true, 50, time.Now())
			}()
			go func() {
				defer wg.Done()
				_, _ = d.SetPin("c1", msg, "u", false, 50, time.Now())
			}()
		}
		wg.Wait()
		pins := pinnedIDs(t, d, "c1")
		seen := map[string]int{}
		for _, id := range pins {
			seen[id]++
		}
		for id, n := range seen {
			if n != 1 {
				t.Fatalf("round %d: %s pinned %d times: %v", round, id, n, pins)
			}
		}
		if err := d.DeleteMessage("c1", msg); err != nil {
			t.Fatal(err)
		}
		for _, id := range pinnedIDs(t, d, "c1") {
			if id == msg {
				t.Fatalf("round %d: pin of a deleted message survived", round)
			}
		}
	}
}
