package game

import "testing"

// Clear late-autumn mornings bring a hoarfrost that the sun burns off;
// none in summer or under cloud. The sky's colour keeps to the sun.
func TestHoarfrostAndSolarLight(t *testing.T) {
	w := newTestWorld(t)
	for w.Season() != 2 || w.SeasonDay() != 8 {
		w.Clock += 1440
	}
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Cloud = 0
	rise, _ := w.sunTimes()
	w.Clock = float64(int(w.Clock/1440))*1440 + (rise+0.5)*60
	if f := w.frost(); f < 0.5 {
		t.Fatalf("a clear autumn dawn: frost %.2f", f)
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + (rise+3)*60
	if w.frost() > 0 {
		t.Fatal("frost lingering at mid-morning")
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + (rise+0.5)*60
	w.Weather.Cloud = 0.8
	if w.frost() > 0 {
		t.Fatal("frost under cloud")
	}
	atSeason(w, 1)
	w.Weather.Cloud = 0
	if w.frost() > 0 {
		t.Fatal("frost in summer")
	}
	// the sky's colour follows sunrise and sunset, not the clock
	for w.Season() != 3 || w.SeasonDay() != 1 {
		w.Clock += 1440
	}
	_, set := w.sunTimes()
	w.Clock = float64(int(w.Clock/1440))*1440 + (set+1.5)*60
	if sh := w.solarHour(); sh < 20.5 {
		t.Fatalf("a winter evening 90 minutes after sunset lit like %.1f o'clock", sh)
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 12.75*60
	if sh := w.solarHour(); sh < 12.7 || sh > 12.8 {
		t.Fatalf("noon at %.2f", sh)
	}
}
