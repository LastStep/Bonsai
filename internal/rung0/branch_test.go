package rung0

import (
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/testpack"
)

func onBranch(id, status, branch string) string {
	return strings.Replace(taskMD(id, status, `["assets/`+id+`/**"]`), "labels:\n", "labels:\n  bonsai.branch: "+branch+"\n", 1)
}

// The worktree's branch is "task" (helpers_test.go).
func TestAnotherTasksBranch(t *testing.T) {
	for _, tt := range []struct {
		name  string
		tasks map[string]string
		named string
		red   string
	}{
		{"another open task's", map[string]string{"T-0901": onBranch("T-0901", "running", "mine"), "T-0902": onBranch("T-0902", "running", "task")}, "T-0901", "T-0902"},
		{"the named one has no branch", map[string]string{"T-0901": taskMD("T-0901", "running", ""), "T-0902": onBranch("T-0902", "verify", "task")}, "T-0901", "T-0902"},
		{"two others'", map[string]string{"T-0901": taskMD("T-0901", "running", ""), "T-0902": onBranch("T-0902", "todo", "task"), "T-0903": onBranch("T-0903", "blocked", "task")}, "T-0901", "T-0902, T-0903"},
		{"a format-0 task's", map[string]string{"T-0901": taskMD("T-0901", "running", ""), "T-0902": "---\nid: T-0902\ntitle: Old\nstatus: running\nworktree: task\n---\n"}, "T-0901", "T-0902"},
		{"shared by both", map[string]string{"T-0901": onBranch("T-0901", "running", "task"), "T-0902": onBranch("T-0902", "running", "task")}, "T-0901", ""},
		{"the named one's own", map[string]string{"T-0901": onBranch("T-0901", "running", "task"), "T-0902": onBranch("T-0902", "running", "other")}, "T-0901", ""},
		{"nobody's", map[string]string{"T-0901": onBranch("T-0901", "running", "mine"), "T-0902": onBranch("T-0902", "running", "other")}, "T-0901", ""},
		{"a done task's", map[string]string{"T-0901": taskMD("T-0901", "running", ""), "T-0902": onBranch("T-0902", "done", "task")}, "T-0901", ""},
		{"a cut task's", map[string]string{"T-0901": taskMD("T-0901", "running", ""), "T-0902": onBranch("T-0902", "cut", "task")}, "T-0901", ""},
		{"no task named", map[string]string{"T-0901": taskMD("T-0901", "todo", ""), "T-0902": onBranch("T-0902", "running", "task")}, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newProject(t, nil)
			wt := f.worktree(t)
			// Only the main checkout's task files say whose branch it is: these are not committed, so bonsai check in the
			// worktree does not judge them.
			remove(t, f.main, "work/tasks/T-0901-the-task.md")
			remove(t, f.main, "work/tasks/T-0902-todo.md")
			for id, md := range tt.tasks {
				write(t, f.main, "work/tasks/"+id+"-x.md", md)
			}
			o := f.climb(t, wt, tt.named)
			if tt.red == "" {
				green(t, o, 0)
				return
			}
			red(t, o, `this branch, "task", is the bonsai.branch of `+tt.red+" and not of the named task T-0901; next: climb with --task")
			if !strings.Contains(o.Check, `the branch "task" is `+tt.red+"'s, not T-0901's: climb with --task") {
				t.Errorf("the next step: %q", o.Check)
			}
		})
	}
}

func TestABranchThatIsNotAnotherTasksToJudge(t *testing.T) {
	f := newProject(t, map[string]string{"work/tasks/T-0902-todo.md": onBranch("T-0902", "running", "main")})
	green(t, f.climb(t, f.main, "T-0901"), 0)
	wt := f.worktree(t)
	write(t, f.main, "work/tasks/T-0902-todo.md", onBranch("T-0902", "running", "task"))
	red(t, f.climb(t, wt, "T-0901"), "T-0902")
	// The named task has a branch and T-0903 none, so a detached HEAD's empty name would match T-0903's.
	write(t, f.main, "work/tasks/T-0901-the-task.md", onBranch("T-0901", "running", "mine"))
	write(t, f.main, "work/tasks/T-0903-x.md", taskMD("T-0903", "running", ""))
	testpack.Git(t, wt, "checkout", "-q", "--detach")
	green(t, f.climb(t, wt, "T-0901"), 0)
}

func TestAStageOnAnothersBranchPasses(t *testing.T) {
	f := newProject(t, map[string]string{"work/tasks/T-0902-todo.md": onBranch("T-0902", "running", "stage-1"),
		"work/tasks/T-0901-the-task.md": onBranch("T-0901", "running", "task")})
	testpack.Git(t, f.main, "branch", "stage-1")
	wt := f.worktree(t)
	testpack.Git(t, wt, "reset", "-q", "--hard", "stage-1")
	write(t, wt, "src/main.txt", "the second stage\n")
	commit(t, wt, "stage 2")
	green(t, f.climb(t, wt, "T-0901"), 1)
}

func TestATaskFileThatDoesNotParseIsSaid(t *testing.T) {
	f := newProject(t, nil)
	wt := f.worktree(t)
	write(t, f.main, "work/tasks/T-0903-broken.md", "---\nid: [\n---\n")
	o := f.climb(t, wt, "T-0901")
	green(t, o, 0)
	if !strings.Contains(o.Reason, "work/tasks/T-0903-broken.md") {
		t.Errorf("the reason: %q", o.Reason)
	}
}
