package workspace

// The move rules (moves.go): the task kind's table read with each lane rule (contract §6, §10.2, plan P-T-6039 stage
// 1), the bug kind's moves, a pack kind's declared moves, and the list status --json prints.

import (
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/schema"
)

// workflowLanes are the workflow pack's three lanes (contract §6), in its file's order.
var workflowLanes = []LaneDef{
	{Lane: format.Lane{Name: "light", ApproveFirst: false, Close: "agent"}, From: "workflow"},
	{Lane: format.Lane{Name: "full", ApproveFirst: true, Close: "person"}, From: "workflow"},
	{Lane: format.Lane{Name: "director", ApproveFirst: false, Close: "person"}, From: "workflow"},
}

func moveText(m Move) string {
	return m.By + " needs=" + strings.Join(m.Needs, ",") + " effects=" + strings.Join(m.Effects, ",")
}

func TestTaskMoveTable(t *testing.T) {
	for _, c := range []struct {
		lane, from, to string
		want           string // "" for no such move
	}{
		// Contract §10.2's person's moves, in every lane and with none.
		{"", "todo", "approved", "person needs= effects=status"},
		{"", "plan", "approved", "person needs= effects=status"},
		{"light", "blocked", "approved", "person needs= effects=status,blocked_by"}, // every approval a person's
		{"", "running", "cut", "person needs= effects=status,finished"},
		{"full", "verify", "done", "person needs=approved-first effects=status,finished"},
		{"director", "verify", "done", "person needs= effects=status,finished"},
		// Agents' moves.
		{"light", "verify", "done", "agent needs= effects=status,finished"},
		{"", "verify", "done", "agent needs= effects=status,finished"}, // no lane: an agent's close
		{"full", "approved", "running", "agent needs=approved-first effects=status,started"},
		{"full", "running", "verify", "agent needs=approved-first effects=status,started"}, // started, only when empty
		{"", "todo", "verify", "agent needs= effects=status,started"},                      // no lane: todo to verify stamps started
		{"light", "blocked", "verify", "agent needs= effects=status,started,blocked_by"},
		{"light", "approved", "running", "agent needs= effects=status,started"},
		{"", "todo", "running", "agent needs= effects=status,started"}, // no lane: no approval before running
		{"director", "todo", "running", "agent needs= effects=status,started"},
		{"", "running", "blocked", "agent needs=why effects=status,blocked_by"},
		{"full", "blocked", "running", "agent needs=approved-first effects=status,started,blocked_by"},
		{"light", "approved", "plan", "agent needs= effects=status"},
		{"light", "running", "todo", "agent needs= effects=status"},
		// A lane no pack defines: the strictest (approve_first, a person's close).
		{"rocket", "verify", "done", "person needs=approved-first effects=status,finished"},
		{"rocket", "approved", "running", "agent needs=approved-first effects=status,started"},
		// Back from cut: a person's, in every lane and with none, no approval asked for and none carried.
		{"", "cut", "todo", "person needs= effects=status,finished"},
		{"", "cut", "plan", "person needs= effects=status,finished"},
		{"light", "cut", "todo", "person needs= effects=status,finished"},
		{"light", "cut", "plan", "person needs= effects=status,finished"},
		{"director", "cut", "todo", "person needs= effects=status,finished"},
		{"director", "cut", "plan", "person needs= effects=status,finished"},
		{"full", "cut", "todo", "person needs= effects=status,finished"},
		{"full", "cut", "plan", "person needs= effects=status,finished"},
		{"rocket", "cut", "todo", "person needs= effects=status,finished"},
		{"rocket", "cut", "plan", "person needs= effects=status,finished"},
		// Never: out of done, to the same status, or a status the kind does not have.
		{"light", "done", "running", ""},
		{"", "done", "todo", ""},
		{"", "cut", "cut", ""},
		{"full", "running", "running", ""},
		{"light", "todo", "shipped", ""},
		{"light", "shipped", "todo", ""},
	} {
		m, ok := TaskMove(workflowLanes, c.lane, c.from, c.to)
		got := ""
		if ok {
			got = moveText(m)
			if m.Kind != "task" || m.Field != FieldStatus || m.Lane != c.lane || m.From != c.from || m.To != c.to {
				t.Errorf("%q %s to %s: %+v", c.lane, c.from, c.to, m)
			}
		}
		if got != c.want {
			t.Errorf("lane %q, %s to %s: %q, want %q", c.lane, c.from, c.to, got, c.want)
		}
	}
}

