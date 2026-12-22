package main

// bonsai stop (stop.go): a task and an agent stopped, listed and freed, each logged; refused in an agent's session but
// for --list; a task that is not there, a note that does not read, bad input, and a worktree's stop in the main checkout.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LastStep/Bonsai/internal/format"
	"github.com/LastStep/Bonsai/internal/stops"
	"github.com/LastStep/Bonsai/internal/testpack"
)

// stopJSON runs bonsai stop with --json and reads its document.
func (c *cli) stopJSON(args ...string) (int, *format.StopDoc) {
	c.t.Helper()
	code, out, errOut := c.run("", append(append([]string{"stop"}, args...), "--json")...)
	doc, err := format.ReadStopDoc([]byte(out))
	if err != nil {
		c.t.Fatalf("bonsai stop %v --json: %d, not a bonsai.stop/1 document (%v)\n%s%s", args, code, err, out, errOut)
	}
	return code, doc
}

func stopError(d *format.StopDoc) string {
	if d.Error == nil {
		return ""
	}
	return d.Error.Code
}

// halts gives the log's halt records as "target kind reason text", oldest first.
func (c *cli) halts() []string {
	c.t.Helper()
	files, _ := filepath.Glob(filepath.Join(c.root, ".bonsai", "local", "log", "*.ndjson"))
	var out []string
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			c.t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			var m map[string]any
			if json.Unmarshal([]byte(line), &m) == nil && m["event"] == "halt" {
				why, _ := m["reason"].(string)
				out = append(out, m["target"].(string)+" "+m["kind"].(string)+" ["+why+"] "+m["text"].(string))
			}
		}
	}
	return out
}

func TestStopListClear(t *testing.T) {
	c := newCLI(t)
	c.moveCase("running", "light")
	if code, d := c.stopJSON("--list"); code != 0 || d.Result != "listed" || len(d.Stops) != 0 {
		t.Fatalf("an empty list: %d %+v", code, d)
	}
	code, d := c.stopJSON("T-0901", "--why", "wrong approach,\n  wait for me")
	if code != 0 || d.Result != "stopped" || len(d.Stops) != 1 || *d.Stops[0].Why != "wrong approach, wait for me" ||
		d.Stops[0].Path != ".bonsai/local/stops/task-T-0901.json" || !d.Stops[0].Readable || *d.Command != "stop" || d.Workspace == nil {
		t.Fatalf("stop: %d %+v", code, d)
	}
	if _, out, _ := c.run("", "stop", "T-0901", "--why", "wrong approach, wait for me"); !strings.Contains(out, "whose brief is to <role>@T-0901") ||
		!strings.Contains(out, "bonsai stop --agent <id>") {
		t.Errorf("stop as text: %s", out)
	}
	if n, err := stops.Read(c.root, stops.Task, "T-0901"); err != nil || n == nil || n.Why != "wrong approach, wait for me" {
		t.Fatalf("the note: %v %v", n, err)
	}
	code, out, errOut := c.run("", "stop", "--agent", "a1b2")
	if code != 0 || !strings.Contains(out, "the agent a1b2 is stopped") || !strings.Contains(out, "bonsai stop --clear --agent a1b2") {
		t.Fatalf("stop an agent: %d %s%s", code, out, errOut)
	}
	// Anyone may list, an agent's session too; nothing else is an agent's.
	inAgentSession(t)
	code, d = c.stopJSON("--list")
	if code != 0 || len(d.Stops) != 2 || d.Stops[0].Kind != "agent" || d.Stops[1].Target != "T-0901" {
		t.Fatalf("the list: %d %+v", code, d)
	}
	for _, args := range [][]string{{"T-0901"}, {"--clear", "T-0901"}, {"--agent", "a1b2"}, {"--clear", "--agent", "a1b2"}, {"nonsense"}} {
		code, d := c.stopJSON(args...)
		if code != 4 || stopError(d) != "person-command" || d.Result != "refused" || d.Error.Next.Who != "person" {
			t.Errorf("%v in an agent's session: %d %+v", args, code, d)
		}
	}
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "")
	if _, out, _ := c.run("", "stop", "--list"); !strings.Contains(out, "T-0901") || !strings.Contains(out, "wait for me") {
		t.Errorf("the list as text: %s", out)
	}
	for _, args := range [][]string{{"--clear", "T-0901"}, {"--clear", "--agent", "a1b2"}} {
		if code, d := c.stopJSON(args...); code != 0 || d.Result != "cleared" || len(d.Stops) != 1 {
			t.Errorf("%v: %d %+v", args, code, d)
		}
		if code, d := c.stopJSON(args...); code != 0 || d.Result != "not-stopped" || len(d.Stops) != 0 {
			t.Errorf("%v again: %d %+v", args, code, d)
		}
	}
	want := []string{"T-0901 stop [wrong approach, wait for me] task, by person", "T-0901 stop [wrong approach, wait for me] task, by person", "a1b2 stop [] agent, by person",
		"T-0901 clear [wrong approach, wait for me] task, by person", "a1b2 clear [] agent, by person"}
	if got := c.halts(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the log:\n%s", strings.Join(got, "\n"))
	}
}

