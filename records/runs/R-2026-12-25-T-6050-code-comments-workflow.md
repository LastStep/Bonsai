---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-25-T-6050
task: T-6050
role: orchestrator
model: opus
started: 2026-12-25 06:35
finished: 2026-12-25 07:10
outcome: merged
commits: ["24ca94e", "81007ed"]
labels: {}
---

# Run: the workflow pack holds work to base:code-comments

> Times UTC (`bonsai now`). Opened at the start and added to as it goes. Follows T-6049.

## Log

- **2026-12-25 06:35** T-6050 running; builder@T-6050 (opus), on a branch of the workflow pack's local copy.
- builder@T-6050 `M-2026-12-25-38d6dd24` (opus; brief `M-2026-12-25-dc1b9ed2`): done, HEAD `81007ed`, 2 commits. Orchestrator read
  the diff: the Scope's files only. Pushed; CI on `81007ed` 4 of 4 green, the windows job among them.
- **Scratch runs** (`~/bonsai-checks/T-6050`, scripts beside it; claude -p, opus, both branches' packs by --plugin-dir). The
  verifier's brief never spoke of comments; four breaches and one good comment were planted in working code.
  - First pair: the verifier failed the work on exactly the four and passed the good one; the builder's two comments kept
    the standard. Not clean: the person's own comments note was loaded, and the builder's job was the skill's own example.
  - Second pair, with no user settings (the note's name is nowhere in either session) and another job for the builder: the
    verifier again named exactly the four and passed the good one. The builder opened the skill first, wrote three comments
    (a clock's offset, a sentinel value, a repeated line), each a limit or a trap, took out the header and the comment on
    the function it changed, and left the untouched function's comment, saying so.
  - Limits: one small Python job each, opus only; the scratch CLAUDE.md held the block's sentence.
- **2026-12-25 07:10** Landed: the workflow repo's main at `81007ed`, its branch removed. Tag line to the director: `v1.3.0` at `81007ed`.
- Known gap: the lens fails comments a diff adds or changes; an old, untouched comment left wrong by the code the diff changed
  is not named in it. Not in the approved plan, so not added.

## Processes left running

none (`ps -eo pid,etime,cmd`: no scratch session or CI wait of this work left).
