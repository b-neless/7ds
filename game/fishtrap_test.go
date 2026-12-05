package game

import (
	"strings"
	"testing"
)

// bankBy: a walkable bank tile with shallow water to its right.
func bankBy(w *World) (int, int, bool) {
	m := w.Over
	for _, i := range w.shallows {
		tx, ty := int(i)%m.W, int(i)/m.W
		if m.Walkable(tx-1, ty) && m.BldAt(tx-1, ty) < 0 && w.objAtTile(m, tx, ty) == nil && !m.At(tx-1, ty).IsWater() {
			return tx - 1, ty, true
		}
	}
	return 0, 0, false
}

// Sink a trap in the shallows; overnight it takes an eel or a fish;
// empty it and it's set again; it keeps through a save; ice locks it.
func TestFishTrap(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	bx, by, ok := bankBy(w)
	if !ok {
		t.Skip("no bank")
	}
	x, y := tileCenter(bx, by)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirRight
	p.Inv.Add(IFishTrap, 1)
	if msg := w.SetFishTrap(p); !strings.Contains(msg, "morning") {
		t.Fatalf("couldn't set the trap: %q", msg)
	}
	var trap *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OFishTrap {
			trap = o
		}
	}
	if trap == nil || p.Inv.Count(IFishTrap) != 0 {
		t.Fatal("no trap in the water")
	}
	for i := 0; i < 20 && trap.Stage == 0; i++ {
		w.trapsDay()
	}
	if trap.Stage == 0 {
		t.Fatal("twenty nights and nothing in the trap")
	}
	caught := ItemID(trap.Stage)
	if caught != IEel && caught != IFish && caught != IPerch {
		t.Fatalf("caught %d", caught)
	}
	// saved full
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	trap = nil
	for _, o := range w.Over.Objects {
		if o.Kind == OFishTrap {
			trap = o
		}
	}
	if trap == nil || ItemID(trap.Stage) != caught || trap.Owner != p {
		t.Fatal("the trap and its catch weren't saved")
	}
	n := p.Inv.Count(caught)
	w.UseObject(p, trap)
	if p.Inv.Count(caught) != n+1 || trap.Stage != 0 {
		t.Fatal("emptying the trap went wrong")
	}
	// winter: frozen in
	w.SetTile(w.Over, trap.TX, trap.TY, TIce)
	w.trapsDay()
	if trap.Stage != 0 {
		t.Fatal("a fish swam into a frozen trap")
	}
	if msg := w.UseObject(p, trap); !strings.Contains(msg, "ice") || p.Inv.Count(IFishTrap) != 1 {
		t.Fatalf("breaking it out: %q", msg)
	}
}
