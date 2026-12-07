package game

import (
	"fmt"
	"math"
)

// Riding with a little one (BIRTH §153, THE HUMAN EXPERIENCE §96–98): a
// grown rider may take a small child (or a cat, or a hen) up in front of
// them, held in the crook of one arm, the reins in the other hand. The
// child is the same person the whole way, still in your arms when you get
// down. What the mount can take depends on what it is and how it is:
//
//   - any of them takes a rider and a little one (a child small enough to
//     lift, under six), but a pony or a donkey, being smaller, not with
//     her bags more than half full as well;
//   - only in a saddle (bareback, there's nothing to hold a child against)
//     and never on a lame or blown animal;
//   - the second rider's weight slows her a little and tires her sooner;
//   - you keep her to a walk and a trot: no galloping with a little one;
//   - if she shies at a wolf you feel it coming and slide down holding them
//     tight, rather than being thrown with a child in your arms.

// rideWithLittle: whether you can get up with what's in your arms, and why
// not (empty when you can, or when your arms are empty).
func (w *World) rideWithLittle(p, h *Actor) string {
	c := p.CarryingActor
	if c == nil {
		return ""
	}
	hs := h.Horse
	mk := mkOf(hs)
	name := littleName(c)
	switch {
	case c.NPC != nil && (hs.Kind == mPony || hs.Kind == mDonkey) && mountLoad(hs)*2 > mountCapacity(hs):
		return fmt.Sprintf("A %s carrying you, %s and full bags is too much for her. Lighten the bags first.", mk.Name, firstName(c.Name))
	case !hs.Saddle:
		return "Not bareback with " + name + " in your arms: there's nothing to hold them against. Saddle her first."
	case hs.Lame > 0:
		return h.Name + " is lame. She can't carry two."
	case hs.Tire >= 0.6:
		return h.Name + " is tired already. Let her rest before she carries two."
	}
	return ""
}

// passengerPace and passengerTire: a child's weight up in front.
func passengerPace(p *Actor) float64 {
	v := 1.0
	if carryingLittle(p) && p.CarryingActor.NPC != nil {
		v *= 0.92
	}
	if t := p.Pillion; t != nil {
		if isChild(t) {
			v *= 0.92
		} else {
			v *= 0.85 // a grown passenger
		}
	}
	return v
}

func passengerTire(p *Actor) float64 {
	v := 1.0
	if carryingLittle(p) && p.CarryingActor.NPC != nil {
		v *= 1.25
	}
	if t := p.Pillion; t != nil {
		if isChild(t) {
			v *= 1.25
		} else {
			v *= 1.6
		}
	}
	return v
}

// childAboard: a child in your arms or up behind you: no galloping.
func childAboard(p *Actor) bool {
	return carryingLittle(p) || p.Pillion != nil && isChild(p.Pillion)
}

// Riding two up (THE HUMAN EXPERIENCE §96–98, BIRTH §153): someone up
// behind you, holding on. Offered on foot with your mount by you; they say
// yes or no as they would (a child only with their parent's leave, or if
// they're yours). A horse or a mule takes a grown passenger, a pony or a
// donkey only a child. Two up she's slower and tires sooner, more for a
// grown passenger; with a child behind you don't gallop. You let them down
// with [G], or getting down yourself; after a few hours they ask, and get
// down at the next stop. A fright: a child behind slides down with you; a
// grown passenger is thrown as you are.

// pillionRoom: whether this mount takes this passenger behind a rider.
func pillionRoom(hs *Horse, t *Actor) bool {
	if hs.Kind == mPony || hs.Kind == mDonkey {
		return isChild(t)
	}
	return true
}

// rideOptions: the talk wheel's offer of a ride.
func (w *World) rideOptions(t *Actor) []wheelOpt {
	p := w.Player
	h := w.myHorse()
	if p.Riding != nil || h == nil || h.Map != p.Map || dist(h.X, h.Y, p.X, p.Y) > 3*TS || t.NPC == nil || t.Behind != nil || w.littleOne(t) {
		return nil
	}
	return []wheelOpt{{"Offer " + firstName(t.Name) + " a ride on " + h.Name, func() string { return w.OfferRide(p, t) }}}
}

