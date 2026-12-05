package game

import (
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// The moon goes through all eight phases in sixteen days, two days each;
// a full moon brightens the night and a new moon darkens it; daylight
// doesn't care.
func TestMoonPhases(t *testing.T) {
	w := newTestWorld(t)
	seen := map[int]int{}
	for d := 0; d < moonCycle; d++ {
		seen[moonPhaseOf(d)]++
	}
	for ph := 0; ph < 8; ph++ {
		if seen[ph] != 2 {
			t.Fatalf("phase %d lasts %d days", ph, seen[ph])
		}
	}
	if moonPhaseOf(5) != moonPhaseOf(5+moonCycle) {
		t.Fatal("the cycle doesn't repeat")
	}
	w.SetWeather(WClear)
	w.Weather.Cloud, w.Weather.Rain = 0, 0
	at := func(phase int, hour float64) float64 {
		for d := 0; ; d++ {
			if moonPhaseOf(d) == phase {
				w.Clock = float64(d-w.DayOffset)*1440 + hour*60
				r, _, _ := w.moonTint(0.4, 0.4, 0.6)
				return r
			}
		}
	}
	full, dark := at(4, 23), at(0, 23)
	if !(full > 0.4 && dark < 0.4) {
		t.Fatalf("full moon %.3f, new moon %.3f", full, dark)
	}
	if at(4, 13) != 0.4 || at(0, 13) != 0.4 {
		t.Fatal("the moon changed the light at noon")
	}
	// the small hours belong to the night before
	for d := 0; ; d++ {
		if moonPhaseOf(d) == 4 && moonPhaseOf(d+1) != 4 {
			w.Clock = float64(d+1-w.DayOffset)*1440 + 2*60
			if w.MoonPhase() != 4 {
				t.Fatal("the full moon vanished at midnight")
			}
			break
		}
	}
	// clouds hide it
	w.Weather.Cloud = 1
	if w.moonLight() > 0.25 {
		t.Fatal("a full moon shines through cloud")
	}
}

// The phase picture: new is dark, full is lit, the first quarter lit on
// the right, the last on the left.
func TestMoonDrawing(t *testing.T) {
	lit := func(phase int) (l, r int) {
		img := e.NewImage(11, 11)
		drawMoon(img, 5, 5, 5, phase)
		for y := 0; y < 11; y++ {
			for x := 0; x < 11; x++ {
				if c := img.Pix[y*11+x]; c&0xffffff == 0xf4ecc8 || c&0xffffff == 0xfffbe8 {
					if x < 5 {
						l++
					} else if x > 5 {
						r++
					}
				}
			}
		}
		return
	}
	if l, r := lit(0); l+r != 0 {
		t.Fatal("light on a new moon")
	}
	if l, r := lit(4); l < 20 || r < 20 {
		t.Fatal("a full moon isn't full")
	}
	if l, r := lit(2); r <= l*3 {
		t.Fatalf("first quarter: left %d right %d", l, r)
	}
	if l, r := lit(6); l <= r*3 {
		t.Fatalf("last quarter: left %d right %d", l, r)
	}
}
