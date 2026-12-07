package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Ducks on the Wend. The valley's mallards, every one the country counts
// in it (FIXES §62, §70), each on the water of its own part of the valley:
// paddling about in twos and threes, dabbling tail-up for weed. They watch
// anyone coming (anyone: the villagers too), paddle off from them, and
// if they're pressed, up they go with a clatter, fly to another stretch of
// water and come down on it again. When the water freezes they're forced
// off (the country moves them on), and they're back with the thaw. Pure
// life and colour: nobody hunts them.

// waterTile: open water a duck can sit on.
func duckWater(m *Map, x, y float64) bool {
	t := m.At(int(x)/TS, int(y)/TS)
	return t == TWater || t == TDeep
}

// ducksDay: the valley's mallards on its water, as the country counts them.
func (w *World) ducksDay() {
	m := w.Over
	ec := w.Eco
	if m == nil || ec == nil {
		return
	}
	di := spIdx("duck")
	shown := map[int32]bool{}
	for _, a := range w.Actors {
		if a.Wild == nil || a.Wild.Kind != WildDuck || a.Removed || a.Wild.Kept != 0 || a.Wild.Led {
			continue
		}
		an := ec.Animal(a.Wild.Rec)
		if an == nil || !an.alive() || !ec.Regions[an.Region].Valley || ec.Regions[an.Region].Frozen {
			w.duckLeaves(a) // dead, or gone on: off it flies
			continue
		}
		shown[an.ID] = true
	}
	p := w.Player
	for _, an := range ec.Animals {
		if !an.alive() || int(an.Sp) != di || shown[an.ID] || ec.youngAtHome(an) || an.Due != 0 && Species[di].Eggs {
			continue
		}
		rg := ec.Regions[an.Region]
		if !rg.Valley || rg.Frozen || int(an.Region) >= 9 {
			continue
		}
		x, y, ok := w.duckWaterFor(int(an.Region), an.ID)
		if !ok {
			continue
		}
		d := w.SpawnWild(m, x, y, WildDuck)
		d.Wild.Rec, d.Wild.recRegion = an.ID, int(an.Region)
		if p != nil && p.Map == m && math.Abs(p.X-x) < 14*TS && math.Abs(p.Y-y) < 10*TS {
			// it flies in from out of sight rather than appearing
			ox, oy := x+(hash01(fmt.Sprint("duckin", an.ID))-0.5)*30*TS, y-14*TS
			d.X, d.Y = ox, oy
			w.duckFlyTo(d, x, y)
		}
	}
}

