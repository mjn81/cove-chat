//go:build windows || linux

package tray

import "testing"

func TestRelabelRenamesRowsInOrderAndSkipsSeparators(t *testing.T) {
	rows := Options{ShowLabel: "Open Cove", Toggles: []Toggle{{Label: "a"}, {Label: "b"}}, QuitLabel: "Quit Cove"}.entries()
	relabel(rows, Labels{Show: "Cove'u aç", Toggles: []string{"Tepside çalış", ""}, Quit: "Cove'dan çık"})
	var got []string
	for _, r := range rows {
		if !r.sep {
			got = append(got, r.label)
		}
	}
	want := []string{"Cove'u aç", "Tepside çalış", "b", "Cove'dan çık"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d = %q, want %q", i, got[i], want[i])
		}
	}
}
