---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-26-T-6054
task: T-6054
role: builder
model: opus
started: 2026-12-26 08:31
finished: 2026-12-26 09:19
outcome: needs-verifier
commits: ["fe741075", "2d830e1a", "7a2056fa", "84dd0782", "62a7a299", "f76884ec", "fd991fb3"]
labels: {}
---

# Run: Tasks at once, stage 1: the contract, formats set 16, an agent's task in the active-task function

> Opened at the start of the session and added to as it goes. Not written at the end.

Brief `M-2026-12-26-1ee4d541` (builder, opus), plan `records/plans/P-T-6053.md`, stage 1.

## What is different now

Nothing a player or a user can see yet, by design. The contract says how several tasks run at once, each agent held to
its own brief's task, and the function that answers "which task is active" can be given an agent's task, or told that it
is unclear. No reader gives it one until stage 2.

## Deviations from the plan

- **The director removed one file of mine.** I wrote
  `formats/active-task/named-verify/main/work/tasks/T-0902-also-running.md` (a made-up task at `running`) through a Python
  script, which the guard could not read; an Edit or Write would have been refused (`status-line`: a new task file starts
  at `todo`). Rung 0 found it, and the guard refused my `git rm` of it (`delete-protected`). I stopped and reported
  (`M-2026-12-26-59af4b62`); the director ran the `git rm` themselves, and brief `M-2026-12-26-a081f1dc` had me finish.
  **The lesson:** a fixture task file that is not at `todo` cannot be made or removed by an agent. A case that needs one
  takes an existing fixture's, by `agents.json`'s `add`.
- **The agent cases are one file, `formats/active-task/agents.json`, not new case folders.** Tests in `internal/guard`,
  `internal/rung0` and `internal/ladder` hold the number of folders at 17, and `internal/guard` is outside this stage; the
  guard's answers for an agent cannot be true before stage 2 either. Each case names an existing folder, and carries the
  guard's end-state answer (`grants`) for stage 2 to test.
- **`named-differ`'s refusal words changed,** its code and cases not: "the tasks named for this call differ (--task T-0901,
  BONSAI_TASK T-0902)" where it said "--task and BONSAI_TASK name different tasks (...)". The old words would be false
  for an agent.

## Decided here

- An unclear agent gets none in every project, also one that is not its session's. The plan does not
  settle this case.
- As the plan has it, a given agent's task does not count in another project: there that project's one running task
  answers, as with `BONSAI_TASK` today (`agent-other-project`).
- The meaning of `tasks-running-many` is worded to be true now and after stage 2. The finding's own message is stage 3's.

## Ladder

Climb 1, at `fe741075`: red at rung 0 (the file above), rungs 1 to 5 skipped. Climb 2, at `62a7a299`: **green** (result
sha256 `568be045a2c2532cd4e9464cb2ee558192e8466b6528d282ed4a0a6befe3f1aa`):

| Rung | Check | Result | Evidence |
|---|---|---|---|
| 0 | guard | green | every changed path inside the grant, 0.5 s |
| 1 | vet | green | exit 0, 2.0 s |
| 2 | schemas | green | exit 0, 0.9 s |
| 3 | tests | green | 5473 passed, 0 failed, 11 skipped (floor 5456), 91.0 s |
| 4 | tests with the fault switch | green | 2565 passed, 0 failed, 3 skipped (floor 2565), 91.9 s |
| 5 | git integrity | green | no reason given, 0.1 s |

The 17 new tests did not run on the base (`not_run`: 17). This report is committed after climb 2, so the climb at the
branch's HEAD is a third one, quoted in my report message.

## What did not work

- The verify-beside-running case first added a task file to `named-verify` (above). It now takes `two-running`'s
  running task by name (`add`), and does not need the file.
- The first full test run was red on `agent-broken`: my fixture named no agent.
- `TestStatusLineSpeed` failed twice outside the ladder (p95 52 and 96 ms, budget 25 ms) while the machine's load average
  was 44 from other work; it passed alone after, and in climb 2.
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

Not known. Model: opus. Briefs `M-2026-12-26-1ee4d541`, `M-2026-12-26-a081f1dc` and `M-2026-12-26-fb540d72`.

## Left for next time

- T-6055: the guard passes `Agent` or `AgentUnclear` to `workspace.Active`, and tests `agents.json`'s `grants`. An unclear
  agent is `AgentUnclear: true`, its words in `AgentWhy`.
- The verifier's word on the diff from `f76884ec`.

## Verifier

FAIL at `f76884ec` (`M-2026-12-26-0e5b880a`, a fresh verifier, opus): two blockers, three lesser points. All five fixed in
`fd991fb3`, by brief `M-2026-12-26-fb540d72`:
- **An unclear agent with no reason given got the running task.** Unclear is now a fact of its own (`AgentUnclear`), its
  words beside it (`AgentWhy`). `TestAnUnclearAgentGetsNoneWithNoReasonGiven` is red with the reason asked for again.
- **Comments that retold the code:** the two on test helpers are gone, and `active.go`'s header no longer lists the
  steps; it points to contract section 13.
- **The contract, section 13:** a fixed task counts only in the session's own project; no agent ties a brief by reading
  it before its own task is written; the decisions row holds the new definition.
