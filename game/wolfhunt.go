package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Wolves hunt. A hungry grey wolf with nobody to bother goes looking for
// a rabbit or a deer: it creeps in low and slow, and when the prey bolts
// it sprints. A rabbit rarely outruns a sprinting wolf for long; a deer
// usually does, unless it tires. A kill is eaten where it fell, the pack
// gathers round, crows come down, and what's left is a carcass you can
// pick over for a little meat or a hide. Carcasses go in a day. Wolves
// at their kill are no friendlier for it.

const (
	wolfStalk  = 0.5 // of its speed, creeping up
	wolfSprint = 1.85
)

// prey kinds wolves take.
func isPrey(a *Actor) bool {
	return a.Wild != nil && !a.Removed && !a.Wild.Under && (a.Wild.Kind == WildRabbit || a.Wild.Kind == WildDeer)
}

// wolfHunts runs a wolf's hunting while it has no one to fight. Returns
// true if it's busy hunting or eating (so it shouldn't just wander).
func (w *World) wolfHunts(a *Actor, speed, dt float64) bool {
	m := a.Mon
	if a.Kind != KWolf || m.Raid || m.Corrupt {
		return false
	}
	m.hungerT -= dt
	if m.feedT > 0 {
		m.feedT -= dt
		if k := m.kill; k != nil && !k.Hidden {
			if d := dist(a.X, a.Y, k.X, k.Y); d > 18 {
				w.steer(a, k.X+float64(a.ID%3-1)*10, k.Y+4, speed*0.6, dt)
			} else {
				a.FaceToward(k.X, k.Y)
			}
		}
		return true
	}
	if m.hungerT > 0 {
		return false
	}
	pr := m.Prey
	if pr == nil || pr.Removed || pr.Map != a.Map || dist(a.X, a.Y, pr.X, pr.Y) > 14*TS {
		m.Prey, m.sprintT = nil, 0
		m.lookT -= dt
		if m.lookT > 0 {
			return false
		}
		m.lookT = 1
		bd := 10.0 * TS
		for _, t := range w.Actors {
			if t.Map != a.Map || !isPrey(t) {
				continue
			}
			if a.Map == w.Over && dist(t.X, t.Y, 60*TS, 45.5*TS) < 24*TS {
				continue // not that close to the village and its dogs
			}
			if d := dist(a.X, a.Y, t.X, t.Y); d < bd {
				bd, pr = d, t
			}
		}
		if pr == nil {
			// roam further from the den while hungry
			if m.T <= 0 {
				m.T = 3 + w.amb().Float()*3
				m.LX = m.HomeX + w.amb().FRange(-6, 6)*TS
				m.LY = m.HomeY + w.amb().FRange(-5, 5)*TS
			}
			return false
		}
		m.Prey = pr
	}
	d := dist(a.X, a.Y, pr.X, pr.Y)
	flee := wildSpeciesList[pr.Wild.Kind].Flee
	spotted := pr.Wild.fleeT > 0 && pr.Wild.from == a
	if m.sprintT <= 0 && d > flee*1.1 && !spotted {
		w.steer(a, pr.X, pr.Y, speed*wolfStalk, dt) // creep in
		return true
	}
	if m.sprintT <= 0 {
		m.sprintT = 6
		if w.Player != nil && a.Map == w.Player.Map && dist(a.X, a.Y, w.Player.X, w.Player.Y) < 12*TS {
			w.Sound("growl", a)
		}
	}
	m.sprintT -= dt
	if m.sprintT <= 0 {
		// it got away
		m.Prey = nil
		m.hungerT = 45 + w.amb().Float()*30
		return true
	}
	w.steer(a, pr.X, pr.Y, speed*wolfSprint, dt)
	if d < 14 {
		w.wolfKill(a, pr)
	}
	return true
}

// wolfKill: the prey falls; the pack eats.
func (w *World) wolfKill(a, pr *Actor) {
	kind := pr.Wild.Kind
	x, y := pr.X, pr.Y
	w.killWild(a, pr)
	o := w.placeCarcass(a.Map, x, y, kind)
	m := a.Mon
	m.Prey, m.sprintT = nil, 0
	m.kill = o
	m.feedT = 30 + w.amb().Float()*20
	m.hungerT = m.feedT + 240 + w.amb().Float()*120
	if kind == WildRabbit {
		m.feedT *= 0.4
	}
	// the rest of the pack comes to eat
	for _, b := range w.Actors {
		if b == a || b.Mon == nil || b.Kind != KWolf || b.Removed || b.Map != a.Map || b.Mon.Target != nil || b.Mon.Raid {
			continue
		}
		if dist(b.Mon.HomeX, b.Mon.HomeY, m.HomeX, m.HomeY) < 4*TS || dist(b.X, b.Y, x, y) < 14*TS {
			bm := b.Mon
			bm.Prey, bm.sprintT, bm.kill = nil, 0, o
			bm.feedT = m.feedT * (0.6 + 0.3*w.amb().Float())
			bm.hungerT = m.hungerT
		}
	}
	if p := w.Player; p != nil && p.Map == a.Map && dist(p.X, p.Y, x, y) < 14*TS {
		w.Toast("Wolves have brought down a "+wildSpeciesList[kind].Noun+".", 0xd0b8a0)
	}
}

