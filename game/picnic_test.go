package game

import "testing"

// A fine summer Restday afternoon: families go out on the meadow with a
// blanket; the blankets are packed away after.
func TestSummerPicnics(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, 1)
	for !w.IsRestDay() {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 12*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Cloud = 0
	most, eating, kids := 0, false, false
	for w.Hour() < picnicTo-0.2 {
		runMinutes(w, 1)
		most = max(most, len(w.picnics))
		for _, a := range w.Actors {
			if a.NPC == nil || a.NPC.Act == nil {
				continue
			}
			switch a.NPC.Act.Label {
			case "picnicking":
				eating = true
			case "playing by the picnic":
				kids = true
			}
		}
	}
	if most == 0 || !eating {
		t.Fatalf("no picnics on a summer Restday: %d blankets, eating %v, kids %v", most, eating, kids)
	}
	runMinutes(w, 30)
	if len(w.picnics) != 0 {
		t.Fatal("blankets left out on the meadow")
	}
	for _, o := range w.Over.Objects {
		if o.Name == "Picnic blanket" {
			t.Fatal("a blanket object left behind")
		}
	}
}
