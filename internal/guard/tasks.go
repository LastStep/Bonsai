package guard

// A task's status and lane lines, and bonsai task in a shell call (Bonsai 1.2.0, plan P-T-6039 stage 3; contract
// §10.1, §10.6).
//
//   - taskLines, in every mode and whatever this machine's status_writes reads, as a bug's status line (bugStatus):
//     bonsai task move and bonsai task lane write a task's status and lane, as a program, so a file tool's edit of a
//     task file (Bonsai's task kind, in the task folder) that changes its status line (status-line) or its lane line
//     (lane-line) is refused and names the command; a new task file made by hand starts at todo, the kind's first
//     status. What the change leaves unknown (a delete or move, a NotebookEdit, an old_string not in the file) refuses
//     a task file that has a status line. Task files already on disk are judged only when edited. A task file bonsai
//     task cannot move either (it does not read, or its status is none of the kind's) is refused the same, and its next
//     step is a person's (taskRepair). Rung 0 on the base branch (onBase) is not judged by this rule: the main
//     checkout's task files are where bonsai task writes, each move logged. In agents mode, then, rung 0 passes a move
//     there; in command mode the tripwires that follow (tripwire.go) still refuse one until it is committed (and, where
//     the base has an upstream, pushed), and rung 0's next step says so, never to undo it (internal/rung0).
//     An agent's shell write onto a task file is refused where the guard can read it (rolecmds.go's taskWrite); the
//     person's session's is not judged, and bonsai check's history checks catch a forbidden move after the fact.
//   - taskPersonForm: a subagent's call (its hook payload carries agent_id: an unnamed subagent shares its session's
//     environment, so only the guard can tell it) of bonsai task move or lane with --yes in a person's form is refused
//     (task-person-form): --via (a chat move), --request (the bridge's), or a person's move, which the guard tells by
//     reading the task file and the lanes in force from the main checkout. A preview (no --yes) passes, so a subagent
//     may still prepare a person's move. A task file the guard cannot read refuses that one call (fail closed). Words
//     the guard cannot read (a variable, a substitution) refuse it too. A script run by name is not judged
//     (rolecmds.go): a tripwire, not a wall (contract §10.6).

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/LastStep/Bonsai/internal/workspace"
)

// taskNext is the next step of a refusal of a task's status or lane line.
const taskNext = "move the task with bonsai task move <id> <status> (its lane: bonsai task lane <id> <lane>), make a new " +
	"task file at status todo, and keep a hand edit to the file's other lines"

// taskRepair is that next step where bonsai task cannot move the task either (taskStep).
const taskRepair = "tell the person: a person repairs the file's text, or restores its committed copy if that one reads; " +
	"bonsai task cannot move a task whose file or status does not read"

// taskStep is the next step of a refusal over a task file that held before: bonsai task, where it can move the task,
// else a person's repair (conflict markers, a missing status, one the kind does not have).
func taskStep(before []byte) string {
	t, err := workspace.ReadTask(before)
	if err != nil || !listHas(bonsaiDocKinds()["task"].Statuses, t.Status) {
		return taskRepair
	}
	return taskNext
}

// taskLines is the task's status- and lane-line rule (this file's comment), in every mode.
func (j *judge) taskLines(c change, x judged) (Decision, bool) {
	if j.onBase {
		return Decision{}, true
	}
	before, err := j.readBefore(x.abs)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return j.tripTask(c, x, RuleStatusLine, "the guard cannot read the task file ("+oneLine(err.Error())+"), so it cannot "+
			"tell whether the change keeps its status and lane lines", taskRepair), false
	}
	after, known := afterOf(c.in, before, exists)
	if !known {
		if exists && readDoc(before).hasStatus {
			return j.tripTask(c, x, RuleStatusLine, "the guard cannot tell what the change leaves in the task's status line (a "+
				"delete or move, a NotebookEdit, or an old_string not in the file as written)", taskStep(before)), false
		}
		if (exists || c.del) && !j.personsCall() {
			// A move onto a name not there yet reads as a delete of it: what lands there is not known.
			return j.tripAllows(c, x, "the guard cannot tell what the change leaves in that list"), false
		}
		return Decision{}, true
	}
	af := readDoc(after)
	if !exists {
		if first := bonsaiDocKinds()["task"].Statuses; af.hasStatus && len(first) > 0 && af.status != first[0] {
			return j.tripTask(c, x, RuleStatusLine, fmt.Sprintf("a new task starts at %s, not %s", quote(first[0], 40), quote(af.status, 40)), taskNext), false
		}
		return j.allowsLine(c, x, nil, after)
	}
	bf := readDoc(before)
	if bf.status != af.status {
		return j.tripTask(c, x, RuleStatusLine, fmt.Sprintf("it changes the task's status line (%s to %s)", quote(bf.status, 40), quote(af.status, 40)), taskStep(before)), false
	}
	if bf.lane != af.lane {
		return j.tripTask(c, x, RuleLaneLine, fmt.Sprintf("it changes the task's lane line (%s to %s)", quote(bf.lane, 40), quote(af.lane, 40)), taskStep(before)), false
	}
	return j.allowsLine(c, x, before, after)
}

