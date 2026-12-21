package main

import (
	"strings"
	"testing"
)

// The JSON preview says why the lock is written when nothing but its written_by changes, as the text preview does
// (the stage 2 verifier's note (b), T-6043): lock_why, set 15; null when the lock is unchanged.
func TestUpdateJSONSaysWhyTheLockIsWritten(t *testing.T) {
	c := newCLI(t)
	c.link()
	old := version
	t.Cleanup(func() { version = old })
	version = "1.2.0"
	c.writtenBy("1.1.1")
	_, out, _ := c.run("", "update", "--json")
	if !strings.Contains(out, `"lock": "written"`) || !strings.Contains(out, `"lock_why": "written_by 1.1.1 to 1.2.0"`) {
		t.Fatalf("the JSON preview does not say why the lock is written:\n%s", out)
	}
	if code, out, errOut := c.run("", "update", "--yes"); code != 0 {
		t.Fatalf("update --yes: %d\n%s%s", code, out, errOut)
	}
	if _, out, _ := c.run("", "update", "--json"); !strings.Contains(out, `"lock": "unchanged"`) || !strings.Contains(out, `"lock_why": null`) {
		t.Fatalf("an unchanged lock has a reason:\n%s", out)
	}
}
