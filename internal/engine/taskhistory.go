package engine

// A task's status history for bonsai task move (plan P-T-6039, stage 3): the approve_first rule judged as bonsai
// check judges it (checkhistory.go's approvedFirst, over the one git log readTaskHistory reads), so the command and
// the check never disagree on whether a task read approved.

import (
	"strings"

	"github.com/LastStep/Bonsai/internal/workspace"
)

// TaskStatusHistory gives the status: values the commits of the main checkout at root wrote to the task file path
// (project-relative, forward slashes) in the task folder dir, oldest first, renames followed. why and next say why
// history is not available (a shallow clone, git failing) and the step; both "" when it is. A repository with no
// commit yet has no history, and none is missing.
func TaskStatusHistory(root, dir, path string) (seq []string, why, next string) {
	r := &CheckResult{Root: root}
	h, why, next := r.taskHistoryOf(strings.TrimSuffix(dir, "/"))
	if h == nil {
		if r.hist != nil && r.hist.noCommits {
			return nil, "", ""
		}
		return nil, why, next
	}
	return h.statuses()[path], "", ""
}

func TaskStatusAtHead(root, path string) (string, bool) {
	// ./ reads the path from root, which may sit below the repository's top; cat-file runs no textconv filter.
	raw, err := gitOut(root, "cat-file", "blob", "HEAD:./"+path)
	if err != nil {
		return "", false
	}
	t, err := workspace.ReadTask([]byte(raw))
	if err != nil {
		return "", false
	}
	return t.Status, true
}

func ApprovedFirst(seq []string) (bool, string) { return approvedFirst(seq) }
