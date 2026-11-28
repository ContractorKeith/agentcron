package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ContractorKeith/agentcron/internal/app"
	"github.com/ContractorKeith/agentcron/internal/clock"
)

func TestGoldens(t *testing.T) {
	dir := isolate(t)
	t.Setenv("MDKB_ROOT", filepath.Join(dir, "kb"))
	local := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = local })
	if _, err := cli(t, "init"); err != nil {
		t.Fatal(err)
	}
	jobs, err := filepath.Glob("../../testdata/jobs/*.toml")
	if err != nil || len(jobs) == 0 {
		t.Fatal(jobs, err)
	}
	for _, src := range jobs {
		raw, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, "config", "agentcron", "jobs", filepath.Base(src)), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	now := clock.NewFake(time.Date(2026, 11, 4, 7, 0, 0, 0, time.FixedZone("EST", -5*3600)))
	if err = app.PauseJob(context.Background(), app.Options{}, now, "macro", true); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		at   clock.Clock
		args []string
	}{
		{"ls", now, []string{"ls"}},
		{"show-cron", now, []string{"show", "cron"}},
		{"show-macro", now, []string{"show", "macro"}},
		{"show-interval", now, []string{"show", "interval"}},
		{"show-once", now, []string{"show", "once"}},
		{"show-zoned", now, []string{"show", "zoned"}},
		{"next", now, []string{"next"}},
		{"next-spring", clock.NewFake(time.Date(2026, 3, 7, 12, 0, 0, 0, time.UTC)), []string{"next", "--schedule", "30 2 * * *", "--timezone", "America/New_York", "--count", "3"}},
		{"next-fall", clock.NewFake(time.Date(2026, 11, 1, 4, 0, 0, 0, time.UTC)), []string{"next", "--schedule", "30 1 * * *", "--timezone", "America/New_York", "--count", "3"}},
	}
	for _, c := range cases {
		out, err := cliAt(t, c.at, append(c.args, "--json")...)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		want, err := os.ReadFile(filepath.Join("../../testdata/golden", c.name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if out != string(want) {
			t.Errorf("golden mismatch: %s\n got: %s\nwant: %s", c.name, out, want)
		}
	}
}
