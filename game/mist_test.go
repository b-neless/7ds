package game

import "testing"

// Still mornings: mist on the river at first light, gone by mid-morning,
// none in a wind or in winter; dew on summer mornings.
func TestMistAndDew(t *testing.T) {
	w := newTestWorld(t)
	at := func(season int, sinceRise float64) {
		atSeason(w, season)
		w.Clock = float64(int(w.Clock/1440))*1440 + 12*60
		rise, _ := w.sunTimes()
		w.Clock = float64(int(w.Clock/1440))*1440 + (rise+sinceRise)*60
	}
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Wind = 0.1
	at(0, 0.2)
	if w.mistiness() < 0.8 {
		t.Fatalf("a still spring dawn: mist %.2f", w.mistiness())
	}
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	x, y := s.SpotPos(0)
	w.Teleport(w.Player, w.Over, x, y)
	w.Parts = nil
	for i := 0; i < 120; i++ {
		w.riverMist(w.Player, w.amb())
	}
	mist := 0
	for _, p := range w.Parts {
		if p.Kind == PMist {
			mist++
			if !w.Over.At(int(p.X)/TS, int(p.Y)/TS).IsWater() {
				t.Fatal("mist rising off dry land")
			}
		}
	}
	if mist == 0 {
		t.Fatal("no mist on the river")
	}
	at(0, 2.5)
	if w.mistiness() > 0 {
		t.Fatal("mist at mid-morning")
	}
	at(0, 0.2)
	w.Weather.Wind = 0.6
	if w.mistiness() > 0 {
		t.Fatal("mist in a wind")
	}
	w.Weather.Wind = 0.1
	at(3, 0.2)
	if w.mistiness() > 0 {
		t.Fatal("river mist in winter")
	}
	at(1, 0.5)
	if w.dew() <= 0 {
		t.Fatal("no dew on a summer morning")
	}
	at(1, 3)
	if w.dew() > 0 {
		t.Fatal("dew at mid-morning")
	}
}

// Fish rise at dusk: rings on the water, mostly then.
func TestFishRising(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, 1)
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Wind = 0.1
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	x, y := s.SpotPos(0)
	w.Teleport(w.Player, w.Over, x, y)
	plops := map[string]int{}
	w.Sfx = func(name string, x, y float64, m *Map, vol float32) { plops[name]++ }
	count := func(hour float64) int {
		w.Clock = float64(int(w.Clock/1440))*1440 + hour*60
		plops["plop"] = 0
		for i := 0; i < 60; i++ {
			w.fishRising()
		}
		return plops["plop"]
	}
	_, set := w.sunTimes()
	dusk, noon := count(set-0.5), count(13)
	if dusk < 8 || dusk <= noon*2 {
		t.Fatalf("an hour of dusk: %d rises; noon: %d", dusk, noon)
	}
}
