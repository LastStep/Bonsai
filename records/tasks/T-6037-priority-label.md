---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6037
title: "bonsai.priority: a fifth label in base (now, next, later, parked; agents set it), for base 1.2.0"
status: done
lane: light
done_when:
  - "packs/base/bonsai/labels.yaml defines bonsai.priority: kind choice, values [now, next, later, parked], kinds [task], set_by agent, grants false, a description saying a task without it reads as later and parked means paused on purpose; the set's version raised to 2"
  - "every text that says Bonsai's four labels says five and names bonsai.priority: base's task skill (its fields table, with the meaning of each value), base's README and plugin.json, docs/features.md, the reference page if it lists them; contract section 5.6 carries the label"
  - "base's version 1.2.0 in packs/base/bonsai/pack.yaml, and whatever else a base release moves (as T-6026 did for 1.1.0), ready for the director's base-v1.2.0 tag; no Bonsai program change"
  - "a linked scratch project on the branch's base: bonsai check accepts bonsai.priority: parked and reports bonsai.priority: urgent as a finding"
  - "the ladder green at the branch's HEAD; CI green on the branch"
depends_on: [T-6036]
blocked_by: null
created: 2026-12-21
started: 2026-12-21
finished: 2026-12-21
labels:
  bonsai.ladder: []
  bonsai.allows: ["packs/base/bonsai/pack.yaml", "design/contract.md"]
  bonsai.wants: []
  bonsai.branch: t-6037-priority
  workflow.model: sonnet
---

# bonsai.priority: a fifth label in base

The studio's ask of 21 Dec: a priority on tasks, owned by Bonsai, so every project has it. The director chose the
label route (no task format change) and, on who sets it, option B: agents may set it like any label. Values
`now`, `next`, `later`, `parked`; a task without the label reads as `later`; `parked` means the person paused it on
purpose (not blocked, not idle). No check that a `running` task is not `parked`, and no column in the tasks page, for
now. Bonsai's program needs no change: it holds no list of its own labels, and choice labels are already checked.
