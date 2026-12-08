package game

import "math"

// Feeding wild animals on the land (FIXES §76). Something a deer, a rabbit
// or a boar would eat, put down on the ground (an apple, a carrot, a
// cabbage, a handful of wheat, berries, hazelnuts; a boar grubs and worms
// too) is found by one of them that lives near, at its feeding hours, when
// it's easy in itself and nobody's standing near enough to put it to
// flight: it goes to it and eats, a mouthful at a time. Whoever put it down
// is the one it grows used to, faster than by only being about: next time
// it lets them come nearer. Nothing's conjured: it has to be an animal of
// the place, and the food has to be there.

// wildFoods: what a kind of land animal will come to.
func wildFoods(k WildKind) []ItemID {
	switch k {
	case WildDeer:
		return []ItemID{IApple, ICarrot, ICabbage, IWheat, IHazelnuts, IBerries}
	case WildRabbit:
		return []ItemID{ICarrot, ICabbage, IWheat}
	case WildBoar:
		return []ItemID{IApple, ICarrot, IHazelnuts, IWheat, IGrub, IWorm}
	}
	return nil
}

func eatsItem(k WildKind, id ItemID) bool {
	for _, f := range wildFoods(k) {
		if f == id {
			return true
		}
	}
	return false
}

// foodSafe: nobody stands near enough the food to put this one to flight.
func (w *World) foodSafe(a *Actor, o *Object, sp *wildSpecies) bool {
	for _, b := range w.Actors {
		if b == a || b.Map != a.Map || b.Removed || b.Wild != nil || b.Horse != nil {
			continue
		}
		if b != w.Player && b.NPC == nil && b.Kind != KWolf {
			continue
		}
		if dist(b.X, b.Y, o.X, o.Y) < w.wildReach(a, b, sp)*1.1 {
			return false
		}
	}
	return true
}

// wildFeedTick: to food put down near it, and eating. Returns true while
// it's at it.
func (w *World) wildFeedTick(a *Actor, sp *wildSpecies, dt float64) bool {
	wl := a.Wild
	if wl.Kept != 0 || wl.Led || wl.fleeT > 0 || wl.Mood != wsRelaxed || len(wildFoods(wl.Kind)) == 0 || w.wildResting(a) || w.rabbitResting(a) {
		wl.food = nil
		return false
	}
	o := wl.food
	if o != nil && (o.Hidden || o.Stage <= 0 || o.Map != a.Map || !w.foodSafe(a, o, sp)) {
		o, wl.food = nil, nil
	}
	if o == nil {
		wl.foodLook -= dt
		if wl.foodLook > 0 {
			return false
		}
		wl.foodLook = 2
		best := 8.0 * TS
		for _, x := range a.Map.Objects {
			if x.Kind != OItem || x.Hidden || x.Table != nil || x.Stage <= 0 || !eatsItem(wl.Kind, ItemID(x.Var)) {
				continue
			}
			if d := dist(a.X, a.Y, x.X, x.Y); d < best && dist(x.X, x.Y, wl.HomeX, wl.HomeY) < 14*TS && w.foodSafe(a, x, sp) {
				o, best = x, d
			}
		}
		if o == nil {
			return false
		}
		wl.food, wl.eatT = o, 0
	}
	d := dist(a.X, a.Y, o.X, o.Y)
	if d > 6 {
		step := math.Min(d, sp.Walk*dt)
		if !w.moveBy(a, (o.X-a.X)/d*step, (o.Y-a.Y)/d*step) {
			wl.food = nil
			return false
		}
		a.Moving = true
		a.Dir = dirFromVec(o.X-a.X, o.Y-a.Y)
		return true
	}
	// eating, a mouthful at a time
	a.Moving = false
	wl.graze = true
	wl.eatT += dt
	if wl.eatT >= 3 {
		wl.eatT = 0
		o.Stage--
		if o.Owner != nil {
			w.wildGrowUsed(a, o.Owner, 0.08) // the one who put it down
		}
		if an := w.wildRec(a); an != nil {
			an.Fed = float32(math.Min(1, float64(an.Fed)+0.1))
		}
		if o.Stage <= 0 {
			w.RemoveObject(o)
			wl.food = nil
		}
	}
	return true
}
