package game

import "testing"

// Every furniture and work spot can be walked to from the way into its map
// (the store's counter used to be walled off by a crate, a barrel and a bed,
// so Oswin never got behind it).
func TestEverySpotReachable(t *testing.T) {
	w := newTestWorld(t)
	for _, m := range w.Maps {
		sx, sy := -1, -1
		if m == w.Over {
			sx, sy = w.Player.TileXY()
		} else {
			for _, o := range w.Maps {
				for _, p := range o.Portals {
					if p.To == m {
						sx, sy = p.ToX, p.ToY
					}
				}
			}
		}
		if sx < 0 {
			continue // a map with no way in from another
		}
		for _, o := range m.Objects {
			if o.Hidden {
				continue
			}
			for i := range o.Spots {
				x, y := o.SpotPos(i)
				if w.FindPath(nil, m, sx, sy, int(x)/TS, int(y)/TS, nil) == nil {
					t.Errorf("%s: %s %q at %d,%d: spot %d (%d,%d) can't be reached", m.Name, objNames[o.Kind], o.Name, o.TX, o.TY, i, int(x)/TS, int(y)/TS)
				}
			}
		}
	}
}

// Villagers don't spin on a plan that fails at once: someone at the pantry
// means a short wait for a turn, and a spot is freed when its user moves on.
func TestNoInstantFailLoops(t *testing.T) {
	w := newTestWorld(t)
	stuck := map[string]int{}
	total := 0
	for i := 0; i < 2*1440; i++ {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if n := a.NPC; n != nil && n.failLabel != "" && w.Clock-n.failSince >= 5 {
				stuck[a.Name+": "+n.failLabel]++
				total++
			}
		}
	}
	if total > 40 {
		t.Fatalf("%d villager-minutes failing the same plan over and over: %v", total, stuck)
	}
}

// A villager sent somewhere inside a building always gets a spot that can
// be walked to from the door.
func TestInsidePointsReachable(t *testing.T) {
	w := newTestWorld(t)
	for _, b := range w.Buildings {
		if len(b.Doors) == 0 || b.Map != w.Over {
			continue
		}
		ox, oy := b.Outside()
		for i := 0; i < 30; i++ {
			x, y := w.insidePoint(b)
			if w.FindPath(nil, b.Map, ox, oy, int(x)/TS, int(y)/TS, nil) == nil {
				t.Fatalf("%s: inside point %d,%d can't be reached from the door", b.Name, int(x)/TS, int(y)/TS)
			}
		}
	}
}

// Standing on the tile you're heading for is an (empty) path, not a dead
// end: Tam used to stand beside his bed all night unable to get into it.
func TestPathWhenAlreadyThere(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	tx, ty := w.Player.TileXY()
	if p := w.FindPath(nil, m, tx, ty, tx, ty, nil); p == nil || len(p) != 0 {
		t.Fatalf("path to where you stand: %v", p)
	}
	// beside a bed, heading for it
	for _, o := range m.Objects {
		if o.Kind != OBed || len(o.Spots) == 0 {
			continue
		}
		x, y := o.SpotPos(0)
		bx, by := int(x)/TS, int(y)/TS
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, 1}} {
			if m.Walkable(bx+d[0], by+d[1]) {
				if w.FindPath(nil, m, bx+d[0], by+d[1], bx, by, nil) == nil {
					t.Fatalf("no way into the bed at %d,%d from beside it", o.TX, o.TY)
				}
				return
			}
		}
	}
}

// A crate in the way of a shop's counter (an old save's layout, or one you
// carried there) is shifted aside so the shopkeeper can get round.
func TestShopFloorsKeptClear(t *testing.T) {
	w := newTestWorld(t)
	store := w.BuildingByKind(BStore)
	var crate *Object
	for _, o := range store.Map.Objects {
		if o.Kind == OCrate && o.Bld == store.ID {
			crate = o
		}
	}
	if crate == nil {
		t.Fatal("no crate in the store")
	}
	// put it back where it used to be, walling off the counter
	w.moveObj(crate, store.X+1, store.Y+5)
	if w.shopReachable(store) {
		t.Skip("that spot no longer blocks anything")
	}
	w.clearShopFloors()
	if !w.shopReachable(store) {
		t.Fatal("the counter is still walled off")
	}
	if crate.Bld != store.ID || crate.Hidden {
		t.Fatal("the crate left the shop")
	}
}
