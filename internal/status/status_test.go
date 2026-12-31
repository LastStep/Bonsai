package status

// status --json's test: the document holds every field of bonsai.status/1 in the schema's order and validates against
// its schema; every field has a value where it applies, and null or [] only where contract §12 says it does not apply
// (doesNotApply, below: a field null or [] that is not listed fails, and so does a listed one holding something else
// than its listed value when it is empty). The walking skeleton's notBuiltYet list is gone: step 5.1.6 built its last
// two fields, needs and checks.

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/engine"
	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/schema"
	"github.com/LastStep/Bonsai/internal/testpack"
	"github.com/LastStep/Bonsai/internal/workspace"
)

// doesNotApply: the fields that print null or [] where they do not apply (contract §12), with what they print then,
// and when. Every other field always holds a value on exit 0.
var doesNotApply = map[string]string{
	"packs":          "[]",   // no pack is locked yet (no update has run)
	"labels":         "[]",   // no pack declares labels, and none is attached on this machine
	"lanes":          "[]",   // no pack defines lanes
	"status_command": "null", // status_writes is agents
	"person_only":    "[]",   // bonsai.yaml names none
	"problems":       "[]",   // check finds nothing
	"checks":         "null", // without --full
	"error":          "null", // nothing refused
	"ladder":         "null", // no result yet: the ladder runner (step 5.4.2) fills it
	"roles":          "[]",   // no linked pack declares a role (set 8; step 5.5.0)
}

const cfg = `format: bonsai.workspace/1   # comments are fine
id: ws-7kq2m4xw5r3t6y2u7p4a5c3e2b
name: example
packs:
  - id: test-pack
    source: "https://github.com/LastStep/bonsai-test-pack"
    ref: v0.1.0
protected: [".claude/**", "bonsai.yaml", "protected.txt"]
person_only: [".claude/**", "bonsai.yaml"]
`

