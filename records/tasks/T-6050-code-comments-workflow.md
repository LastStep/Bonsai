---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6050
title: "The workflow pack holds work to base:code-comments: builder, verifier's lens, orchestrator's read; workflow 1.3.0"
status: done
lane: light
done_when:
  - "the builder's role opens base:code-comments before its first edit and reads its own added comments before it reports"
  - "the Tests and correctness lens reads the comments a diff adds or changes and fails a breach, naming each line; the verifier's role and the reward-hacking guards say the standard is a rule to check, not an opinion"
  - "the orchestrate skill has the orchestrator do the same read where no verifier is called"
  - "README and CHANGELOG say 1.3.0 needs base 1.4.0; pack.yaml reads 1.3.0; the pack's checks and CI green"
  - "a scratch builder's added comments keep the standard, and a verifier names four planted breaches (a retelling, a task id, a long header, a comment its code contradicts) and leaves the good comment"
depends_on: [T-6049]
blocked_by: null
created: 2026-12-25
started: 2026-12-25
finished: 2026-12-25
labels:
  bonsai.ladder: []
  bonsai.allows: []
  bonsai.wants: []
  workflow.model: opus
---

# The workflow pack holds work to base:code-comments

## Context

T-6049 adds the skill. The verifier is called only for big or risky work, so on the rest the orchestrator's read of the
diff is the check. The work is in the workflow pack's own repository (its local copy, `~/bonsai-checks/bonsai-workflow`).

## Scope

`agents/builder.md`, `agents/verifier.md`, `skills/lenses`, `skills/orchestrate`, `skills/reward-hacking-guards`,
`README.md`, `CHANGELOG.md`, `bonsai/pack.yaml`.

## Out of scope

The workflow pack's block, its other roles, and any change to when a verifier is called.
