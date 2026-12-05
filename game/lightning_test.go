package game

import "testing"

func visibleTrees(w *World) int {
	n := 0
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden {
			n++
		}
	}
	return n
}

// A strike fells a tree in view (not on top of you), sets its foot alight
// and startles the neighbours; storms bring strikes on their own.
func TestLightningStrikes(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	x, y := tileCenter(40, 40)
	w.Teleport(p, w.Over, x, y)
	before := visibleTrees(w)
	tree := w.lightningStrike()
	if tree == nil {
		t.Skip("no tree in view")
	}
	if !tree.Hidden || visibleTrees(w) != before-1 {
		t.Fatal("the struck tree is still standing")
	}
	if d := dist(tree.X, tree.Y, p.X, p.Y); d < 5*TS {
		t.Fatal("lightning struck right beside you")
	}
	fire := false
	for _, f := range w.Fires {
		if f.Map == w.Over && iabs(f.TX-tree.TX) <= 1 && iabs(f.TY-tree.TY) <= 1 {
			fire = true
		}
	}
	if !fire && w.Over.At(tree.TX, tree.TY+1) == TGrass {
		t.Fatal("no fire at the foot of a struck tree on grass")
	}
	// a storm, left to itself
	w.SetWeather(WStorm)
	w.Weather.Forced = true
	before = visibleTrees(w)
	runMinutes(w, 6*60)
	if visibleTrees(w) >= before {
		t.Fatal("six hours of storm and not one strike")
	}
	// indoors you see nothing struck
	m := w.ByName["Marta Hollis"]
	w.Teleport(p, m.Map, m.X, m.Y)
	if p.Map.Indoor && w.lightningStrike() != nil {
		t.Fatal("lightning struck while you were upstairs")
	}
}

// A distant flash, then the thunder a few seconds later.
func TestThunderAfterTheFlash(t *testing.T) {
	w := newTestWorld(t)
	var played []float64
	w.Sfx = func(name string, x, y float64, m *Map, vol float32) {
		if name == "thunder" {
			played = append(played, w.Clock)
		}
	}
	w.SetWeather(WStorm)
	w.Weather.Forced = true
	flashAt := -1.0
	for i := 0; i < 60*60*3 && len(played) == 0; i++ {
		before := w.thunderIn
		w.Step(tick)
		if before <= 0 && w.thunderIn > 0 && flashAt < 0 {
			flashAt = w.Clock // the flash: thunder pending
		}
	}
	if flashAt < 0 || len(played) == 0 {
		t.Fatal("no flash and thunder in three minutes of storm")
	}
	if played[0] <= flashAt {
		t.Fatal("the thunder came with the flash, not after it")
	}
}
