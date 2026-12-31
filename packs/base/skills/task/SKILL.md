---
name: task
description: "The task template (bonsai.task/1): every field of a task, its allowed values, Bonsai's five labels, how its status and lane move (bonsai task move, bonsai task lane) and the template to copy. Use it to write, check or move a task."
---

# The task template

A task is one unit of work: what it is, where it stands, and when it is done. It is one markdown file in the format
`bonsai.task/1`: a frontmatter of fields, then a body for whoever starts on it cold. Bonsai reads tasks for its checks,
its guard (what a running task may change), the ladder (what proves it done) and its tables.

**When to use this skill.** Before writing a new task, to check one (every field below, each value one it allows), and
to move one ("Moving a task", below). The same fields and values are printed by `bonsai check --schema bonsai.task`.

**Where it goes.** One file per task in the folder `bonsai.yaml` names under `documents.task` (`bonsai status --json`
lists it under `documents`), named `<id>-<slug>.md`: `T-0042-dark-mode.md`. Copy the template below, fill every field
as the table says, and keep only the pointer comment on the `format:` line: the docs stay here. A field with no value
yet is written `null` or `[]`, never left out.

## Fields

| Field | Meaning | Allowed values | Example |
|---|---|---|---|
| `format` | The format and its version, always the first line; its comment points back to these docs | `bonsai.task/1` | `bonsai.task/1` |
| `id` | The task's id, unique in the project; written plain, never quoted; the file's name starts with it | `T-` and 4 to 6 digits, the pattern `^T-[0-9]{4,6}$` | `T-0042` |
| `title` | What gets built, in one line | text, one line | `Add a dark mode switch to the settings page` |
| `status` | Where the task stands. A new task file starts at `todo`; after that only `bonsai task move` changes this line, in every project (the guard refuses a hand edit: "Moving a task", below). The line carries no comment | `todo`, `plan`, `approved`, `running`, `verify`, `done`, `blocked`, `cut` | `todo` |
| `lane` | The task's lane, where a linked pack defines lanes (a lane decides which moves are a person's). Set when the file is written; after that only `bonsai task lane` changes it | a lane a linked pack defines (`bonsai status --json` lists them), or `null` where none does | `null` |
| `done_when` | Checkable statements a verifier can test without having built the work | a list of text, each quoted; `[]` until written | `["The settings page shows a dark mode switch"]` |
| `depends_on` | Tasks that must be done first, by id | a list of task ids; `[]` for none | `[T-0041]` |
| `blocked_by` | What blocks the task, in one sentence, while its status is `blocked`: a move to `blocked` fills it from `--why`, a move out empties it | text, or `null` otherwise | `null` |
| `created` | The day the task was written, the UTC day from `bonsai now --day` | a date, `YYYY-MM-DD` | `2026-10-15` |
| `started` | The day work started, the UTC day: a move into `running` or `verify` sets it when it is empty | a date, or `null` before | `null` |
| `finished` | The day the task reached `done` or `cut`, the UTC day: that move sets it, and bringing a cut task back empties it | a date, or `null` otherwise | `null` |
| `labels` | Everything else, by label name: Bonsai's five below, and any label a linked pack defines (the block in `CLAUDE.md` lists each with its kind) | a mapping of label names to values; `{}` for none | as in the template |
| `labels.bonsai.branch` | The branch the task is built on, one per task: rung 0 is red on a branch that another open task names and this one does not | text matching `^[A-Za-z0-9._/-]{1,100}$`; leave the label out to build on the base branch (an empty or null value is a check finding) | `t0042-dark-mode` |
| `labels.bonsai.priority` | What matters most on this task. `now`: what matters most; `next`: after `now`; `later`: the rest; `parked`: the person paused it on purpose (it is not blocked and not idle, and nothing should ask the person about it). Leaving it out reads as `later`. Agents may set it; no check holds a `running` task off `parked` | one of `now`, `next`, `later`, `parked`; leave the label out for `later` (an empty or null value is a check finding) | `next` |
| `labels.bonsai.ladder` | The rungs this task climbs beyond the project's floor; it adds rungs and never drops one | a list of rung numbers; `[]` for the floor alone | `[]` |
| `labels.bonsai.allows` | The protected paths this task may change, as globs; the guard grants them only while the task reads `running`, to that task's own agents ("Several tasks at once", below). Only the person's own session changes this list (`allows-line`). A path on the person-only list counts only when a person granted it | a list of globs from the project's top, forward slashes; `[]` for none | `["assets/themes/**"]` |
| `labels.bonsai.wants` | The person-only paths the task asks for; a person's approval or grant copies them into `bonsai.allows` | a list of globs, as `bonsai.allows`; `[]` for none | `[]` |

