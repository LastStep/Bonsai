package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/taskmove"
	"github.com/LastStep/Bonsai/internal/testpack"
	"github.com/LastStep/Bonsai/internal/workspace"
)

// taskJSON runs bonsai task with --json and reads its document.
func (c *cli) taskJSON(args ...string) (int, *format.TaskMoveDoc) {
	c.t.Helper()
	code, out, errOut := c.run("", append(append([]string{"task"}, args...), "--json")...)
	doc, err := format.ReadTaskMoveDoc([]byte(out))
	if err != nil {
		c.t.Fatalf("bonsai task %v --json: %d, not a bonsai.taskmove/1 document (%v)\n%s%s", args, code, err, out, errOut)
	}
	return code, doc
}

// taskRecords gives the log's task records, oldest first.
func (c *cli) taskRecords() []map[string]any {
	c.t.Helper()
	files, _ := filepath.Glob(filepath.Join(c.root, ".bonsai", "local", "log", "*.ndjson"))
	var out []map[string]any
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			c.t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			var m map[string]any
			if json.Unmarshal([]byte(line), &m) == nil && m["event"] == "task" {
				out = append(out, m)
			}
		}
	}
	return out
}

// moveCase links the declaring pack (lanes light and full) and commits a task at status in lane.
func (c *cli) moveCase(status, lane string) string {
	c.t.Helper()
	c.declaring()
	c.commit("link")
	rel := c.task("T-0901", status, lane, "")
	c.commit("a task")
	return rel
}

func errCode(d *format.TaskMoveDoc) string {
	if d.Error == nil {
		return ""
	}
	return d.Error.Code
}

func inAgentSession(t *testing.T) { t.Setenv("CLAUDE_CODE_CHILD_SESSION", "1") }

// A preview writes nothing and prints the fingerprint; --yes --expect writes only the move's lines, logs it, and a
// fingerprint the file no longer has is refused.
func TestTaskMovePreviewYesExpect(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "light")
	before := c.read(rel)
	code, prev := c.taskJSON("move", "T-0901", "running")
	if code != 4 || prev.Result != "preview" || errCode(prev) != "needs-yes" || prev.Fingerprint == nil || prev.Move == nil {
		t.Fatalf("the preview: %d %+v", code, prev)
	}
	if c.read(rel) != before {
		t.Fatal("a preview wrote the file")
	}
	if prev.Move.By != "agent" || strings.Join(prev.Move.Effects, ",") != "status,started" || len(prev.Changes) != 2 {
		t.Fatalf("the move: %+v %+v", prev.Move, prev.Changes)
	}
	// An agent's move's preview is its caller's to run again (who: agent), with the line that writes it; a person's,
	// a person's (who: person).
	if prev.Error.Next.Who != "agent" || !strings.Contains(prev.Error.Next.Do, "bonsai task move T-0901 running --yes --expect "+*prev.Fingerprint) {
		t.Fatalf("an agent's move's next step: %+v", prev.Error.Next)
	}
	if _, p := c.taskJSON("move", "T-0901", "cut", "--why", "not needed"); errCode(p) != "needs-yes" || p.Error.Next.Who != "person" ||
		!strings.Contains(p.Error.Next.Do, "--why 'not needed' --yes") {
		t.Fatalf("a person's move's next step: %+v", p.Error)
	}
	code, done := c.taskJSON("move", "T-0901", "running", "--yes", "--expect", *prev.Fingerprint)
	if code != 0 || done.Result != "written" || *done.Fingerprint != *prev.Fingerprint {
		t.Fatalf("--yes --expect: %d %+v", code, done)
	}
	today := time.Now().UTC().Format("2006-01-02")
	want := strings.Replace(strings.Replace(before, "status: todo", "status: running", 1), "started: null", "started: "+today, 1)
	if got := c.read(rel); got != want {
		t.Fatalf("the file differs by more than the move:\n%s\nwant\n%s", got, want)
	}
	recs := c.taskRecords()
	if len(recs) != 1 || recs[0]["target"] != "T-0901" || recs[0]["kind"] != "move" || recs[0]["reason"] != "todo to running" ||
		recs[0]["source"] != "terminal" || recs[0]["text"] != "by person" {
		t.Fatalf("the log's task records: %v", recs)
	}
	// plan-changed: the file changed since the preview.
	_, prev = c.taskJSON("move", "T-0901", "verify")
	c.write(rel, strings.Replace(c.read(rel), "title: A task", "title: A task, renamed", 1))
	if code, d := c.taskJSON("move", "T-0901", "verify", "--yes", "--expect", *prev.Fingerprint); code != 4 || errCode(d) != "plan-changed" || d.Error.Next.Who != "agent" {
		t.Fatalf("a stale fingerprint: %d %+v", code, d)
	}
	if !strings.Contains(c.read(rel), "status: running") {
		t.Fatal("a refused move wrote the file")
	}
}