// placeCarcass leaves what the wolves don't finish.
func (w *World) placeCarcass(m *Map, x, y float64, kind WildKind) *Object {
	o := &Object{Kind: OCarcass, Map: m, X: x, Y: y, TX: int(x) / TS, TY: int(y) / TS, Bld: -1, Var: int(kind)}
	o.Art = single(PaintCarcass(kind), 12, 9)
	o.Flat = true
	o.Items = map[ItemID]int{}
	if kind == WildDeer {
		o.Items[IVenison] = 1
		o.Items[IDeerHide] = 1
	}
	o.Life = 24 * 60 // game minutes before it's gone
	return w.AddObject(o)
}

// updateCarcasses: crows come down; old carcasses go.
func (w *World) updateCarcasses(dm float64) {
	var gone []*Object
	for _, m := range w.MapList {
		if m.Indoor || m.Under {
			continue
		}
		for _, o := range m.Objects {
			if o.Kind != OCarcass {
				continue
			}
			o.Life -= dm
			if o.Life <= 0 {
				gone = append(gone, o)
				continue
			}
		}
	}
	for _, o := range gone {
		w.RemoveObject(o)
	}
}

// PickCarcass: what's left on the bones.
func (w *World) PickCarcass(p *Actor, o *Object) string {
	for _, b := range w.Actors {
		if b.Mon != nil && !b.Removed && b.Mon.kill == o && b.Mon.feedT > 0 && dist(b.X, b.Y, o.X, o.Y) < 3*TS {
			return "Not while the wolves are at it."
		}
	}
	noun := wildSpeciesList[WildKind(o.Var)].Noun
	var got []string
	for _, id := range []ItemID{IVenison, IDeerHide} {
		if n := o.Items[id]; n > 0 {
			p.Inv.Add(id, n)
			got = append(got, itemCount(id, n))
			delete(o.Items, id)
		}
	}
	if len(got) == 0 {
		return "The wolves have picked the " + noun + " clean."
	}
	p.PlayAnim(AnFarm, HNone, 1)
	w.Sound("pickup", p)
	msg := "You cut what you can from the wolves' " + noun + ": "
	for i, s := range got {
		if i > 0 {
			msg += " and "
		}
		msg += s
	}
	return msg + "."
}

// PaintCarcass: a fallen animal, mostly bones by the time you find it.
func PaintCarcass(kind WildKind) *Img {
	m := e.NewImage(24, 14)
	fur, bone, blood := e.Hex(0x8a6a48), e.Hex(0xe8e0d0), e.Hex(0x7a2a24)
	if kind == WildRabbit {
		m.FillEllipse(7, 6, 9, 5, e.Hex(0x9a8a78))
		m.FillEllipse(9, 7, 5, 3, blood)
		m.Set(15, 7, bone)
		m.Outline(cOutline)
		return m
	}
	m.FillEllipse(2, 4, 19, 8, blood)
	m.FillEllipse(1, 3, 7, 6, fur) // the haunch
	m.FillEllipse(16, 4, 6, 5, fur)
	for i := 0; i < 4; i++ {
		x := 8 + i*2
		m.VLine(x, 4, 10, bone) // ribs
	}
	m.HLine(7, 15, 7, bone)
	m.Line(20, 4, 23, 1, e.Hex(0x6a5038)) // an antler
	m.Outline(cOutline)
	return m
}

// threatTo: who a wild creature is bolting from, if anyone: you, or a
// wolf on its trail.
func (w *World) threatTo(a *Actor, flee float64) *Actor {
	p := w.Player
	if p != nil && p.Map == a.Map && !p.Removed && dist(a.X, a.Y, p.X, p.Y) < flee {
		return p
	}
	// downwind of you, it smells you before it would see you
	if p != nil && !p.Removed && a.Wild != nil && w.smeltBy(a, flee, wildNose[a.Wild.Kind]) {
		return p
	}
	if flee <= 0 {
		return nil
	}
	for _, b := range w.Actors {
		if b.Mon == nil || b.Removed || b.Map != a.Map || b.Kind != KWolf {
			continue
		}
		d := dist(a.X, a.Y, b.X, b.Y)
		if d < flee || b.Mon.Prey == a && b.Mon.sprintT > 0 && d < flee*2 {
			return b
		}
	}
	return nil
}

// wildSpeed: running tires a creature out after a few seconds.
func wildSpeed(wl *Wildlife, run float64) float64 {
	if wl.runT > 4 {
		return run * math.Max(0.6, 1-(wl.runT-4)*0.08)
	}
	return run
}

// openMeadow finds a clear stretch of grass or path, away from buildings,
// nearest the tile (cx, cy). Used to stage scenes and tests.
func (w *World) openMeadow(cx, cy, wide, high int) (int, int) {
	m := w.Over
	bx, by, bd := -1, -1, math.MaxFloat64
	for ty := 4; ty < m.H-high-4; ty++ {
		for tx := 4; tx < m.W-wide-4; tx++ {
			ok := true
			for y := ty; y < ty+high && ok; y++ {
				for x := tx; x < tx+wide && ok; x++ {
					if t := m.At(x, y); t != TGrass && t != TDirt || m.Block[y*m.W+x] > 0 || m.BldAt(x, y) >= 0 {
						ok = false
					}
				}
			}
			if !ok {
				continue
			}
			if d := math.Hypot(float64(tx-cx), float64(ty-cy)); d < bd {
				bx, by, bd = tx, ty, d
			}
			if cx == 0 && cy == 0 {
				return bx, by
			}
		}
	}
	return bx, by
}

// wildNose: how good a nose each wild kind has.
var wildNose = map[WildKind]float64{WildDeer: 1, WildBoar: 0.9, WildRabbit: 0.5, WildHedgehog: 0.4, WildDuck: 0.15}
