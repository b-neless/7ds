package game

import (
	"math"
	"testing"
)

// Carrion birds gather over a carcass (WORLD §68): a crow that finds one
// circles over it a while, then comes down to it.
func TestCarrionBirdsGather(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	outdoorsAt(t, w, nearTrees(w, 4))
	w.Step(tick)
	m := w.Over
	p := w.Player
	var crow *LiveBird
	for _, b := range w.Birdfolk {
		if k := Birds[b.Sp].Key; k == "crow" || k == "raven" || k == "magpie" {
			crow = b
			break
		}
	}
	if crow == nil {
		t.Skip("no crows")
	}
	cx, cy := p.X+3*TS, p.Y
	carcass := w.placeCarcass(m, cx, cy, WildDeer)
	w.lbFoodsC = nil // (what's about to eat is looked over afresh)
	crow.X, crow.Y, crow.H = cx+8*TS, cy, m.GroundY(cx+8*TS, cy)+40
	crow.State, crow.Food, crow.Wait, crow.Leaving, crow.Roost = lbPerch, nil, 0, false, false
	circled, down := false, false
	for i := 0; i < 60*60*3 && !down; i++ {
		w.liveBirdUpdate(crow, 1.0/60)
		if crow.State == lbSoar && crow.Food != nil && crow.Food.Obj == carcass && math.Hypot(crow.CX-cx, crow.CY-cy) < 4 && crow.H > m.GroundY(crow.X, crow.Y)+30 {
			circled = true
		}
		if circled && crow.State == lbGround && math.Hypot(crow.X-cx, crow.Y-cy) < 2*TS {
			down = true
		}
	}
	if !circled || !down {
		t.Fatalf("a crow and a carcass: circled over it %v, came down to it %v (state %d, %.0f tiles off)", circled, down, crow.State, math.Hypot(crow.X-cx, crow.Y-cy)/TS)
	}
}
