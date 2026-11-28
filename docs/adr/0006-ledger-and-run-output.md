# 6. Ledger transactions and bounded run output

The SQLite ledger and the run output files are read while runs are still writing them. These rules keep readers correct and bounded.

**Ledger**
- `Open` creates and migrates atomically; `OpenExisting` inspects a ledger without creating or migrating it (used by `doctor`).
- `WithImmediateTx` takes the write reservation (`_txlock=immediate`) before calling its function, even before the first write. The connection and any rows must not escape the callback.
- `CheckIdentity` refuses a scheduling pass if the database file was unlinked or replaced since it was opened.
- `EnqueueFire` reports whether a row was actually inserted and retries only primary-key collisions.
- `PreviousRun` skips queued, claimed and running rows, so it returns the last finished run whatever was enqueued after it.
- Timestamps are stored in UTC; offset timestamps from older rows are normalized on read.

**Run output**
- Output reads are bounded: `tail` reads at most the requested bytes and `LogTail` at most 64 KiB from the end, even while the runner appends.
- A following reader re-reads the run row before its final drain, so output written just before the terminal state is not lost.
- Logs open through `os.OpenRoot` on the runs directory, so a swapped run-directory symlink cannot redirect the read.
- `expect` matching streams the output file; there is no unbounded output buffer.
- Displayed errors are bounded (`ErrorText`), including echoed user input; the original error is kept for exit codes and `errors.Is`/`errors.As`.

**Worktrees**
- Cleanup removes only the exact `worktrees/<job>/<run>` path under this data directory. A worktree's own `.git` file identifies its repository even after `rm job`.
- `prune` reports the files and commits it would destroy; a commit is protected until it is reachable from a branch outside agentcron's run branches.
- A failed `git worktree add` is rolled back, including failures in post-checkout hooks. Containment of a future worktree is checked against its resolved existing ancestors.
