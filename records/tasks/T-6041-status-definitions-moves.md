---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6041
title: "1.2.0 stage 1: status --json lists each label's definitions and the move rules (formats set 15)"
status: done
lane: null
done_when:
  - "status --json carries labels[].definitions (every LabelDef field, packs' and machine-attached) and moves (per kind; tasks from one move table beside bugMoves, with lanes in force, the null-lane and lane-order rules of the plan)"
  - "formats set 15: both properties in properties and required, schemaBase moved, example and manifest; contract 10.2, 6 and 12 say so"
  - "tests per kind and per lane rule; the ladder green at the branch's HEAD; a fresh Opus verifier's PASS"
depends_on: [T-6039]
blocked_by: null
created: 2026-12-21
started: 2026-12-21
finished: 2026-12-22
labels:
  bonsai.ladder: []
  bonsai.allows: ["design/contract.md"]
  bonsai.wants: []
  bonsai.branch: t-6041-status-moves
  workflow.model: opus
---

# 1.2.0 stage 1: status --json lists each label's definitions and the move rules (formats set 15)

Stage of Bonsai 1.2.0, built as records/plans/P-T-6039.md (approved by the director 21 Dec) says; its section is
this stage's brief, its Owns the paths named there. Lands with the other stages as one batch.
