package models

import "testing"

func TestCanonicalTechTag(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"javascript", "javascript", true},
		{"js", "javascript", true},
		{"golang", "go", true},
		{"react", "reactjs", true},
		{"ts", "typescript", true},
		{"nodejs", "node.js", true},
		{"cobol", "", false},
	}
	for _, tc := range cases {
		got, ok := CanonicalTechTag(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("CanonicalTechTag(%q)=(%q,%v), want (%q,%v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestTrackedTagsIncludeAliases(t *testing.T) {
	t.Parallel()
	have := map[string]struct{}{}
	for _, tag := range TrackedTechTags {
		have[tag] = struct{}{}
	}
	for _, alias := range []string{"js", "golang", "react", "ts"} {
		if _, ok := have[alias]; !ok {
			t.Fatalf("TrackedTechTags missing alias %s", alias)
		}
	}
	for _, name := range []string{"javascript", "go", "reactjs", "typescript"} {
		found := false
		for _, n := range TrackedTechNames {
			if n == name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("TrackedTechNames missing %s", name)
		}
	}
}
