# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.4.0] - 2026-12-31

> A bug says when to fix it and how bad it is, and a cut task can come back. Formats set 17 adds two optional fields to
> `bonsai.bug/1` and two columns to the bugs page; set 18 adds two moves out of `cut`. Every bug and task file written
> before reads as it is. base 1.6.0 has the text that explains both, and needs this release.

### What a person can now do
- **Give a bug a priority and a severity.** Priority is when to fix it: `urgent` (now, before other work), `high` (next,
  once nothing urgent is left), `medium` (in its turn, after the high ones), `low` (when there is time). Severity is how
  bad it is when it happens: `critical` (data, a secret or a guard is lost or open), `high` (something the person or an
  agent uses does not work), `medium` (it works, with an annoyance), `low` (looks or wording). `bonsai bug add` and
  `bonsai bug edit` take `--priority` and `--severity`, `""` clears one, and any other word is refused.
- **Leave them out.** A bug with neither is valid and reads as not judged (`null` in the file and in `--json`), never as
  a default level.
- **See and filter by them.** `bonsai bug list` shows both and keeps some with `--priority` and `--severity`, where `none`
  finds the bugs not judged yet; the bugs page has a column for each.
- **Bring a cut task back,** to `todo` or to `plan`, in every lane: `bonsai task move <id> todo`. Only a person may, in
  their terminal, through the studio, or in chat with their words. It empties the finish date and keeps the rest. In a
  lane that asks for approval first the task needs a new one: an approval from before the cut never counts. Nothing
  moves out of `done`.

### Fixed
- **An old approval no longer restarts a task** (BUG-167). A task sent back to `todo` or `plan` could run again on the
  approval it had before, if the moves between were never committed. `bonsai task` now refuses the next move until the
  step back is committed.

### What changes when you install it, in every linked project
- **Move every machine and the project's CI to this release before you rebuild the bugs page** (`bonsai check --write`).
  Bonsai 1.3.0 reads bug files with the new lines, but `bonsai check` in it reports an error on a page with the new
  columns, and following that error's advice rebuilds the page without them. The bug files lose nothing.
- **A page 1.3.0 wrote is out of date, not broken:** `bonsai check` warns (`tables`) until the page is rebuilt.
- **No bug file needs a change.** The first `bonsai bug` write to an old one adds the two lines as `null`.
- **Move every machine and the project's CI to this release before the first cut task is brought back.** `bonsai check` in
  1.3.0 reports one as an error (`task-moved-out`) for as long as the task is open.
- **`bonsai task move` asks for a commit at two points, in every lane** (`commit-first`, exit 4, naming the file): the
  cut, before the task comes back; and a step back to `todo` or `plan`, before the next move. A program that moves tasks
  should commit each move on its own.
- **No task file needs a change.**
- Tasks keep `bonsai.priority` with its own words: `now`, `next`, `later`, `parked`.
- **No hook line changes,** so `--allow-exec` is not needed. Move each project's base to 1.6.0 with `bonsai pack set`; the
  workflow pack stays at 1.4.0.

### The way back
Install 1.3.0 again (`sh get-bonsai.sh 1.3.0`; on Windows `-Version 1.3.0` after `.\get-bonsai.ps1`), set each project's base
back to 1.5.0 with `bonsai pack set`, and run `bonsai check --write` with it, which rebuilds the bugs page without the two
columns. 1.3.0 was tried on bug files 1.4.0 wrote: it lists, shows and edits them, and keeps every level set.
A task brought back from `cut` is an error to 1.3.0's `bonsai check` (`task-moved-out`) while it is open. The task file
is not damaged and 1.3.0 still moves it; the error ends once the task is `done` or `cut` again.

## [1.3.0] - 2026-12-28

> Several tasks run at once, each agent held to its own. Formats set 16 adds the active-task cases of an agent's own
> task and changes what the log's and the sessions table's `task` mean for a subagent; every file written by 1.2.0 reads
> as before. Needs base 1.5.0 and, where a project has it, the workflow pack 1.4.0 for the text that says how.

### What a person can now do
- **Run several tasks at the same time.** Each builder may change only the protected files its own task allows, and its
  log lines and hours are filed under that task. An agent's task is the one its brief names, fixed when it starts;
  opening another agent's brief gives it nothing. When Bonsai cannot tell an agent's task, it grants nothing and says
  why. This works where a project's packs declare roles; elsewhere two running tasks still grant nothing.
