# 7. mdkb integration details

How agentcron talks to mdkb (ADR 0002), and why.

- New jobs default to `memory = true` only when the configured mdkb binary is present. The binary is resolved from configuration first, then PATH; a configured binary that is missing wins over one on PATH.
- Helper calls are time-bounded and run in their own process group, which is killed on cancellation.
- Claude and Codex runs get runner flags injecting the mdkb MCP server; `command` runs get only the memory environment (`AGENTCRON_MEMORY_NOTE`, `MDKB_ROOT`).
- The server allowance is merged into the job's existing Claude flags, so a repeated option cannot replace the job's permissions or the injected allowance (ADR 0003). If the job names its own MCP configuration, agentcron preserves it.
- Codex overrides are encoded with the TOML encoder, not Go quoting: their escapes differ for control characters.
- `mdkb new` caps slugs at 40 characters, collapses dashes and trims a trailing dash. agentcron refuses a job name that mdkb would rewrite rather than create a differently named note.
- `memory` prints an existing note without bootstrapping or modifying the KB.