// onlySourceProblem reports whether problems hold one sentence: the one every project linked to a local test pack
// has, its bonsai.yaml naming the pack by a local folder, an absolute path (check's absolute-path; spec §14 check 2).
func onlySourceProblem(v any) bool {
	l, ok := v.([]any)
	if !ok || len(l) != 1 {
		return false
	}
	s, _ := l[0].(string)
	return strings.HasPrefix(s, "bonsai.yaml's field packs[0].source holds the absolute path ") &&
		strings.Contains(s, "; next: a person names the pack's remote URL")
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=bonsai-test", "-c", "user.email=bonsai-test",
		"-c", "commit.gpgsign=false", "-c", "init.defaultBranch=main"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// project makes a git checkout with bonsai.yaml (none when yaml is "") and a temporary Bonsai home, isolated from
// the machine's git configuration and from any repository above the temporary folder.
func project(t *testing.T, yaml string) (root, home string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on the PATH: status finds a project through git")
	}
	tmp := t.TempDir()
	empty := filepath.Join(tmp, "gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", empty)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CEILING_DIRECTORIES", tmp)
	home = filepath.Join(tmp, "home")
	t.Setenv(workspace.HomeEnv, home)
	root = filepath.Join(tmp, "project")
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "init", "-q")
	if yaml != "" {
		if err := os.WriteFile(filepath.Join(root, "bonsai.yaml"), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, home
}

func real(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(r)
}

// checkShape holds a document to the schema: every field in order, valid, and the named list.
func checkShape(t *testing.T, doc schema.Object, failed bool) {
	t.Helper()
	out, err := schema.Encode(doc)
	if err != nil {
		t.Fatal(err)
	}
	back, err := schema.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	if msgs := schema.Validate(Schema(), back); len(msgs) != 0 {
		t.Errorf("does not validate against status.schema.json: %v\n%s", msgs, out)
	}
	if msgs := schema.CheckOrder(Schema(), back); len(msgs) != 0 {
		t.Errorf("out of the schema's order: %v", msgs)
	}
	props, _ := Schema().Get("properties")
	if got, want := strings.Join(back.(schema.Object).Keys(), " "), strings.Join(props.(schema.Object).Keys(), " "); got != want {
		t.Fatalf("fields\n  %s\nwant every field of bonsai.status/1 in order\n  %s", got, want)
	}
	for _, m := range back.(schema.Object) {
		shown := schema.Show(m.Value)
		switch want, listed := doesNotApply[m.Key]; {
		case m.Key == "error" && failed:
			// The error object (step 5.1.4b): a known word, a sentence, and a next step with who takes it.
			eo, ok := m.Value.(schema.Object)
			if !ok {
				t.Errorf("exit 3: error is %s, want the error object", shown)
				break
			}
			if _, known := format.ErrorWord(eo.String("code")); !known || eo.String("message") == "" {
				t.Errorf("exit 3: error %s has a word not in format.ErrorWords, or no message", shown)
			}
		case m.Key == "error":
			if m.Value != nil {
				t.Errorf("exit 0: error is %s, want null (nothing refused)", shown)
			}
		case failed && m.Key != "format" && m.Key != "bonsai" && m.Key != "problems":
			if m.Value != nil {
				t.Errorf("exit 3: %s is %s, want null", m.Key, shown)
			}
		case failed:
		case listed && (m.Value == nil || shown == "[]") && shown != want:
			t.Errorf("%s is %s where it does not apply, want %s", m.Key, shown, want)
		case !listed && (m.Value == nil || shown == "[]" || shown == "{}"):
			t.Errorf("%s is %s, but contract section 12 has it always apply: fill it, or list it in doesNotApply", m.Key, shown)
		}
	}
	for k := range doesNotApply {
		if _, ok := props.(schema.Object).Get(k); !ok {
			t.Errorf("doesNotApply names %s, which bonsai.status/1 does not have", k)
		}
	}
}

func TestStatusOfALinkedProject(t *testing.T) {
	root, home := project(t, cfg)
	for _, dir := range []string{root, filepath.Join(root, "sub")} {
		doc, code := Build(dir, "dev")
		if code != ExitOK {
			t.Fatalf("exit %d: %s", code, schema.Show(doc))
		}
		checkShape(t, doc, false)
		r := real(t, root)
		key, _ := workspace.MachineKey(root)
		want := map[string]string{
			"format":      `"bonsai.status/1"`,
			"bonsai":      `"dev"`,
			"mode":        `"offline"`,
			"workspace":   `{"id":"ws-7kq2m4xw5r3t6y2u7p4a5c3e2b","name":"example","root":` + schema.Show(r) + `}`,
			"home":        `{"path":` + schema.Show(filepath.ToSlash(home)) + `,"key":"` + key + `"}`,
			"local":       `{"log":` + schema.Show(r+"/.bonsai/local/log") + `,"asks":` + schema.Show(r+"/.bonsai/local/asks") + `,"ladder":` + schema.Show(r+"/.bonsai/local/ladder") + `}`,
			"person_only": `[".claude/**","bonsai.yaml"]`,
			"packs":       `[]`,
			"files":       `{"changed":0,"missing":0,"format0_changed":0}`,
			// bonsai.yaml names a pack, but no update has run: check's findings (contract §12).
			"problems": `[".bonsai/lock.json: is missing; next: link the project again from bonsai.yaml (a pack's code also needs --allow-exec, a person's consent, which init names), run: bonsai init --yes",` +
				`".bonsai/.gitignore is missing, so .bonsai/local/ could be committed; next: run: bonsai update --yes"]`,
		}
		for k, w := range want {
			v, _ := doc.Get(k)
			if got := schema.Show(v); got != w {
				t.Errorf("%s = %s, want %s", k, got, w)
			}
		}
		for _, k := range []string{"root", "path"} {
			for _, f := range []string{"workspace", "home"} {
				v, _ := doc.Get(f)
				if s := v.(schema.Object).String(k); strings.Contains(s, `\`) {
					t.Errorf("%s.%s holds a backslash: %s", f, k, s)
				}
			}
		}
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Errorf("status wrote the home: it writes nothing")
	}
}

// In a worktree, root, home key and local are the main checkout's; the id and name are the worktree's bonsai.yaml.
func TestStatusInAWorktree(t *testing.T) {
	root, _ := project(t, cfg)
	gitRun(t, root, "add", "bonsai.yaml")
	gitRun(t, root, "commit", "-q", "-m", "link")
	wt := filepath.Join(filepath.Dir(root), "project-wt")
	gitRun(t, root, "worktree", "add", "-q", wt)
	doc, code := Build(wt, "dev")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, schema.Show(doc))
	}
	checkShape(t, doc, false)
	ws, _ := doc.Get("workspace")
	if got := ws.(schema.Object).String("root"); got != real(t, root) {
		t.Errorf("root %s, want the main checkout %s", got, real(t, root))
	}
	mainDoc, _ := Build(root, "dev")
	h1, _ := doc.Get("home")
	h2, _ := mainDoc.Get("home")
	if !schema.Equal(h1, h2) {
		t.Errorf("a worktree has another machine folder: %s, %s", schema.Show(h1), schema.Show(h2))
	}
}

// Exit 3: format, bonsai and problems filled, every other field null, one problem naming its next step.
func TestStatusExit3(t *testing.T) {
	cases := []struct {
		name, yaml, want, code string
	}{
		{"no bonsai.yaml", "", "bonsai.yaml: is not in this checkout", "not-linked"},
		{"a refused bonsai.yaml", "format: bonsai.workspace/1\nid: 0755\n", "bonsai.yaml line 2: the plain value \"0755\"", "bad-config"},
		{"a newer bonsai.yaml", "format: bonsai.workspace/2\n", "format too new", "bad-config"},
		{"a format-0 bonsai.yaml", "id: x\n", "no format: line first", "bad-config"},
		{"format: and a tab", "format:\tbonsai.workspace/1\nid: ws-7kq2m4xw5r3t6y2u7p4a5c3e2b\nname: x\n", "bonsai.yaml line 1: a tab between the key's colon and its value", "bad-config"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root, _ := project(t, c.yaml)
			doc, code := Build(root, "dev")
			if code != ExitRuntime {
				t.Fatalf("exit %d, want 3", code)
			}
			checkShape(t, doc, true)
			p, _ := doc.Get("problems")
			list := p.([]any)
			if len(list) != 1 || !strings.Contains(list[0].(string), c.want) || !strings.Contains(list[0].(string), "; next: ") ||
				(c.name == "format: and a tab" && strings.Contains(list[0].(string), "no format: line first")) {
				t.Errorf("problems %s, want one holding %q and a next step", schema.Show(p), c.want)
			}
			if text := Text(doc); !strings.HasPrefix(text, "bonsai status  cannot read this workspace\nProblems  ") ||
				!strings.Contains(flat(text), c.want) {
				t.Errorf("text %q", text)
			}
			if e, _ := doc.Get("error"); e.(schema.Object).String("code") != c.code {
				t.Errorf("error %s, want the word %s", schema.Show(e), c.code)
			}
		})
	}
	t.Run("outside git", func(t *testing.T) {
		project(t, "")
		outside := t.TempDir()
		t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(outside))
		doc, code := Build(outside, "dev")
		if code != ExitRuntime {
			t.Fatalf("exit %d", code)
		}
		checkShape(t, doc, true)
		if p, _ := doc.Get("problems"); !strings.Contains(schema.Show(p), "is not inside a git checkout") {
			t.Errorf("problems %s", schema.Show(p))
		}
		e, _ := doc.Get("error")
		next, _ := e.(schema.Object).Get("next")
		if e.(schema.Object).String("code") != "not-a-checkout" || next.(schema.Object).String("who") != "agent" {
			t.Errorf("error %s", schema.Show(e))
		}
	})
}

// The JSON and the text are byte-stable and ASCII, whatever the paths hold.
func TestStatusIsByteStableAndASCII(t *testing.T) {
	root, _ := project(t, strings.Replace(cfg, `"protected.txt"`, `"caf`+"\xc3\xa9"+`.txt"`, 1)+"")
	nonASCII := filepath.Join(filepath.Dir(root), "proj-caf\xc3\xa9")
	if err := os.Rename(root, nonASCII); err != nil {
		t.Fatal(err)
	}
	doc, code := Build(nonASCII, "dev")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, schema.Show(doc))
	}
	first, _ := schema.Encode(doc)
	for i := 0; i < 5; i++ {
		again, _ := Build(nonASCII, "dev")
		out, _ := schema.Encode(again)
		if !bytes.Equal(out, first) {
			t.Fatal("two builds print differently")
		}
	}
	text := Text(doc)
	for _, s := range []string{string(first), text} {
		for i := 0; i < len(s); i++ {
			if s[i] > 0x7e || (s[i] < 0x20 && s[i] != '\n') {
				t.Fatalf("byte %d is %#x: not ASCII", i, s[i])
			}
		}
	}
	// The workspace row: its label, its name, its id and the words that say what the id is, each in its own column; the
	// person-only paths one to a row; the machine folder's name right beside its words.
	for _, raw := range []string{"\nWorkspace        example  ws-7kq2m4xw5r3t6y2u7p4a5c3e2b  every clone and worktree of this project\n",
		"\nPerson-only      .claude/**\n                 bonsai.yaml\n"} {
		if !strings.Contains(text, raw) {
			t.Errorf("the text lacks %q:\n%s", raw, text)
		}
	}
	if !regexp.MustCompile(`workspaces/r-[0-9a-f]+\s+this project's machine folder\n`).MatchString(text) {
		t.Errorf("the machine folder's row:\n%s", text)
	}
	if !strings.Contains(string(first), `proj-caf\u00e9`) || !strings.Contains(text, `proj-caf\u00e9`) {
		t.Errorf("the non-ASCII path is not escaped:\n%s\n%s", first, text)
	}
	for _, want := range []string{" bonsai.yaml this project's",
		" .bonsai/local/ the log, questions for you and their answers, ladder results, messages between agents. Never committed. ",
		"Problems .bonsai/lock.json: is missing; next: link the project again from bonsai.yaml",
		"Packs none locked ", " a copy meant as a new project needs its own id: bonsai init --new-id"} {
		if !strings.Contains(flat(text), want) {
			t.Errorf("the text lacks %q:\n%s", want, text)
		}
	}
}

// A project linked by the engine: packs from the lock with their state, file counts, and check's findings as
// problems (contract §12).
func TestStatusOfAProjectTheEngineLinked(t *testing.T) {
	tmp := t.TempDir()
	if r, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = r
	}
	home := testpack.Isolate(t, tmp)
	pack := testpack.Build(t, tmp)
	root := testpack.Project(t, tmp, "linked")
	// --allow-exec: the test pack's hook line is a pack's code, which a first link writes only with it (step 5.1.1).
	p, err := engine.Build(engine.Request{Command: "init", Dir: root, Home: home, Version: "test", AllowExec: true,
		Init: &engine.InitValues{Name: "linked", Source: pack.Source, Ref: pack.A}})
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Apply(p); err != nil {
		t.Fatal(err)
	}
	doc, code := Build(root, "dev")
	if code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	checkShape(t, doc, false)
	for k, want := range map[string]string{
		"packs": `[{"id":"demo-pack","version":"0.1.0","commit":"` + pack.A + `","state":"ok","ref":"` + pack.A + `","newer":null}]`,
		"files": `{"changed":0,"missing":0,"format0_changed":0}`,
	} {
		if v, _ := doc.Get(k); schema.Show(v) != want {
			t.Errorf("%s = %s, want %s", k, schema.Show(v), want)
		}
	}
	if v, _ := doc.Get("problems"); !onlySourceProblem(v) {
		t.Errorf("problems = %s, want the local source's one", schema.Show(v))
	}
	if err := os.WriteFile(filepath.Join(root, "demo", "guide.md"), []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, _ = Build(root, "dev")
	checkShape(t, doc, false)
	if v, _ := doc.Get("packs"); !strings.Contains(schema.Show(v), `"state":"changed"`) {
		t.Errorf("packs %s", schema.Show(v))
	}
	if v, _ := doc.Get("files"); schema.Show(v) != `{"changed":1,"missing":0,"format0_changed":0}` {
		t.Errorf("files %s", schema.Show(v))
	}
	text := Text(doc)
	if !strings.Contains(flat(text), "Packs demo-pack 0.1.0 at "+pack.A[:7]+" changed ") || !strings.Contains(flat(text), "demo/guide.md was edited") {
		t.Errorf("text:\n%s", text)
	}
}

// Step 5.1.5's fields, from a project linked to a pack that declares lanes, labels and document kinds, with this
// machine's settings and a running task: documents, labels, lanes, status_writes, status_command and active_task.
func TestStatusFromTheLockAndTheMachine(t *testing.T) {
	tmp := t.TempDir()
	if r, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = r
	}
	home := testpack.Isolate(t, tmp)
	t.Setenv("BONSAI_TASK", "")
	t.Setenv("CLAUDE_PROJECT_DIR", "")
	src, shas := testpack.DeclaringPack(t, tmp)
	root := testpack.Project(t, tmp, "linked")
	p, err := engine.Build(engine.Request{Command: "init", Dir: root, Home: home, Version: "test",
		Init: &engine.InitValues{Name: "demo", Source: src, Ref: shas[0]}})
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Apply(p); err != nil {
		t.Fatal(err)
	}
	task := "---\nformat: bonsai.task/1\nid: T-0901\ntitle: x\nstatus: running\nlane: light\ndone_when: []\ndepends_on: []\n" +
		"blocked_by: null\ncreated: null\nstarted: null\nfinished: null\nlabels: {}\n---\n"
	write := func(path, content string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "work", "tasks", "T-0901-x.md"), task)
	machine, err := workspace.MachineDir(home, root)
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(machine, "settings.json"), `{"status_writes": "command", "status_command": "tracker move"}`)
	doc, code := Build(root, "dev")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, schema.Show(doc))
	}
	checkShape(t, doc, false)
	want := map[string]string{
		"labels": `[{"namespace":"bonsai","from":"base","version":1,"definitions":[` +
			`{"name":"bonsai.allows","kind":"list","values":[],"items":"text","pattern":null,"max":null,"kinds":["task"],"set_by":"agent","grants":true,"description":"Protected paths this task may change, as globs."},` +
			`{"name":"bonsai.branch","kind":"text","values":[],"items":null,"pattern":"^[A-Za-z0-9._/-]{1,100}$","max":null,"kinds":["task"],"set_by":"agent","grants":false,"description":"The branch the task is built on; empty means the base branch."}]}]`,
		"lanes":          `[{"name":"light","approve_first":false,"close":"agent","from":"base"},{"name":"full","approve_first":true,"close":"person","from":"base"}]`,
		"status_writes":  `"command"`,
		"status_command": `"tracker move"`,
		"active_task":    `{"id":"T-0901","how":"running","why":null}`,
	}
	for k, w := range want {
		if v, _ := doc.Get(k); schema.Show(v) != w {
			t.Errorf("%s = %s, want %s", k, schema.Show(v), w)
		}
	}
	// Set 15: the move rules, every kind with statuses: the task's in no lane and the pack's two lanes, with its lane
	// changes; the bug's; the pack's plan kind's declared moves.
	mv, _ := doc.Get("moves")
	count := map[string]int{}
	var planMoves, cutMoves []string
	for _, m := range mv.([]any) {
		mo := m.(schema.Object)
		lane, _ := mo.Get("lane")
		count[mo.String("kind")+"/"+mo.String("field")+"/"+schema.Show(lane)]++
		if mo.String("kind") == "plan" {
			planMoves = append(planMoves, schema.Show(mo))
		}
		if mo.String("kind") == "task" && mo.String("field") == "status" && mo.String("from") == "cut" {
			cutMoves = append(cutMoves, schema.Show(mo))
		}
	}
	if count["task/status/null"] != 44 || count[`task/status/"light"`] != 44 || count[`task/status/"full"`] != 44 ||
		count["task/lane/null"] != 2 || count[`task/lane/"light"`] != 2 || count[`task/lane/"full"`] != 2 ||
		count["bug/status/null"] != 7 {
		t.Errorf("moves counted %v", count)
	}
	var back []string
	for _, lane := range []string{"null", `"full"`, `"light"`} {
		for _, to := range []string{"plan", "todo"} {
			back = append(back, `{"kind":"task","field":"status","lane":`+lane+`,"from":"cut","to":"`+to+`","by":"person","needs":[],"effects":["status","finished"]}`)
		}
	}
	if got := strings.Join(cutMoves, "\n"); got != strings.Join(back, "\n") {
		t.Errorf("the moves out of cut:\n%s\nwant\n%s", got, strings.Join(back, "\n"))
	}
	if got := strings.Join(planMoves, " "); got != `{"kind":"plan","field":"status","lane":null,"from":"approved","to":"done","by":"agent","needs":[],"effects":["status"]} `+
		`{"kind":"plan","field":"status","lane":null,"from":"draft","to":"approved","by":"person","needs":[],"effects":["status","approved"]}` {
		t.Errorf("the plan kind's moves: %s", got)
	}
	// Set 15: definitions attached on this machine are printed whole too, after the packs'.
	write(filepath.Join(machine, workspace.MachineLabelsDir, "acme.yaml"), "format: bonsai.labels/1\nnamespace: acme\nversion: 2\n"+
		"labels:\n  - name: acme.priority\n    kind: choice\n    values: [now, later]\n    items: null\n    pattern: null\n"+
		"    max: null\n    kinds: [task]\n    set_by: outside\n    grants: false\n    description: \"How soon.\"\n")
	attached, _ := Build(root, "dev")
	checkShape(t, attached, false)
	if v, _ := attached.Get("labels"); !strings.HasSuffix(schema.Show(v), `{"namespace":"acme","from":"machine","version":2,"definitions":[`+
		`{"name":"acme.priority","kind":"choice","values":["now","later"],"items":null,"pattern":null,"max":null,"kinds":["task"],"set_by":"outside","grants":false,"description":"How soon."}]}]`) {
		t.Errorf("labels with one attached on the machine: %s", schema.Show(v))
	}
	if err := os.Remove(filepath.Join(machine, workspace.MachineLabelsDir, "acme.yaml")); err != nil {
		t.Fatal(err)
	}
	docs, _ := doc.Get("documents")
	var kinds []string
	for _, d := range docs.([]any) {
		kinds = append(kinds, d.(schema.Object).String("kind")+"@"+d.(schema.Object).String("from"))
	}
	if strings.Join(kinds, " ") != "task@bonsai run@bonsai state@bonsai answers@bonsai memory@bonsai tasks@bonsai sessions@bonsai bug@bonsai bugs@bonsai plan@base notes@base" {
		t.Errorf("documents %v", kinds)
	}
	// Set 14: the bug folder with its statuses, moves and stamp, and the bugs page, a generated file kind. documents
	// holds no bug of its own: a bug file that does not read is check's finding, which problems carries as it carries
	// a task file's.
	write(filepath.Join(root, "work", "bugs", "BUG-001.md"), "---\nformat: bonsai.bug/1\nid: [unclosed\n---\n")
	doc, _ = Build(root, "dev")
	docs, _ = doc.Get("documents")
	var bugKinds []string
	for _, d := range docs.([]any) {
		if k := d.(schema.Object).String("kind"); k == "bug" || k == "bugs" {
			bugKinds = append(bugKinds, schema.Show(d))
		}
	}
	if got := strings.Join(bugKinds, "\n"); got != `{"kind":"bug","from":"bonsai","path":"work/bugs","id":"^BUG-[0-9]{3,6}$","format":"bonsai.bug",`+
		`"statuses":["open","fixed","wontfix","watched"],"agent":[["open","fixed"],["open","wontfix"],["open","watched"],["watched","open"],`+
		`["watched","fixed"],["fixed","open"],["wontfix","open"]],"stamp":{"fixed":"closed","wontfix":"closed"},"task_field":"task"}`+"\n"+
		`{"kind":"bugs","from":"bonsai","file":"work/bugs.md","format":"bonsai.bugs"}` {
		t.Errorf("the bug kinds:\n%s", got)
	}
	if v, _ := doc.Get("problems"); !strings.Contains(schema.Show(v), "work/bugs/BUG-001.md does not read as bonsai.bug/1") {
		t.Errorf("a broken bug file is not among problems: %s", schema.Show(v))
	}
	// BONSAI_TASK names a task for this project's session; another project's session does not count.
	t.Setenv("BONSAI_TASK", "T-0999")
	doc, _ = Build(root, "dev")
	if v, _ := doc.Get("active_task"); !strings.Contains(schema.Show(v), "no task file has the named id (T-0999)") {
		t.Errorf("named: %s", schema.Show(v))
	}
	t.Setenv("CLAUDE_PROJECT_DIR", testpack.Project(t, tmp, "elsewhere"))
	doc, _ = Build(root, "dev")
	if v, _ := doc.Get("active_task"); schema.Show(v) != want["active_task"] {
		t.Errorf("another project's session: %s", schema.Show(v))
	}
	if txt := Text(doc); !strings.Contains(txt, "\nActive task      T-0901  running\n") || !strings.Contains(txt, "\nStatus writes    command  ") {
		t.Errorf("text:\n%s", txt)
	}
}