- **Be the only one who widens a task.** Only the session you talk to may change a task's list of allowed files
  (`bonsai.allows`) with the edit tools; every other agent is refused. Where packs declare roles, the agents that
  session starts, and a session started as a role, are also refused a shell line that writes a task file. The session
  you talk to is not held by that shell rule.
- **Stop a task and reach every agent on it.** `bonsai stop <task>` now holds an agent by its own task as well as by its
  brief, so a builder restarted on a dead builder's brief stops too (BUG-165).
- **See who works on what.** `bonsai agents` shows the task each agent was fixed to, and the warning about several
  running tasks says who gets what.
- **base 1.4.0's comment standard** (T-6049), already released: the skill `base:code-comments` says a comment in code
  tells only what the code cannot show, and base's block tells every session to open it before changing code. The
  workflow pack's 1.3.0 holds work to it.

### What changes when you install it, in every linked project
- **Install it with no agent running.** An agent already at work gets no protected file from then on, and its hours are
  filed under `none`. Start the work again with a new brief to a new agent.
- **The session you talk to gets no protected file while several tasks run.** It briefs a builder, or waits until one
  task runs.
- **An agent never changes task.** Other work is a new brief to a new agent.
- **A climb is red on another task's branch:** the guard rung refuses a branch that another open task names as its
  `bonsai.branch` and the climbed task does not.
- **Copying a folder's contents into the project's top is refused** (`cp -r dist/* .`), where packs declare roles, to
  the agents your session starts and to a session started as a role, since it could land on the task folder. Naming
  the files, or the folder, passes. The session you talk to is not held by it.
- **No hook line changes,** so `--allow-exec` is not needed. Move each project's packs with `bonsai pack set`: base to
  1.5.0, workflow to 1.4.0.

### Limits
- **The shell rule stops mistakes, not an agent set on getting past it:** a script, an interpreter or a tool the guard
  does not read can still write a task file.
- **Ladder climbs still go one at a time on a machine.** A second one waits, then says when to try again.

### The way back
With no agent running, leave at most one task `running`, install 1.2.0 again (`sh get-bonsai.sh 1.2.0`; on Windows
`-Version 1.2.0` after `.\get-bonsai.ps1`), and set each project's packs back with `bonsai pack set`: base to 1.4.0, the
workflow pack to 1.3.0. Under 1.2.0 two `running` tasks grant nothing again. It reads what 1.3.0 wrote: `status`,
`check`, `agents` and `logs` were tried on a project 1.3.0 had worked in; working on in it with 1.2.0 was not.

## [1.2.0] - 2026-12-22

> A task moves by command, in every project, and a person can halt the agents working one. Formats set 15 adds
> `bonsai.taskmove/1` and `bonsai.stop/1`, new fields in `status --json` and two log events (`task`, `halt`); every
> file written by 1.1.1 reads as before. Needs base 1.3.0 for the text that says how.

### What a person can now do
- **Move a task with one command.** `bonsai task move <task> <status>` and `bonsai task lane <task> <lane>` show what
  will change (who may make the move, what it needs, each field before and after, a fingerprint) and write it with
  `--yes`. `--expect` writes only the move that was previewed, `--from` only if the task still reads what you read.
  Bonsai refuses a move the rules never make (out of done or cut), blocked with no reason, and, in a lane that asks for
  approval, running before it. It writes the dates and the reason itself and logs who made the move and how.
- **Give a move in chat.** In the session you talk to, "approve it" is applied with your words logged
  (`--via chat --words`). Builders and other subagents are refused.
- **Stop agents.** `bonsai stop <task>` (or `--agent <id>`) refuses the agents working it everything but their report,
  from their next tool call, with your words; `--clear` lifts it and `--list` shows what is stopped. The session you
  talk to goes on, unless you started it for that task. It is yours alone: an agent is refused.
- **See every move and label.** `bonsai status --json` lists every label's full definition and every move a task, a bug
  or a pack's document may make, so a board or a program copies neither.
- **Find task mistakes.** `bonsai check` finds: blocked with no reason (or a reason on a task that is not blocked), a
  dependency that names no task, dependencies in a circle, a task moved out of done or cut, and a missing start or
  finish date. It warns of a dependency on a cut task, two tasks running, a parked task running, and history it could
  not judge.