// The rules' refusals: stale-status, transition, why-needed and approve-first; blocked fills blocked_by and leaving it
// empties it.
func TestTaskMoveRefusals(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "full")
	cases := []struct {
		args []string
		exit int
		code string
	}{
		{[]string{"move", "T-0901", "plan", "--from", "plan", "--yes"}, 4, "stale-status"},
		{[]string{"move", "T-0901", "todo", "--yes"}, 4, "transition"},
		{[]string{"move", "T-0901", "nowhere", "--yes"}, 4, "transition"},
		{[]string{"move", "T-0901", "blocked", "--yes"}, 2, "why-needed"},
		{[]string{"move", "T-0901", "running", "--yes"}, 4, "approve-first"},
		{[]string{"move", "T-0999", "plan", "--yes"}, 4, "task-not-found"},
		{[]string{"lane", "T-0901", "nolane", "--yes"}, 2, "bad-value"},
		{[]string{"lane", "T-0901", "full", "--yes"}, 4, "transition"},
		{[]string{"move", "T-0901", "plan", "--words", "x", "--yes"}, 2, "bad-flag"},
		{[]string{"move", "T-0901", "plan", "--via", "desk", "--yes"}, 2, "bad-value"},
		{[]string{"move", "T-0901", "plan", "--via", "chat", "--yes"}, 2, "missing-value"},
	}
	for _, k := range cases {
		code, d := c.taskJSON(k.args...)
		if code != k.exit || errCode(d) != k.code {
			t.Errorf("%v: %d %q, want %d %q (%+v)", k.args, code, errCode(d), k.exit, k.code, d.Error)
		}
	}
	if !strings.Contains(c.read(rel), "status: todo") {
		t.Fatal("a refused move wrote the file")
	}
	if code, d := c.taskJSON("move", "T-0901", "blocked", "--why", "waits on the schema", "--from", "todo", "--yes"); code != 0 || d.Result != "written" {
		t.Fatalf("to blocked: %d %+v", code, d)
	}
	if !strings.Contains(c.read(rel), `blocked_by: waits on the schema`) {
		t.Fatalf("blocked_by:\n%s", c.read(rel))
	}
	if code, _ := c.taskJSON("move", "T-0901", "plan", "--yes"); code != 0 || !strings.Contains(c.read(rel), "blocked_by: null") {
		t.Fatalf("leaving blocked: %d\n%s", code, c.read(rel))
	}
	// approve-first holds on history: approved committed, then running is allowed.
	if code, d := c.taskJSON("move", "T-0901", "approved", "--yes"); code != 0 {
		t.Fatalf("approved, by a person: %d %+v", code, d.Error)
	}
	c.commit("approved")
	if code, d := c.taskJSON("move", "T-0901", "running", "--yes"); code != 0 {
		t.Fatalf("running after approval: %d %+v", code, d.Error)
	}
	c.commit("running")
	if code, d := c.taskJSON("move", "T-0901", "verify", "--yes"); code != 0 {
		t.Fatalf("verify after approval: %d %+v", code, d.Error)
	}
	if code, d := c.taskJSON("move", "T-0901", "done", "--yes"); code != 0 || !strings.Contains(c.read(rel), "finished: ") {
		t.Fatalf("done by a person: %d %+v", code, d.Error)
	}
	if code, d := c.taskJSON("move", "T-0901", "plan", "--yes"); code != 4 || errCode(d) != "transition" {
		t.Fatalf("out of done: %d %+v", code, d.Error)
	}
	if code, d := c.taskJSON("lane", "T-0901", "light", "--yes"); code != 4 || errCode(d) != "transition" {
		t.Fatalf("a lane change on a done task: %d %+v", code, d.Error)
	}
}

