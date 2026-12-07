package game

import (
	"fmt"
	"math"
)

// What a wild animal makes of who's about (FIXES §71-81). It used to run
// from the player alone (and wolves) the moment they came within a fixed
// distance, and stand unconcerned until then; the villagers could walk
// through a herd.
//
// Now an animal notices anyone (any person, a rider, a dog, a wolf) from
// further off than it runs, and further still if they come running or
// riding; someone standing still or creeping gets much nearer. Noticed, it
// stops what it's doing and watches them, head up and turned their way; if
// they keep coming it goes (the nearer, the faster it decides), and if they
// stay where they are it settles again. Some individuals are bolder than
// others, and a bold one may come a little closer to see. A rabbit runs for
// its burrow and goes down it, coming up again when all is quiet. An animal
// grows used to the people it sees about its place who leave it be, and
// lets them nearer; one that was hurt or chased remembers (its caution,
// kept with its record). Familiarity isn't tameness: a rabbit used to you
// still runs if you run at it.

const (
	wsRelaxed = iota
	wsAlert
	wsCurious
	wsFlee
	wsHiding
)

var wildMoodNames = [...]string{"relaxed", "alert", "curious", "fleeing", "hiding"}

// wildBold: an animal's own nature, from the bold to the timid (0..1).
func wildBold(a *Actor) float64 {
	id := a.ID
	if a.Wild != nil && a.Wild.Rec != 0 {
		id = int(a.Wild.Rec)
	}
	return hash01(fmt.Sprintf("bold:%d", id))
}

// wildFamOf: how used an animal is to someone (0..1), from its record.
func (w *World) wildFamOf(a, by *Actor) float64 {
	if an := w.wildRec(a); an != nil {
		for _, f := range an.Fam {
			if f.Who == by.ID {
				return float64(f.Fam)
			}
		}
	}
	return 0
}

func (w *World) wildRec(a *Actor) *Animal {
	if a.Wild == nil || a.Wild.Rec == 0 || w.Eco == nil {
		return nil
	}
	return w.Eco.Animal(a.Wild.Rec)
}

// wildGrowUsed: someone about who leaves it be, it grows used to.
func (w *World) wildGrowUsed(a, by *Actor, amt float64) {
	an := w.wildRec(a)
	if an == nil {
		return
	}
	for i := range an.Fam {
		if an.Fam[i].Who == by.ID {
			an.Fam[i].Fam = float32(math.Max(0, math.Min(1, float64(an.Fam[i].Fam)+amt)))
			return
		}
	}
	if amt <= 0 {
		return
	}
	if len(an.Fam) >= 6 {
		an.Fam = an.Fam[1:]
	}
	an.Fam = append(an.Fam, birdFam{Who: by.ID, Fam: float32(amt)})
}

// wildReach: how far off someone puts it to flight: its kind's distance,
// by how they're moving, how used to them it is, how wary it's grown and
// its own nature.
func (w *World) wildReach(a, by *Actor, sp *wildSpecies) float64 {
	pace := moverPace(by)
	if by.Kind == KWolf {
		pace = 1.8
	}
	if by.Pet != nil {
		pace = 1.4 // a dog
	}
	ease := 1 - 0.55*w.wildFamOf(a, by)
	wary := 1 + 0.8*a.Wild.Wary
	nature := 0.8 + 0.4*(1-wildBold(a))
	return sp.Flee * pace * ease * wary * nature
}

