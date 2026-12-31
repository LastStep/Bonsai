// Package taskmove is bonsai task move's and bonsai task lane's work (Bonsai 1.2.0, plan P-T-6039 stage 3; contract
// §6, §10.1, §10.2, §10.6): one move of one task, previewed, then written. cmd/bonsai/task.go is the thin command over
// it, as cmd/bonsai/bug.go is over internal/bugs.
//
// The rules are the move table's (internal/workspace's TaskMove and LaneChange, their one home, which bonsai status
// --json prints as moves): a move the table does not allow is refused (transition); one that needs why (to blocked)
// is refused without it (why-needed); one that needs approved-first (to running, verify or done in an approve_first
// lane, or a lane no pack defines) is refused unless the task read approved since it last read todo, plan or cut, judged
// on git history as bonsai check judges it (engine.TaskStatusHistory and ApprovedFirst) with the file as it stands as
// the newest status (approve-first). That history holds commits only, so a move out of cut, or on from todo or plan, is
// refused until the cut, or the step back, is committed (commit-first). --from refuses a task that no longer reads what
// the caller read (stale-status).
// Whose the move is decides who may write it (Authority): an agent's move anyone; a person's move only outside an
// agent's session, or as a chat move (the person's words, --via chat --words) in the session the person talks to.
//
// What it writes: the main checkout's task file only, wherever the command runs (Place.Main), under the lock
// .bonsai/local/task.lock (format.GeneratedKinds' task-lock), through a staged file and a rename retried while Windows
// reports it busy. Only the frontmatter lines of the move's effects change (the status or lane line, the stamp the
// kind sets for the new status, blocked_by), each written as format 1 reads it back, with no comment; every other
// byte of the file stays as it was. The edited file must read under its format with every other field as before, or
// nothing is written. The command never commits (as bonsai bug): the studio's doors and the orchestrator commit.
//
// The fingerprint covers the workspace, the subcommand, the task, its file, the move and the file's bytes before and
// after (line endings read as LF), never who writes or how the move came: a move an agent prepared in its session is
// applied, unchanged, by a person or the studio's bridge with --yes --expect <fingerprint> (contract §10.6).
//
// Every write appends one task record to the log (contract §8.2's open list, set 15): target the task's id, kind the
// subcommand, reason the move (from to to, with why and a chat move's words), text who wrote it and the request, source
// how it came (terminal, chat, desk).
package taskmove

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/LastStep/Bonsai/internal/engine"
	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/reader"
	"github.com/LastStep/Bonsai/internal/record"
	"github.com/LastStep/Bonsai/internal/redact"
	"github.com/LastStep/Bonsai/internal/schema"
	"github.com/LastStep/Bonsai/internal/workspace"
)

// LockFile is the task lock, relative to the main checkout (format.GeneratedKinds' task-lock).
const LockFile = workspace.LocalDir + "/task.lock"

// StaleLock is the age past which a lock file is taken over, and LockWait how long a writer waits for a live one.
var (
	StaleLock = time.Minute
	LockWait  = 5 * time.Second
)

// The subcommands.
const (
	SubMove = "move"
	SubLane = "lane"
)

// How a move came (the log record's source, bonsai.taskmove/1's via): typed or run with no other marker; a person's
// words in the session they talk to; applied for a person's request on the studio's Desk.
const (
	ViaTerminal = "terminal"
	ViaChat     = "chat"
	ViaDesk     = "desk"
)

// MaxWords is the most characters a chat move's words may hold, and MaxWhy a why's.
const (
	MaxWords = 500
	MaxWhy   = 500
)

