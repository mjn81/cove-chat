package db_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

const (
	rxMaxEmoji   = models.MaxReactionsPerMessage
	rxMaxPerUser = models.MaxReactionsPerUser
)

func putMessage(t *testing.T, d *db.DB, channelID, id string) {
	t.Helper()
	if err := d.SetMessage(&models.Message{ID: id, ChannelID: channelID, SenderID: "s", Type: models.MessageTypeText, SentAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
}

func react(t *testing.T, d *db.DB, ch, msg, user, emoji string, add bool) db.ReactionResult {
	t.Helper()
	res, err := d.SetReaction(ch, msg, user, emoji, add, rxMaxEmoji, rxMaxPerUser)
	if err != nil {
		t.Fatalf("SetReaction(%s %s add=%v): %v", user, emoji, add, err)
	}
	return res
}

func TestReactions_AddRemoveAndAggregate(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putMessage(t, d, "c1", "m1")
	putMessage(t, d, "c1", "m2")

	if r := react(t, d, "c1", "m1", "u1", "👍", true); !r.Changed || r.Count != 1 {
		t.Fatalf("first add = %+v", r)
	}
	if r := react(t, d, "c1", "m1", "u1", "👍", true); r.Changed || r.Count != 1 {
		t.Fatalf("repeated add = %+v", r)
	}
	react(t, d, "c1", "m1", "u2", "👍", true)
	react(t, d, "c1", "m1", "u2", ":party:", true)
	if r := react(t, d, "c1", "m1", "u3", "🔥", false); r.Changed || r.Count != 0 {
		t.Fatalf("removing what is not there = %+v", r)
	}

	got, err := d.ListReactions("c1", "m1", "m2", "u2", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("messages with reactions = %v, want only m1", got)
	}
	m1 := got["m1"]
	if len(m1) != 2 || m1[0].Emoji != "👍" || m1[0].Count != 2 || !m1[0].Me || m1[1].Emoji != ":party:" || m1[1].Count != 1 || !m1[1].Me {
		t.Fatalf("m1 = %+v", m1)
	}
	if fmt.Sprint(m1[0].UserIDs) != "[u1 u2]" {
		t.Errorf("user ids = %v, want reaction order", m1[0].UserIDs)
	}
	if other, _ := d.ListReactions("c1", "m1", "m2", "u9", 10); other["m1"][0].Me {
		t.Error("me is true for a user who did not react")
	}
	if capped, _ := d.ListReactions("c1", "m1", "m1", "u9", 1); len(capped["m1"][0].UserIDs) != 1 || capped["m1"][0].Count != 2 {
		t.Errorf("user ids not capped while count stays complete: %+v", capped["m1"][0])
	}
	// Another channel's reactions never leak in, even for the same message id.
	putMessage(t, d, "c2", "m1")
	react(t, d, "c2", "m1", "u1", "😂", true)
	if g, _ := d.ListReactions("c1", "m1", "m1", "u1", 10); g["m1"][0].Emoji != "👍" || len(g["m1"]) != 2 {
		t.Errorf("channel isolation: %+v", g)
	}

	if r := react(t, d, "c1", "m1", "u1", "👍", false); !r.Changed || r.Count != 1 {
		t.Fatalf("remove = %+v", r)
	}
	react(t, d, "c1", "m1", "u2", "👍", false)
	react(t, d, "c1", "m1", "u2", ":party:", false)
	if keys := rawKeys(t, d, "rx:c1:"); len(keys) != 0 {
		t.Errorf("record of a message with no reactions left: %v", keys)
	}
}

func TestReactions_Limits(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putMessage(t, d, "c1", "m1")

	for i := 0; i < rxMaxPerUser; i++ {
		react(t, d, "c1", "m1", "u1", fmt.Sprintf("e%d", i), true)
	}
	if _, err := d.SetReaction("c1", "m1", "u1", "extra", true, rxMaxEmoji, rxMaxPerUser); !errors.Is(err, db.ErrReactionUserLimit) {
		t.Fatalf("4th emoji of one user = %v, want ErrReactionUserLimit", err)
	}
	// Joining an emoji others used also counts against the user's three.
	react(t, d, "c1", "m1", "u2", "other", true)
	if _, err := d.SetReaction("c1", "m1", "u1", "other", true, rxMaxEmoji, rxMaxPerUser); !errors.Is(err, db.ErrReactionUserLimit) {
		t.Fatalf("joining a 4th emoji = %v, want ErrReactionUserLimit", err)
	}
	// Freeing a slot lets the user react again.
	react(t, d, "c1", "m1", "u1", "e0", false)
	react(t, d, "c1", "m1", "u1", "other", true)

	// Fill the message up to 20 distinct emoji.
	d2 := openIdx(t)
	putMessage(t, d2, "c1", "m1")
	for i := 0; i < rxMaxEmoji; i++ {
		react(t, d2, "c1", "m1", fmt.Sprintf("user%d", i/rxMaxPerUser), fmt.Sprintf("e%d", i), true)
	}
	if _, err := d2.SetReaction("c1", "m1", "fresh", "e-new", true, rxMaxEmoji, rxMaxPerUser); !errors.Is(err, db.ErrReactionLimit) {
		t.Fatalf("21st distinct emoji = %v, want ErrReactionLimit", err)
	}
	if r := react(t, d2, "c1", "m1", "fresh", "e0", true); r.Count != 2 {
		t.Fatalf("joining an existing emoji on a full message = %+v", r)
	}
}

func TestReactions_MissingMessageAndCleanup(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	if _, err := d.SetReaction("c1", "ghost", "u1", "👍", true, rxMaxEmoji, rxMaxPerUser); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("reaction to a missing message = %v, want ErrNotFound", err)
	}
	putMessage(t, d, "c1", "m1")
	putMessage(t, d, "c1", "m2")
	putMessage(t, d, "c2", "m1")
	for _, m := range []string{"m1", "m2"} {
		react(t, d, "c1", m, "u1", "👍", true)
	}
	react(t, d, "c2", "m1", "u1", "👍", true)

	if err := d.DeleteMessage("c1", "m1"); err != nil {
		t.Fatal(err)
	}
	if keys := rawKeys(t, d, "rx:c1:"); len(keys) != 1 || keys[0] != "rx:c1:m2" {
		t.Fatalf("after deleting m1: %v", keys)
	}
	// A reaction can not be added once its message is gone.
	if _, err := d.SetReaction("c1", "m1", "u2", "👍", true, rxMaxEmoji, rxMaxPerUser); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("reaction to a deleted message = %v", err)
	}
	if err := d.DeleteChannelMessages("c1"); err != nil {
		t.Fatal(err)
	}
	if keys := rawKeys(t, d, "rx:"); len(keys) != 1 || keys[0] != "rx:c2:m1" {
		t.Fatalf("after deleting the channel's messages: %v", keys)
	}
}

