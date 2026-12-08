package game

import "testing"

// Feeding land animals (FIXES §76): an apple put down near a deer, at its
// feeding hours, with nobody near: it comes and eats it, a mouthful at a
// time, and grows used to whoever put it down; what it doesn't eat it
// leaves; nothing comes to food nobody of its kind lives near.
func TestFeedingWildDeer(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	inMap, inX, inY := p.Map, p.X, p.Y
	outdoorsAt(t, w, nearTrees(w, 2))
	m := w.Over
	tx, ty := p.TileXY()
	if inMap == w.Over {
		t.Skip("nowhere indoors")
	}
	for _, a := range w.Actors {
		if a.Mon != nil && (a.Kind == KWolf || a.Kind == KAlpha) {
			a.Removed = true
		}
	}
	var deer *Actor
	for dy := -60; dy <= 60 && deer == nil; dy += 3 {
		for dx := -80; dx <= 80 && deer == nil; dx += 3 {
			x, y := tx+dx, ty+dy
			clear := x > 6 && y > 6 && x < m.W-10 && y < m.H-6
			for k := -4; k <= 4 && clear; k++ {
				clear = m.In(x+k, y) && m.Walkable(x+k, y) && !m.At(x+k, y).IsWater() && m.BldAt(x+k, y) < 0 && w.objAtTile(m, x+k, y) == nil
			}
			if !clear {
				continue
			}
			cx, cy := tileCenter(x, y)
			busy := false
			for _, a := range w.Actors {
				if a.NPC != nil && !a.Removed && a.Map == m && dist(a.X, a.Y, cx, cy) < 16*TS {
					busy = true
				}
			}
			if busy {
				continue
			}
			// one of the valley's own deer, met here
			for _, a := range w.Actors {
				if deer == nil && a.Wild != nil && a.Wild.Kind == WildDeer && a.Wild.Rec != 0 && !a.Removed && w.wildRec(a) != nil {
					deer = a
				}
			}
			if deer != nil {
				w.Teleport(deer, m, cx, cy)
				deer.Wild.HomeX, deer.Wild.HomeY = cx, cy
				deer.Wild.fleeT, deer.Wild.Mood, deer.Wild.Watch = 0, wsRelaxed, nil
			}
		}
	}
	if deer == nil {
		t.Skip("no deer of the place out of the way of people")
	}
	w.Teleport(p, inMap, inX, inY)
	day := float64(int(w.Clock/1440)) * 1440
	w.Clock = day + 19.5*60                              // dusk: feeding
	worm := w.putDown(m, deer.X-4*TS, deer.Y, IStone, 1) // (not food)
	worm.Owner = p
	apple := w.putDown(m, deer.X+4*TS, deer.Y, IApple, 2)
	apple.Owner = p
	if w.wildFamOf(deer, p) != 0 {
		t.Fatal("used to you before it's ever been fed")
	}
	for i := 0; i < 60*150 && w.Obj(apple.ID) != nil; i++ {
		w.Tick++
		w.updateWildlife(1.0 / 60)
	}
	if w.Obj(apple.ID) != nil {
		t.Fatalf("the apple's still there (%d left); the deer's %.0f tiles off it", apple.Stage, dist(deer.X, deer.Y, apple.X, apple.Y)/TS)
	}
	if w.wildFamOf(deer, p) <= 0 {
		t.Fatal("fed, and no more used to who fed it")
	}
	if w.Obj(worm.ID) == nil || worm.Stage != 1 {
		t.Fatalf("a stone eaten (still there %v, %d of it)", w.Obj(worm.ID) != nil, worm.Stage)
	}
}
