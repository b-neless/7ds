package game

import "testing"

// A washstand at home cleans you up; a bathtub gives you a full hot bath;
// both stay through a save.
func TestWashingAtHome(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	stand := placeAtHome(t, w, p, cottage, IWashstandKit)
	tub := placeAtHome(t, w, p, cottage, IBathtubKit)
	if stand.Kind != OWashstand || tub.Kind != OBathtub {
		t.Fatal("the kits built the wrong things")
	}
	pd := p.P
	pd.Needs.Hygiene, pd.Blood = 20, 0.8
	w.UseObject(p, stand)
	if pd.Needs.Hygiene <= 20 || pd.bloodied() {
		t.Fatalf("still grubby after the basin: hygiene %.0f, blood %.2f", pd.Needs.Hygiene, pd.Blood)
	}
	if w.UseObject(p, tub) != "homebath" {
		t.Fatal("the tub doesn't run a bath")
	}
	pd.Needs.Hygiene = 30
	g.HomeBath()
	if g.skipTo == 0 {
		t.Fatal("no time passes in the bath")
	}
	w.Clock = g.skipTo
	g.skipTo = 0
	g.skipDone()
	if pd.Needs.Hygiene != 100 || pd.Blood != 0 {
		t.Fatal("the bath didn't clean you")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, o := range g.W.Over.Objects {
		if o.Kind == OWashstand || o.Kind == OBathtub {
			n++
		}
	}
	for _, m := range g.W.MapList {
		if m == g.W.Over {
			continue
		}
		for _, o := range m.Objects {
			if o.Kind == OWashstand || o.Kind == OBathtub {
				n++
			}
		}
	}
	if n != 2 {
		t.Fatalf("%d washing things after loading", n)
	}
}
