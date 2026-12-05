package game

import "testing"

func geeseUp(w *World) int {
	n := 0
	for _, p := range w.Parts {
		if p.Kind == PGoose {
			n++
		}
	}
	return n
}

// Spring and autumn days see skeins of geese cross the sky, honking, in
// a V heading north-west in spring and south-east in autumn; never in
// summer, winter or at night.
func TestGeeseMigrate(t *testing.T) {
	w := newTestWorld(t)
	honks := 0
	w.Sfx = func(name string, x, y float64, m *Map, vol float32) {
		if name == "honk" {
			honks++
		}
	}
	w.Clock = float64(int(w.Clock/1440)+1)*1440 + 8*60
	atSeason(w, 0)
	w.SetWeather(WClear)
	w.Weather.Forced = true
	x, y := tileCenter(60, 46)
	w.Teleport(w.Player, w.Over, x, y) // out in the square
	most := 0
	var vx, vy float64
	for i := 0; i < 10*60 && most == 0; i++ {
		runMinutes(w, 1)
		if n := geeseUp(w); n > most {
			most = n
			for _, p := range w.Parts {
				if p.Kind == PGoose {
					vx, vy = p.VX, p.VY
				}
			}
		}
	}
	if most < 7 || honks == 0 {
		t.Fatalf("a spring day: %d geese at most, %d honks", most, honks)
	}
	if vx >= 0 || vy >= 0 {
		t.Fatalf("spring geese flying %.0f,%.0f, not north-west", vx, vy)
	}
	w.flySkein(w.Player) // and they fly on together
	goose := w.Parts[len(w.Parts)-1]
	before := goose.X
	w.Step(1)
	if goose.Kind != PGoose || goose.X >= before {
		t.Fatal("the skein didn't move")
	}
	// summer days and spring nights: none
	w.Parts = nil
	atSeason(w, 1)
	w.Clock = float64(int(w.Clock/1440))*1440 + 9*60
	runMinutes(w, 8*60)
	if geeseUp(w) > 0 {
		t.Fatal("geese in summer")
	}
}
