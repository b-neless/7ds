package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Snow days. In winter the village children build snowmen about the
// square (they melt with the thaw) and pelt each other with snowballs, and
// so can you: "Throw a snowball" is on the gesture menu while there's
// snow underfoot. Children love it and throw back; most grown-ups laugh it
// off if they're in a good mood and mind if they're not; a Warden is not
// amused; and at a funeral it's as bad as any insult.

// Snowball is one in flight. Pure fun: it never hurts.
type Snowball struct {
	Map    *Map
	X, Y   float64
	VX, VY float64
	Life   float64
	From   *Actor
}

func (w *World) snowy(a *Actor) bool {
	return w.Season() == 3 && !a.Map.Indoor && !a.Map.Under && w.BuildingAt(a.Map, a.X, a.Y) == nil
}

// ThrowSnowball: from a towards where they face (or at a target).
func (w *World) ThrowSnowball(a *Actor, at *Actor) {
	dx, dy := dirVec(a.Dir)
	if at != nil {
		dx, dy = at.X-a.X, at.Y-a.Y
		if l := math.Hypot(dx, dy); l > 0 {
			dx, dy = dx/l, dy/l
		}
		a.FaceToward(at.X, at.Y)
	}
	a.PlayAnim(AnAttack, HNone, 0.35)
	w.Snowballs = append(w.Snowballs, &Snowball{Map: a.Map, X: a.X + dx*10, Y: a.Y + dy*8, VX: dx * 210, VY: dy * 210, Life: 0.9, From: a})
}

// updateSnowballs flies them and settles who got hit.
func (w *World) updateSnowballs(dt float64) {
	cur := w.Snowballs
	w.Snowballs = nil // throws made while these land (throwing back) gather here
	var keep []*Snowball
	for _, s := range cur {
		s.Life -= dt
		s.X += s.VX * dt
		s.Y += s.VY * dt
		if w.amb().Chance(dt * 30) {
			w.Emit(s.Map, PDust, s.X, s.Y-16, 2, 1, 0xf4f8ff)
		}
		tx, ty := int(s.X)/TS, int(s.Y)/TS
		dead := s.Life <= 0 || !s.Map.In(tx, ty) || !s.Map.Walkable(tx, ty) && !s.Map.At(tx, ty).IsWater()
		if !dead {
			for _, a := range w.Actors {
				if a == s.From || a.Map != s.Map || a.Removed || a.KO || (a.NPC == nil && a.P == nil) {
					continue
				}
				if dist(a.X, a.Y-12, s.X, s.Y-8) < 12 {
					w.snowballHit(s.From, a)
					dead = true
					break
				}
			}
		}
		if dead {
			w.Emit(s.Map, PSplash, s.X, s.Y-12, 8, 8, 0xf4f8ff)
			continue
		}
		keep = append(keep, s)
	}
	w.Snowballs = append(keep, w.Snowballs...)
}

// snowballHit: splat, and how they take it.
func (w *World) snowballHit(from, a *Actor) {
	w.Float(a.Map, a.X, a.Y-40, "Splat!", 0xf4f8ff)
	if a.P != nil {
		return // you've been got
	}
	n := a.NPC
	a.FaceToward(from.X, from.Y)
	if from.P == nil {
		// children's fights among themselves
		if isChild(a) && w.amb().Chance(0.6) {
			a.Say(pickAmb(w, "Got you back!", "Ha!", "Ow! You'll pay for that!"), 2)
			w.ThrowSnowball(a, from)
		}
		return
	}
	p := from
	r := n.R(p.ID)
	fresh := w.Clock-n.GestureT > 60 || n.GestureT == 0
	n.GestureT = w.Clock
	mood := w.moodAt(p)
	switch {
	case mood.funeral:
		w.reactToGesture(a, p, GRude, mood)
	case isChild(a):
		a.Say(pickAmb(w, "Snowball fight!", "Hey! Right, you're for it!", "Ha ha! Missed— no, you got me!"), 2.5)
		if fresh {
			r.Aff = math.Min(100, r.Aff+2)
		}
		n.Needs[NFun] = math.Min(100, n.Needs[NFun]+10)
		w.ThrowSnowball(a, p)
	case n.Role == RoleWarden:
		a.Say(pickAmb(w, "Very funny.", "Do that again and you'll be shovelling the yard.", "Oi!"), 2.5)
		r.Aff = math.Max(-100, r.Aff-1)
	case n.Emo.Happy > 0.3 || n.Tipsy >= drinkMerry || mood.festive:
		a.Say(pickAmb(w, "Ha! Right, then!", "You little—! Take that!", "Oh, it's war now."), 2.5)
		if fresh {
			r.Aff = math.Min(100, r.Aff+1)
		}
		w.ThrowSnowball(a, p)
	default:
		a.Say(pickAmb(w, "Oi! That went down my collar!", "Grow up.", "Do you mind?"), 2.5)
		r.Aff = math.Max(-100, r.Aff-2)
		n.Emo.Anger = math.Min(1, n.Emo.Anger+0.1)
	}
}

