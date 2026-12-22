package rung0

// Rung 0 and a task's status and lane lines (Bonsai 1.2.0, plan P-T-6039 stage 3): held in every mode, as a bug's
// status line. A branch changing them is refused (status-line, lane-line) in agents mode too; on the base they are
// bonsai task's own (it writes the main checkout's task files, each move logged): agents mode passes them, as the
// tables and the bugs; command mode refuses them until they are committed, its next step the commit.

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/guard"
	"github.com/LastStep/Bonsai/internal/testpack"
	"github.com/LastStep/Bonsai/internal/workspace"
)

// The next steps of a refused line: a task's and a bug's commands hold in every mode, a pack document's status line is
// command mode's.
const (
	taskNeeds    = "a revert: a task's status and lane lines change only by bonsai task move and bonsai task lane, in the main checkout"
	bugNeeds     = "a revert: a bug's status changes only by bonsai bug, in the main checkout"
	commandNeeds = "a revert: in command mode the workspace's status command makes this change"
)

func TestTheNextStepOfARefusedLineInEachMode(t *testing.T) {
	const task, bug = "work/tasks/T-0903-todo.md", "work/bugs/BUG-001.md"
	for _, mode := range []string{"agents", "command"} {
		for name, c := range map[string]struct{ path, before, after, want string }{
			"a task's status": {task, taskMD("T-0903", "todo", ""), taskMD("T-0903", "plan", ""), taskNeeds},
			"a task's lane": {task, taskMD("T-0903", "todo", ""),
				strings.Replace(taskMD("T-0903", "todo", ""), "lane: light", "lane: full", 1), taskNeeds},
			"a bug's status": {bug, bugMD("open"), bugMD("fixed"), bugNeeds},
		} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				f := newProject(t, map[string]string{c.path: c.before})
				if mode == "command" {
					md, err := workspace.MachineDir(f.home, f.main)
					if err != nil {
						t.Fatal(err)
					}
					write(t, md, workspace.MachineSettingsFile, `{"status_writes": "command", "status_command": "studio-move"}`)
				}
				wt := f.worktree(t)
				write(t, wt, c.path, c.after)
				commit(t, wt, "a hand move")
				o := f.climb(t, wt, "T-0901")
				if len(o.Refused) != 1 || o.Refused[0].Needs != c.want {
					t.Fatalf("refused %+v", o.Refused)
				}
			})
		}
	}
	// A pack document's status line, and the refusals only command mode makes.
	for _, rule := range []string{guard.RuleStatusLine, guard.RuleTaskOutsideMain, guard.RuleGrantPersonOnly,
		guard.RuleOutsideLabel, guard.RuleBadFormat} {
		if r := refusal("work/plans/P-0001.md", guard.Decision{Rule: rule}, guard.NamedGrants{}); r.Needs != commandNeeds {
			t.Errorf("%s: %s", rule, r.Needs)
		}
	}
}

func TestATasksLinesInEveryMode(t *testing.T) {
	const task = "work/tasks/T-0903-todo.md"
	t.Run("status on a branch, agents mode", func(t *testing.T) {
		f := newProject(t, map[string]string{task: taskMD("T-0903", "todo", "")})
		wt := f.worktree(t)
		write(t, wt, task, taskMD("T-0903", "plan", ""))
		commit(t, wt, "a hand move")
		if got := refusedRules(f.climb(t, wt, "T-0901")); got[task] != guard.RuleStatusLine {
			t.Fatalf("refused %v", got)
		}
	})
	t.Run("lane on a branch, agents mode", func(t *testing.T) {
		f := newProject(t, map[string]string{task: taskMD("T-0903", "todo", "")})
		wt := f.worktree(t)
		write(t, wt, task, strings.Replace(taskMD("T-0903", "todo", ""), "lane: light", "lane: full", 1))
		commit(t, wt, "a hand lane")
		if got := refusedRules(f.climb(t, wt, "T-0901")); got[task] != guard.RuleLaneLine {
			t.Fatalf("refused %v", got)
		}
	})
	t.Run("a body edit on a branch", func(t *testing.T) {
		f := newProject(t, map[string]string{task: taskMD("T-0903", "todo", "")})
		wt := f.worktree(t)
		write(t, wt, task, taskMD("T-0903", "todo", "")+"More words.\n")
		commit(t, wt, "words")
		if o := f.climb(t, wt, "T-0901"); len(o.Refused) != 0 {
			t.Fatalf("a body edit is refused: %s", o.Reason)
		}
	})
	t.Run("on the base: bonsai task's own", func(t *testing.T) {
		f := newProject(t, map[string]string{task: taskMD("T-0903", "todo", "")})
		write(t, f.main, task, taskMD("T-0903", "plan", ""))
		if o := f.climb(t, f.main, "T-0901"); len(o.Refused) != 0 {
			t.Fatalf("a move on the base is refused: %s", o.Reason)
		}
	})
}

