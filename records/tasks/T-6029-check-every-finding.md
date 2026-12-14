---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6029
title: "bonsai check lists every field finding in a file, not the first only (the studio's ask 27)"
status: done
lane: light
done_when:
  - "bonsai check (human and --json) reports every schema finding of a document, each with its field and line, where it reported only the first (internal/format/read.go's hold keeps msgs[0] today)"
  - "A file the reader cannot read (a syntax refusal) still reports its first problem only, as contract section 2.4 and formats/README.md say"
  - "Tests cover a file with two or more field findings and a syntax refusal; the formats set and the contract are updated where the output's shape changes; the ladder green and CI green"
depends_on: [T-6028]
blocked_by: null
created: 2026-11-19
started: 2026-12-14
finished: 2026-12-14
labels:
  bonsai.ladder: []
  bonsai.allows: ["design/contract.md"]
  bonsai.branch: t-6029-check-every-finding
  workflow.model: sonnet
---

# bonsai check lists every field finding in a file

From the studio's asks of 19 Nov. The director took ask 27 only ("im only seeing point 1 as worth doing") and placed
it after the bug-rows queue (T-6025 to T-6028): "after the queue". Asks 3 (never_edit outside the project), the
status --json rungs and never_edit fields, and 30 (rung 0 with no upstream) were declined; the reply to the studio
says so.

A light piece: green tests and CI plus the orchestrator's read of the diff; no separate verifier (not guard, reader
grammar or release work). If the change reaches the reader's grammar or the formats set's trick files, it is no longer
light: stop and say so.
