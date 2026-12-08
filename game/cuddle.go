package game

import (
	"math"
)

// Picking up the little ones. Grip (G) lifts a small animal or a small
// child into your arms, if they'll let you:
//
// Animals answer to how well they know you and what they are: your own
// cat or dog settles in your arms once it trusts you; a stray cat claws
// and bolts, a stray dog backs off growling, a hen flaps out of your
// hands, a wild rabbit kicks free, a duck won't be caught, and a hedgehog
// curls up (prickly, but you can carry it). A lamb or a kid can be lifted,
// and its mother bleats after you; take someone else's and they'll want
// it back.
//
// Children under six answer to who you are to them: your own come to you
// gladly; another's only if they know you well enough, or with their
// parent close by and trusting you, and the parent lets you. A child
// carried by someone familiar is comforted, and if tired falls asleep in
// your arms; with someone they don't know well, they fret. Carry a child
// out of sight of their parents and the parents come after you; take them
// off and it's treated as a child taken, with all that follows.
//
// Carrying slows you, takes both hands (no swinging a weapon or casting),
// and you can't climb or jump with someone in your arms. Grip again to
// set them down, where they carry on as before.
//
// Mothers and fathers carry their babies about the village themselves.

// littleOne: whether someone could be lifted into the arms.
func (w *World) littleOne(t *Actor) bool {
	switch {
	case t.Pet != nil:
		switch t.Pet.Kind {
		case PetCat, PetDog, PetFox, PetHen:
			return true
		case PetGoat, PetSheep:
			return t.Pet.young
		}
	case t.Wild != nil:
		k := t.Wild.Kind
		return k == WildRabbit || k == WildDuck || k == WildHedgehog
	case t.NPC != nil && isChild(t):
		return w.AgeOf(t) < 6
	}
	return false
}

// parentsOf: a child's living parents.
func (w *World) parentsOf(c *Actor) []*Actor {
	var out []*Actor
	if c.NPC == nil {
		return nil
	}
	for _, id := range c.NPC.Parents {
		if id == 0 {
			continue
		}
		if a := w.actorByID(id); a != nil && !a.Removed && (a.NPC == nil || !a.NPC.Dead) {
			out = append(out, a)
		}
	}
	if len(out) == 0 && c.NPC.Guardian != 0 {
		// no parent left: whoever took them in stands in their place
		if a := w.actorByID(c.NPC.Guardian); a != nil && !a.Removed && (a.NPC == nil || !a.NPC.Dead) {
			out = append(out, a)
		}
	}
	return out
}

// isMyChild: the player's own child.
func (w *World) isMyChild(a, c *Actor) bool {
	if c.NPC == nil {
		return false
	}
	for _, id := range c.NPC.Parents {
		if id == a.ID {
			return true
		}
	}
	return false
}

// LiftLittle: try to pick them up. The result, said.
func (w *World) LiftLittle(a, t *Actor) string {
	if a.Hauling != nil || a.CarryingActor != nil || t.CarriedBy != nil {
		return ""
	}
	if !w.littleOne(t) {
		return ""
	}
	if a.InTree != 0 || a.Swimming {
		return "Not from here."
	}
	if a.Riding != nil {
		return "Not from the saddle: get down, lift them, and get up again with them."
	}
	switch {
	case t.Pet != nil:
		pt := t.Pet
		mine := pt.Owner == a.ID
		if !mine || pt.Trust < 20 {
			switch pt.Kind {
			case PetCat, PetFox:
				a.HP = math.Max(1, a.HP-2)
				w.flee(t, a)
				return "It claws your hand and bolts."
			case PetDog:
				t.Say("Grrr...", 1.5)
				return "It backs away from you, growling."
			case PetHen:
				w.Emit(t.Map, PDust, t.X, t.Y-8, 6, 6, 0xf0e8d8)
				return "It flaps out of your hands in a burst of feathers."
			}
		}
		if (pt.Kind == PetSheep || pt.Kind == PetGoat) && pt.Owner != 0 && !mine {
			if o := w.actorByID(pt.Owner); o != nil && o.NPC != nil && o.Map == a.Map && dist(o.X, o.Y, a.X, a.Y) < 12*TS {
				o.Say("Oi! Mind that little one!", 2.5)
				o.NPC.R(a.ID).Aff -= 1
			}
		}
	case t.Wild != nil:
		switch t.Wild.Kind {
		case WildRabbit:
			w.flee(t, a)
			return "It kicks out of your hands and is gone."
		case WildDuck:
			w.flee(t, a)
			return "It won't be caught. A flurry of wings and it's away."
		case WildHedgehog:
			// curls up: prickly, but it can be carried
		}
	case t.NPC != nil:
		if !w.isMyChild(a, t) {
			r := t.NPC.R(a.ID)
			ok := r.Fam >= 50 && r.Aff >= 30
			for _, pa := range w.parentsOf(t) {
				if pa.Map == a.Map && dist(pa.X, pa.Y, a.X, a.Y) < 12*TS && pa.NPC != nil && pa.NPC.R(a.ID).Aff >= 40 && pa.NPC.R(a.ID).Fam >= 30 && !pa.Sleeping {
					ok = true
					pa.Say(pickAmb(w, "Mind her head!", "Go on, then.", "Careful, now."), 2.5)
				}
			}
			if !ok {
				t.Say(pickAmb(w, "*hides behind their hands*", "No!", "*backs away*"), 2)
				return firstName(t.Name) + " shrinks away from you. Not someone they know well enough."
			}
		}
	}
	w.StandUp(t)
	a.CarryingActor = t
	t.CarriedBy = a
	t.Cuddled = true
	if a == w.Player && (t.Pet != nil || t.Wild != nil) {
		w.hobby("animals", 0.5) // (BIRTH §111)
	}
	if t.NPC != nil {
		t.NPC.Act = nil
	}
	a.Hauling = nil
	if t.Wild != nil && t.Wild.Kind == WildHedgehog {
		return "It curls into a prickly ball in your hands."
	}
	if t.NPC != nil {
		return "You lift " + firstName(t.Name) + " up into your arms."
	}
	return "You pick it up. It settles in your arms."
}

