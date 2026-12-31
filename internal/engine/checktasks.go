package engine

// The task checks (Bonsai 1.2.0, plan P-T-6039 stage 2; contract §10.2): what bonsai check finds wrong in a project's
// task files, on its own and across tasks, and in their git history.
//
// On the files as they stand (every check, status's too), format-0 tasks among them, each field read as format 0
// reads it (a task whose status is none of the kind's is left out); a format-0 file is never rewritten as it is
// (contract §2.3), so the next step on one gives it a format: line first:
//   - task-blocked-why: blocked with no blocked_by, or blocked_by set while not blocked;
//   - task-depends-missing: depends_on names a task no file in the task folder holds;
//   - task-depends-cut (a warning): depends_on names a cut task;
//   - task-depends-cycle: tasks depending on each other in a circle, each circle a depth-first walk meets once (every
//     group of tasks that circle each other gives at least one);
//   - tasks-running-many (a warning): two or more tasks read running (format 0 counted too, as the active task's
//     reading counts them: contract §13), so none is active where nothing names one;
//   - task-running-parked (a warning): a task reads running while its bonsai.priority is parked, only where a label
//     set in force defines bonsai.priority.
//
// From git history (bonsai check's default; status leaves it out, as approve-first), one git log over the task folder
// and the lock, oldest first (taskHistory):
//   - task-moved-out: a task that reads an open status now and moved out of done, or out of cut but to todo or plan,
//     in a commit after the first commit that added .bonsai/lock.json (the link), or in the working tree: moves
//     before the link never count;
//   - task-stamp-missing: a format-1 task at running or verify with no started, or at done or cut with no finished (a
//     format-0 file's dates may be named otherwise, and it changes only once it has a format: line), judged only
//     if its status line changed in a commit after the first commit whose .bonsai/lock.json reads written_by 1.2.0 or
//     later (a 1.2.0 pre-release counts: the project's move to 1.2.0), or changed in the working tree; a task untouched
//     since is never judged (the director's B, 21 Dec: old missing dates stay as they are);
//   - task-stamp-unchecked (a warning): a task with a missing date was not judged, since no such commit exists yet
//     (next: bonsai update --yes writes the lock with this Bonsai's version, then a commit) or history is not
//     available; never a pass;
//   - task-moved-out-unchecked (a warning): history is not available (a shallow clone, or git failed), so moves out of
//     done or cut were not looked for; never a pass.

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/workspace"
)

// taskDoc is one task file as read.
type taskDoc struct {
	path string
	t    *format.Task
}

// priorityLabel is the label task-running-parked reads, and parked its value (base's labels, from base 1.2.0).
const (
	priorityLabel = "bonsai.priority"
	priorityPark  = "parked"
)

// format0First starts the next step on a format-0 task: a format-0 file is never rewritten as it is (contract §2.3).
const format0First = "give it a format: line first (format: bonsai.task/1, with the fields bonsai check --schema bonsai.task lists), then "

// datesFrom is the Bonsai version from which a project's task dates are judged (task-stamp-missing).
var datesFrom = [3]int{1, 2, 0}

// taskFolder is the task folder, as bonsai.yaml's documents names it, with no trailing slash; "" for none.
func (r *CheckResult) taskFolder() string {
	if r.Config == nil || r.Config.Full == nil {
		return ""
	}
	return strings.TrimSuffix(r.Config.Full.Documents.Task, "/")
}

// taskDocs reads the task files that read under their format, in path order; files that do not are the document
// finding's.
func (r *CheckResult) taskDocs() []taskDoc {
	dir := r.taskFolder()
	if dir == "" {
		return nil
	}
	files, err := workspace.DocFiles(r.Root, workspace.DocKind{Kind: "task", Path: dir, ID: workspace.TaskIDPattern})
	if err != nil {
		return nil
	}
	sort.Strings(files)
	var out []taskDoc
	for _, p := range files {
		raw, exists, err := readFile(r.Root, p)
		if err != nil || !exists {
			continue
		}
		t, err := format.ReadTask(raw)
		if err != nil {
			continue
		}
		out = append(out, taskDoc{path: p, t: t})
	}
	return out
}

// blankText reports whether an optional text field is null or blank.
func blankText(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }

