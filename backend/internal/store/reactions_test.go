package store

import "testing"

func TestValidReactionEmoji(t *testing.T) {
	good := []string{"👍", "❤️", "😂", "🙏🏽", "🇮🇷", "👨‍👩‍👧‍👦", "1️⃣", "#️⃣", "©️", "⭐", ":party:", ":a_b_9:", "🏴󠁧󠁢󠁥󠁮󠁧󠁿"}
	bad := []string{"", "a", "abc", "1", "hello", " ", "👍 ", "👍\n", ":x:", ":Party:", ":party", "party:", "\u200d", "\ufe0f", "👍👍👍👍👍👍👍👍👍👍👍👍👍👍👍👍👍", "٣", "<b>", "\u202e👍", "漢"}
	for _, e := range good {
		if !ValidReactionEmoji(e) {
			t.Errorf("%q should be valid", e)
		}
	}
	for _, e := range bad {
		if ValidReactionEmoji(e) {
			t.Errorf("%q should be invalid", e)
		}
	}
}