// SetDownLittle: back on their feet, carrying on as before.
func (w *World) SetDownLittle(a *Actor) {
	t := a.CarryingActor
	if t == nil || !t.Cuddled {
		return
	}
	a.CarryingActor = nil
	t.CarriedBy = nil
	t.Cuddled = false
	fx, fy := dirVec(a.Dir)
	t.X, t.Y, t.Map = a.X+fx*14, a.Y+fy*10, a.Map
	if !a.Map.Walkable(int(t.X)/TS, int(t.Y)/TS) {
		t.X, t.Y = a.X, a.Y
	}
	if t.NPC != nil {
		t.Sleeping = false
		t.NPC.Act = nil
		t.NPC.taken = 0
	}
	if t.Pet != nil {
		t.Pet.HomeX, t.Pet.HomeY = t.X, t.Y // it starts again from here
	}
}

// flee: an animal bolts from someone.
func (w *World) flee(t, from *Actor) {
	if t.Wild != nil {
		t.Wild.fleeT = 3
		t.Wild.from = from
	}
	if t.Pet != nil {
		ang := math.Atan2(t.Y-from.Y, t.X-from.X)
		nx, ny := t.X+math.Cos(ang)*2*TS, t.Y+math.Sin(ang)*2*TS
		if t.Map.Walkable(int(nx)/TS, int(ny)/TS) {
			t.X, t.Y = nx, ny
		}
	}
}

// cuddleTick (each game minute): how a carried child is, the lamb's
// mother, and whether the parents know where their child is.
func (w *World) cuddleTick() {
	for _, a := range w.Actors {
		t := a.CarryingActor
		if t == nil || !t.Cuddled {
			continue
		}
		if t.NPC != nil {
			n := t.NPC
			r := n.R(a.ID)
			familiar := w.isMyChild(a, t) || r.Fam >= 50
			if familiar {
				n.Needs[NComfort] = math.Min(100, n.Needs[NComfort]+2)
				if n.Needs[NEnergy] < 40 && !t.Sleeping {
					t.Sleeping = true // dozes off in your arms
				}
			} else if t.BubbleT <= 0 && w.amb().Chance(0.2) {
				t.Say(pickAmb(w, "*whimpers*", "I want Mum...", "*fretting*"), 2.5)
				n.Emo.Fear = math.Min(1, n.Emo.Fear+0.05)
			}
			if a == w.Player && !w.isMyChild(a, t) {
				w.childAway(a, t)
			}
		}
		if t.Pet != nil && t.Pet.young {
			if h := w.herd(t.Pet.LID); h != nil && h.Mother != 0 {
				for _, m := range w.Actors {
					if m.Pet != nil && m.Pet.LID == h.Mother && !m.Removed && m.Map == a.Map && dist(m.X, m.Y, a.X, a.Y) < 14*TS {
						if m.BubbleT <= 0 && w.amb().Chance(0.3) {
							m.Say("Baa-aa!", 1.5)
						}
						// she follows her lamb
						ang := math.Atan2(a.Y-m.Y, a.X-m.X)
						if d := dist(m.X, m.Y, a.X, a.Y); d > 2*TS {
							nx, ny := m.X+math.Cos(ang)*TS, m.Y+math.Sin(ang)*TS
							if m.Map.Walkable(int(nx)/TS, int(ny)/TS) {
								m.X, m.Y = nx, ny
							}
						}
					}
				}
			}
		}
	}
	w.parentsCarryBabies()
}

