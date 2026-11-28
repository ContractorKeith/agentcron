# 9. Test process hygiene

Tests start real processes (fakes, git, the binary itself). These rules keep them from leaking processes or touching real data, on both Linux and macOS.

- `scripts/accept.sh` is the one acceptance: worker, reviewer and CI run the same script. Keep it under a minute.
- Test commands run in their own process group, killed on deadline, so compiler or fake descendants cannot escape cleanup. Every test joins the goroutines and processes it starts, even when an assertion fails.
- On Linux the runner tests make themselves a child subreaper so orphaned grandchildren can be reaped before assertions; on macOS launchd reaps them, so tests wait for that instead.
- The fake runner that ignores TERM keeps its parent alive to reap the child and never forwards signals. Fakes replace inherited environment values rather than duplicating them.
- Tests that move HOME into a scratch fixture keep the Go build and module caches pointed at the real ones.
- Paths are exercised through a symlink alias on every platform, because macOS `/var` is an alias of `/private/var`.
- Cold-start latency is modelled explicitly: the Mac's first exec of a fresh binary takes about 190 ms.
- Where a scheduler test needs a real timer, it is only a deadlock guard; the scheduler's fake clock never advances on its own.
- Docs tests pin facts (PLAN status equals AGENTS status, a status line exists), never wording.
