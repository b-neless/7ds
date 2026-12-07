package game

import (
	"math"
	"testing"
)

func ducks(w *World) []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == WildDuck && !a.Removed {
			out = append(out, a)
		}
	}
	return out
}

// Ducks paddle about the river and never leave the water; they fly off
// when you come close; they go south for the winter.
func TestDucks(t *testing.T) {
	w := newTestWorld(t)
	w.Clock += float64(DaysPerSeason) * 1440 // summer
	// the valley's mallards come and go with the years; for the test, a
	// few fly in from the lands around to each reach with water
	di := spIdx("duck")
	for _, rg := range w.Eco.Regions {
		if !rg.Valley || rg.Water < 20 {
			continue
		}
		have := 0
		for _, an := range w.Eco.Animals {
			if an.alive() && int(an.Sp) == di && int(an.Region) == rg.ID {
				have++
			}
		}
		for _, an := range w.Eco.Animals {
			if have >= 4 {
				break
			}
			if an.alive() && int(an.Sp) == di && !w.Eco.Regions[an.Region].Valley && an.ageYears(w.Eco.Day) >= 1 {
				an.Region = uint8(rg.ID)
				an.Home = 0
				have++
			}
		}
	}
	w.ducksDay()
	ds := ducks(w)
	if len(ds) < 2 {
		t.Fatalf("only %d ducks on the river", len(ds))
	}
	if wildFrame(ds[0]) == nil {
		t.Fatal("no duck picture")
	}
	moved := false
	start := map[*Actor][2]float64{}
	for _, d := range ds {
		start[d] = [2]float64{d.X, d.Y}
	}
	for i := 0; i < 90*60; i++ {
		w.Step(tick)
		for _, d := range ducks(w) {
			if !duckWater(d.Map, d.X, d.Y) && d.Wild.Air <= 0 {
				t.Fatalf("a duck at %.0f,%.0f is out of the water", d.X/TS, d.Y/TS)
			}
		}
		for _, d := range ds {
			if !d.Removed && dist(d.X, d.Y, start[d][0], start[d][1]) > 8 {
				moved = true
			}
		}
	}
	if !moved {
		t.Fatal("the ducks sat still for a minute and a half")
	}
	// walk up to one: up it goes, and comes down on other water (it
	// doesn't vanish: FIXES §70)
	var d *Actor
	for _, x := range ducks(w) {
		if x.Wild.Air <= 0 {
			d = x
			break
		}
	}
	p := w.Player
	x0, y0 := d.X, d.Y
	w.Teleport(p, d.Map, d.X, d.Y+5*TS)
	for i := 0; i < 600 && d.Wild.flyDur <= 0 && p.Y > d.Y; i++ {
		p.Y -= 60 * tick // walking up to it
		p.Moving = true
		w.updateWildlife(tick)
	}
	p.Moving = false
	if d.Wild.flyDur <= 0 {
		t.Fatal("the duck let you walk right up")
	}
	up := 0.0
	for i := 0; i < 60*20 && d.Wild.flyDur > 0; i++ {
		w.updateWildlife(tick)
		up = math.Max(up, d.Wild.Air)
	}
	if d.Removed || d.Wild.flyDur > 0 || !duckWater(d.Map, d.X, d.Y) || up < 20 || dist(d.X, d.Y, x0, y0) < 4*TS {
		t.Fatalf("the duck should fly off and come down on water further along (removed %v, high %.0f, %.1f tiles)", d.Removed, up, dist(d.X, d.Y, x0, y0)/TS)
	}
	// every duck on the water is one of the valley's own
	for _, x := range ducks(w) {
		if an := w.Eco.Animal(x.Wild.Rec); an == nil || !an.alive() {
			t.Fatal("a duck that isn't one of the valley's")
		}
	}
	// winter: the water freezes and they're forced off it
	for _, rg := range w.Eco.Regions {
		if rg.Valley && rg.Water > 0 {
			rg.Frozen = true
		}
	}
	w.Teleport(p, w.Over, 2*TS, 2*TS)
	w.ducksDay()
	if len(ducks(w)) != 0 {
		t.Fatal("ducks on frozen water")
	}
}
