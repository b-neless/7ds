package game

import "testing"

func TestWildlifeAndHunting(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	var rabbit, deer *Actor
	n := [NumWildKinds]int{}
	for _, a := range w.Actors {
		if a.Wild == nil {
			continue
		}
		n[a.Wild.Kind]++
		if a.Wild.Kind == WildRabbit && rabbit == nil {
			rabbit = a
		}
		if a.Wild.Kind == WildDeer && deer == nil {
			deer = a
		}
		if d := dist(a.X/TS, a.Y/TS, 60, 45.5); d < 13 {
			t.Fatalf("a %s grazing in the village square", a.Name)
		}
	}
	if n[WildRabbit] < 4 || n[WildDeer] < 2 || rabbit == nil || deer == nil {
		t.Fatalf("the valley should hold rabbits and deer: %v", n)
	}
	if wildFrame(rabbit) == nil || wildFrame(deer).W < 18 {
		t.Fatal("wildlife art missing")
	}
	// it bolts when you come close
	w.Teleport(p, rabbit.Map, rabbit.X+30, rabbit.Y)
	d0 := dist(p.X, p.Y, rabbit.X, rabbit.Y)
	for i := 0; i < 60; i++ {
		w.updateWildlife(tick)
	}
	if d1 := dist(p.X, p.Y, rabbit.X, rabbit.Y); d1 < d0+40 && !rabbit.Wild.Under {
		t.Fatalf("the rabbit should run, or go to ground (%.0f -> %.0f)", d0, d1)
	}
	rabbit.Wild.Under = false // (up again, for the hunting below)
	// hunting
	w.Damage(p, rabbit, 50, 1, 0, 0, false)
	if !rabbit.Removed || p.Inv.Count(IRabbitMeat) != 1 || p.P.Caught[IRabbitMeat] != 1 {
		t.Fatal("a downed rabbit should give its meat")
	}
	for deer.HP > 0 && !deer.Removed {
		deer.Iframe = 0
		w.Damage(p, deer, 15, 1, 0, 0, false)
	}
	if p.Inv.Count(IVenison) != 2 || p.Inv.Count(IDeerHide) != 1 {
		t.Fatal("a deer gives venison and a hide")
	}
	// each was a real animal, and it's dead: nothing puts it back
	for _, a := range []*Actor{rabbit, deer} {
		an := w.Eco.Animal(a.Wild.Rec)
		if an == nil || an.alive() || an.Cause != "hunted" {
			t.Fatalf("the %s's record wasn't killed: %+v", a.Name, an)
		}
	}
	w.ecoSync()
	for _, a := range w.Actors {
		if a.Wild != nil && !a.Removed && (a.Wild.Rec == rabbit.Wild.Rec || a.Wild.Rec == deer.Wild.Rec) {
			t.Fatal("a dead animal is back on the map")
		}
	}
	if n := w.beastNote("rabbit"); n == nil || n.Hunted != 1 {
		t.Fatalf("the bestiary didn't note the rabbit: %+v", n)
	}
}
