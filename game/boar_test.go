package game

import "testing"

func TestBoarsCharge(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	for _, a := range w.Actors {
		if a.Wild != nil {
			a.Removed = true
		}
	}
	x, y := tileCenter(44, 64)
	w.Teleport(p, w.Over, x, y)
	p.Iframe, p.Cb.Dodge = 0, 0
	boar := w.SpawnWild(w.Over, x+70, y, WildBoar)
	hp := p.HP
	for i := 0; i < 120 && p.HP == hp; i++ {
		p.Iframe = 0
		w.updateWildlife(tick)
	}
	if p.HP >= hp {
		t.Fatal("a boar close by never charged")
	}
	if boar.Wild.fleeT <= 0 || boar.Wild.cool <= 0 {
		t.Fatal("after goring it should back off for a breather")
	}
	// out of range, it leaves you be
	far := w.SpawnWild(w.Over, x+300, y, WildBoar)
	w.updateWildlife(tick)
	if far.Wild.chargeT > 0 {
		t.Fatal("a boar charged from across the field")
	}
	// badly hurt, it breaks away instead
	hurt := w.SpawnWild(w.Over, x-60, y, WildBoar)
	hurt.HP = hurt.MaxHP * 0.2
	w.updateWildlife(tick)
	if hurt.Wild.chargeT > 0 || hurt.Wild.fleeT <= 0 {
		t.Fatal("a badly hurt boar should run, not charge")
	}
	// bring one down: meat and a tusk
	meat, tusk := p.Inv.Count(IBoarMeat), p.Inv.Count(ITusk)
	w.killWild(p, boar)
	if p.Inv.Count(IBoarMeat) != meat+2 || p.Inv.Count(ITusk) != tusk+1 {
		t.Fatal("the boar didn't give meat and a tusk")
	}
	found := false
	for _, r := range Recipes {
		found = found || r.Out == IRoastBoar && r.In[IBoarMeat] == 1
	}
	if !found {
		t.Fatal("nothing to cook boar meat into")
	}
	// boars live in the deep woods, away from the village
	n := 0
	w.wildlifeDay(true)
	for _, a := range w.Actors {
		if a.Wild != nil && !a.Removed && a.Wild.Kind == WildBoar {
			n++
		}
	}
	if n == 0 {
		t.Fatal("no boars in the valley")
	}
}
