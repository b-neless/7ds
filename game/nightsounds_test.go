package game

import "testing"

// nightAt puts the player outdoors by the river at a given season and hour.
func nightAt(t *testing.T, season int, hour float64) (*World, map[string]int) {
	t.Helper()
	w := newTestWorld(t)
	w.Clock = float64(season*DaysPerSeason-w.DayOffset+4)*1440 + hour*60
	for w.Season() != season {
		w.Clock += 1440
	}
	w.applySeason(true)
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Wind = 0.2
	// on the bank by the first fishing spot
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	x, y := s.SpotPos(0)
	w.Teleport(w.Player, w.Over, x, y)
	w.Step(tick)
	birdsLiveNear(w, "tawnyowl", 2) // a pair of owls in the trees by the river
	heard := map[string]int{}
	w.Sfx = func(name string, x, y float64, m *Map, vol float32) { heard[name]++ }
	return w, heard
}

func countBats(w *World) int {
	n := 0
	for _, p := range w.Parts {
		if p.Kind == PBat {
			n++
		}
	}
	return n
}

// Summer nights: owls, frogs by the water, crickets; bats at dusk.
func TestSummerNightSounds(t *testing.T) {
	w, heard := nightAt(t, 1, 22.5)
	runMinutes(w, 180)
	if heard["owl"] == 0 || heard["frog"] == 0 || heard["cricket"] == 0 {
		t.Fatalf("a summer night by the river: %v", heard)
	}
	// dusk: bats
	w2, _ := nightAt(t, 1, 12)
	_, set := w2.sunTimes()
	w2.Clock = float64(int(w2.Clock/1440))*1440 + (set+0.3)*60
	bats := 0
	for i := 0; i < 30; i++ {
		runMinutes(w2, 1)
		bats = max(bats, countBats(w2))
	}
	if bats == 0 {
		t.Fatal("no bats at a summer dusk")
	}
}

// Winter nights are owls only; days and rain are quiet; indoors hears none.
func TestNightSoundsInSeason(t *testing.T) {
	w, heard := nightAt(t, 3, 22.5)
	runMinutes(w, 180)
	if heard["frog"] > 0 || heard["cricket"] > 0 || countBats(w) > 0 {
		t.Fatalf("frogs, crickets or bats in winter: %v", heard)
	}
	if heard["owl"] == 0 {
		t.Fatal("no owls on a winter night")
	}
	w, heard = nightAt(t, 1, 12)
	runMinutes(w, 60)
	if heard["owl"]+heard["frog"]+heard["cricket"] > 0 {
		t.Fatalf("night sounds at noon: %v", heard)
	}
	w, heard = nightAt(t, 1, 23)
	w.SetWeather(WRain)
	runMinutes(w, 10) // the rain sets in
	for k := range heard {
		delete(heard, k)
	}
	runMinutes(w, 60)
	if heard["owl"]+heard["cricket"] > 0 {
		t.Fatalf("night sounds through the rain: %v", heard)
	}
	w, heard = nightAt(t, 1, 23)
	if inn := w.BuildingByKind(BTavern); inn != nil && inn.Upstairs != nil {
		w.Teleport(w.Player, inn.Upstairs, 5*TS, 6*TS)
		runMinutes(w, 60)
		if heard["owl"]+heard["frog"]+heard["cricket"] > 0 {
			t.Fatalf("night sounds indoors: %v", heard)
		}
	}
}
