package agents

import (
	"errors"
	"time"
)

// OwnTask is a subagent's own task (contract section 13), one of: ID, a task's id; Rule, today's rule, as for its
// session; Why, unclear. Pending is an unclear one with nothing written yet.
type OwnTask struct {
	ID      string
	Rule    bool
	Why     string
	Pending bool
}

func (o OwnTask) Unclear() bool { return o.ID == "" && !o.Rule }

var pendingTask = OwnTask{Why: "it is not written down yet", Pending: true}

// OwnTask is the one reading of a state's task lines. The first line stands, whatever follows it, but that an agent at
// today's rule may be given a task once: of lines written side by side, every reader so takes the same one.
func (st *State) OwnTask() OwnTask {
	if st.Header.Named || st.Header.SessRole {
		return OwnTask{Rule: true} // a top-level session: BONSAI_TASK is its own
	}
	own := pendingTask
	for _, e := range st.Events {
		if e.E != EventTask {
			continue
		}
		o := OwnTask{ID: e.Task, Rule: e.Rule, Why: e.Why}
		if (e.Task != "" && (e.Rule || e.Why != "")) || (e.Rule && e.Why != "") || o == (OwnTask{}) {
			o = OwnTask{Why: "its state's task line does not read"}
		}
		switch {
		case own.Pending:
			own = o
		case own.Rule && o.ID != "":
			return o
		}
	}
	return own
}

// OwnTaskNow is for a record: it waits for nothing, and a state that does not read must leave the record as it was, so
// that is ok false, never an unclear task.
func (s Store) OwnTaskNow(session, agent string) (own OwnTask, ok bool) {
	st, err := s.Read(session, agent)
	if err != nil {
		return OwnTask{}, false
	}
	return st.OwnTask(), true
}

// OwnTask reads an agent's own task, waiting up to wait for the call that made its state to write it. A state that
// cannot be read is unclear.
func (s Store) OwnTask(session, agent string, wait time.Duration) OwnTask {
	deadline := time.Now().Add(wait)
	for {
		st, err := s.Read(session, agent)
		own := OwnTask{Why: "its state cannot be read"}
		switch {
		case err == nil:
			own = st.OwnTask()
		case errors.Is(err, ErrNoState):
			own.Why = "it has no state"
		}
		if err == nil && !own.Pending || time.Now().After(deadline) {
			return own
		}
		time.Sleep(2 * time.Millisecond)
	}
}
