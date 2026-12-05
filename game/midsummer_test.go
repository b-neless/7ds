package game

import (
	"strings"
	"testing"
)

func toMidsummer(w *World, hour float64) {
	atSeason(w, 1)
	for w.SeasonDay() != festivalDay {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + hour*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Rain = 0
}

// After the Games the fire's lit at dusk; they dance round it, the bold
// leap it, and so can you; it's all gone by midnight.
func TestMidsummerFire(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	toMidsummer(w, 19.5)
	runMinutes(w, 1)
	if !w.Festival {
		t.Fatal("no Midsummer festival in the evening")
	}
	dancing, leapt := false, false
	for w.Hour() < 21.5 {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC == nil {
				continue
			}
			if a.NPC.Act != nil && strings.Contains(a.NPC.Act.Label, "Midsummer fire") {
				dancing = true
			}
			if a.hopDur > 0 || a.hopT > 0 {
				leapt = true
			}
		}
		if w.Tick%7 == 0 {
			// hops are short: look in between minutes too
			for i := 0; i < 20; i++ {
				w.Step(tick)
				for _, a := range w.Actors {
					leapt = leapt || (a.NPC != nil && a.hopDur > 0)
				}
			}
		}
	}
	fire := w.festFire()
	if fire == nil || fire.Name != "Midsummer fire" || !fire.Lit {
		t.Fatal("no Midsummer fire lit")
	}
	if !dancing {
		t.Fatal("nobody dancing round the fire")
	}
	if !leapt {
		t.Fatal("nobody leapt the fire all evening")
	}
	if w.objectAction(p, fire) != "Leap the fire" {
		t.Fatalf("the fire offers %q", w.objectAction(p, fire))
	}
	w.Teleport(p, w.Over, fire.X-3*TS, fire.Y-8)
	msg := w.LeapFire(p, fire)
	if !strings.Contains(msg, "leap") || p.hopDur <= 0 {
		t.Fatalf("leaping: %q", msg)
	}
	for i := 0; i < 120 && p.hopDur > 0; i++ {
		w.Step(tick)
	}
	if p.hopDur > 0 || p.X <= fire.X {
		t.Fatalf("didn't land on the far side: %.0f vs fire %.0f", p.X, fire.X)
	}
	if !p.P.LeptFire || p.P.LeapDay != w.today1() {
		t.Fatal("the leap isn't remembered")
	}
	if !strings.Contains(w.LeapFire(p, fire), "again") {
		t.Fatal("a second leap counts the same as the first")
	}
	for w.Hour() < midsummerEnd+0.1 {
		runMinutes(w, 1)
	}
	if w.Festival || w.festFire() != nil {
		t.Fatal("the fire's still going after half past eleven")
	}
}

// No fire in the rain.
func TestMidsummerRain(t *testing.T) {
	w := newTestWorld(t)
	toMidsummer(w, 20.5)
	w.Weather.Rain = 1
	w.SetWeather(WRain)
	runMinutes(w, 2)
	if w.midsummerEvening() || w.festFire() != nil {
		t.Fatal("a Midsummer fire in the rain")
	}
}
