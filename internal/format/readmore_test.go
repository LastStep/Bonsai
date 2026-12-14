package format

// A document with several bad fields: the reader refuses with the first (Error, Field, Line as before) and carries the
// rest in More, in the order the schema check gives them (T-6029). A syntax refusal carries none.

import (
	"strings"
	"testing"
)

const twoBadRun = "---\nformat: bonsai.run/1\nid: R-2026-10-21-T-0903\ntask: T-0903\nrole: builder\nmodel: a-model\n" +
	"started: 2026-10-21\nfinished: null\noutcome: running\ncommits: 5\nlabels: {}\n---\n\n# Run\n"

func TestReadRunWithTwoBadFieldsRefusesWithTheFirstAndCarriesTheRest(t *testing.T) {
	_, err := ReadRun([]byte(twoBadRun))
	re, ok := err.(*ReadError)
	if !ok {
		t.Fatalf("want a *ReadError, got %T %v", err, err)
	}
	if re.Field != "started" || re.Line != 7 {
		t.Errorf("the first refusal is %q at line %d, want started at line 7: %v", re.Field, re.Line, re)
	}
	if strings.Contains(re.Error(), "commits") {
		t.Errorf("Error() names a further field, so other readers' output changed: %s", re.Error())
	}
	if len(re.More) != 1 || re.More[0].Field != "commits" || re.More[0].Line != 10 {
		t.Fatalf("More = %+v, want one refusal of commits at line 10", re.More)
	}
	if len(re.More[0].More) != 0 {
		t.Errorf("a further finding carries findings of its own: %+v", re.More[0].More)
	}
}

func TestReadRunSyntaxRefusalCarriesNoMore(t *testing.T) {
	_, err := ReadRun([]byte("---\nformat: bonsai.run/1\nid: [unclosed\ncommits: 5\n---\n"))
	re, ok := err.(*ReadError)
	if !ok {
		t.Fatalf("want a *ReadError, got %T %v", err, err)
	}
	if re.Code == "" || len(re.More) != 0 {
		t.Errorf("a syntax refusal should carry a reason code and no further findings: %+v", re)
	}
}
