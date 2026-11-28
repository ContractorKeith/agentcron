# 4. Signal a process only after proving its identity

A run's process group leader is recorded with its PID and its observed start time (`proc_start`), and the daemon owner with its PID and start time. agentcron signals a group only when the live process still matches both. A PID alone is never trusted: PIDs are recycled, and a recycled leader must be refused. This costs a `ps` call per check and buys no signal ever reaching an unrelated process.

- Start times come from `ps -o lstart` on both Linux and macOS (macOS has no `/proc`). `lstart` has one-second precision, so identity is equality of the recorded and observed start.
- If the start time cannot be read at launch (three tries), the just-started child is torn down while it is still unreaped and the run fails. Cancel and reconcile never signal a run with no recorded start time; reconcile marks such a run `unknown`.
- The owner check runs `/bin/ps`, not `ps` from PATH, because a job may run with a restricted PATH. The leader check uses `ps` from PATH and falls back to `/bin/ps` when PATH has none.
- A leader that has exited while other members of its group remain is still safe to signal: its PID cannot be reused while it remains a process group ID. Teardown drains those descendants with a bounded TERM grace, then KILL, even after the leader has been reaped.
- Reconciliation never adopts an orphaned run. It tears down only a group whose identity matches the ledger, and otherwise marks the run `unknown` (ADR 0003).
- Claimed runs (setup not yet launched) are cancelled by their owner. A canceller never signals the owner's PID; it leaves a cancel marker the owner watches.
- `daemon.Holder` and `daemon.Wake` read the lock file's owner identity without taking the lock or competing for its lease, so `doctor`, the TUI and `enqueue` cannot disturb a running daemon.
- When a process exit and a shutdown or timeout arrive together, the exit wins: the run records what actually happened.
- Run finalization uses a context detached from the caller's cancellation, so the ledger row is always written.
- A one-pass `tick` waits for every runner goroutine before it exits. `run --no-wait` is launched by the CLI as a detached worker before reaching that path, and the worker's runner does not inherit the daemon lock descriptor.
