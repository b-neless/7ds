package game

import (
	"strings"
	"testing"
)

// LIFE §18: villagers get thirsty, grimy and cold, and see to it
// themselves; it's kept through a save.
func TestVillagersThirstGrimeAndCold(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var a *Actor
	for _, b := range w.Actors {
		if b.NPC != nil && b.Kind == KNPC && !isChild(b) && b.NPC.Role != RoleInnkeeper && b.NPC.Role != RoleWarden && b.NPC.Home != nil && b.NPC.Home.Map == w.Over {
			a = b
			break
		}
	}
	n := a.NPC
	w.Clock = float64(int(w.Clock/1440))*1440 + 19*60 // an evening
	// thirst: they go for a drink
	n.Thirst, n.Act = 90, nil
	low := 100.0
	for i := 0; i < 120 && low > 5; i++ {
		runMinutes(w, 1)
		if n.Thirst < low {
			low = n.Thirst
		}
	}
	if low > 5 {
		t.Fatalf("%s stayed parched (thirst %.0f, doing %v)", a.Name, n.Thirst, n.Act)
	}
	// grime: a wash of an evening
	n.Grime, n.Act = 90, nil
	low = 100
	for i := 0; i < 150 && low > 5; i++ {
		runMinutes(w, 1)
		if n.Grime < low {
			low = n.Grime
		}
	}
	if low > 5 {
		t.Fatalf("%s never washed (grime %.0f, doing %v)", a.Name, n.Grime, n.Act)
	}
	// cold: a winter night out of doors chills; a fire warms
	for w.Season() != 3 {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 23*60
	ex, ey := 0.0, 0.0
	for _, o := range w.Over.Objects {
		if o.Kind == OWell {
			ex, ey = o.X, o.Y+3*TS
		}
	}
	w.Teleport(a, w.Over, ex, ey)
	n.Chill = 0
	w.bodyTick(a, 120)
	if n.Chill <= 0 {
		t.Fatal("a winter night outside and not cold")
	}
	if act := w.bodyPlan(a, ActIdle); n.Chill > 60 && (act == nil || !strings.Contains(act.Label, "warm") && !strings.Contains(act.Label, "cold")) {
		t.Fatalf("cold and doing nothing about it: %v", act)
	}
	n.Chill = 70
	tav := w.BuildingByKind(BTavern)
	for _, o := range tav.Map.Objects {
		if o.Bld == tav.ID && o.Kind == OHearth {
			o.Lit = true
			w.Teleport(a, tav.Map, o.X, o.Y+TS)
		}
	}
	before := n.Chill
	w.bodyTick(a, 30)
	if n.Chill >= before {
		t.Fatal("a fire doesn't warm them")
	}
	// kept through a save
	n.Thirst, n.Grime, n.Chill = 33, 44, 55
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	b := g.W.ByName[a.Name]
	if b.NPC.Thirst != 33 || b.NPC.Grime != 44 || b.NPC.Chill != 55 {
		t.Fatalf("not kept: %.0f %.0f %.0f", b.NPC.Thirst, b.NPC.Grime, b.NPC.Chill)
	}
}