func TestStopRefusals(t *testing.T) {
	c := newCLI(t)
	c.moveCase("running", "light")
	for _, k := range []struct {
		args []string
		exit int
		code string
	}{
		{nil, 2, "bad-flag"}, {[]string{"--clear"}, 2, "bad-flag"}, {[]string{"T-0901", "T-0902"}, 2, "bad-flag"},
		{[]string{"T-0901", "--agent", "a1"}, 2, "bad-flag"}, {[]string{"--list", "T-0901"}, 2, "bad-flag"},
		{[]string{"--list", "--clear"}, 2, "bad-flag"}, {[]string{"--clear", "T-0901", "--why", "x"}, 2, "bad-flag"},
		{[]string{"task-1"}, 2, "bad-value"}, {[]string{"../T-0901"}, 2, "bad-value"}, {[]string{"--agent", "../x"}, 2, "bad-value"},
		{[]string{"T-0901", "--why", strings.Repeat("x", 501)}, 2, "bad-value"}, {[]string{"T-0999"}, 4, "task-not-found"},
	} {
		code, d := c.stopJSON(k.args...)
		if code != k.exit || stopError(d) != k.code || d.Result != "refused" {
			t.Errorf("%v: %d %s, want %d %s", k.args, code, stopError(d), k.exit, k.code)
		}
	}
	if l, err := stops.List(c.root); len(l) != 0 || err != nil {
		t.Errorf("a refusal wrote a note: %v %v", l, err)
	}
	// A note that does not read is listed as one, and lifted.
	path := filepath.Join(c.root, filepath.FromSlash(stops.Path(stops.Task, "T-0901")))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{ half"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, d := c.stopJSON("--list"); code != 0 || len(d.Stops) != 1 || d.Stops[0].Readable || d.Stops[0].Why != nil {
		t.Errorf("an unreadable note's list: %d %+v", code, d)
	}
	if _, out, _ := c.run("", "stop", "--list"); !strings.Contains(out, "does not read") {
		t.Errorf("as text: %s", out)
	}
	if code, d := c.stopJSON("--clear", "T-0901"); code != 0 || d.Result != "cleared" {
		t.Errorf("an unreadable note's clear: %d %+v", code, d)
	}
	// Something other than a folder in the notes' place.
	dir := filepath.Dir(path)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, d := c.stopJSON("--list"); code != 3 || stopError(d) != "read-failed" {
		t.Errorf("a file for the folder, --list: %d %+v", code, d)
	}
	if code, d := c.stopJSON("T-0901"); code != 3 || stopError(d) != "write-failed" {
		t.Errorf("a file for the folder, stop: %d %+v", code, d)
	}
}

// From a worktree the note is the main checkout's.
func TestStopFromAWorktree(t *testing.T) {
	c := newCLI(t)
	c.moveCase("running", "light")
	wt := filepath.Join(c.tmp, "wt")
	testpack.Git(t, c.root, "worktree", "add", "-q", "-b", "side", wt)
	t.Chdir(wt)
	if code, d := c.stopJSON("T-0901"); code != 0 || d.Result != "stopped" {
		t.Fatalf("%d %+v", code, d)
	}
	if n, err := stops.Read(c.root, stops.Task, "T-0901"); n == nil || err != nil {
		t.Errorf("the main checkout's note: %v %v", n, err)
	}
	if _, err := os.Stat(filepath.Join(wt, ".bonsai", "local", "stops")); err == nil {
		t.Error("a note in the worktree")
	}
}

// In a worktree whose main checkout this machine has not verified, --list says so rather than list the worktree's own
// folder as nothing stopped.
func TestStopListInAnUnverifiedWorktree(t *testing.T) {
	c := newCLI(t)
	c.moveCase("running", "light")
	if code, _ := c.stopJSON("T-0901"); code != 0 {
		t.Fatal("stop")
	}
	wt := filepath.Join(c.tmp, "wt")
	testpack.Git(t, c.root, "worktree", "add", "-q", "-b", "side", wt)
	t.Setenv("BONSAI_HOME", filepath.Join(c.tmp, "another-home"))
	t.Chdir(wt)
	for _, args := range [][]string{{"--list"}, {"--clear", "T-0901"}} {
		if code, d := c.stopJSON(args...); code != 4 || stopError(d) != "main-not-verified" {
			t.Errorf("%v: %d %s", args, code, stopError(d))
		}
	}
}