// requestPattern is the form of a studio request id: one word of at most 100 characters.
var requestPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,99}$`)

// Place is where the task files live and who writes.
type Place struct {
	Main      string                                       // the main checkout's top folder, absolute: every write lands here
	Folder    string                                       // the task folder, project-relative, forward slashes (documents.task)
	Workspace string                                       // the workspace id, for the log record and the fingerprint
	Lanes     []workspace.LaneDef                          // the lanes in force (workspace.Lanes of the main checkout's lock)
	Local     workspace.Local                              // where the writer runs: the record's checkout and branch
	Session   string                                       // CLAUDE_CODE_SESSION_ID, "" for none: the record's file and session
	Getenv    func(string) string                          // the record's task and role; nil reads the process's environment
	Now       func() time.Time                             // the day a stamp writes; nil is the clock
	History   func(path string) ([]string, string, string) // a task file's committed statuses, oldest first; nil reads git
}

func (p Place) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// Error is a refusal or failure: its error word (format.ErrorWords), the exit code, what went wrong and the next step.
type Error struct {
	Code string
	Exit int // 2 bad input, 3 runtime, 4 wrong state
	What string
	Next string
	Who  string // "person" for a person's step; "" is the agent's
}

func (e *Error) Error() string { return e.What }

func refuse(code string, exit int, next, what string, args ...any) *Error {
	return &Error{Code: code, Exit: exit, What: fmt.Sprintf(what, args...), Next: next}
}

// Request is one move as the command gives it.
type Request struct {
	Sub  string  // SubMove or SubLane
	ID   string  // the task's id
	To   string  // the status moved to, or the lane (workspace.NoLane for none)
	From *string // --from: the status (or lane, NoLane for none) the caller read; nil for none
	Why  *string // --why; nil for none
}

// Change is one field a move changes in the task file: its value before and after (nil for none).
type Change struct {
	Field         string
	Before, After *string
}

// Plan is a move as previewed: the task, its file, the rule, each change, the file's bytes before and after, and the
// fingerprint. A refusal after the task was read gives the plan so far with its error.
type Plan struct {
	Sub         string
	ID          string
	Path        string // project-relative, forward slashes: the main checkout's file
	Lane        string // the task's lane (workspace.NoLane for none)
	Status      string // its status
	Move        *workspace.Move
	Changes     []Change
	Fingerprint string
	Why         string // the why as written (one line), "" for none
	old, new    []byte
}

// Prepare writes nothing: a preview and a write refuse alike.
func Prepare(p Place, r Request) (*Plan, *Error) {
	if r.Sub != SubMove && r.Sub != SubLane {
		return nil, refuse("bad-value", 2, "run bonsai task move or bonsai task lane", "no subcommand %s", strconv.QuoteToASCII(r.Sub))
	}
	if r.Why != nil && len([]rune(oneLine(*r.Why))) > MaxWhy {
		return nil, refuse("bad-value", 2, fmt.Sprintf("say why in at most %d characters, on one line", MaxWhy), "--why is longer than %d characters", MaxWhy)
	}
	path, raw, e := find(p, r.ID)
	if e != nil {
		return nil, e
	}
	t, err := workspace.ReadTask(raw)
	if err != nil {
		return nil, refuse("task-unreadable", 4, "run bonsai check, which names what is wrong in it, and fix the file's text first",
			"%s (%s) does not read as a task: %s", r.ID, path, oneLine(err.Error()))
	}
	pl := &Plan{Sub: r.Sub, ID: r.ID, Path: path, Status: t.Status, old: raw}
	if t.Lane != nil {
		pl.Lane = *t.Lane
	}
	if r.Why != nil {
		pl.Why = oneLine(*r.Why)
	}
	// stale-status: the caller read another status (or lane) than the file holds now.
	if r.From != nil {
		now := pl.Status
		if r.Sub == SubLane {
			now = pl.Lane
		}
		if *r.From != now {
			return pl, refuse("stale-status", 4, "read the task again (bonsai status, or its file) and decide again",
				"%s reads %s now, not %s as --from says: it moved since that was read", r.ID, show(now), show(*r.From))
		}
	}
	var m workspace.Move
	var ok bool
	if r.Sub == SubMove {
		m, ok = workspace.TaskMove(p.Lanes, pl.Lane, pl.Status, r.To)
		if !ok {
			return pl, refuse("transition", 4, "see the moves a task makes: bonsai status --json (moves); "+movesFrom(p.Lanes, pl.Lane, pl.Status),
				"%s reads %s, and a task does not move from %s to %s", r.ID, show(pl.Status), show(pl.Status), show(r.To))
		}
	} else {
		if r.To != workspace.NoLane && !laneInForce(p.Lanes, r.To) {
			return pl, refuse("bad-value", 2, "give a lane the packs in force define ("+laneNames(p.Lanes)+"), or none",
				"no pack in force defines the lane %s", strconv.QuoteToASCII(r.To))
		}
		m, ok = workspace.LaneChange(p.Lanes, pl.Status, pl.Lane, r.To)
		if !ok {
			what := "%s is in the lane %s already"
			if pl.Lane != r.To {
				what = "%s reads " + show(pl.Status) + ": a lane changes only while the task is open, and it is not (%s)"
			}
			return pl, refuse("transition", 4, "a done task's lane never changes, and a cut one's only once a person brings it back to todo or plan; "+
				"for one still open, name a lane it is not in", what, r.ID, show(pl.Lane))
		}
	}
	pl.Move = &m
	if slices.Contains(m.Needs, workspace.NeedWhy) && pl.Why == "" {
		return pl, refuse("why-needed", 2, "say why, in one sentence: --why <text> (it fills blocked_by)", "a move to blocked needs --why")
	}
	if r.Sub == SubMove {
		if e := commitFirst(p, pl, r.To); e != nil {
			return pl, e
		}
	}
	if slices.Contains(m.Needs, workspace.NeedApprovedFirst) && pl.Status != "approved" {
		hist := p.History
		if hist == nil {
			hist = func(path string) ([]string, string, string) { return engine.TaskStatusHistory(p.Main, p.Folder, path) }
		}
		seq, why, next := hist(path)
		if why != "" {
			return pl, &Error{Code: "approve-first", Exit: 4, Who: "person", Next: next,
				What: fmt.Sprintf("a move to %s in the lane %s needs the task approved first, and git history is not available to show it (%s)", r.To, show(pl.Lane), why)}
		}
		if len(seq) == 0 || seq[len(seq)-1] != pl.Status {
			seq = append(seq, pl.Status)
		}
		if ok, since := engine.ApprovedFirst(append(seq, r.To)); !ok {
			return pl, &Error{Code: "approve-first", Exit: 4, Who: "person",
				Next: "a person approves it: bonsai task move " + r.ID + " approved (from todo or plan), then commit the move, then move it on",
				What: fmt.Sprintf("%s is in the lane %s, whose approve_first needs it to read approved before %s, and it has not read approved %s (git history, each move a commit, and the file as it stands)",
					r.ID, show(pl.Lane), r.To, since)}
		}
	}
	if e := pl.build(p, t); e != nil {
		return pl, e
	}
	pl.Fingerprint = pl.fingerprint(p)
	return pl, nil
}

// commitFirst holds every lane, since a lane made stricter later is judged on the same history: approve-first and
// task-moved-out read commits only, and would miss a cut or a step back to todo or plan that never was one.
func commitFirst(p Place, pl *Plan, to string) *Error {
	back := func(s string) bool { return s == "todo" || s == "plan" }
	if pl.Status != "cut" && (!back(pl.Status) || back(to) || to == "cut") {
		return nil
	}
	head, ok := engine.TaskStatusAtHead(p.Main, pl.Path)
	// With no copy at HEAD, a task at todo or plan is a new one, with no step back to miss.
	if pl.Status == "cut" && head == "cut" || pl.Status != "cut" && (!ok || back(head)) {
		return nil
	}
	holds := "holds no copy of its file that reads as a task"
	if ok {
		holds = "reads " + show(head)
	}
	return refuse("commit-first", 4, "commit "+pl.Path+" on its own in the main checkout, then run the command again",
		"%s reads %s, and that move is not committed (the last commit %s): git history must show it before the task moves to %s; nothing was written",
		pl.ID, pl.Status, holds, show(to))
}

// build writes the move's effects into the file's bytes, in the move's order, and holds the result to its format.
func (pl *Plan) build(p Place, t *format.Task) *Error {
	today := p.now().UTC().Format("2006-01-02")
	var sets []lineSet
	for _, f := range pl.Move.Effects {
		var before, after *string
		switch f {
		case workspace.FieldStatus:
			before, after = str(t.Status), str(pl.Move.To)
		case workspace.FieldLane:
			before, after = t.Lane, orNil(pl.Move.To)
		case "started":
			before = t.Started
			after = before
			if blank(before) {
				after = str(today)
			}
		case "finished":
			before, after = t.Finished, str(today)
			if pl.Move.From == "cut" {
				after = nil
			}
		case "blocked_by":
			before = t.BlockedBy
			after = nil
			if pl.Move.To == "blocked" {
				after = str(pl.Why)
			}
		default:
			return refuse("unexpected", 3, "report it to Bonsai's maintainers", "the move table names an effect, %s, bonsai task does not write", f)
		}
		if sameText(before, after) {
			continue
		}
		pl.Changes = append(pl.Changes, Change{Field: f, Before: before, After: after})
		sets = append(sets, lineSet{key: f, value: after})
	}
	out, err := editFrontmatter(pl.old, sets)
	if err != nil {
		return refuse("task-unreadable", 4, "run bonsai check, which names what is wrong in it, and fix the file's text first",
			"%s (%s) cannot be edited line by line: %s", pl.ID, pl.Path, oneLine(err.Error()))
	}
	if e := holds(pl, t, out); e != nil {
		return e
	}
	pl.new = out
	return nil
}

// holds checks the edited file: it reads under its format, its changed fields read as the move writes them, and
// every other field reads as before.
func holds(pl *Plan, before *format.Task, out []byte) *Error {
	after, err := workspace.ReadTask(out)
	bad := func(why string) *Error {
		return refuse("task-unreadable", 4, "run bonsai check, which names what is wrong in it, and fix the file's text first",
			"%s (%s) would not read the same after the move (%s): nothing was written", pl.ID, pl.Path, why)
	}
	if err != nil {
		return bad(oneLine(err.Error()))
	}
	want := map[string]*string{}
	for _, c := range pl.Changes {
		want[c.Field] = c.After
	}
	got := map[string]*string{workspace.FieldStatus: str(after.Status), workspace.FieldLane: after.Lane, "started": after.Started,
		"finished": after.Finished, "blocked_by": after.BlockedBy}
	was := map[string]*string{workspace.FieldStatus: str(before.Status), workspace.FieldLane: before.Lane, "started": before.Started,
		"finished": before.Finished, "blocked_by": before.BlockedBy}
	for _, f := range []string{workspace.FieldStatus, workspace.FieldLane, "started", "finished", "blocked_by"} {
		w, changed := want[f]
		if !changed {
			w = was[f]
		}
		if !sameText(got[f], w) {
			return bad(f + " reads " + show(deref(got[f])) + ", not " + show(deref(w)))
		}
	}
	if a, b := rest(before), rest(after); a != b {
		return bad("another field changed")
	}
	return nil
}

// rest is a task's fields other than the move's effects, as text, to compare a file before and after.
func rest(t *format.Task) string {
	o := schema.Object{{Key: "id", Value: t.ID}, {Key: "title", Value: t.Title}, {Key: "done_when", Value: strs(t.DoneWhen)},
		{Key: "depends_on", Value: strs(t.DependsOn)}, {Key: "created", Value: ptrAny(t.Created)}, {Key: "labels", Value: t.Labels},
		{Key: "extra", Value: t.Extra}}
	if t.Format0 != nil {
		var f0 schema.Object
		if m, ok := reader.JSON(t.Format0).(schema.Object); ok {
			for _, kv := range m {
				switch kv.Key {
				case "status", "lane", "started", "finished", "blocked_by":
					continue
				}
				f0 = append(f0, kv)
			}
		}
		o = append(o, schema.Member{Key: "format0", Value: f0})
	}
	return schema.Show(o)
}

// fingerprint is the move's fingerprint (the package comment): 64 lower-case hex characters.
func (pl *Plan) fingerprint(p Place) string {
	field, from, to := "", "", ""
	if pl.Move != nil {
		field, from, to = pl.Move.Field, pl.Move.From, pl.Move.To
	}
	parts := []string{"bonsai.taskmove/1", p.Workspace, pl.Sub, pl.ID, pl.Path, field, from, to, lfHash(pl.old), lfHash(pl.new)}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

func lfHash(b []byte) string {
	sum := sha256.Sum256(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
	return hex.EncodeToString(sum[:])
}

// ---------------------------------------------------------------- who may write

// Actor is who runs the command, as its environment and flags say.
type Actor struct {
	Marker, Agent string // the agent marker set (format.AgentMarker) and its agent; "" for a person's terminal
	Task, Role    string // BONSAI_TASK and BONSAI_ROLE
	Via           string // "" or ViaChat (--via)
	Words         string // --words
	Request       string // --request
	Yes           bool   // --yes: a write
}

// CheckFlags refuses a chat or request form given wrong, whoever runs it: --via takes chat only, which needs --words
// (1 to MaxWords characters) and is refused in a session started for a task (chat-in-task); --words needs --via chat;
// --request is a studio request id and never a chat move's.
func CheckFlags(a Actor, viaGiven bool) *Error {
	if viaGiven && a.Via != ViaChat {
		return refuse("bad-value", 2, "give --via chat (with --words), or leave --via out", "--via %s: the only form is chat", strconv.QuoteToASCII(a.Via))
	}
	if a.Via == ViaChat {
		w := strings.TrimSpace(a.Words)
		switch {
		case w == "":
			return refuse("missing-value", 2, "give the person's words as they said them: --words \"<their words>\"", "--via chat needs the person's words (--words)")
		case len([]rune(w)) > MaxWords:
			return refuse("bad-value", 2, fmt.Sprintf("give their words in at most %d characters", MaxWords), "--words is longer than %d characters", MaxWords)
		case a.Request != "":
			return refuse("bad-flag", 2, "give --via chat for a person's words in chat, or --request for a request on the Desk, not both", "--via chat and --request together")
		case a.Task != "" || a.Role != "":
			named := "BONSAI_TASK"
			if a.Task == "" {
				named = "BONSAI_ROLE"
			}
			return &Error{Code: "chat-in-task", Exit: 4, Who: "person",
				What: "--via chat in a session started for a task (" + named + " is set): a chat move is the person's words in the session they talk to, never a named session's; nothing was written",
				Next: "tell the person: they make the move in the session they talk to, or in a terminal of their own"}
		}
	} else if a.Words != "" {
		return refuse("bad-flag", 2, "give --words with --via chat only", "--words without --via chat")
	}
	if a.Request != "" && !requestPattern.MatchString(a.Request) {
		return refuse("bad-value", 2, "give --request the studio's request id: letters, digits, '.', '_', ':' or '-', at most 100", "--request %s is not a request id", strconv.QuoteToASCII(a.Request))
	}
	return nil
}

// ViaOf is how a move came: chat with --via chat, desk with --request, else terminal.
func ViaOf(a Actor) string {
	switch {
	case a.Via == ViaChat:
		return ViaChat
	case a.Request != "":
		return ViaDesk
	}
	return ViaTerminal
}

// Authority refuses a person's move an agent's session may not write (person-only), or gives nil: an agent's move
// anyone may write; a person's move is written outside an agent's session, or in one as a chat move (CheckFlags has
// refused one in a named session); --request with --yes in an agent's session is refused whatever the move, since a
// request is the studio's bridge's, applied outside every agent's session. Without --yes a person's move gives the
// refusal too, and the command prints the preview with it (exit 4, a person's step). line is the command for the
// person, its fingerprint in it.
func Authority(m workspace.Move, a Actor, id, line string) *Error {
	if a.Marker == "" {
		return nil
	}
	if a.Request != "" && a.Yes {
		return &Error{Code: "person-only", Exit: 4, Who: "person",
			What: "--request in an agent's session (" + a.Marker + " is set): a request is applied by the studio's bridge, outside every agent's session; nothing was written",
			Next: "the studio's bridge applies it on the person's verified request: " + line}
	}
	if m.By != workspace.ByPerson || a.Via == ViaChat {
		return nil
	}
	what := fmt.Sprintf("moving %s from %s to %s", id, show(m.From), show(m.To))
	if m.Field == workspace.FieldLane {
		what = fmt.Sprintf("moving %s's lane from %s to %s", id, show(m.From), show(m.To))
	} else if m.Lane != workspace.NoLane {
		what += " in the lane " + m.Lane
	}
	done := "nothing was written"
	if !a.Yes {
		done = "the preview and its fingerprint are printed, and nothing was written"
	}
	return &Error{Code: "person-only", Exit: 4, Who: "person",
		What: what + " is a person's move, and this is an agent's session (" + a.Marker + " is set): " + done,
		Next: "a person applies it outside an agent's session (their terminal, or the studio's bridge on their request): " + line +
			"; or, in the session they talk to, with their words: --via chat --words \"<their words>\""}
}

// ---------------------------------------------------------------- the write

// Written is what a write did: the plan as written and whether its log record was written.
type Written struct {
	Plan   *Plan
	Logged bool
}

// Apply prepares the move again under the lock, judges who may make it again with authorize (nil: no one is judged;
// the command passes Authority), refuses a fingerprint that is not expect's (plan-changed; "" checks none), writes
// the file and appends its log record. by is who writes; via how it came; words a chat move's; request
// the studio's request id.
func Apply(p Place, r Request, authorize func(workspace.Move) *Error, expect, by, via, words, request string) (*Written, *Error) {
	release, e := lock(p)
	if e != nil {
		return nil, e
	}
	defer release()
	pl, e := Prepare(p, r)
	if e != nil {
		return &Written{Plan: pl}, e
	}
	// Who may make it is judged again on the move prepared under the lock: the file may have changed since the caller
	// judged it (an agent's lane change become a person's), and --expect is not required of every write.
	if authorize != nil {
		if e := authorize(*pl.Move); e != nil {
			return &Written{Plan: pl}, e
		}
	}
	if expect != "" && expect != pl.Fingerprint {
		who := "person" // a person's move is a person's to look at again; an agent's, its caller's
		if pl.Move != nil && pl.Move.By == workspace.ByAgent {
			who = "agent"
		}
		return &Written{Plan: pl}, &Error{Code: "plan-changed", Exit: 4, Who: who,
			What: "the move's fingerprint is " + pl.Fingerprint + ", not --expect's: the task file or the move differs from the preview read, so nothing was written",
			Next: "read the preview again (the same command with --json and no --yes), then run it with --expect and the fingerprint it prints"}
	}
	abs := filepath.Join(p.Main, filepath.FromSlash(pl.Path))
	if err := workspace.WriteFileAtomic(abs, pl.new); err != nil {
		return &Written{Plan: pl}, refuse("write-failed", 3, "check that the task folder can be written, then run the command again",
			"%s cannot be written: %s", pl.Path, oneLine(err.Error()))
	}
	return &Written{Plan: pl, Logged: logRecord(p, pl, by, via, words, request) == nil}, nil
}

// logRecord appends the task record (the package comment), in the session's file or the day's.
func logRecord(p Place, pl *Plan, by, via, words, request string) error {
	at := p.now()
	session, agent := p.Session, ""
	if session != "" {
		if _, err := record.LogFileName(session, at); err != nil {
			session = ""
		} else {
			agent = "claude-code"
		}
	}
	l := record.New("task", record.Common{Workspace: p.Workspace, Local: p.Local, Session: session, Agent: agent,
		Getenv: p.Getenv, Redact: redact.Text, At: at})
	reason := show(pl.Move.From) + " to " + show(pl.Move.To)
	if pl.Why != "" {
		reason += "; why: " + pl.Why
	}
	if w := oneLine(words); w != "" {
		reason += "; words: " + w
	}
	text := "by " + by
	if request != "" {
		text += "; request " + request
	}
	id, sub, src := pl.ID, pl.Sub, via
	reason, text = redact.Text(reason), redact.Text(text)
	l.Target, l.Kind, l.Reason, l.Text, l.Source = &id, &sub, &reason, &text, &src
	_, err := record.WriteLog(p.Main, l)
	return err
}

// ---------------------------------------------------------------- the task file

// find gives the task file of an id in the main checkout's task folder and its bytes: task-not-found for none, or
// for an id two files share.
func find(p Place, id string) (string, []byte, *Error) {
	if !regexp.MustCompile(workspace.TaskIDPattern).MatchString(id) {
		return "", nil, refuse("bad-value", 2, "give a task id, T- and 4 to 6 digits (T-0901)", "%s is not a task id", strconv.QuoteToASCII(id))
	}
	entries, err := workspace.ReadTaskFiles(p.Main, p.Folder)
	if err != nil {
		return "", nil, refuse("read-failed", 3, "check that the task folder "+p.Folder+" can be read, then run the command again",
			"the task folder %s cannot be read: %s", p.Folder, oneLine(err.Error()))
	}
	var hits []string
	for _, en := range entries {
		if en.ID == id {
			hits = append(hits, en.Path)
		}
	}
	switch len(hits) {
	case 0:
		return "", nil, refuse("task-not-found", 4, "find its id: bonsai status, or the task folder "+p.Folder,
			"no task file in %s has the id %s", p.Folder, id)
	case 1:
	default:
		return "", nil, refuse("task-not-found", 4, "run bonsai check, which names the files that share an id, and give all but one another id",
			"%d task files answer to %s (%s), so bonsai task cannot tell which one is meant", len(hits), id, strings.Join(hits, ", "))
	}
	raw, err := os.ReadFile(filepath.Join(p.Main, filepath.FromSlash(hits[0])))
	if err != nil {
		return "", nil, refuse("read-failed", 3, "check that "+hits[0]+" can be read, then run the command again",
			"%s cannot be read: %s", hits[0], oneLine(err.Error()))
	}
	return hits[0], raw, nil
}

// lineSet is one frontmatter line to write: its key and value (nil writes null).
type lineSet struct {
	key   string
	value *string
}

// editFrontmatter writes each key's line of the frontmatter (the lines between the first two --- lines): a top-level
// line key: is given the new value, with no comment and its own line ending, in place of the whole old value, the
// lines it runs on over among them (valueEnd); a key with no line is added before the closing ---. Every other byte
// stays as it was.
func editFrontmatter(raw []byte, sets []lineSet) ([]byte, error) {
	lines := bytes.SplitAfter(raw, []byte("\n"))
	if len(lines) == 0 || strings.TrimRight(strings.TrimPrefix(bare(lines[0]), "\ufeff"), " ") != "---" {
		return nil, errors.New("it does not start with a --- line")
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(bare(lines[i]), " ") == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return nil, errors.New("its frontmatter has no closing --- line")
	}
	eol := "\n"
	if bytes.HasSuffix(lines[0], []byte("\r\n")) {
		eol = "\r\n"
	}
	for _, s := range sets {
		var v any
		if s.value != nil {
			v = *s.value
		}
		val, err := format.YAMLScalar(v)
		if err != nil {
			return nil, err
		}
		at := -1
		for i := 1; i < end; i++ {
			if k, _, ok := strings.Cut(bare(lines[i]), ":"); ok && strings.Trim(k, `"'`) == s.key && !strings.HasPrefix(k, " ") {
				if at >= 0 {
					return nil, fmt.Errorf("its frontmatter has two %s: lines", s.key)
				}
				at = i
			}
		}
		if at >= 0 {
			ending := eol
			if !bytes.HasSuffix(lines[at], []byte("\n")) {
				ending = ""
			} else if bytes.HasSuffix(lines[at], []byte("\r\n")) {
				ending = "\r\n"
			} else {
				ending = "\n"
			}
			lines[at] = []byte(s.key + ": " + val + ending)
			last := valueEnd(lines, at, end)
			lines = slices.Delete(lines, at+1, last)
			end -= last - (at + 1)
			continue
		}
		added := []byte(s.key + ": " + val + eol)
		lines = append(lines[:end], append([][]byte{added}, lines[end:]...)...)
		end++
	}
	return bytes.Join(lines, nil), nil
}