```markdown
---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-0000
title: <one line: what gets built>
status: todo
lane: null
done_when:
  - "<a checkable statement a verifier can test without having built it>"
depends_on: []
blocked_by: null
created: <YYYY-MM-DD>
started: null
finished: null
labels:
  bonsai.branch: <the task's branch; leave this line out to build on the base branch>
  bonsai.priority: <now, next, later or parked; leave this line out for later>
  bonsai.ladder: []
  bonsai.allows: []
  bonsai.wants: []
---

# <the title again>

## Context

What an agent starting cold needs that is not already in `.bonsai/STATE.md` or another of the project's documents.
Point to them; do not copy them. Three sentences, not three pages.

## Scope

What this task changes. Name the files or areas, if you know them.

## Out of scope

What it leaves alone on purpose, above all anything nearby that a builder would be tempted to fix while there.

## Notes

Anything learnt that the next agent would otherwise find out again. Added to as the work goes.
```

## Several tasks at once

Any number of tasks may read `running`. Where a linked pack declares roles, a subagent's task is the one its brief
names, fixed at its first call:

- It gets that task's `bonsai.allows`, and its log lines and hours are filed there. Reading another agent's brief
  changes nothing, and no later brief moves it: other work is a new brief to a new agent.
- When Bonsai cannot tell its task, it gets no grant, and the refusal says why and what to do.
- With no brief (the person's own session has none), nothing is granted while several tasks run; an agent that
  another agent starts with none takes its caller's task.
- **A branch built on another task's branch** is judged whole by rung 0 until that one lands: list in its
  `bonsai.allows` the protected paths changed beneath it too.

Where no pack declares roles, no agent has a task of its own: with two `running` and none named, nothing is granted.

**Side by side in one repository:** a branch and a git worktree for each task, made once the task file is committed, so
the worktree holds it. A climb is of the checkout it runs in, so run it there, or name it:

```sh
git worktree add ../<project>-<task id> -b <the task's bonsai.branch> <the base branch>
bonsai ladder --task <task id> --root ../<project>-<task id> --json
```

Climbs go one at a time on a machine: a second waits, and is refused `ladder-busy` if the first outlasts its budget. While
several tasks run, `bonsai status --active --json` names none (`"id": null`) and `bonsai check` warns of it: both are
expected.

No agent writes a task file by a shell line, in any checkout: use the edit tools, and `bonsai task` for its status and
lane.

## Moving a task

`bonsai task move <id> <status>` and `bonsai task lane <id> <lane|none>` are the one way a task's status and lane
change, with or without a studio. Without `--yes` each prints its preview (the move, whose it is, what it needs, each
field before and after, a fingerprint) and writes nothing; `--yes` writes the main checkout's file, wherever it runs,
and logs who made it. It never commits: commit the file after. The ladder's guard rung is red on a branch that changed
either line by hand. `bonsai task move --help` lists every flag, and
`bonsai status --json` every move (`moves`).

```sh
bonsai task move T-0042 running --from approved --by orchestrator --yes --json
bonsai task move T-0042 blocked --why "The schema change waits on the person" --by orchestrator --yes --json
bonsai task lane T-0042 full --by orchestrator --yes --json
```

`--from` refuses a task that no longer reads what you read (`stale-status`), `--expect <fingerprint>` a move that
changed since its preview (`plan-changed`). `--by` is your address (`role@task`, or a role), needed to write where the
session names none.

- **An agent's moves:** any move between the open statuses (`todo`, `plan`, `approved`, `running`, `verify`, `blocked`)
  but into `approved`, to `done` in a lane an agent closes or with no lane, and to a stricter lane.
- **A person's moves:** to `approved`, to `done` in a lane a person closes, to `cut`, from `cut` back to `todo` or
  `plan` (it empties `finished`), and to a looser or equally strict lane (none is the loosest). `bonsai task` refuses
  them in an agent's session (`person-only`), where it prints the preview and fingerprint: hand the person the line.
- **Refused for everyone:** a move out of `done`, or out of `cut` to anything but `todo` and `plan` (`transition`);
  `blocked` with no `--why` (`why-needed`); in a lane that needs approval first, `running`, `verify` or `done` for a
  task not `approved` since it last read `todo`, `plan` or `cut` (`approve-first`, judged from git history).
- **Commit each move on its own.** `bonsai task` refuses (`commit-first`) to bring a task back from a cut not yet
  committed, and to move one on from `todo` or `plan` while the step back to it is not: commit the task file, then run
  the command again.
- **A move the person gave in chat** is for the session they talk to alone (with a
  team of roles, the orchestrator):
  `bonsai task move <id> <status> --via chat --words "<their words>" --yes`, their words as they said them, logged with
  the move. It is refused in a session started for a task (`chat-in-task`) and by the guard from a subagent.
- **A lane made stricter** on a task already running: move it back to `plan` first, so its approval is judged as the
  new lane asks.
- **Left over after leaving `blocked`:** a `blocked_by` written as a list (an old format 0 file) stays as it was, and
  `bonsai check` does not name it: empty it by hand.

**Before you finish:** every field in the table is in the frontmatter, in the template's order; `id` is new in the
folder and starts the file's name; each `done_when` line can be checked by someone who did not build the work; and
`bonsai check --json` reports no finding for the file.
