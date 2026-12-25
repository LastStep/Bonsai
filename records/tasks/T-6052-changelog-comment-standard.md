---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6052
title: "CHANGELOG's Unreleased entry for base 1.4.0; README's link example at base-v1.4.0"
status: done
lane: light
done_when:
  - "CHANGELOG.md's [Unreleased] names base 1.4.0's comment standard; README.md's link example names base-v1.4.0"
  - "the ladder green at the branch's HEAD; CI green on the branch"
depends_on: [T-6049]
blocked_by: null
created: 2026-12-25
started: 2026-12-25
finished: 2026-12-25
labels:
  bonsai.ladder: []
  bonsai.allows: []
  bonsai.wants: []
  bonsai.branch: t-6052-changelog
  workflow.model: opus
---

# CHANGELOG's entry for base 1.4.0

base keeps no changelog of its own: its changes are named in Bonsai's. T-6049 landed without its entry (the
orchestrator's miss, found when the director asked). CHANGELOG.md and README.md only.
