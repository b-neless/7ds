package game

import (
	"strings"
	"testing"
)

// The sky tells the truth: red sunset before a fair day, watery before a
// wet one, red dawn on a wet day; swallows low before rain, high when it
// holds; and the old folk teach the sayings, which go in the codex.
func TestWeatherLore(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	atSeason(w, 1)
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Rain, w.Weather.Fog = 0, 0
	at := func(solar float64) {
		// find the clock hour that gives this solar hour
		day := float64(int(w.Clock/1440)) * 1440
		for m := 0.0; m < 1440; m++ {
			w.Clock = day + m
			if w.solarHour() >= solar {
				return
			}
		}
	}
	at(19.4)
	w.Weather.Tomorrow = OutFair
	if w.skyGlow() <= 0.5 {
		t.Fatalf("no red sky before a fair day: %.2f", w.skyGlow())
	}
	w.Weather.Tomorrow = OutWet
	if w.skyGlow() >= -0.5 {
		t.Fatalf("no watery sky before a wet day: %.2f", w.skyGlow())
	}
	w.Weather.Tomorrow = OutChangeable
	if w.skyGlow() != 0 {
		t.Fatal("a coloured sky on a changeable evening")
	}
	at(6.3)
	w.Weather.Outlook = OutWet
	if w.skyGlow() <= 0.5 {
		t.Fatal("no red dawn on a wet day")
	}
	// swallows
	w.Teleport(p, w.Over, 60*TS, 47*TS)
	swallowZ := func() (lo, hi int) {
		w.Parts = nil
		at(18)
		for i := 0; i < 30; i++ {
			w.swallowsTick()
		}
		for _, pt := range w.Parts {
			if pt.Kind == PSwallow {
				if pt.Z < 15 {
					lo++
				} else if pt.Z > 60 {
					hi++
				}
			}
		}
		return
	}
	w.Weather.Tomorrow = OutWet
	if lo, hi := swallowZ(); lo == 0 || hi != 0 {
		t.Fatalf("before rain: %d low, %d high", lo, hi)
	}
	w.Weather.Tomorrow = OutFair
	if lo, hi := swallowZ(); hi == 0 || lo != 0 {
		t.Fatalf("fair: %d low, %d high", lo, hi)
	}
	// the sayings
	gil := w.ByName["Gil Barrow"]
	if !loreTeacher(gil) {
		t.Fatal("Gil doesn't know any lore")
	}
	for range weatherLore {
		w.TeachLore(gil)
	}
	if last := w.TeachLore(gil); len(w.loreKnown()) != len(weatherLore) || !strings.Contains(last, "all") && !strings.Contains(last, "lot") {
		t.Fatal("the sayings weren't all taught")
	}
	rows, keys := codexEntries(p.P.Codex)
	found := false
	for i, r := range rows {
		if r == "Lore: Red sky at night" && strings.Contains(codexText(keys[i]), "fair day") {
			found = true
		}
	}
	if !found {
		t.Fatalf("codex rows: %v", rows)
	}
}
