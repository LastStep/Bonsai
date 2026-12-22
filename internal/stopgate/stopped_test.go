package stopgate

import (
	"testing"

	"github.com/LastStep/Bonsai/internal/stops"
)

// A task a person stopped lets its session end, its ladder red or not; another task's stop, or one lifted, does not. A
// note that does not read holds in the guard as a stop, so it lets the session end too.
func TestAPersonsStopLetsTheSessionEnd(t *testing.T) {
	root := project(t)
	red := greenResult(headSHA)
	red.Green = false
	writeResult(t, root, "T-0901", red)
	gate := func(why string, code int, rule string) {
		t.Helper()
		got, stderr := gateFor(t, root, "T-0901")
		if got != code {
			t.Fatalf("%s: exit %d %q, want %d", why, got, stderr, code)
		}
		if r := lastRecord(t, root).String("rule"); rule != "" && r != rule {
			t.Fatalf("%s: rule %s, want %s", why, r, rule)
		}
	}
	gate("no stop", 2, "")
	if err := stops.Write(root, stops.Note{Kind: stops.Task, Target: "T-0902", At: "x"}); err != nil {
		t.Fatal(err)
	}
	gate("another task's stop", 2, "")
	if err := stops.Write(root, stops.Note{Kind: stops.Task, Target: "T-0901", At: "x"}); err != nil {
		t.Fatal(err)
	}
	gate("stopped", 0, RuleByPerson)
	if r := lastRecord(t, root); r.String("target") != stops.Path(stops.Task, "T-0901") {
		t.Errorf("the record: %v", r)
	}
	if _, err := stops.Clear(root, stops.Task, "T-0901"); err != nil {
		t.Fatal(err)
	}
	gate("lifted", 2, "")
	write(t, root, stops.Path(stops.Task, "T-0901"), "{ half")
	gate("a note that does not read", 0, RuleByPerson)
}
