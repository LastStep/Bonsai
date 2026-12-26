---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-26-T-6054
task: T-6054
role: builder
model: opus
started: 2026-12-26 08:31
finished: 2026-12-26 08:50
outcome: blocked
commits: ["fe741075", "2d830e1a"]
labels: {}
---

# Run: Tasks at once, stage 1: the contract, formats set 16, an agent's task in the active-task function

> Opened at the start of the session and added to as it goes. Not written at the end.

Brief `M-2026-12-26-1ee4d541` (builder, opus), plan `records/plans/P-T-6053.md`, stage 1.

## What is different now

Nothing a player or a user can see yet, by design. The contract says how several tasks run at once, each agent held to
its own brief's task, and the function that answers "which task is active" can be given an agent's task, or told that it
is unclear. No reader gives it one until stage 2. **The stage is not finished: rung 0 is red on one fixture file that the
guard does not let an agent delete.**

## Deviations from the plan

- **Not finished: one file of mine is refused by rung 0, and its delete by the guard.** I wrote
  `formats/active-task/named-verify/main/work/tasks/T-0902-also-running.md` (a made-up task at `running`) through a Python
  script, which the guard could not read. An Edit or Write would have been refused, rightly (`status-line`: a new task
  file starts at `todo`). Rung 0 found it. `git rm` of it is refused (`delete-protected`). I took no other route.
- **The agent cases are one file, `formats/active-task/agents.json`, not new case folders.** Tests in `internal/guard`,
  `internal/rung0` and `internal/ladder` hold the number of folders at 17, and `internal/guard` is outside this stage; the
  guard's answers for an agent cannot be true before stage 2 either. Each case names an existing folder, and carries the
  guard's end-state answer (`grants`) for stage 2 to test.
- **`named-differ`'s refusal words changed,** its code and cases not: "the tasks named for this call differ (--task T-0901,
  BONSAI_TASK T-0902)" where it said "--task and BONSAI_TASK name different tasks (...)". The old words would be false
  for an agent.

## Decided here

- An unclear agent gets none in every project, also one that is not its session's. The plan says so only of a given
  task that it counts for the session's own project alone.
- As the plan has it, a given agent's task does not count in another project: there that project's one running task
  answers, as with `BONSAI_TASK` today (`agent-other-project`).
- The meaning of `tasks-running-many` is worded to be true now and after stage 2. The finding's own message is stage 3's.

## Ladder

One climb, at `fe741075`, **red** (result sha256 `3f8d5ecb8037298c16e9777cbe480ab3fc17163068488115442f07f0caba99e8`):

| Rung | Check | Result | Evidence |
|---|---|---|---|
| 0 | guard | red | 1 of 15 changed paths refused: the file above (`status-line`) |
| 1 to 5 | vet, schemas, tests, tagged tests, git integrity | skipped | an earlier required rung failed |

Not climbed at `2d830e1a`: the same file is still there, so rung 0 would be red again.

Outside the ladder, on `2d830e1a`'s code: `go vet ./...` finds nothing; `go test -count=1 ./...` 5474 passed, 11
skipped, 1 failed: `TestStatusLineSpeed` (p95 52 ms, budget 25 ms), and it failed again alone, with other programs' load
average at 44 on this machine. Run once more it passed here (15.4 ms) and on main (10.0 ms). The tagged tests: not run.

## What did not work

- The verify-beside-running case first added a task file to `named-verify` (above). It now takes `two-running`'s
  running task by name (`add`), and does not need the file.
- The first full test run was red on `agent-broken`: my fixture named no agent.
- `golangci-lint` here is built with an older Go and does not load the config: not run.

## Evidence

Each rule taken out of `active.go`, and what went red in `TestActiveTaskAgentFixtures`:
- the unclear check: the four `agent-unclear-*` cases;
- the agent's task ignored: nine cases, both `agent-two-running-*` and `agent-verify-beside-running` among them;
- the agent's task counted in every project: `agent-other-project`.

New cases (15): `agent-broken`, `agent-differs-from-env`, `agent-differs-from-flag`, `agent-duplicate`, `agent-missing`,
`agent-other-project`, `agent-same-as-env`, `agent-two-running-first`, `agent-two-running-second`,
`agent-unclear-names-env`, `agent-unclear-one-running`, `agent-unclear-other-project`, `agent-unclear-two-running`,
`agent-verify-beside-running`, `agent-worktree`. `answers.json` is unchanged.

## Files changed

- `design/contract.md`: sections 7.5, 8.1, 10.2, 10.7, 13, 22.
- `formats/`: set 16 (manifest, README, the log and sessions schemas' descriptions, `agents.json`, the two test files).
- `internal/workspace/active.go` and its test; `internal/format/check.go` (one meaning); `docs/reference/lists.md`
  (regenerated).

## Processes left running

None of mine (`ps -eo pid,etime,cmd`).

## What it cost

Not known. Model: opus. Brief `M-2026-12-26-1ee4d541`.

## Left for next time

Once the file is gone: regenerate `formats/manifest.json` (it lists the file), run the tests, commit, climb.
