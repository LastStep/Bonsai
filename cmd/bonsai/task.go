package main

// bonsai task (Bonsai 1.2.0, plan P-T-6039 stage 3; contract sections 6, 10.1, 10.2 and 10.6): move a task, or change
// its lane, in every project, with or without the studio, as bonsai bug is for bugs. A thin command over
// internal/taskmove, which holds every rule; with --json it prints bonsai.taskmove/1 (format.TaskMoveDoc).
//
// Preview first: without --yes it prints the move (whose it is, what it needs, each field before and after) and its
// fingerprint, writes nothing, and exits 4 with no terminal to ask at (at a person's terminal it asks y/N); --yes
// writes, and --expect refuses a move whose fingerprint differs from the preview's (plan-changed). Every write lands in
// the main checkout's task file, wherever it runs, under the lock .bonsai/local/task.lock, and appends one task record
// to the log. It never commits.
//
// Who may write (taskmove.Authority): a person's move (to approved or cut, out of cut, done in a close: person lane, a lane
// change to a lane as loose or looser) is refused in an agent's session (an agent marker set, format.AgentMarkers), but for
// the preview and its fingerprint (exit 4, a person's step), which a person, or the studio's bridge on a person's
// request (--request), applies outside an agent's session; and but for a chat move, the person's words in the session
// they talk to (--via chat --words), which the command refuses in a session started for a task (chat-in-task) and the
// guard refuses from a subagent's call (internal/guard, a tripwire, not a wall: contract section 10.6).

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/LastStep/Bonsai/internal/asks"
	"github.com/LastStep/Bonsai/internal/bugs"
	"github.com/LastStep/Bonsai/internal/engine"
	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/taskmove"
	"github.com/LastStep/Bonsai/internal/workspace"
)

func init() { register(taskWord) }

var taskWord = &Word{
	Name:    "task",
	Order:   21,
	Title:   "move a task, or change its lane, by the move rules (contract sections 6 and 10.2).",
	Summary: "move a task to another status, or another lane, previewed first",
	Args:    "<action>",
	About: `bonsai task move and bonsai task lane are the one way a task's status and lane change, in every project: the guard
refuses a hand edit of either line. Each prints its preview (the move, whose it is, what it needs, each field before
and after, its fingerprint) and writes with --yes, the main checkout's file wherever it runs, logged with who made it.
bonsai status --json lists every move a task may make (moves).
`,
	Exits:    taskExits,
	Examples: []string{"bonsai task move T-0901 running --yes", "bonsai task move T-0901 blocked --why \"The schema change waits on the director\" --yes", "bonsai task lane T-0901 full --yes"},
	Subs:     []*Word{taskMoveWord, taskLaneWord},
}

var taskExits = []Exit{
	{Code: 0, Means: "written (the task, its file and each change are printed)"},
	{Code: 2, Means: "bad input: a flag or value wrong or missing (to blocked with no --why: why-needed), a bonsai.yaml Bonsai\ndoes not read. Nothing was written"},
	{Code: 3, Means: "the task folder, the file or the lock could not be read or written, or another bonsai task held the lock\n(task-busy). Nothing was written"},
	{Code: 4, Means: "the preview with no --yes (needs-yes), or a person's move in an agent's session (person-only), each with\nits fingerprint; not in a git checkout or not linked; no task with that id (task-not-found) or one that does\nnot read (task-unreadable); a move the rules never make (transition); no approval first (approve-first); a cut,\nor a step back to todo or plan, not committed yet (commit-first); a --from the task no longer reads\n(stale-status); a fingerprint not --expect's (plan-changed); --via chat in a session started for a task\n(chat-in-task); a worktree whose main checkout is not verified (main-not-verified). Nothing was written"},
}

