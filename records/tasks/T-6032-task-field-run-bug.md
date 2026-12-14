---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6032
title: "status --json declares task_field on the run and bug kinds (the studio's ask 1 of 14 Dec)"
status: done
lane: light
done_when:
  - "bonsai status --json's documents[] entries for Bonsai's run and bug kinds carry task_field: \"task\"; no other kind changes (no other kind of Bonsai's names a task in its format)"
  - "Tests in internal/workspace (and wherever status --json's documents are pinned) cover both entries; formats/ updated with its manifest wherever its examples or expectations hold those entries"
  - "The ladder green at the branch's HEAD and CI green on the branch; design/contract.md section 7.3 says which of Bonsai's kinds declare task_field, on the branch"
depends_on: []
blocked_by: null
created: 2026-12-14
started: 2026-12-14
finished: 2026-12-14
labels:
  bonsai.ladder: []
  bonsai.allows: ["design/contract.md"]
  bonsai.branch: t-6032-task-field
  workflow.model: sonnet
---

# status --json declares task_field on the run and bug kinds

The studio, 14 Dec, ask 1: `bonsai status --json` declares `task_field` only for the workflow pack's plan kind, yet
Bonsai's run reports (`bonsai.run/1`) and bugs (`bonsai.bug/1`) both name their task in a `task` field. A reader cannot
follow the link without its own table of Bonsai's formats. Declare `task_field: "task"` on both kinds (the
`bonsaiKinds` table, `internal/workspace/documents.go`). The director took ask 1 only ("just do ask 1"); ask 2 (log
each task status move) was declined.

A light piece: green tests and CI plus the orchestrator's read of the diff; no separate verifier.
