package guard

// A person's stop (bonsai stop; Bonsai 1.2.0, plan P-T-6039 stage 4; contract §10.7): the agents a person stopped are
// held at their next tool call, on both hook lines, before any other judgment (hook.go's work).
//
// Who is held, by the notes under the main checkout's .bonsai/local/stops/ (internal/stops):
//   - a session whose environment names a stopped task (BONSAI_TASK), its subagents with it, since they share it;
//   - the one subagent whose id the payload carries (agent_id), stopped by it.
//
// A session with neither, the person's own, reads no note and is never stopped. A person's session that sets
// BONSAI_TASK is that task's, and is stopped with it. The variable counts for the session's own project alone (contract
// §13). An agent started in a session that names no task is reached by its id only.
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
	for _, t := range []struct{ kind, target, shown string }{
		{stops.Task, strings.TrimSpace(j.getenv(workspace.TaskEnv)), "the task "},
		{stops.Agent, in.AgentID, "the agent "},
	} {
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
				t.shown+t.target+" ("+oneLine(stops.FaultWords(err))+"), so it is held as stopped", next+"; a person lifts it with "+
				"bonsai stop --clear"), true
		}
		words := "the person gave no reason"
		if w := strings.TrimSpace(oneLine(n.Why)); w != "" {
			words = `their words: "` + w + `"`
		}
		return deny(RuleStopped, "a person stopped "+t.shown+t.target+" ("+oneLine(n.At)+"); "+words, next), true
	}
	return Decision{}, false
}

// stoppedMay reports whether a stopped agent may make this call (budget.go's exempt), and the next step where not. The
// roles' run it makes is kept for the call's own judgment (decide), so an agent's first call is joined to its brief
// once. Where the roles do not apply, a named session's address is <BONSAI_ROLE>@<BONSAI_TASK>, and a subagent has none.
func (j *judge) stoppedMay(in *hookin.Payload) (ok bool, next string) {
	var w *who
	rr := j.newRoleRun(in)
	if rr != nil {
		j.role = rr
		found, err := rr.resolve()
		if err != nil {
			return false, "stop: end your turn now, saying what you have and what is left"
		}
		w, rr.caller = found, found
	} else {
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
