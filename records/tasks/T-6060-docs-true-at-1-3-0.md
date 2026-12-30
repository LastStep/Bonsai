---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6060
title: "The public docs true and useful at Bonsai 1.3.0: README, install, features and the rest"
status: done
lane: null
done_when:
  - "every command and output README.md, docs/install.md and docs/features.md show was run with the published 1.3.0, or the run report says why it could not be"
  - "each entry of CHANGELOG.md from 1.0.0 to 1.3.0 that changes what a person or an agent does is found in README.md, docs/install.md or docs/features.md, or the run report says why not"
  - "a person who has an older release finds how to upgrade the program and each project packs; a person new to it finds how to run several tasks at once, stop one, move a task and file a bug, each by an example that was run"
  - "an agent sent to the repository finds where its own instructions are (base:operating-bonsai, bonsai --help --json) from README.md"
  - "the install lines name 1.3.0, their hashes and test with them; no statement is left that is no longer true"
depends_on: []
blocked_by: null
created: 2026-12-30
started: 2026-12-30
finished: 2026-12-30
labels:
  bonsai.ladder: []
  bonsai.allows: []
  bonsai.wants: []
  bonsai.branch: t-6060-docs-1-3-0
  workflow.model: opus
---

# The public docs true and useful at Bonsai 1.3.0: README, install, features and the rest

## Context

The director, 30 Dec: "make sure to update the docs that we have on github, so agents and users know how to use the new
version, and make sure docs are updated to whatever changes we have made since past releases, so we can ensure that the
information is correct and useful". `T-6046` did the pins at 1.2.0 (`084e6273`, `5d19a805`).

## Scope

`README.md`, `docs/` (its reference page only by its generator), `CONTRIBUTING.md`, `SECURITY.md`, `internal/selfcheck/install_test.go`
and the comment in `internal/engine/release.go`.

## Out of scope

`packs/**` and the workflow pack's repository (`T-6061`, at the same time); `CLAUDE.md`; `design/`; any behaviour of the code
(a fault found is filed as a bug); the filmed clips and GIFs (say which no longer match).

## Notes

