package db_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

func putPoll(t *testing.T, d *db.DB, channelID, id, sender string, s models.PollSettings) *models.Message {
	t.Helper()
	m := &models.Message{ID: id, ChannelID: channelID, SenderID: sender, Type: models.MessageTypePoll, Poll: &s, SentAt: time.Now().UTC()}
	if err := d.SetMessage(m); err != nil {
		t.Fatal(err)
	}
	return m
}

func vote(t *testing.T, d *db.DB, ch, msg, user string, opts ...int) db.PollVoteResult {
	t.Helper()
	res, err := d.SetPollVote(ch, msg, user, opts, time.Now())
	if err != nil {
		t.Fatalf("SetPollVote(%s %v): %v", user, opts, err)
	}
	return res
}

func pollOf(t *testing.T, d *db.DB, ch, msg, viewer string) *models.PollState {
	t.Helper()
	st, err := d.GetPollState(ch, msg, viewer, models.PollVotersShown, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestPolls_SingleChoiceReplacesAndRetracts(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 3})

	if r := vote(t, d, "c1", "m1", "u1", 0); !r.Changed || r.State.Counts[0] != 1 || r.State.TotalVoters != 1 {
		t.Fatalf("first vote = %+v", r)
	}
	if r := vote(t, d, "c1", "m1", "u1", 0); r.Changed {
		t.Fatalf("repeat vote changed something: %+v", r)
	}
	// Single choice: voting again replaces.
	r := vote(t, d, "c1", "m1", "u1", 2)
	if !r.Changed || !slices.Equal(r.State.Counts, []int{0, 0, 1}) || r.State.TotalVoters != 1 {
		t.Fatalf("replace = %+v", r)
	}
	vote(t, d, "c1", "m1", "u2", 2)
	st := pollOf(t, d, "c1", "m1", "u1")
	if !slices.Equal(st.Counts, []int{0, 0, 2}) || st.TotalVoters != 2 || !slices.Equal(st.MyVotes, []int{2}) || st.Closed {
		t.Fatalf("state = %+v", st)
	}
	if want := []string{"u1", "u2"}; !slices.Equal(st.Voters[2], want) || len(st.Voters[0]) != 0 {
		t.Fatalf("voters = %v", st.Voters)
	}
	// Retract.
	if r := vote(t, d, "c1", "m1", "u1"); !r.Changed || r.State.TotalVoters != 1 || len(r.MyVotes) != 0 {
		t.Fatalf("retract = %+v", r)
	}
	if r := vote(t, d, "c1", "m1", "u1"); r.Changed {
		t.Fatalf("retracting nothing changed something: %+v", r)
	}
	if st := pollOf(t, d, "c1", "m1", "u1"); len(st.MyVotes) != 0 || st.Counts[2] != 1 {
		t.Fatalf("after retract: %+v", st)
	}
	// A single-choice poll refuses several options and bad indexes.
	for _, bad := range [][]int{{0, 1}, {3}, {-1}, {1, 1}} {
		if _, err := d.SetPollVote("c1", "m1", "u3", bad, time.Now()); !errors.Is(err, db.ErrPollOption) {
			t.Errorf("options %v: err = %v, want ErrPollOption", bad, err)
		}
	}
}

func TestPolls_MultipleChoice(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 4, Multiple: true})
	vote(t, d, "c1", "m1", "u1", 3, 1)
	vote(t, d, "c1", "m1", "u2", 1)
	st := pollOf(t, d, "c1", "m1", "u1")
	if !slices.Equal(st.Counts, []int{0, 2, 0, 1}) || st.TotalVoters != 2 || !slices.Equal(st.MyVotes, []int{1, 3}) {
		t.Fatalf("state = %+v", st)
	}
	// Dropping one option keeps the other, a duplicate or out-of-range option is refused.
	vote(t, d, "c1", "m1", "u1", 1)
	if st := pollOf(t, d, "c1", "m1", "u1"); !slices.Equal(st.Counts, []int{0, 2, 0, 0}) {
		t.Fatalf("after drop: %+v", st)
	}
	if _, err := d.SetPollVote("c1", "m1", "u1", []int{1, 1}, time.Now()); !errors.Is(err, db.ErrPollOption) {
		t.Fatalf("duplicate option: %v", err)
	}
	if _, err := d.SetPollVote("c1", "m1", "u1", []int{0, 1, 2, 3, 4}, time.Now()); !errors.Is(err, db.ErrPollOption) {
		t.Fatalf("too many options: %v", err)
	}
}