func TestTaskTableCoversTheStatuses(t *testing.T) {
	// Every status of bonsai.task/1 is reachable by one row, and the closed ones are the schema's.
	for _, s := range TaskStatuses() {
		found := false
		for _, tm := range taskMoves {
			found = found || tm.to == s
		}
		if !found {
			t.Errorf("taskMoves has no row to %s", s)
		}
	}
	for _, s := range TaskClosed {
		if !contains(TaskStatuses(), s) || TaskOpen(s) {
			t.Errorf("closed status %s", s)
		}
	}
	// From an open status, every other status; from done, none; from cut, todo and plan alone.
	if got := len(TaskMovesFrom(workflowLanes, "light", "running")); got != len(TaskStatuses())-1 {
		t.Errorf("moves from running: %d", got)
	}
	if got := TaskMovesFrom(workflowLanes, "light", "done"); len(got) != 0 {
		t.Errorf("moves from done: %v", got)
	}
	for _, lane := range []string{NoLane, "light", "director", "full", "rocket"} {
		if got := TaskMovesFrom(workflowLanes, lane, "cut"); len(got) != 2 || got[0].To != "todo" || got[1].To != "plan" {
			t.Errorf("lane %q, moves from cut: %v", lane, got)
		}
		if got := TaskMovesFrom(workflowLanes, lane, "done"); len(got) != 0 {
			t.Errorf("lane %q, moves from done: %v", lane, got)
		}
	}
}

func TestLaneOrder(t *testing.T) {
	ranks := map[string]int{}
	for _, l := range []string{NoLane, "light", "director", "full", "rocket"} {
		ranks[l] = LaneRuleOf(workflowLanes, l).Rank
	}
	// Contract §6: light, then director, then full; no lane the loosest; an unknown lane the strictest.
	if !(ranks[NoLane] < ranks["light"] && ranks["light"] < ranks["director"] && ranks["director"] < ranks["full"] &&
		ranks["full"] < ranks["rocket"]) {
		t.Errorf("ranks %v", ranks)
	}
	if r := LaneRuleOf(workflowLanes, "rocket"); r.Known || !r.ApproveFirst || r.Close != ByPerson {
		t.Errorf("an unknown lane: %+v", r)
	}
	if r := LaneRuleOf(workflowLanes, NoLane); !r.Known || r.ApproveFirst || r.Close != ByAgent {
		t.Errorf("no lane: %+v", r)
	}
	// Two other lanes of the same rank: a change between them is looser either way (a person's).
	odd := []LaneDef{{Lane: format.Lane{Name: "gate", ApproveFirst: true, Close: "agent"}},
		{Lane: format.Lane{Name: "close", ApproveFirst: false, Close: "person"}}}
	for _, p := range [][2]string{{"gate", "close"}, {"close", "gate"}} {
		if m, ok := LaneChange(odd, "running", p[0], p[1]); !ok || m.By != ByPerson {
			t.Errorf("%s to %s: %+v, want a person's", p[0], p[1], m)
		}
	}
}

func TestLaneChange(t *testing.T) {
	for _, c := range []struct {
		status, from, to string
		want             string // "" for no such change
	}{
		{"todo", NoLane, "light", ByAgent},     // null to a lane: stricter
		{"running", NoLane, "full", ByAgent},   // a running task too (check's approve-first follows, contract §6)
		{"todo", "light", NoLane, ByPerson},    // a lane to null: looser, so an agent cannot drop a lane's rules
		{"todo", "full", NoLane, ByPerson},     //
		{"plan", "light", "director", ByAgent}, // light, then director, then full
		{"plan", "director", "full", ByAgent},
		{"plan", "full", "light", ByPerson},
		{"plan", "director", "light", ByPerson},
		{"plan", "full", "rocket", ByAgent},  // to the strictest
		{"plan", "rocket", "full", ByPerson}, // from it
		{"plan", "light", "light", ""},       // no change
		{"done", NoLane, "full", ""},         // nothing moves on a closed task
		{"cut", "full", "light", ""},
	} {
		m, ok := LaneChange(workflowLanes, c.status, c.from, c.to)
		got := ""
		if ok {
			got = m.By
			if m.Field != FieldLane || m.Lane != c.from || strings.Join(m.Effects, ",") != "lane" || len(m.Needs) != 0 {
				t.Errorf("%+v", m)
			}
		}
		if got != c.want {
			t.Errorf("%s: lane %q to %q: %q, want %q", c.status, c.from, c.to, got, c.want)
		}
	}
}

