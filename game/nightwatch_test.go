package game

import (
	"strings"
	"testing"
)

// Through the night the watch calls the hours, with the weather and any
// wolves in it.
func TestNightWatchCalls(t *testing.T) {
	w := newTestWorld(t)
	runUntil(w, 21.5, 1)
	calls := map[string]bool{}
	for w.Day() < 3 && !(w.Day() == 2 && w.Hour() >= 5.5) {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Role == RoleWarden && a.BubbleT > 0 && strings.Contains(a.Bubble, "o'clock") || a.NPC != nil && strings.HasPrefix(a.Bubble, "Midnight") && a.BubbleT > 0 {
				calls[a.Bubble] = true
			}
		}
	}
	if len(calls) < 4 {
		t.Fatalf("the watch called %d hours: %v", len(calls), calls)
	}
	if !calls["Midnight, and all's well!"] && !calls["Midnight, and raining!"] && !calls["Midnight, and a fog come down!"] && !calls["Midnight, and snowing!"] {
		t.Fatalf("no midnight call: %v", calls)
	}
	for _, a := range w.Actors {
		if a.Wolf != nil {
			a.Removed = true // a quiet night, whatever the woods had in them
		}
	}
	w.Weather.Rain = 1
	if got := w.watchCall(2); got != "Two o'clock, and raining!" {
		t.Fatalf("rain call %q", got)
	}
	w.Weather.Rain = 0
	w.SpawnWolf(w.Over, 62*TS, 47*TS, false, false, true)
	if got := w.watchCall(3); !strings.Contains(got, "wolves") {
		t.Fatalf("wolf call %q", got)
	}
	if w.watchCall(14) != "" {
		t.Fatal("the watch calls the afternoon")
	}
}