// taskFlags are the flags move and lane take.
func taskFlags(why string) []Flag {
	return []Flag{
		{Name: "--why", Value: "TEXT", Help: why},
		{Name: "--from", Value: "STATUS", Help: "write only if the task still reads this (else stale-status): what you read before deciding"},
		{Name: "--by", Value: "ADDRESS", Help: "who writes: your address (role@task, or a role), or person; default BONSAI_ROLE@BONSAI_TASK,\nelse person in a person's terminal (an agent's session must give it to write)"},
		{Name: "--via", Value: "chat", Help: "a person's move given in chat, in the session the person talks to (with --words; refused in a\nsession started for a task)"},
		{Name: "--words", Value: "TEXT", Help: "with --via chat: the person's words, as they said them (1 to 500 characters), logged with the move"},
		{Name: "--request", Value: "ID", Help: "the studio's request id a person's move is applied for (the bridge, outside every agent's session)"},
		{Name: "--yes", Help: "write it (else the preview only)"},
		{Name: "--expect", Value: "FP", Help: "write only when the move's fingerprint is FP, the one a preview printed (else plan-changed)"},
		{Name: "--json", Help: "print the bonsai.taskmove/1 document (for programs) instead of plain text; never asks"},
	}
}

const taskNotes = `Who may write: an agent's move anyone. A person's move (to approved or cut, out of cut, to done in a close: person
lane or a lane no pack defines, a lane change to a lane as loose or looser) is refused in an agent's session
(person-only): there the command prints the preview and its fingerprint (exit 4), and a person applies it in a
terminal of their own (or the studio's bridge on their request, with --request), with --yes --expect <fingerprint>.
In the session the person talks to, a move they gave in chat is written with --via chat --words "<their words>", logged
with their words; it is refused in a session started for a task (BONSAI_TASK or BONSAI_ROLE set), and the guard
refuses it from a subagent.
Every write lands in the main checkout's task file, wherever the command runs, under the lock .bonsai/local/task.lock,
changes only the move's lines (the status or lane, the stamp, blocked_by) and appends one task record to the log. It
never commits: commit the file after.
`

var taskMoveWord = &Word{
	Name:    "task move",
	Title:   "move a task to another status, by the move rules",
	Summary: "move a task to another status (previewed; --yes writes)",
	Args:    "<id> <status> [flags]",
	About: `It moves the task id to status, if the move rules allow it from where the task stands in its lane (bonsai status
--json, moves): never out of done; out of cut only to todo or plan (a person's move, which empties finished); to
blocked with --why, which fills blocked_by (leaving blocked empties it); to running, verify or done in an
approve_first lane only once the task read approved since it last read todo, plan or cut (git history, each move a
commit). Commit a cut before the task comes back, and a step back to todo or plan before the next move: until then
that move is refused (commit-first). It stamps started on a move into running or verify (only when empty) and
finished on one into done or cut, the UTC day.
`,
	Flags:    taskFlags("why, one sentence: fills blocked_by on a move to blocked (needed there), and is logged"),
	Notes:    taskNotes,
	Exits:    taskExits,
	Examples: []string{"bonsai task move T-0901 running --from approved --yes", "bonsai task move T-0901 done --json", "bonsai task move T-0901 approved --via chat --words \"approve it\" --yes"},
	Refused:  taskRefused,
	Run:      func(c *call) int { return runTask(c, taskmove.SubMove) },
}

var taskLaneWord = &Word{
	Name:    "task lane",
	Title:   "change a task's lane, by the move rules",
	Summary: "change a task's lane (previewed; --yes writes)",
	Args:    "<id> <lane|none> [flags]",
	About: `It changes the task id's lane to lane, one the packs in force define, or none (no lane: no lane rules). A change to a
stricter lane is an agent's; to one as loose or looser, a person's (a lane's strictness: approve_first and a
person's close each count one; no lane is the loosest). Only an open task's lane changes. To make a running task's
lane stricter, move it back to plan first: its approval is then judged as the new lane asks.
`,
	Flags:    taskFlags("why, one sentence: logged with the change"),
	Notes:    taskNotes,
	Exits:    taskExits,
	Examples: []string{"bonsai task lane T-0901 full --yes", "bonsai task lane T-0901 none --json"},
	Refused:  taskRefused,
	Run:      func(c *call) int { return runTask(c, taskmove.SubLane) },
}

