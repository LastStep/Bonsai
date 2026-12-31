package main

// The task checks of Bonsai 1.2.0 (plan P-T-6039, stage 2; internal/engine/checktasks.go): a case for each of their
// words, added to TestCheckTable's table, and the bounds the plan sets, each on a project of its own: moves out of
// done or cut before the first lock commit never count, task dates are judged only on tasks moved after the first
// commit whose lock reads written_by 1.2.0 or later (a pre-release counting), a change in the working tree counts as a
// move, a format-0 task's dates are never judged (its other fields are), and update writes a lock an older Bonsai wrote, saying why in its preview.

import (
	"regexp"
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/schema"
	"github.com/LastStep/Bonsai/internal/testpack"
)

func init() {
	for word, setup := range taskCheckCases {
		checkCases[word] = setup
	}
}

// taskWith writes a format-1 task as task does, then sets each field given ("depends_on": "[T-0902]"); "labels" is
// task's labels argument.
func (c *cli) taskWith(id, status string, fields map[string]string) string {
	c.t.Helper()
	rel := c.task(id, status, "", fields["labels"])
	text := c.read(rel)
	for k, v := range fields {
		if k == "labels" {
			continue
		}
		re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(k) + `:.*$`)
		if !re.MatchString(text) {
			c.t.Fatalf("the task has no %s line", k)
		}
		text = re.ReplaceAllLiteralString(text, k+": "+v)
	}
	c.write(rel, text)
	return rel
}

// writtenBy sets the lock's written_by, as a Bonsai of that version would have written it.
func (c *cli) writtenBy(v string) {
	c.t.Helper()
	re := regexp.MustCompile(`"written_by": "[^"]*"`)
	lock := c.read(".bonsai/lock.json")
	if !re.MatchString(lock) {
		c.t.Fatalf("the lock has no written_by:\n%s", lock)
	}
	c.write(".bonsai/lock.json", re.ReplaceAllLiteralString(lock, `"written_by": "`+v+`"`))
}

// priorityPack is a fixture pack declaring bonsai.priority as base 1.2.0 does.
func priorityPack(t *testing.T, tmp string) (string, []string) {
	t.Helper()
	return testpack.Fixture(t, tmp, "prio", map[string]string{
		".claude-plugin/plugin.json": `{"name": "prio", "description": "A fixture pack."}` + "\n",
		"bonsai/pack.yaml":           "format: bonsai.pack/1\nid: prio\nversion: \"0.1.0\"\nfiles: []\nhooks: []\ndeny: []\n",
		"bonsai/labels.yaml": "format: bonsai.labels/1\nnamespace: bonsai\nversion: 1\nlabels:\n  - name: bonsai.priority\n    kind: choice\n" +
			"    values: [now, next, later, parked]\n    items: null\n    pattern: null\n    max: null\n    kinds: [\"task\"]\n    set_by: agent\n" +
			"    grants: false\n    description: \"What matters most.\"\n",
	})
}

// taskCheckCases make a project where check finds each task word.
var taskCheckCases = map[string]func(c *cli){
	"task-blocked-why": func(c *cli) { c.link(); c.task("T-0901", "blocked", "", "") },
	"task-stamp-missing": func(c *cli) {
		c.link()
		c.commit("link")
		c.writtenBy("1.2.0")
		c.commit("the project takes Bonsai 1.2.0")
		c.taskWith("T-0901", "done", map[string]string{"started": "2026-12-01"})
		c.commit("done, with no finished day")
	},
	"task-stamp-unchecked": func(c *cli) {
		c.link()
		c.commit("link")
		c.taskWith("T-0901", "done", map[string]string{"started": "2026-12-01"})
		c.commit("done, with no finished day, before the project took 1.2.0")
	},
	"task-moved-out": func(c *cli) {
		c.link()
		c.commit("link")
		c.taskWith("T-0901", "done", map[string]string{"started": "2026-12-01", "finished": "2026-12-02"})
		c.commit("done")
		c.taskWith("T-0901", "plan", map[string]string{"started": "2026-12-01"})
		c.commit("back to plan")
	},
	"task-moved-out-unchecked": func(c *cli) {
		c.link()
		c.task("T-0901", "todo", "", "")
		c.commit("link and a task")
		shallow := c.tmp + "/shallow-moves"
		url := strings.ReplaceAll(c.root, "\\", "/")
		if !strings.HasPrefix(url, "/") {
			url = "/" + url // a Windows path: file:///C:/...
		}
		testpack.Git(c.t, c.tmp, "clone", "-q", "--depth", "1", "--", "file://"+url, shallow)
		c.t.Chdir(shallow)
	},
	"task-depends-missing": func(c *cli) {
		c.link()
		c.taskWith("T-0901", "todo", map[string]string{"depends_on": "[T-0999]"})
	},
	"task-depends-cycle": func(c *cli) {
		c.link()
		c.taskWith("T-0901", "todo", map[string]string{"depends_on": "[T-0902]"})
		c.taskWith("T-0902", "todo", map[string]string{"depends_on": "[T-0901]"})
	},
	"task-depends-cut": func(c *cli) {
		c.link()
		c.taskWith("T-0901", "todo", map[string]string{"depends_on": "[T-0902]"})
		c.taskWith("T-0902", "cut", map[string]string{"finished": "2026-12-01"})
	},
	"tasks-running-many": func(c *cli) {
		c.link()
		c.taskWith("T-0901", "running", map[string]string{"started": "2026-12-01"})
		c.taskWith("T-0902", "running", map[string]string{"started": "2026-12-01"})
	},
	"task-running-parked": func(c *cli) {
		src, shas := priorityPack(c.t, c.tmp)
		c.linkTo(src, shas[0])
		c.taskWith("T-0901", "running", map[string]string{"started": "2026-12-01", "labels": "\n  bonsai.priority: parked"})
	},
}