// wildSense: the most alarming one about, and whether to run from them.
func (w *World) wildSense(a *Actor, sp *wildSpecies, dt float64) (*Actor, int) {
	wl := a.Wild
	if sp.Flee <= 0 {
		return nil, wsRelaxed
	}
	wl.senseT -= dt
	if wl.senseT > 0 && wl.Mood != wsFlee {
		if wl.Watch != nil && wl.Mood == wsAlert {
			return wl.Watch, wsAlert
		}
		return nil, wl.Mood
	}
	wl.senseT = 0.25
	var best *Actor
	bestR := math.MaxFloat64
	for _, b := range w.Actors {
		if b == a || b.Map != a.Map || b.Removed || b.CarriedBy != nil {
			continue
		}
		if b != w.Player && b.NPC == nil && b.Kind != KWolf && !(b.Pet != nil && b.Pet.Kind == PetDog) && b.Horse == nil {
			continue
		}
		if b.NPC != nil && b.NPC.Dead {
			continue
		}
		d := dist(a.X, a.Y, b.X, b.Y)
		if d > sp.Flee*4.5 {
			continue
		}
		reach := w.wildReach(a, b, sp)
		if r := d / reach; r < bestR {
			best, bestR = b, r
		}
	}
	// downwind of you, it smells you before it would see you
	if p := w.Player; best == nil && p != nil && !p.Removed && w.smeltBy(a, sp.Flee*(1+0.8*wl.Wary), wildNose[wl.Kind]) {
		best, bestR = p, 0.9
	}
	if best == nil {
		wl.Watch, wl.alertT = nil, 0
		if wl.Mood != wsHiding {
			wl.Mood = wsRelaxed
		}
		return nil, wl.Mood
	}
	d := dist(a.X, a.Y, best.X, best.Y)
	closing := wl.Watch == best && d < wl.lastD-2
	wl.lastD = d
	switch {
	case bestR < 1, best.Kind == KWolf && bestR < 1.6, closing && bestR < 1.5+0.15*wl.alertT:
		// near enough, or still coming after it's been seen: it goes
		wl.Mood = wsFlee
		wl.Watch = best
		w.wildGrowUsed(a, best, -0.05) // that was a fright
		return best, wsFlee
	case bestR < 2.4:
		if wl.Watch != best {
			wl.alertT = 0
		}
		wl.Watch = best
		wl.alertT += 0.25
		if wl.Mood != wsCurious {
			wl.Mood = wsAlert
		}
		// someone about who's leaving it be: it grows used to them
		if !best.Moving || moverPace(best) < 0.6 {
			w.wildGrowUsed(a, best, 0.0015)
		}
		return best, wl.Mood
	}
	wl.Watch, wl.alertT = nil, 0
	if wl.Mood != wsHiding {
		wl.Mood = wsRelaxed
	}
	return nil, wl.Mood
}

// wildMood: watching someone (still, head up, turned to them), or, for a
// bold one with someone keeping still, creeping a little closer to see.
// True while it's taken up with them.
func (w *World) wildMood(a *Actor, dt float64) bool {
	wl := a.Wild
	if wl.Watch == nil || wl.Mood != wsAlert && wl.Mood != wsCurious {
		return false
	}
	t := wl.Watch
	a.FaceToward(t.X, t.Y)
	wl.graze = false
	a.Moving = false
	sp := &wildSpeciesList[wl.Kind]
	if wl.Mood == wsAlert && wl.alertT > 4 && !t.Moving && wildBold(a) > 0.72 && wl.Kind != WildRabbit {
		wl.Mood = wsCurious // it's still there, and not doing anything: what is it?
	}
	if wl.Mood == wsCurious {
		d := dist(a.X, a.Y, t.X, t.Y)
		keep := w.wildReach(a, t, sp) * 1.35
		if t.Moving {
			wl.Mood = wsAlert
		} else if d > keep+4 {
			step := sp.Walk * 0.5 * dt
			dx, dy := t.X-a.X, t.Y-a.Y
			w.moveBy(a, dx/d*step, dy/d*step)
			a.Moving = true
		}
	}
	return true
}

