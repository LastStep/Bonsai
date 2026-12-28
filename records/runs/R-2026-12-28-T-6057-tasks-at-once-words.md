---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-28-T-6057
task: T-6057
role: builder
model: opus
started: 2026-12-28 16:42
finished: 2026-12-28 16:48
outcome: needs-verifier
commits: ["71db5f0c", "60e28e7a", "d47b4d18", "489a4c93", "fa9c3d01", "d5f8d758"]
labels: {}
---

# Run: tasks at once, stage 4: the words

> Opened at the start of the session and added to as it goes. Not written at the end.

Brief M-2026-12-28-de9cc7e2 (opus). Branch `t-6057-tasks-at-once-words`, from `f6b198e2` (T-6056's verified commit); the
workflow pack on a branch of its own, `t-6057-tasks-at-once`, from `81007ed`.

## What is different now

An agent, or a person, who opens the packs, the docs or the changelog now reads how several tasks run at once: one brief,
one task, one builder, one branch each, and what each session may and may not do meanwhile. No text says one task runs at a
time. Nothing the guard does has changed here; nothing is installed or released.

## Deviations

- **The status line** no longer says "(each agent by its brief)", untrue where no pack declares a role. It says
  `2 running (none active here)`, true in both. Its test's expected text changed with it.
- **`formats/schemas/stop.schema.json`** had the same old sentence as the two stop texts (a stop by the tied brief alone), so
  its description changed too. The set stays 16: `main` holds 15, and the set goes up once per landing.
- **The comment on `rung0Next`** is taken out, not mended: it retold the function, which `base:code-comments` rules out.
- **`operating-bonsai`** was 4 bytes under its 12,288 limit, so other sentences in it were shortened to make room (12,277 now).

## The version bounds, and why

- base 1.5.0 needs Bonsai 1.3.0; workflow 1.4.0 needs base 1.5.0 and Bonsai 1.3.0: their text says what only that guard does.
  Said in each README, base's `pack.yaml` comment and the changelogs, as T-6045 did, since `needs` holds only `claude_code`.
- The CI pins (workflow's `pack.yml`, `base:ci`, the pack template) and the install pages stay at 1.2.0 until 1.3.0 is
  published, as T-6046 did for 1.2.0.

## The packs' checks

`~/bonsai-checks/scripts/T-6057/packs.sh`, exit 0, with a `bonsai` built from `d5f8d758`: `ci/check.sh check` (the pack, the
README's rows, a scratch project linked to it, `bonsai check` there: no finding) and `validate` for base and for workflow
at `1dc88c1`; `release v1.4.0` for workflow; and workflow's `check` with the installed 1.2.0, which its CI pins: no finding.

## Ladder

Climbed once this report is committed, so its result is in the report message, not here.

## What did not work

- `bonsai stop`'s help first had a line past its width: `TestWordTables` was red, then the text was rewrapped (`d5f8d75`).

## Left for next time

- The changelog's 1.3.0 has no "way back" part, as 1.2.0's had: going back to 1.2.0 was not tried, so nothing is claimed. Stage 5's.
- BUG-095 (a helper briefed before its task reads `running` is filed under another task) looks mended by stages 2 and 3 for
  a briefed agent. Not reproduced here; the bug is left open and `docs/features.md` still links it.
- `CLAUDE.md`'s passages on tasks are stage 5's, after the install.
- Whether agents follow the new text is not tested: no session was run on it.

## Processes left running

None after the climb; checked with `ps -eo pid,etime,cmd`, as the report message says.

## What it cost

Not known. Brief M-2026-12-28-de9cc7e2, model opus; no helper was called.

## Second round, brief M-2026-12-28-581edfa5 (the end verifier's FAIL), 2026-12-28 17:45

Words only, on the rebased `d0e84f84`. The texts said the shell rule (`allows-line`) holds every agent. It holds, where packs
declare roles, the agents the person's session starts and a session started as a role; the person's own session is not held.

- Corrected: contract sections 10.1 and 13; `docs/features.md`, the rows on a task's grants and on task moves; the
  changelog's two sentences, the copy into the project's top among them; the spec's section 7 note; `operating-bonsai`.
- A sweep of both packs, `docs/`, the README, the spec, the contract and the changelog found no other description with the
  fault. The skills' plain instructions to agents are left as they are, as the brief says. The workflow pack is unchanged.
- The climb's result is in the report message.