// taskNamed gives a task for a person: its id and its file.
func taskNamed(d taskDoc) string {
	if d.t.ID == "" {
		return d.path
	}
	return d.t.ID + " (" + d.path + ")"
}

// checkTasks runs the task checks on the files as they stand, then, with history, the ones from git.
func (r *CheckResult) checkTasks() {
	docs := r.taskDocs()
	if len(docs) == 0 {
		return
	}
	byID := map[string]taskDoc{}
	for _, d := range docs {
		if _, twice := byID[d.t.ID]; d.t.ID != "" && !twice {
			byID[d.t.ID] = d
		}
	}
	_, priority := r.labelDefs[priorityLabel]
	var running []string
	for _, d := range docs {
		t := d.t
		if t.Status == "running" {
			running = append(running, t.ID)
		}
		if !contains(workspace.TaskStatuses(), t.Status) {
			continue // a format-0 status the kind does not have: the document's to judge, not these
		}
		fix := func(step string) string { return step }
		if t.Format0 != nil {
			fix = func(step string) string { return format0First + step }
		}
		switch {
		case t.Status == "blocked" && blankText(t.BlockedBy):
			r.add("task-blocked-why", d.path, "", taskNamed(d)+" reads blocked with no blocked_by, the one sentence saying what blocks it",
				fix("write blocked_by, the blocker in one sentence; or, if nothing blocks it now, move it out of blocked"))
		case t.Status != "blocked" && !blankText(t.BlockedBy):
			r.add("task-blocked-why", d.path, "", taskNamed(d)+" reads "+t.Status+" with blocked_by set, which holds a sentence only while a task is blocked",
				fix("empty it (blocked_by: null); or, if the task is still blocked, move it back to blocked"))
		}
		if priority && t.Status == "running" {
			if v, ok := t.Labels.Get(priorityLabel); ok && v == priorityPark {
				r.add("task-running-parked", d.path, "", taskNamed(d)+" reads running while its "+priorityLabel+" is "+priorityPark,
					fix("move it out of running, or give it another "+priorityLabel))
			}
		}
		for _, dep := range t.DependsOn {
			target, ok := byID[dep]
			switch {
			case !ok:
				r.add("task-depends-missing", d.path, "", taskNamed(d)+" depends on "+dep+", which no task file in "+r.taskFolder()+"/ holds",
					fix("take "+dep+" out of its depends_on, or write the task it means"))
			case target.t.Status == "cut":
				r.add("task-depends-cut", d.path, "", taskNamed(d)+" depends on "+dep+", which is cut",
					fix("take "+dep+" out of its depends_on, or name the task that does that work now"))
			}
		}
	}
	r.checkCycles(docs, byID)
	if len(running) > 1 {
		r.add("tasks-running-many", "", "", strconv.Itoa(len(running))+" tasks read running ("+strings.Join(running, ", ")+
			"), so none is active where nothing names one (contract section 13): "+format.ManyRunning,
			"give each running task its own brief, agent and branch, and move one nobody works on out of running")
	}
	if r.history {
		r.checkTaskHistory(docs)
	}
}

// checkCycles finds the circles of depends_on among the tasks (a task naming itself among them), each once, from its
// lowest id: task-depends-cycle.
func (r *CheckResult) checkCycles(docs []taskDoc, byID map[string]taskDoc) {
	edges := map[string][]string{}
	var ids []string
	for _, d := range docs {
		if d.t.ID == "" || byID[d.t.ID].path != d.path {
			continue
		}
		ids = append(ids, d.t.ID)
		for _, dep := range d.t.DependsOn {
			if _, ok := byID[dep]; ok && !contains(edges[d.t.ID], dep) {
				edges[d.t.ID] = append(edges[d.t.ID], dep)
			}
		}
	}
	sort.Strings(ids)
	for _, c := range dependCycles(ids, edges) {
		first := byID[c[0]]
		r.add("task-depends-cycle", first.path, "", "the tasks "+strings.Join(append(c, c[0]), " -> ")+
			" depend on each other in a circle, so none of them can be done first",
			"take one of them out of the depends_on that names it")
	}
}