// checkWords runs check --json and gives each finding's and warning's code with its message, "code: message".
func (c *cli) checkWords() (findings, warnings []string) {
	c.t.Helper()
	_, out, _ := c.run("", "check", "--json")
	doc := fits(c.t, out, "check")
	for _, side := range []string{"findings", "warnings"} {
		list, _ := doc.Get(side)
		for _, f := range list.([]any) {
			fo := f.(schema.Object)
			line := fo.String("code") + ": " + fo.String("message")
			if side == "findings" {
				findings = append(findings, line)
			} else {
				warnings = append(warnings, line)
			}
		}
	}
	return findings, warnings
}

// with gives the lines of a list that start with a word.
func with(list []string, code string) []string {
	var out []string
	for _, l := range list {
		if strings.HasPrefix(l, code+": ") {
			out = append(out, l)
		}
	}
	return out
}

func TestTaskMovedOutBoundedAtTheLink(t *testing.T) {
	c := newCLI(t)
	// Before the link: T-0901 done, then plan. Never counts.
	c.taskWith("T-0901", "done", map[string]string{"started": "2026-12-01", "finished": "2026-12-02"})
	c.taskWith("T-0902", "done", map[string]string{"started": "2026-12-01", "finished": "2026-12-02"})
	c.taskWith("T-0903", "cut", map[string]string{"finished": "2026-12-02"})
	c.taskWith("T-0904", "cut", map[string]string{"finished": "2026-12-02"})
	c.taskWith("T-0905", "cut", map[string]string{"finished": "2026-12-02"})
	c.commit("tasks before Bonsai")
	c.taskWith("T-0901", "plan", nil)
	c.commit("back to plan, before the link")
	c.link()
	c.commit("link")
	if f, _ := c.checkWords(); len(with(f, "task-moved-out")) != 0 {
		t.Fatalf("a move before the link counted: %v", f)
	}
	// After the link: T-0902 done to running, committed; T-0903 cut to running in the working tree.
	// T-0904 and T-0905, cut to todo and to plan, are a person's moves: neither counts, in a commit or in the working tree.
	c.taskWith("T-0902", "running", map[string]string{"started": "2026-12-01", "finished": "null"})
	c.taskWith("T-0905", "plan", map[string]string{"finished": "null"})
	c.commit("out of done, and one back from cut, after the link")
	c.taskWith("T-0903", "running", map[string]string{"started": "2026-12-01", "finished": "null"})
	c.taskWith("T-0904", "todo", map[string]string{"finished": "null"})
	f, _ := c.checkWords()
	got := with(f, "task-moved-out")
	if len(got) != 2 || !strings.Contains(got[0], "T-0902") || !strings.Contains(got[0], "done to running in commit") ||
		!strings.Contains(got[1], "T-0903") || !strings.Contains(got[1], "cut to running in the working tree") {
		t.Fatalf("task-moved-out: %v", got)
	}
	// Moved back to done: the mistake is undone, so nothing is found.
	c.taskWith("T-0902", "done", map[string]string{"started": "2026-12-01", "finished": "2026-12-03"})
	c.taskWith("T-0903", "cut", map[string]string{"finished": "2026-12-02"})
	c.commit("back where they were")
	if f, _ := c.checkWords(); len(with(f, "task-moved-out")) != 0 {
		t.Fatalf("a task back at done still found: %v", f)
	}
}

