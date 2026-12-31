package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/testpack"
)

// A step is "commit", "lane <name>", or a status with the error word its move is refused with, none for a move written.
func (c *cli) steps(rel string, steps ...string) {
	c.t.Helper()
	for i, s := range steps {
		if s == "commit" {
			c.commit("step")
			continue
		}
		word, want, _ := strings.Cut(s, " ")
		args := []string{"move", "T-0901", word, "--yes"}
		if word == "lane" {
			args, want = []string{"lane", "T-0901", want, "--yes"}, ""
		}
		if word == "blocked" {
			args = append(args, "--why", "waits on the schema")
		}
		before := c.read(rel)
		code, d := c.taskJSON(args...)
		if errCode(d) != want || (want == "") != (code == 0) {
			c.t.Fatalf("step %d of %q, %q: %d %q (%+v)", i, steps, s, code, errCode(d), d.Error)
		}
		if want == "" {
			continue
		}
		if c.read(rel) != before {
			c.t.Fatalf("step %d of %q, %q: a refused move wrote the file", i, steps, s)
		}
		preview := args[:3:3]
		if word == "blocked" {
			preview = append(preview, "--why", "waits on the schema")
		}
		if code, p := c.taskJSON(preview...); code != 4 || errCode(p) != want {
			c.t.Fatalf("step %d of %q, %q: the preview gives %d %q", i, steps, s, code, errCode(p))
		}
	}
}

// Every way an approval from before a step back was once carried past it, and the everyday orders that must still pass.
func TestNoOldApprovalRestartsATask(t *testing.T) {
	for _, k := range []struct {
		name, status, lane string
		steps              []string
	}{
		{"cut never committed", "approved", "full", []string{"cut", "todo commit-first", "plan commit-first"}},
		{"cut committed, the way back not", "approved", "full", []string{"cut", "commit", "todo", "blocked commit-first", "approved commit-first", "running commit-first"}},
		{"every move committed", "approved", "full", []string{"cut", "commit", "todo", "commit", "blocked", "commit", "running approve-first", "verify approve-first",
			"done approve-first", "approved", "commit", "running", "commit", "verify", "done"}},
		{"back to plan, straight to running", "approved", "full", []string{"cut", "commit", "plan", "commit", "running approve-first"}},
		{"no cut: todo then blocked", "approved", "full", []string{"todo", "blocked commit-first", "commit", "blocked", "running approve-first"}},
		{"no cut: from running by plan", "approved", "full", []string{"running", "commit", "plan", "blocked commit-first", "todo", "blocked commit-first"}},
		{"a light lane made full after the step back", "approved", "light", []string{"todo", "lane full", "blocked commit-first", "running commit-first"}},
		{"a light lane, held before it is made full", "approved", "light", []string{"todo", "blocked commit-first", "commit", "blocked", "lane full", "running approve-first"}},
		{"no lane, the same", "running", "", []string{"todo", "running commit-first", "cut", "todo commit-first", "commit", "todo", "running commit-first", "commit", "running"}},
		{"todo, plan and approved in one go", "todo", "full", []string{"plan", "approved", "running"}},
		{"a light task in one go, back to todo among it", "todo", "light", []string{"running", "verify", "todo", "running", "verify", "done"}},
		{"cut from a step back not committed", "running", "light", []string{"todo", "cut", "commit", "plan", "todo", "plan"}},
	} {
		t.Run(k.name, func(t *testing.T) {
			c := newCLI(t)
			rel := c.moveCase(k.status, k.lane)
			c.steps(rel, k.steps...)
		})
	}
}

