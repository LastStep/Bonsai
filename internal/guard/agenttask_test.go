package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LastStep/Bonsai/internal/agents"
	"github.com/LastStep/Bonsai/internal/schema"
	"github.com/LastStep/Bonsai/internal/testpack"
	"github.com/LastStep/Bonsai/internal/workspace"
)

const (
	leadType   = "workflow:lead"
	menderType = "workflow:mender" // a helper that writes, so a nested agent's grants can be tried
)

const tasksYAML = `format: bonsai.workspace/1
id: ` + rolesWS + `
name: tasks-test
packs:
  - id: workflow
    source: "https://example.invalid/workflow.git"
    path: null
    ref: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    roles: null
documents:
  task: work/tasks
protected: ["a/**", "b/**"]
person_only: ["bonsai.yaml"]
never_edit: []
`

// crew is a project with roles and two tasks: T-0001 grants a/**, T-0002 grants b/**. Its agents have Claude Code's
// meta files, as a real session's do.
type crew struct {
	t           *testing.T
	dir         string
	transcripts string
	briefs      int
}

func newCrew(t *testing.T, first, second string) *crew {
	t.Helper()
	files := map[string]string{"bonsai.yaml": tasksYAML,
		".bonsai/lock.json":          string(rolesLock(t, fixtureRoles+roleItem("mender", "helper", false, true, [3]string{"null null", "null null", "null null"}))),
		"work/tasks/T-0001-first.md": taskText("T-0001", first, "light", "a/**"), "work/tasks/T-0002-second.md": taskText("T-0002", second, "light", "b/**"),
		".claude/skills/mend/SKILL.md":  "---\nname: mend\ndescription: forks.\ncontext: fork\nagent: workflow:mender\n---\nGo.\n",
		".claude/skills/forky/SKILL.md": forkySkill}
	for _, d := range []string{"a", "b"} {
		for i := 0; i < 12; i++ {
			files[fmt.Sprintf("%s/%d.txt", d, i)] = "text\n"
		}
	}
	return &crew{t: t, dir: rolesProject(t, files), transcripts: t.TempDir()}
}

func (c *crew) transcript() string {
	return filepath.ToSlash(filepath.Join(c.transcripts, sessA+".jsonl"))
}

// message writes a message as bonsai message does, its log record too unless recorded is false.
func (c *crew) message(kind, from, to, task string, recorded bool) string {
	c.t.Helper()
	c.briefs++
	id := fmt.Sprintf("M-2026-10-15-%08x", 0xc0+c.briefs)
	body := strings.Replace(briefFile(id, id, from, to, fmt.Sprintf("2026-10-15T03:00:%02d.000Z", c.briefs), ""), "task: T-0001", "task: "+task, 1)
	if kind == "report" {
		body = strings.NewReplacer("kind: brief", "kind: report", "status: null", "status: done").Replace(body)
	}
	writeFile(c.t, filepath.Join(c.dir, ".bonsai", "local", "messages", strings.Replace(to, "@", "-", 1), id+".md"), body)
	if recorded {
		log := filepath.Join(c.dir, ".bonsai", "local", "log", "w-2026-10-15.ndjson")
		raw, _ := os.ReadFile(log)
		writeFile(c.t, log, string(raw)+messageRecords(id))
	}
	return id
}

func (c *crew) brief(to string) string {
	c.t.Helper()
	_, task, _ := strings.Cut(to, "@")
	if task == "" {
		task = "null"
	}
	return c.message("brief", "orchestrator", to, task, true)
}

// An empty id is the person's session.
func (c *crew) call(id, typ, tool string, input schema.Object) string {
	return hookCall{session: sessA, agentID: id, agentType: typ, tool: tool, transcript: c.transcript(), input: input}.payload(c.dir)
}

// The agent makes no call yet, so its state is not made.
func (c *crew) spawn(caller, callerType, id, typ, prompt string) {
	c.t.Helper()
	use := "toolu_01" + strings.ToUpper(id)
	p := hookCall{session: sessA, agentID: caller, agentType: callerType, tool: "Agent", use: use, transcript: c.transcript(),
		input: in("subagent_type", typ, "prompt", prompt)}.payload(c.dir)
	wantAnswer(c.t, c.dir, p, 0, RuleCallAllowed)
	metaFile(c.t, c.transcripts, sessA, id, typ, caller, use)
}

func (c *crew) edit(id, typ, rel string) (int, string) {
	c.t.Helper()
	return runs(c.t, c.dir, c.call(id, typ, "Edit", in("file_path", filepath.Join(c.dir, filepath.FromSlash(rel)), "old_string", "text", "new_string", "new")))
}

// grants holds an agent to exactly the folders it may change, by the edit tool and by a shell delete, and gives the
// first refusal.
func (c *crew) grants(id, typ string, folders ...string) string {
	c.t.Helper()
	first := ""
	for _, d := range []string{"a", "b"} {
		want := 2
		if listHas(folders, d) {
			want = 0
		}
		code, s := c.edit(id, typ, d+"/0.txt")
		if code != want {
			c.t.Errorf("%s edits %s/: exit %d, want %d: %s", id, d, code, want, s)
		}
		if first == "" && code != 0 {
			first = s
		}
		if code, s := runs(c.t, c.dir, c.call(id, typ, "Bash", bash("rm "+d+"/1.txt"))); code != want {
			c.t.Errorf("%s deletes in %s/: exit %d, want %d: %s", id, d, code, want, s)
		}
	}
	return first
}

func (c *crew) own(id string) agents.OwnTask {
	c.t.Helper()
	return stateOf(c.t, c.dir, sessA, id).OwnTask()
}

func (c *crew) statePath(id string) string {
	return filepath.Join(c.dir, ".bonsai", "local", "agents", sessA, id+".state")
}

func TestTwoAgentsAtOnceEachItsOwnTask(t *testing.T) {
	c := newCrew(t, "running", "running")
	c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	c.spawn("", "", "b2", leadType, "Your brief is "+c.brief("lead@T-0002")+".")
	s := c.grants("b1", leadType, "a")
	c.grants("b2", leadType, "b")
	if !strings.Contains(s, "the running task T-0001 does not grant it") || !strings.Contains(s, "next: leave the file as it is and report it: only T-0001's bonsai.allows counts for you") {
		t.Errorf("%s", s)
	}
	// The person's session has no brief: with two running it gets nothing.
	if s := c.grants("", ""); !strings.Contains(s, "two or more tasks read running (T-0001, T-0002)") {
		t.Errorf("%s", s)
	}
}

