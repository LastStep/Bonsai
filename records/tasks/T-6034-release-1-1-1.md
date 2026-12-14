---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6034
title: "Bonsai 1.1.1 prepared: CHANGELOG's [1.1.1] dated, the release notes read, main green, the tag line to the director"
status: done
lane: light
done_when:
  - "CHANGELOG.md holds [1.1.1] dated the release day, its lines traced to T-6029, T-6032 and T-6033; [Unreleased] stays an empty heading"
  - "sh .github/scripts/release-notes.sh v1.1.1 writes the notes, exit 0"
  - "The commit landed with the ladder and CI green, then main's own CI and CodeQL green on it; the tag line (v1.1.1 at that sha, lightweight as v1.1.0) given to the director, who alone tags and approves the release run"
depends_on: [T-6029, T-6032, T-6033]
blocked_by: null
created: 2026-12-14
started: 2026-12-14
finished: 2026-12-14
labels:
  bonsai.ladder: []
  bonsai.allows: []
  bonsai.branch: t-6034-notes-1-1-1
  workflow.model: opus
---

# Bonsai 1.1.1 prepared

The director, 14 Dec: "then prep the 1.1.1 release", after T-6029. As 1.1.0 was (T-6026's 10:57 to 12:01 steps):
the CHANGELOG section dated, the notes script run, landed, main's CI and CodeQL read, the tag line to the director.
After the release and the director's install: base 1.1.1 and the pack template's pins (as `732e5e8c`, `a03dbeff`),
which also carry BUG-158's base:bug text; a task of its own.