// valueEnd gives the index just after the last line of the value of the top-level key at lines[at] (end is the closing
// ---): a block scalar (> or |, with - or, under format 0, +) or a nested value runs on over the indented lines under
// its key. Blank and comment lines count only with an indented line of the value after them: those that follow the
// value are not its own, and stay.
func valueEnd(lines [][]byte, at, end int) int {
	last := at + 1
	for i := at + 1; i < end; i++ {
		l := bare(lines[i])
		t := strings.TrimLeft(l, " \t")
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if len(t) == len(l) {
			break // the next top-level line
		}
		last = i + 1
	}
	return last
}

func bare(l []byte) string { return strings.TrimRight(string(l), "\r\n") }

// ---------------------------------------------------------------- the lock

// lock takes the task lock in the main checkout, or refuses (task-busy) once a live one has been held for LockWait.
// Its release removes the file. As internal/bugs' lock: O_EXCL, a stale one taken over by one taker.
func lock(p Place) (func(), *Error) {
	file := filepath.Join(p.Main, filepath.FromSlash(LockFile))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return nil, refuse("write-failed", 3, "check that the main checkout's .bonsai/local/ can be written, then run the command again",
			"the task lock's folder cannot be made: %s", oneLine(err.Error()))
	}
	deadline := time.Now().Add(LockWait)
	delay := 5 * time.Millisecond
	for {
		f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			_, _ = fmt.Fprintf(f, "pid %d at %s\n", os.Getpid(), time.Now().UTC().Format(record.AtLayout))
			_ = f.Close()
			return func() { _ = workspace.RemoveFile(file) }, nil
		}
		if !errors.Is(err, fs.ErrExist) && !workspace.IsBusy(err) && !(runtime.GOOS == "windows" && errors.Is(err, fs.ErrPermission)) {
			return nil, refuse("write-failed", 3, "check that the main checkout's .bonsai/local/ can be written, then run the command again",
				"the task lock %s cannot be made: %s", LockFile, oneLine(err.Error()))
		}
		if stale(file) {
			takeOver(file)
			continue
		}
		if time.Now().After(deadline) {
			return nil, refuse("task-busy", 3, "run the command again in a few seconds; a lock older than a minute is taken over",
				"another bonsai task is writing in this project (%s is held)", LockFile)
		}
		time.Sleep(delay)
		if delay < 160*time.Millisecond {
			delay *= 2
		}
	}
}