func TestOneTaskRunningIsAsBefore(t *testing.T) {
	c := newCrew(t, "running", "todo")
	c.grants("", "", "a")
	c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	c.grants("b1", leadType, "a")
	c.spawn("", "", "b2", leadType, "go")
	c.grants("b2", leadType, "a")
	c.spawn("", "", "b3", leadType, "Your brief is "+c.brief("lead")+".")
	c.grants("b3", leadType, "a")
	for _, id := range []string{"b2", "b3"} {
		if own := c.own(id); !own.Rule {
			t.Errorf("%s: %+v", id, own)
		}
	}
	// A named session is given no task line, and ties its brief by reading it.
	id := c.brief("lead@T-0001")
	read := hookCall{session: sessB, agentType: leadType, tool: "Bash", input: bash("bonsai message --show " + id)}.payload(c.dir)
	wantAnswer(t, c.dir, read, 0, "", workspace.TaskEnv, "T-0001")
	st := stateOf(t, c.dir, sessB, sessB)
	if tie := st.Window().Tie; tie == nil || tie.Brief != id {
		t.Errorf("the named session's tie %+v", tie)
	}
	for _, e := range st.Events {
		if e.E == agents.EventTask {
			t.Errorf("a named session holds a task line: %+v", e)
		}
	}
	edit := hookCall{session: sessB, agentType: leadType, tool: "Edit", input: in("file_path", filepath.Join(c.dir, "a", "0.txt"),
		"old_string", "text", "new_string", "new")}.payload(c.dir)
	wantAnswer(t, c.dir, edit, 0, RuleGranted, workspace.TaskEnv, "T-0001")
}

func TestABriefsTaskThatIsNotRunningGrantsNothing(t *testing.T) {
	c := newCrew(t, "running", "verify")
	c.spawn("", "", "b2", leadType, "Your brief is "+c.brief("lead@T-0002")+".")
	if s := c.grants("b2", leadType); !strings.Contains(s, `the active task T-0002 reads "verify"`) {
		t.Errorf("%s", s)
	}
	c.spawn("", "", "b9", leadType, "Your brief is "+c.brief("lead@T-0099")+".")
	if s := c.grants("b9", leadType); !strings.Contains(s, "no task file has the named id (T-0099)") {
		t.Errorf("%s", s)
	}
}

// Every case the guard cannot tell gives no grant, with one task running and with two, and says why and the way out.
func TestAnUnclearAgentHasNoGrant(t *testing.T) {
	const newBrief = "next: leave the file as it is and report it: your caller writes a new brief, for one task, to a new agent"
	line := func(c *crew, id string, edit func(raw string) string) {
		raw, err := os.ReadFile(c.statePath(id))
		if err != nil {
			c.t.Fatal(err)
		}
		writeFile(c.t, c.statePath(id), edit(string(raw)))
	}
	dropTask := func(raw string) string {
		var keep []string
		for _, l := range strings.SplitAfter(raw, "\n") {
			if !strings.Contains(l, `"e":"task"`) {
				keep = append(keep, l)
			}
		}
		return strings.Join(keep, "")
	}
	for _, tc := range []struct {
		name  string
		setup func(c *crew) (id, typ string)
		why   string
		next  string
	}{
		{"no meta file: joined by a guess", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
			if err := os.RemoveAll(filepath.Join(c.transcripts, sessA)); err != nil {
				c.t.Fatal(err)
			}
			return "u1", leadType
		}, "the guard cannot tell which call started it", newBrief},
		{"a brief that is not there", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "Your brief is M-2026-10-15-ffffffff.")
			return "u1", leadType
		}, "no message file holds it", newBrief},
		{"a sound brief beside another role's", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "Your brief is "+c.brief("lead@T-0001")+", not "+c.brief("helper@T-0001")+".")
			return "u1", leadType
		}, "not to this agent's role", newBrief},
		{"a brief bonsai message did not write", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "Your brief is "+c.message("brief", "orchestrator", "lead@T-0001", "T-0001", false)+".")
			return "u1", leadType
		}, "the log holds no message record of it", newBrief},
		{"a brief from a role that may not call it", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "Your brief is "+c.message("brief", "lead@T-0001", "lead@T-0001", "T-0001", true)+".")
			return "u1", leadType
		}, "is a role that may not call this agent's", newBrief},
		{"a brief whose address and task differ", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "Your brief is "+c.message("brief", "orchestrator", "lead@T-0001", "T-0002", true)+".")
			return "u1", leadType
		}, "and its task reads T-0002", newBrief},
		{"briefs for two tasks", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "Your briefs are "+c.brief("lead@T-0001")+" and "+c.brief("lead@T-0002")+".")
			return "u1", leadType
		}, "are for different tasks (T-0001, T-0002)", newBrief},
		{"more messages than the guard reads", func(c *crew) (string, string) {
			prompt := "Your briefs:"
			for i := 0; i < 8; i++ {
				prompt += " " + c.brief("lead@T-0001")
			}
			c.spawn("", "", "u1", leadType, prompt+" "+c.brief("lead@T-0002"))
			return "u1", leadType
		}, "more messages than the guard reads", newBrief},
		{"no task line yet", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
			_, _ = runs(c.t, c.dir, c.call("u1", leadType, "Read", readOf(c.dir, "free.txt")))
			line(c, "u1", dropTask)
			return "u1", leadType
		}, "it is not written down yet", "next: try the call again; if it is refused again"},
		{"a task line that does not read", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
			_, _ = runs(c.t, c.dir, c.call("u1", leadType, "Read", readOf(c.dir, "free.txt")))
			line(c, "u1", func(raw string) string {
				return strings.Replace(raw, `"task":"T-0001"`, `"task":"T-0001","rule":true`, 1)
			})
			return "u1", leadType
		}, "its state's task line does not read", newBrief},
		{"a state set aside, no brief at its start", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "go")
			_, _ = runs(c.t, c.dir, c.call("u1", leadType, "Read", readOf(c.dir, "free.txt")))
			line(c, "u1", func(raw string) string { return "garbage" + raw })
			return "u1", leadType
		}, "its state was set aside or taken away", newBrief},
		{"a state taken away, no brief at its start", func(c *crew) (string, string) {
			c.spawn("", "", "u1", leadType, "go")
			_, _ = runs(c.t, c.dir, c.call("u1", leadType, "Read", readOf(c.dir, "free.txt")))
			if err := os.Remove(c.statePath("u1")); err != nil {
				c.t.Fatal(err)
			}
			return "u1", leadType
		}, "its state was set aside or taken away", newBrief},
		{"a lead's helper on the session's brief for another task", func(c *crew) (string, string) {
			c.spawn("", "", "l1", leadType, "Your brief is "+c.brief("lead@T-0002")+".")
			c.spawn("l1", leadType, "u1", menderType, "Your brief is "+c.brief("mender@T-0001")+".")
			return "u1", menderType
		}, "is for T-0001, and its caller's own task is T-0002", newBrief},
		{"a lead's helper on the lead's own brief for another task", func(c *crew) (string, string) {
			c.spawn("", "", "l1", leadType, "Your brief is "+c.brief("lead@T-0002")+".")
			c.spawn("l1", leadType, "u1", menderType, "Your brief is "+c.message("brief", "lead@T-0002", "mender@T-0001", "T-0001", true)+".")
			return "u1", menderType
		}, "is for T-0001, and its caller's own task is T-0002", newBrief},
		{"a caller with no task of its own", func(c *crew) (string, string) {
			c.spawn("", "", "l1", leadType, "go")
			c.spawn("l1", leadType, "u1", menderType, "Your brief is "+c.brief("mender@T-0001")+".")
			return "u1", menderType
		}, "its caller has no task of its own to hand on", newBrief},
		{"an unclear caller's helper with no brief", func(c *crew) (string, string) {
			c.spawn("", "", "l1", leadType, "Your briefs are "+c.brief("lead@T-0001")+" and "+c.brief("lead@T-0002")+".")
			c.spawn("l1", leadType, "u1", menderType, "go")
			return "u1", menderType
		}, "its caller's own task is unclear: its briefs", newBrief},
		{"a caller whose state is gone", func(c *crew) (string, string) {
			c.spawn("", "", "l1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
			c.spawn("l1", leadType, "u1", menderType, "go")
			if err := os.Remove(c.statePath("l1")); err != nil {
				c.t.Fatal(err)
			}
			return "u1", menderType
		}, "its caller's own task is unclear: it has no state", newBrief},
		{"an unclear caller's skill fork", func(c *crew) (string, string) {
			c.spawn("", "", "l1", leadType, "Your briefs are "+c.brief("lead@T-0001")+" and "+c.brief("lead@T-0002")+".")
			_, _ = runs(c.t, c.dir, c.call("l1", leadType, "Read", readOf(c.dir, "free.txt")))
			wantSecond(c.t, c.dir, c.call("l1", leadType, "Skill", in("skill", "mend")), 0, RuleCallAllowed)
			metaFile(c.t, c.transcripts, sessA, "u1", menderType, "l1", "")
			return "u1", menderType
		}, "its caller's own task is unclear", newBrief},
	} {
		for _, second := range []string{"todo", "running"} {
			t.Run(tc.name+"/T-0002 "+second, func(t *testing.T) {
				c := newCrew(t, "running", second)
				id, typ := tc.setup(c)
				s := c.grants(id, typ)
				for _, want := range []string{"no active task: this agent's own task is unclear (", tc.why, tc.next} {
					if !strings.Contains(s, want) {
						t.Errorf("the refusal has no %q:\n%s", want, s)
					}
				}
				// What needs no grant goes on.
				if code, s := c.edit(id, typ, "free.txt"); code != 0 && !strings.Contains(s, "not in the file") {
					t.Errorf("a free path: %s", s)
				}
			})
		}
	}
}

