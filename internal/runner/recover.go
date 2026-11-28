package runner

import (
	"context"
	"github.com/ContractorKeith/agentcron/internal/clock"
	"github.com/ContractorKeith/agentcron/internal/jobs"
	"github.com/ContractorKeith/agentcron/internal/store"
	"time"
)

func RecoverClaimed(ctx context.Context, j jobs.Job, r *store.Run) error {
	kept, err := rollbackWorktree(ctx, j, *r)
	r.Kept = kept
	return err
}

func TeardownGroup(pid int, c clock.Clock, grace time.Duration) { teardownGroup(pid, c, grace) }
