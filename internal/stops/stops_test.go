package stops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, main, rel, body string) {
	t.Helper()
	p := abs(main, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWriteReadListClear(t *testing.T) {
	main := t.TempDir()
	if n, err := Read(main, Task, "T-0901"); n != nil || err != nil {
		t.Fatalf("no folder: %v %v", n, err)
	}
	if l, err := List(main); len(l) != 0 || err != nil || Any(main) {
		t.Fatalf("no folder: %v %v", l, err)
	}
	task := Note{Kind: Task, Target: "T-0901", Why: `wait "for" me`, At: "2026-10-12T09:30:00.000Z"}
	agent := Note{Kind: Agent, Target: "a-1_b", At: "2026-10-12T09:31:00.000Z"}
	for _, n := range []Note{task, agent} {
		if err := Write(main, n); err != nil {
			t.Fatal(err)
		}
		got, err := Read(main, n.Kind, n.Target)
		if err != nil || got == nil || *got != n {
			t.Fatalf("read %v %v, want %v", got, err, n)
		}
	}
	// Another task, another agent, and an id no note can name are not stopped.
	for _, o := range [][2]string{{Task, "T-0902"}, {Agent, "a-1"}, {Agent, "T-0901"}, {Task, ""}, {Agent, ""},
		{Task, "../T-0901"}, {Agent, "../../x"}, {"other", "T-0901"}} {
		if n, err := Read(main, o[0], o[1]); n != nil || err != nil {
			t.Errorf("%v: %v %v, want not stopped", o, n, err)
		}
	}
	put(t, main, Dir+"/task-T-0901.json.tmp", "half") // a write cut short is no note
	put(t, main, Dir+"/notes.json", "{}")
	l, err := List(main)
	if err != nil || len(l) != 2 || l[0] != agent || l[1] != task {
		t.Fatalf("the list %v %v", l, err)
	}
	for _, want := range []bool{true, false} {
		if was, err := Clear(main, Task, "T-0901"); was != want || err != nil {
			t.Fatalf("clear: %v %v, want %v", was, err, want)
		}
	}
	if n, err := Read(main, Task, "T-0901"); n != nil || err != nil {
		t.Fatalf("cleared: %v %v", n, err)
	}
}

// A note that is there but does not read is an error for its own target alone, listed with its fault, and cleared.
func TestUnreadableNotes(t *testing.T) {
	good := `{"kind":"task","target":"T-0901","why":"","at":"2026-10-12T09:30:00.000Z"}`
	for name, body := range map[string]string{"empty": "", "cut short": good[:30], "a list": "[]", "no at": `{"kind":"task","target":"T-0901","why":""}`,
		"why a number": strings.Replace(good, `"why":""`, `"why":1`, 1), "another target's": strings.Replace(good, "T-0901", "T-0902", 1),
		"another kind's": strings.Replace(good, `"task"`, `"agent"`, 1), "too large": good + strings.Repeat(" ", maxNote)} {
		main := t.TempDir()
		put(t, main, Path(Task, "T-0901"), body)
		if n, err := Read(main, Task, "T-0901"); n != nil || err == nil || FaultWords(err) == "" {
			t.Errorf("%s: %v %v, want an error", name, n, err)
		}
		if n, err := Read(main, Task, "T-0902"); n != nil || err != nil {
			t.Errorf("%s: another task: %v %v", name, n, err)
		}
		if l, err := List(main); err != nil || len(l) != 1 || l[0].Fault == nil || l[0].Target != "T-0901" {
			t.Errorf("%s: the list %v %v", name, l, err)
		}
		if was, err := Clear(main, Task, "T-0901"); !was || err != nil {
			t.Errorf("%s: clear %v %v", name, was, err)
		}
	}
	// A folder in the note's place; a file in the folder's.
	main := t.TempDir()
	if err := os.MkdirAll(abs(main, Path(Agent, "a1")), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Read(main, Agent, "a1")
	if err == nil || strings.Contains(FaultWords(err), filepath.ToSlash(main)) || strings.Contains(FaultWords(err), main) {
		t.Errorf("a folder in a note's place: %v", err)
	}
	main = t.TempDir()
	put(t, main, Dir, "a file")
	if _, err := Read(main, Task, "T-0901"); err == nil {
		t.Error("a file in the folder's place reads as no stop")
	}
	if _, err := List(main); err == nil {
		t.Error("a file in the folder's place lists as no stop")
	}
	if !Any(main) {
		t.Error("a file in the folder's place reads as no note at all")
	}
	if _, err := Clear(main, Task, "T-0901"); err == nil {
		t.Error("a file in the folder's place clears as no stop")
	}
}
