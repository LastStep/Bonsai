---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6040
title: "Bonsai's own repo on base 1.2.0 (bonsai.priority); bonsai.yaml's comment says five labels"
status: done
lane: light
done_when:
  - "bonsai pack set base@base-v1.2.0 previewed (no loosening, no code run, no own hook line changed) then applied with --expect; bonsai.yaml's base comment names five labels; bonsai check clean; go test ./... green; CI green on the commit"
depends_on: [T-6037]
blocked_by: null
created: 2026-12-21
started: 2026-12-21
finished: 2026-12-21
labels:
  bonsai.ladder: []
  bonsai.allows: ["bonsai.yaml", ".bonsai/lock.json"]
  bonsai.wants: ["bonsai.yaml", ".bonsai/lock.json"]
  workflow.model: opus
---

# Bonsai's own repo on base 1.2.0

The director, 21 Dec: "yes" (move Bonsai's own repo to base-v1.2.0 and fix the four-labels comment), after the tag
`base-v1.2.0` at `51beae88`. As T-6036: in the main checkout; a link change on main cannot climb, so its proof is the
tests by hand and CI. Workflow stays at v1.1.0.
