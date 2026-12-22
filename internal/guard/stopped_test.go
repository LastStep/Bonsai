package guard

// A person's stop (stopped.go): a stopped task's session and its subagents, one agent by its id, the person's own
// session untouched, a note that does not read, both hook lines, and bonsai stop itself refused to an agent.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/stops"
	"github.com/LastStep/Bonsai/internal/testpack"
	"github.com/LastStep/Bonsai/internal/workspace"
)

const stopWords = "wrong approach, wait for me"

func stopNote(t *testing.T, dir, kind, target, why string) {
	t.Helper()
	if err := stops.Write(dir, stops.Note{Kind: kind, Target: target, Why: why, At: "2026-10-15T03:00:00.000Z"}); err != nil {
		t.Fatal(err)
	}
}

func lift(t *testing.T, dir, kind, target string) {
	t.Helper()
	if was, err := stops.Clear(dir, kind, target); !was || err != nil {
		t.Fatalf("clear: %v %v", was, err)
	}
}

func init() {
	ruleTests[RuleStopped] = testStoppedTask
	ruleTests[RuleStoppedUnreadable] = testStoppedUnreadable
}

func testStoppedTask(t *testing.T) {
	dir := withTask(t, "running")
	line := bashIn(dir, "Bash", "echo hi")
	sub := subagentBash(dir, "echo hi")
	edit := payload("r1", dir, "Write", "file_path", filepath.Join(dir, "free.txt"))
	stopNote(t, dir, stops.Task, "T-0001", stopWords)
	for _, p := range []string{line, sub, edit} {
		s := wantRule(t, dir, p, RuleStopped, workspace.TaskEnv, "T-0001")
		if !strings.Contains(s, `a person stopped the task T-0001`) || !strings.Contains(s, stopWords) || !strings.Contains(s, "next: stop and report") {
			t.Errorf("the refusal: %s", s)
		}
	}
	// The person's own session, and its subagent, name no task: untouched. Another task's too.
	for _, kv := range [][]string{nil, {workspace.TaskEnv, ""}, {workspace.TaskEnv, "T-0002"}} {
		for _, p := range []string{line, sub, edit} {
			if code, s := answer(t, dir, p, kv...); code != 0 {
				t.Errorf("%q: a session not stopped is refused: %s", kv, s)
			}
		}
	}
	// A note with no words says so; a task's id with spaces round it is the same task.
	stopNote(t, dir, stops.Task, "T-0001", "")
	if s := wantRule(t, dir, line, RuleStopped, workspace.TaskEnv, " T-0001 "); !strings.Contains(s, "the person gave no reason") {
		t.Errorf("%s", s)
	}
	lift(t, dir, stops.Task, "T-0001")
	wantRule(t, dir, line, RuleShell, workspace.TaskEnv, "T-0001")
}

func testStoppedUnreadable(t *testing.T) {
	dir := withTask(t, "running")
	line := bashIn(dir, "Bash", "echo hi")
	writeFile(t, filepath.Join(dir, filepath.FromSlash(stops.Path(stops.Task, "T-0001"))), "{ half")
	s := wantRule(t, dir, line, RuleStoppedUnreadable, workspace.TaskEnv, "T-0001")
	if !strings.Contains(s, "stop note unreadable") || strings.Contains(s, filepath.ToSlash(dir)) {
		t.Errorf("%s", s)
	}
	// That task's alone.
	for _, kv := range [][]string{nil, {workspace.TaskEnv, "T-0002"}} {
		if code, s := answer(t, dir, line, kv...); code != 0 {
			t.Errorf("%q: another session is held by an unreadable note: %s", kv, s)
		}
	}
	// An agent's, of that agent alone.
	writeFile(t, filepath.Join(dir, filepath.FromSlash(stops.Path(stops.Agent, "a0000000000000001"))), "")
	wantRule(t, dir, subagentBash(dir, "echo hi"), RuleStoppedUnreadable)
	wantRule(t, dir, line, RuleShell)
	// The notes' folder not a folder: whoever names a task or is an agent is held; the person's session is not.
	if err := os.RemoveAll(filepath.Join(dir, filepath.FromSlash(stops.Dir))); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, filepath.FromSlash(stops.Dir)), "a file")
	wantRule(t, dir, line, RuleStoppedUnreadable, workspace.TaskEnv, "T-0001")
	wantRule(t, dir, subagentBash(dir, "echo hi"), RuleStoppedUnreadable)
	wantRule(t, dir, line, RuleShell)
}