// The assistant's case (contract 10.6): in an agent's session a person's move prints its preview and fingerprint and
// exits 4 (person-only), with --yes too, writing nothing; outside one, the bridge applies it with --yes, --expect and
// --request, logged as a person's from the Desk.
func TestTaskMovePersonsMoveInAnAgentSession(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "full")
	inAgentSession(t)
	code, prev := c.taskJSON("move", "T-0901", "approved")
	if code != 4 || prev.Result != "preview" || errCode(prev) != "person-only" || prev.Error.Next.Who != "person" ||
		prev.Fingerprint == nil || !strings.Contains(prev.Error.Next.Do, "--expect "+*prev.Fingerprint) {
		t.Fatalf("an agent's preview of a person's move: %d %+v %+v", code, prev, prev.Error)
	}
	if code, d := c.taskJSON("move", "T-0901", "approved", "--yes", "--by", "assistant"); code != 4 || errCode(d) != "person-only" || d.Result != "refused" {
		t.Fatalf("an agent's --yes on a person's move: %d %+v", code, d)
	}
	if code, d := c.taskJSON("move", "T-0901", "approved", "--yes", "--by", "person"); code != 4 || errCode(d) != "person-only" {
		t.Fatalf("an agent's --by person: %d %+v", code, d)
	}
	if !strings.Contains(c.read(rel), "status: todo") {
		t.Fatal("a person's move was written in an agent's session")
	}
	// An agent's move in an agent's session needs its address to write.
	if code, d := c.taskJSON("move", "T-0901", "plan", "--yes"); code != 2 || errCode(d) != "missing-value" ||
		!strings.Contains(d.Error.Message, "must say who moves the task:") {
		t.Fatalf("an agent's move with no address: %d %+v", code, d.Error)
	}
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "")
	code, d := c.taskJSON("move", "T-0901", "approved", "--yes", "--expect", *prev.Fingerprint, "--request", "req-42")
	if code != 0 || d.Result != "written" || *d.Via != "desk" || *d.Writer != "person" || *d.Request != "req-42" {
		t.Fatalf("the bridge's apply: %d %+v", code, d)
	}
	recs := c.taskRecords()
	if len(recs) != 1 || recs[0]["source"] != "desk" || recs[0]["text"] != "by person; request req-42" {
		t.Fatalf("the log: %v", recs)
	}
	// --request is the bridge's: refused with --yes in an agent's session, even on an agent's move.
	inAgentSession(t)
	if code, d := c.taskJSON("move", "T-0901", "plan", "--yes", "--by", "assistant", "--request", "req-43"); code != 4 || errCode(d) != "person-only" {
		t.Fatalf("--request in an agent's session: %d %+v", code, d.Error)
	}
}

// Chat moves (contract 18.C (b), kept 21 Dec): the person's words make a person's move in an agent's session, logged
// with the words; refused in a session started for a task.
func TestTaskMoveChat(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("plan", "full")
	inAgentSession(t)
	t.Setenv("BONSAI_TASK", "T-0901")
	if code, d := c.taskJSON("move", "T-0901", "approved", "--via", "chat", "--words", "approve it", "--yes"); code != 4 || errCode(d) != "chat-in-task" {
		t.Fatalf("a chat move in a named session: %d %+v", code, d.Error)
	}
	t.Setenv("BONSAI_TASK", "")
	t.Setenv("BONSAI_ROLE", "builder")
	if code, d := c.taskJSON("move", "T-0901", "approved", "--via", "chat", "--words", "approve it", "--yes"); code != 4 || errCode(d) != "chat-in-task" {
		t.Fatalf("a chat move with a role: %d %+v", code, d.Error)
	}
	t.Setenv("BONSAI_ROLE", "")
	if code, d := c.taskJSON("move", "T-0901", "approved", "--via", "chat", "--words", strings.Repeat("x", 501), "--yes"); code != 2 || errCode(d) != "bad-value" {
		t.Fatalf("words too long: %d %+v", code, d.Error)
	}
	code, d := c.taskJSON("move", "T-0901", "approved", "--via", "chat", "--words", "Yes, approve T-0901", "--yes")
	if code != 0 || *d.Via != "chat" || *d.Writer != "person" {
		t.Fatalf("a chat move: %d %+v", code, d)
	}
	if !strings.Contains(c.read(rel), "status: approved") {
		t.Fatal("the chat move was not written")
	}
	recs := c.taskRecords()
	if len(recs) != 1 || recs[0]["source"] != "chat" || recs[0]["reason"] != "plan to approved; words: Yes, approve T-0901" {
		t.Fatalf("the log: %v", recs)
	}
}

