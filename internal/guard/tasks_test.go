package guard

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/workspace"
)

// subagentBash is a Bash call from inside a subagent: its payload carries agent_id.
func subagentBash(dir, command string) string {
	return strings.Replace(bashIn(dir, "Bash", command), `"hook_event_name"`, `"agent_id":"a0000000000000001","hook_event_name"`, 1)
}

// task-person-form (plan P-T-6039, stage 3): a subagent's bonsai task with --yes in a person's form is refused, in
// both modes; its preview, an agent's move, and the session the person talks to pass. The project's lane light is
// one no pack defines here (packs: []), so the strictest: done and a lane change to none are a person's.
func testTaskPersonForm(t *testing.T) {
	for _, mode := range []string{"agents", "command"} {
		dir := withTask(t, "verify")
		if mode == "command" {
			commandMode(t, dir)
		}
		refused := []string{
			"bonsai task move T-0001 approved --yes",
			"bonsai task move T-0001 done --yes --expect 0a1b",
			"bonsai task lane T-0001 none --yes",
			"bonsai task move T-0001 plan --via chat --words 'approve it' --yes",
			"bonsai task move T-0001 plan --request req-1 --yes",
			"bonsai task move $ID approved --yes",
			"cd work && bonsai task move T-0001 approved --json --yes",
		}
		for _, line := range refused {
			s := wantRule(t, dir, subagentBash(dir, line), RuleTaskPersonForm)
			if !strings.Contains(s, "this is a subagent's call") {
				t.Errorf("%s: %s", line, s)
			}
		}
		// Fail closed: a task the guard cannot read refuses that one call, naming the file.
		s := wantRule(t, dir, subagentBash(dir, "bonsai task move T-0099 plan --yes"), RuleTaskPersonForm)
		if !strings.Contains(s, "fix or name the task file") {
			t.Errorf("an unreadable task: %s", s)
		}
		for _, line := range []string{
			"bonsai task move T-0001 approved",        // a preview: a subagent may prepare a person's move
			"bonsai task move T-0001 approved --json", // the same, for a program
			"bonsai task move T-0001 plan --yes",      // an agent's move
			"bonsai task lane T-0001 light --yes",     // no change: the command refuses it
			"bonsai task move T-0001 approved --help",
		} {
			wantRule(t, dir, subagentBash(dir, line), RuleBonsaiCommand)
		}
		// The session the person talks to (no agent_id): the chat form and a person's move pass the guard (the command
		// judges them).
		wantRule(t, dir, bashIn(dir, "Bash", "bonsai task move T-0001 approved --via chat --words 'approve it' --yes"), RuleBonsaiCommand)
		wantRule(t, dir, bashIn(dir, "Bash", "bonsai task move T-0001 done --yes"), RuleBonsaiCommand)
	}
}

// bonsai task's move and lane with --yes are writes: refused to a role that changes nothing; previews are not.
func TestTaskWritesForARoleThatChangesNothing(t *testing.T) {
	dir := briefProject(t)
	started(t, dir, sessA, "workflow:verifier")
	agent := ChildSessionEnv
	verifier := func(cmd string) string { return shellAs(dir, "v1", "workflow:verifier", cmd, false) }
	for _, c := range []string{"bonsai task move T-0001 plan --yes", "bonsai task lane T-0001 full --yes --by verifier",
		"bonsai task $SUB T-0001 plan"} {
		wantAnswer(t, dir, verifier(c), 2, RuleRoleWritesNothing, agent, "1")
	}
	for _, c := range []string{"bonsai task move T-0001 plan --json", "bonsai task lane T-0001 full", "bonsai task --help"} {
		if code, s := runs(t, dir, verifier(c), agent, "1"); code != 0 {
			t.Errorf("a verifier, %s: exit %d: %s", c, code, s)
		}
	}
}

// The second hook line passes a file tool's edit of a task's status line: the first line judges it (guard's work on
// the two lines), so a session is not refused twice and the rule holds where the first line runs.
func TestATasksLinesOnTheSecondLine(t *testing.T) {
	dir := withTask(t, "todo")
	in := editIn(dir, "work/tasks/T-0001-the-task.md", "status: todo", "status: running")
	wantRule(t, dir, in, RuleStatusLine)
	wantSecond(t, dir, in, 0, "") // allowed, and no second record
}

