package game

import (
	"strings"
	"testing"
)

// placeAtHome sets a furniture kit down somewhere free in a house.
func placeAtHome(t *testing.T, w *World, p *Actor, b *Building, id ItemID) *Object {
	t.Helper()
	p.Inv.Add(id, 1)
	for ty := b.Y + 1; ty < b.Y+b.H-1; ty++ {
		for tx := b.X + 1; tx < b.X+b.W-1; tx++ {
			x, y := tileCenter(tx, ty)
			w.Teleport(p, b.Map, x, y)
			for _, d := range []int{DirUp, DirLeft, DirRight} {
				p.Dir = d
				before := len(b.Map.Objects)
				w.PlaceKit(p, id)
				if p.Inv.Count(id) == 0 {
					return b.Map.Objects[before]
				}
			}
		}
	}
	t.Fatalf("nowhere to put the %s", Items[id].Name)
	return nil
}

func TestPreservesAndBrewing(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	crock := placeAtHome(t, w, p, cottage, ICrockKit)
	barrel := placeAtHome(t, w, p, cottage, IBrewBarrelKit)
	if crock.Kind != OCrock || barrel.Kind != OBrewBarrel {
		t.Fatal("the kits built the wrong things")
	}
	p.Inv.Take(IApple, p.Inv.Count(IApple))
	if msg := w.UseVessel(p, crock); !strings.Contains(msg, "wants") {
		t.Fatalf("filled an empty crock from nothing: %q", msg)
	}
	p.Inv.Add(IStrawberry, 3)
	if lbl := w.objectAction(p, crock); !strings.HasPrefix(lbl, "Make strawberry jam") {
		t.Fatalf("crock offers %q", lbl)
	}
	w.UseVessel(p, crock)
	if crock.Stage != 2 || p.Inv.Count(IStrawberry) != 0 {
		t.Fatal("the crock didn't take the strawberries")
	}
	if msg := w.PackUp(p, crock); !strings.Contains(msg, "finish") {
		t.Fatal("packed up a crock mid-batch")
	}
	p.Inv.Add(IHoney, 2)
	w.UseVessel(p, barrel)
	if barrel.Stage != 3 {
		t.Fatal("the barrel didn't start the mead")
	}
	// it all keeps through a save
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w, p = g.W, g.W.Player
	cottage = w.buildingNamed("Vacant Cottage")
	crock, barrel = nil, nil
	for _, o := range cottage.Map.Objects {
		switch o.Kind {
		case OCrock:
			crock = o
		case OBrewBarrel:
			barrel = o
		}
	}
	if crock == nil || barrel == nil || crock.Stage != 2 || barrel.Items[IMead] != 3 {
		t.Fatal("the crock and barrel weren't saved with their contents")
	}
	for i := 0; i < 3; i++ {
		w.vesselsDay()
	}
	w.UseVessel(p, crock)
	w.UseVessel(p, barrel)
	if p.Inv.Count(IStrawberryJam) != 2 || p.Inv.Count(IMead) != 3 {
		t.Fatalf("jam %d, mead %d", p.Inv.Count(IStrawberryJam), p.Inv.Count(IMead))
	}
	// mead is stronger than ale
	drink := p.P.Drink
	g.UseItem(IMead)
	if p.P.Drink-drink <= 1.5 {
		t.Fatal("mead's no stronger than ale")
	}
}
