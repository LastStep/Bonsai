---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-22-T-6047
task: T-6047
role: orchestrator
model: opus
started: 2026-12-22 07:35
finished: null
outcome: running
commits: []
labels: {}
---

# Run: Bonsai's own repo on base 1.3.0 and workflow 1.2.0

> Times UTC (`bonsai now`).

## Log

- **2026-12-22 07:35** T-6047 written at `todo`, then moved by `bonsai task move`.
- **2026-12-22 07:38** `bonsai pack set --all --json`: loosening [], runs_code [], own_hooks [], conflicts []; base `51beae88 ->
  084e6273`, workflow `205b6f51 -> 180efede`; fingerprint `acd961ad...`. Applied with `--yes --expect`, exit 0; the lock
  `written_by` 1.2.0, so the date check starts at this commit. `bonsai check` no findings; `go vet` and `go test ./...`
  exit 0 (37 packages). Committed `2668b371`. Plugins waiting: the marketplace is now `bonsai-bonsai-86c9c7ef`, registered by
  the next Claude Code session in this checkout; then `bonsai update` installs them and `/reload-plugins` loads them.

## Processes left running