// One agent stopped by its id, on both hook lines, with roles: its report, its brief and the hand-back go through;
// its caller, another agent and the session go on; lifted, it goes on in its budget.
func TestStoppedAgent(t *testing.T) {
	dir := briefProject(t)
	wantAnswer(t, dir, start(dir, "toolu_01T1", "Your brief: "+b5+"."), 0, RuleCallAllowed)
	read := func(id string) string { return tinyFrom(dir, id, "Read", readOf(dir, "free.txt")) }
	shell := func(id, line string) string { return tinyFrom(dir, id, "Bash", bash(line)) }
	stopNote(t, dir, stops.Agent, "t1", stopWords)
	// Its first call of all: refused, and still joined to its brief, so the report command is whole.
	s := wantAnswer(t, dir, shell("t1", "echo hi"), 2, RuleStopped)
	if !strings.Contains(s, "a person stopped the agent t1") || !strings.Contains(s, stopWords) ||
		!strings.Contains(s, "message --kind report --from tiny@T-0004 --to orchestrator --thread "+b5) {
		t.Fatalf("%s", s)
	}
	wantSecond(t, dir, read("t1"), 2, RuleStopped)
	// The first line's tools are the first line's to refuse.
	wantSecond(t, dir, shell("t1", "echo hi"), 0, "")
	// What it may do: read its brief, report, hand back.
	wantSecond(t, dir, tinyFrom(dir, "t1", "Read", readOf(dir, ".bonsai/local/messages/tiny-T-0004/"+b5+".md")), 0, "")
	wantSecond(t, dir, tinyFrom(dir, "t1", "SubagentHandback", in("message", "stopped")), 0, "")
	at := strings.Index(s, "holding only: ")
	report := strings.SplitN(s[at+len("holding only: "):], "; then end", 2)[0]
	if code, s := runs(t, dir, shell("t1", report)); code != 0 {
		t.Errorf("the report the refusal names is refused: %q: %s", report, s)
	}
	if code, _ := runs(t, dir, shell("t1", report+" && echo hi")); code != 2 {
		t.Error("a report with more on its line goes through")
	}
	// Everyone else.
	session := hookCall{session: sessA, tool: "Bash", input: bash("echo hi")}.payload(dir)
	wantAnswer(t, dir, session, 0, RuleShell)
	wantAnswer(t, dir, start(dir, "toolu_01T2", "go"), 0, RuleCallAllowed)
	wantSecond(t, dir, read("t2"), 0, "")
	lift(t, dir, stops.Agent, "t1")
	wantSecond(t, dir, read("t1"), 0, "")

	// Its stopped task holds a subagent with no roles' help from its id, on the second line too, and an unreadable note.
	stopNote(t, dir, stops.Task, "T-0001", stopWords)
	if code, s := runAt(t, dir, read("t2"), testNow, true, workspace.TaskEnv, "T-0001"); code != 2 || !strings.Contains(s, "rule: stopped.") {
		t.Errorf("exit %d: %s", code, s)
	}
	writeFile(t, filepath.Join(dir, filepath.FromSlash(stops.Path(stops.Task, "T-0001"))), "x")
	if code, s := runAt(t, dir, read("t2"), testNow, true, workspace.TaskEnv, "T-0001"); code != 2 || !strings.Contains(s, "rule: stopped-unreadable.") {
		t.Errorf("exit %d: %s", code, s)
	}
}