// dependCycles gives the circles in a graph of task ids, each once and starting at its lowest id, sorted: a
// depth-first walk from each id in order gives one on each edge back into the walk's path, so every group of ids that
// circle each other gives at least one (not every circle through them: one is enough to fix).
func dependCycles(ids []string, edges map[string][]string) [][]string {
	const (
		unseen = iota
		onPath
		done
	)
	state := map[string]int{}
	seen := map[string]bool{}
	var out [][]string
	var path []string
	var walk func(n string)
	walk = func(n string) {
		state[n] = onPath
		path = append(path, n)
		for _, m := range edges[n] {
			switch state[m] {
			case unseen:
				walk(m)
			case onPath:
				i := len(path) - 1
				for path[i] != m {
					i--
				}
				c := append([]string(nil), path[i:]...)
				low := 0
				for j := range c {
					if c[j] < c[low] {
						low = j
					}
				}
				c = append(c[low:], c[:low]...)
				if key := strings.Join(c, " "); !seen[key] {
					seen[key] = true
					out = append(out, c)
				}
			}
		}
		path = path[:len(path)-1]
		state[n] = done
	}
	for _, id := range ids {
		if state[id] == unseen {
			walk(id)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.Join(out[i], " ") < strings.Join(out[j], " ") })
	return out
}

// histEntry is one status: value a commit wrote to a task file: the value and the commit's place in the log
// (oldest 0) and its name.
type histEntry struct {
	status string
	at     int
	sha    string
}

// taskHistory is what one git log over the task folder and the lock gives: each task file's statuses, oldest first,
// following renames; the first commit that added the lock (link) and the first whose lock reads written_by 1.2.0 or
// later (anchor), each as its place in the log, -1 for none.
type taskHistory struct {
	seq          map[string][]histEntry
	link, anchor int
	linkSHA      string
	anchorSHA    string
}

// historyRead is the task history read once a check (taskHistoryOf).
type historyRead struct {
	once      sync.Once
	h         *taskHistory
	why, next string // why history is not available, and the step: "" when it is
	noCommits bool   // the repository holds no commit yet: git log fails, though no history is missing
}

// taskHistoryOf reads the task history once a check, or why it is not available (a shallow clone, git failing).
func (r *CheckResult) taskHistoryOf(dir string) (*taskHistory, string, string) {
	if r.hist == nil {
		r.hist = &historyRead{}
	}
	hr := r.hist
	hr.once.Do(func() {
		if shallow, err := gitOut(r.Root, "rev-parse", "--is-shallow-repository"); err != nil {
			hr.why, hr.next = "git rev-parse failed", "check that git works in this checkout, run: git status"
			return
		} else if strings.TrimSpace(shallow) == "true" {
			hr.why, hr.next = "a shallow clone", "fetch the whole history, run: git fetch --unshallow; then run: bonsai check"
			return
		}
		h, err := readTaskHistory(r.Root, dir)
		if err != nil {
			hr.why, hr.next = "git log failed: "+oneLine(err.Error()), "check that git works in this checkout, run: git status"
			_, headErr := gitOut(r.Root, "rev-parse", "--verify", "--quiet", "HEAD")
			hr.noCommits = headErr != nil
			return
		}
		hr.h = h
	})
	return hr.h, hr.why, hr.next
}

// writtenByLine is a lock line naming the Bonsai that wrote it, as a patch adds it.
var writtenByLine = regexp.MustCompile(`^\+\s*"written_by"\s*:\s*"([^"]*)"`)

