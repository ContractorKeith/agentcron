package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCountsCommentsButNotDirectivesOrStrings(t *testing.T) {
	goSrc := "package p\n\n//go:generate echo\n// doc\nvar s = \"// not a comment\" // trailing\n"
	got, err := comments("p.go", []byte(goSrc))
	if err != nil || len(got) != 2 || got[0].Line != 4 || got[1].Line != 5 {
		t.Fatalf("go comments = %+v, %v", got, err)
	}
	shSrc := "#!/usr/bin/env bash\n# own line\necho '# quoted' \"a # b\" # trailing\nn=$#\n"
	got, _ = comments("s.sh", []byte(shSrc))
	if len(got) != 2 || got[0].Line != 2 || got[1].Line != 3 || got[1].Text != "# trailing" {
		t.Fatalf("shell comments = %+v", got)
	}
}

func TestRatchetRefusesGrowthAndStaleBaseline(t *testing.T) {
	t.Chdir(t.TempDir())
	write := func(name, body string) {
		if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.go", "package a\n// one\n// two\n")
	files := []string{"a.go"}
	if err := run(new(strings.Builder), files, false, false); err == nil || !strings.Contains(err.Error(), "banned") {
		t.Fatalf("new comments passed: %v", err)
	}
	write(baselineFile, "2 a.go\n")
	if err := run(new(strings.Builder), files, false, false); err != nil {
		t.Fatal(err)
	}
	write("a.go", "package a\n// one\n")
	if err := run(new(strings.Builder), files, false, false); err == nil || !strings.Contains(err.Error(), "-update") {
		t.Fatalf("stale baseline passed: %v", err)
	}
	if err := run(new(strings.Builder), files, true, false); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(".", baselineFile))
	if string(raw) != "1 a.go\n" {
		t.Fatalf("baseline = %q", raw)
	}
}
