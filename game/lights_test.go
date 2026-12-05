package game

import "testing"

// After dark, villagers walking about outside carry lights; more of them
// on a moonless night; never children, never by day, never indoors.
func TestVillagersCarryLights(t *testing.T) {
	w := newTestWorld(t)
	var adults []*Actor
	var kid *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Role == RoleWarden {
			continue
		}
		if isChild(a) {
			kid = a
		} else {
			adults = append(adults, a)
		}
	}
	at := func(phase int, hour float64) int {
		for d := 0; ; d++ {
			if moonPhaseOf(d) == phase {
				w.Clock = float64(d-w.DayOffset)*1440 + hour*60
				break
			}
		}
		w.Weather.Cloud, w.Weather.Rain = 0, 0
		n := 0
		for i, a := range adults {
			x, y := tileCenter(30+i, 45)
			w.Teleport(a, w.Over, x, y)
			if w.BuildingAt(a.Map, a.X, a.Y) == nil && w.carriesLight(a) {
				n++
			}
		}
		return n
	}
	day, full, dark := at(4, 13), at(4, 23), at(0, 23)
	if day != 0 {
		t.Fatal("lights carried at noon")
	}
	if !(dark > full && full > 0) {
		t.Fatalf("full moon %d, moonless %d (of %d)", full, dark, len(adults))
	}
	if kid != nil {
		kx, ky := tileCenter(30, 47)
		w.Teleport(kid, w.Over, kx, ky)
		if w.carriesLight(kid) {
			t.Fatal("a child with a torch")
		}
	}
}
