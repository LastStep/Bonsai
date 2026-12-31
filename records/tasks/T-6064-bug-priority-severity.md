---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6064
title: "A bug's priority and severity: two optional fields, set, listed and filtered by bonsai bug, for Bonsai 1.4.0"
status: done
lane: full
done_when:
  - "the plan records/plans/P-T-6064.md reviewed by a fresh Opus agent and approved by the director"
  - "bonsai bug add and edit set, change and clear priority (urgent, high, medium, low) and severity (critical, high, medium, low); any other word is refused and nothing is written"
  - "a bug without them is valid and reads as not judged: null in --json, never a default level"
  - "bonsai bug list shows both, in --json too, and filters by each; the generated bugs page shows both"
  - "every existing bug file is valid unchanged, and a bugs page written by 1.3.0 is at most the warning tables"
  - "base:bug explains every word and asks whoever files a bug to suggest both; the contract, features page, reference lists and changelog say the same"
  - "the ladder green at the branch's HEAD, CI green with both Windows jobs, a fresh Opus verifier's PASS"
depends_on: []
blocked_by: null
created: 2026-12-31
started: 2026-12-31
finished: 2026-12-31
labels:
  bonsai.branch: t-6064-bug-priority
  bonsai.priority: now
  bonsai.ladder: []
  bonsai.allows: ["design/contract.md", "packs/base/bonsai/pack.yaml"]
  bonsai.wants: []
  workflow.model: opus
---

# A bug's priority and severity

## Context

The director's ask of 30 Dec, for the studio's Bugs tab: nobody can sort bugs by what matters. Labels or fields was left
to us; the plan says why fields. On 31 Dec the director asked for official levels in place of the ask's own words.

## Scope

The bug format, `bonsai bug`, the bugs page and the texts that describe them, as `records/plans/P-T-6064.md` lists.

## Out of scope

`bonsai.priority` on tasks. Judging the bugs already filed. The studio's own screens. The release itself (its own task).

## Notes

The studio needs back: the exact names in a bug file and in `bonsai bug list --json`, and the release that has them.
