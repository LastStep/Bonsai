package workspace

import (
	"slices"
	"testing"
)

// The task kind's stamp, as status --json prints it under kinds, says what the move table writes (the stage 2
// verifier's note (a), T-6043): every move into a status the stamp names writes that field among its effects, and no
// move writes a stamp field the kind's stamp does not name for its status, but for one: leaving cut empties finished.
func TestTaskStampIsTheMovesStamp(t *testing.T) {
	k, ok := BonsaiDocKind("task")
	if !ok {
		t.Fatal("no task kind")
	}
	if got := k.Stamp.String("verify"); got != "started" {
		t.Fatalf("the task kind's stamp for verify: %q, want started", got)
	}
	lanes := workflowLanes
	for _, lane := range []string{NoLane, "light", "director", "full", "unknown"} {
		for _, from := range TaskStatuses() {
			for _, m := range TaskMovesFrom(lanes, lane, from) {
				want := k.Stamp.String(m.To)
				if from == "cut" {
					want = "finished"
				}
				for _, f := range []string{"started", "finished"} {
					has := slices.Contains(m.Effects, f)
					if has != (want == f) {
						t.Errorf("lane %q, %s to %s: effects %v, the kind's stamp for %s is %q", lane, m.From, m.To, m.Effects, m.To, want)
					}
				}
			}
		}
	}
}