// ---- snowmen

var snowmanArt []*Art

func snowmanImg(v int) *Art {
	if snowmanArt == nil {
		for i := 0; i < 3; i++ {
			m := e.NewImage(22, 34)
			snow, shade := e.Hex(0xf4f8ff), e.Hex(0xc8d4e8)
			m.FillEllipse(1, 16, 20, 17, shade)
			m.FillEllipse(2, 16, 18, 15, snow)
			m.FillEllipse(4, 6, 14, 12, shade)
			m.FillEllipse(5, 6, 12, 11, snow)
			m.Set(9, 9, e.Hex(0x1a1418))
			m.Set(13, 9, e.Hex(0x1a1418))
			m.FillRect(11, 11, 3, 1, e.Hex(0xe87a2a))
			for _, y := range []int{20, 24, 28} {
				m.Set(11, y, e.Hex(0x1a1418))
			}
			scarf := []uint32{0xb83c3c, 0x3c6eb8, 0x3c9a5a}[i]
			m.FillRect(5, 16, 12, 2, e.Hex(scarf))
			m.FillRect(14, 17, 2, 4, e.Hex(scarf))
			m.Line(0, 15, 3, 19, e.Hex(0x6a4a32))
			m.Line(21, 15, 18, 19, e.Hex(0x6a4a32))
			if i == 1 {
				m.FillRect(6, 3, 10, 2, e.Hex(0x2a2430))
				m.FillRect(8, 0, 6, 4, e.Hex(0x2a2430))
			}
			m.Outline(cOutline)
			snowmanArt = append(snowmanArt, nativeArt(5, 16, paintSnowmanN(v)))
		}
	}
	return snowmanArt[v%len(snowmanArt)]
}

// buildSnowman: a child rolls one where they stand, if the square hasn't
// enough already.
func (w *World) buildSnowman(a *Actor) bool {
	n := 0
	for _, o := range w.Over.Objects {
		if o.Kind == OSnowman && !o.Hidden {
			n++
		}
	}
	if n >= 3 || a.Map != w.Over {
		return false
	}
	tx, ty := a.TileXY()
	ty--
	if !w.Over.Walkable(tx, ty) || w.Over.BldAt(tx, ty) >= 0 || w.objAt(w.Over, tx, ty) {
		return false
	}
	o := w.put(w.Over, OSnowman, tx, ty, 1, 1, snowmanImg(a.ID+n))
	o.Var = a.ID + n
	o.Name = "Snowman (by " + firstName(a.Name) + ")"
	a.Say(pickAmb(w, "Done! Isn't he handsome?", "I'm calling him Sir Frost.", "He needs a hat."), 3)
	return true
}

// snowDay: the thaw takes the snowmen.
func (w *World) snowDay() {
	if w.Season() == 3 {
		return
	}
	for _, o := range append([]*Object(nil), w.Over.Objects...) {
		if o.Kind == OSnowman {
			w.RemoveObject(o)
		}
	}
}

// planSnowPlay: a child's winter afternoon.
func (w *World) planSnowPlay(a *Actor) *Activity {
	if w.amb().Chance(0.3) {
		x := float64(50*TS) + w.amb().Float()*float64(20*TS)
		y := float64(39*TS) + w.amb().Float()*float64(12*TS)
		act := newAct(ActPlay, "building a snowman", goTo(w.Over, x, y), use(AnFarm, HNone, 25, func(w *World, a *Actor) bool {
			w.buildSnowman(a)
			return true
		}))
		act.Until = w.Clock + 40
		return act
	}
	var st []*Step
	for i := 0; i < 4; i++ {
		x := float64(50*TS) + w.amb().Float()*float64(20*TS)
		y := float64(39*TS) + w.amb().Float()*float64(12*TS)
		st = append(st, runTo(w.Over, x, y), useTick(AnIdle, HNone, 2+w.amb().Float()*3, func(w *World, a *Actor, dm float64) {
			if w.amb().Chance(dm * 0.15) {
				// pelt the nearest playmate (or you)
				var best *Actor
				bd := 6.0 * TS
				for _, o := range w.Actors {
					if o == a || o.Map != a.Map || o.Removed || o.KO || !(isChild(o) && o.NPC != nil || o.P != nil) {
						continue
					}
					if d := dist(a.X, a.Y, o.X, o.Y); d < bd {
						best, bd = o, d
					}
				}
				if best != nil {
					w.ThrowSnowball(a, best)
					if a.BubbleT <= 0 {
						a.Say(pickAmb(w, "Take that!", "Snowball!", "Ha ha!"), 1.5)
					}
				}
			}
		}, nil))
	}
	act := newAct(ActPlay, "playing in the snow", st...)
	act.Until = w.Clock + 40
	return act
}
