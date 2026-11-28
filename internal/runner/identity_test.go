package runner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ContractorKeith/agentcron/internal/store"
)

func TestRunWithoutLaunchIdentityFailsAndTearsDown(t *testing.T) {
	x, j := setup(t)
	t.Setenv("FAKE_MODE", "ignore-term")
	if e := os.WriteFile(filepath.Join(x.DataDir, "bin", "ps"), []byte("#!/bin/sh\nexit 1\n"), 0700); e != nil {
		t.Fatal(e)
	}
	r, e := store.NewRun(j.Name, "manual", x.Clock.Now())
	if e != nil {
		t.Fatal(e)
	}
	if e = x.DB.CreateRun(context.Background(), r); e != nil {
		t.Fatal(e)
	}
	got, _ := x.Run(context.Background(), j, r, true)
	if got.State != "failed" || !strings.Contains(got.Error, "record process identity") || got.ProcStart != nil {
		t.Fatalf("%+v", got)
	}
	if got.PID != nil && syscall.Kill(-*got.PID, 0) != syscall.ESRCH {
		t.Fatalf("process group %d survived", *got.PID)
	}
}

func TestIdentityLiveRequiresRecordedStart(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	pid := cmd.Process.Pid
	r := store.Run{State: "running", PID: &pid}
	if identityLive(r) {
		t.Fatal("signalled a run with no recorded start time")
	}
	start, err := ProcessStart(pid)
	if err != nil {
		t.Fatal(err)
	}
	r.ProcStart = &start
	if !identityLive(r) {
		t.Fatal("refused a matching identity")
	}
	later := start.Add(time.Second)
	r.ProcStart = &later
	if identityLive(r) {
		t.Fatal("signalled a recycled identity")
	}
}
