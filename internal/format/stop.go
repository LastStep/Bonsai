package format

// bonsai stop with --json (bonsai.stop/1, set 15; plan P-T-6039, stage 4; contract §10.7): the stops a person set.
// Written by bonsai stop (cmd/bonsai/stop.go, over internal/stops); read by agents (--list) and the studio.

import "github.com/LastStep/Bonsai/internal/schema"

// StopDoc is the --json of bonsai stop.
type StopDoc struct {
	Workspace *WorkspaceRef `json:"workspace"` // null when the command refused before reading bonsai.yaml
	Command   *string       `json:"command"`   // the closed list: stop, clear, list; null when none was read
	Result    string        `json:"result"`    // stopped, cleared, not-stopped, listed, refused: an open list
	Stops     []Stop        `json:"stops"`     // those listed, or the one written or lifted
	Error     *ErrorObject  `json:"error"`
	Extra     schema.Object `json:"-"`
}

// Stop is one stop in force.
type Stop struct {
	Kind     string        `json:"kind"`     // the closed list: task, agent
	Target   string        `json:"target"`   // its id
	Why      *string       `json:"why"`      // the person's words, ASCII
	At       *string       `json:"at"`       // the UTC instant
	Readable bool          `json:"readable"` // false: the note is there but does not read
	Path     string        `json:"path"`     // the note, relative to the main checkout
	Extra    schema.Object `json:"-"`
}

// ReadStopDoc reads bonsai.stop/1's document.
func ReadStopDoc(raw []byte) (*StopDoc, error) {
	d := &StopDoc{}
	if err := MustLookup("stop").readJSONInto(raw, d); err != nil {
		return nil, err
	}
	return d, nil
}

// Encode writes the document, held to bonsai.stop/1.
func (d *StopDoc) Encode() ([]byte, error) { return MustLookup("stop").Encode(d) }
