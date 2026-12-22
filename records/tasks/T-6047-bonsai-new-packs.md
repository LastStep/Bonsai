---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6047
title: "Bonsai's own repo on base 1.3.0 and workflow 1.2.0, the lock written by Bonsai 1.2.0"
status: done
lane: light
done_when:
  - "bonsai pack set --all previewed (no loosening, no code run, no own hook line changed) then applied with --expect; bonsai check clean; go test ./... green; CI green on the commit"
  - "the packs' plugins installed for real and loaded by a restarted session: the skills name bonsai task"
depends_on: [T-6046]
blocked_by: null
created: 2026-12-22
started: 2026-12-22
finished: 2026-12-22
labels:
  bonsai.ladder: []
  bonsai.allows: ["bonsai.yaml", ".bonsai/lock.json"]
  bonsai.wants: ["bonsai.yaml", ".bonsai/lock.json"]
  workflow.model: opus
---

# Bonsai's own repo on base 1.3.0 and workflow 1.2.0

The director, 22 Dec: "done" (both tags pushed), to the orchestrator's word that Bonsai's own repo moves next, first of
all projects. As T-6040: in the main checkout; a link change on main cannot climb, so its proof is the tests by hand
and CI.
