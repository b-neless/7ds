package game

import "testing"

func underWater(w *World) int {
	n := 0
	for _, i := range w.plain {
		if w.Over.T[i] == TWater {
			n++
		}
	}
	return n
}

// A long soaking in spring floods the meadows by the Wend, around (not
// over) anyone standing there; a couple of dry days later it drains back.
// A save in flood keeps it; a save after it has gone keeps the grass.
func TestSpringFlood(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	if len(w.plain) < 20 {
		t.Fatalf("a flood plain of %d squares", len(w.plain))
	}
	w.Clock = float64(int(w.Clock/1440)+1)*1440 + 6*60
	w.SetWeather(WRain)
	w.Weather.Forced = true
	w.Weather.Rain = 1
	for i := 0; i < 8*60 && !w.flooding(); i++ {
		runMinutes(w, 1)
		w.Weather.Rain = 1
	}
	if !w.flooding() {
		t.Fatal("eight hours of heavy spring rain and no flood")
	}
	runMinutes(w, 60)
	if n := underWater(w); n < len(w.plain)/3 {
		t.Fatalf("an hour into the flood only %d of %d squares under", n, len(w.plain))
	}
	for _, a := range w.Actors {
		if a.Map == w.Over && !a.Removed && a.Boat == nil && a.InBoat == nil && !a.Swimming {
			if tx, ty := a.TileXY(); w.Over.At(tx, ty) == TWater && w.Over.Height[ty*w.Over.W+tx] == 0 {
				for _, i := range w.plain {
					if int(i) == ty*w.Over.W+tx {
						t.Fatalf("%s drowned where they stood", a.Name)
					}
				}
			}
		}
	}
	news := ""
	for _, s := range w.crierNews() {
		news += s
	}
	if w.floodRemark() == "" || len(news) == 0 || news[:9] != "The Wend " {
		t.Fatalf("nobody talks of the flood: %q", news)
	}
	// saved in flood
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if !w.flooding() || underWater(w) == 0 {
		t.Fatal("the flood went with the load")
	}
	// the rain stops; two days on it's gone
	w.SetWeather(WClear)
	w.Weather.Rain = 0
	runMinutes(w, 30)
	if !w.flooding() {
		t.Fatal("drained the moment the rain stopped")
	}
	// skip ahead to the morning it starts to go down
	w.Clock = float64(w.FloodUntil-1-w.DayOffset)*1440 + 8*60
	for i := 0; i < 6*60 && w.flooding(); i += 10 {
		runMinutes(w, 10)
	}
	if w.flooding() || underWater(w) != 0 {
		t.Fatalf("still %d squares under after four dry days", underWater(w))
	}
	for _, i := range w.plain {
		if w.Over.T[i] != TGrass {
			t.Fatal("the meadow didn't come back as grass")
		}
	}
}

// Summer storms don't flood the meadows.
func TestNoSummerFlood(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, 1)
	w.SetWeather(WStorm)
	w.Weather.Forced = true
	for i := 0; i < 8*60; i++ {
		runMinutes(w, 1)
		w.Weather.Rain = 1
	}
	if w.flooding() || underWater(w) > 0 {
		t.Fatal("a summer flood")
	}
}
