package game

import "testing"

// A fine summer evening: folk sit out on their doorsteps; not in winter or
// in the rain.
func TestSittingOut(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, 1)
	w.Clock = float64(int(w.Clock/1440))*1440 + 18*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Cloud, w.Weather.Wind = 0.1, 0.2
	out := map[string]bool{}
	stuck := 0
	for w.Hour() < 21.4 {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC == nil {
				continue
			}
			if a.NPC.Act != nil && a.NPC.Act.Label == "sitting out on the doorstep" && a.NPC.Act.I >= 2 {
				out[a.Name] = true
				if home := a.NPC.Home; home != nil {
					ox, oy := home.Outside()
					if tx, ty := a.TileXY(); abs(tx-ox) > 2 || abs(ty-oy) > 2 {
						t.Fatalf("%s sitting out at %d,%d, door at %d,%d", a.Name, tx, ty, ox, oy)
					}
				}
			}
			if a.NPC.failLabel == "sitting out on the doorstep" && w.Clock-a.NPC.failSince >= 5 {
				stuck++
			}
		}
	}
	if len(out) < 2 || stuck > 10 {
		t.Fatalf("sitting out: %v, %d stuck", out, stuck)
	}
	w.Weather.Rain = 1
	if w.doorstepWeather() {
		t.Fatal("sitting out in the rain")
	}
	atSeason(w, 3)
	w.Weather.Rain = 0
	w.Clock = float64(int(w.Clock/1440))*1440 + 19*60
	if w.doorstepWeather() {
		t.Fatal("sitting out in winter")
	}
}
