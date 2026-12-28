package main

// bonsai stop (Bonsai 1.2.0, plan P-T-6039 stage 4; contract section 10.7): a person halts the agents working a task,
// or one agent, at their next tool call, in every project. It writes, lifts or lists notes (internal/stops) under the
// main checkout's .bonsai/local/stops/, wherever it runs; the guard refuses a stopped agent's calls by them
// (internal/guard/stopped.go) and the stop gate lets its session end. It ends no process: a caller that wants the
// session gone (the studio's Stop button) does that after. With --json it prints bonsai.stop/1 (format.StopDoc).
//
// A person's command (personOnly): refused in an agent's session, where the guard refuses it too, whatever a task
// grants. --list reads only, and is anyone's. Each stop set or lifted appends one halt record to the log.

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/LastStep/Bonsai/internal/asks"
	"github.com/LastStep/Bonsai/internal/engine"
	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/record"
	"github.com/LastStep/Bonsai/internal/redact"
	"github.com/LastStep/Bonsai/internal/stops"
	"github.com/LastStep/Bonsai/internal/workspace"
)

func init() { register(haltWord) }

// maxStopWhy caps --why, in characters, so a refusal that gives it stays readable.
const maxStopWhy = 500

var haltWord = &Word{
	Name:    "stop",
	Order:   22,
	Title:   "halt a task's agents, or one agent, at their next tool call (contract section 10.7).",
	Summary: "halt a task's agents, or one agent (a person's command)",
	Args:    "<task> [flags]",
	About: `It stops every session started for the task (BONSAI_TASK names it) with the agents inside it, and every agent whose
brief is to <role>@<task> or whose own task it is, or with --agent the one agent of that id. From its next tool call a
stopped agent is refused everything but its report, reading its brief and the hand-back, with your words, until you
lift the stop; its session may end without a green ladder. The session you talk to is not stopped, unless you started
it with BONSAI_TASK set to that task. The session that briefed a stopped agent goes on. An agent with no brief and no
task of its own is stopped by its id: bonsai agents --json lists them.
`,
	Flags: []Flag{
		{Name: "--agent", Value: "ID", Help: "stop (or with --clear, free) the one agent of this id, in place of a task"},
		{Name: "--why", Value: "TEXT", Help: "your words, which each refusal gives the agent (at most 500 characters)"},
		{Name: "--clear", Help: "lift the stop of the task, or of the --agent"},
		{Name: "--list", Help: "list the stops in force (reads only: anyone may run it)"},
		{Name: "--json", Help: "print the bonsai.stop/1 document (for programs) instead of plain text"},
	},
	Notes: `A stop is a person's: in an agent's session it is refused (person-command), but for --list. It is a note in the main
checkout's .bonsai/local/stops/, wherever the command runs; it holds until --clear, and is logged. It ends no process,
and an agent that makes no tool call is not reached. The time an agent is stopped, and its refused calls, count
against its budget: past it, it needs a newer brief. Where no pack declares roles, the guard sees only the tools that
write, run a command or edit, so reads go on there.
`,
	Exits: []Exit{
		{Code: 0, Means: "stopped, lifted (or nothing to lift), or listed"},
		{Code: 2, Means: "bad input: no task or agent named, both, or a value of the wrong form. Nothing was written"},
		{Code: 3, Means: "a note, or their folder, could not be read or written"},
		{Code: 4, Means: "an agent's session (person-command); not in a git checkout or not linked; no task with that id\n(task-not-found); a worktree whose main checkout is not verified (main-not-verified). Nothing was written"},
	},
	Examples: []string{"bonsai stop T-0901 --why \"wrong approach, wait for me\"", "bonsai stop --agent a1b2c3d4e5f60718",
		"bonsai stop --clear T-0901", "bonsai stop --list --json"},
	Refused: func(c *call, e *engine.Error) encoder { return stopDoc(c, nil, "refused", nil, e) },
	Run:     runStop,
}

// stopSub is what the command line asks for.
func stopSub(c *call) string {
	switch {
	case c.has("--list"):
		return "list"
	case c.has("--clear"):
		return "clear"
	}
	return "stop"
}

func stopDoc(c *call, ref *format.WorkspaceRef, result string, notes []stops.Note, e *engine.Error) *format.StopDoc {
	sub := stopSub(c)
	doc := &format.StopDoc{Workspace: ref, Command: &sub, Result: result, Stops: []format.Stop{}}
	for _, n := range notes {
		s := format.Stop{Kind: n.Kind, Target: n.Target, Readable: n.Fault == nil, Path: stops.Path(n.Kind, n.Target)}
		if n.Fault == nil {
			s.At = strp(engine.ASCII(n.At))
			if n.Why != "" {
				s.Why = strp(engine.ASCII(n.Why))
			}
		}
		doc.Stops = append(doc.Stops, s)
	}
	if e != nil {
		doc.Error = e.Object()
	}
	return doc
}