// personsCall reports a call by the person's own session. Rung 0's judge has no caller, and an environment that names
// nothing, so its finished work reads as one and allows-line never meets it.
func (j *judge) personsCall() bool {
	if j.role != nil && j.role.caller != nil {
		return j.role.caller.h.SessRole
	}
	return j.agentID == "" && j.getenv(RoleEnv) == ""
}

// allowsLine is the rule allows-line on a file tool's edit of a task file; before is nil for a new one.
func (j *judge) allowsLine(c change, x judged, before, after []byte) (Decision, bool) {
	if j.personsCall() {
		return Decision{}, true
	}
	list := func(raw []byte) (id string, allows []string, ok bool) {
		t, err := workspace.ReadTask(raw)
		if err != nil {
			return "", nil, false
		}
		allows, ok = t.Allows()
		return t.ID, allows, ok
	}
	id, now, ok := list(after)
	switch {
	case !ok:
		return j.tripAllows(c, x, "that list cannot be read in what the change leaves"), false
	case before == nil && len(now) > 0:
		return j.tripAllows(c, x, "a new task file made by an agent grants nothing"), false
	case before == nil:
		return Decision{}, true
	}
	was, had, ok := list(before)
	switch {
	case !ok:
		return j.tripAllows(c, x, "that list cannot be read in the file as it stands"), false
	case !slices.Equal(had, now):
		return j.tripAllows(c, x, "the change alters it"), false
	case was != id:
		// An agent's grants are its task's by id: another file renamed to it would bring its own list.
		return j.tripAllows(c, x, fmt.Sprintf("the change gives the list to another task (its id, %s to %s)", quote(was, 40), quote(id, 40))), false
	}
	return Decision{}, true
}

// allowsNext is the next step of allows-line.
const allowsNext = "leave the task's bonsai.allows as it is, and name the path you need in your report: the person's " +
	"session changes the list"

func (j *judge) tripAllows(c change, x judged, why string) Decision {
	d := deny(RuleAllowsLine, fmt.Sprintf("%s of %s refused: only the person's session changes what a task grants (its "+
		"bonsai.allows), and %s", c.tool, quote(x.rel, 120), why), allowsNext)
	d.Target = target(j.recordIn(x.chain), []string{x.abs})
	return d
}