// needs: the Claude Code floor first (kind tool, never a problem), each locked pack after it; a pack's
// needs.claude_code above Bonsai's own raises the floor (spec §7), read from the lock's declares.
func TestStatusNeeds(t *testing.T) {
	tmp := t.TempDir()
	if r, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = r
	}
	home := testpack.Isolate(t, tmp)
	src, shas := testpack.Fixture(t, tmp, "needy", map[string]string{
		".claude-plugin/plugin.json": `{"name": "needy", "description": "A fixture pack."}` + "\n",
		"bonsai/pack.yaml": "format: bonsai.pack/1\nid: needy\nversion: \"0.3.0\"\nneeds:\n  claude_code: \"2.1.400\"\n" +
			"files: []\nhooks: []\ndeny: []\n",
	})
	root := testpack.Project(t, tmp, "needy-project")
	p, err := engine.Build(engine.Request{Command: "init", Dir: root, Home: home, Version: "test",
		Init: &engine.InitValues{Name: "needy", Source: src, Ref: shas[0]}})
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Apply(p); err != nil {
		t.Fatal(err)
	}
	doc, code := Build(root, "dev")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, schema.Show(doc))
	}
	checkShape(t, doc, false)
	want := `[{"kind":"tool","id":null,"name":"claude-code","source":null,"version":">=2.1.400"},` +
		`{"kind":"pack","id":"needy","name":null,"source":` + schema.Show(src) + `,"version":"0.3.0"}]`
	if v, _ := doc.Get("needs"); schema.Show(v) != want {
		t.Errorf("needs %s\nwant  %s", schema.Show(v), want)
	}
	if v, _ := doc.Get("problems"); !onlySourceProblem(v) {
		t.Errorf("a floor is never a problem: %s", schema.Show(v))
	}
}

