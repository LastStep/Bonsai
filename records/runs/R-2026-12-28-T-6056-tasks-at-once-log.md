---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-28-T-6056
task: T-6056
role: builder
model: opus
started: 2026-12-28 15:39
finished: 2026-12-28 15:53
outcome: needs-verifier
commits: ["7231225", "1adb589", "69c560f", "8ab5b8f", "7e341e1", "f0d4334", "e1efae2"]
labels: {}
---

# Run: tasks at once, stage 3: the log, the sessions table, rung 0's branch check, the warning

> Opened at the start of the session and added to as it goes. Not written at the end.

Brief M-2026-12-28-1d227b51 (opus). Branch `t-6056-tasks-at-once-log`, from `3bc83e29` (T-6059's verified commit).

## What is different now

With several tasks running at once, each builder's hours and log lines are filed under its own task, `bonsai agents`
shows the task each one was fixed to, a proof is refused on a branch that belongs to another open task, and every place
that says "several tasks are running" says who gets what.

## Deviations from the plan

None from the five items. Outside the brief's list by a few lines: `internal/agents/owntask.go` gains `OwnTaskNow`, the
same reading with no wait and an "it does not read" answer, for the records.

## Choices where the plan was silent

- **A state that is there with no task line at the agent's end** gives `none` as the stop's target: contract section 13
  calls that agent unclear, and the guard gave it no grant. A state that is missing or does not read leaves the record as
  before (null). An agent in flight while Bonsai is upgraded from 1.2.0 so files its hours under `none`.
- **A stop written after the session's end** (its hook is async) still names the run's task; it does not move its end.
- **"Newest" record** is by time, not by place in the file. A target or a task that is no task id is passed over.
- **`bonsai agents`**: an agent at today's rule, unclear, or from before this release shows no task, since none was fixed;
  its brief is still shown beside it. A named session shows its `BONSAI_TASK`.
- **Rung 0:** the branch of an older (format 0) task is its `worktree` field, by the reader the opening context has
  (`recorder.TaskBranch`, exported for it). A task file that does not parse cannot say whose branch it names: the rung
  stays green and says so under "not judged". With no known base branch the check still runs.
- **The words** have one home, `format.ManyRunning`; they say "where a pack declares roles", since no agent has a task of
  its own elsewhere. The status line has 100 characters, so it says `2 running (each agent by its brief)`.

## Each done_when, its test, and red with its check out

Each check was taken out in a throwaway worktree and its test run: 22 changes, 22 red.

| done_when | Tests |
|---|---|
| records and row name the own task; others as today; written rows stay | `guard: TestEachAgentsRecordsAndHoursAreItsOwnTasks` (hooks to rows: two briefed, one unclear, one of no declared type; two running and one), `TestAnAgentsOwnTaskIsRecordedBeforeTheEnvironments`, `TestAStateThatDoesNotReadLeavesTheRecordAsItWas`, `TestAStateWithNoTaskLineIsUnclearAtItsStop`; `sessions: TestASubagentRunsTaskIsItsOwn`, `TestAWrittenRowKeepsItsTask` |
| `bonsai agents` shows the fixed task | `agents: TestTheViewShowsTheFixedTask` |
| rung 0's branch check | `rung0: TestAnotherTasksBranch` (4 red cases, 6 allowed), `TestABranchThatIsNotAnotherTasksToJudge` (the base branch, a detached HEAD), `TestAStageOnAnothersBranchPasses` |
| the words | `cmd/bonsai: TestSeveralRunningIsAWarningSayingWhoGetsWhat`, `TestStatusLineParts`; `engine: TestTasksTableIsByteStable`; `recorder: TestStartSaysWhoGetsWhatWithSeveralRunning` |

`TestAWrittenRowKeepsItsTask` guards what `Merge` already did, so it is red only when the run's own task is out.

Expected text changed in three existing tests, for the new words and the cache's version: `TestStatusLineParts`,
`TestTasksTableIsByteStable`, `TestNoLogNoCache`. `TestView`'s fixture gained the task lines the guard now writes; its
expectations are unchanged.

## Ladder

Climbed once this report is committed, so its result is in the report message, not here.

On Windows, natively, `go vet` and `go test` of the ten packages changed, from a checkout of `f0d4334a` made with Windows
git (the one code commit after it rewraps a comment), ran beside the climb: its result is in the report message too.

## What did not work

- Two tests first stayed green with their check out: the recorder's own records were not looked at, and the detached HEAD
  case could not fail. Both were mended (`f0d4334a`).

## Left for next time

- `formats/schemas/agents.schema.json` still describes an agent's `task` as "its tied brief's": outside this brief's files.
- `internal/ladder/kinds.go`'s comment on `rung0Next` names only bonsai check's step; `Outcome.Check` now holds the
  branch's step too. Outside this brief's files.
- `docs/features.md` (lines 59, 121 and 122) still says two running tasks grant nothing: stage 4's.

## Processes left running

The climb and the Windows run end after this file is written; the last check of both sides is in the report message.

## What it cost

Not known. Brief M-2026-12-28-1d227b51, model opus; no helper was called.
