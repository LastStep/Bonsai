package guard

// A person's stop (stopped.go): a stopped task's session and its subagents, one agent by its id, the person's own
// session untouched, a note that does not read, both hook lines, and bonsai stop itself refused to an agent.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/schema"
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

// b7, b8 and b9 are briefs for the stop's own cases: to an address with a number, to one with no task (its own task,
// T-0001, counts), and to another task for a nested agent.
const (
	b7 = "M-2026-10-15-000000a7"
	b8 = "M-2026-10-15-000000a8"
	b9 = "M-2026-10-15-000000a9"
)

// stopBriefs is a project with those briefs and briefProject's, each written by bonsai message.
func stopBriefs(t *testing.T) string {
	t.Helper()
	dir := briefProject(t)
	for _, b := range []struct{ id, folder, from, to string }{{b7, "tiny-T-0007#2", "orchestrator", "tiny@T-0007#2"},
		{b8, "tiny", "orchestrator", "tiny"}, {b9, "tiny-T-0009", "lead@T-0004", "tiny@T-0009"}} {
		writeFile(t, filepath.Join(dir, ".bonsai", "local", "messages", b.folder, b.id+".md"),
			briefFile(b.id, b.id, b.from, b.to, "2026-10-15T03:00:00.000Z", "  actions: 10"))
	}
	writeFile(t, filepath.Join(dir, ".bonsai", "local", "log", "w-2026-10-15.ndjson"), messageRecords(b1, b2, b3, b4, b7, b8, b9))
	return dir
}

// A stopped task holds the unnamed subagent whose brief is for it, on both hook lines, from its first call where its
// brief was in the call that started it; no other agent, nor the session that briefed it.
func TestStoppedTaskHoldsABriefedAgent(t *testing.T) {
	for _, c := range []struct{ name, brief, task, other string }{
		{"role@task", b5, "T-0004", "T-0001"}, // the brief's own task is T-0001: the address is the one that counts
		{"role@task#n", b7, "T-0007", "T-0001"},
		{"no task in the address", b8, "T-0001", "T-0004"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := stopBriefs(t)
			shell := func(id string) string { return tinyFrom(dir, id, "Bash", bash("echo hi")) }
			read := func(id string) string { return tinyFrom(dir, id, "Read", readOf(dir, "free.txt")) }
			wantAnswer(t, dir, start(dir, "toolu_01T1", "Your brief: "+c.brief+"."), 0, RuleCallAllowed)
			stopNote(t, dir, stops.Task, c.other, stopWords)
			wantSecond(t, dir, read("t1"), 0, "") // another task's stop
			lift(t, dir, stops.Task, c.other)
			stopNote(t, dir, stops.Task, c.task, stopWords)
			s := wantAnswer(t, dir, shell("t1"), 2, RuleStopped)
			if !strings.Contains(s, "a person stopped the task "+c.task+", which your brief "+c.brief+" is for") ||
				!strings.Contains(s, stopWords) || !strings.Contains(s, "--thread "+c.brief) {
				t.Errorf("%s", s)
			}
			wantSecond(t, dir, read("t1"), 2, RuleStopped)
			wantSecond(t, dir, tinyFrom(dir, "t1", "SubagentHandback", in("message", "stopped")), 0, "")
			// The session that briefed it, and an agent with no brief.
			wantAnswer(t, dir, hookCall{session: sessA, tool: "Bash", input: bash("echo hi")}.payload(dir), 0, RuleShell)
			wantAnswer(t, dir, start(dir, "toolu_01T2", "go"), 0, RuleCallAllowed)
			wantSecond(t, dir, read("t2"), 0, "")
			// A note of its task that does not read holds it too; lifted, it goes on.
			writeFile(t, filepath.Join(dir, filepath.FromSlash(stops.Path(stops.Task, c.task))), "{")
			wantSecond(t, dir, read("t1"), 2, RuleStoppedUnreadable)
			wantSecond(t, dir, read("t2"), 0, "")
			lift(t, dir, stops.Task, c.task)
			wantSecond(t, dir, read("t1"), 0, "")
		})
	}
}

