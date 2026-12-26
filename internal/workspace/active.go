package workspace

// The active task (contract §13): one definition, one function, every reader's: status --json's
// active_task and status --active, check, the tables (step 5.1.8), and from step 5.3 on the guard, rung 0 and the stop
// gate, each doing its own thing with the answer (the guard honours grants only while the task reads running; rung 0
// judges a named task at any status; the stop gate engages only for a named task).
//
// The steps, in this order (contract §13):
//  0. A subagent's own task, as the guard fixed it from its brief: named, as step 1 has it. Unclear, there is none,
//     whatever else is named or running and in any project: read as unnamed, it would get the running task's grants.
//  1. Named. --task, or BONSAI_TASK when the environment counts (only for the session's own project, so a task named
//     for one project never governs another), or an agent's own, which counts as the environment does. If two of them
//     name a task and they differ, there is none. The named task is
//     active if exactly one task file has its id and that file parses under its format; otherwise there is none, with
//     the reason, and a named task that is missing never falls through to step 2.
//  2. Running. Else the single task whose status is running.
//  3. None. Else none: no task running, two or more running, or a task file that does not parse (that file could be
//     the running one).
//
// Tasks are read from the main checkout's task folder (bonsai.yaml's documents.task), never a worktree's own copies.
// Format-0 and format-1 tasks count alike (format.ReadTask reads both). A task file is one at the folder's top level
// named <id>-<slug>.md or <id>.md (DocFiles); a file that parses has the id its frontmatter gives (else its name's), and
// one that does not parse has its name's id, so a named task whose file is broken is found as such. A file whose
// frontmatter holds nothing does not parse as a task either (ReadTask): format 0 reads a file with no frontmatter
// block (one holding only "garbage: [", say), an empty block or one of comments alone as an empty mapping, as the
// studio's reader does, which names no id, status or title; counted as a task, it would read as one with no status, and
// a named one would pass the stop gate. Every reader of the task folder reads through readTasks, so each one meets it
// as broken (and command mode's bad-format tripwire, in internal/guard, holds a task file an agent writes to ReadTask too): none (named-broken, or broken-file beside any running task), never a guess. The reasons
// there is none are ActiveReasons (formats/README.md's table "Why there is none" is their one home: a test holds this
// copy to it, word for word and in order).

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/schema"
)

// TaskEnv names the variable that names the session's task (contract §13).
const TaskEnv = "BONSAI_TASK"

// How the active task was found (status --json's active_task.how, its closed list).
const (
	HowNamed   = "named"
	HowRunning = "running"
)

// The reasons there is no active task, by code.
const (
	ReasonAgentUnclear   = "agent-unclear"
	ReasonNamedDiffer    = "named-differ"
	ReasonNamedMissing   = "named-missing"
	ReasonNamedDuplicate = "named-duplicate"
	ReasonNamedBroken    = "named-broken"
	ReasonBrokenFile     = "broken-file"
	ReasonNoneRunning    = "none-running"
	ReasonManyRunning    = "many-running"
)

// Reason is one reason there is no active task: its code, what it means, and what a refusal says first.
type Reason struct {
	Code  string // the short code: status --json's and the fixtures' answers.json's
	Means string // what it means: formats/README.md's words
	Says  string // the words a refusal says it with, after "no active task: "
}

// ActiveReasons are the reasons there is no active task, in the order the function weighs them: a copy of
// formats/README.md's table "Why there is none", their one home, which TestActiveReasonsAreTheREADME holds it to,
// code and meaning, in order. Every refusal an absent active task causes says the reason first (ActiveTask.Sentence).
var ActiveReasons = []Reason{
	{ReasonAgentUnclear, "The caller is a subagent whose own task is unclear. It never falls through to a named or a running task.",
		"this agent's own task is unclear"},
	{ReasonNamedDiffer, "Two of `--task`, `BONSAI_TASK` and an agent's own task name different tasks.",
		"the tasks named for this call differ"},
	{ReasonNamedMissing, "No task file has the named id. A named task that is missing never falls through to the running task.",
		"no task file has the named id"},
	{ReasonNamedDuplicate, "Two or more task files have the named id: an id resolves to exactly one file.",
		"two or more task files have the named id"},
	{ReasonNamedBroken, "The named task's file does not parse under its format.", "the named task's file does not parse"},
	{ReasonBrokenFile, "Nothing is named, and a task file does not parse.", "a task file does not parse"},
	{ReasonNoneRunning, "Nothing is named, and no task reads `running`.", "no task reads running"},
	{ReasonManyRunning, "Nothing is named, and two or more tasks read `running`.", "two or more tasks read running"},
}