// taskSub is the subcommand a task word is: "move" for task move.
func taskSub(w *Word) string { return strings.TrimPrefix(w.Name, "task ") }

// taskRefused is bonsai.taskmove/1 for a refusal before bonsai.yaml was read: the workspace null.
func taskRefused(c *call, e *engine.Error) encoder {
	doc := &format.TaskMoveDoc{Result: "refused", Changes: []format.TaskMoveChange{}, Error: e.Object()}
	if sub := taskSub(c.word); sub != c.word.Name {
		doc.Command = &sub
	}
	return doc
}

// taskSite is where bonsai task reads and writes: the main checkout's task folder and the lanes in force.
type taskSite struct {
	site  *asksSite
	place taskmove.Place
}

// taskPlace finds the checkout, its main checkout (a worktree's must be verified: its copy is never written), the task
// folder main's bonsai.yaml names and the lanes main's lock defines.
func taskPlace() (*taskSite, *engine.Error) {
	site, e := askSite()
	if e != nil {
		return nil, e
	}
	local := site.place.Local
	if workspace.ReadGitLayout(site.co.Root).Worktree() && samePath(local.Main, local.Root) {
		return nil, &engine.Error{Code: "main-not-verified", Exit: engine.ExitState, Who: "person",
			What: "this is a worktree whose main checkout is not verified on this machine, and bonsai task writes only the main checkout's task files",
			Next: "run bonsai task from the main checkout, or have a person verify it: bonsai status names the step"}
	}
	cfg := site.cfg
	if !samePath(local.Main, site.co.Root) {
		if m, err := workspace.LoadConfigFull(local.Main); err == nil {
			cfg = m
		}
	}
	lock, err := workspace.LoadLock(local.Main)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, lockError(err)
	}
	lanes, err := workspace.Lanes(lock)
	if err != nil {
		return nil, lockError(err)
	}
	return &taskSite{site: site, place: taskmove.Place{Main: local.Main, Folder: strings.TrimSuffix(cfg.Full.Documents.Task, "/"),
		Workspace: site.cfg.ID, Lanes: lanes, Local: local, Session: os.Getenv(asks.SessionEnv), Getenv: os.Getenv, Now: bugClock}}, nil
}

// taskError is an internal/taskmove refusal as the command's.
func taskError(e *taskmove.Error) *engine.Error {
	return &engine.Error{Code: e.Code, Exit: e.Exit, What: e.What, Next: e.Next, Who: e.Who}
}

