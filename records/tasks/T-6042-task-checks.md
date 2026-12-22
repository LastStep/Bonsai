---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6042
title: "1.2.0 stage 2: bonsai check finds the task mistakes the plan lists (five findings, three warnings, two unchecked warnings)"
status: done
lane: null
done_when:
  - "the plan's stage 2 words in format.CheckWords, each with a test on a fixture; task-moved-out bounded at the first lock commit; task-stamp-missing at the lock's first 1.2.0 written_by, task-stamp-unchecked where none; update and pack set rewrite an older written_by"
  - "the sweep script rerun against the new check gives the sweep's list less the date gaps"
  - "the ladder green at the branch's HEAD; a fresh Opus verifier's PASS"
depends_on: [T-6039]
blocked_by: null
created: 2026-12-21
started: 2026-12-21
finished: 2026-12-22
labels:
  bonsai.ladder: []
  bonsai.allows: ["design/contract.md"]
  bonsai.wants: []
  bonsai.branch: t-6042-task-checks
  workflow.model: opus
---

# 1.2.0 stage 2: bonsai check finds the task mistakes the plan lists (five findings, three warnings, two unchecked warnings)

Stage of Bonsai 1.2.0, built as records/plans/P-T-6039.md (approved by the director 21 Dec) says; its section is
this stage's brief, its Owns the paths named there. Lands with the other stages as one batch.
