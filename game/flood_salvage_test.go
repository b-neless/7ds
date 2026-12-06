package game

import (
	"strings"
	"testing"
)

// After a flood: driftwood along the banks and what lay on the meadow
// stranded downstream; villagers with a use for it salvage it, an honest
// one bringing back what was plainly yours.
func TestSalvageAfterTheFlood(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if len(w.plain) == 0 || len(w.paddleBanks()) == 0 {
		t.Skip("no flood plain")
	}
	// your spade left lying on the meadow
	i := int(w.plain[len(w.plain)/2])
	x, y := tileCenter(i%w.Over.W, i/w.Over.W)
	p.Map, p.X, p.Y = w.Over, x, y-6
	p.Inv.Add(IAxe, 1)
	axes := p.Inv.Count(IAxe)
	w.DropItem(p, IAxe)
	var dropped *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OItem && ItemID(o.Var) == IAxe {
			dropped = o
		}
	}
	ox, oy := dropped.X, dropped.Y
	w.strandFlotsam()
	left := w.flotsamLeft()
	drift, mine := 0, (*Object)(nil)
	for _, o := range left {
		if ItemID(o.Var) == IWood {
			drift += o.Stage
		}
		if ItemID(o.Var) == IAxe {
			mine = o
		}
	}
	if drift == 0 {
		t.Fatal("no driftwood")
	}
	if mine == nil || mine.X == ox && mine.Y == oy {
		t.Fatal("your axe wasn't carried off the meadow")
	}
	told := false
	for _, n := range w.Notices {
		told = told || strings.Contains(n, "driftwood")
	}
	if !told {
		t.Fatal("nobody said")
	}
	// an honest villager salvages your axe and brings it back
	var honest *Actor
	for _, a := range w.Actors {
		if w.salvager(a) {
			honest = a
			break
		}
	}
	if honest == nil {
		t.Skip("nobody to salvage")
	}
	honest.NPC.Tr.Generous = 0.9
	w.salvage(honest, mine)
	if p.Inv.Count(IAxe) != axes {
		t.Fatal("an honest finder kept your axe")
	}
	// over the next days the banks are cleared by those who've a use for it
	honest.Map = w.Over
	for k := 0; k < 3*60 && len(w.flotsamLeft()) > 0; k++ {
		for _, a := range w.Actors {
			if w.salvager(a) && !a.Sleeping && (a.NPC.Act == nil || a.NPC.Act.Label != "salvaging after the flood") && a.Map == w.Over {
				if act := w.planSalvage(a); act != nil {
					w.SetActivity(a, act)
				}
			}
		}
		runMinutes(w, 1)
	}
	if n := len(w.flotsamLeft()); n >= len(left) {
		t.Fatalf("nothing salvaged in three hours (%d of %d left)", n, len(left))
	}
}
