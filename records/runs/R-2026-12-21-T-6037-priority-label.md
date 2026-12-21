---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-21-T-6037
task: T-6037
role: orchestrator
model: opus
started: 2026-12-21 07:52
finished: 2026-12-21 08:24
outcome: merged
commits: ["51beae88"]
labels: {}
---

# Run: bonsai.priority, a fifth label in base

> Times UTC (`bonsai now`). The director present.

## Log

- **07:40** The studio's ask (pasted by the director): a priority on tasks, owned by Bonsai. Answered: route 2 (a label
  in base, `bonsai.priority`), values now / next / later / parked, none reads as later; `status --json` lists no tasks
  (the studio reads the task files, and the values from `labels`); no sort or filter in `status`; base 1.2.0, no Bonsai
  release. Read: `packs/base/bonsai/labels.yaml`, contract 5.2 to 5.4 (set_by outside is enforced by the guard only in
  command mode), `internal/` (no hard-coded list of bonsai.* labels; only `bonsai.branch` read by name).
- **07:47** The director, on who sets it: "B" (agents too). T-6036 closed first (CI 12 of 12 on `e9b7d66d`; records
  `d8bb9445`). T-6037 written, running.

- **07:55** Worktree `~/Servers/Bonsai-t-6037` (branch `t-6037-priority` from `d8bb9445`). Brief `M-2026-12-21-b05a9de0` to builder@T-6037 (workflow:builder, sonnet), started in the background.
- **08:00** Builder's report `M-2026-12-21-4794b423` (sonnet, needs-input): one commit `51beae88`, 10 files (labels.yaml
  version 2 with bonsai.priority; pack.yaml 1.2.0; base:task row and template line; base README, plugin.json, root README,
  docs/features.md, CHANGELOG Unreleased; contract 5.6; packs_test.go expects five labels). Scratch proof
  (`~/bonsai-checks/scripts/T-6037/proof.sh`): `parked` no finding; `urgent` -> "label bonsai.priority is \"urgent\":
  not one of now, next, later, parked". Rung 0 refused `design/contract.md` (protected, not granted): my brief named
  the edit and the task did not grant it. Granted it in T-6037's bonsai.allows (protected, not person-only; the
  director's choice of 21 Dec makes the contract line). Left for later: bonsai.yaml line 11's comment ("the four labels").
- **08:05** Orchestrator read the diff (labels.yaml, contract): matches the choice. Climbed:
  `/usr/local/bin/bonsai ladder --task T-6037 --json` at `51beae88`: mode local, green, git.dirty false, rungs 0 to 5
  green, tests seen 5351 (rung 3 95 s); result sha256 `c1399404b721dc7a...e655d7`. Branch pushed; CI watched.
- **08:24** CI on `51beae88`: 9 of 9 green (both windows jobs). main fast-forwarded to `51beae88` and pushed; the
  branch deleted on GitHub, the worktree removed. T-6037 done. Waiting on the director: the tag `base-v1.2.0` at
  `51beae88`; then each project's move by `bonsai pack set` (Bonsai's own repo on their word). The studio's reply text
  given to the director in chat.

## Processes left running


## Builder session (sonnet), brief M-2026-12-21-b05a9de0

- Built on t-6037-priority, commit 51beae88: labels.yaml (bonsai.priority, version 2), contract 5.6, base README, plugin.json,
  pack.yaml (1.2.0), task skill (row + template line), README.md, docs/features.md, CHANGELOG Unreleased, packs_test (four to five).
- go vet ./... clean; go test ./... all ok (incl. packs: labels.yaml equals contract 5.6 field by field).
- Scratch proof (~/bonsai-checks/scripts/T-6037/proof.sh, scratch home): parked -> no finding about it; urgent -> "label
  bonsai.priority is "urgent": not one of now, next, later, parked (its definition, from base)"; empty value also a finding.
- Ladder: RED at rung 0 (not run beyond): design/contract.md is protected and T-6037's bonsai.allows holds only
  packs/base/bonsai/pack.yaml. Contract 5.6 must change (packs_test compares labels.yaml to it). Needs the orchestrator to
  add "design/contract.md" to the task's bonsai.allows (a task-file edit, not mine), then a re-climb.
- Processes left running: none (nothing started beyond foreground commands).

Orchestrator: none (the CI waits ended; checked with ps).
