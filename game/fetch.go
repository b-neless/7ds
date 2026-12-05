package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Fetch. Out of doors, a dog (or a fox, if you've won one over) will chase
// a stick you throw and bring it back, tail going. The first few games of
// the day make it fonder of you; after that it's just for fun. Cats, being
// cats, decline.

type fetchGame struct {
	stick    *Object
	back     bool    // has it, and is bringing it back
	t        float64 // seconds before it loses interest
	thrownBy *Actor
}

func fetches(p *Pet) bool { return p.Kind == PetDog || p.Kind == PetFox }

// ThrowStick: off it goes.
func (w *World) ThrowStick(pl, a *Actor) string {
	p := a.Pet
	if !fetches(p) {
		return p.PetName + " watches the stick sail away, then looks at you as if you'd lost your mind."
	}
	m := pl.Map
	if m == nil || m.Indoor || m.Under || w.BuildingAt(m, pl.X, pl.Y) != nil {
		return "Not indoors."
	}
	if p.fetch != nil {
		return p.PetName + " is still after the last one."
	}
	if a.Map != m || dist(a.X, a.Y, pl.X, pl.Y) > 5*TS {
		return p.PetName + " is too far off to see you throw."
	}
	// as far as it will fly, up to seven paces, stopping at anything in the way
	fx, fy := dirVec(pl.Dir)
	lx, ly := pl.X, pl.Y
	for s := 1; s <= 7; s++ {
		x, y := pl.X+fx*float64(s)*TS, pl.Y+fy*float64(s)*TS
		tx, ty := int(x)/TS, int(y)/TS
		if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || m.At(tx, ty).IsWater() {
			break
		}
		lx, ly = x, y
	}
	if dist(lx, ly, pl.X, pl.Y) < 2*TS {
		return "There's no room to throw it this way."
	}
	o := &Object{Kind: OStick, Map: m, X: lx, Y: ly, TX: int(lx) / TS, TY: int(ly) / TS, Bld: -1}
	o.Art = single(PaintStick(), 6, 3)
	o.Flat = true
	w.AddObject(o)
	p.fetch = &fetchGame{stick: o, t: 25, thrownBy: pl}
	p.Mode = PetFollow
	pl.PlayAnim(AnWave, HNone, 0.5)
	w.Sound(p.species().Sound, a)
	a.HasGoal = false
	return ""
}

// updateFetch runs a game of fetch; false when there's no game on.
func (w *World) updateFetch(a, pl *Actor, dt float64) bool {
	p := a.Pet
	f := p.fetch
	if f == nil {
		return false
	}
	f.t -= dt
	speed := math.Max(p.species().Speed*1.8, 120)
	end := func() {
		if f.stick != nil && !f.back {
			w.RemoveObject(f.stick)
		}
		p.fetch = nil
		a.HasGoal = false
	}
	if f.t <= 0 || pl.Map != a.Map || pl.Removed {
		end()
		return false
	}
	if !f.back {
		s := f.stick
		if dist(a.X, a.Y, s.X, s.Y) < 10 {
			w.RemoveObject(s)
			f.back = true
			a.HasGoal = false
			return true
		}
		if !a.HasGoal {
			w.GoTo(a, a.Map, s.X, s.Y)
		}
		w.Navigate(a, dt, speed)
		if a.PathFail {
			end()
		}
		return true
	}
	if dist(a.X, a.Y, pl.X, pl.Y) < 22 {
		day := w.Day()
		gain := ""
		if p.FetchDay != day {
			p.FetchDay, p.Fetches = day, 0
		}
		p.Fetches++
		if p.Fetches <= 3 {
			p.Affection = math.Min(1, p.Affection+0.05)
			gain = " It's having the time of its life."
		}
		a.FaceToward(pl.X, pl.Y)
		w.Emit(a.Map, PHeart, a.X, a.Y-14, 10, 2, 0xff7090)
		w.Toast(fmt.Sprintf("%s drops the stick at your feet, tail going.%s", p.PetName, gain), 0xffe0c0)
		p.fetch = nil
		a.HasGoal = false
		return true
	}
	if !a.HasGoal || p.thinkT <= 0 {
		w.GoTo(a, a.Map, pl.X, pl.Y)
		p.thinkT = 0.6
	}
	w.Navigate(a, dt, speed)
	return true
}

// PaintStick: a bit of hazel.
func PaintStick() *Img {
	m := e.NewImage(12, 5)
	m.Line(0, 3, 11, 1, e.Hex(0x7a5232))
	m.Line(0, 4, 11, 2, e.Hex(0x5a3a22))
	m.Set(7, 1, e.Hex(0x7a5232))
	m.Set(6, 0, e.Hex(0x7a5232))
	return m
}
