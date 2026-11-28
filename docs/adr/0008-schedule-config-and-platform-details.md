# 8. Schedule, config and platform details

Small rules that each looked wrong once and were kept on purpose.

**Schedules and config**
- `config.toml` is found by flag, then env, then XDG; paths overlay in the same order. The config directory stays with the source that found it; only `data_dir` can come from the file.
- Cron expressions must have exactly five fields. `cron.ParseStandard` would also accept a `TZ=`/`CRON_TZ=` prefix; agentcron rejects it because the job's `timezone` is the only authority.
- Interval schedules align to the job's persisted first-seen anchor.
- On a DST fall-back, a repeated wall time is detected by comparing offsets around the transition.
- The daemon loop wakes on reload or the next fire, capped at 30 s.

**Service files**
- systemd `Environment=` does not do command-line `$` expansion, so only `%` is escaped there.
- On uninstall the unit file is removed before the final `daemon-reload`.

**Interfaces**
- The MCP server serializes write tools; read tools never wait on another tool's file IO. Results carry explicit structured content so CLI arrays stay arrays.
- The scheduling refusal message is shared verbatim by the CLI and MCP.
- The TUI strips terminal control sequences from log output and user-controlled fields. Its footer stays fixed and every frame fits the terminal, down to tiny windows; all five job fields fit at 60 columns, and abbreviated run IDs keep their random suffix.

**Scripts**
- Shell scripts stay Bash 3.2 compatible for macOS: no `mapfile`, no `${var,,}`, no associative arrays.
- With `-trimpath`, Go leaves linker flags out of build info, so the release dry run checks the embedded tag in the binary instead.
- `update-formula.sh` reads the trailing `# darwin_arm64`-style markers in the formula to pair each hash with its platform. Those markers are data, not comments, and it rejects missing or duplicate assets.
- `accept.sh` keeps MCP stdin open briefly after the last request: EOF cancels in-flight SDK requests before responses are written.