func TestTaskDatesFromTheMoveToOneTwo(t *testing.T) {
	c := newCLI(t)
	c.link()
	c.taskWith("T-0901", "done", map[string]string{"started": "2026-12-01"}) // an old gap: never judged
	c.taskWith("T-0902", "todo", nil)
	c.taskWith("T-0903", "todo", nil)
	c.commit("link, with an old gap")
	f, w := c.checkWords()
	if len(with(f, "task-stamp-missing")) != 0 || len(with(w, "task-stamp-unchecked")) != 1 || !strings.Contains(with(w, "task-stamp-unchecked")[0], "T-0901") {
		t.Fatalf("before 1.2.0: findings %v, warnings %v", f, w)
	}
	// An older written_by is no move to 1.2.0; a 1.2.0 pre-release is.
	c.writtenBy("1.1.1")
	c.commit("an older Bonsai")
	if _, w := c.checkWords(); len(with(w, "task-stamp-unchecked")) != 1 {
		t.Fatalf("1.1.1 counted as the move to 1.2.0: %v", w)
	}
	c.writtenBy("1.2.0-rc.1")
	c.commit("the project takes Bonsai 1.2.0-rc.1")
	f, w = c.checkWords()
	if len(with(f, "task-stamp-missing")) != 0 || len(with(w, "task-stamp-unchecked")) != 0 {
		t.Fatalf("an untouched old gap judged: findings %v, warnings %v", f, w)
	}
	// After the move: T-0902 committed at running with no started; T-0903 at verify in the working tree, with none.
	c.taskWith("T-0902", "running", nil)
	c.commit("running, with no started")
	c.taskWith("T-0903", "verify", nil)
	f, _ = c.checkWords()
	got := with(f, "task-stamp-missing")
	if len(got) != 2 || !strings.Contains(got[0], "T-0902") || !strings.Contains(got[0], "no started day") ||
		!strings.Contains(got[1], "T-0903") || !strings.Contains(got[1], "in the working tree") {
		t.Fatalf("task-stamp-missing: %v", got)
	}
	// The old gap is still not judged; dates filled clear the rest.
	c.taskWith("T-0902", "running", map[string]string{"started": "2026-12-20"})
	c.taskWith("T-0903", "verify", map[string]string{"started": "2026-12-20"})
	if f, _ := c.checkWords(); len(with(f, "task-stamp-missing")) != 0 {
		t.Fatalf("filled dates still found: %v", f)
	}
}

func TestTaskChecksOnFormatZero(t *testing.T) {
	c := newCLI(t)
	c.write("work/tasks/T-0901-old.md", "---\nid: T-0901\ntitle: An old task\nstatus: blocked\ndepends_on: [T-0999]\n---\n")
	c.write("work/tasks/T-0902-old.md", "---\nid: T-0902\ntitle: An old task\nstatus: done\n---\n")
	c.write("work/tasks/T-0903-odd.md", "---\nid: T-0903\ntitle: An odd task\nstatus: shelved\nblocked_by: something\n---\n")
	c.link()
	c.commit("link")
	_, out, _ := c.run("", "check", "--json")
	f, w := c.checkWords()
	if got := with(f, "task-blocked-why"); len(got) != 1 || !strings.Contains(got[0], "T-0901") {
		t.Errorf("task-blocked-why on format 0: %v", got)
	}
	if got := with(f, "task-depends-missing"); len(got) != 1 || !strings.Contains(got[0], "T-0999") {
		t.Errorf("task-depends-missing on format 0: %v", got)
	}
	if !strings.Contains(out, `"do": "give it a format: line first (format: bonsai.task/1`) {
		t.Errorf("the next step on a format-0 task does not give it a format line first:\n%s", out)
	}
	// Its dates are never judged; a status the kind does not have is left to the document finding.
	if len(with(f, "task-stamp-missing")) != 0 || len(with(w, "task-stamp-unchecked")) != 0 || strings.Contains(strings.Join(f, "\n"), "T-0903") {
		t.Errorf("format 0's dates or an odd status judged: %v %v", f, w)
	}
	// A format-1 task depending on it finds it.
	c.taskWith("T-0904", "todo", map[string]string{"depends_on": "[T-0901]"})
	if f, _ := c.checkWords(); len(with(f, "task-depends-missing")) != 1 {
		t.Errorf("a format-0 task not found as a dependency: %v", f)
	}
}

