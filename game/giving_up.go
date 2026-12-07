package game

import "fmt"

// A child given up (NO PREDETERMINED LIFE §8, §28, and as asked: a parent
// giving up a newborn). Most parents keep and protect their children,
// whatever it costs them. But a mother left alone with a baby (no husband
// living, nobody of her own family to turn to) who has gone a whole season
// with next to no coin and nothing in the pantry may give the baby up:
// to a household that would take it, or to the chapel's door, where the
// priest takes in foundlings. She is still the child's mother, by blood and
// in her memory; the child is raised by whoever took them, and may one day
// learn where they came from. With nobody to take the baby, she keeps it.
//
// The chapel is also the house of last resort for any child left with
// nobody (family_care.go), if its priest is one who would.

// chapelFor: the chapel's priest, if they'd take this child in and know
// of them: a child brought to the door, or one whose parent's death has
// reached the chapel or who lives within earshot of it.
func (w *World) chapelFor(c *Actor) *Actor {
	pr := w.chapelKeeper()
	if pr == nil || !w.knowsChildAlone(pr, c) {
		return nil
	}
	return pr
}

// chapelKeeper: the priest at the chapel, if they'd take a child in.
func (w *World) chapelKeeper() *Actor {
	b := w.BuildingByKind(BChapel)
	if b == nil {
		return nil
	}
	for _, a := range w.Actors {
		n := a.NPC
		if n != nil && !n.Dead && !a.Removed && n.Away == "" && n.Role == RolePriest && n.Work == b && n.Tr.Generous >= 0.3 && n.Home != nil {
			return a
		}
	}
	return nil
}

// givingUpDay: a mother at the end of her means gives up her baby.
func (w *World) givingUpDay(alive []*Actor) {
	try := func(c *Actor) {
		if !w.careAge(c) {
			return
		}
		ps := w.parentIDs(c)
		var mother *Actor
		for _, id := range ps {
			a := w.actorByID(id)
			if a == nil || a.NPC == nil || a.NPC.Dead || a.Removed {
				continue
			}
			if mother != nil {
				return // two parents living: they manage together
			}
			mother = a
		}
		if mother == nil || mother.NPC.Spouse != 0 || mother.NPC.PoorDays < DaysPerYear/4 || mother.Coins >= 5 {
			return
		}
		if pan := w.pantryOf(mother.NPC.Home); pan != nil && foodIn(pan.Items) != INone {
			return // there's still food in the house
		}
		for _, k := range w.grownKin(mother) {
			if k.Coins >= 10 || k.NPC.Home != nil && k.NPC.Home != mother.NPC.Home {
				return // family to turn to
			}
		}
		taker := w.fosterer(c, alive)
		if taker == mother || taker != nil && taker.NPC.Home == mother.NPC.Home {
			taker = nil
		}
		if taker == nil {
			taker = w.chapelKeeper()
		}
		if taker == nil {
			return // nobody to give the baby to: she keeps them, and they manage as they can
		}
		w.giveUp(mother, c, taker)
	}
	for _, c := range alive {
		if c.NPC != nil && c.NPC.Guardian == 0 {
			try(c)
		}
	}
	if p := w.Player; p != nil && p.P != nil && bornInWorld(p) && p.P.Guardian == 0 {
		try(p)
	}
}

// giveUp: the baby goes to whoever will raise them.
func (w *World) giveUp(mother, c, taker *Actor) {
	where := taker.NPC.Home.Name
	if taker.NPC.Role == RolePriest {
		where = "the chapel door"
	}
	mother.NPC.Remember(w, MemGrief, c.ID, 1, "gave my baby up, with nothing left to feed them")
	mother.NPC.Emo.Sad = 1
	taker.NPC.Remember(w, MemChild, c.ID, 0.7, "took in a baby left at "+where)
	r := taker.NPC.R(c.ID)
	r.Family, r.Aff, r.Fam = true, 50, 60
	if c.P != nil {
		c.P.Origin = "given up"
		c.P.OriginAnon = taker.NPC.Role == RolePriest // left at the door: nobody saw whose
		w.takeInPlayer(taker)
		w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s, at the end of her means, left her baby at %s; %s took them in.", mother.Name, where, taker.Name), mother.ID, taker.ID, c.ID)
		return
	}
	c.NPC.Guardian = taker.ID
	w.MoveHouse(c, taker.NPC.Home)
	w.SetActivity(taker, w.planCarryHome(taker, c, taker.NPC.Home)) // they come for the baby and carry them home
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s, at the end of her means, left her baby %s at %s; %s took them in.", mother.Name, firstName(c.Name), where, taker.Name), mother.ID, taker.ID, c.ID)
}
