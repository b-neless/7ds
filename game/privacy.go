package game

import (
	"fmt"
	"math"
)

// Privacy (LIFE §22, §23). Villagers keep the body's needs private, and
// how they manage it depends on:
//
//   - what's there: their own household's privy, the Kettle's (for
//     anyone), the privy where they work; a chamber pot at home; out of
//     doors, a spot among the trees well away from the houses;
//   - custom: the valley's is the privy, and the trees only when there's
//     none in reach (never the street, a garden or a shop);
//   - urgency: the nearer it is to bursting, the nearer the place they'll
//     settle for, the trees included;
//   - who's about: nobody goes where anyone could see them, and a privy
//     someone else is using is waited out or passed by;
//   - modesty: some walk a long way to a proper privy rather than use the
//     trees, and want more distance from anyone; some don't mind;
//   - familiarity: those who live here know where every privy is; a
//     traveller knows the inn's and whatever privy they can see from
//     where they stand.
//
// Underground (in the mine) the custom is a worked-out side passage, out
// of sight of the others.

// customWorks: the sanitation someone grew up with: the valley's privies
// for those who live here; for a traveller, their home town's (0 pits and
// the woods, 1 privies, 2 drains and a bathhouse, 3 conduits and
// garderobes).
func (w *World) customWorks(a *Actor) int {
	if w.familiar(a) {
		return 1
	}
	if s := w.realmS(w.homeTown(a)); s != nil {
		return s.Works
	}
	return 1
}

// modesty: how much privacy someone wants (0 hardly any, 1 a great deal).
func modesty(a *Actor) float64 {
	n := a.NPC
	m := 0.25 + 0.35*n.Tr.Pious + 0.25*(1-n.Tr.Social) + 0.3*(hash01(fmt.Sprintf("modest%d", a.ID))-0.5)
	return math.Max(0, math.Min(1, m))
}

// familiar: whether someone knows the valley's privies.
func (w *World) familiar(a *Actor) bool {
	n := a.NPC
	return n.Role != RoleTraveller && (n.Home != nil || n.Bed != nil || n.Work != nil)
}

// privyHouse: the building a privy belongs to (it stands at its side).
func (w *World) privyHouse(o *Object) *Building {
	var best *Building
	bd := 6.0 * TS
	for _, b := range w.Buildings {
		if b.Map != w.Over {
			continue
		}
		cx, cy := b.Center()
		// the distance to the nearest edge, roughly
		dx := math.Max(0, math.Abs(o.X-cx)-float64(b.W*TS)/2)
		dy := math.Max(0, math.Abs(o.Y-cy)-float64(b.H*TS)/2)
		if d := math.Hypot(dx, dy); d < bd {
			best, bd = b, d
		}
	}
	return best
}

// privyFor: whether this is a privy they'd use: the Kettle's, their own
// household's, their workplace's; a stranger, only the Kettle's or one in
// sight.
func (w *World) privyFor(a *Actor, o *Object) bool {
	if o.Kind != OPrivy || o.Hidden {
		return false
	}
	b := w.privyHouse(o)
	if b != nil && b.Kind == BTavern {
		return true
	}
	n := a.NPC
	if !w.familiar(a) {
		return dist(o.X, o.Y, a.X, a.Y) < 8*TS && b == nil
	}
	return b == nil || b == n.Home || b == n.Work
}

// privyBusy: someone else is in it, or waiting at its door.
func (w *World) privyBusy(a *Actor, o *Object) bool {
	for _, b := range w.Actors {
		if b == a || b.Removed || b.Map != w.Over || dist(b.X, b.Y, o.X, o.Y+TS) > 1.2*TS {
			continue
		}
		if b.NPC != nil && b.NPC.Act != nil && b.NPC.Act.Label == "at the privy" {
			return true
		}
	}
	return false
}

// seenFrom: anyone (you included) within sight of a spot.
func (w *World) seenFrom(a *Actor, m *Map, x, y, r float64) bool {
	for _, b := range w.Actors {
		if b == a || b.Removed || b.Map != m || b.Kind != KNPC && b.Kind != KPlayer {
			continue
		}
		if b.NPC != nil && b.NPC.Dead {
			continue
		}
		if dist(b.X, b.Y, x, y) < r {
			return true
		}
	}
	return false
}