// Lanes: no lane to a lane is an agent's (stricter); a lane to none, or to one as loose, a person's; a task with no
// lane runs with no approval and an agent closes it.
func TestTaskLaneAndNoLane(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "")
	inAgentSession(t)
	if code, d := c.taskJSON("move", "T-0901", "running", "--by", "builder@T-0901", "--yes"); code != 0 {
		t.Fatalf("no lane, todo to running by an agent: %d %+v", code, d.Error)
	}
	if code, d := c.taskJSON("move", "T-0901", "done", "--by", "builder@T-0901", "--yes"); code != 0 {
		t.Fatalf("no lane, done by an agent: %d %+v", code, d.Error)
	}
	c2 := newCLI(t)
	rel = c2.moveCase("todo", "")
	inAgentSession(t)
	if code, d := c2.taskJSON("lane", "T-0901", "light", "--by", "orchestrator", "--yes"); code != 0 || d.Move.By != "agent" {
		t.Fatalf("none to light by an agent: %d %+v", code, d)
	}
	if !strings.Contains(c2.read(rel), "lane: light") {
		t.Fatalf("the lane line:\n%s", c2.read(rel))
	}
	if code, d := c2.taskJSON("lane", "T-0901", "none", "--by", "orchestrator", "--yes"); code != 4 || errCode(d) != "person-only" {
		t.Fatalf("light to none by an agent: %d %+v", code, d.Error)
	}
	if code, d := c2.taskJSON("lane", "T-0901", "full", "--yes"); code != 2 || errCode(d) != "missing-value" ||
		!strings.Contains(d.Error.Message, "must say who changes the task's lane:") {
		t.Fatalf("an agent's lane change with no address: %d %+v", code, d.Error)
	}
	if code, d := c2.taskJSON("lane", "T-0901", "full", "--from", "light", "--by", "orchestrator", "--yes"); code != 0 {
		t.Fatalf("light to full by an agent: %d %+v", code, d.Error)
	}
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "")
	if code, d := c2.taskJSON("lane", "T-0901", "none", "--yes"); code != 0 || !strings.Contains(c2.read(rel), "lane: null") {
		t.Fatalf("full to none by a person: %d %+v\n%s", code, d.Error, c2.read(rel))
	}
	recs := c2.taskRecords()
	if len(recs) != 3 || recs[2]["kind"] != "lane" || recs[2]["reason"] != "full to none" {
		t.Fatalf("the log: %v", recs)
	}
}

// The text output and the lock: a person's terminal answers y/N; a held lock refuses (task-busy) and writes nothing.
func TestTaskMoveTextAndLock(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "light")
	code, out, errOut := c.run("", "task", "move", "T-0901", "plan")
	if code != 4 || !strings.Contains(out, "status       todo -> plan") || !strings.Contains(out, "fingerprint  ") ||
		!strings.Contains(errOut, "needs-yes") {
		t.Fatalf("the text preview: %d\n%s%s", code, out, errOut)
	}
	if code, out, _ := c.run("n\n", "task", "move", "T-0901", "plan"); code != 0 || !strings.Contains(out, "nothing written") {
		t.Fatalf("declined: %d\n%s", code, out)
	}
	if code, out, _ := c.run("y\n", "task", "move", "T-0901", "plan"); code != 0 || !strings.Contains(out, "written") ||
		!strings.Contains(c.read(rel), "status: plan") {
		t.Fatalf("answered y: %d\n%s", code, out)
	}
	saved := taskmove.LockWait
	t.Cleanup(func() { taskmove.LockWait = saved })
	taskmove.LockWait = 50 * time.Millisecond
	c.write(taskmove.LockFile, "pid 1\n")
	if code, d := c.taskJSON("move", "T-0901", "todo", "--yes"); code != 3 || errCode(d) != "task-busy" {
		t.Fatalf("a held lock: %d %+v", code, d.Error)
	}
	if !strings.Contains(c.read(rel), "status: plan") {
		t.Fatal("a move under a held lock wrote the file")
	}
}

