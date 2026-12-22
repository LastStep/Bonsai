package format

import (
	"strconv"
	"strings"
)

// The generated kinds (spec §6, "Generated files"; format review R2.6): every kind of file or row Bonsai or an agent
// generates in a project, where it lives, how long it is kept by default, and what is never cleaned. GeneratedKinds
// is the one home of their defaults and their protections: bonsai init writes the defaults into bonsai.yaml's
// generated: section, the cleaner (internal/clean, step 5.2.6b) and check's warning on run reports read them, and base's
// generated-files skill (until step 5.5 its page, docs/reference/generated-files.md, step 5.2.6a) and the reference page of lists are generated from it. The kinds that take a
// rule are bonsai.workspace/1's generated properties, in the same order (TestGeneratedKindsAreTheSchemas holds the
// two equal: a new kind is an addition to the schema, a set change, and an entry here in the same commit).

// GeneratedKind is one kind of generated file.
type GeneratedKind struct {
	Kind       string // its name: a key of bonsai.yaml's generated:, when it takes a rule
	Where      string // where it lives
	What       string // one line: what it is
	Writer     string // who writes it
	KeepDays   *int64 // the default keep_days, nil for none (no age rule)
	KeepNewest *int64 // the default keep_newest, nil for none
	Age        string // what the age counts from, in words ("after a file's last line"); empty when KeepDays is nil
	Never      string // what is never cleaned, whatever the rule
	When       string // when it is cleaned (step 5.2.6b), "never, by Bonsai" where so
	Rule       bool   // it takes a rule in bonsai.yaml (false for the tasks table, rebuilt whole)
}

// DefaultWords is the default rule in words, built from KeepDays and KeepNewest so that the number is the one home:
// "30 days after a file's last line", "kept" when the kind has no default rule, and so on. Every page and comment
// that prints a default calls it.
func (k GeneratedKind) DefaultWords() string {
	if !k.Rule {
		return "a rebuild: nothing to clean"
	}
	var parts []string
	if k.KeepDays != nil {
		w := strconv.FormatInt(*k.KeepDays, 10) + " days"
		if k.Age != "" {
			w += " " + k.Age
		}
		parts = append(parts, w)
	}
	if k.KeepNewest != nil {
		parts = append(parts, "the newest "+strconv.FormatInt(*k.KeepNewest, 10))
	}
	if len(parts) == 0 {
		return "kept"
	}
	return strings.Join(parts, ", and ")
}

func days(n int64) *int64 { return &n }

func copyInt(p *int64) *int64 {
	if p == nil {
		return nil
	}
	return days(*p)
}

