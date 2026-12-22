---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-21-T-6041
task: T-6041
role: orchestrator
model: opus
started: 2026-12-21 10:48
finished: 2026-12-22 06:18
outcome: merged
commits: ["dddaa428", "606f8494", "205aaa2e"]
labels: {}
---

# Run: 1.2.0 stage 1, status --json lists definitions and moves

> Times UTC (`bonsai now`). The director present. Part of T-6039 (plan `records/plans/P-T-6039.md`).

## Log

- **10:47** The director: "approved" (P-T-6039). Plan approved, T-6039 approved, stage tasks T-6041 (running) to
  T-6045 (todo) written. Worktree `~/Servers/Bonsai-t-6041` (branch `t-6041-status-moves` from `86bc84f6`).
  Brief `M-2026-12-21-61351769` to builder@T-6041 (workflow:builder, opus), started in the background.
- **11:06** Builder's report `M-2026-12-21-18e995f6` (opus, done, ~20 min): 3 commits, HEAD `205aaa2e`
  (`dddaa428` the move table in `internal/workspace/moves.go` beside bugMoves; `606f8494` status definitions and
  moves, formats set 15; `205aaa2e` contract 6, 10.2, 12). 19 files, +2378 -40. Two stricter deviations: every move to
  approved is a person's from any open status (todo -> blocked -> approved -> running hole); lane changes refused on
  done or cut. Four tests moved to the new field order, none weakened. API: TaskMove, TaskMovesFrom, LaneChange,
  LaneRuleOf, Stricter, Moves. Open: bugMoveRules vs bugs.Move unheld; unknown-lane tasks not in moves.
- **11:08** Orchestrator read `.bonsai/local/ladder/T-6041.json`: mode local, green, git.sha `205aaa2e`, dirty false,
  rungs 0 to 5 green, tests 5358, fault switch 2473; sha256 `6a5df08940f3b65b...c032241`. Verifier brief
  `M-2026-12-21-c12f9c1b` (opus, tests and correctness).
- **11:08** Verifier's report `M-2026-12-21-4592b556` (opus): PASS. go vet and go test green in the worktree (35
  packages); status --json byte-identical twice, 207 moves, definitions bonsai 5 and workflow 6; both deviations
  correct and stricter, nothing relies on the old rule (workflow's orchestrate and the studio's PLAN_TASK_MOVES_FROM
  move to approved from todo or plan only). Notes for stage 2: started stamped only on running (a no-lane todo ->
  verify leaves it empty); bugMoveRules vs bugs.Move unheld by a test. T-6041 to verify; lands with the batch.
- **2026-12-22 06:17** Landed: CI on the batch's top `3ce3dd9f` green, 9 of 9, both windows jobs (run on the branch);
  `main` fast-forwarded `86bc84f6..3ce3dd9f`, pushed, the branch deleted on GitHub, the worktree removed. Done.

## Processes left running

None of this task's agents or watches is running (each stopped or reported ended).
