package main

import (
	"strings"
	"testing"
	"time"

	"github.com/ContractorKeith/agentcron/internal/clock"
)

func TestHumanNextAndRemove(t *testing.T) {
	isolate(t)
	if _, err := cli(t, "init"); err != nil {
		t.Fatal(err)
	}
	noon := clock.NewFake(time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC))
	if out, err := cliAt(t, noon, "next", "--schedule", "@daily", "--timezone", "UTC", "--count", "2"); err != nil || out != "2026-11-05T00:00:00Z\n2026-11-06T00:00:00Z\n" {
		t.Errorf("%q %v", out, err)
	}
	if _, err := cli(t, "add", "example", "--schedule", "@daily", "--timezone", "UTC", "--runner", "claude", "--prompt", "hi"); err != nil {
		t.Fatal(err)
	}
	if out, err := cliAt(t, noon, "next", "--count", "1"); err != nil || out != "2026-11-05T00:00:00Z  example\n" {
		t.Errorf("%q %v", out, err)
	}
	if out, err := cli(t, "rm", "example", "--dry-run"); err != nil || out != "Would remove example\n" {
		t.Errorf("%q %v", out, err)
	}
	if out, err := cli(t, "rm", "example"); err != nil || out != "Removed example\n" {
		t.Errorf("%q %v", out, err)
	}
}
func TestPinnedOutputUTC(t *testing.T) {
	isolate(t)
	local := clock.NewFake(time.Date(2026, 11, 4, 7, 0, 0, 0, time.FixedZone("EST", -5*3600)))
	if _, err := cli(t, "init"); err != nil {
		t.Fatal(err)
	}
	if _, err := cliAt(t, local, "add", "example", "--schedule", "@daily", "--runner", "claude", "--prompt", "hi"); err != nil {
		t.Fatal(err)
	}
	for _, command := range [][]string{{"show", "example"}, {"ls"}} {
		out, err := cliAt(t, local, append(command, "--json")...)
		if err != nil || !strings.Contains(out, `"updated_at":"2026-11-04T12:00:00Z"`) {
			t.Errorf("%s %v", out, err)
		}
	}
}