// Every move writes the main checkout's task file, from a worktree too; a format-0 task moves, its other lines kept;
// a task file that does not read is refused.
func TestTaskMoveFromAWorktreeAndFormatZero(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "light")
	wt := filepath.Join(c.tmp, "wt")
	testpack.Git(t, c.root, "worktree", "add", "-q", wt, "-b", "side")
	t.Chdir(wt)
	if code, d := c.taskJSON("move", "T-0901", "plan", "--yes"); code != 0 {
		t.Fatalf("from a worktree: %d %+v", code, d.Error)
	}
	if !strings.Contains(c.read(rel), "status: plan") {
		t.Fatal("the main checkout's file was not written")
	}
	if b, _ := os.ReadFile(filepath.Join(wt, filepath.FromSlash(rel))); !strings.Contains(string(b), "status: todo") {
		t.Fatal("the worktree's copy was written")
	}
	t.Chdir(c.root)
	f0 := "work/tasks/T-0902-old.md"
	c.write(f0, "---\nid: T-0902\ntitle: An old task\nstatus: todo   # a comment\nowner: someone\n---\n\nIts body.\n")
	if code, d := c.taskJSON("move", "T-0902", "running", "--yes"); code != 0 {
		t.Fatalf("a format-0 task: %d %+v", code, d.Error)
	}
	today := time.Now().UTC().Format("2006-01-02")
	if got, want := c.read(f0), "---\nid: T-0902\ntitle: An old task\nstatus: running\nowner: someone\nstarted: "+today+"\n---\n\nIts body.\n"; got != want {
		t.Fatalf("the format-0 file:\n%q\nwant\n%q", got, want)
	}
	c.write("work/tasks/T-0903-bad.md", "---\nformat: bonsai.task/1\nid: T-0903\nstatus: [\n---\n")
	if code, d := c.taskJSON("move", "T-0903", "plan", "--yes"); code != 4 || errCode(d) != "task-unreadable" {
		t.Fatalf("a broken file: %d %+v", code, d.Error)
	}
}

// Who may make a move is judged again under the lock, on the move prepared there: an agent's lane change (none to
// light, judged before) that the file has turned into a person's (full to light) by the time the lock is held is
// refused person-only, and nothing is written.
func TestTaskApplyJudgesAgainUnderTheLock(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "")
	inAgentSession(t)
	s, e := taskPlace()
	if e != nil {
		t.Fatal(e.What)
	}
	req := taskmove.Request{Sub: taskmove.SubLane, ID: "T-0901", To: "light"}
	pl, te := taskmove.Prepare(s.place, req)
	actor := taskmove.Actor{Marker: "CLAUDE_CODE_CHILD_SESSION", Yes: true}
	if te != nil || taskmove.Authority(*pl.Move, actor, "T-0901", "line") != nil {
		t.Fatalf("none to light is an agent's: %+v %+v", te, pl)
	}
	// Between the judgment and the lock, the file's lane becomes full.
	c.write(rel, strings.Replace(c.read(rel), "lane: null", "lane: full", 1))
	before := c.read(rel)
	authorize := func(m workspace.Move) *taskmove.Error { return taskmove.Authority(m, actor, "T-0901", "line") }
	if _, te := taskmove.Apply(s.place, req, authorize, "", "orchestrator", taskmove.ViaTerminal, "", ""); te == nil || te.Code != "person-only" {
		t.Fatalf("full to light under the lock: %+v", te)
	}
	if c.read(rel) != before || len(c.taskRecords()) != 0 {
		t.Fatal("a refused move wrote the file or the log")
	}
}

// Leaving blocked empties a blocked_by written over several lines, in every block form format 1 has and, under format
// 0, the + form too, with LF and CRLF: every other line stays byte for byte, and the text preview gives it on one line.
func TestTaskMoveOutOfABlockedBySpanningLines(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "light")
	plain := strings.Replace(c.read(rel), "status: todo", "status: blocked", 1)
	f0 := "---\nid: T-0901\ntitle: An old task\nstatus: blocked\nblocked_by: null\nowner: someone\n---\n\nIts body.\n"
	cases := []struct{ name, file, header string }{{"format 0 >+", f0, ">+"}, {"format 0 |+", f0, "|+"}}
	for _, h := range []string{">", ">-", "|", "|-"} {
		cases = append(cases, struct{ name, file, header string }{"format 1 " + h, plain, h})
	}
	for _, k := range cases {
		for _, eol := range []string{"\n", "\r\n"} {
			ends := func(s string) string { return strings.ReplaceAll(s, "\n", eol) }
			c.write(rel, ends(strings.Replace(k.file, "blocked_by: null\n", "blocked_by: "+k.header+"\n  Waits on the schema,\n  a person's call\n", 1)))
			if _, out, _ := c.run("", "task", "move", "T-0901", "plan"); !strings.Contains(out, "blocked_by   Waits on the schema, a person's call -> none") {
				t.Errorf("%s: the text preview:\n%s", k.name, out)
			}
			if code, d := c.taskJSON("move", "T-0901", "plan", "--yes"); code != 0 || d.Result != "written" {
				t.Errorf("%s, %q: %d %+v", k.name, eol, code, d.Error)
				continue
			}
			if got, want := c.read(rel), ends(strings.Replace(k.file, "status: blocked", "status: plan", 1)); got != want {
				t.Errorf("%s, %q:\n%q\nwant\n%q", k.name, eol, got, want)
			}
		}
	}
}

