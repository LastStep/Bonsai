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

// A value that runs over several lines (a block scalar in every form, a nested list under format 0) is replaced
// whole, with LF and CRLF; the blank and comment lines after it, and every other line, stay byte for byte.
func TestEditFrontmatterReplacesAWholeValue(t *testing.T) {
	const head = "---\nformat: bonsai.task/1   # fields\nstatus: blocked\n"
	const tail = "created: null   # a day\nlabels:\n  blocked_by: x\n---\n\nBody:\n\n  blocked_by: >\n    kept\n"
	for name, value := range map[string]string{
		"folded":             "blocked_by: >\n  waits on\n  the schema\n",
		"folded, strip":      "blocked_by: >-   # why\n  waits on\n  the schema\n",
		"folded, keep":       "blocked_by: >+\n  waits on\n  the schema\n",
		"literal":            "blocked_by: |\n  waits on\n    status: deeper\n  the schema\n",
		"literal, strip":     "blocked_by: |-\n  waits on\n  the schema\n",
		"literal, keep":      "blocked_by: |+\n  waits on\n  the schema\n",
		"blank lines inside": "blocked_by: |\n\n  waits on\n\n\n  the schema\n",
		"a comment inside":   "blocked_by: >\n  waits on\n# a note\n  the schema\n",
		"an empty block":     "blocked_by: >\n",
		"a nested list":      "blocked_by:\n  - T-0901\n  - T-0902\n",
		"one line":           "blocked_by: waits   # why\n",
	} {
		for _, after := range []string{"", "\n", "\n# a note\n", "  # an indented note\n\n"} {
			for _, eol := range []string{"\n", "\r\n"} {
				ends := func(s string) string { return strings.ReplaceAll(s, "\n", eol) }
				out, err := editFrontmatter([]byte(ends(head+value+after+tail)), []lineSet{{key: "status", value: str("plan")}, {key: "blocked_by"}})
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				want := ends(strings.Replace(head, "status: blocked", "status: plan", 1) + "blocked_by: null\n" + after + tail)
				if string(out) != want {
					t.Errorf("%s, then %q, %q:\ngot\n%q\nwant\n%q", name, after, eol, out, want)
				}
			}
		}
	}
	// The last key: its value ends at the closing ---, and a line added after it lands before that line.
	out, err := editFrontmatter([]byte("---\nstatus: blocked\nblocked_by: |\n  a\n  b\n---\nBody\n"),
		[]lineSet{{key: "blocked_by"}, {key: "started", value: str("2026-12-21")}})
	if want := "---\nstatus: blocked\nblocked_by: null\nstarted: 2026-12-21\n---\nBody\n"; err != nil || string(out) != want {
		t.Errorf("the last key: %v\n%q\nwant\n%q", err, out, want)
	}
}
