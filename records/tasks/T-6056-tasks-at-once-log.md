---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6056
title: "Tasks at once, stage 3: the log, the sessions table, rung 0's branch check, the warning"
status: done
lane: null
done_when:
  - "a subagent's records and its sessions row name its own task; a Workflow or undeclared agent's hours stay as today; written rows do not change"
  - "bonsai agents shows the fixed task"
  - "rung 0 is red for a branch that is another open task's bonsai.branch and not the named task's, and not in the plan's allowed cases"
  - "tasks-running-many, the tables, the status line and the opening context say who gets what"
  - "the ladder green at the branch's HEAD; a fresh Opus verifier's PASS"
depends_on: [T-6055, T-6059]
blocked_by: null
created: 2026-12-26
started: 2026-12-28
finished: 2026-12-28
labels:
  bonsai.ladder: []
  bonsai.allows: ["design/contract.md"]
  bonsai.wants: []
  bonsai.branch: t-6056-tasks-at-once-log
  workflow.model: opus
---

# Tasks at once, stage 3: the log, the sessions table, rung 0's branch check, the warning

A stage of T-6053, built as records/plans/P-T-6053.md (approved by the director 2026-12-26) says; its section is this stage's
brief. Lands with the other stages as one batch.

## Notes

`design/contract.md` is granted for stage 1's change (T-6054), which this branch stands on: rung 0 judges the whole
branch against `main`, and refused stage 2 for it. This stage's own commits change nothing in it.
