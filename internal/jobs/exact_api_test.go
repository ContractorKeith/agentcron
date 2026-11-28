package jobs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestExactNamesThroughJobAPIs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "morning.toml")
	raw := []byte("schedule = '@daily'\nrunner = 'command'\ncommand = ['cat']\nprompt = 'hi'\n")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Parallel()
	apfs := jobDir{path: dir, list: func(string) ([]os.DirEntry, error) { return []os.DirEntry{fakeEntry{name: "Morning.toml"}}, nil }}
	exists, err := apfs.exists("morning")
	if err != nil || exists {
		t.Errorf("exists=%v err=%v", exists, err)
	}
	for _, checkPrompt := range []bool{true, false} {
		if _, err := apfs.read("morning", checkPrompt); !errors.Is(err, os.ErrNotExist) {
			t.Error(err)
		}
	}
	if err := apfs.checkAvailable("morning"); err == nil || errors.Is(err, os.ErrExist) {
		t.Errorf("case variant not reported: %v", err)
	}
	if err := apfs.remove("morning"); !errors.Is(err, os.ErrNotExist) {
		t.Error(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(raw) {
		t.Fatal("case variant modified", err)
	}
}