func TestTaskCheckWords(t *testing.T) {
	c := newCLI(t)
	c.link()
	// blocked_by while not blocked; a cycle of three and a task naming itself, each once.
	c.taskWith("T-0901", "todo", map[string]string{"blocked_by": "\"a reason left behind\"", "depends_on": "[T-0903]"})
	c.taskWith("T-0902", "todo", map[string]string{"depends_on": "[T-0901]"})
	c.taskWith("T-0903", "todo", map[string]string{"depends_on": "[T-0902]"})
	c.taskWith("T-0904", "todo", map[string]string{"depends_on": "[T-0904]"})
	c.taskWith("T-0905", "blocked", map[string]string{"blocked_by": "\"waiting on a person\""})
	f, _ := c.checkWords()
	if got := with(f, "task-blocked-why"); len(got) != 1 || !strings.Contains(got[0], "T-0901") || !strings.Contains(got[0], "reads todo with blocked_by set") {
		t.Errorf("task-blocked-why: %v", got)
	}
	got := with(f, "task-depends-cycle")
	if len(got) != 2 || !strings.Contains(got[0], "T-0901 -> T-0903 -> T-0902 -> T-0901") || !strings.Contains(got[1], "T-0904 -> T-0904") {
		t.Errorf("task-depends-cycle: %v", got)
	}
	// bonsai.priority parked is not judged where no label set defines it.
	c.task("T-0906", "running", "", "\n  bonsai.priority: parked")
	if _, w := c.checkWords(); len(with(w, "task-running-parked")) != 0 {
		t.Errorf("parked judged with no bonsai.priority in force: %v", w)
	}
}

func TestSeveralRunningIsAWarningSayingWhoGetsWhat(t *testing.T) {
	c := newCLI(t)
	c.link()
	c.taskWith("T-0901", "running", map[string]string{"started": "2026-12-20"})
	c.taskWith("T-0902", "running", map[string]string{"started": "2026-12-20"})
	f, w := c.checkWords()
	got := with(w, "tasks-running-many")
	if len(with(f, "tasks-running-many")) != 0 || len(got) != 1 || !strings.Contains(got[0], "2 tasks read running (T-0901, T-0902)") ||
		!strings.Contains(got[0], format.ManyRunning) {
		t.Errorf("findings %v, warnings %v", f, w)
	}
}

func TestUpdateWritesAnOlderLock(t *testing.T) {
	c := newCLI(t)
	c.link()
	old := version
	t.Cleanup(func() { version = old })
	// A dev build never rewrites a lock for its version.
	version = "dev"
	c.writtenBy("1.1.1")
	if _, out, _ := c.run("", "update", "--json"); !strings.Contains(out, `"lock": "unchanged"`) {
		t.Fatalf("a dev build wrote the lock:\n%s", out)
	}
	// A release newer than the lock's: the preview says why, --yes writes it.
	version = "1.2.0"
	_, text, _ := c.run("", "update")
	if !strings.Contains(text, "written_by 1.1.1 to 1.2.0") {
		t.Fatalf("the preview does not say why the lock is written:\n%s", text)
	}
	if _, out, _ := c.run("", "update", "--json"); !strings.Contains(out, `"lock": "written"`) {
		t.Fatalf("the preview's lock:\n%s", out)
	}
	if code, out, errOut := c.run("", "update", "--yes"); code != 0 {
		t.Fatalf("update --yes: %d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(c.read(".bonsai/lock.json"), `"written_by": "1.2.0"`) {
		t.Fatalf("the lock:\n%s", c.read(".bonsai/lock.json"))
	}
	// Then nothing: the same version, and an older one, leave it.
	if _, out, _ := c.run("", "update", "--json"); !strings.Contains(out, `"lock": "unchanged"`) {
		t.Fatalf("the same version wrote the lock again:\n%s", out)
	}
	version = "1.2.0-rc.2"
	if _, out, _ := c.run("", "update", "--json"); !strings.Contains(out, `"lock": "unchanged"`) {
		t.Fatalf("a pre-release of the lock's version wrote it:\n%s", out)
	}
}
