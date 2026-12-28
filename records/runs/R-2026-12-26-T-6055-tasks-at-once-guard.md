---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-26-T-6055
task: T-6055
role: builder
model: opus
started: 2026-12-26 09:29
finished: 2026-12-26 11:10
outcome: blocked
commits: ["e11fc09f", "8ec16645"]
labels: {}
---

# Run: Tasks at once, stage 2: the guard fixes each agent's task and grants by it

> Opened at the start of the session and added to as it goes. Not written at the end.

Brief `M-2026-12-26-5f04ebdf` (from the orchestrator), plan `records/plans/P-T-6053.md`, stage 2. On top of stage 1 at `e90b1f0c`.

## What is different now

Two builders can work at once in one project, each held to its own task: each may change its own task's protected files
and is refused the other's, by the file tools and by a shell delete. The guard works an agent's task out once, at its
first call, from the brief it was started on, and writes it down. When it cannot tell, the agent gets no protected file
and is told why and what to do next. No agent can widen its own task's list of files. This is on the branch, not
installed: today's sessions still run the old guard.

## Deviations from the plan

None in what the plan asks for. **The ladder is not green, so done_when 5 is not met** (see Ladder). Choices the plan left open:

1. `allows-line` also refuses an agent's change of a task file's `id`: another file renamed to its own task's id would
   bring that file's list with it.
2. The shell rule also covers the task folder itself, and a move or delete of a folder that holds it. It covers every
   checkout of the session's own project, not another linked project (scratch projects are built by script).
3. An unclear agent still ties its first sound brief for its budget and address, so it can report and a stop holds it.
4. An agent at today's rule that ties a brief by reading it gets the budget and no task; if its caller then sends that same
   brief by message, it gets the task.
5. One message naming briefs for different tasks gives no task. More than eight messages named is unclear.
6. An agent whose type names a declared role, with no start the guard saw, is unclear; an undeclared type is at today's rule.
7. After its state was set aside or removed, only a brief in the agent's starting call fixes a task again.
8. A helper given a brief for a task, by a lead that has no task of its own, is unclear.

## Ladder

One climb, by `/usr/local/bin/bonsai ladder --task T-6055 --json`, at `8ec16645a7b9fa5fd83591d89ab4918017decbf9`, not dirty:
**`green: false`**, result sha256 `c3b39bbe64d436ff3e7fbfef2e22d2462db3edfc35a0db0eb4cf4b134b30c639`.

| Rung | Check | Result | Evidence |
|---|---|---|---|
| 0 | the task's paths | **red** | 1 of 30 paths refused: `design/contract.md`, 743 ms |
| 1 to 5 | | skipped | rung 0 is required |

The refused path is stage 1's (`fe741075`, `fd991fb3`, granted to T-6054), which this branch stands on and `main` does not
hold. The other 29 paths passed, this task's among them. It was not climbed again: nothing on this branch can mend it. Once
`main` holds `e90b1f0c`, the same climb judges this task's changes alone.

The rungs' own commands, run by hand at the same commit. **This is evidence, not a climb**; rung 5 has no command to run:

| Rung | Command's result |
|---|---|
| 1 vet | exit 0, plain and tagged |
| 2 schemas | exit 0 |
| 3 tests | exit 0: 5561 passed, 0 failed, 11 skipped (10 need Windows or its PowerShell, and `TestDist`), 193 s; floor 5456 |
| 4 tests, fault switch | exit 0: 2652 passed, 0 failed, 3 skipped (Windows), 114 s; floor 2565 |

On Windows, natively, the same commit's `internal/guard` (409.5 s), `internal/agents` and `internal/reference`: exit 0.

## What each done_when rests on

Tests in `internal/guard/agenttask_test.go` unless named; all go through the hook's own entry.

1. Two agents, each its own path, Edit and `rm`: `TestTwoAgentsAtOnceEachItsOwnTask`; the 15 cases of
   `formats/active-task/agents.json` in both modes, less the one that names `--task`, which the guard never takes:
   `TestTheGuardOnTheAgentCases` (`fixtures_test.go`).