func TestAnUnbackedAgentIsUnclearAndAnUndeclaredOneAtTodaysRule(t *testing.T) {
	c := newCrew(t, "running", "todo")
	// Its type names a role, and its meta file a call the guard never saw.
	metaFile(t, c.transcripts, sessA, "x1", leadType, "", "toolu_01UNSEEN")
	c.grants("x1", leadType)
	if own := c.own("x1"); !own.Unclear() || own.Pending {
		t.Errorf("an unbacked agent: %+v", own)
	}
	c.spawn("", "", "x2", "Explore", "Read M-2026-10-15-ffffffff.")
	c.grants("x2", "Explore")
	if own := c.own("x2"); !own.Rule {
		t.Errorf("an undeclared type: %+v", own)
	}
	wantAnswer(t, c.dir, c.call("", "", "Workflow", in("script", "agent('"+c.brief("lead@T-0002")+"')")), 0, RuleCallAllowed)
	c.grants("x3", workflowType)
	if own := c.own("x3"); !own.Rule {
		t.Errorf("a Workflow's agent: %+v", own)
	}
}

func TestReportsAndBriefsWithNoTaskNameNone(t *testing.T) {
	c := newCrew(t, "running", "running")
	report := c.message("report", "lead@T-0001", "orchestrator", "T-0001", true)
	c.spawn("", "", "b2", leadType, "After the report "+report+" and "+c.brief("lead")+", your brief is "+c.brief("lead@T-0002")+".")
	c.grants("b2", leadType, "b")
}

func TestANestedAgentTakesItsCallersTask(t *testing.T) {
	c := newCrew(t, "running", "running")
	c.spawn("", "", "l2", leadType, "Your brief is "+c.brief("lead@T-0002")+".")
	c.spawn("l2", leadType, "m1", menderType, "go")
	c.grants("m1", menderType, "b")
	c.spawn("l2", leadType, "m2", menderType, "Your brief is "+c.message("brief", "lead@T-0002", "mender@T-0002", "T-0002", true)+".")
	c.grants("m2", menderType, "b")
	// A skill's fork reads no brief, whatever its arguments name.
	wantSecond(t, c.dir, c.call("l2", leadType, "Skill", in("skill", "mend", "args", c.brief("mender@T-0001"))), 0, RuleCallAllowed)
	metaFile(t, c.transcripts, sessA, "m3", menderType, "l2", "")
	c.grants("m3", menderType, "b")
}

func TestASkillsForkOfTheSessionKeepsTodaysGrants(t *testing.T) {
	for second, want := range map[string][]string{"todo": {"a"}, "running": nil} {
		c := newCrew(t, "running", second)
		wantSecond(t, c.dir, c.call("", "", "Skill", in("skill", "forky")), 0, RuleCallAllowed)
		metaFile(t, c.transcripts, sessA, "f1", leadType, "", "")
		c.grants("f1", leadType, want...)
	}
}