// Words that reach bonsai task unseen (xargs appends its input; a variable stands for one): its --yes, --via or
// --request may come from them, so the call is refused as words the guard cannot read, from a subagent's payload and
// for a role that changes nothing (the verifier's finding, fix round 1).
func TestTaskWordsTheGuardCannotSee(t *testing.T) {
	dir := withTask(t, "todo")
	for _, line := range []string{
		"echo --via chat --words ok --yes | xargs bonsai task move T-0001 approved",
		"echo --yes | xargs bonsai task move T-0001 plan",
		"echo T-0001 approved --yes | xargs bonsai task move",
		"echo move T-0001 approved --yes | xargs bonsai task",
		"printf '%s\\n' --yes | xargs -I{} bonsai task move T-0001 approved {}",
	} {
		if code, s := answer(t, dir, subagentBash(dir, line)); code != 2 {
			t.Errorf("a subagent, %s: exit %d: %s", line, code, s)
		}
	}
	// A subagent's plain preview still passes.
	wantRule(t, dir, subagentBash(dir, "bonsai task move T-0001 approved --json"), RuleBonsaiCommand)

	rp := briefProject(t)
	started(t, rp, sessA, "workflow:verifier")
	for _, line := range []string{"echo --yes | xargs bonsai task move T-0001 plan", "echo --yes | xargs bonsai task lane T-0001 full"} {
		if code, s := runs(t, rp, shellAs(rp, "v1", "workflow:verifier", line, false), ChildSessionEnv, "1"); code != 2 {
			t.Errorf("a verifier, %s: exit %d: %s", line, code, s)
		}
	}
}

// A task file bonsai task cannot move either (conflict markers, no status, a status the kind does not have): the
// edit that changes its status line is still refused, in both modes, and the next step is a person's repair, never
// bonsai task and never a shell edit. A task that reads names bonsai task.
func TestATaskFileThatDoesNotReadIsAPersonsToRepair(t *testing.T) {
	good := taskText("T-0001", "todo", "light")
	const task = "work/tasks/T-0001-the-task.md"
	for _, mode := range []string{"agents", "command"} {
		for name, broken := range map[string]string{
			"conflict markers": strings.Replace(good, "status: todo\n", "<<<<<<< ours\nstatus: todo\n=======\nstatus: plan\n>>>>>>> theirs\n", 1),
			"no status":        strings.Replace(good, "status: todo\n", "", 1),
			"an empty status":  strings.Replace(good, "status: todo\n", "status:\n", 1),
			"an unknown one":   strings.Replace(good, "status: todo\n", "status: nowhere\n", 1),
			"format 0, none":   "---\nid: T-0001\ntitle: An old task\n---\n",
		} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				dir := withTask(t, "todo")
				if mode == "command" {
					commandMode(t, dir)
				}
				writeFile(t, filepath.Join(dir, filepath.FromSlash(task)), broken)
				s := wantRule(t, dir, writeOf(dir, task, taskText("T-0001", "running", "light")), RuleStatusLine)
				_, next, _ := strings.Cut(s, "next: ")
				if !strings.Contains(next, "a person repairs the file's text, or restores its committed copy") || strings.Contains(next, "bonsai task move") ||
					strings.Contains(next, "sed") {
					t.Errorf("the next step: %s", s)
				}
			})
		}
	}
	dir := withTask(t, "todo")
	if s := wantRule(t, dir, writeOf(dir, task, taskText("T-0001", "running", "light")), RuleStatusLine); !strings.Contains(s, "next: "+taskNext) {
		t.Errorf("a task that reads: %s", s)
	}
}

// Decision.Task marks a refusal of one of Bonsai's task files alone, which rung 0 words its next step by (commit the
// move bonsai task made): a pack document's status line, refused by the same tripwire, is not one.
func TestOnlyATasksRefusalIsMarkedATasks(t *testing.T) {
	declares := `{"documents":[{"kind":"plan","path":"work/plans","file":null,"id":"^P-","statuses":["draft","approved"],` +
		`"person":[["draft","approved"]],"agent":[],"stamp":{},"task_field":"task"}]}`
	plan := "---\nid: P-0001\ntask: T-0001\nstatus: draft\ncreated: 2026-01-01\nlabels: {}\n---\n\n# Plan\n"
	task := taskText("T-0001", "todo", "light")
	dir := grantProject(t, strings.Replace(grantYAML, "packs: []", "packs:\n  - id: base\n    source: \"https://example.com/base.git\"\n    ref: v1.0.0", 1),
		map[string]string{
			".bonsai/lock.json":             lockWith(declares, `{}`),
			"work/tasks/T-0001-the-task.md": task,
			"work/plans/P-0001.md":          plan,
		})
	commandMode(t, dir)
	home, err := workspace.Home()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		path, before, after string
		isTask              bool
	}{
		{"work/tasks/T-0001-the-task.md", task, strings.Replace(task, "status: todo", "status: running", 1), true},
		{"work/plans/P-0001.md", plan, strings.Replace(plan, "status: draft", "status: approved", 1), false},
	} {
		j := NewChangeJudge(home, dir, NamedGrants{}, false)
		j.OnBase()
		d := j.Judge(Change{Path: c.path, After: []byte(c.after), AfterKnown: true,
			Before: func() ([]byte, error) { return []byte(c.before), nil }})
		if d.Allow || d.Rule != RuleStatusLine || d.Task != c.isTask {
			t.Errorf("%s: allow %v, rule %s, task %v: %s", c.path, d.Allow, d.Rule, d.Task, d.Why)
		}
	}
}
