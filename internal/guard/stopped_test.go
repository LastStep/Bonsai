package guard

// A person's stop (stopped.go): a stopped task's session and its subagents, one agent by its id, the person's own
// session untouched, a note that does not read, both hook lines, and bonsai stop itself refused to an agent.

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LastStep/Bonsai/internal/agents"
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
	named := strings.SplitN(s[at+len("holding only: "):], "; then end", 2)[0]
	// On Windows the refusal names it twice, Bash's form and then PowerShell's: each is run by its own tool.
	report, psReport, twice := strings.Cut(named, " (in PowerShell: ")
	if twice != (runtime.GOOS == "windows") {
		t.Fatalf("the report command named: %q", named)
	}
	for _, form := range []struct{ tool, line, more string }{{"Bash", report, " && echo hi"},
		{"PowerShell", strings.TrimSuffix(psReport, ")"), "; echo hi"}} {
		if form.tool == "PowerShell" && !twice {
			continue
		}
		call := func(line string) string { return tinyFrom(dir, "t1", form.tool, bash(line)) }
		if code, s := runs(t, dir, call(form.line)); code != 0 {
			t.Errorf("the report the refusal names for %s is refused: %q: %s", form.tool, form.line, s)
		}
		if code, _ := runs(t, dir, call(form.line+form.more)); code != 2 {
			t.Errorf("%s: a report with more on its line goes through", form.tool)
		}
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

// callLines counts the calls file's lines of an agent of sessA.
func callLines(t *testing.T, dir, key string) int64 {
	t.Helper()
	n, err := agents.Store{Main: dir}.Calls(sessA, key)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// rewrittenNoted counts the session's records that say a calls file was rewritten.
func rewrittenNoted(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	for _, r := range sessionRecords(t, dir, hookCall{session: sessA}.payload(dir)) {
		if r.String("rule") == RuleStateUnreadable && strings.Contains(r.String("text"), "it was rewritten") {
			n++
		}
	}
	return n
}

// stopCase is one way an agent is stopped, its calls made at a time of the test's.
type stopCase struct {
	typ                            string // the agent's type; "" for workflow:tiny
	name, key, kind, target, brief string
	agent                          bool
	kv                             []string
}

var stopCases = []stopCase{
	{name: "a subagent by its brief's task", key: "t1", kind: stops.Task, target: "T-0004", brief: b5, agent: true},
	{name: "a subagent by its id", key: "t1", kind: stops.Agent, target: "t1", brief: b5, agent: true},
	{name: "a subagent with no brief by its id", key: "t1", kind: stops.Agent, target: "t1", agent: true, typ: "workflow:fragile"},
	{name: "a named session", key: sessA, kind: stops.Task, target: "T-0004", kv: []string{workspace.TaskEnv, "T-0004", RoleEnv, "fragile"}},
}

func (c stopCase) agentType() string {
	if c.typ == "" {
		return "workflow:tiny"
	}
	return c.typ
}

// project gives the case's project, its agent started; at runs one call of it at testNow plus after, and wants rule
// ("" for allowed).
func (c stopCase) project(t *testing.T) string {
	t.Helper()
	dir := stopBriefs(t)
	if c.agent {
		wantAnswer(t, dir, hookCall{session: sessA, tool: "Agent", use: "toolu_01T1", input: in("subagent_type", c.agentType(),
			"prompt", "go "+c.brief)}.payload(dir), 0, RuleCallAllowed)
	}
	return dir
}

func (c stopCase) at(t *testing.T, dir string, after time.Duration, second bool, rule string) string {
	t.Helper()
	tool, input := "Bash", bash("echo hi")
	if second {
		tool, input = "Read", readOf(dir, "free.txt")
	}
	h := hookCall{session: sessA, tool: tool, input: input}
	if c.agent {
		h.agentID, h.agentType = c.key, c.agentType()
	}
	code, s := runAt(t, dir, h.payload(dir), testNow.Add(after), second, c.kv...)
	if (code == 0) != (rule == "") || rule != "" && !strings.Contains(s, "rule: "+rule+".") {
		t.Fatalf("%s at +%s, second line %v: exit %d, want %q: %s", c.name, after, second, code, rule, s)
	}
	return s
}

// A stop lifted lets its agent go on, however long after its first call (past firstCallRun, where a calls file with no
// line reads as rewritten): stopped at its first call, in mid-run, twice. Every call, refused or not, has its line.
func TestAStopLiftedLeavesTheCountTrue(t *testing.T) {
	for _, c := range stopCases {
		for _, second := range []bool{false, true} {
			dir := c.project(t)
			stopNote(t, dir, c.kind, c.target, stopWords)
			c.at(t, dir, 0, second, RuleStopped) // its first call of all
			lift(t, dir, c.kind, c.target)
			c.at(t, dir, time.Minute, second, "")
			stopNote(t, dir, c.kind, c.target, stopWords) // in mid-run, a second stop
			c.at(t, dir, 2*time.Minute, second, RuleStopped)
			lift(t, dir, c.kind, c.target)
			c.at(t, dir, 24*time.Hour, second, "") // neither role has a limit of minutes
			if n := callLines(t, dir, c.key); n != 4 {
				t.Errorf("%s, second line %v: %d call lines, want 4", c.name, second, n)
			}
			if n := rewrittenNoted(t, dir); n != 0 {
				t.Errorf("%s, second line %v: %d records of a rewritten calls file, and none was", c.name, second, n)
			}
			// Stopped in mid-run only.
			dir = c.project(t)
			c.at(t, dir, 0, second, "")
			stopNote(t, dir, c.kind, c.target, stopWords)
			c.at(t, dir, time.Minute, second, RuleStopped)
			lift(t, dir, c.kind, c.target)
			c.at(t, dir, 2*time.Minute, second, "")
			if n := callLines(t, dir, c.key); n != 3 {
				t.Errorf("%s, second line %v, in mid-run: %d call lines, want 3", c.name, second, n)
			}
		}
	}
}

// A stop hides no count: its refused calls spend the agent's actions, and the time stopped its minutes.
func TestAStopSpendsTheBudget(t *testing.T) {
	c := stopCase{name: "actions", key: "t1", kind: stops.Agent, target: "t1", brief: b1, agent: true} // b1: 3 actions
	dir := c.project(t)
	stopNote(t, dir, c.kind, c.target, stopWords)
	for i := 0; i < 3; i++ {
		c.at(t, dir, time.Minute, false, RuleStopped)
	}
	lift(t, dir, c.kind, c.target)
	if s := c.at(t, dir, 2*time.Minute, false, RuleBudgetSpent); !strings.Contains(s, "actions: 4 of 3") {
		t.Errorf("%s", s)
	}
	// Past it while stopped: the refusal stays the stop's, with the person's words; lifted, it is the budget's.
	dir = c.project(t)
	stopNote(t, dir, c.kind, c.target, stopWords)
	for i := 0; i < 6; i++ {
		c.at(t, dir, time.Minute, false, RuleStopped)
	}
	lift(t, dir, c.kind, c.target)
	if s := c.at(t, dir, 2*time.Minute, false, RuleBudgetSpent); !strings.Contains(s, "actions: 4 of 3") {
		t.Errorf("%s", s)
	}
	// A lead's 180 minutes, by the clock.
	for _, k := range []struct {
		lifted time.Duration
		code   int
	}{{2 * time.Hour, 0}, {4 * time.Hour, 2}} {
		dir = stopBriefs(t)
		started(t, dir, sessA, "workflow:lead")
		call := hookCall{session: sessA, agentID: "l1", agentType: "workflow:lead", tool: "Bash", input: bash("echo hi")}.payload(dir)
		stopNote(t, dir, stops.Agent, "l1", stopWords)
		if code, s := runAt(t, dir, call, testNow, false); code != 2 || !strings.Contains(s, "rule: stopped.") {
			t.Fatalf("exit %d: %s", code, s)
		}
		lift(t, dir, stops.Agent, "l1")
		code, s := runAt(t, dir, call, testNow.Add(k.lifted), false)
		if code != k.code || code == 2 && !strings.Contains(s, "minutes: ") {
			t.Errorf("lifted after %s: exit %d: %s", k.lifted, code, s)
		}
	}
}

// Calls side by side while stopped lose no line, an agent's first ones among them. Each is refused, but for an agent
// held through its brief: of its first calls, those judged before the tie is written may go on, and the next is held.
func TestCallsSideBySideWhileStopped(t *testing.T) {
	for _, c := range stopCases {
		dir := c.project(t)
		stopNote(t, dir, c.kind, c.target, stopWords)
		h := hookCall{session: sessA, tool: "Bash", input: bash("echo hi")}
		if c.agent {
			h.agentID, h.agentType = c.key, c.agentType()
		}
		p := h.payload(dir)
		const n = 3 // within tiny's own 3 actions: calls judged before the brief's tie is written are held to the role's default
		codes := make([]int, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				var stderr bytes.Buffer
				codes[i] = Main(Options{Stdin: strings.NewReader(p), Stderr: &stderr, Getenv: env(dir, c.kv...), Budget: untimed,
					Now: func() time.Time { return testNow }})
			}()
		}
		wg.Wait()
		refused := 0
		for _, code := range codes {
			if code == 2 {
				refused++
			}
		}
		if refused == 0 || refused != n && !(c.agent && c.kind == stops.Task) {
			t.Errorf("%s: %d of %d calls refused", c.name, refused, n)
		}
		if got := callLines(t, dir, c.key); got != n {
			t.Errorf("%s: %d call lines, want %d", c.name, got, n)
		}
		c.at(t, dir, time.Second, false, RuleStopped)
		lift(t, dir, c.kind, c.target)
		c.at(t, dir, time.Minute, false, "")
	}
}

// A calls file really rewritten or removed is caught still, for an agent once stopped: at its next stopped call, and
// where it is rewritten during the stop and the stop lifted before any call.
func TestARewriteDuringAStopIsCaught(t *testing.T) {
	for _, c := range stopCases {
		for _, how := range []string{"emptied", "removed"} {
			for _, seenStopped := range []bool{true, false} {
				dir := c.project(t)
				stopNote(t, dir, c.kind, c.target, stopWords)
				c.at(t, dir, 0, false, RuleStopped)
				c.at(t, dir, time.Second, false, RuleStopped)
				file := filepath.Join(dir, ".bonsai", "local", "agents", sessA, c.key+".calls")
				if _, err := os.Stat(file); err != nil {
					t.Fatal(err)
				}
				if how == "removed" {
					if err := os.Remove(file); err != nil {
						t.Fatal(err)
					}
				} else {
					writeFile(t, file, "")
				}
				if seenStopped {
					c.at(t, dir, time.Minute, false, RuleStopped)
					if n := rewrittenNoted(t, dir); n != 1 {
						t.Errorf("%s, %s: %d records of the rewrite at the stopped call, want 1", c.name, how, n)
					}
				}
				lift(t, dir, c.kind, c.target)
				if s := c.at(t, dir, 2*time.Minute, false, RuleBudgetSpent); !strings.Contains(s, "it was rewritten") {
					t.Errorf("%s, %s: %s", c.name, how, s)
				}
			}
		}
	}
}

// Two builders on one brief: the first holds its tie, and the second, restarted on it, is held by its own task.
func TestStoppedTaskHoldsARestartedBuilder(t *testing.T) {
	for _, second := range []bool{false, true} {
		for _, firstCall := range []bool{false, true} {
			c := newCrew(t, "running", "running")
			call := func(id string) string {
				if second {
					return c.call(id, leadType, "Read", readOf(c.dir, "free.txt"))
				}
				return c.call(id, leadType, "Bash", bash("echo hi"))
			}
			at := func(p string) (int, string) { return runAt(t, c.dir, p, testNow, second) }
			brief := c.brief("lead@T-0001")
			c.spawn("", "", "b1", leadType, "Your brief is "+brief+".")
			if code, s := at(call("b1")); code != 0 {
				t.Fatalf("%s", s)
			}
			c.spawn("", "", "b2", leadType, "Your brief is "+brief+".")
			c.spawn("", "", "b3", leadType, "Your brief is "+c.brief("lead@T-0002")+".")
			c.spawn("", "", "b4", leadType, "go")
			if !firstCall {
				if code, s := at(call("b2")); code != 0 {
					t.Fatalf("%s", s)
				}
			}
			stopNote(t, c.dir, stops.Task, "T-0002", stopWords)
			if code, s := at(call("b1")); code != 0 {
				t.Errorf("another task's stop: %s", s)
			}
			lift(t, c.dir, stops.Task, "T-0002")
			stopNote(t, c.dir, stops.Task, "T-0001", stopWords)
			code, s := at(call("b2"))
			if code != 2 || !strings.Contains(s, "rule: stopped.") || !strings.Contains(s, "a person stopped the task T-0001, which is your own task") ||
				!strings.Contains(s, stopWords) || !strings.Contains(s, "next: stop and report: end your turn now with a reply saying what you have and what is left") ||
				strings.Contains(s, "--kind report") {
				t.Errorf("second line %v, first call %v: the restarted builder: exit %d: %s", second, firstCall, code, s)
			}
			if st := stateOf(t, c.dir, sessA, "b2"); st.Window().Tie != nil || st.OwnTask().ID != "T-0001" {
				t.Errorf("the restarted builder's tie %+v, own task %+v", st.Window().Tie, st.OwnTask())
			}
			wantSecond(t, c.dir, c.call("b2", leadType, "SubagentHandback", in("message", "stopped")), 0, "")
			if code, s := at(call("b1")); code != 2 || !strings.Contains(s, "which your brief "+brief+" is for") || !strings.Contains(s, "--kind report") {
				t.Errorf("the brief's holder: exit %d: %s", code, s)
			}
			for _, id := range []string{"b3", "b4"} {
				if code, s := at(call(id)); code != 0 {
					t.Errorf("%s is held by another's stop: %s", id, s)
				}
			}
			person := c.call("", "", "Bash", bash("echo hi"))
			if code, s := at(person); code != 0 {
				t.Errorf("the person's session is held: %s", s)
			}
			writeFile(t, filepath.Join(c.dir, filepath.FromSlash(stops.Path(stops.Task, "T-0001"))), "{")
			if code, s := at(call("b2")); code != 2 || !strings.Contains(s, "rule: stopped-unreadable.") {
				t.Errorf("a note that does not read: exit %d: %s", code, s)
			}
			lift(t, c.dir, stops.Task, "T-0001")
			if code, s := at(call("b2")); code != 0 {
				t.Errorf("lifted: %s", s)
			}
		}
	}
}

// A helper given no brief, or one that names no task, took its caller's own task, so it is held with its caller.
func TestStoppedTaskHoldsAHelperOnItsCallersTask(t *testing.T) {
	c := newCrew(t, "running", "running")
	c.spawn("", "", "l1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	c.spawn("l1", leadType, "h1", menderType, "go")
	c.spawn("l1", leadType, "h2", menderType, "Your brief is "+c.brief("mender")+".")
	read := func(id string) string { return c.call(id, menderType, "Read", readOf(c.dir, "free.txt")) }
	stopNote(t, c.dir, stops.Task, "T-0002", stopWords)
	wantSecond(t, c.dir, read("h1"), 0, "")
	wantSecond(t, c.dir, read("h2"), 0, "")
	stopNote(t, c.dir, stops.Task, "T-0001", stopWords)
	wantSecond(t, c.dir, read("h1"), 2, RuleStopped)
	wantSecond(t, c.dir, read("h2"), 2, RuleStopped)
}

// A task line still to be written is waited for, once, inside the guard's time: written meanwhile, it holds the agent;
// never written, it holds no one.
func TestAStopAndATaskLineNotWrittenYet(t *testing.T) {
	c := newCrew(t, "running", "running")
	brief := c.brief("lead@T-0001")
	c.spawn("", "", "b1", leadType, "Your brief is "+brief+".")
	c.spawn("", "", "b2", leadType, "Your brief is "+brief+".")
	read := func(id string) string { return c.call(id, leadType, "Read", readOf(c.dir, "free.txt")) }
	wantSecond(t, c.dir, read("b1"), 0, "")
	wantSecond(t, c.dir, read("b2"), 0, "")
	raw, err := os.ReadFile(c.statePath("b2"))
	if err != nil {
		t.Fatal(err)
	}
	header, _, found := strings.Cut(string(raw), `{"e":"task"`)
	if !found {
		t.Fatalf("no task line: %s", raw)
	}
	stopNote(t, c.dir, stops.Task, "T-0001", stopWords)
	writeFile(t, c.statePath("b2"), header)
	from := time.Now()
	wantSecond(t, c.dir, read("b2"), 0, "")
	if d := time.Since(from); d < stateWait || d > Budget/2 {
		t.Errorf("the call took %s", d)
	}
	st := &agents.Store{Main: c.dir}
	writeFile(t, c.statePath("b2"), header)
	done := make(chan error, 1)
	go func() {
		time.Sleep(stateWait / 6)
		done <- st.Append(sessA, "b2", agents.Event{E: agents.EventTask, At: agents.StampMilli(testNow), Task: "T-0001"})
	}()
	wantSecond(t, c.dir, read("b2"), 2, RuleStopped)
	if err := <-done; err != nil {
		t.Error(err)
	}
}

// A call side by side with the agent's first one, whose tie and task lines land while it waits: the tie holds it, its
// own task being unclear (the brief's address and task differ).
func TestAStopAndATieWrittenDuringTheWait(t *testing.T) {
	c := newCrew(t, "running", "running")
	brief := c.message("brief", "orchestrator", "lead@T-0001", "T-0002", true)
	c.spawn("", "", "b1", leadType, "Your brief is "+brief+".")
	read := c.call("b1", leadType, "Read", readOf(c.dir, "free.txt"))
	wantSecond(t, c.dir, read, 0, "")
	st := stateOf(t, c.dir, sessA, "b1")
	if own := st.OwnTask(); own.Pending || !own.Unclear() || st.Window().Tie == nil {
		t.Fatalf("own task %+v, tie %+v", own, st.Window().Tie)
	}
	raw, err := os.ReadFile(c.statePath("b1"))
	if err != nil {
		t.Fatal(err)
	}
	header, lines, _ := strings.Cut(string(raw), "\n")
	writeFile(t, c.statePath("b1"), header+"\n")
	stopNote(t, c.dir, stops.Task, "T-0001", stopWords)
	done := make(chan error, 1)
	go func() {
		time.Sleep(stateWait / 6)
		f, err := os.OpenFile(c.statePath("b1"), os.O_APPEND|os.O_WRONLY, 0)
		if err == nil {
			_, err = f.WriteString(lines)
			err = errors.Join(err, f.Close())
		}
		done <- err
	}()
	if s := wantSecond(t, c.dir, read, 2, RuleStopped); !strings.Contains(s, "which your brief "+brief+" is for") {
		t.Errorf("%s", s)
	}
	if err := <-done; err != nil {
		t.Error(err)
	}
}
