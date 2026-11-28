---
name: delete-comment
description: Audit and delete code comments in agentcron, moving decisions into ADRs and filing issues for shortcuts the comments excuse, then lower the comment ratchet. Use for '/delete-comment', 'purge comments', 'lower the comment baseline', or when commentlint fails on a new comment.
---

# delete-comment

agentcron bans code comments. `scripts/commentlint` counts them per file against
`.comment-baseline`; the count may only go down. This skill drives the count to zero.

## 1. Inventory

```bash
go run ./scripts/commentlint -list            # every counted comment, file:line: first line
go run ./scripts/commentlint -list | grep internal/runner   # or narrow to one area
```

Read each comment with the code around it (at least the function it sits in). Optional
argument: a path prefix to limit the pass.

## 2. Categorise each comment

| Category | Test | Action |
|---|---|---|
| Tautology | Repeats the name, signature or next lines; or repeats AGENTS.md / an ADR | Delete |
| Stale | Names a milestone, function, flag or behaviour that no longer matches the code | Delete |
| Excuse | Explains why a hack, test seam, magic number, dead write or weak fallback is "fine" | Delete and file an issue to fix the code |
| Decision Record | A non-obvious constraint someone would otherwise "fix" and break (platform quirk, ordering, race, safety rule) | Move into an ADR, then delete |

Verify before you file: grep that the excused code really is what the comment says (for
example, a column that is written but never read). A Decision Record must be true of the
current code; check it, and fix the wording in the ADR if the comment was imprecise.

Not comments, never delete: Go directives (`//go:embed`, `//go:build`, `//nolint`), the
shebang, `# frozen_string_literal:`, and the `# <os>_<arch>` markers in
`packaging/homebrew/agentcron.rb`, which `update-formula.sh` reads as data (baselined).

## 3. Act

- **ADRs**: add the decision to the existing `docs/adr/` file for its area, or a new
  `NNNN-short-title.md` (format: `# N. Title`, one paragraph of decision and trade-off,
  then bullets). Areas so far: 0004 process identity, 0005 job writes, 0006 ledger and
  output, 0007 mdkb, 0008 schedule/config/platform, 0009 test hygiene. Update the ADR list
  in AGENTS.md Pointers when you add a file.
- **Issues**: one per excuse, label `comment-excuse`:
  `gh issue create -R ContractorKeith/agentcron -l comment-excuse -t "<fix>" -b "<what the comment excused, file:line at <sha>, the fix, done-when>"`.
- **Delete**: remove whole comment-only lines; for a trailing comment, keep the code.
  Then `gofmt -w` the touched Go files.

## 4. Ratchet and gate

```bash
go run ./scripts/commentlint -update   # lowers .comment-baseline; refuses if any file grew
bash scripts/accept.sh                 # full gate; runs commentlint too
```

Raising a baseline count is never done by `-update`; it needs a hand edit a reviewer sees.

## 5. Report

PR body: table of every comment (file:line, category, destination: deleted / ADR NNNN /
issue #N), the lines shed, and what is still in the baseline and why.