// What commit-first asks for is enough: after it, check finds neither word on the revived task.
func TestABroughtBackTaskHasNoFinding(t *testing.T) {
	for _, k := range []struct {
		lane  string
		steps []string
	}{
		{"light", []string{"commit", "todo", "running commit-first", "commit", "running"}},
		{"full", []string{"commit", "plan", "approved commit-first", "commit", "approved", "commit", "running"}},
	} {
		c := newCLI(t)
		rel := c.moveCase("approved", k.lane)
		c.steps(rel, append([]string{"cut"}, k.steps...)...)
		for _, when := range []string{"in the working tree", "committed"} {
			if when == "committed" {
				c.commit("the last move")
			}
			f, _ := c.checkWords()
			if got := append(with(f, "task-moved-out"), with(f, "approve-first")...); len(got) != 0 {
				t.Errorf("lane %s, %s: %v", k.lane, when, got)
			}
		}
	}
}

// A history no bonsai task move writes: the cut itself ends the approval.
func TestCheckFindsAnApprovalFromBeforeACut(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("approved", "full")
	for _, s := range [][2]string{{"approved", "cut"}, {"cut", "running"}} {
		c.write(rel, strings.Replace(c.read(rel), "status: "+s[0], "status: "+s[1], 1))
		c.commit(s[1])
	}
	f, _ := c.checkWords()
	if got := with(f, "approve-first"); len(got) != 1 || !strings.Contains(got[0], "since it last read cut") {
		t.Errorf("approve-first: %v", f)
	}
	if got := with(f, "task-moved-out"); len(got) != 1 || !strings.Contains(got[0], "cut to running in commit") {
		t.Errorf("task-moved-out: %v", f)
	}
}

// The day a cut task first started stays, and so does every byte but the two lines.
func TestTaskBackFromCutChangesTwoLines(t *testing.T) {
	const file = "---\nformat: bonsai.task/1   # fields\nid: T-0901\ntitle: \"A task: its comments kept\"   # a title\nstatus: cut\nlane: LANE   # a lane\n" +
		"done_when: []\ndepends_on: []\nblocked_by: null   # nothing\ncreated: 2026-12-01\nstarted: 2026-12-02   # a day\nfinished: FINISHED\nlabels: {}\n---\n\nstatus: cut\n"
	for _, lane := range []string{"null", "light", "full"} {
		for _, to := range []string{"todo", "plan"} {
			for _, finished := range []string{"2026-12-03", "null"} {
				for _, eol := range []string{"\n", "\r\n"} {
					c := newCLI(t)
					c.declaring()
					before := strings.NewReplacer("LANE", lane, "FINISHED", finished, "\n", eol).Replace(file)
					const rel = "work/tasks/T-0901-x.md"
					c.write(rel, before)
					c.commit("a cut task")
					code, d := c.taskJSON("move", "T-0901", to, "--yes")
					if code != 0 {
						t.Fatalf("lane %s, to %s, %q: %d %+v", lane, to, eol, code, d.Error)
					}
					want := strings.Replace(strings.Replace(before, "status: cut", "status: "+to, 1), "finished: "+finished, "finished: null", 1)
					if got := c.read(rel); got != want {
						t.Errorf("lane %s, to %s:\n%q\nwant\n%q", lane, to, got, want)
					}
				}
			}
		}
	}
}

func TestTaskBackFromCutIsAPersons(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("cut", "full")
	inAgentSession(t)
	for _, to := range []string{"todo", "plan"} {
		code, d := c.taskJSON("move", "T-0901", to, "--by", "orchestrator", "--yes")
		if code != 4 || errCode(d) != "person-only" || d.Error.Next.Who != "person" {
			t.Errorf("to %s by an agent: %d %+v", to, code, d.Error)
		}
	}
	if !strings.Contains(c.read(rel), "status: cut") {
		t.Fatal("an agent brought a cut task back")
	}
	code, d := c.taskJSON("move", "T-0901", "plan", "--via", "chat", "--words", "bring it back", "--yes")
	if code != 0 || !strings.Contains(c.read(rel), "status: plan") {
		t.Fatalf("by the person's words: %d %+v", code, d.Error)
	}
	if recs := c.taskRecords(); len(recs) != 1 || recs[0]["reason"] != "cut to plan; words: bring it back" {
		t.Errorf("the log: %v", recs)
	}
}

