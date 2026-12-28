package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LastStep/Bonsai/internal/recorder"
	"github.com/LastStep/Bonsai/internal/schema"
	"github.com/LastStep/Bonsai/internal/sessions"
)

func (c *crew) hears(clock *time.Time, event, id, typ string) {
	c.t.Helper()
	*clock = clock.Add(time.Minute)
	at := *clock
	o := schema.Object{{Key: "session_id", Value: sessA}, {Key: "cwd", Value: c.dir}, {Key: "hook_event_name", Value: event}}
	if id != "" {
		o = append(o, schema.Member{Key: "agent_id", Value: id}, schema.Member{Key: "agent_type", Value: typ})
	}
	b, err := schema.EncodeLine(o)
	if err != nil {
		c.t.Fatal(err)
	}
	opts := recorder.Options{Stdin: strings.NewReader(string(b)), Getenv: env(c.dir), Now: func() time.Time { return at }}
	if event == "SessionStart" {
		recorder.Start(opts, nil)
		return
	}
	recorder.Record(opts)
}

// "" is the person's session.
func (c *crew) namedBy() map[string]map[string]bool {
	c.t.Helper()
	out := map[string]map[string]bool{}
	for _, r := range sessionRecords(c.t, c.dir, c.call("", "", "Bash", bash("ls"))) {
		if r.String("event") == "subagent_start" {
			continue // written before the agent's first call, which fixes its task
		}
		id := r.String("subagent_id")
		if out[id] == nil {
			out[id] = map[string]bool{}
		}
		out[id][r.String("event")+" "+r.String("task")] = true
	}
	return out
}

func TestEachAgentsRecordsAndHoursAreItsOwnTasks(t *testing.T) {
	for _, tt := range []struct {
		name, second string
		undeclared   string // the row of an agent of a type no pack declares: its session's, as before
	}{
		{"two running", "running", "none"},
		{"one running", "verify", "T-0001"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := newCrew(t, "running", tt.second)
			clock := testNow
			c.hears(&clock, "SessionStart", "", "")
			ran := []struct{ id, typ, prompt, task, row string }{
				{"b1", leadType, "Your brief is " + c.brief("lead@T-0001") + ".", "T-0001", "T-0001"},
				{"b2", leadType, "Your brief is " + c.brief("lead@T-0002") + ".", "T-0002", "T-0002"},
				{"b3", leadType, "Your briefs are " + c.brief("lead@T-0001") + " and " + c.brief("lead@T-0002") + ".", "", "none"},
				{"b4", "Explore", "Your brief is " + c.brief("lead@T-0002") + ".", "", tt.undeclared},
			}
			for _, a := range ran {
				c.spawn("", "", a.id, a.typ, a.prompt)
				c.hears(&clock, "SubagentStart", a.id, a.typ)
			}
			for _, a := range ran {
				c.edit(a.id, a.typ, "a/0.txt")
			}
			for _, a := range ran {
				c.hears(&clock, "SubagentStop", a.id, a.typ)
			}
			c.hears(&clock, "SessionEnd", "", "")

			named := c.namedBy()
			for _, a := range ran {
				if got := named[a.id]; len(got) != 4 || !got["guard "+a.task] || !got["spawn "+a.task] ||
					!got["subagent_stop "+a.task] || !got["usage "+a.task] {
					t.Errorf("%s's records name %v, want %q on each", a.id, got, a.task)
				}
			}
			if got := named[""]; !got["guard "] || got["guard T-0001"] || got["guard T-0002"] {
				t.Errorf("the session's own records name %v", got)
			}
			rows, err := sessions.Found(filepath.Join(c.dir, filepath.FromSlash(LogDir)), clock)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, r := range rows {
				if r.Subagent != nil {
					got[*r.Subagent] = r.Task
				}
			}
			for _, a := range ran {
				if got[a.id] != a.row {
					t.Errorf("%s's row is %q, want %q", a.id, got[a.id], a.row)
				}
			}
		})
	}
}

func TestAnAgentsOwnTaskIsRecordedBeforeTheEnvironments(t *testing.T) {
	c := newCrew(t, "running", "running")
	c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	runs(t, c.dir, c.call("b1", leadType, "Bash", bash("ls")), "BONSAI_TASK", "T-0002")
	runs(t, c.dir, c.call("", "", "Bash", bash("ls")), "BONSAI_TASK", "T-0002")
	named := c.namedBy()
	if !named["b1"]["guard T-0001"] || named["b1"]["guard T-0002"] || !named[""]["guard T-0002"] {
		t.Errorf("records name %v", named)
	}
}

func TestAStateThatDoesNotReadLeavesTheRecordAsItWas(t *testing.T) {
	c := newCrew(t, "running", "running")
	c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	c.edit("b1", leadType, "a/0.txt")
	if err := os.WriteFile(c.statePath("b1"), []byte("not a state\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	clock := testNow
	c.hears(&clock, "SubagentStop", "b1", leadType)
	if task, target := c.stopRecord(); task != nil || target != nil {
		t.Errorf("task %v, target %v, want both null", task, target)
	}
}

// The guard gave such an agent no grant, so its hours are no task's either.
func TestAStateWithNoTaskLineIsUnclearAtItsStop(t *testing.T) {
	c := newCrew(t, "running", "verify")
	c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	c.edit("b1", leadType, "a/0.txt")
	raw, err := os.ReadFile(c.statePath("b1"))
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, l := range strings.SplitAfter(string(raw), "\n") {
		if !strings.Contains(l, `"e":"task"`) {
			kept = append(kept, l)
		}
	}
	if err := os.WriteFile(c.statePath("b1"), []byte(strings.Join(kept, "")), 0o644); err != nil {
		t.Fatal(err)
	}
	if !c.own("b1").Pending {
		t.Fatal("the task line is still there")
	}
	clock := testNow
	c.hears(&clock, "SubagentStop", "b1", leadType)
	if _, target := c.stopRecord(); target != "none" {
		t.Errorf("target %v, want none", target)
	}
}

func (c *crew) stopRecord() (task, target any) {
	c.t.Helper()
	for _, r := range sessionRecords(c.t, c.dir, c.call("", "", "Bash", bash("ls"))) {
		if r.String("event") == "subagent_stop" {
			task, _ = r.Get("task")
			target, _ = r.Get("target")
			return task, target
		}
	}
	c.t.Fatal("no stop record")
	return nil, nil
}
