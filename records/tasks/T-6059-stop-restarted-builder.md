---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6059
title: "Tasks at once, BUG-165: bonsai stop <task> holds a builder restarted on a dead builder's brief"
status: done
lane: null
done_when:
  - "bonsai stop <task> holds a subagent whose own task, as its state names it, is that task, whether or not it holds the brief's tie; shown by a test with a second builder on a tied brief, red with the check out"
  - "everyone a stop holds today is still held, a tie by read among them; the person's session is never held"
  - "a held restarted builder can still end its turn with its reply, and its refusal says so"
  - "contract section 10.7 says a stop goes by the tied brief and by the agent's own task"
  - "the ladder green at the branch's HEAD; a fresh Opus verifier's PASS; BUG-165 moved to fixed with the landed commit"
depends_on: [T-6055]
blocked_by: null
created: 2026-12-28
started: 2026-12-28
finished: 2026-12-28
labels:
  bonsai.ladder: []
  bonsai.allows: ["design/contract.md"]
  bonsai.wants: []
  bonsai.branch: t-6059-stop-restarted-builder
  workflow.model: opus
---

# Tasks at once, BUG-165: bonsai stop <task> holds a builder restarted on a dead builder's brief

## Context

BUG-165, found while building T-6055. The director, 28 Dec: "yes, fix BUG-165 in this release". Added to T-6053's batch
beside the plan's five stages.

## Scope

`internal/guard/stopped.go` and its tests; contract section 10.7. Built on T-6055's branch, since it reads the agent's own
task that stage writes; stage 3 (T-6056) goes on top of it.

## Out of scope

Any other change to who a stop holds, or to what a held agent may do.