- **base 1.2.0's `bonsai.priority`** (T-6037), already released: what matters most on a task, one of `now`, `next`,
  `later` or `parked`.

### What changes when you install it, in every linked project
The new rules are in the program, so they hold in every linked project as soon as `bonsai` is updated, whatever packs a
project has.
- **No hand edit of a task's status or lane line.** The guard refuses it and names the command. An agent following older
  text that says to edit the line is refused and pointed to `bonsai task`; move each project to base 1.3.0 (and the
  workflow pack to 1.2.0) for text that says so from the start.
- **A new task file starts at `todo`**, then moves by command.
- **The ladder's guard rung judges a branch's task files the same way:** a status or lane changed by hand on a branch
  turns it red.
- **`bonsai check` may turn CI red** once a project's CI installs 1.2.0: the findings above are findings. Run
  `bonsai check` in each project first and fix them. Missing dates are judged only for tasks moved after the project
  takes 1.2.0.
- **Run `bonsai update` in each project and commit the lock** (`--yes` to write): it records that the project is on
  1.2.0, which is where the date check starts. Until then `bonsai check` warns that dates are not judged. No hook line
  changes, so `--allow-exec` is not needed for this.
- **Move each project's packs** with `bonsai pack set`: base to 1.3.0, workflow to 1.2.0.

### Limits
- **These are tripwires, not walls.** An agent determined to get round them (a script, an interpreter, a shell write
  onto a status line) can. `bonsai check` finds some forbidden moves afterwards, from git history. The record of a
  chat move shows that it was claimed, not that a person said it.
- **A stop reaches an agent at its next tool call.** It ends no process, and an agent that makes no call is not reached.
  One that tied no brief is reached by its id (`bonsai agents`). A stop by task can miss, once, calls an agent makes
  side by side with its very first one; the next call is held.
- **Time spent stopped counts against the agent's budget,** and so do its refused calls. An agent stopped for long may
  need a newer brief once you lift the stop.
- **A stop is weaker where a project's packs declare no roles.** There is no second hook line there, so a stopped
  agent's reads and searches go on, and a shell write onto the stop notes is not refused (a delete is).
- **Known holes:** GNU `parallel` is not read, so it can carry a person's command past the guard (BUG-160); through the
  PowerShell tool, `env X=1 bonsai ...` passes it (BUG-161); a secret typed into `--why` reaches the task file, though
  the log redacts it (BUG-162); calls an agent makes side by side before its brief is tied may be judged by its role's
  default budget, not the brief's (BUG-163).

### The way back
Type these in terminals of your own, not in Claude Code. The installer needs `gh` 2.97 or newer, logged in
(`docs/install.md`).

1. Install 1.1.1 again on each side you updated. Linux and WSL, as yourself:

   ```sh
   curl -fsSLO https://raw.githubusercontent.com/LastStep/Bonsai/main/install/get-bonsai.sh
   sh get-bonsai.sh 1.1.1
   bonsai --version
   ```

   Windows, in a normal PowerShell (not as administrator):

   ```powershell
   curl.exe -fsSLO https://raw.githubusercontent.com/LastStep/Bonsai/main/install/get-bonsai.ps1
   powershell -NoProfile -ExecutionPolicy Bypass -File .\get-bonsai.ps1 -Version 1.1.1
   bonsai --version
   ```

2. In the main checkout of each project that moved to base 1.3.0, on its base branch: run this, read the preview,
   answer `y`, then run the two commit lines it prints.

   ```sh
   bonsai pack set base@base-v1.2.0 --downgrade
   ```

3. In each project that moved to the workflow pack 1.2.0, the same way:

   ```sh
   bonsai pack set workflow@v1.1.0 --downgrade
   ```

4. In each project, `bonsai check`.

The task files need nothing: 1.1.1 reads them. A stop in force no longer holds under 1.1.1. A project whose CI moved to
1.2.0 moves its pin back too. If the guard blocks every call of a Claude Code session, start it with its hooks off
(`claude --continue --settings '{"disableAllHooks": true}'`) and put it right from there.

## [1.1.1] - 2026-12-14

> From the studio's asks, and a Go security fix. No format changes: every file written by 1.1.0 reads as before, and
> `bonsai check --json` keeps its shape.