// ActiveInput is what the active-task function is given.
type ActiveInput struct {
	Main      string // the project's main checkout (system separators), where tasks are read
	TaskDir   string // its bonsai.yaml's documents.task: the task folder, project-relative
	Task      string // what --task names, "" for none (only a command that takes it: the ladder, status --active)
	Env       string // what BONSAI_TASK names in the environment, "" for none
	EnvCounts bool   // this project is the session's own: only then do Env and Agent count (contract §13)

	Agent        string // the calling subagent's own task, "" for none of its own (then the other fields decide)
	AgentUnclear string // why that task cannot be told, "" when it can: a caller that cannot tell always says why here
}

// ActiveTask is the answer: the active task and how it was found, or none and why.
type ActiveTask struct {
	ID     string       // the task's id; "" for none
	How    string       // HowNamed or HowRunning; "" for none
	Why    string       // a reason code (ActiveReasons) when there is none; "" when there is one
	Detail string       // what the reason is about, for a person: "T-0901, T-0902", or the files
	File   string       // the task's file, project-relative with forward slashes; "" for none
	Task   *format.Task // the task as read; nil for none
}

// taskFile is one task file as the function read it.
type taskFile struct {
	path   string // project-relative, forward slashes
	id     string
	status string
	task   *format.Task
	broken bool
}

var (
	taskIDOnce sync.Once
	taskIDRe   *regexp.Regexp
)

func taskID() *regexp.Regexp {
	taskIDOnce.Do(func() { taskIDRe = regexp.MustCompile(TaskIDPattern) })
	return taskIDRe
}

// Active finds the active task (contract §13). Its error is a task folder or file that cannot be read at all (not
// one that does not parse, which is an answer: none): a caller fails closed on it.
func Active(in ActiveInput) (ActiveTask, error) {
	if in.AgentUnclear != "" {
		return ActiveTask{Why: ReasonAgentUnclear, Detail: in.AgentUnclear}, nil
	}
	env, agent := "", ""
	if in.EnvCounts {
		env, agent = in.Env, in.Agent
	}
	named, from := "", ""
	for _, n := range []struct{ from, id string }{{"--task", in.Task}, {TaskEnv, env}, {"the agent's own", agent}} {
		switch {
		case n.id == "":
		case named == "":
			named, from = n.id, n.from
		case n.id != named:
			return ActiveTask{Why: ReasonNamedDiffer, Detail: from + " " + named + ", " + n.from + " " + n.id}, nil
		}
	}
	files, err := readTasks(in.Main, in.TaskDir)
	if err != nil {
		return ActiveTask{}, err
	}
	if named != "" {
		var hits []taskFile
		for _, f := range files {
			if f.id == named {
				hits = append(hits, f)
			}
		}
		switch {
		case len(hits) == 0:
			return ActiveTask{Why: ReasonNamedMissing, Detail: named}, nil
		case len(hits) > 1:
			return ActiveTask{Why: ReasonNamedDuplicate, Detail: named + " in " + paths(hits)}, nil
		case hits[0].broken:
			return ActiveTask{Why: ReasonNamedBroken, Detail: named + " in " + hits[0].path}, nil
		}
		return ActiveTask{ID: named, How: HowNamed, File: hits[0].path, Task: hits[0].task}, nil
	}
	var broken, running []taskFile
	for _, f := range files {
		switch {
		case f.broken:
			broken = append(broken, f)
		case f.status == "running":
			running = append(running, f)
		}
	}
	switch {
	case len(broken) > 0:
		return ActiveTask{Why: ReasonBrokenFile, Detail: paths(broken)}, nil
	case len(running) == 0:
		return ActiveTask{Why: ReasonNoneRunning}, nil
	case len(running) > 1:
		var ids []string
		for _, f := range running {
			ids = append(ids, f.id)
		}
		return ActiveTask{Why: ReasonManyRunning, Detail: strings.Join(ids, ", ")}, nil
	}
	return ActiveTask{ID: running[0].id, How: HowRunning, File: running[0].path, Task: running[0].task}, nil
}