func TestPolls_CloseAndClosedRefusesVotes(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 2})
	vote(t, d, "c1", "m1", "u1", 0)

	if _, err := d.ClosePoll("c1", "m1", "mallory", false, time.Now()); !errors.Is(err, db.ErrPollForbidden) {
		t.Fatalf("close by a stranger: %v", err)
	}
	if r, err := d.ClosePoll("c1", "m1", "admin", true, time.Now()); err != nil || !r.Changed || !r.State.Closed {
		t.Fatalf("close by admin: %+v %v", r, err)
	}
	if r, err := d.ClosePoll("c1", "m1", "alice", false, time.Now()); err != nil || r.Changed {
		t.Fatalf("closing twice: %+v %v", r, err)
	}
	for _, opts := range [][]int{{1}, {}} { // a vote and a retraction
		if _, err := d.SetPollVote("c1", "m1", "u1", opts, time.Now()); !errors.Is(err, db.ErrPollClosed) {
			t.Fatalf("vote %v on closed poll: %v", opts, err)
		}
	}
	if st := pollOf(t, d, "c1", "m1", "u1"); !st.Closed || st.Counts[0] != 1 {
		t.Fatalf("closed state = %+v", st)
	}

	// The creator closes a poll that never got a vote.
	putPoll(t, d, "c1", "m2", "alice", models.PollSettings{Options: 2})
	if r, err := d.ClosePoll("c1", "m2", "alice", false, time.Now()); err != nil || !r.Changed {
		t.Fatalf("close of an empty poll: %+v %v", r, err)
	}
	if !pollOf(t, d, "c1", "m2", "alice").Closed {
		t.Fatal("an empty poll did not stay closed")
	}
}

func TestPolls_CloseTime(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	closes := time.Now().Add(time.Hour).UTC()
	putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 2, ClosesAt: &closes})
	vote(t, d, "c1", "m1", "u1", 1)
	if _, err := d.SetPollVote("c1", "m1", "u1", []int{0}, closes.Add(time.Second)); !errors.Is(err, db.ErrPollClosed) {
		t.Fatalf("vote after the close time: %v", err)
	}
	st, err := d.GetPollState("c1", "m1", "u1", 10, closes.Add(time.Second))
	if err != nil || !st.Closed || st.Counts[1] != 1 {
		t.Fatalf("state after close time: %+v %v", st, err)
	}
}

func TestPolls_NotAPollAndMissingMessage(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putMessage(t, d, "c1", "text")
	if _, err := d.SetPollVote("c1", "text", "u", []int{0}, time.Now()); !errors.Is(err, db.ErrNotPoll) {
		t.Fatalf("vote on a text message: %v", err)
	}
	if _, err := d.SetPollVote("c1", "nope", "u", []int{0}, time.Now()); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("vote on a missing message: %v", err)
	}
	if _, err := d.ClosePoll("c1", "text", "s", true, time.Now()); !errors.Is(err, db.ErrNotPoll) {
		t.Fatalf("close of a text message: %v", err)
	}
}