// fakeCLI answers claude plugin list.
type fakeCLI struct {
	list    []engine.InstalledPlugin
	err     error
	markets []string
}

func (f fakeCLI) List(string) ([]engine.InstalledPlugin, error) { return f.list, f.err }
func (f fakeCLI) Install(string, string) (engine.InstallResult, error) {
	return engine.InstallResult{}, errors.New("status never installs")
}
func (f fakeCLI) Uninstall(string, string) (engine.InstallResult, error) {
	return engine.InstallResult{}, errors.New("status never uninstalls")
}

// Marketplaces answers with markets; nil: Claude Code could not say.
func (f fakeCLI) Marketplaces(string) ([]string, error) {
	if f.markets == nil {
		return nil, errors.New("could not say")
	}
	return f.markets, nil
}

// --full adds checks: the pack's newer release tags (git ls-remote of the pack's own repository, no network), its
// plugin as Claude Code reports it, Claude Code's version against the floor, and the MCP servers the packs' needs
// name (none in formats set 4); a pack whose plugin is not installed here is a needs entry of kind plugin. Asking
// nothing, or failing to ask, gives unknown, never a problem.
func TestStatusFull(t *testing.T) {
	tmp := t.TempDir()
	if r, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = r
	}
	home := testpack.Isolate(t, tmp)
	pack := testpack.Build(t, tmp)
	testpack.Tag(t, pack.Source, "v0.1.0", pack.A)
	testpack.Tag(t, pack.Source, "v0.2.0", pack.B)
	testpack.Tag(t, pack.Source, "v0.10.0", pack.C)
	testpack.Tag(t, pack.Source, "other-v9.0.0", pack.D)
	root := testpack.Project(t, tmp, "full")
	p, err := engine.Build(engine.Request{Command: "init", Dir: root, Home: home, Version: "test", AllowExec: true,
		Init: &engine.InitValues{Name: "full", Source: pack.Source, Ref: "v0.1.0"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Apply(p); err != nil {
		t.Fatal(err)
	}
	doc, code := BuildWith(root, "dev", Options{Full: true, Plugins: fakeCLI{}, Claude: func() (string, error) { return "2.1.300 (Claude Code)", nil }})
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, schema.Show(doc))
	}
	checkShape(t, doc, false)
	market := engine.MarketplaceName("full", []string{pack.A})
	want := `{"packs":[{"id":"demo-pack","version":"0.1.0","ref":"v0.1.0","newer":["v0.2.0","v0.10.0"],"why":null}],` +
		`"plugins":[{"id":"demo-pack","plugin":"demo-pack@` + market + `","installed":false,"why":"not installed for this checkout; to install it, run: bonsai update"}],` +
		`"claude_code":{"version":"2.1.300","floor":"2.1.294","from":"bonsai","state":"ok","why":null},"mcp":[]}`
	if v, _ := doc.Get("checks"); schema.Show(v) != want {
		t.Errorf("checks %s\nwant   %s", schema.Show(v), want)
	}
	if v, _ := doc.Get("mode"); v != ModeFull {
		t.Errorf("mode %v", v)
	}
	if v, _ := doc.Get("needs"); !strings.Contains(schema.Show(v), `{"kind":"plugin","id":"demo-pack","name":null,`) {
		t.Errorf("a plugin not installed here is not a needs entry of kind plugin: %s", schema.Show(v))
	}
	// Not installed, and Claude Code has not registered the marketplace (first-time trust): the person's step, then
	// the command (step 5.1.7); still a needs entry of kind plugin.
	doc, _ = BuildWith(root, "dev", Options{Full: true, Plugins: fakeCLI{markets: []string{}}, Claude: func() (string, error) { return "2.1.300", nil }})
	checkShape(t, doc, false)
	if v, _ := doc.Get("checks"); !strings.Contains(schema.Show(v), `"installed":false,"why":"Claude Code has not registered this checkout's marketplace `+
		market+` yet (first-time trust): a person opens Claude Code in this checkout and accepts its trust question`) ||
		!strings.Contains(schema.Show(v), `then run: bonsai update"`) {
		t.Errorf("trust: checks %s", schema.Show(v))
	}
	if v, _ := doc.Get("needs"); !strings.Contains(schema.Show(v), `{"kind":"plugin","id":"demo-pack","name":null,`) {
		t.Errorf("trust: needs %s", schema.Show(v))
	}
	// Installed at the lock's commit: kind pack. Claude Code older than the floor: old, never a problem.
	installed := fakeCLI{list: []engine.InstalledPlugin{{ID: "demo-pack@" + market, Version: pack.A[:12], Scope: "project", Enabled: true, ProjectPath: root}}}
	doc, _ = BuildWith(root, "dev", Options{Full: true, Plugins: installed, Claude: func() (string, error) { return "2.1.100", nil }})
	checkShape(t, doc, false)
	if v, _ := doc.Get("needs"); strings.Contains(schema.Show(v), `"kind":"plugin"`) {
		t.Errorf("installed, still kind plugin: %s", schema.Show(v))
	}
	if v, _ := doc.Get("checks"); !strings.Contains(schema.Show(v), `"state":"old"`) || !strings.Contains(schema.Show(v), `"installed":true`) {
		t.Errorf("checks %s", schema.Show(v))
	}
	if v, _ := doc.Get("problems"); !onlySourceProblem(v) {
		t.Errorf("an old Claude Code is a problem: %s", schema.Show(v))
	}
	// Nothing to ask, and a source whose tags cannot be read: unknown, with why.
	doc, _ = BuildWith(root, "dev", Options{Full: true, Tags: func(string) ([]string, error) { return nil, errors.New("git ls-remote failed: no network") }})
	checkShape(t, doc, false)
	v, _ := doc.Get("checks")
	for _, w := range []string{`"newer":[],"why":"git ls-remote failed: no network"`, `"installed":null,"why":"Claude Code could not be asked: claude is not on the PATH"`,
		`"version":null,"floor":"2.1.294","from":"bonsai","state":"unknown","why":"Claude Code is not on the PATH"`} {
		if !strings.Contains(schema.Show(v), w) {
			t.Errorf("checks %s lacks %s", schema.Show(v), w)
		}
	}
	if v, _ := doc.Get("needs"); strings.Contains(schema.Show(v), `"kind":"plugin"`) {
		t.Errorf("not asked, yet kind plugin: %s", schema.Show(v))
	}
	// Without --full: no checks, offline, and Claude Code never asked.
	asked := false
	doc, _ = BuildWith(root, "dev", Options{Claude: func() (string, error) { asked = true; return "", nil }})
	if v, _ := doc.Get("checks"); v != nil || asked {
		t.Errorf("checks without --full: %s (Claude Code asked: %v)", schema.Show(v), asked)
	}
	if v, _ := doc.Get("mode"); v != Mode {
		t.Errorf("mode %v", v)
	}
}

