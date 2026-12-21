---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6036
title: "Bonsai's own repo on base 1.1.1"
status: done
lane: light
done_when:
  - "bonsai pack set base@base-v1.1.1 previewed (no loosening, no code run, no own hook line changed) then applied with --expect; bonsai check clean; go test ./... green; CI green on the commit"
depends_on: [T-6035]
blocked_by: null
created: 2026-12-14
started: 2026-12-14
finished: 2026-12-21
labels:
  bonsai.ladder: []
  bonsai.allows: ["bonsai.yaml", ".bonsai/lock.json"]
  bonsai.wants: ["bonsai.yaml", ".bonsai/lock.json"]
  workflow.model: opus
---

# Bonsai's own repo on base 1.1.1

The director, 14 Dec: "move Bonsai's own repo to base 1.1.1", after `base-v1.1.1` (T-6035). As T-6027 moved it to
1.1.0 (`be6a0d33`), in the main checkout: a link change on main cannot climb, so its proof is the tests by hand and CI.
Workflow stays at v1.1.0 (no newer release).