func TestWhatACutOrDoneTaskStillRefuses(t *testing.T) {
	for from, refused := range map[string][]string{
		"cut":  {"approved", "running", "verify", "blocked", "done", "cut"},
		"done": {"todo", "plan", "approved", "running", "verify", "blocked", "done", "cut"},
	} {
		c := newCLI(t)
		c.moveCase(from, "light")
		for _, to := range refused {
			code, d := c.taskJSON("move", "T-0901", to, "--why", "x", "--yes")
			if code != 4 || errCode(d) != "transition" {
				t.Errorf("%s to %s: %d %+v", from, to, code, d.Error)
			}
			if from == "cut" && !strings.Contains(d.Error.Next.Do, "it may move to todo, plan") {
				t.Errorf("%s to %s, the next step: %s", from, to, d.Error.Next.Do)
			}
		}
		for _, lane := range []string{"full", "none"} {
			if code, d := c.taskJSON("lane", "T-0901", lane, "--yes"); code != 4 || errCode(d) != "transition" {
				t.Errorf("%s, lane to %s: %d %+v", from, lane, code, d.Error)
			}
		}
	}
}

// commit-first with no history to read: a cut is refused, since nothing shows it; a new task is not, since it has no
// step back to miss.
func TestCommitFirstWithNoCopyAtHead(t *testing.T) {
	c := newCLI(t)
	c.moveCase("todo", "light")
	other := c.task("T-0902", "todo", "light", "")
	if code, d := c.taskJSON("move", "T-0902", "running", "--yes"); code != 0 {
		t.Fatalf("a task never committed: %d %+v", code, d.Error)
	}
	if code, d := c.taskJSON("move", "T-0902", "cut", "--yes"); code != 0 {
		t.Fatalf("cut, never committed: %d %+v", code, d.Error)
	}
	code, d := c.taskJSON("move", "T-0902", "todo", "--yes")
	if code != 4 || errCode(d) != "commit-first" || d.Error.Next.Who != "agent" || !strings.Contains(d.Error.Next.Do, "commit "+other) ||
		!strings.Contains(d.Error.Message, "holds no copy of its file") {
		t.Fatalf("back from a cut never committed: %d %+v", code, d.Error)
	}
	c.commit("the cut")
	if code, d := c.taskJSON("move", "T-0902", "todo", "--yes"); code != 0 {
		t.Fatalf("back once the cut is committed: %d %+v", code, d.Error)
	}
}

// The main checkout's last commit is what counts, not the worktree's the command runs in; a shallow clone holds one too.
func TestCommitFirstReadsTheMainCheckout(t *testing.T) {
	c := newCLI(t)
	rel := c.moveCase("todo", "light")
	wt := filepath.Join(c.tmp, "wt")
	testpack.Git(t, c.root, "worktree", "add", "-q", wt, "-b", "side")
	c.steps(rel, "cut", "commit")
	t.Chdir(wt)
	c.steps(rel, "todo", "running commit-first")
	if b, err := os.ReadFile(filepath.Join(wt, filepath.FromSlash(rel))); err != nil || !strings.Contains(string(b), "status: todo") {
		t.Fatalf("the worktree's copy: %v\n%s", err, b)
	}
	t.Chdir(c.root)
	url := filepath.ToSlash(c.root)
	if !strings.HasPrefix(url, "/") {
		url = "/" + url // a Windows path: file:///C:/...
	}
	shallow := filepath.Join(c.tmp, "shallow")
	testpack.Git(t, c.tmp, "clone", "-q", "--depth", "1", "--", "file://"+url, shallow)
	t.Chdir(shallow)
	if code, d := c.taskJSON("move", "T-0901", "todo", "--yes"); code != 0 {
		t.Fatalf("in a shallow clone, the cut committed: %d %+v", code, d.Error)
	}
	if code, d := c.taskJSON("move", "T-0901", "running", "--yes"); code != 4 || errCode(d) != "commit-first" {
		t.Fatalf("in a shallow clone, the way back not committed: %d %+v", code, d.Error)
	}
}