// A stop is read in the main checkout: a session in a worktree is held by it, and a note in the worktree is no stop.
func TestStoppedInAWorktree(t *testing.T) {
	dir := rolesProject(t, nil)
	wt := filepath.Join(filepath.Dir(dir), "wt-stop")
	testpack.Git(t, dir, "worktree", "add", "-q", "-b", "stop-wt", wt)
	line := bashIn(wt, "Bash", "echo hi")
	stopNote(t, wt, stops.Task, "T-0001", stopWords)
	if code, s := answer(t, wt, line, workspace.TaskEnv, "T-0001"); code != 0 {
		t.Errorf("a worktree's own note holds: %s", s)
	}
	stopNote(t, dir, stops.Task, "T-0001", stopWords)
	if code, s := answer(t, wt, line, workspace.TaskEnv, "T-0001"); code != 2 || !strings.Contains(s, "rule: stopped.") {
		t.Errorf("exit %d: %s", code, s)
	}
}

// bonsai stop is a person's in every form the guard reads, or cannot, whatever a task grants; --list is anyone's.
func TestStopIsAPersonsCommand(t *testing.T) {
	for _, grants := range [][]string{nil, {"bonsai.yaml", ".bonsai/lock.json", ".bonsai/**"}} {
		dir := withTask(t, "running", grants...)
		for _, line := range []string{"bonsai stop T-0001", "bonsai stop --clear T-0001", "bonsai --json stop --agent a1",
			"/usr/local/bin/bonsai stop --clear --agent a1", "bash -c 'bonsai stop --clear T-0001'", "env X=1 bonsai stop T-0001",
			"echo T-0001 | xargs bonsai stop", "echo --clear T-0001 | xargs bonsai stop --list", "echo stop T-0001 | xargs bonsai",
			"bonsai stop $X", "bonsai stop T-0001 --why --list", "bonsai stop --clear --list T-0001", "bonsai stop --list $X", `bonsai stop --clear T-0001 "`} {
			for _, tool := range []string{"Bash", "PowerShell"} {
				if tool == "PowerShell" && (strings.Contains(line, "xargs") || strings.HasPrefix(line, "env ")) {
					continue
				}
				if code, s := answer(t, dir, bashIn(dir, tool, line), ChildSessionEnv, "1"); code != 2 {
					t.Errorf("%s: %s: exit %d: %s", tool, line, code, s)
				}
			}
		}
		wantRule(t, dir, bashIn(dir, "Bash", "bonsai stop --clear T-0001"), RulePersonCommand, ChildSessionEnv, "1")
		if s := wantRule(t, dir, bashIn(dir, "Bash", `bonsai stop --clear T-0001 "`), RulePersonCommand, ChildSessionEnv, "1"); !strings.Contains(s, "bonsai stop") {
			t.Errorf("%s", s)
		}
		wantRule(t, dir, bashIn(dir, "Bash", "bonsai stop --list --json"), RuleBonsaiCommand, ChildSessionEnv, "1")
		// The word alone, elsewhere on a line it cannot split, is no stop.
		if k := delHoldsBonsai(`bonsai hook stop "`); k == "stop" {
			t.Errorf("bonsai hook stop: %q", k)
		}
	}
	// The notes themselves are Bonsai's: no file tool or shell write reaches them.
	dir := withTask(t, "running", ".bonsai/**")
	note := filepath.Join(dir, filepath.FromSlash(stops.Path(stops.Task, "T-0001")))
	stopNote(t, dir, stops.Task, "T-0001", "")
	for _, p := range []string{payload("r1", dir, "Write", "file_path", note), bashIn(dir, "Bash", "rm "+stops.Path(stops.Task, "T-0001"))} {
		if code, s := answer(t, dir, p, ChildSessionEnv, "1"); code != 2 {
			t.Errorf("exit %d: %s", code, s)
		}
	}
}
