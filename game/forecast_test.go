package game

import "testing"

func TestForecastComesTrue(t *testing.T) {
	w := newTestWorld(t)
	// over many days, wet forecasts should bring far more rain than fair ones
	rain := map[Outlook]float64{}
	days := map[Outlook]int{}
	for d := 0; d < 60; d++ {
		forecast := w.Weather.Tomorrow
		w.Clock = float64(int(w.Clock/1440)+1) * 1440
		w.forecastDay()
		if w.Weather.Outlook != forecast {
			t.Fatal("today's outlook should be yesterday's forecast")
		}
		wet := 0.0
		for m := 0; m < 24*60; m += 10 {
			w.updateWeather(10)
			if w.Weather.Kind == WRain || w.Weather.Kind == WStorm {
				wet++
			}
		}
		rain[forecast] += wet
		days[forecast]++
	}
	avg := func(o Outlook) float64 {
		if days[o] == 0 {
			return -1
		}
		return rain[o] / float64(days[o])
	}
	t.Logf("wet share by outlook: fair %.0f changeable %.0f wet %.0f stormy %.0f (days %v)", avg(OutFair), avg(OutChangeable), avg(OutWet), avg(OutStormy), days)
	if days[OutFair] == 0 || days[OutWet] == 0 {
		t.Skip("not enough of each outlook in sixty days")
	}
	if avg(OutWet) <= avg(OutFair)*2 {
		t.Fatal("wet forecasts should bring much more rain than fair ones")
	}
	if w.forecastLine() == "" {
		t.Fatal("no forecast to tell")
	}
}
