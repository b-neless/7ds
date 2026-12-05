package game

import (
	"strings"
	"testing"
)

// A bench seats two; a writing desk at home is where you write letters; a
// crate holds things; a basket brings home a little more from the wild.
func TestHouseholdThings(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	bench := placeAtHome(t, w, p, cottage, IBenchKit)
	n := 0
	for _, s := range bench.Spots {
		if s.Kind == SpSit {
			n++
		}
	}
	if bench.Kind != OBench || n != 2 {
		t.Fatalf("a bench with %d seats", n)
	}
	desk := placeAtHome(t, w, p, cottage, IDeskKit)
	if lbl := w.objectAction(p, desk); lbl != "Write a letter" || w.UseObject(p, desk) != "write" {
		t.Fatalf("the desk offers %q", lbl)
	}
	crate := placeAtHome(t, w, p, cottage, ICrateKit)
	if crate.Kind != OCrate || crate.Items == nil || w.UseObject(p, crate) != "container" {
		t.Fatal("the crate isn't storage")
	}
	// the basket
	var finds []*Object
	for d := 0; d < 6; d++ {
		w.wildFindsDay()
	}
	for _, o := range w.Over.Objects {
		if isWildFind(o) && !o.Hidden {
			finds = append(finds, o)
		}
	}
	if len(finds) < 8 {
		t.Skip("too few finds")
	}
	without, with := 0, 0
	p.Inv.Take(IBasket, p.Inv.Count(IBasket))
	for _, o := range finds[:4] {
		before := p.Inv.Count(ItemID(o.Var))
		w.PickForage(p, o)
		without += p.Inv.Count(ItemID(o.Var)) - before
	}
	p.Inv.Add(IBasket, 1)
	for _, o := range finds[4:8] {
		before := p.Inv.Count(ItemID(o.Var))
		msg := w.PickForage(p, o)
		with += p.Inv.Count(ItemID(o.Var)) - before
		if !strings.Contains(msg, "gather") {
			t.Fatalf("picking: %q", msg)
		}
	}
	if with < 2*4 || without > 2*4 {
		t.Fatalf("with a basket every find gives two or three, without one or two: %d with, %d without", with, without)
	}
}
