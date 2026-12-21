package engine

// The task checks' pure parts (checktasks.go): reading a lock's written_by, the order of versions with pre-releases,
// the move to 1.2.0, and each circle of depends_on found once.

import (
	"strings"
	"testing"
)

func TestVersionOrder(t *testing.T) {
	for _, c := range []struct {
		a, b  string
		older bool
	}{
		{"1.1.1", "1.2.0", true},
		{"1.2.0", "1.2.0", false},
		{"1.2.0", "1.1.9", false},
		{"1.2.0-rc.1", "1.2.0", true},
		{"1.2.0", "1.2.0-rc.1", false},
		{"1.2.0-rc.2", "1.2.0-rc.10", true},
		{"1.2.0-rc.10", "1.2.0-rc.2", false},
		{"1.2.0-rc.1", "1.2.0-rc.1.1", true},
		{"1.2.0-alpha", "1.2.0-rc", true},
		{"1.2.0-1", "1.2.0-rc", true},
		{"v1.1.0", "1.2.0", true},
		{"dev", "1.2.0", false},
		{"1.1.0", "dev", false},
		{"", "1.2.0", false},
		{"1.2", "1.2.0", false},
		{"1.2.0+build", "1.3.0", false},
	} {
		if got := versionOlder(c.a, c.b); got != c.older {
			t.Errorf("versionOlder(%q, %q) = %v, want %v", c.a, c.b, got, c.older)
		}
	}
	for v, want := range map[string]bool{"1.2.0": true, "1.2.0-rc.1": true, "1.10.0": true, "2.0.0": true, "1.1.9": false,
		"1.1.99-rc.1": false, "dev": false, "": false, "0.4.3": false} {
		if got := versionFrom(v, datesFrom); got != want {
			t.Errorf("versionFrom(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestDependCycles(t *testing.T) {
	show := func(cs [][]string) string {
		var out []string
		for _, c := range cs {
			out = append(out, strings.Join(c, ">"))
		}
		return strings.Join(out, " ")
	}
	for _, c := range []struct {
		edges map[string][]string
		want  string
	}{
		{map[string][]string{"T-1": {"T-2"}, "T-2": {"T-3"}}, ""},
		{map[string][]string{"T-1": {"T-2"}, "T-2": {"T-1"}}, "T-1>T-2"},
		{map[string][]string{"T-3": {"T-1"}, "T-1": {"T-2"}, "T-2": {"T-3"}}, "T-1>T-2>T-3"},
		{map[string][]string{"T-1": {"T-1"}}, "T-1"},
		// Two circles through one task, each once; a diamond is no circle.
		{map[string][]string{"T-1": {"T-2", "T-3"}, "T-2": {"T-1"}, "T-3": {"T-1"}}, "T-1>T-2 T-1>T-3"},
		{map[string][]string{"T-1": {"T-2", "T-3"}, "T-2": {"T-4"}, "T-3": {"T-4"}}, ""},
	} {
		ids := []string{"T-1", "T-2", "T-3", "T-4"}
		if got := show(dependCycles(ids, c.edges)); got != c.want {
			t.Errorf("%v: %q, want %q", c.edges, got, c.want)
		}
	}
}