// readTasks reads every task file of the main checkout's task folder, in path order.
func readTasks(main, dir string) ([]taskFile, error) {
	names, err := DocFiles(main, DocKind{Kind: "task", Path: dir, ID: TaskIDPattern})
	if err != nil {
		return nil, &Error{File: dir, Msg: "cannot be read: " + oneLine(err), Err: err,
			Next: "check that the task folder (bonsai.yaml's documents.task) can be read"}
	}
	var out []taskFile
	for _, p := range names {
		raw, err := os.ReadFile(filepath.Join(main, filepath.FromSlash(p)))
		if err != nil {
			return nil, &Error{File: p, Msg: "cannot be read: " + oneLine(err), Err: err, Next: "check the file's permissions"}
		}
		f := taskFile{path: p, id: NameID(filepath.Base(p), taskID())}
		t, err := ReadTask(raw)
		if err != nil {
			f.broken = true
		} else {
			f.task, f.status = t, t.Status
			if t.ID != "" {
				f.id = t.ID
			}
		}
		out = append(out, f)
	}
	return out, nil
}

// errEmptyTask is a task file whose frontmatter holds nothing (ReadTask).
var errEmptyTask = errors.New("its frontmatter holds nothing (no frontmatter block, or an empty one), so it is no task")

// ReadTask reads one task file as every reader of the task folder counts it (this file's comment): under its format,
// and refused when it read under format 0 to an empty mapping. The one reading: the guard's bad-format tripwire holds a
// task file an agent writes to it, so a file the task folder's readers would meet as broken is refused before it lands.
func ReadTask(raw []byte) (*format.Task, error) {
	t, err := format.ReadTask(raw)
	if err == nil && t.Format0 != nil && t.Format0.Len() == 0 {
		return nil, errEmptyTask
	}
	return t, err
}

// TaskEntry is one task file as the tasks table reads it: its id (the frontmatter's, else its name's), its
// project-relative path with forward slashes, and the task as read; Task is nil, and Broken true, for a file that does
// not parse (it has no row: check reports it).
type TaskEntry struct {
	ID     string
	Path   string
	Broken bool
	Task   *format.Task
}

// ReadTaskFiles reads every task file of the main checkout's task folder, in path order, as Active does (the one
// reader of the task folder): the tasks table (step 5.1.8) is built from it.
func ReadTaskFiles(main, dir string) ([]TaskEntry, error) {
	files, err := readTasks(main, dir)
	if err != nil {
		return nil, err
	}
	out := make([]TaskEntry, len(files))
	for i, f := range files {
		out[i] = TaskEntry{ID: f.id, Path: f.path, Broken: f.broken, Task: f.task}
	}
	return out, nil
}

func paths(fs []taskFile) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.path)
	}
	return strings.Join(out, ", ")
}

// Sentence says why there is no active task, the reason first, then what it is about; "" when there is one.
func (a ActiveTask) Sentence() string {
	if a.Why == "" {
		return ""
	}
	s := "no active task: " + a.Why
	for _, r := range ActiveReasons {
		if r.Code == a.Why {
			s = "no active task: " + r.Says
		}
	}
	if a.Detail != "" {
		s += " (" + a.Detail + ")"
	}
	return asciiOnly(s)
}

// Object is the answer as status --json's active_task holds it: id, how, and why (the sentence), each null where it
// does not apply.
func (a ActiveTask) Object() schema.Object {
	null := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	return schema.Object{{Key: "id", Value: null(a.ID)}, {Key: "how", Value: null(a.How)}, {Key: "why", Value: null(a.Sentence())}}
}
