package game

import "testing"

// Long summer days, short winter ones; the start of spring as before.
func TestSeasonalDaylight(t *testing.T) {
	w := newTestWorld(t)
	at := func(season, day int, hour float64) float64 {
		w.Clock = float64(season*DaysPerSeason+day-1-w.DayOffset)*1440 + hour*60
		for w.Season() != season || w.SeasonDay() != day {
			w.Clock += 1440
		}
		return w.Daylight()
	}
	if d := at(0, 1, 6.5); d < 0.7 || d > 0.8 {
		t.Fatalf("spring's first morning at 6:30: %.2f", d)
	}
	if d := at(1, 1, 21); d < 0.5 {
		t.Fatalf("a midsummer evening at nine: %.2f", d)
	}
	if d := at(3, 1, 18.5); d > 0.2 {
		t.Fatalf("a midwinter evening at half six: %.2f", d)
	}
	if d := at(3, 1, 7); d > 0.3 {
		t.Fatalf("a midwinter morning at seven: %.2f", d)
	}
	sr, ss := w.sunTimes()
	at(1, 1, 12)
	lr, ls := w.sunTimes()
	if ls-lr < ss-sr+5 {
		t.Fatalf("summer day %.1fh, winter %.1fh", ls-lr, ss-sr)
	}
	// the lamps go on later in summer than in winter
	at(1, 1, 12)
	sd, _, _, _ := w.lampHours()
	at(3, 1, 12)
	wd, _, _, _ := w.lampHours()
	if sd <= wd+2 || clockText(6.75) != "6:45" {
		t.Fatalf("lamps lit %s in summer, %s in winter", clockText(sd), clockText(wd))
	}
}
