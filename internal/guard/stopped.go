package guard

// A person's stop (bonsai stop; Bonsai 1.2.0, plan P-T-6039 stage 4; contract §10.7): the agents a person stopped are
// held at their next tool call, on both hook lines, before any other judgment (hook.go's work).
//
// Who is held, by the notes under the main checkout's .bonsai/local/stops/ (internal/stops):
//   - a session whose environment names a stopped task (BONSAI_TASK), its subagents with it, since they share it;
//   - a subagent (agent_id in the payload) whose tied brief is to a stopped task's address, <role>@<task> or
//     <role>@<task>#<n>, or, where that address names no task, whose brief's own task is it (briefTask);
//   - a subagent whose own task, as its state names it (agents.State.OwnTask), is a stopped one, tied brief or not: a
//     builder restarted on a dead one's brief, which the dead one still ties;
//   - the one subagent whose id the payload carries, stopped by it.
//
// A brief named in the call that started the agent ties at the agent's first call, before this judgment, so a stop set
// earlier holds it from that very call. A call made side by side with that first one waits up to stateWait for the
// first one's task line, written after its tie, and is held by either; it goes on only where neither is written by
// then, and the next is held once one is. One it ties by reading it, or by a SendMessage's offer, ties while that call
// is counted, after this judgment: that call goes on and the next is held. An agent with no tied brief and no own task
// (today's rule, or unclear) is reached by its id, or its session's BONSAI_TASK. A nested agent whose brief names a task
// is held by that task, not its caller's; one with no brief, or whose brief names no task, is held with its caller where
// it took its caller's own task, and else goes on.
//
// A tie that cannot be read, where the state names no own task either, holds no one: the guard cannot tell which task it
// is, and holding every such agent would stop agents no one stopped. The agent is still reached by its id, and its
// budget still judged (roles.go moves aside a state that does not read and says so).
//
// A session with neither, the person's own, reads no note and is never stopped. A person's session that sets
// BONSAI_TASK is that task's, and is stopped with it. The variable counts for the session's own project alone (contract
// §13). The session that briefed a stopped agent goes on.
//
// What a held agent may still do (exempt, budget.go's own exact forms): its report, reading its brief, the hand-back.
// Those go on to the usual judgment. One with no tied brief has no address to report from: it has the hand-back and its
// last reply, and its refusal says so (stoppedMay). Everything else is refused with the person's words (stopped).
//
// A refused call is counted as any other refused call is (countStopped, budget.go's count): its line is appended, so
// the calls file holds every call the guard saw, an agent's first among them, and the look for a rewritten one
// (callsRewritten) stays as it is and reads true once the stop is lifted. It runs on the stopped calls too, so a calls
// file rewritten or removed while its agent is stopped is caught at its next call, stopped or not. A stop so resets and
// hides no count: a stopped agent's calls spend its actions, and the time it is stopped counts against its minutes
// (they run since its window's start, by the clock; a pause would be a state of its own to keep and to forge). An agent
// past its budget when its stop is lifted is refused as any is, until its caller writes it a newer brief.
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
	own := j.ownStopTask(in) // before the tie: its wait reads the state again, and the tie is written before the task
	brief, id := j.briefTask(in)
	if brief != "" && brief != targets[0].target {
		targets = append(targets, target{stops.Task, brief, "the task ", ", which your brief " + id + " is for"})
	}
	if own != "" && own != targets[0].target && own != brief {
		targets = append(targets, target{stops.Task, own, "the task ", ", which is your own task"})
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
		j.countStopped(in)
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

// countStopped counts a call a stop refuses, where its caller's calls are counted (this file's comment). The refusal
// stays the stop's, whatever the count finds: a budget found spent is on the agent's state for its later calls. A brief
// the call would have read ties nothing, since the call does not run.
func (j *judge) countStopped(in *hookin.Payload) {
	if rr, w, err := j.stopCaller(in); err == nil && w != nil && w.counted {
		rr.count(w, nil)
	}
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

func (j *judge) ownStopTask(in *hookin.Payload) string {
	if in.AgentID == "" {
		return ""
	}
	rr, w, err := j.stopCaller(in)
	if err != nil || w == nil {
		return ""
	}
	return rr.ownTask(w).ID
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
	if task, ok := addressTask(tie.To); ok {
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