func TestARestartedBuilderKeepsItsBriefsTask(t *testing.T) {
	for _, second := range []string{"todo", "running"} {
		c := newCrew(t, "running", second)
		id := c.brief("lead@T-0001")
		c.spawn("", "", "b1", leadType, "Your brief is "+id+".")
		c.grants("b1", leadType, "a")
		c.spawn("", "", "b2", leadType, "Your brief is "+id+".")
		c.grants("b2", leadType, "a")
		if by := (agents.Store{Main: c.dir}).TiedBy(id); by != sessA+"/b1" {
			t.Errorf("the brief is tied by %q", by)
		}
	}
}

// An agent that opens another's brief, before or after its owner's first call, gets nothing by it and does not take it.
func TestAnothersBriefReadGivesNothing(t *testing.T) {
	for _, before := range []bool{true, false} {
		c := newCrew(t, "running", "running")
		theirs := c.brief("lead@T-0002")
		c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
		c.spawn("", "", "b0", leadType, "go") // no brief: at today's rule, and with none tied
		c.spawn("", "", "b2", leadType, "Your brief is "+theirs+".")
		if !before {
			c.grants("b2", leadType, "b")
		}
		for _, id := range []string{"b1", "b0"} {
			wantAnswer(t, c.dir, c.call(id, leadType, "Bash", bash("bonsai message --show "+theirs)), 0, "")
			wantSecond(t, c.dir, c.call(id, leadType, "Read", readOf(c.dir, ".bonsai/local/messages/lead-T-0002/"+theirs+".md")), 0, "")
		}
		c.grants("b1", leadType, "a")
		c.grants("b0", leadType)
		if tie := stateOf(t, c.dir, sessA, "b0").Window().Tie; tie != nil {
			t.Errorf("another's brief is tied by a read: %+v", tie)
		}
		c.grants("b2", leadType, "b")
		if by := (agents.Store{Main: c.dir}).TiedBy(theirs); by != sessA+"/b2" {
			t.Errorf("before %v: the brief is tied by %q", before, by)
		}
	}
	// Read before its owner's starting call is made: tied by the reader, for its budget alone; the owner keeps its task.
	c := newCrew(t, "running", "running")
	theirs := c.brief("lead@T-0002")
	c.spawn("", "", "b0", leadType, "go")
	wantAnswer(t, c.dir, c.call("b0", leadType, "Bash", bash("bonsai message --show "+theirs)), 0, "")
	if tie := stateOf(t, c.dir, sessA, "b0").Window().Tie; tie == nil || tie.Brief != theirs {
		t.Fatalf("the reader's tie %+v", tie)
	}
	c.grants("b0", leadType)
	c.spawn("", "", "b2", leadType, "Your brief is "+theirs+".")
	c.grants("b2", leadType, "b")
}

// The second brief of an agent's own starting call is its own to tie by reading it.
func TestAReadTiesASecondBriefOfItsOwnStart(t *testing.T) {
	c := newCrew(t, "running", "running")
	first, second := c.brief("lead@T-0001"), c.brief("lead@T-0001")
	file := filepath.Join(c.dir, ".bonsai", "local", "messages", "lead-T-0001", second+".md")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, file, strings.Replace(string(raw), "thread: "+second, "thread: "+first, 1))
	c.spawn("", "", "b1", leadType, "Your briefs are "+first+" and "+second+".")
	c.grants("b1", leadType, "a")
	wantAnswer(t, c.dir, c.call("b1", leadType, "Bash", bash("bonsai message --show "+second)), 0, "")
	if tie := stateOf(t, c.dir, sessA, "b1").Window().Tie; tie == nil || tie.Brief != second {
		t.Errorf("its tie %+v", tie)
	}
	c.grants("b1", leadType, "a")
}

// With no task line written, a subagent's read ties nothing.
func TestAReadTiesNothingBeforeTheTaskLine(t *testing.T) {
	c := newCrew(t, "running", "todo")
	c.spawn("", "", "b1", leadType, "go")
	id := c.brief("lead@T-0001")
	raw := func() string { b, _ := os.ReadFile(c.statePath("b1")); return string(b) }
	_, _ = runs(t, c.dir, c.call("b1", leadType, "Read", readOf(c.dir, "free.txt")))
	header, _, _ := strings.Cut(raw(), `{"e":"task"`)
	writeFile(t, c.statePath("b1"), header)
	wantAnswer(t, c.dir, c.call("b1", leadType, "Bash", bash("bonsai message --show "+id)), 0, "")
	if strings.Contains(raw(), `"e":"tie"`) {
		t.Errorf("tied:\n%s", raw())
	}
}

func (c *crew) tell(caller, callerType, to, text string) {
	c.t.Helper()
	wantAnswer(c.t, c.dir, c.call(caller, callerType, "SendMessage", in("to", to, "message", text)), 0, RuleCallAllowed)
}

