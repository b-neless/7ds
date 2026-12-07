package game

import "testing"

// Spring mornings ring with the dawn chorus of whatever birds live there;
// winter days have the robin; the rain and the night are quiet; a kind
// that's gone from the valley isn't heard; what you hear goes in your
// bird book.
func TestBirdsong(t *testing.T) {
	var lastW *World
	listen := func(season int, from, mins float64, rain bool, prep func(w *World)) map[string]int {
		w := newTestWorld(t)
		lastW = w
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
		w.Step(tick)
		if prep != nil {
			prep(w)
		}
		// the garden birds of the village about the square
		for _, k := range []string{"robin", "blackbird", "chaffinch", "bluetit"} {
			ri := w.ecoRegionAt(w.Over, x, y)
			if w.Eco.Regions[ri].Birds[birdIdx(k)].count() > 0 || k != "blackbird" {
				birdsLiveNear(w, k, 2)
			}
		}
		heard := map[string]int{}
		w.Sfx = func(name string, x, y float64, m *Map, vol float32) { heard[name]++ }
		runMinutes(w, mins)
		return heard
	}
	songs := func(h map[string]int) int {
		calls := map[string]bool{}
		for _, v := range birdVoices {
			if v.Sound != "bird" { // (sparrows' chirps are heard about the yards anyway)
				calls[v.Sound] = true
			}
		}
		n := 0
		for k, v := range h {
			if calls[k] {
				n += v
			}
		}
		return n
	}
	dawn := listen(0, 5, 120, false, nil)
	noon := listen(0, 11, 120, false, nil)
	if songs(dawn) < 25 || songs(dawn) <= songs(noon)*2 || dawn["blackbird"] == 0 || dawn["robin"]+dawn["finch"]+dawn["twitter"] == 0 {
		t.Fatalf("dawn chorus %v, midday %v", dawn, noon)
	}
	winter := listen(3, 10, 180, false, nil)
	if winter["robin"] == 0 || winter["blackbird"]+winter["finch"] > 0 {
		t.Fatalf("winter: %v", winter)
	}
	if wet := listen(0, 5, 120, true, nil); songs(wet)-wet["honk"] > 0 { // (geese fly over in any weather)
		t.Fatalf("birds singing in the rain: %v", wet)
	}
	// the blackbirds gone from the valley: none sing (each song is a bird's)
	quiet := listen(0, 5, 120, false, func(w *World) {
		bi := birdIdx("blackbird")
		for _, rg := range w.eco().Regions {
			if rg.Valley {
				rg.Birds[bi].Adult, rg.Birds[bi].Young = 0, 0
			}
		}
		keep := w.Birdfolk[:0]
		for _, b := range w.Birdfolk {
			if b.Sp != bi {
				keep = append(keep, b)
			}
		}
		w.Birdfolk = keep
	})
	if quiet["blackbird"] > 0 || songs(quiet) == 0 {
		t.Fatalf("with no blackbirds: %v", quiet)
	}
	if n := lastW.birdNote("robin"); n == nil || !n.Heard {
		t.Fatal("the robin you heard isn't in your bird book")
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