// readTaskHistory reads, from one git log over the task folder and the lock (oldest first, each commit's patch with
// no context lines, renames followed), each task file's status: values with the commit that wrote them, and the lock's
// two bounds.
func readTaskHistory(root, dir string) (*taskHistory, error) {
	out, err := gitOut(root, "-c", "core.quotepath=off", "log", "--reverse", "--format=%x01%H", "-p", "-U0", "-M",
		"--no-color", "--no-ext-diff", "--", dir, workspace.LockFile)
	if err != nil {
		return nil, err
	}
	h := &taskHistory{seq: map[string][]histEntry{}, link: -1, anchor: -1}
	at, sha, cur, added := -1, "", "", false
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "\x01"):
			at, sha, cur, added = at+1, strings.TrimPrefix(line, "\x01"), "", false
		case strings.HasPrefix(line, "diff --git "):
			cur, added = "", false
		case strings.HasPrefix(line, "new file mode"):
			added = true
		case strings.HasPrefix(line, "rename from "):
			cur = strings.TrimPrefix(line, "rename from ")
		case strings.HasPrefix(line, "rename to "):
			to := strings.TrimPrefix(line, "rename to ")
			if cur != "" {
				h.seq[to] = append(h.seq[to], h.seq[cur]...)
				delete(h.seq, cur)
			}
			cur = to
		case strings.HasPrefix(line, "+++ "):
			cur = ""
			if p := strings.TrimPrefix(line, "+++ "); strings.HasPrefix(p, "b/") {
				cur = strings.TrimPrefix(p, "b/")
			}
			if cur == workspace.LockFile && added && h.link < 0 {
				h.link, h.linkSHA = at, sha
			}
		case cur == workspace.LockFile:
			if m := writtenByLine.FindStringSubmatch(line); m != nil && h.anchor < 0 && versionFrom(m[1], datesFrom) {
				h.anchor, h.anchorSHA = at, sha
			}
		case strings.HasPrefix(line, "+status:") && cur != "":
			if s := statusValue(strings.TrimPrefix(line, "+status:")); s != "" {
				h.seq[cur] = append(h.seq[cur], histEntry{status: s, at: at, sha: sha})
			}
		}
	}
	return h, nil
}

// statuses gives each task file's status: values alone, oldest first (approve-first's reading).
func (h *taskHistory) statuses() map[string][]string {
	out := map[string][]string{}
	for p, seq := range h.seq {
		for _, e := range seq {
			out[p] = append(out[p], e.status)
		}
	}
	return out
}

// short8 is a commit's name cut to eight digits.
func short8(sha string) string {
	if len(sha) > 8 {
		return sha[:8]
	}
	return sha
}

// checkTaskHistory runs the two checks that read git history: task-moved-out and task-stamp-missing, with their
// unchecked warnings.
func (r *CheckResult) checkTaskHistory(docs []taskDoc) {
	var open, missing []taskDoc
	for _, d := range docs {
		if workspace.TaskOpen(d.t.Status) {
			open = append(open, d)
		}
		if d.t.Format0 == nil && stampMissing(d.t) != "" {
			missing = append(missing, d)
		}
	}
	if len(open) == 0 && len(missing) == 0 {
		return
	}
	h, why, next := r.taskHistoryOf(r.taskFolder())
	if h == nil && r.hist.noCommits {
		h = &taskHistory{seq: map[string][]histEntry{}, link: -1, anchor: -1} // no commit yet: no move after a link, no move to 1.2.0
	}
	if h == nil {
		if len(open) > 0 {
			r.add("task-moved-out-unchecked", "", "", "history not available: moves out of done or cut were not looked for ("+why+"); this is not a pass", next)
		}
		if len(missing) > 0 {
			r.add("task-stamp-unchecked", "", "", "history not available: the dates of "+taskIDs(missing)+" were not judged ("+why+"); this is not a pass", next)
		}
		return
	}
	for _, d := range open {
		r.checkMovedOut(d, h)
	}
	if len(missing) == 0 {
		return
	}
	if h.anchor < 0 {
		r.add("task-stamp-unchecked", "", "", "the dates of "+taskIDs(missing)+" were not judged: dates are judged on tasks moved after the project "+
			"took Bonsai 1.2.0, and no commit's "+workspace.LockFile+" reads written_by 1.2.0 or later yet; this is not a pass",
			"in the main checkout, with Bonsai 1.2.0 or later, run: bonsai update --yes; then commit "+workspace.LockFile)
		return
	}
	for _, d := range missing {
		seq := h.seq[d.path]
		moved, where := false, ""
		for _, e := range seq {
			if e.at > h.anchor {
				moved, where = true, "in commit "+short8(e.sha)
			}
		}
		if !moved && (len(seq) == 0 || seq[len(seq)-1].status != d.t.Status) {
			moved, where = true, "in the working tree, not yet committed"
		}
		if !moved {
			continue // untouched since the project took 1.2.0: never judged
		}
		r.add("task-stamp-missing", d.path, "", taskNamed(d)+" reads "+d.t.Status+" with no "+stampMissing(d.t)+" day, and its status changed "+
			where+", after the project took Bonsai 1.2.0 (commit "+short8(h.anchorSHA)+")",
			"write its "+stampMissing(d.t)+" day, the UTC day it happened (bonsai now --day prints today's), then run: bonsai check")
	}
}