// bolt: a rabbit runs for its burrow and goes down it. True if it's
// making for home (or has gone to ground).
func (w *World) bolt(a, from *Actor, sp *wildSpecies, dt float64) bool {
	wl := a.Wild
	if wl.Kind != WildRabbit || wl.Kept != 0 || wl.Led || !w.hasBurrow(a) {
		return false
	}
	hx, hy := wl.HomeX, wl.HomeY
	d := dist(a.X, a.Y, hx, hy)
	// only if home isn't toward whoever it's running from
	if dist(hx, hy, from.X, from.Y) < dist(a.X, a.Y, from.X, from.Y)*0.6 {
		return false
	}
	if d < 6 {
		w.goBelow(a)
		wl.underT = 40 + 60*(1-wildBold(a))
		return true
	}
	step := math.Min(d, wildSpeed(wl, sp.Run)*dt)
	ox, oy := a.X, a.Y
	w.moveBy(a, (hx-a.X)/d*step, (hy-a.Y)/d*step)
	if math.Hypot(a.X-ox, a.Y-oy) < step*0.3 {
		return false // blocked: run as it can
	}
	a.Moving = true
	a.Dir = dirFromVec(hx-ox, hy-oy)
	wl.runT += dt
	return true
}

// underground: a rabbit below; it comes up when it's had its time and
// nobody's close above, and spends the middle of the day and the dead of
// night below as rabbits do.
func (w *World) underground(a *Actor, dt float64) {
	wl := a.Wild
	a.Moving = false
	wl.underT -= dt
	if wl.underT > 0 || w.rabbitResting(a) {
		return
	}
	sp := &wildSpeciesList[wl.Kind]
	above := wl.below
	if above == nil {
		above = w.Over
	}
	for _, b := range w.Actors {
		if (b == w.Player || b.NPC != nil || b.Kind == KWolf) && b.Map == above && !b.Removed && dist(a.X, a.Y, b.X, b.Y) < sp.Flee*1.6 {
			wl.underT = 15 // someone still about: it waits
			return
		}
	}
	w.comeUp(a)
}

// goBelow: down the burrow. Below ground it's out of the world above
// altogether: nobody can see it, touch it, aim at it, trip over it or
// count it standing there; its record goes on as ever.
func (w *World) goBelow(a *Actor) {
	wl := a.Wild
	if wl.Under {
		return
	}
	wl.Under, wl.Mood, wl.Watch = true, wsHiding, nil
	wl.below = a.Map
	a.Moving = false
	a.Map = w.burrowMap()
}

// comeUp: out of the burrow again, where it went down.
func (w *World) comeUp(a *Actor) {
	wl := a.Wild
	if !wl.Under {
		return
	}
	m := wl.below
	if m == nil {
		m = w.Over
	}
	a.Map = m
	wl.Under, wl.Mood, wl.fleeT, wl.underT, wl.below = false, wsRelaxed, 0, 0, nil
}

// burrowMap: where an animal below ground is (no place anyone else can be).
func (w *World) burrowMap() *Map {
	if w.burrows == nil {
		// as big as the valley, so an animal below keeps its place in it
		W, H := 1, 1
		if w.Over != nil {
			W, H = w.Over.W, w.Over.H
		}
		w.burrows = NewMap("below", "Below ground", W, H, TDirt)
		w.burrows.Under = true
	}
	return w.burrows
}

// rabbitResting: the hours a rabbit spends below (each its own habit):
// the middle of the day and the dead of night, out at dawn and dusk.
func (w *World) rabbitResting(a *Actor) bool {
	if a.Wild == nil || a.Wild.Kind != WildRabbit {
		return false
	}
	h := w.Hour()
	j := (wildBold(a) - 0.5) * 2
	return h > 10.5+j && h < 15.5+j || h > 0.5+j && h < 4+j
}

// underground: down a burrow, out of sight and reach.
func underground(a *Actor) bool { return a.Wild != nil && a.Wild.Under }

// hasBurrow: a rabbit with a warren of its own to go down (one met out in
// the open with no home on record has nowhere to go to ground).
func (w *World) hasBurrow(a *Actor) bool {
	an := w.wildRec(a)
	if an == nil || an.Home == 0 || w.Eco == nil {
		return false
	}
	h := w.Eco.HomeOf(an.Home)
	return h != nil && h.Kind == HomeWarren && h.TX >= 0
}
