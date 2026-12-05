package game

import "testing"

func TestDressingForTheWeather(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	gil := w.ByName["Gil Barrow"]
	plain := gil.Sheet
	if plain.Look.Cape {
		t.Skip("Gil already wears a cloak")
	}
	w.Clock = 12 * 60
	w.Weather.Rain = 0
	w.dressForWeather()
	if gil.Sheet != plain {
		t.Fatal("dressed up on a fine spring day")
	}
	// rain: cloak and hood
	w.Weather.Rain = 0.8
	w.dressForWeather()
	l := gil.Sheet.Look
	if !l.Cape || (plain.Look.Hat == HatNone && l.Hat != HatHood) {
		t.Fatalf("no cloak and hood in the rain: cape %v hat %d", l.Cape, l.Hat)
	}
	// the save keeps the plain look
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	gil2 := g.W.ByName["Gil Barrow"]
	if gil2.Sheet.Look != plain.Look {
		t.Fatal("the rain cloak was saved as part of Gil's look")
	}
	// it clears: the cloak comes off
	w.Weather.Rain = 0
	w.dressForWeather()
	if gil.Sheet != plain {
		t.Fatal("still cloaked after the rain stopped")
	}
	// winter: a cloak, but no hood unless it's snowing
	w.Clock = float64(3*DaysPerSeason-w.DayOffset)*1440 + 12*60
	for w.Season() != 3 {
		w.Clock += 1440
	}
	w.Weather.Snow = 0
	w.dressForWeather()
	if !gil.Sheet.Look.Cape || gil.Sheet.Look.Hat != plain.Look.Hat {
		t.Fatal("winter should mean a cloak and no hood")
	}
	w.Weather.Snow = 0.6
	w.dressForWeather()
	if plain.Look.Hat == HatNone && gil.Sheet.Look.Hat != HatHood {
		t.Fatal("no hood up in the snow")
	}
}
