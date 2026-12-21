package taskmove

import (
	"strings"
	"testing"
)

// The line edit keeps every byte but the lines it writes: CRLF endings stay CRLF, a comment on a written line goes,
// text that needs quotes gets them, a missing line is added before the closing ---, and a frontmatter it cannot
// edit line by line is refused.
func TestEditFrontmatter(t *testing.T) {
	why := `waits on "the schema": a person's call`
	in := "---\r\nformat: bonsai.task/1   # fields\r\nstatus: running   # was\r\nblocked_by: null\r\n---\r\n\r\nBody: status: todo\r\n"
	out, err := editFrontmatter([]byte(in), []lineSet{{key: "status", value: str("blocked")}, {key: "blocked_by", value: &why},
		{key: "started", value: str("2026-12-21")}})
	if err != nil {
		t.Fatal(err)
	}
	want := "---\r\nformat: bonsai.task/1   # fields\r\nstatus: blocked\r\nblocked_by: \"waits on \\\"the schema\\\": a person's call\"\r\n" +
		"started: 2026-12-21\r\n---\r\n\r\nBody: status: todo\r\n"
	if string(out) != want {
		t.Fatalf("got\n%q\nwant\n%q", out, want)
	}
	for name, bad := range map[string]string{
		"no frontmatter": "status: todo\n",
		"not closed":     "---\nstatus: todo\n",
		"two lines":      "---\nstatus: todo\nstatus: plan\n---\n",
	} {
		if _, err := editFrontmatter([]byte(bad), []lineSet{{key: "status", value: str("plan")}}); err == nil {
			t.Errorf("%s: edited", name)
		}
	}
	// An indented key is not the top-level one.
	out, err = editFrontmatter([]byte("---\nlabels:\n  status: x\nstatus: todo\n---\n"), []lineSet{{key: "status", value: str("plan")}})
	if err != nil || !strings.Contains(string(out), "  status: x\nstatus: plan\n") {
		t.Fatalf("an indented key: %v %q", err, out)
	}
}
