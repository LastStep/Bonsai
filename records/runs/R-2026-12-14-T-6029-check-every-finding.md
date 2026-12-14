---
format: bonsai.run/1   # fields: bonsai check --schema bonsai.run; how to fill: skill base:run
id: R-2026-12-14-T-6029
task: T-6029
role: orchestrator
model: opus
started: 2026-12-14 09:06
finished: 2026-12-14 09:44
outcome: merged
commits: ["98affb1a"]
labels: {}
---

# Run: bonsai check lists every field finding in a file

> Times UTC (`bonsai now`). The director present.

## Log

- **09:06** The director: "do 6029". T-6029 (written 19 Nov, uncommitted until now) to `running`, lane light, branch `t-6029-check-every-finding`, bonsai.allows `["design/contract.md"]` (protected, not person-only; for contract text if the output's shape changes). Worktree `~/Servers/Bonsai-t-6029` from main `45de7d7d`. Read: `internal/format/read.go` hold (msgs[0] only), formats/README.md's reason-code order (syntax refusals: the first problem).
- **09:10** Brief `M-2026-12-14-602fbacc` to builder@T-6029 (sonnet): every field finding in check only, other readers byte-for-byte unchanged, syntax refusals one; stop if it reaches internal/reader or formats/trick.
- **09:18** Report `M-2026-12-14-5f44b753` (builder@T-6029, sonnet): done, `98affb1a`, one commit, four files (format/read.go: ReadError gains More, hold builds a refusal per schema.Validate message, the first returned with the rest in More, Error/Field/Line/Msg the first's; engine/checkdocs.go: one `document` finding per More entry; two test files). formats/ and the contract unchanged: check --json's shape is the same, more entries in its findings list. Side effect named: the stop gate's run-report read (DocumentFindings) lists every field finding too, its verdict unchanged. Tests: two bad fields give two findings (lines 7, 10); a syntax refusal one; another reader refuses with the first, its text unchanged. My read of the diff: inside the task; no internal/reader or formats/trick change.
- **09:20** Landing check on `.bonsai/local/ladder/T-6029.json`: mode local, green, git.sha `98affb1ab55d029abfaff00a4a53c2b16c1fc7c9`, dirty false, rungs 0 to 5 green (0 312 ms, 1 1.7 s, 2 533 ms, 3 108.7 s 5351 seen, 4 75.9 s 2473 seen, 5 40 ms), sha256 `d35a5ff27e6e18bf3f01b0a101bb6af0159c0df05bbaba52d3457c277d49c435`, its log record naming `/usr/local/bin/bonsai`. Branch pushed; CI watched.
- **09:43** CI on `98affb1a`: 9 of 9 green, both windows jobs. Landed: main `45de7d7d..98affb1a`, pushed; the branch deleted on GitHub; the worktree removed. No verifier (light): green tests and CI plus my read of the diff. T-6029 done.

## Processes left running

None: the CI watch ended; the builder reported none (two `go test` processes it saw were not its; none ran at 09:20 by `ps -eo pid,etime,cmd`).