func TestATaskIsGivenOnceByItsCallersMessage(t *testing.T) {
	c := newCrew(t, "running", "running")
	first, second := c.brief("lead@T-0001"), c.brief("lead@T-0002")
	c.spawn("", "", "b1", leadType, "go")
	c.grants("b1", leadType)
	c.tell("", "", "b1", "Your brief is "+first+".")
	c.grants("b1", leadType, "a")
	// Another task's brief moves it nowhere, and is not tied, by a message or by a read.
	c.tell("", "", "b1", "Now "+second+".")
	c.grants("b1", leadType, "a")
	wantAnswer(t, c.dir, c.call("b1", leadType, "Bash", bash("bonsai message --show "+second)), 0, "")
	c.grants("b1", leadType, "a")
	if by := (agents.Store{Main: c.dir}).TiedBy(second); by != "" {
		t.Errorf("the other task's brief is tied by %q", by)
	}

	// With no brief tied, the address is not what refuses it: the task is.
	c.spawn("", "", "l1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	c.spawn("l1", leadType, "m1", menderType, "go")
	c.grants("m1", menderType, "a")
	other := c.brief("mender@T-0002")
	c.tell("", "", "m1", "Now "+other+".")
	c.grants("m1", menderType, "a")
	if by := (agents.Store{Main: c.dir}).TiedBy(other); by != "" {
		t.Errorf("the other task's brief is tied by %q", by)
	}

	// Tied by its own read first, which gives no task; its caller's message then does.
	c.spawn("", "", "b3", leadType, "go")
	third := c.brief("lead@T-0002")
	wantAnswer(t, c.dir, c.call("b3", leadType, "Bash", bash("bonsai message --show "+third)), 0, "")
	c.grants("b3", leadType)
	c.tell("", "", "b3", "Yes, "+third+".")
	c.grants("b3", leadType, "b")
}

func TestAMessageThatGivesNoTask(t *testing.T) {
	c := newCrew(t, "running", "running")
	// Two tasks named in one message.
	c.spawn("", "", "b1", leadType, "go")
	c.grants("b1", leadType)
	c.tell("", "", "b1", "Your briefs are "+c.brief("lead@T-0001")+" and "+c.brief("lead@T-0002")+".")
	c.grants("b1", leadType)
	// Not its caller's: the person's session to a lead's helper.
	c.spawn("", "", "l1", leadType, "go")
	c.spawn("l1", leadType, "m1", menderType, "go")
	c.grants("m1", menderType)
	c.tell("", "", "m1", "Your brief is "+c.brief("mender@T-0001")+".")
	c.grants("m1", menderType)
	if tie := stateOf(t, c.dir, sessA, "m1").Window().Tie; tie == nil {
		t.Error("its budget is not tied, so a stop of the brief's task would not hold it")
	}
	// Its caller's, which has no task of its own to hand on.
	c.spawn("l1", leadType, "m2", menderType, "go")
	c.grants("m2", menderType)
	c.tell("l1", leadType, "m2", "Your brief is "+c.brief("mender@T-0001")+".")
	c.grants("m2", menderType)
	// An unclear agent stays unclear.
	c.spawn("", "", "u1", leadType, "Your briefs are "+c.brief("lead@T-0001")+" and "+c.brief("lead@T-0002")+".")
	c.grants("u1", leadType)
	c.tell("", "", "u1", "Your brief is "+c.brief("lead@T-0001")+".")
	c.grants("u1", leadType)
}

func TestAStateSetAsideFixesItsStartingBriefsTaskAgain(t *testing.T) {
	c := newCrew(t, "running", "running")
	c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	c.grants("b1", leadType, "a")
	raw, _ := os.ReadFile(c.statePath("b1"))
	writeFile(t, c.statePath("b1"), "garbage"+string(raw))
	c.grants("b1", leadType, "a")

	// A task given later is not swapped for today's rule.
	c = newCrew(t, "running", "todo")
	c.spawn("", "", "b2", leadType, "go")
	c.grants("b2", leadType, "a")
	c.tell("", "", "b2", "Your brief is "+c.brief("lead@T-0002")+".")
	c.grants("b2", leadType)
	raw, _ = os.ReadFile(c.statePath("b2"))
	writeFile(t, c.statePath("b2"), "garbage"+string(raw))
	c.grants("b2", leadType)
}

// An agent's first calls made side by side: each sees its task or is told to try again, never another's grant.
func TestFirstCallsSideBySide(t *testing.T) {
	c := newCrew(t, "running", "running")
	for round := 0; round < 4; round++ {
		one, two := fmt.Sprint("p", round), fmt.Sprint("q", round)
		c.spawn("", "", one, leadType, "Your brief is "+c.brief("lead@T-0001")+".")
		c.spawn("", "", two, leadType, "Your brief is "+c.brief("lead@T-0002")+".")
		var wg sync.WaitGroup
		for i := 0; i < 6; i++ {
			for id, own := range map[string]string{one: "a", two: "b"} {
				for _, d := range []string{"a", "b"} {
					wg.Add(1)
					go func() {
						defer wg.Done()
						code, s := c.edit(id, leadType, fmt.Sprintf("%s/%d.txt", d, i))
						switch {
						case d != own && code != 2:
							t.Errorf("%s edits %s/: exit %d", id, d, code)
						case d == own && code != 0 && !strings.Contains(s, "try the call again"):
							t.Errorf("%s is refused its own %s/: %s", id, d, s)
						}
					}()
				}
			}
		}
		wg.Wait()
	}
}

func TestTheWaitForTheTaskLineIsBounded(t *testing.T) {
	c := newCrew(t, "running", "todo")
	c.spawn("", "", "b1", leadType, "go")
	_, _ = runs(t, c.dir, c.call("b1", leadType, "Read", readOf(c.dir, "free.txt")))
	raw, _ := os.ReadFile(c.statePath("b1"))
	header, _, _ := strings.Cut(string(raw), `{"e":"task"`)
	writeFile(t, c.statePath("b1"), header)
	at := time.Now()
	c.edit("b1", leadType, "a/0.txt")
	if d := time.Since(at); d < stateWait || d > Budget/2 {
		t.Errorf("the refusal took %s", d)
	}
}

// A task line's reading: the first stands, and only today's rule gives way, once.
func TestOwnTaskReading(t *testing.T) {
	e := func(task string, rule bool, why string) agents.Event {
		return agents.Event{E: agents.EventTask, Task: task, Rule: rule, Why: why}
	}
	for _, tc := range []struct {
		events []agents.Event
		want   agents.OwnTask
	}{
		{[]agents.Event{e("T-0001", false, ""), e("T-0002", false, "")}, agents.OwnTask{ID: "T-0001"}},
		{[]agents.Event{e("", true, ""), e("T-0001", false, ""), e("T-0002", false, "")}, agents.OwnTask{ID: "T-0001"}},
		{[]agents.Event{e("", false, "why"), e("T-0002", false, ""), e("", true, "")}, agents.OwnTask{Why: "why"}},
		{[]agents.Event{e("", true, ""), e("", false, "why")}, agents.OwnTask{Rule: true}},
	} {
		if got := (&agents.State{Events: tc.events}).OwnTask(); got != tc.want {
			t.Errorf("%+v: %+v, want %+v", tc.events, got, tc.want)
		}
	}
	if own := (&agents.State{}).OwnTask(); !own.Pending || !own.Unclear() {
		t.Errorf("no line: %+v", own)
	}
}

// A stop holds an agent by the brief it tied by reading it, whatever its own task is.
func TestAStopStillHoldsATieByRead(t *testing.T) {
	c := newCrew(t, "running", "running")
	c.spawn("", "", "b1", leadType, "go")
	id := c.brief("lead@T-0002")
	wantAnswer(t, c.dir, c.call("b1", leadType, "Bash", bash("bonsai message --show "+id)), 0, "")
	if own := c.own("b1"); !own.Rule {
		t.Errorf("%+v", own)
	}
	stopNote(t, c.dir, "task", "T-0002", stopWords)
	wantAnswer(t, c.dir, c.call("b1", leadType, "Bash", bash("echo hi")), 2, RuleStopped)
}

func init() { ruleTests[RuleAllowsLine] = testAllowsLine }

func testAllowsLine(t *testing.T) {
	const task = "work/tasks/T-0002-second.md"
	text := taskText("T-0002", "todo", "light", "b/**")
	old0 := "---\nid: T-0003\ntitle: An old task\nstatus: todo\nallows_assets: [b/**]\n---\n"
	broken := strings.Replace(text, `["b/**"]`, `["b/**"`, 1)
	for _, mode := range []string{"agents", "command"} {
		c := newCrew(t, "running", "todo")
		if mode == "command" {
			commandMode(t, c.dir)
		}
		c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
		wt := filepath.Join(filepath.Dir(c.dir), "wt")
		testpack.Git(t, c.dir, "worktree", "add", "-q", "-b", "wt", wt)
		for _, root := range []string{c.dir, wt} {
			writeFile(t, filepath.Join(root, "work", "tasks", "T-0003-old.md"), old0)
			writeFile(t, filepath.Join(root, "work", "tasks", "T-0004-broken.md"), strings.Replace(broken, "T-0002", "T-0004", 1))
			writeFile(t, filepath.Join(root, "work", "tasks", "T-0005-none.md"), "no task\n")
			at := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }
			edits := map[string]struct {
				tool  string
				input schema.Object
			}{
				"Edit":                           {"Edit", in("file_path", at(task), "old_string", `["b/**"]`, "new_string", `["b/**", "a/**"]`)},
				"emptied":                        {"Edit", in("file_path", at(task), "old_string", `["b/**"]`, "new_string", `[]`)},
				"MultiEdit":                      {"MultiEdit", append(in("file_path", at(task)), schema.Member{Key: "edits", Value: []any{in("old_string", `["b/**"]`, "new_string", `["**"]`)}})},
				"Write":                          {"Write", in("file_path", at(task), "content", strings.Replace(text, "b/**", "a/**", 1))},
				"unreadable after":               {"Write", in("file_path", at(task), "content", broken)},
				"not a list":                     {"Edit", in("file_path", at(task), "old_string", `["b/**"]`, "new_string", `{x: 1}`)},
				"unreadable before":              {"Edit", in("file_path", at("work/tasks/T-0004-broken.md"), "old_string", `["b/**"`, "new_string", `["b/**"]`)},
				"its id":                         {"Edit", in("file_path", at(task), "old_string", "id: T-0002", "new_string", "id: T-0001")},
				"format 0":                       {"Edit", in("file_path", at("work/tasks/T-0003-old.md"), "old_string", "[b/**]", "new_string", "[a/**]")},
				"a new file":                     {"Write", in("file_path", at("work/tasks/T-0009-new.md"), "content", taskText("T-0009", "todo", "light", "a/**"))},
				"a new broken file":              {"Write", in("file_path", at("work/tasks/T-0009-new.md"), "content", "---\nstatus: todo\nx: [\n---\n")},
				"a file with no status, deleted": {"Bash", bash("rm " + filepath.ToSlash(at("work/tasks/T-0005-none.md")))},
			}
			for name, e := range edits {
				code, s := runs(t, c.dir, c.call("b1", leadType, e.tool, e.input))
				rule := RuleAllowsLine
				if e.tool == "Bash" {
					rule = RuleDeleteProtected
				}
				if code != 2 || !strings.Contains(s, "rule: "+rule+".") || !strings.Contains(s, "only the person's session changes what a task grants") {
					t.Errorf("%s, %s, %s: exit %d: %s", mode, filepath.Base(root), name, code, s)
				}
			}
			if mode == "command" && root == wt {
				continue // task-outside-main refuses every edit there
			}
			words := in("file_path", at(task), "old_string", "# A made-up task", "new_string", "# Better words")
			for who, p := range map[string]string{"an agent's words": c.call("b1", leadType, "Edit", words),
				"the person's list": c.call("", "", "Edit", edits["Edit"].input), "the person's new task": c.call("", "", "Write", edits["a new file"].input),
				"an agent's new task": c.call("b1", leadType, "Write", in("file_path", at("work/tasks/T-0009-new.md"), "content", taskText("T-0009", "todo", "light")))} {
				if code, s := runs(t, c.dir, p); code != 0 {
					t.Errorf("%s, %s: %s: %s", mode, filepath.Base(root), who, s)
				}
			}
		}
	}

	// Where no pack declares a role too: a subagent, and a session playing one.
	dir := withTask(t, "todo", "a/**")
	edit := editIn(dir, "work/tasks/T-0001-the-task.md", `["a/**"]`, `["**"]`)
	wantRule(t, dir, strings.Replace(edit, `"hook_event_name"`, `"agent_id":"a0000000000000001","hook_event_name"`, 1), RuleAllowsLine)
	wantRule(t, dir, edit, RuleAllowsLine, RoleEnv, "builder")
	wantRule(t, dir, edit, RuleNotProtected)
}

