---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6067
title: "What names a published version, at Bonsai 1.4.0 and base 1.6.0: the install page, features, base's README, base:ci, the pack template"
status: running
lane: light
done_when:
  - "docs/install.md, base:ci and packs/template's pack.yml name 1.4.0, their hashes the published checksums.txt's; internal/selfcheck's install test holds the lines"
  - "docs/features.md describes 1.4.0; packs/base/README.md's commands name base-v1.6.0"
  - "no other statement in docs/, README.md or packs/ is left untrue by 1.4.0"
  - "on main with the ladder green and CI green, both Windows jobs among them; the director has the tag line for base-v1.6.0"
depends_on: [T-6065, T-6066]
blocked_by: null
created: 2026-12-31
started: 2026-12-31
finished: null
labels:
  bonsai.branch: t-6067-docs-packs-1-4-0
  bonsai.priority: now
  bonsai.ladder: []
  bonsai.allows: []
  bonsai.wants: []
---

# What names a published version, at Bonsai 1.4.0 and base 1.6.0

## Context

1.4.0 was published on 31 Dec at `11dca5e5`. `8a19cc4e` and `T-6060` did the same for 1.3.0. checksums.txt is on the release page.

## Scope

`docs/install.md` with `internal/selfcheck`'s test and the comment in `internal/engine/release.go`; `docs/features.md`; `packs/base/README.md`;
`packs/base/skills/ci/SKILL.md`; `packs/template/.github/workflows/pack.yml`.

## Out of scope

This repository's own move to base 1.6.0 (after the director's tag), rebuilding `records/bugs.md`, the workflow pack's repository.

## Notes

Start it once 1.4.0 is installed in WSL: an install must not happen while an agent runs, and the climb should be the new program's.
