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
	washing := func(w *World, home *Building) int {
		n := 0
		for _, m := range w.MapList {
			for _, o := range m.Objects {
				if (o.Kind == OWashstand || o.Kind == OBathtub) && home != nil && w.BuildingAt(m, o.X, o.Y) == home {
					n++
				}
			}
		}
		return n
	}
	had := washing(w, cottage) // it may come with a washstand already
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
	// yours, in your cottage, kept (other homes have their own washstands)
	if n := washing(g.W, g.W.buildingNamed(cottage.Name)); n != had+2 {
		t.Fatalf("%d washing things in your cottage after loading, not %d", n, had+2)
	}
}