func TestPolls_AnonymousNeverListsVoters(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 2, Anonymous: true})
	r := vote(t, d, "c1", "m1", "u1", 0)
	if r.State.Voters != nil {
		t.Fatalf("vote result lists voters: %+v", r.State)
	}
	vote(t, d, "c1", "m1", "u2", 1)
	// Not for a bystander, not for the creator, not for the voter: counts, and the viewer's own votes only.
	for _, viewer := range []string{"u1", "alice", "stranger"} {
		st := pollOf(t, d, "c1", "m1", viewer)
		if st.Voters != nil || st.TotalVoters != 2 || !slices.Equal(st.Counts, []int{1, 1}) {
			t.Fatalf("viewer %s: %+v", viewer, st)
		}
	}
	if st := pollOf(t, d, "c1", "m1", "alice"); len(st.MyVotes) != 0 {
		t.Fatalf("the creator sees votes that are not theirs: %+v", st)
	}
	if st := pollOf(t, d, "c1", "m1", "u2"); !slices.Equal(st.MyVotes, []int{1}) {
		t.Fatalf("own vote missing: %+v", st)
	}
}

func TestPolls_ConcurrentVotesAreNotLost(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 2})
	const n = 40
	var wg sync.WaitGroup
	errs := make(chan error, n*2)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Each user votes, and one user also races two selections against themself.
			if _, err := d.SetPollVote("c1", "m1", fmt.Sprintf("u%d", i), []int{i % 2}, time.Now()); err != nil {
				errs <- err
			}
		}()
	}
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := d.SetPollVote("c1", "m1", "same", []int{0}, time.Now()); err != nil {
				errs <- err
			}
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := d.SetPollVote("c1", "m1", "same", []int{1}, time.Now()); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent vote: %v", err)
	}
	st := pollOf(t, d, "c1", "m1", "same")
	if st.TotalVoters != n+1 {
		t.Fatalf("total voters = %d, want %d (a vote was lost or doubled)", st.TotalVoters, n+1)
	}
	if st.Counts[0]+st.Counts[1] != n+1 {
		t.Fatalf("counts %v do not add up to one vote per voter", st.Counts)
	}
}

func TestPolls_DeleteMessageRemovesVotes(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	m := putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 2})
	vote(t, d, "c1", "m1", "u1", 0)
	if err := d.DeleteMessage("c1", m.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := d.SetPollVote("c1", "m1", "u1", []int{0}, time.Now()); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("vote on a deleted poll: %v", err)
	}
	// Same id again (cannot happen with real ids, but proves no record is left behind): zero votes.
	putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 2})
	if st := pollOf(t, d, "c1", "m1", "u1"); st.TotalVoters != 0 {
		t.Fatalf("votes survived the delete: %+v", st)
	}

	// Deleting the whole channel's messages removes the votes too.
	vote(t, d, "c1", "m1", "u1", 1)
	if err := d.DeleteChannelMessages("c1"); err != nil {
		t.Fatal(err)
	}
	putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 2})
	if st := pollOf(t, d, "c1", "m1", "u1"); st.TotalVoters != 0 {
		t.Fatalf("votes survived the channel's deletion: %+v", st)
	}
}

func TestPolls_AttachPollsForAPage(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	a := putPoll(t, d, "c1", "m1", "alice", models.PollSettings{Options: 2})
	txt := &models.Message{ID: "m2", ChannelID: "c1", SenderID: "s", Type: models.MessageTypeText}
	if err := d.SetMessage(txt); err != nil {
		t.Fatal(err)
	}
	b := putPoll(t, d, "c1", "m3", "alice", models.PollSettings{Options: 3, Multiple: true})
	putPoll(t, d, "c2", "m1", "alice", models.PollSettings{Options: 2}) // another channel, same id
	vote(t, d, "c1", "m1", "u1", 1)
	vote(t, d, "c2", "m1", "u1", 0)
	vote(t, d, "c1", "m3", "u1", 0, 2)
	msgs := []*models.Message{b, txt, a}
	if err := d.AttachPolls("c1", "u1", msgs, 10, time.Now()); err != nil {
		t.Fatal(err)
	}
	if txt.PollState != nil {
		t.Fatalf("a text message got a poll state: %+v", txt.PollState)
	}
	if !slices.Equal(a.PollState.Counts, []int{0, 1}) || !slices.Equal(b.PollState.Counts, []int{1, 0, 1}) {
		t.Fatalf("states: %+v %+v", a.PollState, b.PollState)
	}
}