// childAway: a child carried off from their parents. Out of their sight
// they come looking; taken off altogether, it's a child taken.
func (w *World) childAway(a, c *Actor) {
	parents := w.parentsOf(c)
	if len(parents) == 0 {
		return
	}
	near := math.Inf(1)
	for _, pa := range parents {
		if pa.Map == a.Map {
			near = math.Min(near, dist(pa.X, pa.Y, a.X, a.Y))
		}
	}
	n := c.NPC
	switch {
	case near > 30*TS && n.taken < 2:
		n.taken = 2
		w.CrimeEventVictim(a, CrimeKidnap, c)
		for _, pa := range parents {
			if pa.NPC != nil {
				pa.NPC.R(a.ID).Aff -= 30
				pa.NPC.Emo.Fear = math.Min(1, pa.NPC.Emo.Fear+0.6)
				pa.NPC.Remember(w, MemThreat, a.ID, 0.9, "took "+firstName(c.Name)+" away")
			}
		}
		w.Toast(firstName(c.Name)+"'s family have raised the alarm: their child is missing.", 0xff9a7a)
	case near > 18*TS && n.taken < 1:
		n.taken = 1
		for _, pa := range parents {
			if pa.NPC == nil {
				continue
			}
			pa.NPC.R(a.ID).Aff -= 8
			pa.Say("Where are you taking "+firstName(c.Name)+"? Bring them back!", 3)
			if pa.Map == a.Map && !pa.Sleeping {
				w.SetActivity(pa, newAct(ActRespond, "after their child", goTo(a.Map, a.X, a.Y)))
			}
		}
		w.Toast(firstName(c.Name)+"'s parents can't see their child. They're coming after you.", 0xffc080)
	}
}

// parentsCarryBabies: a baby goes about in a parent's arms, and is set
// down when the parent sleeps or works.
func (w *World) parentsCarryBabies() {
	for _, c := range w.Actors {
		if c.NPC == nil || c.Removed || c.NPC.Dead || !isChild(c) || w.AgeOf(c) >= 2 {
			continue
		}
		if c.CarriedBy != nil {
			pa := c.CarriedBy
			if pa.NPC != nil && (pa.Sleeping || pa.NPC.Act != nil && pa.NPC.Act.Kind == ActWork) {
				w.SetDownLittle(pa) // into the cradle, or by them at work
			}
			continue
		}
		for _, pa := range w.parentsOf(c) {
			if pa.NPC == nil || pa.Sleeping || pa.CarryingActor != nil || pa.Hauling != nil || pa.Map != c.Map || dist(pa.X, pa.Y, c.X, c.Y) > 3*TS {
				continue
			}
			if pa.NPC.Act != nil && pa.NPC.Act.Kind == ActWork {
				continue
			}
			pa.CarryingActor = c
			c.CarriedBy = pa
			c.Cuddled = true
			c.NPC.Act = nil
			break
		}
	}
}

// carryingLittle: someone small in your arms (both hands full).
func carryingLittle(a *Actor) bool { return a.CarryingActor != nil && a.CarryingActor.Cuddled }

// littleAhead: a small animal or child in front of you, within reach.
func (w *World) littleAhead(a *Actor) *Actor {
	fx, fy := dirVec(a.Dir)
	px, py := a.X+fx*18, a.Y+fy*14
	var best *Actor
	bd := 30.0
	for _, t := range w.Actors {
		if t == a || t.Map != a.Map || t.Removed || t.KO || t.CarriedBy != nil || !w.littleOne(t) {
			continue
		}
		if d := dist(px, py, t.X, t.Y); d < bd {
			best, bd = t, d
		}
	}
	return best
}

// littleName: what to call them in a hint.
func littleName(t *Actor) string {
	switch {
	case t.NPC != nil:
		return firstName(t.Name)
	case t.Pet != nil && t.Pet.PetName != "":
		return t.Pet.PetName
	case t.Pet != nil:
		return "the " + t.Pet.species().Noun
	case t.Wild != nil:
		return "the " + wildSpeciesList[t.Wild.Kind].Noun
	}
	return "them"
}
