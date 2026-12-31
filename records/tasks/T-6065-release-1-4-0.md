---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6065
title: "Bonsai 1.4.0 ready for the director's tag: its changelog section, dated, with the way back"
status: done
lane: light
done_when:
  - "CHANGELOG.md has a section 1.4.0 with its date, what changes on install and the way back to 1.3.0, each line true of the code"
  - "on main with the ladder green and CI green, both Windows jobs among them"
  - "the director has the commands to tag and install it"
depends_on: [T-6064]
blocked_by: null
created: 2026-12-31
started: 2026-12-31
finished: 2026-12-31
labels:
  bonsai.branch: t-6065-release-1-4-0
  bonsai.priority: now
  bonsai.ladder: []
  bonsai.allows: []
  bonsai.wants: []
  workflow.model: opus
---

# Bonsai 1.4.0 ready for the director's tag

## Context

`T-6064` (a bug's priority and severity) is on `main`, its changelog text under Unreleased.

## Scope

`CHANGELOG.md`.

## Out of scope

The tag and the release run (the director's). What names a published version: after the release, as `8a19cc4e` did for 1.3.0.

## Notes