func runTask(c *call, sub string) int {
	if len(c.rest) != 2 {
		what := "task move takes a task id and the status to move it to"
		if sub == taskmove.SubLane {
			what = "task lane takes a task id and the lane to put it in (none for no lane)"
		}
		return c.refuse(c.flagError("%s", what))
	}
	marker, agent := agentSession()
	actor := taskmove.Actor{Marker: marker, Agent: agent, Task: os.Getenv(workspace.TaskEnv), Role: os.Getenv("BONSAI_ROLE"),
		Via: c.value("--via"), Words: c.value("--words"), Request: c.value("--request"), Yes: c.has("--yes")}
	if e := taskmove.CheckFlags(actor, c.has("--via")); e != nil {
		return c.refuse(taskError(e))
	}
	req := taskmove.Request{Sub: sub, ID: c.rest[0], To: c.rest[1], Why: c.bugFlag("--why")}
	if sub == taskmove.SubLane && req.To == "none" {
		req.To = workspace.NoLane
	}
	if c.has("--from") {
		from := c.value("--from")
		if sub == taskmove.SubLane && from == "none" {
			from = workspace.NoLane
		}
		req.From = &from
	}
	s, e := taskPlace()
	if e != nil {
		return c.fail(e)
	}
	via := taskmove.ViaOf(actor)
	// Who writes: a chat move is the person's; else --by or the environment (bonsai bug's rule), told only when it
	// writes: a preview in an agent's session with no address shows none.
	writer, whoErr := "person", (*bugs.Error)(nil)
	if via != taskmove.ViaChat {
		does := "moves the task"
		if sub == taskmove.SubLane {
			does = "changes the task's lane"
		}
		writer, whoErr = bugs.By(c.value("--by"), does, os.Getenv)
	} else if b := c.value("--by"); b != "" && b != "person" {
		return c.refuse(c.flagError("--by %s with --via chat: a chat move is the person's (leave --by out)", engine.ASCII(b)))
	}
	pl, te := taskmove.Prepare(s.place, req)
	if te != nil {
		return c.taskOut(s, sub, pl, "refused", writer, whoErr == nil, via, actor.Request, taskError(te))
	}
	// line is the command that writes this move: --why kept (it is written into blocked_by and the log), and an agent's
	// --by kept for an agent's move, which the same caller runs again; a person's move is theirs to run.
	line := "bonsai task " + sub + " " + engine.ShellArg(req.ID) + " " + engine.ShellArg(c.rest[1])
	if req.Why != nil {
		line += " --why " + engine.ShellArg(*req.Why)
	}
	if b := c.value("--by"); b != "" && pl.Move.By == workspace.ByAgent {
		line += " --by " + engine.ShellArg(b)
	}
	line += " --yes --expect " + pl.Fingerprint
	// who takes the next step of a preview or a changed fingerprint: the caller for an agent's move, else a person.
	nextWho := "person"
	if pl.Move.By == workspace.ByAgent {
		nextWho = "agent"
	}
	if ae := taskmove.Authority(*pl.Move, actor, req.ID, line); ae != nil {
		result := "refused"
		if !actor.Yes {
			result = "preview"
		}
		return c.taskOut(s, sub, pl, result, writer, whoErr == nil, via, actor.Request, taskError(ae))
	}
	if !actor.Yes {
		if c.json || !interactive() {
			next := "to write it, run: " + line
			return c.taskOut(s, sub, pl, "preview", writer, whoErr == nil, via, actor.Request,
				&engine.Error{Code: "needs-yes", Exit: engine.ExitState, Who: nextWho, What: "no --yes, and no terminal to ask at: nothing was written", Next: next})
		}
		if write(c.stdout, moveText(pl, "the preview", writer, whoErr == nil, via, actor.Request)+"Write this move? [y/N] ") != exitOK {
			return exitRuntime
		}
		if !yesAnswer() {
			return c.print("bonsai task " + sub + ": nothing written\n")
		}
	}
	if whoErr != nil {
		return c.taskOut(s, sub, pl, "refused", "", false, via, actor.Request, bugError(whoErr))
	}
	authorize := func(m workspace.Move) *taskmove.Error { return taskmove.Authority(m, actor, req.ID, line) }
	w, te := taskmove.Apply(s.place, req, authorize, c.value("--expect"), writer, via, actor.Words, actor.Request)
	if te != nil {
		if w != nil && w.Plan != nil {
			pl = w.Plan
		}
		return c.taskOut(s, sub, pl, "refused", writer, true, via, actor.Request, taskError(te))
	}
	if !w.Logged && !c.json {
		_, _ = fmt.Fprintf(c.stderr, "bonsai %s: the task was written, but its log record could not be: bonsai check names the log's folder\n", c.word.Name)
	}
	return c.taskOut(s, sub, w.Plan, "written", writer, true, via, actor.Request, nil)
}

