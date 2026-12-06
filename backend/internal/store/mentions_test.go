package store

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"cove/backend/internal/models"
)

func members(n, adminIdx int) []*models.UserChannel {
	var out []*models.UserChannel
	for i := 0; i < n; i++ {
		role := models.RoleMember
		if i == adminIdx {
			role = models.RoleAdmin
		}
		out = append(out, &models.UserChannel{UserID: fmt.Sprintf("u%d", i), Role: role, Status: models.StatusActive})
	}
	return out
}

func TestSanitizeMentions_MembersOnlyDedupeAndSelf(t *testing.T) {
	t.Parallel()
	m := members(4, -1)
	got := SanitizeMentions(m, "u0", []string{"u1", "ghost", "u0", "u1", "u2"}, false, false)
	if !reflect.DeepEqual(got.Mentions, []string{"u1", "u2"}) {
		t.Fatalf("mentions = %v", got.Mentions)
	}
	if got.Everyone || got.Here {
		t.Fatal("flags must stay off when not requested")
	}
}

func TestSanitizeMentions_CapsTheIDList(t *testing.T) {
	t.Parallel()
	m := members(models.MaxMentionsPerMessage+20, -1)
	var ids []string
	for _, u := range m[1:] {
		ids = append(ids, u.UserID)
	}
	got := SanitizeMentions(m, "u0", ids, false, false)
	if len(got.Mentions) != models.MaxMentionsPerMessage {
		t.Fatalf("kept %d ids, want %d", len(got.Mentions), models.MaxMentionsPerMessage)
	}
}

func TestSanitizeMentions_EveryoneAndHerePermission(t *testing.T) {
	t.Parallel()
	small := members(models.MentionAllMaxMembers, -1)
	if g := SanitizeMentions(small, "u1", nil, true, true); !g.Everyone || !g.Here {
		t.Errorf("anyone may use them in a chat of %d: %+v", len(small), g)
	}
	big := members(models.MentionAllMaxMembers+1, 3) // u3 is an admin
	if g := SanitizeMentions(big, "u1", nil, true, true); g.Everyone || g.Here {
		t.Errorf("a plain member must not in %d members: %+v", len(big), g)
	}
	if g := SanitizeMentions(big, "u3", nil, true, false); !g.Everyone || g.Here {
		t.Errorf("an admin may, and only what was asked: %+v", g)
	}
	if g := SanitizeMentions(big, "stranger", nil, true, true); g.Everyone || g.Here {
		t.Errorf("a non-member must not: %+v", g)
	}
	if !CanMentionAll(models.RoleOwner, 1000) || CanMentionAll(models.RoleMember, 11) || !CanMentionAll(models.RoleMember, 2) {
		t.Error("CanMentionAll rule")
	}
}

func TestMentionRecipients(t *testing.T) {
	t.Parallel()
	m := members(5, -1)
	online := func(id string) bool { return id == "u2" || id == "u4" }

	named := &models.Message{SenderID: "u0", Mentions: []string{"u3", "u0"}}
	if got := MentionRecipients(m, named, online); !reflect.DeepEqual(got, []string{"u3"}) {
		t.Errorf("named = %v", got)
	}
	all := &models.Message{SenderID: "u0", MentionEveryone: true}
	if got := MentionRecipients(m, all, online); !reflect.DeepEqual(got, []string{"u1", "u2", "u3", "u4"}) {
		t.Errorf("everyone = %v", got)
	}
	here := &models.Message{SenderID: "u4", MentionHere: true, Mentions: []string{"u1"}}
	if got := MentionRecipients(m, here, online); !reflect.DeepEqual(got, []string{"u1", "u2"}) {
		t.Errorf("here (sender excluded, plus the named) = %v", got)
	}
	if got := MentionRecipients(m, &models.Message{SenderID: "u0"}, online); len(got) != 0 {
		t.Errorf("no mentions = %v", got)
	}
}

func TestShouldNotifyMention(t *testing.T) {
	t.Parallel()
	now := time.Now()
	muted := &models.UserChannel{MutedUntil: now.Add(time.Hour)}
	open := &models.UserChannel{}
	cases := []struct {
		name string
		uc   *models.UserChannel
		kind MentionKind
		all  bool
		want bool
	}{
		{"direct while muted", muted, MentionDirect, false, true},
		{"everyone while muted, default", muted, MentionAll, false, false},
		{"everyone while muted, setting on", muted, MentionAll, true, true},
		{"everyone unmuted", open, MentionAll, false, true},
		{"plain while muted", muted, MentionNone, true, false},
		{"plain unmuted", open, MentionNone, false, true},
		{"no membership", nil, MentionAll, false, true},
	}
	for _, c := range cases {
		if got := ShouldNotifyMention(c.uc, c.kind, c.all, now); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if !ShouldNotifyChannel(muted, true, now) || ShouldNotifyChannel(muted, false, now) {
		t.Error("ShouldNotifyChannel mention bypass")
	}
}

func TestMentionKindFor(t *testing.T) {
	t.Parallel()
	if MentionKindFor(&models.Message{Mentions: []string{"a"}, MentionEveryone: true}, "a") != MentionDirect {
		t.Error("direct wins")
	}
	if MentionKindFor(&models.Message{MentionHere: true}, "a") != MentionAll {
		t.Error("here is all")
	}
	if MentionKindFor(&models.Message{Mentions: []string{"b"}}, "a") != MentionNone {
		t.Error("none")
	}
}