func TestMovesForStatus(t *testing.T) {
	kinds, err := DocKinds(&format.Workspace{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	plan := DocKind{Kind: "plan", From: "base", Statuses: []string{"draft", "approved", "done"},
		Person: [][]string{{"draft", "approved"}, {"approved", "done"}}, Agent: [][]string{{"approved", "done"}},
		Stamp: schema.Object{{Key: "approved", Value: "approved"}}}
	notes := DocKind{Kind: "notes", From: "base"} // no statuses: no moves
	kinds = append(kinds, plan, notes)
	moves := Moves(kinds, workflowLanes)
	var lines []string
	count := map[string]int{}
	for i, m := range moves {
		if i > 0 {
			a, b := moves[i-1], m
			if a.Kind+"\x00"+a.Field+"\x00"+a.Lane+"\x00"+a.From+"\x00"+a.To >= b.Kind+"\x00"+b.Field+"\x00"+b.Lane+"\x00"+b.From+"\x00"+b.To {
				t.Errorf("not sorted at %d: %+v then %+v", i, a, b)
			}
		}
		count[m.Kind+"/"+m.Field]++
		if m.Kind != "task" {
			lines = append(lines, m.Kind+" "+m.From+">"+m.To+" "+moveText(m))
		}
	}
	// Tasks: 4 lanes (none and three) of 6 open statuses times 7 targets and cut's 2; lane changes among 4 lanes, 4 times 3.
	if count["task/status"] != 4*(6*7+2) || count["task/lane"] != 12 || count["notes/status"] != 0 {
		t.Errorf("counts %v", count)
	}
	want := []string{
		"bug fixed>open agent needs= effects=status,closed,fixed_by,fixed_in,why,task",
		"bug open>fixed agent needs=commit effects=status,closed,fixed_by,fixed_in,why,task",
		"bug open>watched agent needs=why effects=status,closed,why,task",
		"bug open>wontfix agent needs=why effects=status,closed,why,task",
		"bug watched>fixed agent needs=commit effects=status,closed,fixed_by,fixed_in,why,task",
		"bug watched>open agent needs= effects=status,closed,fixed_by,fixed_in,why,task",
		"bug wontfix>open agent needs= effects=status,closed,fixed_by,fixed_in,why,task",
		"plan approved>done agent needs= effects=status", // in both lists: an agent's, listed once
		"plan draft>approved person needs= effects=status,approved",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Errorf("moves of bug and plan:\n%s\nwant\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
	// The same list twice, byte for byte, and with no lanes in force only no lane's.
	again := Moves(kinds, workflowLanes)
	for i := range moves {
		if moveText(moves[i])+moves[i].From+moves[i].To != moveText(again[i])+again[i].From+again[i].To {
			t.Fatalf("not stable at %d", i)
		}
	}
	none := Moves(kinds[:1], nil)
	if len(none) != 6*7+2 {
		t.Errorf("with no lanes: %d moves", len(none))
	}
	for _, m := range none {
		if m.Lane != NoLane || m.Field != FieldStatus {
			t.Errorf("with no lanes: %+v", m)
		}
	}
	o := Move{Kind: "task", Field: FieldLane, To: "light", By: ByAgent, Needs: []string{}, Effects: []string{"lane"}}.Object()
	if got := schema.Show(o); got != `{"kind":"task","field":"lane","lane":null,"from":null,"to":"light","by":"agent","needs":[],"effects":["lane"]}` {
		t.Errorf("Object: %s", got)
	}
}

// The words a move prints are bonsai.status/1's closed lists (the schema, their one home for readers), in its order.
func TestMoveWordsAreTheSchemas(t *testing.T) {
	props, _ := format.MustLookup("status").Schema().Get("properties")
	moves, _ := props.(schema.Object).Get("moves")
	items, _ := moves.(schema.Object).Get("items")
	mp, _ := items.(schema.Object).Get("properties")
	enumAt := func(keys ...string) string {
		var v any = mp
		for _, k := range keys {
			v, _ = v.(schema.Object).Get(k)
		}
		return schema.Show(v)
	}
	for _, c := range []struct{ got, want string }{
		{enumAt("field", "enum"), schema.Show([]any{FieldStatus, FieldLane})},
		{enumAt("by", "enum"), schema.Show([]any{ByPerson, ByAgent})},
		{enumAt("needs", "items", "enum"), schema.Show([]any{NeedApprovedFirst, NeedWhy, NeedCommit})},
	} {
		if c.got != c.want {
			t.Errorf("schema %s, code %s", c.got, c.want)
		}
	}
}
