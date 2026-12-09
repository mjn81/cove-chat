package main

import "testing"

func TestParseWindowBackground(t *testing.T) {
	c, ok := parseWindowBackground("244,239,230")
	if !ok || c.R != 244 || c.G != 239 || c.B != 230 || c.A != 255 {
		t.Fatalf("got %+v %v", c, ok)
	}
	for _, bad := range []string{"", "1,2", "1,2,3,4", "256,0,0", "-1,0,0", "a,b,c"} {
		if _, ok := parseWindowBackground(bad); ok {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestSavedWindowBackgroundDefaultsToTidewaterDark(t *testing.T) {
	t.Setenv("COVE_DATA_DIR", t.TempDir())
	if got := savedWindowBackground(); got != defaultWindowBackground {
		t.Fatalf("got %+v", got)
	}
}