// treesSpot: a place among the trees, well away from the houses, the
// water and anyone who could see; nearest first within reach.
func (w *World) treesSpot(a *Actor, reach int, sight float64) (float64, float64, bool) {
	m := w.Over
	ax, ay := a.TileXY()
	for r := 2; r <= reach; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if iabs(dx) != r && iabs(dy) != r {
					continue // the ring only
				}
				tx, ty := ax+dx, ay+dy
				if tx < 1 || ty < 1 || tx >= m.W-1 || ty >= m.H-1 || !m.Walkable(tx, ty) {
					continue
				}
				if t := m.At(tx, ty); t != TGrass && t != TDirt {
					continue
				}
				if w.treesNear(tx, ty, 2) < 2 || w.nearHouses(tx, ty, 5) || w.waterWithin(tx, ty, 3) {
					continue
				}
				x, y := tileCenter(tx, ty)
				if w.seenFrom(a, m, x, y, sight) {
					continue
				}
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// sidePassage: underground, a stretch of passage out of the others'
// sight.
func (w *World) sidePassage(a *Actor) (float64, float64, bool) {
	m := a.Map
	ax, ay := a.TileXY()
	for r := 3; r <= 12; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if iabs(dx) != r && iabs(dy) != r {
					continue
				}
				tx, ty := ax+dx, ay+dy
				if !m.Walkable(tx, ty) {
					continue
				}
				x, y := tileCenter(tx, ty)
				if !w.seenFrom(a, m, x, y, 6*TS) {
					return x, y, true
				}
			}
		}
	}
	return 0, 0, false
}

// planPrivate: where to go, all told.
func (w *World) planPrivate(a *Actor) *Activity {
	n := a.NPC
	done := func(w *World, a *Actor) bool {
		a.NPC.Relief = 0
		return true
	}
	urgent := n.Relief >= 95
	mod := modesty(a)
	sight := (6 + 5*mod) * TS
	if urgent {
		sight = 5 * TS
	}
	// in a cell: the bucket in the corner
	if n.Jailed {
		return newAct(ActWander, "using the bucket", use(AnIdle, HNone, 3, done))
	}
	// at home: the chamber pot, behind their own door
	if h := n.Home; h != nil && a.Map == h.Map && h.Map != w.Over {
		return newAct(ActWander, "using the chamber pot", use(AnIdle, HNone, 3, done))
	}
	// underground: a side passage
	if a.Map != nil && a.Map.Under {
		if x, y, ok := w.sidePassage(a); ok {
			return newAct(ActWander, "stepping into a side passage", goTo(a.Map, x, y), use(AnIdle, HNone, 3, done))
		}
		return newAct(ActWander, "stepping into a side passage", use(AnIdle, HNone, 3, done))
	}
	// how far they'll walk to a proper privy: the modest further; less
	// the more urgent
	reach := (25 + 40*mod) * TS
	custom := w.customWorks(a)
	if custom >= 2 {
		reach = 80 * TS // town folk walk a long way for a proper privy
	}
	if urgent {
		reach = 14 * TS
	}
	var best *Object
	bd := reach
	for _, o := range w.Over.Objects {
		if !w.privyFor(a, o) || w.privyBusy(a, o) {
			continue
		}
		if d := dist(o.X, o.Y, a.X, a.Y); d < bd {
			best, bd = o, d
		}
	}
	// the trees: for those who don't much mind, or who come from a place
	// where that's the custom, if they're nearer; for anyone, if there's no
	// privy in reach. Those from towns with drains and bathhouses want a
	// proper privy and walk further for one.
	treeReach := 12
	if urgent {
		treeReach = 8
	}
	woodsFolk := mod < 0.45 || custom == 0
	if custom >= 2 && !urgent {
		woodsFolk = false
	}
	if a.Map == w.Over && (best == nil || woodsFolk && !w.nearHouses(int(a.X)/TS, int(a.Y)/TS, 6)) {
		if x, y, ok := w.treesSpot(a, treeReach, sight); ok && (best == nil || dist(x, y, a.X, a.Y) < bd*0.6) {
			return newAct(ActWander, "out of sight among the trees", goTo(w.Over, x, y), use(AnIdle, HNone, 3, done))
		}
	}
	if best != nil {
		return newAct(ActWander, "at the privy", goTo(w.Over, best.X, best.Y+TS), &Step{Kind: SFace, X: best.X, Y: best.Y}, use(AnIdle, HNone, 3, done))
	}
	// nothing in reach: away from the houses and anyone, as far as need be
	if a.Map == w.Over {
		if x, y, ok := w.treesSpot(a, 24, sight); ok {
			return newAct(ActWander, "out of sight among the trees", goTo(w.Over, x, y), use(AnIdle, HNone, 3, done))
		}
	}
	if !urgent {
		return nil // they'll hold on a while yet
	}
	return newAct(ActWander, "stepping aside", use(AnIdle, HNone, 3, done))
}
