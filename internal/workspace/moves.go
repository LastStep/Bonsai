package workspace

// The move rules (contract §6 and §10.2): which status moves each document kind allows, whose each one is (a
// person's or an agent's), what it needs and what it writes, and, for a task, how its lane changes. The task kind's
// table is taskMoves (documents.go, beside bugMoves), read here with the lane in force; the bug kind's moves are
// bugMoves with bugMoveRules; a pack's kind's are its declared person and agent moves. One home for every reader:
// status --json prints Moves (its moves field, formats set 15), and bonsai task move and bonsai check read TaskMove,
// TaskMovesFrom, LaneChange and LaneRuleOf.
//
// Lanes. A lane's rules are its approve_first and its close (contract §6). Its rank is how strict it is: the count of
// approve_first true and close person (workflow's light 0, director 1, full 2: contract §6's order, light, then
// director, then full). A task with no lane (lane: null) keeps the meaning it has always had: no lane rules (no
// approval before running, an agent's close) and the loosest rank, -1. A lane no pack in force defines is the
// strictest (contract §6): approve_first, a person's close, rank 3. A lane change to a higher rank is stricter (an
// agent's move); any other, a change between two lanes of the same rank among them, is looser (a person's move, the
// safe side), so an agent can never drop a lane, or trade it for another as strict, to escape its rules.

import (
	"sort"

	"github.com/LastStep/Bonsai/internal/schema"
)

// Whose a move is (status --json's moves[].by).
const (
	ByPerson = "person"
	ByAgent  = "agent"
	byClose  = "close" // taskMoves only: the lane's close decides
)

// What a move changes (status --json's moves[].field): a document's status, or a task's lane.
const (
	FieldStatus = "status"
	FieldLane   = "lane"
)

// What a move needs before it is made (status --json's moves[].needs), a closed list.
const (
	// NeedApprovedFirst: in an approve_first lane, the task read approved since it last read todo or plan (contract
	// §6), judged from git history.
	NeedApprovedFirst = "approved-first"
	// NeedWhy: words saying why (a task's move to blocked fills blocked_by with them; a bug's wontfix and watch).
	NeedWhy = "why"
	// NeedCommit: the commit that fixed it, one the repository holds (a bug's fix).
	NeedCommit = "commit"
)

// NoLane is a task's lane when it has none (lane: null), as Move.Lane, From and To hold it.
const NoLane = ""

// Move is one move a document kind allows, as status --json's moves prints it.
type Move struct {
	Kind    string   // the document kind
	Field   string   // FieldStatus or FieldLane
	Lane    string   // a task's lane when the move is made (a lane change's From); NoLane for none and for other kinds
	From    string   // the status, or the lane, moved from (NoLane for none)
	To      string   // the status, or the lane, moved to (NoLane for none)
	By      string   // ByPerson or ByAgent: a person may also make any agent's move
	Needs   []string // NeedApprovedFirst, NeedWhy, NeedCommit; none for most
	Effects []string // the fields it writes, in contract §10.2's order: status (or lane), stamps, then the rest
}

// Object gives the move as status --json's moves entry holds it: kind, field, lane, from, to, by, needs, effects; a
// lane, from or to that is none prints null.
func (m Move) Object() schema.Object {
	orNull := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	return schema.Object{{Key: "kind", Value: m.Kind}, {Key: "field", Value: m.Field}, {Key: "lane", Value: orNull(m.Lane)},
		{Key: "from", Value: orNull(m.From)}, {Key: "to", Value: orNull(m.To)}, {Key: "by", Value: m.By},
		{Key: "needs", Value: texts(m.Needs)}, {Key: "effects", Value: texts(m.Effects)}}
}

// taskMove is one row of taskMoves: the status moved to, whose (ByPerson, ByAgent, or byClose), whether
// approve_first gates it, whether it needs why.
type taskMove struct {
	to    string
	by    string
	gated bool
	why   bool
}

// moveRule is what a move needs and the fields it writes besides its status (bugMoveRules).
type moveRule struct {
	needs, effects []string
}

// LaneRule is a lane's rules as the move rules read them.
type LaneRule struct {
	Name         string // the lane's name; NoLane for none
	ApproveFirst bool
	Close        string // ByPerson or ByAgent
	Known        bool   // none, or a lane in force; false for a name no pack in force defines
	Rank         int    // -1 none; 0 to 2 a lane in force (approve_first and close person counted); 3 unknown
}

// LaneRuleOf gives the rules of a task's lane among the lanes in force: none (NoLane) has no rules and ranks loosest;
// a lane in force its own; any other name the strictest (contract §6).
func LaneRuleOf(lanes []LaneDef, name string) LaneRule {
	if name == NoLane {
		return LaneRule{Name: NoLane, Close: ByAgent, Known: true, Rank: -1}
	}
	for _, l := range lanes {
		if l.Name == name {
			r := LaneRule{Name: name, ApproveFirst: l.ApproveFirst, Close: ByAgent, Known: true}
			if l.Close == ByPerson {
				r.Close = ByPerson
			}
			if r.ApproveFirst {
				r.Rank++
			}
			if r.Close == ByPerson {
				r.Rank++
			}
			return r
		}
	}
	return LaneRule{Name: name, ApproveFirst: true, Close: ByPerson, Rank: 3}
}

// Stricter reports whether a task's lane moving from one lane to another is to a stricter lane (an agent's move):
// the new lane ranks higher. The same rank, or lower, is looser (a person's move).
func Stricter(lanes []LaneDef, from, to string) bool {
	return LaneRuleOf(lanes, to).Rank > LaneRuleOf(lanes, from).Rank
}

