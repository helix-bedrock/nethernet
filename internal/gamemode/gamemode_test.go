package gamemode

import "testing"

// TestNames checks that every mode's word is read back, in any case, and that others are refused.
func TestNames(t *testing.T) {
	for mode, want := range map[int]string{Survival: "Survival", Creative: "Creative", Adventure: "Adventure", 3: "Unknown", -1: "Unknown"} {
		if got := Name(mode); got != want {
			t.Errorf("Name(%d) = %q, want %q", mode, got, want)
		}
	}
	for word, want := range map[string]int{"Survival": 0, "creative": 1, "ADVENTURE": 2} {
		if got, ok := Parse(word); !ok || got != want {
			t.Errorf("Parse(%q) = %d, %v, want %d", word, got, ok, want)
		}
	}
	for _, word := range []string{"", "Unknown", "spectator"} {
		if _, ok := Parse(word); ok {
			t.Errorf("Parse(%q) found a mode", word)
		}
	}
}