// The edited file is read again before it is written: one the line edit would leave reading otherwise is refused
// (task-unreadable) and nothing is written. Under format 0 a --- with a space after it does not close the frontmatter,
// so the status line below it is the task's, and the edit, which closes there, would add another above it.
func TestTaskMoveRereadsBeforeItWrites(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "light")
	file := "---\nid: T-0901\ntitle: An old task\n--- \nstatus: todo\n---\n\nIts body.\n"
	c.write(rel, file)
	code, d := c.taskJSON("move", "T-0901", "plan", "--yes")
	if code != 4 || errCode(d) != "task-unreadable" || !strings.Contains(d.Error.Message, "would not read the same after the move") {
		t.Fatalf("an edit that reads otherwise: %d %+v", code, d.Error)
	}
	if c.read(rel) != file || len(c.taskRecords()) != 0 {
		t.Fatalf("a refused move wrote:\n%q", c.read(rel))
	}
}

// A secret in a chat move's words or in --why never reaches the log in clear.
func TestTaskMoveRedactsTheLog(t *testing.T) {
	c := newCLI(t)
	c.moveCase("plan", "full")
	secret := madeUpToken()
	inAgentSession(t)
	if code, d := c.taskJSON("move", "T-0901", "approved", "--via", "chat", "--words", "approve it, the key is "+secret, "--yes"); code != 0 {
		t.Fatalf("a chat move: %d %+v", code, d.Error)
	}
	if code, d := c.taskJSON("move", "T-0901", "plan", "--why", "the key "+secret+" leaked", "--by", "orchestrator", "--yes"); code != 0 {
		t.Fatalf("a move with why: %d %+v", code, d.Error)
	}
	recs := c.taskRecords()
	if len(recs) != 2 {
		t.Fatalf("the log: %v", recs)
	}
	for i, says := range []string{"plan to approved; words: approve it, the key is ", "approved to plan; why: the key "} {
		reason, _ := recs[i]["reason"].(string)
		if !strings.HasPrefix(reason, says) || strings.Contains(reason, secret) {
			t.Errorf("record %d: %q", i, reason)
		}
	}
}

// bonsai task writes the main checkout's file only: in a worktree whose main checkout this machine has not verified
// it is refused (main-not-verified, a person's step), and neither copy is written.
func TestTaskMoveInAnUnverifiedWorktree(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "light")
	wt := filepath.Join(c.tmp, "wt")
	testpack.Git(t, c.root, "worktree", "add", "-q", wt, "-b", "side")
	if err := os.RemoveAll(filepath.Join(os.Getenv(workspace.HomeEnv), "workspaces")); err != nil {
		t.Fatal(err)
	}
	before := c.read(rel)
	t.Chdir(wt)
	for _, args := range [][]string{{"move", "T-0901", "plan", "--yes"}, {"lane", "T-0901", "full", "--yes"}, {"move", "T-0901", "plan"}} {
		if code, d := c.taskJSON(args...); code != 4 || errCode(d) != "main-not-verified" || d.Error.Next.Who != "person" {
			t.Errorf("%v: %d %+v", args, code, d.Error)
		}
	}
	copied, err := os.ReadFile(filepath.Join(wt, filepath.FromSlash(rel)))
	if err != nil || strings.ReplaceAll(string(copied), "\r\n", "\n") != before || c.read(rel) != before {
		t.Fatalf("a refused move wrote a copy: %v\n%s", err, copied)
	}
}
