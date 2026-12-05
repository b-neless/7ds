package game

import "testing"

func walkActor(w *World, a *Actor, tx0, ty0, tx1, ty1 int, step float64) {
	x0, y0 := tileCenter(tx0, ty0)
	x1, y1 := tileCenter(tx1, ty1)
	w.Teleport(a, w.Over, x0, y0)
	d := dist(x0, y0, x1, y1)
	for t := 0.0; t < d; t += step {
		a.X, a.Y = x0+(x1-x0)*t/d, y0+(y1-y0)*t/d
		w.Step(tick)
	}
}

func countPrints(w *World, k printKind, g printGround) int {
	n := 0
	for _, f := range w.Prints {
		if f.Map == w.Over && f.Kind == k && f.Ground == g {
			n++
		}
	}
	return n
}

// In winter a walk across the square leaves a trail of boot prints, a
// deer leaves hoof prints and a rabbit paw prints; they fade in hours,
// faster while it snows.
func TestSnowTrails(t *testing.T) {
	w := newTestWorld(t)
	w.Clock += float64(3*DaysPerSeason) * 1440
	w.applySeason(true)
	w.SetWeather(WClear)
	p := w.Player
	walkActor(w, p, 52, 47, 62, 41, 1.5)
	n := countPrints(w, printBoot, inSnow)
	if n < 20 {
		t.Fatalf("only %d boot prints across the square", n)
	}
	left, right := 0, 0
	for _, f := range w.Prints {
		if f.Kind == printBoot {
			// alternate feet either side of the line walked
			if (f.X-1700)*0.5+(f.Y-1500)*0.85 > 0 {
				left++
			} else {
				right++
			}
		}
	}
	if left == 0 || right == 0 {
		t.Fatal("all the prints fell on one side: no left and right feet")
	}
	deer := w.SpawnWild(w.Over, 0, 0, WildDeer)
	walkActor(w, deer, 50, 40, 58, 49, 2)
	rabbit := w.SpawnWild(w.Over, 0, 0, WildRabbit)
	walkActor(w, rabbit, 46, 40, 50, 49, 2)
	if countPrints(w, printHoof, inSnow) < 8 || countPrints(w, printPaw, inSnow) < 8 {
		t.Fatalf("hooves %d, paws %d", countPrints(w, printHoof, inSnow), countPrints(w, printPaw, inSnow))
	}
	// they last a few hours on a still day...
	runMinutes(w, 120)
	if countPrints(w, printBoot, inSnow) < n/2 {
		t.Fatal("the trail vanished within two hours on a clear day")
	}
	runMinutes(w, 240)
	if len(w.Prints) > 0 {
		x := w.Prints[0]
		if w.Clock-x.Born > w.printLife(&x) {
			t.Fatal("old prints weren't forgotten")
		}
	}
	// ...and fresh snow fills them sooner
	w.Prints = nil
	walkActor(w, p, 52, 47, 62, 41, 1.5)
	walked := w.Clock
	w.SetWeather(WRain)
	w.Weather.Forced = true
	runMinutes(w, 90)
	if w.Weather.Snow < 0.2 {
		t.Fatalf("it isn't snowing (%.2f)", w.Weather.Snow)
	}
	for _, f := range w.Prints {
		if f.Born <= walked {
			t.Fatal("falling snow didn't fill the prints")
		}
	}
}

// After rain the dirt paths take muddy prints; grass doesn't; the paths
// dry out over the afternoon. Nothing on a dry summer's day.
func TestMudAfterRain(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	m := w.Over
	var path [2]int
	for ty := 10; ty < m.H-10 && path[0] == 0; ty++ {
		for tx := 10; tx < m.W-20; tx++ {
			run := 0
			for k := 0; k < 6 && m.At(tx+k, ty) == TDirt && m.BldAt(tx+k, ty) < 0; k++ {
				run++
			}
			if run == 6 {
				path = [2]int{tx, ty}
				break
			}
		}
	}
	if path[0] == 0 {
		t.Skip("no dirt path")
	}
	w.SetWeather(WClear)
	walkActor(w, p, path[0], path[1], path[0]+5, path[1], 1.5)
	if len(w.Prints) != 0 {
		t.Fatalf("%d prints on a dry path", len(w.Prints))
	}
	w.SetWeather(WRain)
	w.Weather.Rain = 0.9
	w.Weather.Forced = true
	runMinutes(w, 60)
	if w.groundWet < 0.9 {
		t.Fatalf("an hour of rain left the ground at %.2f", w.groundWet)
	}
	walkActor(w, p, path[0], path[1], path[0]+5, path[1], 1.5)
	if countPrints(w, printBoot, inMud) < 8 {
		t.Fatalf("only %d muddy prints", countPrints(w, printBoot, inMud))
	}
	w.SetWeather(WClear)
	w.Weather.Rain = 0
	w.Weather.Forced = true // and it stays dry
	runMinutes(w, 300)
	if w.groundWet > 0.35 {
		t.Fatalf("still muddy (%.2f) five hours after the rain", w.groundWet)
	}
}

// Wading out of the water leaves a few wet prints on the bank.
func TestWetFeet(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	m := w.Over
	var at [2]int
	for ty := 5; ty < m.H-5 && at[0] == 0; ty++ {
		for tx := 5; tx < m.W-12; tx++ {
			if m.At(tx, ty) != TWater || m.BldAt(tx, ty) >= 0 {
				continue
			}
			ok := true
			for k := 1; k <= 8; k++ {
				if m.At(tx+k, ty) != TGrass || m.BldAt(tx+k, ty) >= 0 {
					ok = false
				}
			}
			if ok {
				at = [2]int{tx, ty}
				break
			}
		}
	}
	if at[0] == 0 {
		t.Skip("no shallow bank")
	}
	w.SetWeather(WClear)
	walkActor(w, p, at[0], at[1], at[0]+8, at[1], 1.5)
	n := countPrints(w, printBoot, wetPrint)
	if n == 0 || n > 16 {
		t.Fatalf("%d wet prints after wading", n)
	}
	runMinutes(w, 20)
	if countPrints(w, printBoot, wetPrint) != 0 {
		t.Fatal("wet prints never dried")
	}
}