func runStop(c *call) int {
	sub := stopSub(c)
	if sub == "list" {
		if c.has("--clear") || c.has("--agent") || c.has("--why") || len(c.rest) > 0 {
			return c.refuse(c.flagError("stop --list takes nothing with it but --json"))
		}
		return c.stopList()
	}
	// Whose command it is comes first, so an agent's session is told that whatever else its line holds.
	if e := personOnly("bonsai stop", "it stops a task's agents or lifts their stop", c.line()); e != nil {
		return c.refuse(e)
	}
	kind, target := stops.Task, ""
	switch {
	case c.has("--agent") && len(c.rest) == 0:
		kind, target = stops.Agent, c.value("--agent")
	case !c.has("--agent") && len(c.rest) == 1:
		target = c.rest[0]
	default:
		return c.refuse(c.flagError("stop takes one task id, or --agent with one agent's id"))
	}
	if !stops.Valid(kind, target) {
		what, next := "a task id", "give a task id, T- and 4 to 6 digits (T-0901)"
		if kind == stops.Agent {
			what, next = "an agent's id", "give an agent's id as bonsai agents --json lists it (letters, digits, _ and -)"
		}
		return c.refuse(&engine.Error{Code: "bad-value", Exit: exitInput, What: engine.ASCII(target) + " is not " + what, Next: next})
	}
	why := strings.Join(strings.Fields(c.value("--why")), " ")
	switch {
	case sub == "clear" && c.has("--why"):
		return c.refuse(c.flagError("stop --clear takes no --why"))
	case len([]rune(why)) > maxStopWhy:
		return c.refuse(&engine.Error{Code: "bad-value", Exit: exitInput, What: fmt.Sprintf("--why is longer than %d characters", maxStopWhy),
			Next: fmt.Sprintf("say why in at most %d characters", maxStopWhy)})
	}
	site, e := askSite()
	if e != nil {
		return c.refuse(e)
	}
	if e := stopMain(site); e != nil {
		return c.stopFail(site, e)
	}
	main := site.place.Local.Main
	if sub == "clear" {
		return c.stopClear(site, main, kind, target)
	}
	if kind == stops.Task {
		if e := stopTaskThere(site, main, target); e != nil {
			return c.stopFail(site, e)
		}
	}
	now := time.Now()
	n := stops.Note{Kind: kind, Target: target, Why: why, At: now.UTC().Format(record.AtLayout)}
	if err := stops.Write(main, n); err != nil {
		return c.stopFail(site, &engine.Error{Code: "write-failed", Exit: exitRuntime,
			What: stops.Path(kind, target) + " cannot be written: " + engine.ASCII(stops.FaultWords(err)) + "; nothing was stopped",
			Next: "check that the main checkout's .bonsai/local/ can be written, then run the command again"})
	}
	c.haltRecord(site, n, sub, now)
	if c.json {
		return c.printDoc(stopDoc(c, site.ref, "stopped", []stops.Note{n}, nil), exitOK)
	}
	out := "bonsai stop: the " + kind + " " + target + " is stopped\n"
	if why != "" {
		out += "  why     " + engine.ASCII(why) + "\n"
	}
	if kind == stops.Task {
		out += "  who     every session with BONSAI_TASK=" + target + " and the agents inside it, and every agent\n" +
			"          whose brief is to <role>@" + target + " or whose own task it is, from their next tool call.\n" +
			"          An agent with no brief and no task of its own goes on: stop it by its id,\n" +
			"          bonsai stop --agent <id> (bonsai agents lists each agent, its task and its brief)\n"
	} else {
		out += "  who     that one agent, from its next tool call\n"
	}
	return c.print(out + "  lift    " + clearLine(kind, target) + "\n")
}

// stopMain refuses in a worktree whose main checkout is not verified: the notes are the main checkout's, so its own
// would list, set or lift nothing the guard reads.
func stopMain(site *asksSite) *engine.Error {
	if !workspace.ReadGitLayout(site.co.Root).Worktree() || !samePath(site.place.Local.Main, site.place.Local.Root) {
		return nil
	}
	return &engine.Error{Code: "main-not-verified", Exit: engine.ExitState, Who: "person",
		What: "this is a worktree whose main checkout is not verified on this machine, and the stops are the main checkout's notes",
		Next: "run bonsai stop from the main checkout, or verify it: bonsai status names the step"}
}

// clearLine is the command that lifts a target's stop.
func clearLine(kind, target string) string {
	if kind == stops.Agent {
		return "bonsai stop --clear --agent " + target
	}
	return "bonsai stop --clear " + target
}

