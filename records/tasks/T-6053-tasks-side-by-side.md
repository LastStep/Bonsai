---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6053
title: "Several tasks run at once: each agent's task is its brief's, for grants, hours and the log"
status: done
lane: full
done_when:
  - "the plan records/plans/P-T-6053.md reviewed by a fresh Opus agent and approved by the director"
  - "two builders at once in a scratch project, each allowed a different protected path: each edits its own and is refused the other's, by the edit tools and by a shell delete or move"
  - "a builder that opens the other's brief gains no grant, and the other builder still gets its own task"
  - "each builder's log records and its row in the sessions table name its own task"
  - "with two tasks running, an agent whose task is unclear and the orchestrator's session get no grant, the reason said"
  - "a subagent's edit of a task's bonsai.allows, and its readable shell write to any task file, is refused in every mode"
  - "rung 0 is red for a branch that is another task's bonsai.branch and not the named task's"
  - "each stage's task done: ladder green, CI green on both systems, a fresh Opus verifier's PASS with the security lens on the guard"
depends_on: []
blocked_by: null
created: 2026-12-26
started: null
finished: 2026-12-30
labels:
  bonsai.priority: next
  bonsai.ladder: []
  bonsai.allows: []
  bonsai.wants: []
  workflow.owner: orchestrator
  workflow.model: opus
---

# Several tasks run at once: each agent's task is its brief's

## Context

The studio's request of 26 Dec, on the director's word. Today contract section 13 gives no active task when two read
`running`, so no builder gets a grant and their hours read "none". design/format-review.md 5.3 asked whether that is
too strict for parallel builders. The director decided on 26 Dec that only their own session may change a task's
`bonsai.allows` with the edit tools.

## Scope

The plan, `records/plans/P-T-6053.md`. Its stages become tasks of their own once it is approved; this task holds the whole.

## Out of scope

Running ladders side by side (one climb at a time per home stays). Judging every shell write to a protected path.

## Notes

- Until the new Bonsai is installed here, this repository keeps one task `running` at a time.