// GeneratedKinds are the generated kinds, in spec §6's order.
var GeneratedKinds = []GeneratedKind{
	{Kind: "log", Where: ".bonsai/local/log/", What: "the log, one file per session", KeepDays: days(30),
		Writer: "the recorder, from the hooks, one line at a time",
		Age:    "after a file's last line",
		Never:  "an open session's file, or one holding an ended session or subagent run with no row yet in .bonsai/sessions.md",
		When:   "at a session's end, after its session_end line, within a budget of 1 second, oldest first; what the budget leaves waits for the next end", Rule: true},
	{Kind: "asks", Where: ".bonsai/local/asks/", What: "questions for a person and their answers",
		Writer: "bonsai ask and bonsai answer (and the ladder runner, as its Bless), one day file a day",
		Never:  "a day file holding an open ask, or the answer or withdrawal of an ask whose filing stays (else it would read open again)",
		When:   "at a session's end, within the same budget; by default nothing, as the default keeps", Rule: true},
	{Kind: "ladder", Where: ".bonsai/local/ladder/", What: "ladder results by task and commit", KeepDays: days(7),
		Writer: "the ladder runner: <task>.json, the task's latest, and the same bytes at <task>/<commit>.json",
		Age:    "after the result's finished",
		Never:  "the result of a task that is not done or cut (a task not found, or whose file does not read, counts as not done)",
		When:   "at a session's end, and by the ladder runner after each run", Rule: true},
	{Kind: "run", Where: "the run reports' folder (documents.run)", What: "run reports, committed history",
		Writer: "the agent that did the work, in the run report format",
		Never:  "any, by Bonsai: past a rule, bonsai check lists them and a person deletes them",
		When:   "never, by Bonsai", Rule: true},
	{Kind: "sessions", Where: ".bonsai/sessions.md", What: "rows of the sessions table",
		Writer: "bonsai check --write, from the log",
		Never:  "rows of a task that is not done or cut (none is never protected), and rows whose span is still in the log (the next write would add them again)",
		When:   "in bonsai check --write, the only writer of the table", Rule: true},
	{Kind: "messages", Where: ".bonsai/local/messages/", What: "messages between agents", KeepDays: days(30),
		Writer: "bonsai message, one file per message, one folder per recipient, created new and never overwritten",
		Age:    "after a thread's last message",
		Never:  "an open thread (a brief with no report after it), whatever its age: it stays listed until a report answers it",
		When:   "at a session's end, with the log, within the same budget", Rule: true},
	{Kind: "agents", Where: ".bonsai/local/agents/", What: "each agent's state", KeepDays: days(30),
		Writer: "the guard: one folder per session, one file per agent with one line a call, and a tie file per brief",
		Age:    "after a session folder's last line",
		Never:  "a session's folder while its log file is kept or a brief one of its agents tied is kept; a brief's tie file while its thread is kept",
		When:   "at a session's end, with the log, within the same budget", Rule: true},
	{Kind: "tasks", Where: ".bonsai/tasks.md", What: "the tasks table",
		Writer: "bonsai check --write, from the task files",
		Never:  "-", When: "never: the table is rebuilt whole", Rule: false},
	{Kind: "bugs", Where: "the bugs page's place (documents.bugs, work/bugs.md by default)", What: "the bugs page, one row per bug file",
		Writer: "bonsai check --write, from the bug files (documents.bug), only while the page carries its generated marker or is missing with bug files there; a hand-kept register without the marker is never written",
		Never:  "-", When: "never: the page is rebuilt whole, and the bug files it comes from are committed documents, never cleaned", Rule: false},
	{Kind: "bug-lock", Where: ".bonsai/local/bug.lock", What: "the lock bonsai bug holds while it writes a bug file (an add takes the next free bug id under it; from Bonsai 1.1.0)",
		Writer: "every writing subcommand of bonsai bug (add, fix, wontfix, watch, reopen, edit), in the main checkout, removed when the write ends",
		Never:  "-", When: "never by the cleaner: bonsai bug removes it; one older than a minute is stale, and the next write takes it over", Rule: false},
	{Kind: "task-lock", Where: ".bonsai/local/task.lock", What: "the lock bonsai task holds while it reads and writes a task file (from Bonsai 1.2.0)",
		Writer: "bonsai task move and bonsai task lane with --yes, in the main checkout, removed when the write ends",
		Never:  "-", When: "never by the cleaner: bonsai task removes it; one older than a minute is stale, and the next write takes it over", Rule: false},
	{Kind: "stops", Where: ".bonsai/local/stops/", What: "a person's stops, one note per stopped task or agent, which the guard and the stop gate read (from Bonsai 1.2.0)",
		Writer: "bonsai stop, a person's command, in the main checkout (task-<id>.json, agent-<id>.json)",
		Never:  "any: a stop holds until a person lifts it", When: "never by the cleaner: bonsai stop --clear removes a note", Rule: false},
	{Kind: "cache", Where: ".bonsai/local/cache/sessions.json", What: "the sessions cache: each session log file's spans, by the file's size and modification time, so a run reads again only the log files that changed",
		Writer: "bonsai check (and check --write, and bonsai status, which runs it), rewritten whole when a log file changed",
		Never:  "-", When: "never by the cleaner: it is rebuilt from the log; deleting it is safe and costs only one slower run, which reads the whole log and writes it again", Rule: false},
}

// DefaultGenerated is bonsai.yaml's generated: section as init writes it: each kind's default rule.
func DefaultGenerated() Generated {
	g := Generated{}
	for _, k := range GeneratedKinds {
		keep := Keep{KeepDays: copyInt(k.KeepDays), KeepNewest: copyInt(k.KeepNewest)}
		switch k.Kind {
		case "log":
			g.Log = keep
		case "asks":
			g.Asks = keep
		case "ladder":
			g.Ladder = keep
		case "run":
			g.Run = keep
		case "sessions":
			g.Sessions = keep
		case "messages":
			g.Messages = keep
		case "agents":
			g.Agents = keep
		}
	}
	return g
}

// GeneratedKindOf finds a generated kind by its name.
func GeneratedKindOf(kind string) (GeneratedKind, bool) {
	for _, k := range GeneratedKinds {
		if k.Kind == kind {
			return k, true
		}
	}
	return GeneratedKind{}, false
}
