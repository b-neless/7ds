package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Autumn gales. An autumn storm, or a wild wet day with the wind really
// up, is a gale: the leaves come off the trees in sheets, folk out in it
// clutch their hats and say there'll be branches down, and there are. The
// morning after, the woods round the village are littered with windfall:
// fallen branches anyone may gather for firewood (handy with a stove to
// keep fed through the winter). Dorrin goes out with his barrow for them,
// and the children drag home what they can carry. What's left after a
// few days has rotted into the leaf litter.

const (
	windfallCount = 14
	windfallDays  = 3 // how long a branch lies before it's leaf litter
	windfallName  = "Fallen branch"
)

// gale: is it blowing a gale right now?
func (w *World) gale() bool {
	wt := w.Weather
	return w.Season() == 2 && (wt.Kind == WStorm || (wt.Raining() && wt.Wind > 0.85))
}

// branchArt: a fallen branch, forked, with a few last leaves on it.
func branchArt(seed int) *Art {
	m := e.NewImage(34, 20)
	bark, dark := e.Hex(0x7a5634), e.Hex(0x4e3420)
	r := e.NewRand(uint64(seed)*97 + 13)
	flip := seed%2 == 0
	line := func(x0, y0, x1, y1 int, c uint32) {
		if flip {
			x0, x1 = 33-x0, 33-x1
		}
		m.ThickLine(x0, y0, x1, y1, 2, c)
	}
	line(2, 14, 30, 10, bark)
	line(3, 15, 30, 11, dark)
	line(14, 12, 22, 4, bark)
	line(22, 11, 28, 16, bark)
	leaves := []uint32{0xd08a30, 0xc05a28, 0xe0b040, 0x9a6a2a}
	for i := 0; i < 6; i++ {
		x, y := 10+r.Intn(20), 3+r.Intn(12)
		if flip {
			x = 33 - x
		}
		m.FillEllipse(x, y, 3, 2, e.Hex(leaves[r.Intn(len(leaves))]))
	}
	m.Outline(cOutline)
	return single(m, 17, 16)
}

// galeTick runs each game minute: notes a gale, and blows the leaves and
// the villagers' hats about while it lasts.
func (w *World) galeTick() {
	if !w.gale() {
		return
	}
	w.galeDay = w.today1()
	p := w.Player
	if p == nil || p.Map != w.Over {
		return
	}
	r := w.amb()
	leaves := []uint32{0xd08a30, 0xc05a28, 0xe0b040}
	for i := 0; i < 18; i++ {
		w.EmitAmb(p.Map, PLeaf, p.X+r.FRange(-12, 6)*TS, p.Y+r.FRange(-6, 5)*TS, r.FRange(20, 60), 1, leaves[r.Intn(len(leaves))])
	}
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.Sleeping || a.Map != w.Over || a.BubbleT > 0 || w.BuildingAt(a.Map, a.X, a.Y) != nil {
			continue
		}
		if dist(a.X, a.Y, p.X, p.Y) < 12*TS && r.Chance(0.02) {
			a.Say(pickAmb(w, "Hold on to your hat!", "Listen to that wind!", "There'll be branches down tonight.", "Mind the trees!", "Blowing a gale out here."), 2.5)
		}
	}
}

// windfall: the morning after a gale, branches down all through the woods.
func (w *World) windfall() {
	m := w.Over
	if m == nil {
		return
	}
	r := w.amb()
	trees := w.treesOf(m)
	if len(trees) == 0 {
		return
	}
	want := windfallCount
	for tries := 0; tries < 600 && want > 0; tries++ {
		t := trees[r.Intn(len(trees))]
		if t.Hidden || math.Hypot(float64(t.TX)-60, float64(t.TY)-45.5) > 36 {
			continue // near enough the village to be worth the walk
		}
		tx, ty := t.TX+r.Intn(5)-2, t.TY+r.Intn(3)
		if !m.In(tx, ty) || m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || w.objAt(m, tx, ty) || behindRoof(m, tx, ty) {
			continue
		}
		near := 0
		for _, q := range trees {
			if !q.Hidden && abs(q.TX-tx) <= 3 && abs(q.TY-ty) <= 3 {
				near++
			}
		}
		if near < 3 {
			continue // out in the woods, not under the one tree in a garden
		}
		o := w.put(m, OForage, tx, ty, 0, 0, branchArt(tx*7+ty))
		o.Var = int(IFirewood)
		o.Name = windfallName
		o.Stage = w.today1()
		want--
	}
}

// windfallLeft: fallen branches still lying about.
func (w *World) windfallLeft() []*Object {
	var out []*Object
	for _, o := range w.Over.Objects {
		if o.Kind == OForage && o.Name == windfallName && !o.Hidden {
			out = append(out, o)
		}
	}
	return out
}

// keepWindfall: whether a branch is still lying there this morning.
func (w *World) keepWindfall(o *Object) bool {
	return o.Name == windfallName && w.today1()-o.Stage < windfallDays
}

// planWindfall: out to gather fallen branches, the nearest few.
func (w *World) planWindfall(a *Actor, n int, label string) *Activity {
	left := w.windfallLeft()
	if len(left) == 0 || a.Map != w.Over {
		return nil
	}
	var st []*Step
	taken := map[*Object]bool{}
	x, y := a.X, a.Y
	for k := 0; k < n; k++ {
		var best *Object
		bd := math.Inf(1)
		for _, o := range left {
			if d := dist(o.X, o.Y, x, y); !taken[o] && d < bd && d < 40*TS {
				best, bd = o, d
			}
		}
		if best == nil {
			break
		}
		taken[best] = true
		o := best
		st = append(st, goTo(w.Over, o.X, o.Y+6), use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
			if !o.Hidden && o.Map != nil {
				w.RemoveObject(o)
				a.Inv.Add(IFirewood, 1+w.Rng.Intn(2))
				w.EmitAmb(a.Map, PLeaf, a.X, a.Y-8, 6, 3, 0xc08a40)
			}
			return true
		}))
		x, y = o.X, o.Y
	}
	if len(st) == 0 {
		return nil
	}
	act := newAct(ActWork, label, st...)
	act.Until = w.Clock + 60
	return act
}
