package game

import (
	"fmt"
	"math"
)

// Up on the family's mount with a parent (BIRTH §153, THE HUMAN EXPERIENCE
// §96–98). A household that has a riding animal of its own (a horse left
// to them, one bought from Gil) rides it when a day out takes them a good
// way from home: the parent walks the child to her, and a little one is
// lifted up in front, held in the crook of an arm, a bigger child given a
// hand up behind to hold on to their belt. Then they ride, at a walk and a
// trot (never a gallop with a child up), the mount slower and tiring the
// sooner for the two of them, and at the far end the parent gets down and
// lifts the child down, ties her up, and rides home again the same way. If
// she's not fit to carry two (no saddle, lame, blown, a pony with full
// bags, hungry and fractious) or the child isn't by them to lift, they walk.
// The child is the same child the whole way: you, if it's you, up on the
// saddle with them, going where they go until you're set down.

// familyMount: a riding animal of the parent's own (or their husband's or
// wife's), close by.
func (w *World) familyMount(par *Actor) *Actor {
	if par == nil || par.NPC == nil {
		return nil
	}
	if par.Riding != nil && par.Riding.Horse != nil {
		return par.Riding
	}
	owners := map[int]bool{par.ID: true}
	if sp := par.NPC.Spouse; sp != 0 {
		owners[sp] = true
	}
	var best *Actor
	for _, h := range w.Actors {
		if h.Horse == nil || h.Removed || h.Map != par.Map || !owners[h.Horse.Owner] || h.Horse.ForDay != 0 || h.Horse.Stabled {
			continue
		}
		if w.npcRider(h) != nil || w.Player != nil && w.Player.Riding == h {
			continue // someone's up on her
		}
		if d := dist(h.X, h.Y, par.X, par.Y); d < 30*TS && (best == nil || d < dist(best.X, best.Y, par.X, par.Y)) {
			best = h
		}
	}
	return best
}

// npcRider: a villager in this mount's saddle (not at a race or the lists).
func (w *World) npcRider(h *Actor) *Actor {
	for _, a := range w.Actors {
		if a.Riding == h && a.NPC != nil && !a.Removed {
			return a
		}
	}
	return nil
}

// childSmall: a child small enough to lift up in front (under six).
func (w *World) childSmall(c *Actor) bool {
	if c.P != nil {
		return w.ageYears(c)/growScale(c) < 6
	}
	return w.littleOne(c)
}

// fitForTwo: whether she'll carry the parent and this child, and why not.
func (w *World) fitForTwo(par, child, h *Actor) string {
	hs := h.Horse
	mk := mkOf(hs)
	switch {
	case w.canRide(h) != "":
		return w.canRide(h)
	case w.refusesRider(h) != "":
		return w.refusesRider(h)
	case !hs.Saddle:
		return "no saddle on her: not with a child"
	case hs.Lame > 0:
		return h.Name + " is lame"
	case hs.Tire >= 0.6:
		return h.Name + " is tired"
	case (hs.Kind == mPony || hs.Kind == mDonkey) && mountLoad(hs)*2 > mountCapacity(hs):
		return fmt.Sprintf("a %s with full bags won't carry two", mk.Name)
	case !w.childSmall(child) && !pillionRoom(hs, child):
		return "no room behind"
	}
	return ""
}

// outingMount: the family's mount, if the day out is far enough to ride
// and she's fit to carry them both.
func (w *World) outingMount(par, child *Actor, x, y float64) *Actor {
	if dist(par.X, par.Y, x, y) < 25*TS {
		return nil // near enough to walk
	}
	h := w.familyMount(par)
	if h == nil || w.fitForTwo(par, child, h) != "" {
		return nil
	}
	return h
}

// outingRide: to the mount, up with the child, and off.
func (w *World) outingRide(par, child, h *Actor, x, y float64) {
	m := w.outingMap(w.Outing)
	var steps []*Step
	if par.Riding != h {
		steps = append(steps, goTo(h.Map, h.X, h.Y+4), fxS(func(w *World, a *Actor) bool {
			w.upWithChild(a, child, h)
			return true // (if not, they walk)
		}))
	}
	steps = append(steps, goTo(m, x, y), fxS(func(w *World, a *Actor) bool {
		w.downWithChild(a, child)
		return true
	}))
	act := newAct(ActSocial, "outing: riding", steps...)
	act.Interruptible = false
	w.SetActivity(par, act)
}