### Added
- **`status --json` names the task link of run reports and bugs**: Bonsai's `run` and `bug` kinds under `documents`
  now carry `task_field: "task"`, as a pack's plan kind does, so a program finds the field linking a document to its
  task from the status alone, without its own table of Bonsai's formats (T-6032).

### Changed
- **`bonsai check` lists every bad field in a document**, each with its field and line, where it named only the first
  (T-6029). A file the reader cannot read at all still reports its first problem only, and every other reader of a
  document refuses with the same first problem as before.

### Fixed
- **Built with Go 1.27.5** (T-6033), for GO-2026-7038: excessive memory from unused JSON errors while decoding, in
  the standard library's `encoding/json`, which Bonsai reached when reading its release and agent records.

## [1.1.0] - 2026-11-19

> Bugs become Bonsai's own documents: one file each, one command to change them, one generated page. Formats set 14
> adds `bonsai.bug/1`, `bonsai.bugs/1` and `bonsai.buglist/1` and a `bug` event in the log; every file written by 1.0.3
> reads as before, and a register kept by hand is left exactly as it is until its project moves it. Needs base 1.1.0
> for the skill that says how; the workflow pack's own `bugs` kind goes from its release 1.1.0.

### Added
- **Each bug is its own file** (`bonsai.bug/1`, `BUG-012.md`): what goes wrong, where, who found and who filed it,
  where it stands (`open`, `fixed`, `wontfix` or `watched`), the commits that fixed it and the days, with a free body
  for how to repeat it. They live in the folder `bonsai.yaml` names under `documents.bug` (absent: `bugs/` beside the
  bugs page; `bonsai init` writes both lines). `bonsai check` holds each file to its format, and two files with one id,
  or a fixed bug with no closed day (unless it was carried over from an old register), are findings.
- **`bonsai bug`**: `add` files a bug at the next free id (an id is never reused); `fix`, `wontfix`, `watch` and
  `reopen` move it and write the status, the day and who in one step; `edit` changes its text; `list` and `show` read
  them (`--json`: `bonsai.buglist/1`). `fix --commit` refuses a commit the repository lacks. Every write lands in the
  main checkout's folder wherever it runs, under a lock, and is logged with who made it. It is the one way a bug's
  status changes, in every project, whatever `status_writes` says (that switch is for tasks only).
- **The bugs page is generated**: `bonsai check --write` builds it from the bug files at `documents.bugs`'s place
  (`work/bugs.md` by default), as Open, Watched, Fixed and Won't fix tables, newest first. It is written only while it
  is missing or carries its generated marker (`format: bonsai.bugs/1`): a register kept by hand is never overwritten,
  and `bonsai check` names it with the warning `bugs-not-moved` (never a finding). A marked page that is out of date
  is the `tables` warning.
- **The guard holds bugs**: a hand edit of a bug file's status line is refused in every project, naming `bonsai bug`,
  and a new bug file by hand starts at `open` only; the generated page is refused to hand edits and deletes, and to an
  agent's shell write, while it carries its marker. A role that changes nothing cannot use `bonsai bug` to change a
  file.
- **A `bug` event in the log** for each add, carry-over, field change and move, with the bug's id, what changed and who.
- **`status --json` lists both kinds** under `documents` (`bug` and `bugs`).
- **base's `bug` skill** (`base:bug`): the bug file's fields and an example, every `bonsai bug` subcommand, and the
  steps for moving an old hand-kept register to bug files, row by row, with a check that every old id has a file before
  the old page is deleted. There is no import command: each project's own agent moves its register by the skill. The
  fields table of base's `workspace` skill gains `documents.bug` and `documents.bugs`.
- **Bonsai installs in one command** (T-6020): `install/get-bonsai.sh` (Linux and WSL) and `install/get-bonsai.ps1`
  (Windows PowerShell 5.1), fetched from main's raw files, take the newest release or a named one, check the
  archive's SHA-256 against its `checksums.txt` and its provenance with `gh attestation verify` as the install page's
  lines do, and only then run the release's own installer. Each refuses, naming its next step, when `gh` is missing,
  older than 2.97 or not logged in, for a version that is not one, a machine with no build, and (the sh one) under
  `sudo`. No option skips a check. `docs/install.md` and the README name them; the manual lines are as they were.