// stopTaskThere refuses a task id no task file has: a mistyped id would stop no one and say it did. A task folder that
// cannot be read refuses nothing: a stop does not wait on it.
func stopTaskThere(site *asksSite, main, id string) *engine.Error {
	cfg := site.cfg
	if !samePath(main, site.co.Root) {
		if m, err := workspace.LoadConfigFull(main); err == nil {
			cfg = m
		}
	}
	folder := strings.TrimSuffix(cfg.Full.Documents.Task, "/")
	entries, err := workspace.ReadTaskFiles(main, folder)
	if err != nil {
		return nil
	}
	for _, en := range entries {
		if en.ID == id {
			return nil
		}
	}
	return &engine.Error{Code: "task-not-found", Exit: engine.ExitState,
		What: "no task file in " + engine.ASCII(folder) + " has the id " + id + "; nothing was stopped",
		Next: "find its id: bonsai status, or the task folder " + engine.ASCII(folder)}
}

func (c *call) stopClear(site *asksSite, main, kind, target string) int {
	n, _ := stops.Read(main, kind, target) // one that does not read is lifted too
	was, err := stops.Clear(main, kind, target)
	if err != nil {
		return c.stopFail(site, &engine.Error{Code: "write-failed", Exit: exitRuntime,
			What: stops.Path(kind, target) + " cannot be removed: " + engine.ASCII(stops.FaultWords(err)) + "; the stop still holds",
			Next: "remove it by hand in the main checkout, or check the folder's permissions, then run the command again"})
	}
	if !was {
		if c.json {
			return c.printDoc(stopDoc(c, site.ref, "not-stopped", nil, nil), exitOK)
		}
		return c.print("bonsai stop: the " + kind + " " + target + " was not stopped\n")
	}
	if n == nil {
		n = &stops.Note{Kind: kind, Target: target, Fault: fmt.Errorf("it did not read")}
	}
	c.haltRecord(site, *n, "clear", time.Now())
	if c.json {
		return c.printDoc(stopDoc(c, site.ref, "cleared", []stops.Note{*n}, nil), exitOK)
	}
	return c.print("bonsai stop: the stop of the " + kind + " " + target + " is lifted: its agents may go on,\n" +
		"  within their budgets (the time they were stopped counts)\n")
}

func (c *call) stopList() int {
	site, e := askSite()
	if e != nil {
		return c.refuse(e)
	}
	if e := stopMain(site); e != nil {
		return c.stopFail(site, e)
	}
	notes, err := stops.List(site.place.Local.Main)
	if err != nil {
		return c.stopFail(site, &engine.Error{Code: "read-failed", Exit: exitRuntime,
			What: stops.Dir + " cannot be read: " + engine.ASCII(stops.FaultWords(err)) + "; until it does, every session that names a task, and every agent, is held as stopped",
			Next: "a person checks the main checkout's " + stops.Dir, Who: "person"})
	}
	if c.json {
		return c.printDoc(stopDoc(c, site.ref, "listed", notes, nil), exitOK)
	}
	if len(notes) == 0 {
		return c.print("bonsai stop: nothing is stopped\n")
	}
	out := "bonsai stop: stopped now\n"
	for _, n := range notes {
		said := engine.ASCII(n.At)
		switch {
		case n.Fault != nil:
			said = "its note does not read (" + engine.ASCII(stops.FaultWords(n.Fault)) + "): held as stopped"
		case n.Why != "":
			said += "  " + engine.ASCII(n.Why)
		}
		out += fmt.Sprintf("  %-5s %s  %s\n", n.Kind, n.Target, said)
	}
	return c.print(out)
}

// stopFail refuses once bonsai.yaml was read, the workspace in its document.
func (c *call) stopFail(site *asksSite, e *engine.Error) int {
	if !c.json {
		return c.fail(e)
	}
	noted(c.word, e)
	return c.printDoc(stopDoc(c, site.ref, "refused", nil, e), e.Exit)
}

// haltRecord appends the halt record (format.LogEvents) of a stop set or lifted; one that cannot be written is said,
// and changes nothing of the stop.
func (c *call) haltRecord(site *asksSite, n stops.Note, sub string, at time.Time) {
	session, agent := os.Getenv(asks.SessionEnv), ""
	if session != "" {
		if _, err := record.LogFileName(session, at); err != nil {
			session = ""
		} else {
			agent = "claude-code"
		}
	}
	l := record.New("halt", record.Common{Workspace: site.cfg.ID, Local: site.place.Local, Session: session, Agent: agent,
		Getenv: os.Getenv, Redact: redact.Text, At: at})
	l.Target, l.Kind, l.Text = strp(n.Target), strp(sub), strp(n.Kind+", by person")
	if n.Why != "" {
		l.Reason = strp(redact.Text(n.Why))
	}
	if _, err := record.WriteLog(site.place.Local.Main, l); err != nil && !c.json {
		_, _ = fmt.Fprintln(c.stderr, "bonsai stop: done, but its log record could not be written: bonsai check names the log's folder")
	}
}
