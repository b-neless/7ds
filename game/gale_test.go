package game

import (
	"strings"
	"testing"
)

// An autumn storm is a gale; the morning after, branches are down in the
// woods; you can gather them for firewood, Dorrin and the children go out
// for them, and what's left rots away after a few days.
func TestGaleWindfall(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	atSeason(w, 2)
	w.Clock = float64(int(w.Clock/1440))*1440 + 15*60
	w.SetWeather(WStorm)
	w.Weather.Forced = true
	w.Weather.Rain, w.Weather.Wind = 1, 1
	if !w.gale() {
		t.Fatal("an autumn storm isn't a gale")
	}
	w.Teleport(p, w.Over, 60*TS, 46*TS)
	runMinutes(w, 3)
	if w.galeDay != w.today1() {
		t.Fatal("the gale isn't noted")
	}
	w.SetWeather(WClear)
	w.Weather.Rain, w.Weather.Wind = 0, 0.2
	for w.Hour() > 1 {
		runMinutes(w, 10) // through to the next morning
	}
	left := w.windfallLeft()
	if len(left) < windfallCount/2 {
		t.Fatalf("only %d branches down after a gale", len(left))
	}
	o := left[0]
	if w.objectAction(p, o) != "Gather fallen branch" {
		t.Fatalf("a branch offers %q", w.objectAction(p, o))
	}
	before := p.Inv.Count(IFirewood)
	if msg := w.UseObject(p, o); !strings.Contains(msg, "firewood") || p.Inv.Count(IFirewood) <= before {
		t.Fatalf("gathering: %q", msg)
	}
	// the village goes out for the rest
	start := len(w.windfallLeft())
	gathering := map[string]bool{}
	for w.Hour() < 18 {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && (a.NPC.Act.Label == "gathering windfall" || a.NPC.Act.Label == "gathering sticks") {
				gathering[a.Name] = true
			}
		}
	}
	if len(gathering) == 0 || len(w.windfallLeft()) >= start {
		t.Fatalf("nobody gathered windfall (%v), %d of %d left", gathering, len(w.windfallLeft()), start)
	}
	// and in a few days it's gone
	for i := 0; i < windfallDays; i++ {
		w.Clock += 1440
		w.spawnForage()
	}
	if n := len(w.windfallLeft()); n != 0 {
		t.Fatalf("%d branches still lying there days later", n)
	}
}

// No gales but in autumn; no windfall without one.
func TestNoGaleOutOfSeason(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, 1)
	w.SetWeather(WStorm)
	w.Weather.Forced = true
	w.Weather.Rain, w.Weather.Wind = 1, 1
	if w.gale() {
		t.Fatal("a summer storm called a gale")
	}
	atSeason(w, 2)
	w.SetWeather(WClear)
	w.Weather.Rain, w.Weather.Wind = 0, 0.3
	runMinutes(w, 1440)
	if len(w.windfallLeft()) != 0 {
		t.Fatal("windfall without a gale")
	}
}