// stampMissing names the date a task's status needs and lacks: started at running or verify, finished at done or
// cut; "" when none is missing.
func stampMissing(t *format.Task) string {
	switch {
	case (t.Status == "running" || t.Status == "verify") && blankText(t.Started):
		return "started"
	case (t.Status == "done" || t.Status == "cut") && blankText(t.Finished):
		return "finished"
	}
	return ""
}

// taskIDs lists the tasks' ids for a person.
func taskIDs(docs []taskDoc) string {
	var out []string
	for _, d := range docs {
		out = append(out, d.t.ID)
	}
	return strings.Join(out, ", ")
}

func movedOut(from, to string) bool {
	if from == to || !contains(workspace.TaskClosed, from) {
		return false
	}
	// No lane decides which moves leave done or cut, only whose they are.
	_, ok := workspace.TaskMove(nil, workspace.NoLane, from, to)
	return !ok
}

func (r *CheckResult) checkMovedOut(d taskDoc, h *taskHistory) {
	if h.link < 0 {
		return // the lock was never committed: every move came before the link
	}
	seq := h.seq[d.path]
	var moves []string
	prev := ""
	for _, e := range seq {
		if movedOut(prev, e.status) && e.at > h.link {
			moves = append(moves, prev+" to "+e.status+" in commit "+short8(e.sha))
		}
		prev = e.status
	}
	if movedOut(prev, d.t.Status) {
		moves = append(moves, prev+" to "+d.t.Status+" in the working tree")
	}
	if len(moves) == 0 {
		return
	}
	r.add("task-moved-out", d.path, "", taskNamed(d)+" reads "+d.t.Status+", and moved out of done or cut after the project was linked ("+
		strings.Join(moves, "; ")+"): nothing moves out of done, and a cut task moves only to todo or plan (contract section 10.2)",
		"a person moves it back to where it was (done or cut), a commit of its own, and the work left goes in a new task "+
			"(brought back from cut, this one would be found again)")
}

// lockVersion reads a Bonsai version as a lock's written_by holds it: X.Y.Z, a v before it allowed, with an optional
// pre-release after a hyphen (1.2.0-rc.1); false for anything else (a dev build's "dev").
func lockVersion(s string) (core [3]int, pre string, ok bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	main, pre, _ := strings.Cut(s, "-")
	core, ok = PlainVersion(main)
	if !ok || strings.Contains(pre, "+") {
		return core, "", false
	}
	return core, pre, true
}

// versionFrom reports whether a version is at or after from's X.Y.Z, its pre-releases counting (1.2.0-rc.1 counts as
// 1.2.0): the project's move to that version.
func versionFrom(v string, from [3]int) bool {
	core, _, ok := lockVersion(v)
	return ok && !older(core, from)
}

// versionOlder reports whether version a is older than b, both as lockVersion reads them, pre-releases ordered as
// semantic versioning orders them (1.2.0-rc.1 before 1.2.0, rc.2 before rc.10); false when either does not read.
func versionOlder(a, b string) bool {
	ca, pa, oka := lockVersion(a)
	cb, pb, okb := lockVersion(b)
	if !oka || !okb {
		return false
	}
	if ca != cb {
		return older(ca, cb)
	}
	switch {
	case pa == pb:
		return false
	case pa == "":
		return false
	case pb == "":
		return true
	}
	xa, xb := strings.Split(pa, "."), strings.Split(pb, ".")
	for i := 0; i < len(xa) && i < len(xb); i++ {
		if xa[i] == xb[i] {
			continue
		}
		na, ea := strconv.Atoi(xa[i])
		nb, eb := strconv.Atoi(xb[i])
		switch {
		case ea == nil && eb == nil:
			return na < nb
		case ea == nil:
			return true // a number before a word
		case eb == nil:
			return false
		}
		return xa[i] < xb[i]
	}
	return len(xa) < len(xb)
}