// duckWaterFor: a duck's spot on the water of its part of the valley (or
// the nearest that has water).
func (w *World) duckWaterFor(ri int, id int32) (float64, float64, bool) {
	m := w.Over
	for k := 0; k < 9; k++ {
		wet := w.regionWater((ri + k) % 9)
		if len(wet) == 0 {
			continue
		}
		for t := 0; t < 12; t++ {
			c := wet[int(hash01(fmt.Sprint("duckspot", id, t))*float64(len(wet)))%len(wet)]
			x, y := tileCenter(c[0], c[1])
			if duckWater(m, x, y) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// duckLeaves: a duck gone on (or dead): out of sight it's simply gone; in
// sight it flies away out of the valley.
func (w *World) duckLeaves(a *Actor) {
	p := w.Player
	if p == nil || p.Map != a.Map || math.Abs(p.X-a.X) > 14*TS || math.Abs(p.Y-a.Y) > 10*TS {
		a.Removed = true
		return
	}
	a.Wild.duckGone = true
	w.duckFlyTo(a, a.X+24*TS, a.Y-16*TS)
}

// duckFlyTo: up off the water and away to a spot.
func (w *World) duckFlyTo(a *Actor, x, y float64) {
	wl := a.Wild
	wl.fromX, wl.fromY = a.X, a.Y
	wl.tx, wl.ty = x, y
	wl.flyT = 0
	wl.flyDur = math.Max(1.2, dist(a.X, a.Y, x, y)/170)
	wl.graze = false
	a.Dir = dirFromVec(x-a.X, y-a.Y)
	w.EmitAmb(a.Map, PSplash, a.X, a.Y, 1, 4, 0xc0d8f0)
}

// duckRefuge: another stretch of water, away from whoever put it up.
func (w *World) duckRefuge(a, from *Actor) (float64, float64, bool) {
	m := a.Map
	r := w.amb()
	ri := a.Wild.recRegion
	bx, by, best := 0.0, 0.0, -1.0
	for k := 0; k < 9; k++ {
		wet := w.regionWater((ri + k) % 9)
		for t := 0; t < 30 && len(wet) > 0; t++ {
			c := wet[r.Intn(len(wet))]
			x, y := tileCenter(c[0], c[1])
			if !duckWater(m, x, y) {
				continue
			}
			da, df := dist(x, y, a.X, a.Y), dist(x, y, from.X, from.Y)
			if da < 5*TS || da > 30*TS || df < 9*TS {
				continue
			}
			if s := math.Min(df, 20*TS) - da*0.2; s > best {
				bx, by, best = x, y, s
			}
		}
		if best > 0 {
			return bx, by, true
		}
	}
	return 0, 0, false
}

// updateDuck: paddle about, dabble, keep away from people, take off when
// pressed.
func (w *World) updateDuck(a *Actor, dt float64) {
	wl := a.Wild
	m := a.Map
	r := w.amb()
	if wl.flyDur > 0 {
		// in the air: beating along to the other water, and down on it
		wl.flyT += dt
		t := math.Min(1, wl.flyT/wl.flyDur)
		e := t * t * (3 - 2*t)
		a.X = wl.fromX + (wl.tx-wl.fromX)*e
		a.Y = wl.fromY + (wl.ty-wl.fromY)*e
		d := dist(wl.fromX, wl.fromY, wl.tx, wl.ty)
		wl.Air = math.Sin(math.Pi*t) * math.Min(120, 20+d*0.3)
		a.Moving = true
		if t >= 1 {
			wl.Air, wl.flyDur = 0, 0
			if wl.duckGone || !duckWater(m, a.X, a.Y) {
				a.Removed = true
				return
			}
			w.EmitAmb(m, PSplash, a.X, a.Y, 1, 4, 0xc0d8f0)
			wl.think, wl.Mood, wl.Watch = 4, wsRelaxed, nil
		}
		return
	}
	if !duckWater(m, a.X, a.Y) {
		// the water froze under it, or it was set down wrong: off to open
		// water
		if x, y, ok := w.duckWaterFor(wl.recRegion, a.Wild.Rec); ok && dist(x, y, a.X, a.Y) > TS {
			w.duckFlyTo(a, x, y)
		} else {
			a.Removed = true
		}
		return
	}
	// who's about (anyone, not only you): watched, it paddles away; pressed,
	// it's up and off to another stretch of water
	sp := &wildSpeciesList[WildDuck]
	th, mood := w.wildSense(a, sp, dt)
	if th != nil && mood == wsFlee {
		if p := w.Player; p != nil && p.Map == m && dist(p.X, p.Y, a.X, a.Y) < 10*TS {
			w.Sound("bird", a)
		}
		w.EmitAmb(m, PBird, a.X, a.Y-6, 4, 2, 0)
		if x, y, ok := w.duckRefuge(a, th); ok {
			w.duckFlyTo(a, x, y)
		} else {
			w.duckFlyTo(a, a.X+(a.X-th.X)*3, a.Y+(a.Y-th.Y)*3)
			wl.duckGone = true // nowhere on the valley's water: away over the hills
		}
		return
	}
	if th != nil && mood == wsAlert {
		// paddling off from them, unhurried
		wl.graze = false
		dx, dy := a.X-th.X, a.Y-th.Y
		l := math.Max(1, math.Hypot(dx, dy))
		if tx, ty := a.X+dx/l*2*TS, a.Y+dy/l*1.5*TS; duckWater(m, tx, ty) {
			wl.tx, wl.ty = tx, ty
		}
		wl.think = 1.5
	} else if wl.think <= 0 {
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
	step := math.Min(d, sp.Walk*dt)
	nx, ny := a.X+dx/d*step, a.Y+dy/d*step
	if !duckWater(m, nx, ny) {
		wl.think = 0
		return
	}
	a.X, a.Y = nx, ny
	a.Moving = true
	a.Dir = dirFromVec(dx, dy)
}

// duckFlyFrame: a mallard in the air, wings beating, side on.
func duckFlyFrame(a *Actor) *Img {
	ph := int(a.AnimT*9) % 6
	face := 1
	if a.Dir == DirLeft {
		face = -1
	}
	key := fmt.Sprintf("duckfly/%d/%d", ph, face)
	if img, ok := wildCache[key]; ok {
		return img
	}
	img := e.NewImage(22, 18)
	bd := &BirdDef{Key: "mallard", Size: 2, Body: 0x8a7456, Wing: 0x9a948a, Belly: 0xdcc49c, Beak: 0xe8c030}
	drawBirdFlying(&lbDraw{img: img, x: 11, y: 9, f: face}, bd, &LiveBird{Flap: float64(ph) / 6 * math.Pi / 10}, false)
	img.Set(11+face*2, 9, e.Hex(0x2a7a4a)) // the green head
	img.Outline(cOutline)
	wildCache[key] = img
	return img
}