// taskOut prints a move: --json's document, else lines for a person (a refusal's on standard error after the
// preview). pl may be nil (refused before the task was read).
func (c *call) taskOut(s *taskSite, sub string, pl *taskmove.Plan, result, writer string, known bool, via, request string, e *engine.Error) int {
	exit := exitOK
	if e != nil {
		exit = e.Exit
		noted(c.word, e)
	}
	if c.json {
		doc := &format.TaskMoveDoc{Workspace: s.site.ref, Command: &sub, Result: result, Changes: []format.TaskMoveChange{}, Via: &via}
		if known && writer != "" {
			doc.Writer = &writer
		}
		if request != "" {
			doc.Request = &request
		}
		if pl != nil {
			doc.Task, doc.Path = &pl.ID, &pl.Path
			if pl.Move != nil {
				m := statusMove(*pl.Move)
				doc.Move = &m
			}
			for _, ch := range pl.Changes {
				doc.Changes = append(doc.Changes, format.TaskMoveChange{Field: ch.Field, Before: asciiPtr(ch.Before), After: asciiPtr(ch.After)})
			}
			if pl.Fingerprint != "" {
				fp := pl.Fingerprint
				doc.Fingerprint = &fp
			}
		}
		if e != nil {
			doc.Error = e.Object()
		}
		return c.printDoc(doc, exit)
	}
	if pl != nil && pl.Move != nil {
		title := "the preview"
		if result == "written" {
			title = "written"
		}
		if code := c.print(moveText(pl, title, writer, known, via, request)); code != exitOK {
			return code
		}
	}
	if e != nil {
		return c.fail(e)
	}
	return exit
}

// taskText is a move for a person: the title, the task and its file, the move, each change, who and how, the
// fingerprint. ASCII only.
func moveText(pl *taskmove.Plan, title, writer string, known bool, via, request string) string {
	var b strings.Builder
	m := pl.Move
	fmt.Fprintf(&b, "bonsai task %s: %s\n", pl.Sub, title)
	fmt.Fprintf(&b, "  task         %s  %s\n", pl.ID, engine.ASCII(pl.Path))
	whose := "an agent's move"
	if m.By == workspace.ByPerson {
		whose = "a person's move"
	}
	lane := "no lane"
	if m.Lane != workspace.NoLane {
		lane = "lane " + m.Lane
	}
	needs := ""
	if len(m.Needs) > 0 {
		needs = "; needs " + strings.Join(m.Needs, ", ")
	}
	fmt.Fprintf(&b, "  move         %s %s to %s (%s), %s%s\n", m.Field, noneWord(m.From), noneWord(m.To), lane, whose, needs)
	for _, ch := range pl.Changes {
		// On one line each: a blocked_by written as a block scalar reads with line breaks.
		before, after := strings.Join(strings.Fields(derefText(ch.Before)), " "), strings.Join(strings.Fields(derefText(ch.After)), " ")
		fmt.Fprintf(&b, "  %-12s %s -> %s\n", ch.Field, engine.ASCII(noneWord(before)), engine.ASCII(noneWord(after)))
	}
	who := "unknown (an agent's session gives --by to write)"
	if known && writer != "" {
		who = engine.ASCII(writer)
	}
	fmt.Fprintf(&b, "  by           %s, via %s", who, via)
	if request != "" {
		fmt.Fprintf(&b, ", request %s", engine.ASCII(request))
	}
	b.WriteString("\n")
	if pl.Fingerprint != "" {
		fmt.Fprintf(&b, "  fingerprint  %s\n", pl.Fingerprint)
	}
	return b.String()
}

// statusMove is a move rule as status --json's moves holds it.
func statusMove(m workspace.Move) format.StatusMove {
	opt := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	return format.StatusMove{Kind: m.Kind, Field: m.Field, Lane: opt(m.Lane), From: opt(m.From), To: opt(m.To), By: m.By,
		Needs: append([]string{}, m.Needs...), Effects: append([]string{}, m.Effects...)}
}

func asciiPtr(s *string) *string {
	if s == nil {
		return nil
	}
	v := engine.ASCII(*s)
	return &v
}

func noneWord(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

func derefText(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
