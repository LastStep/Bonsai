package guard

// A person's stop (bonsai stop; Bonsai 1.2.0, plan P-T-6039 stage 4; contract §10.7): the agents a person stopped are
// held at their next tool call, on both hook lines, before any other judgment (hook.go's work).
//
// Who is held, by the notes under the main checkout's .bonsai/local/stops/ (internal/stops):
//   - a session whose environment names a stopped task (BONSAI_TASK), its subagents with it, since they share it;
//   - a subagent (agent_id in the payload) whose tied brief is to a stopped task's address, <role>@<task> or
//     <role>@<task>#<n>, or, where that address names no task, whose brief's own task is it (briefTask);
//   - the one subagent whose id the payload carries, stopped by it.
//
// A brief named in the call that started the agent ties at the agent's first call, before this judgment, so a stop set
// earlier holds it from that very call. One it ties by reading it, or by a SendMessage's offer, ties while that call is
// counted, after this judgment: that call goes on and the next is held. An agent that ties no brief (it was given
// none, or another agent tied it first) is reached by its id, or its session's BONSAI_TASK. A nested agent with a brief
// of its own is held by that brief's task, not its caller's; one with none goes on while its caller is held.
//
// A tie that cannot be read holds no one: the guard cannot tell which task it is, and holding every such agent would
// stop agents no one stopped. The agent is still reached by its id, and its budget still judged (roles.go moves aside a
// state that does not read and says so).
//
// A session with neither, the person's own, reads no note and is never stopped. A person's session that sets
// BONSAI_TASK is that task's, and is stopped with it. The variable counts for the session's own project alone (contract
// §13). The session that briefed a stopped agent goes on.
//
// What a held agent may still do (exempt, budget.go's own exact forms): its report, reading its brief, the hand-back.
// Those go on to the usual judgment. Everything else is refused with the person's words (stopped).
//
// It fails closed, on that target alone: a note there that does not read holds as a stop does (stopped-unreadable).
// The second line passes the tools the first judges, as it does everywhere (decide), so a call is refused once. In a
// project whose lock declares no role there is no second line, so a tool the first does not match (Read, Grep) is not
// held there.
//
// A worktree's notes are its main checkout's as its .git names it, verified or not on this machine: a note only ever
// refuses, so one read from a main checkout Bonsai cannot verify opens nothing, while passing it over would leave a
// stopped agent at work.

import (
	"strings"

	"github.com/LastStep/Bonsai/internal/agents"
	"github.com/LastStep/Bonsai/internal/hookin"
	"github.com/LastStep/Bonsai/internal/stops"
	"github.com/LastStep/Bonsai/internal/workspace"
)

// stopped judges a call by the person's stops (this file's comment); held is false for a call no stop refuses.
func (j *judge) stopped(in *hookin.Payload) (d Decision, held bool) {
	if j.session == nil || j.second && firstLineTool(in.Tool) {
		return Decision{}, false
	}
	main := j.session.root
	if j.session.layout.Worktree() {
		main = j.session.layout.Main
	}
	if !stops.Any(main) {
		return Decision{}, false
	}
	type target struct{ kind, target, shown, how string }
	targets := []target{
		{stops.Task, strings.TrimSpace(j.getenv(workspace.TaskEnv)), "the task ", ""},
		{stops.Agent, in.AgentID, "the agent ", ""},
	}
	if task, id := j.briefTask(in); task != "" && task != targets[0].target {
		targets = append(targets, target{stops.Task, task, "the task ", ", which your brief " + id + " is for"})
	}
	for _, t := range targets {
		n, err := stops.Read(main, t.kind, t.target)
		if n == nil && err == nil {
			continue
		}
		ok, next := j.stoppedMay(in)
		if ok {
			return Decision{}, false
		}
		if err != nil {
			return deny(RuleStoppedUnreadable, "stop note unreadable: "+stops.Path(t.kind, t.target)+" cannot be read as a stop of "+
				t.shown+t.target+t.how+" ("+oneLine(stops.FaultWords(err))+"), so it is held as stopped", next+"; a person lifts it with "+
				"bonsai stop --clear"), true
		}
		words := "the person gave no reason"
		if w := strings.TrimSpace(oneLine(n.Why)); w != "" {
			words = `their words: "` + w + `"`
		}
		return deny(RuleStopped, "a person stopped "+t.shown+t.target+t.how+" ("+oneLine(n.At)+"); "+words, next), true
	}
	return Decision{}, false
}

// stopCaller finds whose call this is, as the roles do (resolve), once: the roles' run is kept for the call's own
// judgment (decide), so an agent's first call is joined to its brief, and recorded, once. rr is nil where the roles do
// not apply to the project, w nil where no role is committed.
func (j *judge) stopCaller(in *hookin.Payload) (rr *roleRun, w *who, err error) {
	if j.role == nil {
		if j.role = j.newRoleRun(in); j.role == nil {
			return nil, nil, nil
		}
	}
	if j.role.caller == nil {
		if j.role.caller, err = j.role.resolve(); err != nil {
			j.role.caller = nil
		}
	}
	return j.role, j.role.caller, err
}

// briefTask gives the task a subagent's tied brief is for, and the brief's id: the task its address names, else the
// brief's own; "" for a call no subagent makes, no tied brief, or one that cannot be read (this file's comment).
func (j *judge) briefTask(in *hookin.Payload) (task, id string) {
	if in.AgentID == "" {
		return "", ""
	}
	rr, w, err := j.stopCaller(in)
	if err != nil || w == nil || w.st == nil {
		return "", ""
	}
	tie := w.st.Window().Tie
	if tie == nil {
		return "", ""
	}
	if _, at, ok := strings.Cut(tie.To, "@"); ok {
		task, _, _ = strings.Cut(at, "#")
		return task, tie.Brief
	}
	b, why := readBrief(rr.main, tie.Brief)
	if why != "" {
		return "", ""
	}
	return b.task, tie.Brief
}

// stoppedMay reports whether a stopped agent may make this call (budget.go's exempt), and the next step where not.
// Where the roles do not apply, a named session's address is <BONSAI_ROLE>@<BONSAI_TASK>, and a subagent has none.
func (j *judge) stoppedMay(in *hookin.Payload) (ok bool, next string) {
	rr, w, err := j.stopCaller(in)
	if err != nil {
		return false, "stop: end your turn now, saying what you have and what is left"
	}
	if rr == nil {
		main := j.local(j.session).Main
		rr = &roleRun{j: j, in: in, main: main, store: agents.Store{Main: main}, now: j.clock()}
	}
	if w == nil {
		w = &who{}
		if in.AgentID == "" {
			w.h.Named, w.h.Role, w.h.Task = true, j.getenv(RoleEnv), strings.TrimSpace(j.getenv(workspace.TaskEnv))
		}
	}
	shown := ""
	switch {
	case in.Tool == "Read":
		shown = rr.briefPath(in.ReadPath)
	case shellTool(in.Tool):
		shown, _ = briefShow(in.Tool, in.Command)
	}
	if ok, _ := rr.exempt(w, shown); ok {
		return true, ""
	}
	addr := rr.address(w)
	if addr == "" {
		return false, "stop and report: end your turn now with a reply saying what you have and what is left"
	}
	return false, "stop and report: write your report, one shell call holding only: " + rr.reportCommand(w, addr) +
		"; then end your turn"
}