### Changed
- **The workflow pack's `bugs` kind is Bonsai's own now**: a pack that still declares it (workflow 1.0.2) is not refused;
  its declaration is set aside with the warning `kind-set-aside`, naming `bonsai pack set`, and Bonsai's kinds are in
  force. Taken to workflow 1.1.0, the pack declares no `bugs` kind and its `bugs` skill points to `base:bug`.
- **base's block** names `base:bug` among the skills a session opens for a document's template.

## [1.0.3] - 2026-11-06

> Speed and a CI count, from the first projects on 1.0.2. No format changes: every file written by 1.0.2 reads as
> before.

### Fixed
- **`bonsai status` and `bonsai check` are fast in a project with a large log** (BUG-137): a project whose
  `.bonsai/local/log/` held 58 MB took about 8 s for `status --json`; it now takes about 0.25 s when nothing changed
  since the last run, and under 2 s on a first run, with the same output. The sessions table check keeps what it read
  from each log file in `.bonsai/local/cache/sessions.json` (never committed; deleting it costs one slower run) and
  reads a file again only when its size or time changed; the schemas' patterns are compiled once.
- **A ratchet counted by a rung's `capture` no longer falls by one per accepted skip under `ladder --ci`** (BUG-138):
  the marked tests `ci_marked_tests` lets skip in CI are added back, as they already were on a rung whose tests are
  the count, so a floor met locally holds in CI. A marked test that ran is not counted twice.

## [1.0.2] - 2026-11-05

> The pack command: a project's packs are added, removed, moved and checked from the command line, each change in one
> preview and one `--yes`, instead of a hand edit of `bonsai.yaml` and an update. No format is removed or renamed:
> formats set 13 adds `bonsai.packs/1` and new fields at the end of `bonsai.changes/1` and `bonsai.status/1`, and
> every file written by 1.0.1 reads as before.

### Added
- **`bonsai pack`**: `pack set <id>@<ref>` moves a pack to another version, `pack add` links one more and `pack
  remove` takes one out, each in one preview (the `bonsai.yaml` line and everything the update changes) and one
  all-or-nothing `--yes`. Only the ref's text changes on its line; its comment stays. `pack outdated` lists each
  pack's version against the newest release of its source (formats set 13: `bonsai.packs/1`).
- **Plain `bonsai status` shows whether a pack has a newer release**, offline, from what `pack outdated` or `status
  --full` last read (`packs[].ref` and `packs[].newer`).
- **`--expect <fingerprint>`** on `update` and `pack`: the `--json` preview prints the plan's fingerprint, and a
  `--yes` given it writes nothing (`plan-changed`) if the plan built now differs.
- **`bonsai.changes/1`** carries the `bonsai.yaml` edit, the protections a plan takes away, update's memory and
  cache lines (BUG-017), the fingerprint and the word that printed it.
- **What a pack move changes:** `pack set`'s preview lists the pack's own commit titles between the locked version
  and the new one (at most 30, limited to its folder; `--json`: `pack_changes`), and `pack outdated --changes` does
  the same for every pack behind.
- **`pack set --all`** moves every pack behind to its newest release in one preview and one `--yes`; a pack at a
  commit or a branch is left and named.
- **`pack show <id>`**: one pack's version, source, needs, skills, roles, deny rules, protected paths and newer
  release, offline (`--json`: `bonsai.packs/1`).
- **A session's opening context names the packs behind** (`Packs behind: ...`), from the cache, with no network.
- **Commit lines:** after `update --yes` or a `pack` `--yes`, the two commands that commit the files written, one per
  line (`--json`: `commit_lines`), so they work in PowerShell too. A file whose path no shell line can name safely
  (a quote, a character outside plain ASCII, a git pattern character, a leading `-`) gets no commit lines: the next
  step says to commit the files by hand, and why.
- **The old plugin marketplace's hint:** after a move that renames the workspace's marketplace, the plugin step names
  the old one and the command that removes it, to run once no other checkout uses it (BUG-107, in part). Nothing is
  removed for you.

### Changed
- **A move to an older release tag needs `--downgrade`** (`pack-downgrade` without it); a commit, a branch or a tag
  with no version number is never judged a downgrade.
- **A pack version this machine cannot run is refused before anything is written** (`pack-needs`): one whose
  `needs.claude_code` is newer than the Claude Code here, or whose `pack.yaml` is in a format this Bonsai does not
  read. Only `pack set` and `pack add` refuse; `check` and `status` still warn (spec section 7).