func stale(file string) bool {
	st, err := os.Stat(file)
	return err == nil && time.Since(st.ModTime()) > StaleLock
}

// takeOver removes a stale lock so that exactly one taker does (internal/bugs' takeOver).
func takeOver(file string) {
	tk := file + ".takeover"
	f, err := os.OpenFile(tk, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if stale(tk) {
			aside := fmt.Sprintf("%s.stale-%d-%d", tk, os.Getpid(), time.Now().UnixNano())
			if workspace.RenameRetry(tk, aside) == nil {
				_ = workspace.RemoveFile(aside)
			}
		}
		return
	}
	_ = f.Close()
	defer func() { _ = workspace.RemoveFile(tk) }()
	if stale(file) {
		_ = workspace.RemoveFile(file)
	}
}

// ---------------------------------------------------------------- helpers

func laneInForce(lanes []workspace.LaneDef, name string) bool {
	for _, l := range lanes {
		if l.Name == name {
			return true
		}
	}
	return false
}

func laneNames(lanes []workspace.LaneDef) string {
	var out []string
	for _, l := range lanes {
		out = append(out, l.Name)
	}
	if len(out) == 0 {
		return "none in force"
	}
	return strings.Join(out, ", ")
}

// movesFrom names the moves a task in lane may make from a status, for a refusal's next step.
func movesFrom(lanes []workspace.LaneDef, lane, from string) string {
	var out []string
	for _, m := range workspace.TaskMovesFrom(lanes, lane, from) {
		out = append(out, m.To)
	}
	if len(out) == 0 {
		return "from " + show(from) + " a task moves nowhere"
	}
	return "from " + show(from) + " it may move to " + strings.Join(out, ", ")
}

// show gives a status or lane for a person: none for empty.
func show(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func str(s string) *string { return &s }

func orNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func blank(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }

func sameText(a, b *string) bool {
	if blank(a) || blank(b) {
		return blank(a) == blank(b)
	}
	return *a == *b
}

func strs(l []string) []any {
	out := []any{}
	for _, s := range l {
		out = append(out, s)
	}
	return out
}

func ptrAny(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func oneLine(s string) string {
	return strings.TrimSpace(strings.Join(strings.Fields(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " ")), " "))
}
