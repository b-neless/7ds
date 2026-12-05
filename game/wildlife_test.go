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
	if d1 := dist(p.X, p.Y, rabbit.X, rabbit.Y); d1 < d0+40 {
		t.Fatalf("the rabbit should run (%.0f -> %.0f)", d0, d1)
	}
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
	// the valley recovers a little each day
	before := 0
	for _, a := range w.Actors {
		if a.Wild != nil && !a.Removed {
			before++
		}
	}
	w.wildlifeDay(false)
	after := 0
	for _, a := range w.Actors {
		if a.Wild != nil && !a.Removed {
			after++
		}
	}
	if after <= before {
		t.Fatal("no new wildlife after a day")
	}
}
