package game

import "testing"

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
			if !duckWater(d.Map, d.X, d.Y) {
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
	// walk up to one
	d := ducks(w)[0]
	p := w.Player
	w.Teleport(p, d.Map, d.X, d.Y+30)
	w.updateWildlife(tick)
	if !d.Removed {
		t.Fatal("the duck let you walk right up")
	}
	// winter
	w.Clock += float64(2*DaysPerSeason) * 1440
	w.ducksDay()
	if len(ducks(w)) != 0 {
		t.Fatal("ducks on the river in winter")
	}
}