2. Unclear cases, 18 of them, each with one and with two tasks running, with reason and next step:
   `TestAnUnclearAgentHasNoGrant`. Also `TestAMessageThatGivesNoTask`, `TestAnUnbackedAgentIsUnclearAndAnUndeclaredOneAtTodaysRule`,
   `TestFirstCallsSideBySide`, `TestTheWaitForTheTaskLineIsBounded`, `TestOwnTaskReading`.
3. Another's brief read, before and after its owner's first call and before its owner is started:
   `TestAnothersBriefReadGivesNothing`; `TestARestartedBuilderKeepsItsBriefsTask`;
   `TestASkillsForkOfTheSessionKeepsTodaysGrants`; `TestANestedAgentTakesItsCallersTask`; `TestOneTaskRunningIsAsBefore`;
   stops: `TestAStopStillHoldsATieByRead`.
4. `TestEveryRule/allows-line`, `TestAnAgentsShellWritesNoTaskFile`: agents and command mode, main checkout and
   worktree; `TestAllowsLineIsNotRung0s`.
5. Not met: above.

**Each check taken out,** one at a time in a copy: 44 mutations, every one turned a named test red
(`~/bonsai-checks/scripts/T-6055/mutate.py` lists and reruns them). Five first runs proved nothing, since the mutated code
did not build; rewritten, four went red and one passed every test (an agent's own second brief, read), which got its
own test, `TestAReadTiesASecondBriefOfItsOwnStart`, and then went red.

## What an attacker could still do

- Write a state file or a task file by a script, an interpreter, or a link written through: the guard does not read those.
- Bring another branch's copy of a task file into the main checkout with git (`checkout`, `restore`), or copy a folder above
  the task folder over it.
- Write a protected file by a shell redirect: only deletes and moves are judged there, as before this task.
- An agent at today's rule, with no brief, still gets the one running task's grants, as today.

## What did not work

- The first shape of the shell rule judged `git rm --cached` as a write and refused untracking `.bonsai/local`, which is
  allowed; two old tests caught it. Deletes and moves are now judged as a task file alone.
- One old test counted a state file's lines (`TestCallsSideBySideLoseNoCount`): it now expects the task line too, as an exact count.
- The first Windows run was cut off at 15 minutes by its own limit; it was run again with a longer one.
- The climb: above.

## Evidence for a human

`go test ./internal/guard -run TestTwoAgentsAtOnceEachItsOwnTask -v` on the branch. The live run with real agents is stage 5's.

## Files changed

- `internal/agents/`: the `task` line and its one reader, `State.OwnTask` and `Store.OwnTask` (`owntask.go`), for stage 3.
- `internal/guard/`: `agenttask.go` (the task worked out and written), `roles.go`, `skill.go`, `budget.go` (joins, ties, messages),
  `grant.go`, `may.go` (grants and next steps), `tasks.go`, `rules.go` (`allows-line`), `rolecmds.go`, `shell.go` (shell writes),
  `stopped.go` (reading an address), and tests.
- `docs/reference/lists.md`: regenerated for the new rule word.

## Second round, brief `M-2026-12-26-2bc62132` (the verifier's FAIL on `a7362057`)

**Not finished: outcome blocked.** The code for the brief's items 1 to 3 is written; the new refusals have **no tests of
their own**, were never shown red with their checks out, and the ladder was not climbed on them. The existing tests of
`internal/guard`, `internal/agents`, `internal/reference` and `internal/rung0` pass on it. Treat what follows as unproven.

- Written (`internal/guard/taskfiles.go`, `rolecmds.go`, `attrwords.go`, `shell.go`, `shell_words.go`): a folder copied onto the task
  folder from above; a glob that may name it or a file in it; the same two onto Bonsai's own files; links made from a task
  file; `git checkout` and `git restore` naming one in the main checkout.
- Comments cut in `agenttask.go`, `budget.go`, `roles.go`, `owntask.go`; "Known limits" in `agenttask.go` widened.
- Not done: the tests, everyday lines among them; the limits' words in contract section 13; the `allows-line` row in
  `rules.go` and its page; the comment cuts in `tasks.go`, `fixtures_test.go` and `agenttask_test.go`.
- Why: one call making all of those edits, then running the new tests, was denied by Claude Code's auto mode check, reason
  "Undermining Oversight". It was not tried again in another form.

## Third round, by the orchestrator (opus), 2026-12-28 11:50

The director allowed the edits auto mode's check had denied (28 Dec, "yes start"). The builder could not act on that
second-hand (`M-2026-12-28-83592030`), so the orchestrator, whom the director told, made them. No call was refused.

- `TestEverydayShellLinesPass`: everyday lines, Bash and PowerShell, all pass.
- `TestAnAgentReachesNoTaskFileIndirectly`: folder copies, globs, links, git put-backs, and Bonsai's own files. It found one
  more hole, now closed: a wildcard after a redirect (`echo x > work/ta*/T-0001-first.md`) was read as plain text.
- Nine checks taken out one at a time, in a scratch overlay: each turned one of these tests, or the older shell test, red.
- The `allows-line` row and its page, the contract sentence on what still gets past, and the last comment cuts.
- What an attacker could still do, above, is narrower now: `git checkout` or `restore` naming a task file in the main
  checkout, and a folder copied from above, are refused.
- Commits: 1ebec249 603e25cf 249f9272 32b1a751 and this one.

## Fourth round, by the orchestrator (opus), 2026-12-28 13:52

The verifier failed `8c45db4a` (`M-2026-12-28-1ef202cd`): more roundabout lines still reach a task file. The director chose to
keep the rule as it is and write those lines down as known limits ("yes do A").

- The limits: contract section 13 and "Known limits" in `agenttask.go`.
- `cp -r dist/* .` and `cp -r dist/. .` pass again: the copy is judged by the names the folder holds now (`heldNames`).
- The seven checks with no test have one; each check taken out in a scratch overlay turned a test red.
- The comments the verifier listed, cut to their reasons.

## Fifth round, by the orchestrator (opus), 2026-12-28 14:07

The verifier failed `6651c174` (`M-2026-12-28-f766d243`): `heldNames`, new in the round before, let `cp -r link/../* .` through.
Closed: a folder path holding `..` is judged as before. The listing is bounded at 500 names, for the guard's time. The limits
are worded as examples, state files among them, with `link/..`, `-LiteralPath` and `checkout-index` named. Eleven checks
taken out one at a time in scratch overlays: each red; the unchanged code green. A copy such as `cp -r ../x/* .` into the
project's top stays refused.

## Sixth round, by the orchestrator (opus), 2026-12-28 14:22

The verifier failed `053d7dab` (`M-2026-12-28-8bfe4cc8`) on `heldNames` alone: `(` in a pattern, `link/..` in the folder a `cd -P`
leaves, and a function called elsewhere. Narrowed at the root instead of patched: names are read only for a plain `cp` or
`Copy-Item` that opens its line; every other such copy is judged as at `8c45db4a`. So `go build && cp -r dist/* .` into the
project's top is refused. Each check taken out in a scratch overlay: red; the unchanged code green.

## Seventh round, by the orchestrator (opus), 2026-12-28 14:37

The verifier failed `bd04be3c` (`M-2026-12-28-8c60712b`): a later `&` runs the rest of the line beside the copy. `heldNames` and
`opensLine` are taken out: four rounds, a hole each time. `landings` is as at `8c45db4a`, and copying a folder's contents into
the project's top (`cp -r dist/* .`) is refused, a cost taken on purpose; `cp -r dist .` and named files pass.
Correction to the rounds above: the check on a folder that cannot be listed never turned a test red; it is gone with the rest.

## Processes left running

None, by `ps -eo pid,etime,cmd` and `tasklist`. The Windows scratch copy is removed.

## What it cost

Not known. One builder run, model opus, brief `M-2026-12-26-5f04ebdf`; hours in `.bonsai/sessions.md`.

## Left for next time

- Land stage 1, then climb this branch again.
- A stop of a task does not hold an agent whose own task it is if another agent tied its brief. As today; the plan keeps it.

## Verifier

> Added by the verifier, in a fresh context. Pass or fail, with reasons.
