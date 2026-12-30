---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6061
title: "The packs at the published Bonsai 1.3.0: their pins, READMEs and skills true and useful"
status: done
lane: null
done_when:
  - "base:ci, the pack template and the workflow pack CI pin 1.3.0 with the published checksums"
  - "every command the skills of base and workflow and both READMEs show was tried with the published 1.3.0, or the run report says why it could not be"
  - "each entry of the changelogs since base 1.0.0 and workflow 1.0.0 that changes what an agent does is in the skill an agent opens for it, or the run report says why not"
  - "the workflow README says how several tasks run at once and how a project links and moves the pack today (bonsai pack add, bonsai pack set)"
  - "both packs own checks pass; the versions stay base 1.5.0 and workflow 1.4.0, which are not tagged yet"
depends_on: []
blocked_by: null
created: 2026-12-30
started: 2026-12-30
finished: 2026-12-30
labels:
  bonsai.ladder: []
  bonsai.allows: ["packs/base/bonsai/pack.yaml"]
  bonsai.wants: []
  bonsai.branch: t-6061-packs-1-3-0
  workflow.model: opus
---

# The packs at the published Bonsai 1.3.0: their pins, READMEs and skills true and useful

## Context

The same request as `T-6060`, for what agents read. `T-6046` did the pins at 1.2.0. The workflow pack's work goes on its
pushed branch `t-6057-tasks-at-once` (`1dc88c13`), which has not landed.

## Scope

`packs/**` here; the workflow pack's local copy, its README, skills, `CHANGELOG.md` and CI pins.

## Out of scope

`README.md` and `docs/` (`T-6060`, at the same time); any behaviour of the code (a fault found is filed as a bug).

## Notes

