package game

import "testing"

// Breath shows on a winter's day, not a summer noon or indoors, and
// never touches the world's own random numbers.
func TestBreathInTheCold(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	x, y := tileCenter(58, 45)
	w.Teleport(p, w.Over, x, y)
	breaths := func() int {
		n := 0
		for _, pt := range w.Parts {
			if pt.Kind == PBreath && pt.Map == w.Over && dist(pt.X, pt.Y, p.X, p.Y) < 30 {
				n++
			}
		}
		return n
	}
	w.Clock = float64(DaysPerSeason)*1440 + 12*60 // summer noon
	w.applySeason(true)
	w.SetWeather(WClear)
	w.Parts = nil
	for i := 0; i < 6*60; i++ {
		w.updateBreath(tick)
	}
	if breaths() != 0 {
		t.Fatal("breath showed on a summer noon")
	}
	w.Clock += float64(2*DaysPerSeason) * 1440 // winter
	w.applySeason(true)
	rng := *w.Rng
	for i := 0; i < 6*60; i++ {
		w.updateBreath(tick)
	}
	if breaths() == 0 {
		t.Fatal("no breath on a winter's day")
	}
	if *w.Rng != rng {
		t.Fatal("breath used the world's random numbers")
	}
	// indoors, none
	kettle := w.ByName["Marta Hollis"]
	w.Teleport(p, kettle.Map, kettle.X, kettle.Y+20)
	if w.BuildingAt(p.Map, p.X, p.Y) == nil && !p.Map.Indoor {
		t.Skip("Marta isn't indoors")
	}
	w.Parts = nil
	for i := 0; i < 6*60; i++ {
		w.updateBreath(tick)
	}
	if breaths() != 0 {
		t.Fatal("breath showed indoors")
	}
}

// Rain fills puddles on the paths and the square; walking through one
// splashes and wets your feet; they dry up, and there are none in winter.
func TestPuddles(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	spots := m.puddleSpots()
	if len(spots) < 20 {
		t.Fatalf("only %d places for puddles", len(spots))
	}
	for _, s := range spots {
		tx, ty := int(s.X)/TS, int(s.Y)/TS
		if m.BldAt(tx, ty) >= 0 || m.At(tx, ty).IsWater() {
			t.Fatal("a puddle inside a building or in the river")
		}
	}
	w.SetWeather(WClear)
	if w.puddleWet() != 0 || w.puddleAt(m, spots[0].X, spots[0].Y) != nil {
		t.Fatal("puddles on a dry day")
	}
	w.SetWeather(WRain)
	w.Weather.Rain = 0.9
	w.Weather.Forced = true
	runMinutes(w, 60)
	if w.puddleWet() < 0.9 {
		t.Fatalf("an hour of rain: puddles at %.2f", w.puddleWet())
	}
	p := w.Player
	s := spots[len(spots)/2]
	w.Teleport(p, m, s.X, s.Y)
	if w.puddleAt(m, p.X, p.Y) == nil {
		t.Fatal("standing in the middle of a puddle, but no puddle")
	}
	rng := *w.Rng
	p.wetFeet = 0
	w.splashThrough(p)
	if p.wetFeet == 0 {
		t.Fatal("walking through a puddle didn't wet your feet")
	}
	if *w.Rng != rng {
		t.Fatal("splashing used the world's random numbers")
	}
	w.Weather.Forced = false
	w.SetWeather(WClear)
	w.Weather.Rain = 0
	runMinutes(w, 240)
	if w.puddleWet() != 0 {
		t.Fatalf("puddles still there (%.2f) four hours after the rain", w.puddleWet())
	}
	w.groundWet = 1
	w.Clock += float64(3*DaysPerSeason) * 1440
	if w.Season() != 3 || w.puddleWet() != 0 {
		t.Fatal("puddles lying on the snow")
	}
}
