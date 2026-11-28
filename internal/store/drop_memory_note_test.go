package store

import (
	"context"
	"testing"
	"time"
)

func TestUpgradeDropsMemoryNoteAndKeepsJobState(t *testing.T) {
	ctx := context.Background()
	path := scratchDB(t)
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("ALTER TABLE job_state ADD COLUMN memory_note TEXT NOT NULL DEFAULT ''; DELETE FROM schema_version WHERE version=6"); err != nil {
		t.Fatal(err)
	}
	if err = s.PutJobState(ctx, JobState{Name: "job", Approved: true, UpdatedAt: time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE job_state SET memory_note='old-key'"); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var n int
	if err = s.db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('job_state') WHERE name='memory_note'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("memory_note columns %d: %v", n, err)
	}
	states, err := s.JobStates(ctx)
	if err != nil || !states["job"].Approved {
		t.Fatalf("%+v %v", states, err)
	}
}
