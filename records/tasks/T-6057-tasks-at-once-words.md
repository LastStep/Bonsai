---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6057
title: "Tasks at once, stage 4: base 1.5.0, workflow 1.4.0, the spec, docs and changelog"
status: done
lane: null
done_when:
  - "base's task, message and operating-bonsai skills and workflow's orchestrate, lanes and session-start say how to run several tasks at once; no text says one task runs at a time"
  - "base reads 1.5.0 and workflow 1.4.0, needing base 1.5.0; both packs' checks pass"
  - "the spec, docs, reference page and CHANGELOG match what was built; the ladder green at the branch's HEAD"
depends_on: [T-6056]
blocked_by: null
created: 2026-12-26
started: 2026-12-28
finished: 2026-12-28
labels:
  bonsai.ladder: []
  bonsai.allows: ["packs/base/bonsai/pack.yaml", "design/bonsai-spec.md", "design/contract.md"]
  bonsai.wants: []
  bonsai.branch: t-6057-tasks-at-once-words
  workflow.model: opus
---

# Tasks at once, stage 4: base 1.5.0, workflow 1.4.0, the spec, docs and changelog

A stage of T-6053, built as records/plans/P-T-6053.md (approved by the director 2026-12-26) says; its section is this stage's
brief. Lands with the other stages as one batch.

## Notes

`design/contract.md` is granted for stage 1's change (T-6054), which this branch stands on: rung 0 judges the whole
branch against `main`, and refused stage 2 for it. This stage's own commits change nothing in it.

From T-6059 (BUG-165): two texts still say a stop goes by the tied brief alone. Say it goes by the agent's own task too:
the `stopped` row in `internal/guard/rules.go` (with `docs/reference/lists.md` regenerated), and the help and output of
`cmd/bonsai/stop.go` ("An agent that tied no brief goes on").

From T-6056: `formats/schemas/agents.schema.json` still describes an agent's task as its tied brief's (a `formats/` change
goes with its manifest); the comment on `rung0Next` in `internal/ladder/kinds.go` names only `bonsai check`'s step, and the
branch's is there too; `docs/features.md` lines 59, 121 and 122 say two running tasks grant nothing.

From T-6056's verifier: the comment "The same files written in the other order give the same answer" in
`internal/agents/view_test.go` goes back above `TestViewOrder`; the status line's "(each agent by its brief)" is untrue where
no pack declares a role.