// The first call of all: a stop set before it holds an agent whose starting call named its brief; one that ties its
// brief by reading it makes that call, and is held at the next.
func TestStoppedTaskAtAnAgentsFirstCall(t *testing.T) {
	for _, second := range []bool{false, true} {
		dir := stopBriefs(t)
		stopNote(t, dir, stops.Task, "T-0004", stopWords)
		call := tinyFrom(dir, "t1", "Bash", bash("echo hi"))
		if second {
			call = tinyFrom(dir, "t1", "Read", readOf(dir, "free.txt"))
		}
		wantAnswer(t, dir, start(dir, "toolu_01T1", "Your brief: "+b5+"."), 0, RuleCallAllowed)
		if code, s := runAt(t, dir, call, testNow, second); code != 2 || !strings.Contains(s, "rule: stopped.") {
			t.Errorf("second line %v: the first call: exit %d: %s", second, code, s)
		}
		dir = stopBriefs(t)
		stopNote(t, dir, stops.Task, "T-0004", stopWords)
		wantAnswer(t, dir, start(dir, "toolu_01T1", "go"), 0, RuleCallAllowed)
		if second {
			wantSecond(t, dir, tinyFrom(dir, "t1", "Read", readOf(dir, ".bonsai/local/messages/tiny-T-0004/"+b5+".md")), 0, "")
		} else {
			wantAnswer(t, dir, tinyFrom(dir, "t1", "Bash", bash("bonsai message --show "+b5)), 0, "")
		}
		wantAnswer(t, dir, tinyFrom(dir, "t1", "Bash", bash("echo hi")), 2, RuleStopped)
		wantSecond(t, dir, tinyFrom(dir, "t1", "Read", readOf(dir, "free.txt")), 2, RuleStopped)
	}
}

// A brief a SendMessage names ties at the agent's next call, which goes on; the one after is held.
func TestStoppedTaskAndAResumedAgent(t *testing.T) {
	dir := stopBriefs(t)
	read := tinyFrom(dir, "t1", "Read", readOf(dir, "free.txt"))
	wantAnswer(t, dir, start(dir, "toolu_01T1", "go"), 0, RuleCallAllowed)
	wantSecond(t, dir, read, 0, "")
	stopNote(t, dir, stops.Task, "T-0004", stopWords)
	wantAnswer(t, dir, hookCall{session: sessA, tool: "SendMessage", input: in("to", "t1", "message", "Your brief: "+b5+".")}.payload(dir), 0, RuleCallAllowed)
	wantSecond(t, dir, read, 0, "")
	wantSecond(t, dir, read, 2, RuleStopped)
}

// A nested agent follows its own brief, not its caller's.
func TestStoppedTaskAndANestedAgent(t *testing.T) {
	dir := stopBriefs(t)
	lead := func(tool string, input schema.Object) string {
		return hookCall{session: sessA, agentID: "l1", agentType: "workflow:lead", tool: tool, use: "toolu_01N1", input: input}.payload(dir)
	}
	const lb = "M-2026-10-15-000000b0"
	writeFile(t, filepath.Join(dir, ".bonsai", "local", "messages", "lead-T-0004", lb+".md"),
		briefFile(lb, lb, "orchestrator", "lead@T-0004", "2026-10-15T03:00:00.000Z", ""))
	writeFile(t, filepath.Join(dir, ".bonsai", "local", "log", "w-2026-10-15.ndjson"), messageRecords(lb, b9))
	wantAnswer(t, dir, hookCall{session: sessA, tool: "Agent", use: "toolu_01L1", input: in("subagent_type", "workflow:lead", "prompt",
		"Your brief: "+lb+".")}.payload(dir), 0, RuleCallAllowed)
	wantAnswer(t, dir, lead("Agent", in("subagent_type", "workflow:tiny", "prompt", "Your brief: "+b9+".")), 0, RuleCallAllowed)
	nested := tinyFrom(dir, "n1", "Read", readOf(dir, "free.txt"))
	caller := lead("Glob", in("pattern", "*"))
	stopNote(t, dir, stops.Task, "T-0004", stopWords)
	wantSecond(t, dir, caller, 2, RuleStopped)
	wantSecond(t, dir, nested, 0, "")
	lift(t, dir, stops.Task, "T-0004")
	stopNote(t, dir, stops.Task, "T-0009", stopWords)
	wantSecond(t, dir, caller, 0, "")
	wantSecond(t, dir, nested, 2, RuleStopped)
}

// A tie that cannot be read holds no one: the brief's file gone where only it names the task, and a state that does
// not read. The agent is still reached by its id.
func TestStoppedTaskWithATieThatDoesNotRead(t *testing.T) {
	dir := stopBriefs(t)
	read := tinyFrom(dir, "t1", "Read", readOf(dir, "free.txt"))
	wantAnswer(t, dir, start(dir, "toolu_01T1", "Your brief: "+b8+"."), 0, RuleCallAllowed)
	stopNote(t, dir, stops.Task, "T-0001", stopWords)
	wantSecond(t, dir, read, 2, RuleStopped)
	file := filepath.Join(dir, ".bonsai", "local", "messages", "tiny", b8+".md")
	writeFile(t, file, "no message")
	wantSecond(t, dir, read, 0, "")
	writeFile(t, filepath.Join(dir, ".bonsai", "local", "agents", sessA, "t1.state"), "not a header")
	wantSecond(t, dir, read, 0, "")
	stopNote(t, dir, stops.Agent, "t1", stopWords)
	wantSecond(t, dir, read, 2, RuleStopped)
}