- **A plan that takes protections away is a person's to write**: a pack taken out, or a version that drops a deny
  rule or a protected path. In an agent's session its `--yes` is refused, whatever the task grants, for `update`
  after a hand edit of `bonsai.yaml` as for `pack`.

### Fixed
- **Bonsai's own newer-release line** no longer calls the installed release current against a record naming an
  older one: it reads unknown and names `bonsai status --full` (BUG-139).

## [1.0.1] - 2026-10-26

> Fixes from linking Bonsai 1.0 to its first existing projects. No format is removed or renamed: `bonsai.yaml` gains
> one optional list, and every file written by 1.0.0 reads as before.

### Added
- **`never_read`** in `bonsai.yaml`: paths no agent reads, written as Claude Code's own `Read(/<path>)` deny rules
  (`bonsai init --never-read`). Claude Code applies them best effort to its file tools and the shell reads it
  recognises; its sandbox is what blocks other shell reads. Taking a path out is a looser setting, as for
  `never_edit` (formats set 12).
- **`bonsai init` links several packs at once**: `--source`, `--ref` and `--path` are given once per pack and paired
  by order, so a project with two packs is linked in one step. A pack with roles added later by `bonsai update`
  still asks for `--allow-exec`, and the preview says why.
- **`bonsai check` finds a time stamp in the future** (`future-stamp`): a stamp more than 10 minutes after the UTC
  now, or a day after the UTC today, however the file was written.
- **The ladder keeps a copy of each climb's result by commit**, `.bonsai/local/ladder/<task>/<sha>.json`, so a later
  climb of another commit under the same task no longer takes the earlier proof away. `<task>.json` stays the latest;
  the copies are cleaned by the same `generated.ladder` rule.

### Changed
- **Rung 0 on the base branch** judges the commits the base branch has that its upstream does not (work built
  straight on `main` and not yet pushed); with no upstream, the result's `not_judged` says those commits went
  unjudged.
- **The guard lets a `git mv` fed by a loop, `xargs` or a pipeline pass** (`move-unnamed`): a move loses nothing git
  cannot undo, and rung 0 judges what moved. A named guarded destination, or a guarded file named in the loop's list,
  is still refused; plain `mv` and every delete fed the same way are still refused.

### Fixed
- **Git LFS checkouts climb clean**: an LFS file reads clean when its bytes hash to the SHA-256 and size HEAD's
  committed pointer names, with HEAD's executable bit; git-lfs need not be installed, and no filter is trusted.
- `bonsai check`'s `missing-path` no longer judges a backticked path git ignores, so a clone and the real checkout
  give the same findings.
- A relative `bonsai message --pointer` into `.bonsai/local/` sent from a worktree is read in the main checkout,
  where Bonsai keeps it.
- `config-uncommitted`'s next step for a first commit names the exact command; the README's first project asks for
  the line its rung checks.
- The `base` pack's words: the `message` skill says a new message's id is at `.message.id` in `--json`; the `memory`
  skill says a title holding `: ` is quoted.

## [1.0.0] - 2026-10-25

> **Bonsai 1.0 is a new product.** It gives a project the structure Claude Code agents work inside: formats, packs,
> guards, a recorder and a ladder that proves work is done, from one Go program on Linux (and WSL) and Windows. It
> shares no code with 0.4.3, the old product's last release, which stays at tag `v0.4.3`.