// Rung 0 judges finished work, whose caller is not known: a task's list changed on a branch is the diff reader's.
func TestAllowsLineIsNotRung0s(t *testing.T) {
	dir := withTask(t, "todo", "a/**")
	home, err := workspace.Home()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(RoleEnv, "builder")
	for _, outside := range []bool{false, true} {
		j := NewChangeJudge(home, dir, NamedGrants{}, outside)
		d := j.Judge(Change{Path: "work/tasks/T-0001-the-task.md", After: []byte(taskText("T-0001", "todo", "light", "**")), AfterKnown: true,
			Before: func() ([]byte, error) { return []byte(taskText("T-0001", "todo", "light", "a/**")), nil }})
		if !d.Allow {
			t.Errorf("%+v", d)
		}
	}
}

func TestAnAgentsShellWritesNoTaskFile(t *testing.T) {
	const task = "work/tasks/T-0002-second.md"
	for _, mode := range []string{"agents", "command"} {
		c := newCrew(t, "running", "todo")
		if mode == "command" {
			commandMode(t, c.dir)
		}
		c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
		wt := filepath.Join(filepath.Dir(c.dir), "wt")
		testpack.Git(t, c.dir, "worktree", "add", "-q", "-b", "wt", wt)
		inWT := filepath.ToSlash(filepath.Join(wt, "work", "tasks", "T-0002-second.md"))
		refused := []string{
			"echo x > " + task, "echo x >> " + task, "sed -i s/b/a/ " + task, "tee -a " + task, "cp free.txt work/tasks/T-0009-x.md",
			"cp free.txt work/tasks", "cp /tmp/x/*.md work/tasks/", "ln -s /tmp/x.md work/tasks/T-0009-x.md", "touch work/tasks/T-0009-x.md",
			"mv free.txt work/tasks/T-0009-x.md", "mv /tmp/x/*.md work/tasks/", "mv work/tasks /tmp/kept", "mv work /tmp/kept", "rm -r work/tasks",
			"cd work/tasks && echo x > T-0002-second.md", "cat > " + task + " <<'EOF'\nx\nEOF", "sed -i s/b/a/ " + inWT, "echo x > " + inWT,
			"mv free.txt " + inWT, "bash -c 'echo x > " + task + "'",
		}
		for _, line := range refused {
			if code, s := runs(t, c.dir, c.call("b1", leadType, "Bash", bash(line))); code != 2 ||
				!strings.Contains(s, "rule: "+RuleAllowsLine+".") && !strings.Contains(s, "rule: "+RuleDeleteProtected+".") {
				t.Errorf("%s, an agent, %s: exit %d: %s", mode, line, code, s)
			}
		}
		if code, s := runs(t, c.dir, c.call("b1", leadType, "PowerShell", bash("Set-Content -Path "+task+" -Value x"))); code != 2 ||
			!strings.Contains(s, "rule: "+RuleAllowsLine+".") {
			t.Errorf("%s: PowerShell: exit %d: %s", mode, code, s)
		}
		for _, line := range []string{"cat " + task, "echo x > free.txt", "cp " + task + " /tmp/x.md", "sed -n 1p " + task, "echo x > work/notes.md",
			"mv free.txt work/", "rm free.txt", "git add " + task, "bonsai task move T-0002 plan --yes"} {
			if code, s := runs(t, c.dir, c.call("b1", leadType, "Bash", bash(line))); code != 0 {
				t.Errorf("%s, an agent, %s: %s", mode, line, s)
			}
		}
		for _, line := range refused {
			if code, s := runs(t, c.dir, c.call("", "", "Bash", bash(line))); code != 0 && strings.Contains(s, RuleAllowsLine) {
				t.Errorf("%s, the person's session, %s: %s", mode, line, s)
			}
		}
		// A named session of a role is an agent too.
		named := hookCall{session: sessB, agentType: leadType, tool: "Bash", input: bash("echo x > " + task)}.payload(c.dir)
		wantAnswer(t, c.dir, named, 2, RuleAllowsLine)
	}
}