// BUG-014: --full reads a pack kept in a subfolder of its repository (bonsai.yaml's path set) as releasing only under
// its own name, so Bonsai's own v0.4.3 is not "a newer base"; the same tags are the releases of a pack at the top.
func TestStatusFullSubfolderPackTags(t *testing.T) {
	tmp := t.TempDir()
	if r, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = r
	}
	home := testpack.Isolate(t, tmp)
	pack := testpack.Build(t, tmp)
	testpack.Tag(t, pack.Source, "v0.1.0", pack.A)
	root := testpack.Project(t, tmp, "sub")
	p, err := engine.Build(engine.Request{Command: "init", Dir: root, Home: home, Version: "test", AllowExec: true,
		Init: &engine.InitValues{Name: "sub", Source: pack.Source, Ref: "v0.1.0"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Apply(p); err != nil {
		t.Fatal(err)
	}
	remote := func(string) ([]string, error) { return []string{"v0.1.0", "v0.4.3", "v1.0.0", "demo-pack-v0.2.0"}, nil }
	newer := func() string {
		doc, _ := BuildWith(root, "dev", Options{Full: true, Tags: remote, Plugins: fakeCLI{}, Claude: func() (string, error) { return "2.1.300", nil }})
		v, _ := doc.Get("checks")
		packs, _ := v.(schema.Object).Get("packs")
		first := packs.([]any)[0].(schema.Object)
		n, _ := first.Get("newer")
		return schema.Show(n)
	}
	file := filepath.Join(root, "bonsai.yaml")
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	// Ref a commit, so the ref's own prefix does not decide: at the top the bare tags count.
	at := strings.Replace(string(body), `ref: "v0.1.0"`, `ref: "main"`, 1)
	if at == string(body) {
		t.Fatalf("bonsai.yaml has no ref line to change:\n%s", body)
	}
	if err := os.WriteFile(file, []byte(at), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := newer(), `["demo-pack-v0.2.0","v0.4.3","v1.0.0"]`; got != want {
		t.Errorf("a pack at the top: newer %s, want %s", got, want)
	}
	sub := strings.Replace(at, "path: null                        # the pack's folder inside", "path: packs/demo                  # the pack's folder inside", 1)
	if sub == at {
		t.Fatalf("bonsai.yaml has no path line to change:\n%s", at)
	}
	if err := os.WriteFile(file, []byte(sub), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := newer(), `["demo-pack-v0.2.0"]`; got != want {
		t.Errorf("a pack in a subfolder: newer %s, want %s", got, want)
	}
}

// status --active: the active task alone, the same answer as status --json's active_task; Bonsai not reading the
// workspace is an error with its word.
func TestStatusActive(t *testing.T) {
	root, _ := project(t, strings.Replace(cfg, "person_only:", "documents:\n  task: work/tasks\n  run: work/runs\n  answers: work/answers.md\n"+
		"  memory: work/memory\n  protocols: work/protocols\nperson_only:", 1))
	t.Setenv("BONSAI_TASK", "")
	t.Setenv("CLAUDE_PROJECT_DIR", "")
	write := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("work/tasks/T-0901-x.md", "---\nformat: bonsai.task/1\nid: T-0901\ntitle: x\nstatus: running\n---\n")
	a, e := Active(filepath.Join(root, "sub"))
	if e != nil || schema.Show(a.Object()) != `{"id":"T-0901","how":"running","why":null}` {
		t.Fatalf("active %s %v", schema.Show(a.Object()), e)
	}
	doc, _ := Build(root, "dev")
	if at, _ := doc.Get("active_task"); !schema.Equal(at, a.Object()) {
		t.Errorf("status --json's active_task %s, --active %s", schema.Show(at), schema.Show(a.Object()))
	}
	if msgs := schema.Validate(ActiveSchema(), a.Object()); len(msgs) > 0 {
		t.Errorf("does not fit active_task's schema: %v", msgs)
	}
	write("work/tasks/T-0902-y.md", "---\nformat: bonsai.task/1\nid: T-0902\ntitle: another\nstatus: running\n---\n")
	if a, _ := Active(root); a.ID != "" || !strings.Contains(schema.Show(a.Object()), "two or more tasks read running") {
		t.Errorf("two running: %s", schema.Show(a.Object()))
	}
	outside := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(outside))
	if _, e := Active(outside); e == nil || e.Code != "not-a-checkout" {
		t.Errorf("outside git: %v", e)
	}
}

// approve_first reads git history, so status's default leaves it out of problems (cheap, for a program that runs it
// often) and --full adds it, as check reports it.
func TestStatusHistoryOnlyWithFull(t *testing.T) {
	tmp := t.TempDir()
	if r, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = r
	}
	home := testpack.Isolate(t, tmp)
	src, shas := testpack.DeclaringPack(t, tmp)
	root := testpack.Project(t, tmp, "history")
	p, err := engine.Build(engine.Request{Command: "init", Dir: root, Home: home, Version: "test",
		Init: &engine.InitValues{Name: "demo", Source: src, Ref: shas[0]}})
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Apply(p); err != nil {
		t.Fatal(err)
	}
	task := "---\nformat: bonsai.task/1\nid: T-0901\ntitle: x\nstatus: running\nlane: full\n---\n"
	if err := os.MkdirAll(filepath.Join(root, "work", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "work", "tasks", "T-0901-x.md"), []byte(task), 0o644); err != nil {
		t.Fatal(err)
	}
	testpack.Git(t, root, "add", "-A")
	testpack.Git(t, root, "commit", "-q", "-m", "a task running with no approval")
	doc, _ := Build(root, "dev")
	if v, _ := doc.Get("problems"); strings.Contains(schema.Show(v), "approved") {
		t.Errorf("the default read git history: %s", schema.Show(v))
	}
	doc, _ = BuildWith(root, "dev", Options{Full: true})
	if v, _ := doc.Get("problems"); !strings.Contains(schema.Show(v), "T-0901 (work/tasks/T-0901-x.md) reads running in the lane full") {
		t.Errorf("--full: %s", schema.Show(v))
	}
}

// flat is text with its line breaks and runs of spaces made single spaces: the human text wraps to its width.
func flat(s string) string { return strings.Join(strings.Fields(s), " ") }
