---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-21-T-6038
task: T-6038
role: orchestrator
model: opus
started: 2026-12-21 09:02
finished: 2026-12-21 10:09
outcome: merged
commits: []
labels: {}
---

# Run: the studio's asks of 21 Dec on task moves

> Times UTC (`bonsai now`). The director present.

## Log

- **08:44** Question 1 (from the director first): my T-6037 answer was wrong. `status --json`'s labels list holds
  namespace, from and version only (contract 12's row says so); definitions are in the lock alone. Proposed:
  `labels[].definitions`, additive in bonsai.status/1 (as task_field in 1.1.1), for Bonsai 1.1.2. Awaiting the word.
- **09:01** The studio's six questions pasted. Read contract 10 (10.1 to 10.6: Bonsai has no task-status command, the
  director 7 Oct; the bug command the one exception, 19 Nov), `internal/engine/checkhistory.go` (approve_first only),
  `formats/schemas/task.schema.json` (no cross-field rule). Probe `~/bonsai-checks/scripts/studio-1221/probe.sh` on the
  T-6037 scratch project, installed 1.1.1: none of blocked without blocked_by, blocked_by when not blocked, done without
  started or finished, depends_on a missing task, a depends_on cycle, running and parked, two running is a finding
  (`bonsai check` reported only the scratch project's own absolute-path finding).
- **09:10** Verdicts to the director: 1 yes (definitions, 1.1.2 or with 1.2.0); 2 yes (the move table in status
  --json); 3 yes (six checks, problems and warnings, after a sweep); 4 the director's call, recommended A (bonsai task
  move); 5 the studio's record, written with bonsai log; 6 bonsai stop Bonsai's, killing the process the studio's.
- **09:15** The director: A, all planned together as Bonsai 1.2.0; agreed 5 and 6. The build is T-6039. T-6038 done.

## Processes left running

none (the probe ran in the foreground; its task files removed).
