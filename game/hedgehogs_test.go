package game

import "testing"

// Hedgehogs come out round the houses at dusk from spring to autumn,
// roll up when you come close, are back in their nests by day, and sleep
// through the winter.
func TestHedgehogsAtDusk(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	atSeason(w, 1)
	_, set := w.sunTimes()
	w.Clock = float64(int(w.Clock/1440))*1440 + (set+0.2)*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Teleport(p, w.Over, 60*TS, 47*TS)
	var hog *Actor
	for i := 0; i < 120 && hog == nil; i++ {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.Wild != nil && a.Wild.Kind == WildHedgehog && !a.Removed {
				hog = a
			}
		}
	}
	if hog == nil {
		t.Fatal("no hedgehogs out at dusk in summer")
	}
	near := false
	tx, ty := hog.TileXY()
	for _, b := range w.Buildings {
		if len(b.Residents) > 0 && tx >= b.X-3 && tx <= b.X+b.W+2 && ty >= b.Y-1 && ty <= b.Y+b.H+3 {
			near = true
		}
	}
	if !near {
		t.Fatalf("a hedgehog out in the wilds at %d,%d, nowhere near a garden", tx, ty)
	}
	// see it snuffling, then come too close
	hog.Wild.fleeT = 0
	w.Teleport(p, w.Over, hog.X+3*TS, hog.Y)
	w.updateHedgehog(hog, tick)
	if !p.P.Codex["creature:hedgehog"] {
		t.Fatal("watching a hedgehog didn't go in the codex")
	}
	w.Teleport(p, w.Over, hog.X+TS, hog.Y)
	x, y := hog.X, hog.Y
	for i := 0; i < 60; i++ {
		w.updateHedgehog(hog, tick)
	}
	if hog.Wild.fleeT <= 0 || hog.X != x || hog.Y != y {
		t.Fatal("it didn't roll up and keep still")
	}
	if img := wildFrame(hog); img == nil || img != wildCache["hedgehog/left/3/false"] {
		t.Fatal("not drawn as a ball")
	}
	// by day they're gone
	w.Clock = float64(int(w.Clock/1440))*1440 + 1440 + 12*60
	runMinutes(w, 2)
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == WildHedgehog && !a.Removed {
			t.Fatal("a hedgehog out at noon")
		}
	}
	// and in winter they sleep
	atSeason(w, 3)
	_, set = w.sunTimes()
	w.Clock = float64(int(w.Clock/1440))*1440 + (set+0.3)*60
	runMinutes(w, 60)
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == WildHedgehog && !a.Removed {
			t.Fatal("a hedgehog out in winter")
		}
	}
}