### Added
- **The `bonsai` program** (`cmd/bonsai`), with these words: `init`, `update` and `unlink` (link a project to packs,
  bring them to the refs in `bonsai.yaml`, take Bonsai out again), `status` and `check` (one workspace at a glance;
  findings on the lock and the files), `hook` (what Claude Code's hook lines call), `ladder`, `ask`, `answer` and
  `asks`, `logs` and `log`, `message` and `messages`, `agents`, `settings` and `labels`. Every word takes `--help`;
  every word but `hook` takes `--json`; without a terminal none prompts; each refusal names its next step.
  `bonsai --help --json` prints every word, flag and exit code as one document.
- **The formats** (`formats/`): 29 JSON Schemas (`bonsai check --schema <format>` prints any), examples, trick files
  for readers with their expected outcomes, a manifest of every file's bytes, and a Go test.
- **Packs**: `base` (`packs/base/`, Bonsai's own: the templates of its documents as skills, the operating skills, the
  walls and Bonsai's four labels; it carries no code) and a template for a new pack (`packs/template/`). The
  `workflow` pack (roles, lanes and protocols) lives in its own repository.
- **The guard**: Bonsai's hook lines run the `bonsai` installed at `/usr/local/bin/bonsai` (Linux and WSL) or
  `C:\Program Files\Bonsai\bonsai.exe` (Windows), never one found on the `PATH`, and refuse every edit and shell
  command while it is missing.
- **The installers** (`install/install.sh`, `install/install.ps1`) for those two places.
- **The ladder**: `bonsai ladder --task <id>` runs the project's rungs and writes the result a named session's stop
  gate reads before the session may end.
- **A `windows` CI job**: the tests and `go vet` on `windows-latest`, beside the Linux `test` job.
- **The stop gate names its rule**: every block ends with a `rule:` line, as the guard's refusals do, and the rule
  words are checked against the words a refusal may not print.
- **One clock, in UTC**: `bonsai now` prints the time to write in a record (`--day`, `--iso`, `--local`); every time
  Bonsai writes or checks is UTC (formats set 11, `bonsai.now/1`), and printed times show in the person's zone with
  its offset (`--utc` prints them as stored). The guard refuses an edit that writes a fresh stamp far from the clock
  (`time-not-now`), and a hook line puts the time in front of the model at each prompt and subagent start.
- **Answering by letter**: `bonsai answer <key> --choice B` (or `b`, or `2`) answers a Decide with that option;
  `bonsai ask --status` shows each option's letter. The record keeps the option's whole text.
- **Other agents count as agents**: beside Claude Code's own marker, `AI_AGENT`, `PI_CODING_AGENT`,
  `CODEX_THREAD_ID`, `GEMINI_CLI`, `CURSOR_AGENT`, `OPENCODE` and `GOOSE_TERMINAL` make the person's commands refuse
  (`update --allow-exec`, `unlink`, accepting looser checks, `settings set`, `labels`), naming the marker found.
- **The stop gate reads the run report as `bonsai check` does**: a named session may not end on a run report check
  would reject (`stop-bad-run-report`).
- **`bonsai check` warns while `bonsai.yaml` is not committed** (`config-uncommitted`): on a project with no commit
  yet, or one whose `bonsai.yaml` differs from what is committed, since a climb and the stop gate refuse it then; the
  next step is the person's commit.
- **`docs/features.md`**: every capability by area, with its limits and its open bugs.
- Where to start: [`README.md`](README.md), and `docs/install.md` for the install lines.

### Changed
- **`go.mod`** needs only the standard library.
- **`make build`** builds with `-trimpath`.
- **A pack kept in a subfolder** (`base`, in `packs/base`) counts only tags that start with its name (`base-v1.0.0`)
  as its releases, so `bonsai status` no longer reads Bonsai's own `v` tags as newer `base` releases. A pack at its
  repository's top (`workflow`) keeps its plain `v` tags.
- **After a pack is added or moved**, `init` and `update` say that a Claude Code session already open in the project
  loads the pack's skills only after `/reload-plugins` or a fresh start.
- **The guard's refusal after a `cd` it cannot follow** (a role that changes nothing, writing a relative path after
  `cd $DIR`) says so and asks for the file by its full path; what it refuses is unchanged.
- **A climb's printed lines** name no other program: the leftovers line gives a count and process ids (the names stay
  in the result file and in `--json`), and no printed line names a step of Bonsai's own build plan.

### Removed
- **The old product's code** (the commands, the embedded catalog and guides, the documentation site and its deploy
  workflow) and **`make install`**: `go install` would put a `bonsai` in front of the installed one on the `PATH`.
- **The old product's demo** (`assets/demos/`): the README shows 1.0's own, in `docs/demos/`.

### A 0.4.3 workspace
`bonsai init`, `update` and `unlink` refuse a checkout that holds 0.4.3's `.bonsai.yaml` or `.bonsai-lock.yaml`
(`old-workspace`, exit 4) and change nothing in it. Moving a 0.4.3 workspace to this Bonsai is not part of 1.0: keep it
on 0.4.3, whose binaries and `brew install LastStep/tap/bonsai` stay where they are.

## The old product

The old product's changes, 0.1.0 to 0.4.3, are in this file at tag
[`v0.4.3`](https://github.com/LastStep/Bonsai/blob/v0.4.3/CHANGELOG.md). 1.0 carries none of them.
