---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6031
title: "BUG-138 closed: fixed in 1.0.3 (fd8df70c), left open by the register's move; the studio's two ci_marked_tests asks answered"
status: done
lane: light
done_when:
  - "BUG-138 moved to fixed by bonsai bug fix, fixed_in fd8df70c, its task T-6031"
  - "The studio's two asks of 14 Dec answered in the run report, with the evidence (CI runs 49214836475, 49216062052 on Bonsai 1.0.0; 49218426270 on 1.1.0 counting 1683)"
depends_on: []
blocked_by: null
created: 2026-12-14
started: 2026-12-14
finished: 2026-12-14
labels:
  bonsai.ladder: []
  bonsai.allows: []
  workflow.model: opus
---

# BUG-138 closed; the studio's ci_marked_tests asks answered

The studio, 14 Dec: (1) a marked test's CI skip lowers the ratchet's count; (2) ci_marked_tests pins a test by its full
name. (1) was BUG-138, fixed in 1.0.3 (`fd8df70c`, T-6017); the studio's CI still ran Bonsai 1.0.0 until its own
`9b1fa57`. (2) is the rule as designed: a rename adds a name, which is the person's (`bonsai update`), and a stale pin
already turns CI red. The director, 14 Dec: no code change; "yes, close BUG-138".
