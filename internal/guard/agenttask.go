package guard

// A subagent's own task (contract section 13, "An agent's own task"): which task's grants count for it. It is worked
// out at its first call and written once in its state; agents.State.OwnTask is its one reading. Every case the guard
// cannot tell gives no grant.
//
// Known limits: a script, or any write the guard cannot read, can forge a state file, or a task file's list or status;
// git can put another branch's copy of a task file in the main checkout.

import (
	"fmt"
	"strings"

	"github.com/LastStep/Bonsai/internal/agents"
	"github.com/LastStep/Bonsai/internal/format"
)

// join is how a subagent was joined to the call that started it (pick).
type join int

const (
	joinedNone   join = iota
	joinedByCall      // Claude Code's meta file names the call
	joinedAsFork      // a skill's fork: the meta file names its caller, no call
	joinedGuess       // by type and order alone
)

// maxTaskWhy keeps a task line, and the refusal that quotes it, short: a line past the state's cap is not written at all.
const maxTaskWhy = 400

func unclearTask(why string) agents.OwnTask {
	if r := []rune(oneLine(why)); len(r) > maxTaskWhy {
		why = string(r[:maxTaskWhy]) + "..."
	} else {
		why = string(r)
	}
	return agents.OwnTask{Why: why}
}

// fixTask writes the agent's own task, after its link and its tie. lost says an earlier state of this agent was set
// aside or taken away: a task given it later by its caller may have gone with it, so only its starting call's brief
// fixes one again.
func (rr *roleRun) fixTask(w *who, sp *agents.Spawn, how join, lost bool) {
	if w.fault != "" {
		return
	}
	own, byBrief := rr.workOutTask(w, sp, how)
	if lost && !byBrief && !own.Unclear() {
		own = unclearTask("its state was set aside or taken away, and no brief in the call that started it names a task")
	}
	rr.writeTask(w, own)
}

// writeTask appends a task line and reads the state back: of two written side by side, the one that stands is read.
func (rr *roleRun) writeTask(w *who, own agents.OwnTask) {
	e := agents.Event{E: agents.EventTask, At: agents.StampMilli(rr.now), Task: own.ID, Rule: own.Rule, Why: own.Why}
	if err := rr.appendEvent(w, e); err != nil {
		rr.note(RuleStateUnreadable, "this agent's own task cannot be written down ("+oneLine(err.Error())+"), so no task's "+
			"grants count for it")
	}
	if st, err := rr.store.Read(rr.in.Session, w.key); err == nil {
		w.st = st
	}
}

// workOutTask works a subagent's own task out, in the contract's order; byBrief says a brief of its starting call
// named it.
func (rr *roleRun) workOutTask(w *who, sp *agents.Spawn, how join) (own agents.OwnTask, byBrief bool) {
	switch {
	case w.h.Role == "" && !w.h.Unbacked:
		return agents.OwnTask{Rule: true}, false // it changes nothing: this files its hours only
	case w.h.Unbacked || sp == nil || how == joinedNone || how == joinedGuess:
		return unclearTask("the guard cannot tell which call started it"), false
	case how == joinedAsFork || sp.Tool == "Skill":
		return rr.callersTask(sp.Parent), false
	}
	id, why := rr.briefsTask(w, sp.Briefs, sp.More, sp.Parent)
	switch {
	case why != "":
		return unclearTask(why), false
	case id != "":
		return agents.OwnTask{ID: id}, true
	}
	return rr.callersTask(sp.Parent), false
}

// topLevel reports a caller, as a link names it, that is a session and no subagent.
func (rr *roleRun) topLevel(parent string) bool {
	return parent == "session" || parent != "" && parent == rr.in.Session
}

// callersTask is what an agent with no brief takes from its caller.
func (rr *roleRun) callersTask(parent string) agents.OwnTask {
	if rr.topLevel(parent) {
		return agents.OwnTask{Rule: true}
	}
	own := rr.store.OwnTask(rr.in.Session, parent, stateWait)
	if own.Unclear() {
		return unclearTask("its caller's own task is unclear: " + own.Why)
	}
	return own
}

// briefsTask gives the one task the briefs a call or a SendMessage names are for: "" with no why when none names a
// task, why when that is unclear. A brief another agent has tied counts: a builder restarted on a dead one's brief.
func (rr *roleRun) briefsTask(w *who, ids []string, more bool, parent string) (task, why string) {
	from := ""
	for _, id := range ids {
		b, why := rr.firstTie(w, id)
		switch {
		case b != nil && b.kind == format.KindReport:
			continue
		case why != "":
			return "", "the message " + id + " it was given is not a brief for it: " + why
		}
		t, why := b.ownTask()
		switch {
		case why != "":
			return "", "its brief " + id + " " + why
		case t == "":
		case task != "" && t != task:
			return "", fmt.Sprintf("its briefs %s and %s are for different tasks (%s, %s)", from, id, task, t)
		default:
			task, from = t, id
		}
	}
	if more {
		return "", "it was given more messages than the guard reads"
	}
	if task == "" || rr.topLevel(parent) {
		return task, ""
	}
	switch own := rr.store.OwnTask(rr.in.Session, parent, stateWait); {
	case own.ID == task:
		return task, ""
	case own.ID != "":
		return "", "its brief " + from + " is for " + task + ", and its caller's own task is " + own.ID
	}
	return "", "its brief " + from + " is for " + task + ", and its caller has no task of its own to hand on"
}

