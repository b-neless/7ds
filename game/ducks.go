package game

import "math"

// Ducks on the Wend. From spring to autumn a few mallards paddle about
// the river in twos and threes, dabbling tail-up for weed. Come too close
// and they're off, wings clattering. In winter they've gone south, and
// they're back with the thaw. Pure life and colour: nobody hunts them.

const duckCap = 7

// waterTile: open water a duck can sit on.
func duckWater(m *Map, x, y float64) bool {
	t := m.At(int(x)/TS, int(y)/TS)
	return t == TWater || t == TDeep
}

// ducksDay: top the river up with ducks, or see them off for the winter.
func (w *World) ducksDay() {
	m := w.Over
	if m == nil {
		return
	}
	var ducks []*Actor
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == WildDuck && !a.Removed {
			ducks = append(ducks, a)
		}
	}
	if w.Season() == 3 {
		for _, d := range ducks {
			d.Removed = true // gone south
		}
		return
	}
	if len(ducks) >= duckCap || len(w.shallows)+len(w.deeps) == 0 {
		return
	}
	// the valley's own mallards, each on the water of its part of the valley
	r := w.amb()
	all := append(append([]int32{}, w.shallows...), w.deeps...)
	for tries := 0; tries < 40 && len(ducks) < duckCap; tries++ {
		i := all[r.Intn(len(all))]
		cx, cy := tileCenter(int(i)%m.W, int(i)/m.W)
		if !duckWater(m, cx, cy) {
			continue
		}
		if p := w.Player; p != nil && p.Map == m && dist(p.X, p.Y, cx, cy) < 8*TS {
			continue // not right in front of you
		}
		rg := w.ecoRegionAt(m, cx, cy)
		n := 2 + r.Intn(2)
		for k := 0; k < n && len(ducks) < duckCap; k++ {
			x, y := cx+r.FRange(-20, 20), cy+r.FRange(-12, 12)
			if !duckWater(m, x, y) {
				continue
			}
			an := w.unshownRec("duck", rg)
			if an == nil {
				break // no more ducks on this stretch
			}
			d := w.SpawnWild(m, x, y, WildDuck)
			d.Wild.Rec, d.Wild.recRegion = an.ID, rg
			ducks = append(ducks, d)
		}
	}
}

// updateDuck: paddle about, dabble, and take off when disturbed.
func (w *World) updateDuck(a *Actor, dt float64) {
	wl := a.Wild
	m := a.Map
	r := w.amb()
	if !duckWater(m, a.X, a.Y) {
		a.Removed = true // the river froze under it, or it was set down wrong
		return
	}
	// startled: off they go
	if th := w.threatTo(a, wildSpeciesList[WildDuck].Flee); th != nil {
		w.EmitAmb(m, PBird, a.X, a.Y-6, 4, 2, 0)
		w.EmitAmb(m, PSplash, a.X, a.Y, 1, 4, 0xc0d8f0)
		if p := w.Player; p != nil && p.Map == m && dist(p.X, p.Y, a.X, a.Y) < 10*TS {
			w.Sound("bird", a)
		}
		a.Removed = true
		return
	}
	if wl.think <= 0 {
		wl.think = 2 + r.Float()*4
		wl.graze = r.Chance(0.35) // tail up, head down
		if !wl.graze {
			for k := 0; k < 6; k++ {
				tx, ty := a.X+r.FRange(-2.5, 2.5)*TS, a.Y+r.FRange(-1.5, 1.5)*TS
				if duckWater(m, tx, ty) {
					wl.tx, wl.ty = tx, ty
					break
				}
			}
		}
	}
	if wl.graze {
		if a.Dir != DirRight {
			a.Dir = DirLeft // dabbling is drawn side on
		}
		return
	}
	dx, dy := wl.tx-a.X, wl.ty-a.Y
	d := math.Hypot(dx, dy)
	if d < 2 || wl.tx == 0 {
		return
	}
	step := math.Min(d, wildSpeciesList[WildDuck].Walk*dt)
	nx, ny := a.X+dx/d*step, a.Y+dy/d*step
	if !duckWater(m, nx, ny) {
		wl.think = 0
		return
	}
	a.X, a.Y = nx, ny
	a.Moving = true
	a.Dir = dirFromVec(dx, dy)
}
