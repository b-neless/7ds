package game

import "testing"

// toWashday: the next Moonday at the given hour, dry.
func toWashday(w *World, hour float64) {
	w.Clock = float64(int(w.Clock/1440)+1)*1440 + hour*60
	for w.WeekDay() != washDay || w.Season() == 3 {
		w.Clock += 1440
	}
	w.applySeason(true)
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Rain = 0
}

func linesOut(w *World) (n int, lines []*Object) {
	lines = w.ObjectsOf(w.Over, OWashLine)
	for _, o := range lines {
		if o.Stage == 1 {
			n++
		}
	}
	return
}

// Moonday morning the households hang their washing out; in the afternoon
// it comes in; other days the lines stay bare.
func TestWashday(t *testing.T) {
	w := newTestWorld(t)
	_, lines := linesOut(w)
	if len(lines) < 5 {
		t.Fatalf("%d washing lines in the village", len(lines))
	}
	for _, o := range lines {
		if o.Var < 0 || w.Buildings[o.Var].Name != o.Name {
			t.Fatalf("line %q doesn't belong to its house", o.Name)
		}
	}
	toWashday(w, 6)
	runMinutes(w, 5*60) // to 11:00
	out, _ := linesOut(w)
	if out < 3 {
		t.Fatalf("only %d of %d households hung their washing on a dry Moonday", out, len(lines))
	}
	// it came in by the evening
	for w.Hour() < 20 {
		runMinutes(w, 10)
	}
	if out, _ := linesOut(w); out > 1 {
		t.Fatalf("%d lines still full at 8 in the evening", out)
	}
	// a Tideday: nothing goes out
	runMinutes(w, 14*60)
	for w.Hour() < 11 {
		runMinutes(w, 10)
	}
	if out, _ := linesOut(w); out > 0 {
		t.Fatalf("washing hung out on a %s", WeekDays[w.WeekDay()])
	}
}

// Rain on the washing: someone runs to bring it in.
func TestRainOnTheWashing(t *testing.T) {
	w := newTestWorld(t)
	toWashday(w, 9.5)
	_, lines := linesOut(w)
	for _, o := range lines {
		if o.Name != "Vacant Cottage" {
			w.hangOut(o)
		}
	}
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	ran := false
	for i := 0; i < 90; i++ {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "bringing in the washing" && a.NPC.Act.Steps[0].Run {
				ran = true
			}
		}
	}
	out, _ := linesOut(w)
	if !ran || out > 1 {
		t.Fatalf("rain on the washing: ran %v, %d of %d lines still out after an hour and a half", ran, out, len(lines))
	}
}