// upWithChild: the parent swings up, and takes the child up too: a little
// one in front, held; a bigger one behind, holding on.
func (w *World) upWithChild(par, child, h *Actor) bool {
	if h.Removed || h.Map != par.Map || dist(h.X, h.Y, par.X, par.Y) > 2*TS || w.fitForTwo(par, child, h) != "" {
		return false
	}
	small := w.childSmall(child)
	held := child.CarriedBy == par
	near := child.Map == par.Map && dist(child.X, child.Y, par.X, par.Y) < 3*TS
	if !held && !near {
		par.Say(pickAmb(w, fmt.Sprintf("%s! Come here, I'll lift you up.", firstName(child.Name)), "Where's that child got to?"), 3)
		return false
	}
	if small && !held && !w.takeChild(par, child) {
		// a step or two off: they step across and scoop the child up
		child.X, child.Y = par.X, par.Y+4
		if !w.takeChild(par, child) {
			return false
		}
	}
	par.Riding = h
	h.Horse.Led = false
	h.X, h.Y, h.Dir = par.X, par.Y, par.Dir
	who := w.babyNameFor(child, par)
	if small {
		par.Say(pickAmb(w, "Up you come. Hold on to her mane.", "There. I've got you.", "Up we go!"), 3)
		if child == w.Player {
			w.Toast(fmt.Sprintf("%s lifts you up in front of them on %s, an arm round you, and you're away.", who, h.Name), 0xf0e0c0)
		}
	} else {
		par.Pillion, child.Behind = child, par
		child.behindT, child.behindAsk = 0, false
		child.Moving = false
		if child.NPC != nil {
			child.NPC.Act = nil
		}
		par.Say(pickAmb(w, "Up behind me. Hold on to my belt.", "Give me your hand. Up!", "Arms round me, and don't let go."), 3)
		if child == w.Player {
			w.Toast(fmt.Sprintf("%s gives you a hand up behind them on %s. You hold on to their belt.", who, h.Name), 0xf0e0c0)
		}
	}
	return true
}

// downWithChild: there: down, the child lifted down, and she's tied up
// where she stands to wait.
func (w *World) downWithChild(par, child *Actor) {
	h := par.Riding
	if h == nil {
		return
	}
	if par.Pillion != nil {
		w.LetDown(par, false)
	}
	par.Riding = nil
	h.Horse.HomeX, h.Horse.HomeY = h.X+18, h.Y // tied up here
	h.X = h.X + 18
	if child.CarriedBy == par && w.can(child, CapWalk) {
		w.SetDownLittle(par) // on their own feet again
	}
	if child == w.Player {
		w.Toast(fmt.Sprintf("%s gets down, lifts you down, and ties %s up.", w.babyNameFor(child, par), h.Name), 0xf0e0c0)
	}
}

// npcRidersTick: a mount under a villager goes where they go, and tires
// as she would under you, the more for a child up as well.
func (w *World) npcRidersTick(dt float64) {
	dm := w.gameMinutes(dt)
	for _, a := range w.Actors {
		h := a.Riding
		if a.NPC == nil || h == nil || h.Horse == nil || w.raceRidden(h) || w.tiltRidden(h) {
			continue
		}
		if a.Removed || a.KO || a.NPC.Dead || h.Removed || a.Sleeping {
			if a.Pillion != nil {
				w.LetDown(a, false)
			}
			a.Riding = nil
			continue
		}
		h.Map, h.X, h.Y, h.Dir, h.Moving = a.Map, a.X, a.Y, a.Dir, a.Moving
		hs := h.Horse
		if a.Moving {
			rate := 1 / mkOf(hs).Stamina
			if mountLoad(hs) > 0 {
				rate *= 1.3
			}
			hs.Tire = math.Min(1, hs.Tire+rate*passengerTire(a)*dm)
		} else {
			hs.Tire = math.Max(0, hs.Tire-dm/90)
		}
	}
}

// npcRidePace: how fast a villager goes in the saddle (a walk and a trot,
// never a gallop with a child up).
func (w *World) npcRidePace(a *Actor) float64 {
	h := a.Riding
	if h == nil || h.Horse == nil || w.raceRidden(h) || w.tiltRidden(h) {
		return 1
	}
	return w.mountPace(a, false) * passengerPace(a)
}

// upWithSomeone: the villager whose mount you're up on (behind them, or in
// their arms in the saddle), if any.
func upWithSomeone(a *Actor) *Actor {
	if b := a.Behind; b != nil && b.Riding != nil && b.NPC != nil {
		return b
	}
	if c := a.CarriedBy; c != nil && c.Riding != nil && c.NPC != nil {
		return c
	}
	return nil
}

// askToGetDown: a child up on a parent's mount asks to be let down. Where
// they're going, they will be; stopped, they lift you down.
func (w *World) askToGetDown(a, rider *Actor) {
	who := w.babyNameFor(a, rider)
	if rider.Moving {
		rider.Say(pickAmb(w, "Not yet. Hold on, we're nearly there.", "Sit tight. Not long now.", "Not while she's going!"), 3)
		return
	}
	if rider.Pillion == a {
		w.LetDown(rider, false)
	} else if a.CarriedBy == rider && w.can(a, CapWalk) {
		w.SetDownLittle(rider)
	} else {
		rider.Say("You stay with me.", 2.5)
		return
	}
	w.Toast(who+" lifts you down.", 0xf0e0c0)
}
