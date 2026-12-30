---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6058
title: "Tasks at once, stage 5: the live run of two builders, the end verifier, the pre-release for the director"
status: blocked
lane: null
done_when:
  - "the plan's live run done with real Claude Code on a stamped pre-release, its transcript and log kept; every step as the plan says"
  - "a fresh Opus verifier's PASS on the whole, matching each stage's grants and green ladder record"
  - "the stages landed as one batch with CI green, and the install lines handed to the director"
  - "after the install: CLAUDE.md's passages on tasks say the new rule"
depends_on: [T-6057]
blocked_by: "Waits for the packs' tags: CLAUDE.md's passages on tasks go in once this repo is on base 1.5.0 and workflow 1.4.0"
created: 2026-12-26
started: 2026-12-28
finished: null
labels:
  bonsai.ladder: []
  bonsai.allows: ["CLAUDE.md"]
  bonsai.wants: []
  workflow.model: opus
---

# Tasks at once, stage 5: the live run of two builders, the end verifier, the pre-release for the director

A stage of T-6053, built as records/plans/P-T-6053.md (approved by the director 2026-12-26) says; its section is this stage's
brief. Lands with the other stages as one batch.