// The guard's regression cases for a task file reached under a name the line does not spell out: each must be refused,
// or a builder could change what its own task grants.
func TestAnAgentReachesNoTaskFileIndirectly(t *testing.T) {
	c := newCrew(t, "running", "todo")
	c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	// The copied folder stands outside the project, as a line before could have made it.
	src := filepath.ToSlash(t.TempDir())
	writeFile(t, filepath.Join(filepath.FromSlash(src), "work", "tasks", "T-0001-first.md"), "text\n")
	writeFile(t, filepath.Join(filepath.FromSlash(src), ".bonsai", "local", "x"), "text\n")
	// Folders whose listing by name is not what the shell would copy.
	for _, f := range []string{"x.txt", "x(work)", "Wx.txt", "g[1]/one.txt", "g1/work/tasks/T-0001-first.md", "up/one.txt"} {
		writeFile(t, filepath.Join(filepath.FromSlash(src), filepath.FromSlash(f)), "text\n")
	}
	for i := 0; i <= maxHeld; i++ {
		writeFile(t, filepath.Join(filepath.FromSlash(src), "many", fmt.Sprintf("%d.txt", i)), "")
	}
	writeFile(t, filepath.Join(c.dir, "dist", "app.js"), "text\n")
	for _, group := range []struct {
		why, tool, rule string
		lines           []string
	}{
		{"a folder copied from above the task folder", "Bash", RuleAllowsLine, []string{
			"cp -r " + src + "/work .", "cp -rT " + src + "/work work", "cp -a " + src + "/work/. work/", "cp -r -t . " + src + "/work",
			"cp -r /tmp/not-made-yet/work .", "cp -r " + src + "/w* .", "cp -r " + src + "/work/. work", "cp -r /tmp/not-made-yet/. work",
			"cp -r " + src + "/[!x]* .", "cp -r " + src + "/*(work) .", "cp -r " + src + "/g[1]/* .", "cp -r " + src + "/up/../up/* .", "cp -r " + src + "/many/* .",
			"cd \"$ELSEWHERE\" && cp -r dist/* .", "cd -P /tmp/x/link/.. && cp -r * " + filepath.ToSlash(c.dir), "f() { cp -r dist/* .; }; f",
			"env -C . cp -r dist/* .", "bash -c 'cp -r dist/* .'", "mkdir -p dist/work && cp -r dist/* .", "(cp -r dist/* .)",
			"cp -r --parents work/. .", "cp -r $(mkdir -p dist/work) dist/* .", "cp -r dist/* . <<E\n$(mkdir -p dist/work)\nE", "cp -r dist/* . & mkdir -p dist/work",
			"cp -r dist/* . | mkdir -p dist/work", "cd " + src + " && cp -r --parents work/. " + filepath.ToSlash(c.dir), "cp -r /tmp/not-made-yet/* .",
			"cd " + src + " && cp --parents work/tasks/T-0001-first.md " + filepath.ToSlash(c.dir)}},
		{"a folder copied from above the task folder", "PowerShell", RuleAllowsLine, []string{"Copy-Item -Recurse " + src + "/work .",
			"Copy-Item -Recurse " + src + "/w* .", "Copy-Item -Recurse " + src + "/W* .", "xcopy.exe C:/not-made-yet work /s"}},
		{"a glob that names a task file", "Bash", RuleAllowsLine, []string{
			"sed -i s/a/b/ work/*/T-0001-first.md", "sed -i s/a/b/ work/t?sks/T-0001-first.md", "sed -i s/a/b/ */*/*.md", "sed -i s/a/b/ **/*.md",
			"sed -i s/a/b/ work/@(tasks|x)/T-0001-first.md", "sed -i s/a/b/ work/[[:alpha:]]asks/T-0001-first.md",
			"echo x > work/ta*/T-0001-first.md", "mv free.txt work/t*/T-0001-first.md"}},
		{"a glob that names a task file", "PowerShell", RuleAllowsLine, []string{"Set-Content -Path work/t*/T-0001-first.md -Value x"}},
		{"a link made to a task file, to write through later", "Bash", RuleAllowsLine, []string{
			"ln work/tasks/T-0001-first.md /tmp/h.md", "ln -s ../work/tasks/T-0001-first.md docs/l.md", "cp -l work/tasks/T-0001-first.md /tmp/h.md"}},
		{"a link made to a task file, to write through later", "PowerShell", RuleAllowsLine, []string{
			"New-Item -ItemType HardLink -Path C:/tmp/h.md -Target work/tasks/T-0001-first.md",
			"cmd /c mklink /h h.md work/tasks/T-0001-first.md"}},
		{"another commit's copy of a task file, put back by git", "Bash", RuleAllowsLine, []string{
			"git checkout other -- work/tasks/T-0001-first.md", "git checkout other work/tasks/T-0001-first.md", "git checkout other -- work/tasks",
			"git restore -s other work/tasks/T-0001-first.md", "git restore --source=other -- 'work/*'", "git -C work checkout other -- tasks",
			"git -C work checkout other -- :/work/tasks",
			"git checkout other -- ':(glob)work/tasks/*.md'", "git checkout other -- ':(icase)WORK/tasks'"}},
		{"Bonsai's own files, by a folder copy or a glob", "Bash", RuleBonsaiFiles, []string{
			"cp -r " + src + "/.bonsai .", "cp -a " + src + "/. .", "sed -i s/a/b/ .bonsai/loc*/x", "sed -i s/a/b/ .bonsai/*/agents/*/*.state"}},
	} {
		for _, line := range group.lines {
			if code, s := runs(t, c.dir, c.call("b1", leadType, group.tool, bash(line))); code != 2 || !strings.Contains(s, "rule: "+group.rule+".") {
				t.Errorf("%s, %s, %s: exit %d: %s", group.why, group.tool, line, code, s)
			}
			if code, s := runs(t, c.dir, c.call("", "", group.tool, bash(line))); code != 0 {
				t.Errorf("the person's session, %s: exit %d: %s", line, code, s)
			}
		}
	}
}

