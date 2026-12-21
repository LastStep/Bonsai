package rung0

// Rung 0 and a task's status and lane lines (Bonsai 1.2.0, plan P-T-6039 stage 3): held in every mode, as a bug's
// status line. A branch changing them is refused (status-line, lane-line) in agents mode too; on the base they are
// bonsai task's own (it writes the main checkout's task files, each move logged), as the tables and the bugs are.

import (
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/guard"
)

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