// TaskStatuses are the task kind's statuses, bonsai.task/1's enum (their one home), todo first.
func TaskStatuses() []string { return enumOf("task") }

// TaskOpen reports a task status something may move out of: one of the kind's statuses, not done or cut.
func TaskOpen(status string) bool {
	return contains(TaskStatuses(), status) && !contains(TaskClosed, status)
}

// TaskMove gives the rule for a task in lane moving from one status to another (contract §10.2): whose it is, what
// it needs and what it writes. false when the move is not allowed (the transition refusal): out of done or cut, to
// the same status, or from or to a status the kind does not have.
func TaskMove(lanes []LaneDef, lane, from, to string) (Move, bool) {
	if !TaskOpen(from) || from == to || !contains(TaskStatuses(), to) {
		return Move{}, false
	}
	rule := LaneRuleOf(lanes, lane)
	for _, tm := range taskMoves {
		if tm.to != to {
			continue
		}
		m := Move{Kind: "task", Field: FieldStatus, Lane: lane, From: from, To: to, By: tm.by, Needs: []string{},
			Effects: []string{FieldStatus}}
		if m.By == byClose {
			m.By = rule.Close
		}
		if tm.gated && rule.ApproveFirst {
			m.Needs = append(m.Needs, NeedApprovedFirst)
		}
		if tm.why {
			m.Needs = append(m.Needs, NeedWhy)
		}
		if f := taskStamp.String(to); f != "" {
			m.Effects = append(m.Effects, f)
		} else if to == "verify" {
			// started is stamped on a move into verify too, as on one into running, and only when empty (contract
			// §7.3): a task with no lane may go from todo to verify, and bonsai check's task-stamp-missing finds a
			// task at running or verify with no started (plan P-T-6039, stage 2).
			m.Effects = append(m.Effects, "started")
		}
		if to == "blocked" || from == "blocked" {
			m.Effects = append(m.Effects, "blocked_by") // filled from why, or emptied on leaving blocked
		}
		return m, true
	}
	return Move{}, false
}

// TaskMovesFrom lists the moves a task in lane may make from a status, in the kind's status order: none from done or
// cut.
func TaskMovesFrom(lanes []LaneDef, lane, from string) []Move {
	var out []Move
	for _, to := range TaskStatuses() {
		if m, ok := TaskMove(lanes, lane, from, to); ok {
			out = append(out, m)
		}
	}
	return out
}

// LaneChange gives the rule for a task at status changing its lane from one to another (NoLane for none): an agent's
// to a stricter lane, else a person's (Stricter); it writes the lane line alone. false when the lane does not change
// or the task is done or cut (nothing moves on a closed task).
func LaneChange(lanes []LaneDef, status, from, to string) (Move, bool) {
	if from == to || !TaskOpen(status) {
		return Move{}, false
	}
	m := Move{Kind: "task", Field: FieldLane, Lane: from, From: from, To: to, By: ByPerson, Needs: []string{},
		Effects: []string{FieldLane}}
	if Stricter(lanes, from, to) {
		m.By = ByAgent
	}
	return m, true
}

// Moves lists every move the kinds in force allow, as status --json's moves holds it: for the task kind, every
// status move in each lane (none, then each lane in force) and every lane change between them; for every other kind
// with statuses, its declared moves (the bug kind's, bugMoves; a pack's, its person and agent moves, a pair in both
// listed once as an agent's), each with the stamp field its status sets. Sorted by kind, field, lane, from and to
// (none first), so the list is byte-stable.
func Moves(kinds []DocKind, lanes []LaneDef) []Move {
	var out []Move
	for _, k := range kinds {
		switch {
		case k.Kind == "task" && k.From == "bonsai":
			names := []string{NoLane}
			for _, l := range lanes {
				if !contains(names, l.Name) {
					names = append(names, l.Name)
				}
			}
			for _, lane := range names {
				for _, from := range TaskStatuses() {
					out = append(out, TaskMovesFrom(lanes, lane, from)...)
				}
				for _, to := range names {
					if m, ok := LaneChange(lanes, "todo", lane, to); ok {
						out = append(out, m)
					}
				}
			}
		case len(k.Statuses) > 0:
			out = append(out, declaredMoves(k)...)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		for _, p := range [][2]string{{a.Kind, b.Kind}, {a.Field, b.Field}, {a.Lane, b.Lane}, {a.From, b.From}, {a.To, b.To}} {
			if p[0] != p[1] {
				return p[0] < p[1]
			}
		}
		return false
	})
	return out
}

// declaredMoves are a kind's declared moves (its agent's, then its person's not already an agent's), each writing its
// status and the stamp its status sets; the bug kind's with what bugMoveRules adds.
func declaredMoves(k DocKind) []Move {
	var out []Move
	seen := map[[2]string]bool{}
	add := func(pairs [][]string, by string) {
		for _, p := range pairs {
			if len(p) != 2 || seen[[2]string{p[0], p[1]}] {
				continue
			}
			seen[[2]string{p[0], p[1]}] = true
			m := Move{Kind: k.Kind, Field: FieldStatus, From: p[0], To: p[1], By: by, Needs: []string{}, Effects: []string{FieldStatus}}
			if r, ok := bugMoveRules[p[1]]; ok && k.Kind == "bug" && k.From == "bonsai" {
				m.Needs = append(m.Needs, r.needs...)
				m.Effects = append(m.Effects, r.effects...)
			} else if f := k.Stamp.String(p[1]); f != "" {
				m.Effects = append(m.Effects, f)
			}
			out = append(out, m)
		}
	}
	add(k.Agent, ByAgent)
	add(k.Person, ByPerson)
	return out
}
