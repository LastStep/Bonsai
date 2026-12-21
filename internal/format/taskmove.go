package format

// bonsai task move and bonsai task lane with --json (bonsai.taskmove/1, set 15; plan P-T-6039, stage 3; contract
// §10.1, §10.2): one task's move, as a preview or as written. Written by bonsai task (cmd/bonsai/task.go, over
// internal/taskmove); read by agents and the studio.

import "github.com/LastStep/Bonsai/internal/schema"

// TaskMoveDoc is the --json of bonsai task move and bonsai task lane.
type TaskMoveDoc struct {
	Workspace   *WorkspaceRef    `json:"workspace"`   // null when the command refused before reading bonsai.yaml
	Command     *string          `json:"command"`     // the closed list: move, lane; null when none was read
	Result      string           `json:"result"`      // preview, written, refused: an open list
	Task        *string          `json:"task"`        // the task's id; null before the task was read
	Path        *string          `json:"path"`        // the main checkout's file, project-relative, forward slashes
	Move        *StatusMove      `json:"move"`        // the move rule, as status --json's moves holds it
	Changes     []TaskMoveChange `json:"changes"`     // each field the move changes, before and after
	Writer      *string          `json:"writer"`      // person, or an agent's address; null when it cannot be told
	Via         *string          `json:"via"`         // the closed list: terminal, chat, desk
	Request     *string          `json:"request"`     // the studio's request id (--request), or null
	Fingerprint *string          `json:"fingerprint"` // 64 hex: what --expect matches
	Error       *ErrorObject     `json:"error"`
	Extra       schema.Object    `json:"-"`
}

// TaskMoveChange is one field a move changes in the task file, its value before and after as text (null: none).
type TaskMoveChange struct {
	Field  string        `json:"field"`
	Before *string       `json:"before"`
	After  *string       `json:"after"`
	Extra  schema.Object `json:"-"`
}

// ReadTaskMoveDoc reads bonsai.taskmove/1's document.
func ReadTaskMoveDoc(raw []byte) (*TaskMoveDoc, error) {
	d := &TaskMoveDoc{}
	if err := MustLookup("taskmove").readJSONInto(raw, d); err != nil {
		return nil, err
	}
	return d, nil
}

// Encode writes the document, held to bonsai.taskmove/1.
func (d *TaskMoveDoc) Encode() ([]byte, error) { return MustLookup("taskmove").Encode(d) }
