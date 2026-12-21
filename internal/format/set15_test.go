package format

// Set 15 (plan P-T-6039, stage 1): status --json's labels[].definitions (every label's full definition) and moves
// (the move rules), at the end of their objects. The example is read and written back by its writer in
// format_test.go (TestEveryExampleReads, TestWritersWriteTheExamples).

import (
	"testing"

	"github.com/LastStep/Bonsai/internal/schema"
)

func TestSetFifteenStatusFields(t *testing.T) {
	st, err := MustLookup("status").Document(&Status{})
	if err != nil {
		t.Fatal(err)
	}
	keys := st.Keys()
	if keys[len(keys)-1] != "moves" {
		t.Errorf("status --json ends %v, want moves last", keys[len(keys)-3:])
	}
	if v, _ := st.Get("moves"); v != nil {
		t.Errorf("an empty status's moves writes %s, want null", schema.Show(v))
	}
	v, err := readers["status"](example(t, "status.json"))
	if err != nil {
		t.Fatal(err)
	}
	ex := v.(*Status)
	if len(ex.Moves) == 0 || len(ex.Labels) == 0 || len(ex.Labels[0].Definitions) == 0 {
		t.Fatalf("the example holds no moves or no definitions: %d moves, %+v", len(ex.Moves), ex.Labels)
	}
	// labels[].definitions: the last field of each entry, required, and each definition holds bonsai.labels/1's fields.
	lab, err := MustLookup("status").Document(&Status{Labels: []StatusLabels{{Namespace: "x", From: "machine", Version: 1,
		Definitions: []LabelDef{{Name: "x.y", Kind: "text", Values: []string{}, Kinds: []string{"task"}, SetBy: "outside", Description: "d"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	labels, _ := lab.Get("labels")
	entry := labels.([]any)[0].(schema.Object)
	if k := entry.Keys(); k[len(k)-1] != "definitions" {
		t.Errorf("labels[] keys %v, want definitions last", k)
	}
	// The example fits; with a word outside a closed list in one move, it does not, so the writer refuses it.
	f := MustLookup("status")
	check := func(v *Status) error {
		doc, err := f.Document(v)
		if err != nil {
			return err
		}
		return f.Check(doc)
	}
	if err := check(ex); err != nil {
		t.Fatalf("the example: %v", err)
	}
	good := ex.Moves[0]
	for name, change := range map[string]func(m *StatusMove){
		"field": func(m *StatusMove) { m.Field = "title" },
		"by":    func(m *StatusMove) { m.By = "anyone" },
		"needs": func(m *StatusMove) { m.Needs = []string{"luck"} },
	} {
		m := good
		change(&m)
		ex.Moves[0] = m
		if err := check(ex); err == nil {
			t.Errorf("moves[].%s: a word outside its list was written", name)
		}
	}
	ex.Moves[0] = good
	// A definition missing a field bonsai.labels/1 requires does not fit.
	def := ex.Labels[0].Definitions[0]
	ex.Labels[0].Definitions[0] = LabelDef{Name: def.Name}
	if err := check(ex); err == nil {
		t.Error("a definition holding only its name fits status --json's labels[].definitions")
	}
}