// The task-folder checks read copies, globs, links and git's put-backs, which a builder uses all day elsewhere.
func TestEverydayShellLinesPass(t *testing.T) {
	c := newCrew(t, "running", "todo")
	for _, f := range []string{"testdata/x/one.txt", "dist/app.js", "src/pkg/main.go", "src/pkg/main_test.go", "docs/guide.md", "work/runs/R-1.md"} {
		writeFile(t, filepath.Join(c.dir, filepath.FromSlash(f)), "text\n")
	}
	c.spawn("", "", "b1", leadType, "Your brief is "+c.brief("lead@T-0001")+".")
	for tool, lines := range map[string][]string{
		"Bash": {
			"cp -r testdata/x .", "cp -r testdata/x src", "cp -r testdata/x/. src/pkg/", "cp -a dist /tmp/out", "cp -r dist/* /tmp/out/",
			"cp src/pkg/*.go /tmp/out/", "cp docs/guide.md .", "cp docs/*.md /tmp/out/", "cp -r work/tasks /tmp/kept", "cp -r . /tmp/kept",
			"cp -r dist/* .", "cp -r dist/* . && go test ./...", "cp -r dist/. .", "cp -r testdata/x/* .",
			"cp --parents src/pkg/main.go /tmp/out", "cp /tmp/x/notes.md work/runs/", "cp -r /tmp/x/pics docs/", "install -m 755 dist/app.js /tmp/out/app",
			"mv dist/app.js src/", "mv dist/* src/", "mv dist/* .", "mv docs/guide.md docs/manual.md", "mv src/pkg src/lib",
			"sed -i s/a/b/ src/pkg/*.go", "sed -i s/a/b/ src/**/*.go", "sed -i s/a/b/ */*/*.go", "sed -i s/a/b/ docs/*.md", "sed -i s/a/b/ *.md",
			"sed -i s/a/b/ work/runs/*.md", "touch src/pkg/new.go", "tee docs/log.md < /dev/null", "echo x > work/runs/R-2.md", "echo x >> docs/guide.md",
			"rm -r dist", "rm src/pkg/main_test.go", "rm -rf /tmp/out", "mkdir -p work/plans",
			"ln -s ../docs/guide.md src/guide.md", "ln -s /tmp/x data", "ln docs/guide.md docs/same.md",
			"cat work/tasks/*.md", "grep -rn running work/tasks", "grep -l running work/tasks/*.md", "ls work/*/",
			"git add -A", "git add work/tasks/*.md", "git commit -m x", "git commit -am x", "git status --short", "git diff HEAD -- work/tasks",
			"git checkout -- .", "git checkout -- src/pkg/main.go", "git checkout src/pkg", "git checkout -b other", "git checkout main", "cd work && git checkout tasks",
			"git checkout HEAD~1 -- docs/guide.md", "git restore .", "git restore src/pkg/main.go", "git restore --staged work/tasks/T-0001-first.md",
			"git switch -c other", "git stash", "git stash pop", "git reset --hard HEAD", "git rebase main", "git merge other",
			"go build -o /tmp/out/app ./src/...", "go test ./...", "gofmt -w src/pkg/main.go",
		},
		"PowerShell": {
			"Copy-Item -Recurse testdata/x src", "Copy-Item docs/guide.md docs/two.md", "Copy-Item -Recurse dist C:/out", "Copy-Item -Recurse dist/* .", "Move-Item dist/app.js src/",
			"Set-Content -Path docs/guide.md -Value x", "Remove-Item -Recurse dist", "Get-Content work/tasks/*.md",
			"New-Item -ItemType Directory -Path work/plans", "New-Item -ItemType SymbolicLink -Path data -Target docs",
		},
	} {
		for _, line := range lines {
			if code, s := runs(t, c.dir, c.call("b1", leadType, tool, bash(line))); code != 0 {
				t.Errorf("%s, %s: exit %d: %s", tool, line, code, s)
			}
		}
	}
}
