// Package gamemode names the game modes a server's status text carries.
package gamemode

import "strings"

// Modes a status can name. The numbers are the ones the game uses.
const (
	// Survival is the default mode.
	Survival = iota
	// Creative is the mode with every block at hand and flight.
	Creative
	// Adventure is the mode without breaking and placing blocks.
	Adventure
)

// modeNames are the words of the modes, by number.
var modeNames = [...]string{Survival: "Survival", Creative: "Creative", Adventure: "Adventure"}

// nameUnknown is written for a mode without a word.
const nameUnknown = "Unknown"

// Name returns the word a status writes for the mode, or "Unknown".
func Name(mode int) string {
	if mode < 0 || mode >= len(modeNames) {
		return nameUnknown
	}
	return modeNames[mode]
}

// Parse returns the mode a word in a status stands for, whatever its case and the space around it, or
// 0 and false when there is no such mode.
func Parse(word string) (int, bool) {
	word = strings.ToLower(strings.TrimSpace(word))
	for mode, name := range modeNames {
		if word == strings.ToLower(name) {
			return mode, true
		}
	}
	return 0, false
}
