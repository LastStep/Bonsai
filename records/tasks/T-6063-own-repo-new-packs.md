---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6063
title: "Bonsai's own repo on base 1.5.0 and workflow 1.4.0, and the floors at 1.3.0's counts"
status: done
lane: light
done_when:
  - "bonsai pack set --all previewed (no loosening, no code run, no own hook line changed) then applied with --expect; bonsai check clean; go test ./... green; CI green on the commit"
  - "main climbed once by the installed bonsai, green; both floors in bonsai.yaml at that climb's counts, nothing else changed"
  - "the packs' plugins installed for real and loaded by a restarted session"
depends_on: [T-6060, T-6061]
blocked_by: null
created: 2026-12-30
started: 2026-12-30
finished: 2026-12-30
labels:
  bonsai.ladder: []
  bonsai.allows: ["bonsai.yaml", ".bonsai/lock.json", "CLAUDE.md"]
  bonsai.wants: ["bonsai.yaml", ".bonsai/lock.json"]
  workflow.model: opus
---

# Bonsai's own repo on base 1.5.0 and workflow 1.4.0, and the floors at 1.3.0's counts

The director, 30 Dec: "done, both packs are tagged", to the orchestrator's word that Bonsai's own project moves next. As T-6051 and
T-6048, in the main checkout; `bonsai pack` rewrites the packs' block in `CLAUDE.md`.
