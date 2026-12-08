package game

import (
	"strings"
	"testing"
)

// A toddler gets into things (BIRTH §102): on their feet by the pantry,
// reaching pulls something out; with a grown-up of the house by, it's
// taken off them and put back (and they remember it); alone, it stays on
// the floor. The first time is kept.
func TestAToddlerGetsIntoThings(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 2)
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	p.Sleeping = false
	w.tryCap(p, CapWalk, 1)
	w.tryCap(p, CapHold, 1)
	if !w.can(p, CapWalk) {
		t.Skip("can't walk yet")
	}
	box := &Object{Kind: OPantry, Items: map[ItemID]int{IBread: 2}}
	box.X, box.Y = p.X+TS, p.Y
	box.Map = p.Map
	p.Map.Objects = append(p.Map.Objects, box)
	// nobody by: it ends up on the floor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == p.Map && dist(a.X, a.Y, p.X, p.Y) <= 6*TS {
			w.Teleport(a, w.Over, 5*TS, 5*TS)
		}
	}
	msg := w.babyReach(p)
	if !strings.Contains(msg, "pull") || box.Items[IBread] != 1 {
		t.Fatalf("reaching by the pantry: %q (%d left)", msg, box.Items[IBread])
	}
	floor := false
	for _, o := range p.Map.Objects {
		floor = floor || o.Kind == OItem && ItemID(o.Var) == IBread && o.Stage > 0 && dist(o.X, o.Y, p.X, p.Y) < 2*TS
	}
	if !floor {
		t.Fatal("what came out isn't on the floor")
	}
	mem := false
	for _, m := range w.devOf(p).Memories {
		mem = mem || strings.Contains(m.Text, "got into the pantry")
	}
	if !mem {
		t.Fatal("the first time wasn't kept")
	}
	// a parent by: taken off you, put back
	par := w.actorByID(p.P.Parents[0])
	w.Teleport(par, p.Map, p.X-TS, p.Y)
	par.Sleeping = false
	msg = w.babyReach(p)
	if !strings.Contains(msg, "takes it off you") || box.Items[IBread] != 1 {
		t.Fatalf("with a parent by: %q (%d left)", msg, box.Items[IBread])
	}
}