// Many users toggling at once never lose a reaction and never pass a limit.
func TestReactions_ConcurrentToggles(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putMessage(t, d, "c1", "m1")

	// 1. 40 users add the same emoji at once: all 40 are kept.
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := d.SetReaction("c1", "m1", fmt.Sprintf("u%d", i), "👍", true, rxMaxEmoji, rxMaxPerUser); err != nil {
				t.Errorf("user %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
	got, _ := d.GetReactions("c1", "m1", "u0", 100)
	if len(got) != 1 || got[0].Count != 40 {
		t.Fatalf("after 40 concurrent adds: %+v", got)
	}

	// 2. 30 users each try a different new emoji at once: exactly rxMaxEmoji-1 fit next to the first one.
	var ok, limited int
	var mu sync.Mutex
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := d.SetReaction("c1", "m1", fmt.Sprintf("v%d", i), fmt.Sprintf("e%d", i), true, rxMaxEmoji, rxMaxPerUser)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, db.ErrReactionLimit):
				limited++
			default:
				t.Errorf("user %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
	got, _ = d.GetReactions("c1", "m1", "u0", 100)
	if len(got) != rxMaxEmoji || ok != rxMaxEmoji-1 || limited != 30-ok {
		t.Fatalf("distinct emoji = %d (ok %d, limited %d), want %d", len(got), ok, limited, rxMaxEmoji)
	}

	// 3. One user firing 10 different emoji at once gets exactly rxMaxPerUser of them.
	d2 := openIdx(t)
	putMessage(t, d2, "c1", "m1")
	ok = 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := d2.SetReaction("c1", "m1", "same", fmt.Sprintf("e%d", i), true, rxMaxEmoji, rxMaxPerUser); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			} else if !errors.Is(err, db.ErrReactionUserLimit) {
				t.Errorf("emoji %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
	if got, _ := d2.GetReactions("c1", "m1", "same", 100); ok != rxMaxPerUser || len(got) != rxMaxPerUser {
		t.Fatalf("one user's concurrent reactions: %d accepted, %d stored, want %d", ok, len(got), rxMaxPerUser)
	}

	// 4. Toggling the same reaction on and off from many goroutines ends consistent: count matches who is in.
	d3 := openIdx(t)
	putMessage(t, d3, "c1", "m1")
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < 10; n++ {
				_, _ = d3.SetReaction("c1", "m1", fmt.Sprintf("t%d", i), "🎉", n%2 == 0, rxMaxEmoji, rxMaxPerUser)
			}
		}()
	}
	wg.Wait()
	if got, _ := d3.GetReactions("c1", "m1", "t0", 100); len(got) != 0 {
		t.Fatalf("every user ended with the reaction removed, but %+v remains", got)
	}
}
