---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-28-T-6059
task: T-6059
role: builder
model: opus
started: 2026-12-28 14:54
finished: 2026-12-28 15:21
outcome: needs-verifier
commits: ["2f37c596", "baae5a3e", "5036dc1e"]
labels: {}
---

# Run: Tasks at once, BUG-165: bonsai stop holds a builder restarted on a dead builder's brief

> Opened at the start of the session and added to as it goes. Not written at the end.

Brief `M-2026-12-28-0f156de9` (from the orchestrator). On T-6055's branch at `366498ad`.

## What is different now

When the director stops a task, a builder that was restarted on a dead builder's brief for that task now stops too, at its
next step. Before, it worked on, and only stopping it by its own id reached it. It is shown the director's words and told
to end its turn with a reply saying what it has and what is left. This is on the branch, not installed.

## Deviations from the plan

None from the brief. One effect to know: a helper started with no brief by a builder that has a task takes that task as
its own (T-6055), so a stop of the task now holds the helper as well. Before, it went on while its caller was held. It
follows from "held by its own task".

## Ladder

The climb is made on the commit that holds this report, so its result cannot be quoted here: it is in the main checkout's
`.bonsai/local/ladder/T-6059.json` and in the builder's report message, in thread `M-2026-12-28-0f156de9`.

On Windows, natively, `internal/guard` and `internal/agents` at `baae5a3e`: vet exit 0; test exit 0, 1479 passed, 0 failed,
13 skipped (subtests counted); guard 316.7 s, agents 2.9 s. This covers T-6055's guard, which the branch stands on.

## What each done_when rests on

"Red" below: seen failing with the own-task check switched off in `stopped()`, then the check put back.

1. A restarted builder is held: `TestStoppedTaskHoldsARestartedBuilder` (both hook lines; stopped at its first call and in
   mid-run; red). `TestStoppedTaskHoldsAHelperOnItsCallersTask` (red). `TestAStopAndATaskLineNotWrittenYet` (red): a task
   line still to be written is waited for at most once a call, 300 ms, and the call stays under half the guard's 5 s.
2. Everyone held before still is: the older tests in `stopped_test.go`, unchanged; a tie by reading,
   `TestAStopStillHoldsATieByRead` (T-6055's). The person's session, an agent on another task and one with no task go on:
   `TestStoppedTaskHoldsARestartedBuilder`.
3. It can end its turn: the same test checks that the refusal says to end the turn with a reply and names no report
   command, and that the hand-back passes. `stoppedMay` already did this for an agent with no address; it is unchanged.
4. Contract section 10.7: what it does, the guard, and what it cannot do.
5. The ladder: above. The verifier and the bug's move are the orchestrator's.

## What did not work

- The first Windows run was stopped part way: a new test repeated `TestAStopStillHoldsATieByRead`, so it was taken out
  (`baae5a3e`) and Windows was run again on that commit.
- Stopping that run left its `go.exe` and `guard.test.exe` alive on Windows. They were identified by their command line and
  ended by their ids.

## Evidence for a human

`go test ./internal/guard -run TestStoppedTaskHoldsARestartedBuilder -v` on the branch.

## Files changed

- `internal/guard/stopped.go`: the hold by the own task, and who is held in its comment.
- `internal/guard/stopped_test.go`: three tests.
- `design/contract.md`: section 10.7.

## Processes left running

None after the Windows run, by `tasklist`; the climb's check is in the report message. The Windows scratch copy is removed.

## What it cost

Not known. One builder run, model opus, brief `M-2026-12-28-0f156de9`; hours in `.bonsai/sessions.md`.

## Left for next time

Two texts still say a stop goes by the brief alone. Both are outside this brief's files:
- `internal/guard/rules.go`, the rule `stopped`, and `docs/reference/lists.md` generated from it.
- `cmd/bonsai/stop.go`, what `bonsai stop <task>` prints: "An agent that tied no brief goes on".

## After the verifier's FAIL on 6dfcc6b1

Brief `M-2026-12-28-bf7c784c`; the verifier's report `M-2026-12-28-877999cf`: the behaviour held, one comment was false and
one reading order had no test. In `5036dc1e`, with no change to what the guard does:

- `stopped.go`'s comment and contract 10.7 now say that a call side by side with the agent's first one waits up to 300 ms
  for the tie and the own task, and goes on only where neither is written by then.
- Both now say that a helper whose brief names no task takes its caller's own task too. The deviation noted above covers it
  as well; `TestStoppedTaskHoldsAHelperOnItsCallersTask` has that case.
- `TestAStopAndATieWrittenDuringTheWait`: the own task is read before the tie. Seen red with the two lines swapped (exit 0,
  want 2), and it alone among the stop tests; then put back.

The Windows run above is of `baae5a3e` and was not repeated: CI runs it before the landing. The new climb's result is in the
builder's second report message, in the same thread.
