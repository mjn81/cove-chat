package config

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestPatchFileOnASingleFileMount(t *testing.T) {
	defer func() { renameFile = os.Rename }()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("[retention]\nmessages_days = 0\n"), 0600); err != nil {
		t.Fatal(err)
	}
	change := []Change{{Section: "retention", Key: "messages_days", Value: 30}}

	renameFile = func(from, to string) error { return &os.LinkError{Op: "rename", Old: from, New: to, Err: syscall.EBUSY} }
	if err := PatchFile(path, change); err != nil {
		t.Fatalf("a mounted config should be rewritten in place: %v", err)
	}
	got, _ := os.ReadFile(path)
	if !strings.Contains(string(got), "messages_days = 30") {
		t.Errorf("config not rewritten:\n%s", got)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".config-*.tmp")); len(left) != 0 {
		t.Errorf("temp files left behind: %v", left)
	}

	renameFile = func(from, to string) error { return &os.LinkError{Op: "rename", Old: from, New: to, Err: syscall.EACCES} }
	if err := PatchFile(path, change); err == nil {
		t.Error("any other rename failure must still be reported")
	}
}
