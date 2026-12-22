// Package stops keeps a person's stops (bonsai stop; Bonsai 1.2.0, plan P-T-6039 stage 4; contract §10.7): one note a
// stop, which the guard reads on each tool call and the stop gate at a session's end. A leaf package: the command
// (cmd/bonsai/stop.go), the guard (internal/guard/stopped.go) and the stop gate read and write notes only through it.
//
// Where: the main checkout's .bonsai/local/stops/ (Dir; format.GeneratedKinds' stops), written by bonsai stop alone.
// The floor walls it from an agent's file tools and shell writes, as everything under .bonsai/local/. One file a
// target: task-<task id>.json for a task, agent-<agent id>.json for one agent, so a reader looks for its own target's
// file by name and never lists the folder. Bonsai's own internal file with no format, which may change: what programs
// read is bonsai stop --list --json (bonsai.stop/1).
//
// A note is one JSON object: kind (task or agent), target (the id), why (the person's words, "" for none) and at (the
// UTC instant). Read fails closed: a note that is there but does not read as its target's (not a regular file, too
// large, not that object, another target's) is an error, which its readers answer as a stop. With the folder itself
// unreadable, or something else in its place, no target can be told apart, so every Read is an error; a reader asks
// only for a session that names a task or an agent, so the person's own session is never held by it.
package stops

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/LastStep/Bonsai/internal/agents"
	"github.com/LastStep/Bonsai/internal/schema"
	"github.com/LastStep/Bonsai/internal/workspace"
)

// Dir is the notes' folder, relative to the main checkout.
const Dir = workspace.LocalDir + "/stops"

// The kinds of target a stop names.
const (
	Task  = "task"  // every session whose environment names the task (BONSAI_TASK), and its subagents
	Agent = "agent" // the one subagent whose id the hook payload carries (agent_id)
)

// maxNote caps a note's file, in bytes.
const maxNote = 64 << 10

const ext = ".json"

// Note is one stop.
type Note struct {
	Kind, Target string // Task or Agent, and its id
	Why          string // the person's words; "" for none
	At           string // the UTC instant it was written
	Fault        error  // List only: why its file does not read (Why and At are then "")
}

var (
	taskID  = regexp.MustCompile(workspace.TaskIDPattern)
	agentID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`) // hookin.ID's rule: an id that can name a file
)

// Valid reports a target a note can name.
func Valid(kind, target string) bool {
	switch kind {
	case Task:
		return taskID.MatchString(target)
	case Agent:
		return agentID.MatchString(target)
	}
	return false
}

// Path is a target's note, relative to the main checkout, forward slashes.
func Path(kind, target string) string { return Dir + "/" + kind + "-" + target + ext }

func abs(main, rel string) string { return filepath.Join(main, filepath.FromSlash(rel)) }

// Read gives the note that stops a target, nil where none does, or an error where one may but does not read (the
// package comment). A target no note can name (Valid) is not stopped. A file Windows reports busy is read again for a
// moment.
func Read(main, kind, target string) (*Note, error) {
	if !Valid(kind, target) {
		return nil, nil
	}
	for try := 0; ; try++ {
		n, err := read(main, kind, target)
		if err == nil || !workspace.IsBusy(err) || try == 5 {
			return n, err
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// folder reports whether the notes' folder is there, an error where it cannot be told or something else is in its place
// (asked first: a path under a file reads as not there on Windows).
func folder(main string) (bool, error) {
	fi, err := os.Lstat(abs(main, Dir))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, err
	case !fi.IsDir():
		return false, errors.New("something other than a folder is in the place of " + Dir)
	}
	return true, nil
}

// Any reports whether there may be a note at all (the folder is there, or cannot be told): with none, a reader need not
// find out whose call it judges.
func Any(main string) bool {
	there, err := folder(main)
	return there || err != nil
}

func read(main, kind, target string) (*Note, error) {
	if there, err := folder(main); !there {
		return nil, err
	}
	path := abs(main, Path(kind, target))
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	raw, err := agents.ReadRegular(path, maxNote)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil // cleared between the look and the read
	}
	if err != nil {
		return nil, err
	}
	return parse(raw, kind, target)
}

// parse reads a note's bytes as its target's.
func parse(raw []byte, kind, target string) (*Note, error) {
	v, err := schema.Decode(raw)
	if err != nil {
		return nil, errors.New("it is not one JSON object")
	}
	o, ok := v.(schema.Object)
	if !ok {
		return nil, errors.New("it is not one JSON object")
	}
	text := func(key string) (string, bool) {
		v, _ := o.Get(key)
		s, ok := v.(string)
		return s, ok
	}
	n := &Note{}
	for _, f := range []struct {
		key string
		to  *string
	}{{"kind", &n.Kind}, {"target", &n.Target}, {"why", &n.Why}, {"at", &n.At}} {
		s, ok := text(f.key)
		if !ok {
			return nil, errors.New("it has no text " + f.key)
		}
		*f.to = s
	}
	if n.Kind != kind || n.Target != target {
		return nil, errors.New("it names another target than its file does")
	}
	return n, nil
}

// Write writes a target's note, over one already there, through a staged file and a rename retried while Windows
// reports it busy.
func Write(main string, n Note) error {
	raw, err := schema.EncodeLine(schema.Object{{Key: "kind", Value: n.Kind}, {Key: "target", Value: n.Target},
		{Key: "why", Value: n.Why}, {Key: "at", Value: n.At}})
	if err != nil {
		return err
	}
	return workspace.WriteFileAtomic(abs(main, Path(n.Kind, n.Target)), raw)
}

// Clear removes a target's note, one that does not read too, and reports whether one was there.
func Clear(main, kind, target string) (bool, error) {
	if there, err := folder(main); !there {
		return false, err
	}
	path := abs(main, Path(kind, target))
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, workspace.RemoveFile(path)
}

// List gives every note, in its file's name's order, one that does not read with its Fault. A name no note has (a
// staged file left by a write cut short) is passed over: no reader looks for it.
func List(main string) ([]Note, error) {
	if there, err := folder(main); !there {
		return nil, err
	}
	entries, err := os.ReadDir(abs(main, Dir))
	if err != nil {
		return nil, err
	}
	var out []Note
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ext)
		if !ok {
			continue
		}
		kind, target, _ := strings.Cut(name, "-")
		if !Valid(kind, target) {
			continue
		}
		n, err := Read(main, kind, target)
		switch {
		case err != nil:
			out = append(out, Note{Kind: kind, Target: target, Fault: err})
		case n != nil:
			out = append(out, *n)
		}
	}
	return out, nil
}

// FaultWords says why a note does not read with no whole path in it (contract §2.6): a system's error by its kind,
// this package's own by its words.
func FaultWords(err error) string {
	var pe *fs.PathError
	var se *os.SyscallError
	var en syscall.Errno
	if errors.As(err, &pe) || errors.As(err, &se) || errors.As(err, &en) {
		return workspace.OSWords(err)
	}
	return err.Error()
}
