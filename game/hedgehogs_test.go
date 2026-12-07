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
		if b.Map == w.Over && b.Kind == BHouse && tx >= b.X-6 && tx <= b.X+b.W+5 && ty >= b.Y-4 && ty <= b.Y+b.H+6 {
			near = true
		}
	}
	if !near {
		t.Fatalf("a hedgehog out in the wilds at %d,%d, nowhere near a garden", tx, ty)
	}
	// it's one of the valley's own, out of its own nest (FIXES §62, §70)
	an := w.Eco.Animal(hog.Wild.Rec)
	if an == nil || !an.alive() || Species[an.Sp].Key != "hedgehog" {
		t.Fatal("a hedgehog that isn't one of the valley's")
	}
	if nx, ny, ok := w.hogNest(an); !ok || dist(nx, ny, hog.Wild.HomeX, hog.Wild.HomeY) > 1 {
		t.Fatal("it didn't come out of its nest")
	}
	n, recs := 0, 0
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == WildHedgehog && !a.Removed {
			n++
		}
	}
	for _, x := range w.Eco.Animals {
		if x.alive() && Species[x.Sp].Key == "hedgehog" && w.Eco.Regions[x.Region].Valley {
			recs++
		}
	}
	if n > recs {
		t.Fatalf("%d hedgehogs out, the valley has %d", n, recs)
	}
	// see it snuffling, then come too close
	hog.Wild.fleeT = 0
	w.Teleport(p, w.Over, hog.X+3*TS, hog.Y)
	w.updateHedgehog(hog, tick)
	if !p.P.Codex["creature:hedgehog"] {
		t.Fatal("watching a hedgehog didn't go in the codex")
	}
	w.Teleport(p, w.Over, hog.X+3*TS, hog.Y)
	for i := 0; i < 300 && hog.Wild.fleeT <= 0 && p.X > hog.X; i++ {
		p.X -= 50 * tick // walking up to it
		p.Moving = true
		w.updateHedgehog(hog, tick)
	}
	p.Moving = false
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
	// by day they're gone: each back to its nest and in
	hog.Wild.fleeT = 0
	w.Teleport(p, w.Over, hog.X+12*TS, hog.Y)
	w.Clock = float64(int(w.Clock/1440))*1440 + 1440 + 12*60
	runMinutes(w, 1)
	if !hog.Removed && !hog.Wild.hogHome {
		t.Fatal("day came, and it didn't make for home")
	}
	runMinutes(w, 4)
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