// tripTask is the refusal of a task's status or lane line: in every mode, with its next step.
func (j *judge) tripTask(c change, x judged, rule, why, next string) Decision {
	shown := quote(x.rel, 120)
	if len(x.chain) > 1 {
		shown += " (in the project " + quote(filepath.Base(strings.ReplaceAll(x.p.root, `\`, "/")), 60) + ")"
	}
	d := deny(rule, fmt.Sprintf("%s of %s refused: a task's status and lane change only by bonsai task move and bonsai task "+
		"lane, in every project and whatever status_writes reads, and %s", c.tool, shown, why), next)
	d.Target = target(j.recordIn(x.chain), []string{x.abs})
	d.Task = true
	return d
}

// taskSubs are bonsai task's subcommands that write (with --yes).
var taskSubs = []string{"move", "lane"}

// taskValueFlags are bonsai task's flags that take a value: the word after one is its value, never an argument.
var taskValueFlags = []string{"--why", "--from", "--by", "--via", "--words", "--request", "--expect"}

// taskWrites reports a bonsai task call that writes a task file (move or lane with --yes), or whose words cannot be
// told (one not literal): what a role that changes nothing may not run. A preview writes nothing.
func taskWrites(args []string, literal bool) bool {
	if !literal {
		return true
	}
	return listHas(taskSubs, packSub(args)) && yesArg(args)
}

// taskArgs gives a bonsai task call's subcommand and its two arguments (the task's id and where it moves), skipping
// every flag and a value flag's value.
func taskArgs(args []string) (sub string, pos []string) {
	_, k := ownWord(args)
	if k < 0 {
		return "", nil
	}
	rest := args[k+1:]
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		if strings.HasPrefix(a, "-") {
			if listHas(taskValueFlags, a) {
				i++
			}
			continue
		}
		if sub == "" {
			sub = strings.ToLower(a)
			continue
		}
		pos = append(pos, a)
	}
	return sub, pos
}

// taskPersonForm judges a bonsai task call for a subagent (this file's comment): dir is the folder it runs in.
func (j *judge) taskPersonForm(dir string, argv []string, literal bool) Decision {
	args := argv[1:]
	if j.agentID == "" || literal && !yesArg(args) {
		return allow(RuleBonsaiCommand, "") // not a subagent's, or a preview
	}
	sub, pos := taskArgs(args)
	if literal && !listHas(taskSubs, sub) {
		return allow(RuleBonsaiCommand, "") // writes nothing: the command refuses a subcommand it does not have
	}
	refuse := func(why string) Decision {
		d := deny(RuleTaskPersonForm, "bonsai task "+oneLine(sub)+" --yes refused: this is a subagent's call (its hook "+
			"payload names an agent), and "+why+"; a person's move is written by a person, or in the session the person "+
			"talks to (a chat move), never by a subagent", "prepare it without --yes (the preview and its fingerprint) and put "+
			"its line in your report: the session the person talks to, or the person, applies it")
		d.Target = target(j.session, nil)
		return d
	}
	switch {
	case !literal:
		return refuse("its words are not plain text (a variable, a substitution or a glob), so the guard cannot tell a person's form")
	case hasArg(args, "--via"):
		return refuse("--via makes a chat move, the person's words in the session they talk to")
	case hasArg(args, "--request"):
		return refuse("--request applies a person's request, which the studio's bridge does")
	case len(pos) != 2:
		return allow(RuleBonsaiCommand, "") // the command refuses its line
	}
	person, err := j.personsMove(dir, sub, pos[0], pos[1])
	switch {
	case err != nil:
		d := deny(RuleTaskPersonForm, "bonsai task "+sub+" --yes refused: this is a subagent's call, and the guard cannot "+
			"read the task to tell whether the move is a person's ("+oneLine(err.Error())+")", "fix or name the task file: "+
			"bonsai check names what is wrong; or prepare the move without --yes and report it")
		d.Target = target(j.session, nil)
		return d
	case person:
		return refuse("moving " + oneLine(pos[0]) + " to " + oneLine(pos[1]) + " is a person's move")
	}
	return allow(RuleBonsaiCommand, "")
}

var taskIDRe = regexp.MustCompile(workspace.TaskIDPattern)

// personsMove reads the task id from its project's main checkout (the checkout holding dir) and the lanes in force,
// and reports whether moving it to to (a status, or with lane a lane, none for none) is a person's move. A move the
// rules never make is no person's: the command refuses it. An error: the task cannot be read.
func (j *judge) personsMove(dir, sub, id, to string) (bool, error) {
	if !taskIDRe.MatchString(id) {
		return false, fmt.Errorf("%s is not a task id", quote(id, 40))
	}
	chain := j.chain(filepath.Join(checkoutTop(dir), workspace.ConfigFile))
	if len(chain) == 0 {
		return false, errors.New("no linked project holds the folder it runs in")
	}
	l := j.listsOf(chain[0])
	if l.err != nil {
		return false, l.err
	}
	folder := docPlace(l.cfg, "task")
	if folder == "" {
		return false, errors.New("bonsai.yaml names no task folder")
	}
	entries, err := workspace.ReadTaskFiles(l.from, folder)
	if err != nil {
		return false, err
	}
	var hit *workspace.TaskEntry
	for i := range entries {
		if entries[i].ID == id {
			if hit != nil {
				return false, fmt.Errorf("two task files answer to %s", id)
			}
			hit = &entries[i]
		}
	}
	switch {
	case hit == nil:
		return false, fmt.Errorf("no task file in %s has the id %s", folder, id)
	case hit.Broken || hit.Task == nil:
		return false, fmt.Errorf("%s does not read as a task", hit.Path)
	}
	lock, err := workspace.LoadLock(l.from)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	lanes, err := workspace.Lanes(lock)
	if err != nil {
		return false, err
	}
	lane := ""
	if hit.Task.Lane != nil {
		lane = *hit.Task.Lane
	}
	var m workspace.Move
	var ok bool
	if sub == "lane" {
		if to == "none" {
			to = workspace.NoLane
		}
		m, ok = workspace.LaneChange(lanes, hit.Task.Status, lane, to)
	} else {
		m, ok = workspace.TaskMove(lanes, lane, hit.Task.Status, to)
	}
	return ok && m.By == workspace.ByPerson, nil
}