// judgedBrief is one brief judged as a first tie.
type judgedBrief struct {
	b   *brief
	why string
}

// firstTie judges a brief as the agent's first tie, once a call: the tie and the task are so told from one reading of
// its file.
func (rr *roleRun) firstTie(w *who, id string) (*brief, string) {
	if g, ok := rr.judged[id]; ok {
		return g.b, g.why
	}
	b, why := rr.judgeBrief(w, id, nil)
	if rr.judged == nil {
		rr.judged = map[string]judgedBrief{}
	}
	rr.judged[id] = judgedBrief{b, why}
	return b, why
}

// addressTask gives the task an address names, <role>@<task> or <role>@<task>#<n>; ok false where it names none.
func addressTask(addr string) (task string, ok bool) {
	_, at, ok := strings.Cut(addr, "@")
	task, _, _ = strings.Cut(at, "#")
	return task, ok
}

// ownTask gives the task a brief is for, "" for none; why when its address and its task field differ.
func (b *brief) ownTask() (task, why string) {
	at, _ := addressTask(b.to)
	switch {
	case at == "":
		return b.task, ""
	case b.task != "" && b.task != at:
		return "", "is to " + quote(b.to, 60) + " and its task reads " + b.task
	}
	return at, ""
}

// ownTask gives the caller's own task, waiting once a call for the call that made its state to write it.
func (rr *roleRun) ownTask(w *who) agents.OwnTask {
	if rr.in.AgentID == "" {
		return agents.OwnTask{Rule: true}
	}
	if w.st == nil {
		return unclearTask("its state cannot be read")
	}
	own := w.st.OwnTask()
	if own.Pending && !w.waited {
		w.waited = true
		own = rr.store.OwnTask(rr.in.Session, w.key, stateWait)
		if st, err := rr.store.Read(rr.in.Session, w.key); err == nil {
			w.st = st
		}
	}
	return own
}

// laterTie says why a subagent may not tie a sound brief after its first call, "" when it may. An agent at today's
// rule is given the brief's task here, by its own caller's SendMessage alone; any other such brief ties its budget and
// changes no task, so a stop of the brief's task still holds the agent.
func (rr *roleRun) laterTie(w *who, b *brief, by string, offer *agents.Event) string {
	own := rr.ownTask(w)
	if by == tieByRead {
		if own.Pending {
			return "this agent's own task is not written down yet; read the brief again at a later call"
		}
		if why := rr.anothersBrief(w, b.id); why != "" {
			return why
		}
	}
	if own.Rule && by == tieByOffer && offer != nil {
		if link := w.st.Link(); link != nil && offer.Parent != "" && offer.Parent == link.Parent {
			task, why := rr.briefsTask(w, offer.Briefs, offer.More, offer.Parent)
			if why != "" {
				rr.note(RuleBriefNotTied, "the SendMessage naming the brief "+b.id+" gives this agent no task: "+why)
			}
			if task != "" {
				rr.writeTask(w, agents.OwnTask{ID: task})
				if own = w.st.OwnTask(); own.ID != task {
					return "it is for " + task + ", which could not be written down as this agent's own"
				}
			}
		}
	}
	if own.ID == "" {
		return ""
	}
	task, why := b.ownTask()
	switch {
	case why != "":
		return "it " + why
	case task != "" && task != own.ID:
		return "it is for " + task + ", and this agent's own task is " + own.ID + ", fixed when it started"
	}
	return ""
}

// anothersBrief says why a brief read is another agent's: a kept starting call of the session, other than this
// agent's own, names it. Its rightful agent may not have made its first call yet, so no tie file shows it.
func (rr *roleRun) anothersBrief(w *who, id string) string {
	spawns, err := rr.store.Spawns(rr.in.Session)
	if err != nil {
		return "the session's starting calls cannot be read (" + oneLine(err.Error()) + "), so whose brief it is cannot be told"
	}
	mine := ""
	if link := w.st.Link(); link != nil {
		mine = link.Call
	}
	other := false
	for _, sp := range spawns {
		if !listHas(sp.Briefs, id) {
			continue
		}
		if sp.Use == mine {
			return ""
		}
		other = true
	}
	if other {
		return "another agent's starting call names it"
	}
	return ""
}

// agentTask is the calling subagent's own task for the grants (readGrant). Where no linked pack declares a role, and
// for a top-level session, today's rule stands.
func (j *judge) agentTask() agents.OwnTask {
	if j.agentID == "" || j.role == nil || j.role.caller == nil {
		return agents.OwnTask{Rule: true}
	}
	return j.role.ownTask(j.role.caller)
}

// agentNext is the next step of a refusal for want of a grant, for a subagent with its own task or an unclear one.
func agentNext(own agents.OwnTask) string {
	switch {
	case own.Pending:
		return "try the call again; if it is refused again, leave the file as it is and report it: your caller writes a new " +
			"brief to a new agent"
	case own.Unclear():
		return "leave the file as it is and report it: your caller writes a new brief, for one task, to a new agent; what " +
			"needs no grant you may still do"
	}
	return "leave the file as it is and report it: only " + own.ID + "'s bonsai.allows counts for you, while it reads " +
		"running, and only the person's session changes that list; work under another task needs a new brief to a new agent"
}
