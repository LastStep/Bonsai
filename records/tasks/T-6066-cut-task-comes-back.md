---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6066
title: "A cut task can come back (cut to todo, cut to plan, a person's moves), and an old approval never restarts a task (BUG-167), for Bonsai 1.4.0"
status: done
lane: full
done_when:
  - "the plan records/plans/P-T-6066.md reviewed by a fresh Opus agent and approved by the director"
  - "bonsai task move takes a task from cut to todo and from cut to plan, in every lane and with none; it clears finished and changes no other field or line"
  - "both are a person's moves: refused in an agent's session (person-only) but for a chat move with the person's words"
  - "cut to any other status, a lane change on a cut task, and every move out of done are refused as before"
  - "in an approve_first lane a task brought back needs a new approval before running, verify or done; one from before the cut never counts, in the command and in bonsai check alike"
  - "a task leaves cut only once the cut is committed, and leaves todo or plan only once a step back to it is; otherwise refused commit-first, nothing written"
  - "BUG-167 fixed: no order of bonsai task moves, committed or not, lets a task run on an approval from before it last read todo or plan"
  - "bonsai status --json lists both in moves for each lane and for none, with by, needs and effects; bonsai check no longer reports them as task-moved-out"
  - "existing task files are valid unchanged; base:task, the contract, features page, reference lists, schemas and changelog say the same"
  - "the ladder green at the branch's HEAD, CI green with both Windows jobs, a fresh Opus verifier's PASS"
depends_on: [T-6064, T-6065]
blocked_by: null
created: 2026-12-31
started: 2026-12-31
finished: 2026-12-31
labels:
  bonsai.branch: t-6066-cut-comes-back
  bonsai.priority: now
  bonsai.ladder: []
  bonsai.allows: ["design/contract.md"]
  bonsai.wants: []
  workflow.model: opus
---

# A cut task can come back

## Context

The director's ask of 31 Dec, for the studio's Work board: "you should be able to go from cut to todo/plan". Today nothing
moves out of `cut` (contract 10.2), so such a task is written anew.

## Scope

The move table, the approval and history checks, and the texts, as `records/plans/P-T-6066.md` lists.

## Out of scope

A way out of `done`. The workflow pack's one-pagers, which have a `cut` of their own. The studio's board.

## Notes

The studio needs back: the release, and the two rows as `bonsai status --json` prints them.
