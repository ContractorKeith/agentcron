# 5. Job definition writes are atomic and case-exact

Job TOML files (ADR 0001) are written so a reader only ever sees a complete definition, and names behave the same on case-sensitive and case-insensitive disks.

- `Write` publishes through a temporary file in the same directory and `rename`; `Create` publishes only if the name does not already exist.
- `CheckAvailable` rejects an exact name collision and a case variant (`Morning` vs `morning`) before both a dry run and a real create. Lookups compare against the directory listing, not `stat`: on APFS the lowercase path is readable while the real entry is `Morning.toml`, and every API honours the listed name.
- Creation provenance (`created_by`) is set by the interface that created the job (CLI, MCP), never taken from caller-supplied TOML.
- An invalid definition can still be removed with `rm`.
- `ReadForRun` defers prompt-file checks to preflight, so a missing prompt file produces a `blocked_config` ledger row instead of disappearing as a usage error.
- Syncing definitions into SQLite keeps pause, approval and interval anchors, and keeps a cursor the scheduler advanced concurrently. A hand-added definition for an orphaned job clears the orphan flag and keeps the original anchor.
