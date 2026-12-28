---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6055
title: "Tasks at once, stage 2: the guard fixes each agent's task and grants by it"
status: done
lane: null
done_when:
  - "two agents through the hook's own entry: each allowed its own task's protected path and refused the other's, by the edit tools and by a shell delete"
  - "every unclear case of the plan's stage 2 gives no grant with its reason and way out, with one and with two tasks running; each test shown failing with its check taken out"
  - "a brief read by another agent gives it nothing, and its rightful agent keeps its task; a restarted builder and a skill's fork keep today's grants"
  - "a subagent's edit of a task's bonsai.allows, and its readable shell write to a task file in any checkout, is refused in every mode"
  - "the ladder green at the branch's HEAD; a fresh Opus verifier's PASS, security lens"
depends_on: [T-6054]
blocked_by: null
created: 2026-12-26
started: 2026-12-26
finished: 2026-12-28
labels:
  bonsai.ladder: []
  bonsai.allows: ["design/contract.md"]
  bonsai.wants: []
  bonsai.branch: t-6055-tasks-at-once-guard
  workflow.model: opus
---

# Tasks at once, stage 2: the guard fixes each agent's task and grants by it

A stage of T-6053, built as records/plans/P-T-6053.md (approved by the director 2026-12-26) says; its section is this stage's
brief. Lands with the other stages as one batch.

## Notes

- `design/contract.md` is granted because this branch stands on stage 1's (T-6054) and rung 0 judges the whole branch
  against `main`, as in 1.2.0's stages. This stage's own commits (from `e90b1f0c`) change one
  passage of section 13: what the shell rule on task files reads, and what is known to get past it (the director, 28 Dec).