// In command mode a task's move on the base is refused until it is committed, and with an upstream until the base is
// pushed; rung 0's next step says exactly that and never to undo the move, and doing it clears the rung. A branch's
// refusal, and every other path's, still names the revert.
func TestATasksMoveOnTheBaseInCommandMode(t *testing.T) {
	const task = "work/tasks/T-0902-todo.md"
	setup := func(t *testing.T) *fx {
		f := newProject(t, nil)
		md, err := workspace.MachineDir(f.home, f.main)
		if err != nil {
			t.Fatal(err)
		}
		write(t, md, workspace.MachineSettingsFile, `{"status_writes": "command", "status_command": "studio-move"}`)
		return f
	}
	// moved holds a refusal of the task's line alone: its rule, and a next step that commits and undoes nothing.
	moved := func(t *testing.T, o Outcome, rule string, words ...string) {
		t.Helper()
		red(t, o, append(words, "next: a task's status or lane line on the base needs the move committed")...)
		if len(o.Refused) != 1 || o.Refused[0].Path != task || o.Refused[0].Rule != rule {
			t.Fatalf("refused %+v", o.Refused)
		}
		for _, w := range []string{"revert", "git checkout", "restore"} {
			if strings.Contains(o.Reason+o.Refused[0].Needs+o.Revert, w) {
				t.Errorf("the next step undoes the move (%s):\n%s\n%s\n%s", w, o.Reason, o.Refused[0].Needs, o.Revert)
			}
		}
	}
	t.Run("no upstream: the commit clears it", func(t *testing.T) {
		f := setup(t)
		write(t, f.main, task, taskMD("T-0902", "plan", ""))
		moved(t, f.climb(t, f.main, "T-0901"), guard.RuleStatusLine, "with no upstream")
		commit(t, f.main, "the move")
		green(t, f.climb(t, f.main, "T-0901"), 0)
	})
	t.Run("a lane line", func(t *testing.T) {
		f := setup(t)
		write(t, f.main, task, strings.Replace(taskMD("T-0902", "todo", ""), "lane: light", "lane: full", 1))
		moved(t, f.climb(t, f.main, "T-0901"), guard.RuleLaneLine, "with no upstream")
	})
	t.Run("an upstream: the push clears it, the commit alone does not", func(t *testing.T) {
		f := setup(t)
		origin := filepath.Join(f.tmp, "origin.git")
		testpack.Git(t, f.tmp, "init", "-q", "--bare", origin)
		testpack.Git(t, f.main, "remote", "add", "origin", origin)
		testpack.Git(t, f.main, "push", "-q", "-u", "origin", "main")
		write(t, f.main, task, taskMD("T-0902", "plan", ""))
		moved(t, f.climb(t, f.main, "T-0901"), guard.RuleStatusLine, "the move committed and the base pushed", "until its upstream holds them")
		commit(t, f.main, "the move")
		moved(t, f.climb(t, f.main, "T-0901"), guard.RuleStatusLine, "the move committed and the base pushed", "until its upstream holds them")
		testpack.Git(t, f.main, "push", "-q", "origin", "main")
		green(t, f.climb(t, f.main, "T-0901"), 0)
	})
	t.Run("beside another refused path, and a deleted task: those still revert", func(t *testing.T) {
		f := setup(t)
		write(t, f.main, "work/tasks/T-0905-gone.md", taskMD("T-0905", "todo", ""))
		commit(t, f.main, "T-0905")
		remove(t, f.main, "work/tasks/T-0905-gone.md")
		write(t, f.main, task, taskMD("T-0902", "plan", ""))
		o := f.climb(t, f.main, "T-0901")
		red(t, o, "needs the move committed", "; for the other paths: revert each path to the base's copy (git checkout HEAD -- <path>")
		needs := map[string]string{}
		for _, r := range o.Refused {
			needs[r.Path] = r.Needs
		}
		if !strings.HasPrefix(needs[task], "the move committed") || !strings.HasPrefix(needs["work/tasks/T-0905-gone.md"], "a revert") || o.Revert == "" {
			t.Errorf("needs %v, revert %q", needs, o.Revert)
		}
	})
	t.Run("on a branch: unchanged", func(t *testing.T) {
		f := setup(t)
		wt := f.worktree(t)
		write(t, wt, task, taskMD("T-0902", "plan", ""))
		commit(t, wt, "a hand move")
		o := f.climb(t, wt, "T-0901")
		red(t, o, "next: revert each path to the base's copy")
		if len(o.Refused) != 1 || o.Refused[0].Needs != taskNeeds || o.Revert == "" {
			t.Errorf("refused %+v, revert %q", o.Refused, o.Revert)
		}
	})
}