// OfferRide: up behind you, if they'll come and she can take them.
func (w *World) OfferRide(p, t *Actor) string {
	h := w.myHorse()
	if h == nil || h.Map != p.Map || dist(h.X, h.Y, p.X, p.Y) > 3*TS {
		return "Your mount isn't here."
	}
	hs := h.Horse
	mk := mkOf(hs)
	n := t.NPC
	r := n.R(p.ID)
	switch {
	case p.CarryingActor != nil || p.Hauling != nil:
		return "Not with your arms full."
	case !pillionRoom(hs, t):
		return fmt.Sprintf("A %s won't carry two grown people.", mk.Name)
	case !hs.Saddle:
		return "Two up bareback? Saddle her first."
	case hs.Lame > 0:
		return h.Name + " is lame. She can't carry two."
	case hs.Tire >= 0.6:
		return h.Name + " is tired already. Let her rest before she carries two."
	case (hs.Kind == mPony || hs.Kind == mDonkey) && mountLoad(hs)*2 > mountCapacity(hs):
		return fmt.Sprintf("A %s with full bags and two riders? Lighten the bags first.", mk.Name)
	case t.KO || t.Sleeping || t.Restrained || n.Jailed:
		return firstName(t.Name) + " can't come."
	}
	if isChild(t) && !w.isMyChild(p, t) {
		// a child goes nowhere on a horse with you without their parent's say
		leave := false
		for _, pa := range w.parentsOf(t) {
			if pa.Map == p.Map && dist(pa.X, pa.Y, p.X, p.Y) < 12*TS && pa.NPC != nil && !pa.Sleeping && pa.NPC.R(p.ID).Aff >= 40 && pa.NPC.R(p.ID).Fam >= 30 {
				leave = true
				pa.Say(pickAmb(w, "Hold on tight, mind.", "Go on, then. Not too fast!", "Bring them straight back."), 2.5)
			}
		}
		if !leave {
			return firstName(t.Name) + " looks round for their mother or father. Not without their say-so."
		}
	} else if !isChild(t) {
		switch {
		case r.Aff < 25 || r.Fam < 20:
			return firstName(t.Name) + ": \"Thank you, but no. I'll walk.\""
		case n.Act != nil && n.Act.Kind == ActWork && t.NPC.Injured == false:
			return firstName(t.Name) + ": \"I'm in the middle of my work. Another time.\""
		}
	}
	w.StandUp(t)
	if msg := w.Mount(p, h); p.Riding != h {
		return msg
	}
	p.Pillion, t.Behind = t, p
	t.behindT, t.behindAsk = 0, false
	n.Act = nil
	t.Moving = false
	w.pillionTick(0)
	if isChild(t) {
		t.Say(pickAmb(w, "*grins and grabs your belt*", "We're so high up!", "*holds on tight*"), 3)
	} else {
		t.Say(pickAmb(w, "Kind of you.", "*takes your hand and swings up behind you*", "Don't you dare gallop."), 3)
	}
	return "You get up and give " + firstName(t.Name) + " a hand up behind you."
}

// LetDown: the passenger gets down beside you, thanks you, and goes on
// with their day. Thrown: they come off as you do.
func (w *World) LetDown(a *Actor, thrown bool) string {
	t := a.Pillion
	if t == nil {
		return ""
	}
	a.Pillion, t.Behind = nil, nil
	dx, dy := dirVec(a.Dir)
	for _, side := range []float64{-1, 1} {
		tx, ty := a.X+dy*18*side, a.Y-dx*12*side
		if a.Map.Walkable(int(tx)/TS, int(ty)/TS) {
			t.X, t.Y = tx, ty
			break
		}
	}
	t.Map = a.Map
	t.Moving = false
	if t.NPC != nil {
		t.NPC.Act = nil // back to their own day
	}
	if thrown && !isChild(t) {
		t.HP = math.Max(1, t.HP-5)
		t.Cb.Stun = math.Max(t.Cb.Stun, 1)
		t.Say(pickAmb(w, "Ow!", "*picks themselves up, winded*"), 2.5)
		return firstName(t.Name) + " comes off too."
	}
	if t.NPC != nil && a == w.Player {
		r := t.NPC.R(a.ID)
		if t.behindT >= 5 {
			r.Aff = math.Min(100, r.Aff+3) // a kindness, remembered
			r.Fam = math.Min(100, r.Fam+2)
		}
		t.Say(pickAmb(w, "Thank you for the ride!", "*slides down* That was grand.", "My thanks."), 2.5)
	}
	return "You let " + firstName(t.Name) + " down."
}

// pillionTick: the passenger stays up behind their rider, and after a few
// hours asks to get down.
func (w *World) pillionTick(dt float64) {
	dm := w.gameMinutes(dt)
	for _, a := range w.Actors {
		t := a.Pillion
		if t == nil {
			continue
		}
		if a.Riding == nil || t.Removed || t.KO || t.Behind != a || a.Removed {
			w.LetDown(a, false)
			continue
		}
		dx, dy := dirVec(a.Dir)
		t.X, t.Y, t.Map = a.X-dx*6, a.Y-dy*4, a.Map
		if dy == 0 {
			t.Y -= 0.6 // side on: just behind the rider, not in them
		}
		t.Dir, t.Moving, t.AnimT = a.Dir, a.Moving, a.AnimT
		t.behindT += dm
		if t.behindT > 180 && !t.behindAsk {
			t.behindAsk = true
			t.Say(pickAmb(w, "Could you let me down soon? I ought to get back.", "I should be getting home."), 3.5)
		}
		if t.behindAsk && !a.Moving && t.behindT > 181 && a.Riding.Horse.balkT <= 0 {
			if msg := w.LetDown(a, false); a == w.Player && msg != "" {
				w.Toast(firstName(t.Name)+" gets down here.", 0xe0e0e0)
			}
		}
	}
}

// mountUnder: the animal someone sits on, in the saddle or up behind it.
func mountUnder(a *Actor) *Actor {
	if a.Riding != nil {
		return a.Riding
	}
	if b := a.Behind; b != nil && b.Riding != nil && b.Riding.Horse != nil {
		return b.Riding
	}
	return nil
}
