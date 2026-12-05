package game

import "testing"

// Spring mornings ring with the dawn chorus; winter days have the robin;
// the rain and the night are quiet.
func TestBirdsong(t *testing.T) {
	listen := func(season int, from, mins float64, rain bool) map[string]int {
		w := newTestWorld(t)
		atSeason(w, season)
		w.Clock = float64(int(w.Clock/1440))*1440 + from*60
		w.SetWeather(WClear)
		if rain {
			w.SetWeather(WRain)
		}
		w.Weather.Forced = true
		if rain {
			w.Weather.Rain = 1
		}
		x, y := tileCenter(60, 47)
		w.Teleport(w.Player, w.Over, x, y)
		heard := map[string]int{}
		w.Sfx = func(name string, x, y float64, m *Map, vol float32) { heard[name]++ }
		runMinutes(w, mins)
		return heard
	}
	dawn := listen(0, 5, 120, false)
	noon := listen(0, 11, 120, false)
	if dawn["blackbird"] < 15 || dawn["blackbird"] <= noon["blackbird"]*2 {
		t.Fatalf("dawn chorus %d songs, midday %d", dawn["blackbird"], noon["blackbird"])
	}
	winter := listen(3, 10, 180, false)
	if winter["robin"] == 0 || winter["blackbird"] > 0 {
		t.Fatalf("winter: %v", winter)
	}
	if wet := listen(0, 5, 120, true); wet["blackbird"] > 0 {
		t.Fatal("birds singing in the rain")
	}
}

// After snow, someone from each house clears the doorstep of a morning.
func TestSnowyDoorsteps(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, 3)
	w.Clock = float64(int(w.Clock/1440))*1440 + 6.5*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	swept := map[string]bool{}
	for i := 0; i < 4*60; i++ {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "clearing the snow from the step" {
				swept[a.NPC.Home.Name] = true
			}
		}
	}
	if len(swept) < 3 {
		t.Fatalf("only %d households swept their steps: %v", len(swept), swept)
	}
}
