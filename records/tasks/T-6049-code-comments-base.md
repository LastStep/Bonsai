---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6049
title: "A comment standard in base: the skill base:code-comments, one sentence in base's block, base 1.4.0"
status: done
lane: light
done_when:
  - "packs/base/skills/code-comments/SKILL.md holds every rule named under Scope, with a good and a bad example each for why, limit and trap, and what the standard does not cover; it names no person, project or server"
  - "base's block says when to open base:code-comments and is still at most four lines, maxBlockLines unchanged; every skill the block named before is still named"
  - "packs/base/README.md has the skill's row and pack.yaml reads 1.4.0; the pack tests and bonsai check --pack pass"
  - "the ladder green at the branch's HEAD; CI green on the branch"
  - "with T-6050's text: a scratch builder's added comments keep the standard, and a verifier names four planted breaches and leaves the good comment"
depends_on: []
blocked_by: null
created: 2026-12-25
started: 2026-12-25
finished: 2026-12-25
labels:
  bonsai.ladder: []
  bonsai.allows: ["packs/base/bonsai/pack.yaml"]
  bonsai.wants: []
  bonsai.branch: t-6049-code-comments
  workflow.model: opus
---

# A comment standard in base

## Context

The director asked for a coding standard for comments in the base pack, so that every linked project has it, and said
to start the plan on 25 Dec. No pack holds such a rule today. T-6050 is the workflow pack's half.

## Scope

The skill, about one page, in product words ("the person", never a name). Its rules:

- A comment never says what a function does: its name, types and tests say that. Why: agents read a comment, believe it
  and skip the function, and the comment may be wrong or have drifted.
- Write one only for what the code cannot show: why it is so, a limit from outside, a trap. One or two lines, beside the
  line it is about.
- If a function needs explaining, rename it or split it. If a claim matters, make it a test.
- No long file headers that retell the file, and no task or bug ids.
- No private details (names, projects, servers, paths) in code, comments or test data.
- A comment is a hint, never evidence: read the function before relying on it, and cite code, not comments.
- When a comment and its code disagree, report it; either may be the wrong one.
- In code being changed, bring its comments to the standard; leave the rest of the file alone.
- Not covered: a format or a pack that asks for comments (YAML keys, pack files, templates), licence headers, generated
  files, lines a tool reads (`//go:build`, `eslint-disable`). A project's own written rule wins.

The block's sentence: "Before you write, change or review code, open base:code-comments: a comment says only what the
code cannot show." The generated-files line joins the first line to make room.

## Out of scope

Existing comments in Bonsai's code (no sweep). A `bonsai check` warning for long comment blocks and ids: it waits until
the rule has run in real work, and is built only if breaches still get through. No code outside packs/.
