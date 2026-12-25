---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-25-T-6051
task: T-6051
role: orchestrator
model: opus
started: 2026-12-25 07:14
finished: null
outcome: verify
commits: ["64294459"]
labels: {}
---

# Run: Bonsai's own repo on base 1.4.0 and workflow 1.3.0

> Times UTC (`bonsai now`).

## Log

- The director: "done". Tags read back: `base-v1.4.0` at `cf9f28e5`, the workflow repo's `v1.3.0` at `81007ed`.
- `bonsai pack set --all --json`: loosening [], runs_code [], own_hooks [], conflicts []; fingerprint `79f33e8f...`. Applied with
  `--yes --expect`, exit 0. `bonsai check` no findings; `go vet ./...` and `go test ./...` exit 0 (37 packages). Committed `64294459`.
- The other four projects previewed (ZEN, the studio, ZenGarden-AI-API, LinkSink): no loosening, no code, no hook line, no
  conflict in any; their lines are the director's to run.
- **2026-12-25 07:17** Waiting: the marketplace is now `bonsai-bonsai-d145918c`, registered by the next Claude Code session in this checkout;
  then `bonsai update` installs both plugins. T-6052 (changelog, README's pin) goes on meanwhile.
