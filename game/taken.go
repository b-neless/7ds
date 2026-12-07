package game

import (
	"fmt"
	"math"
)

// A child taken (NO PREDETERMINED LIFE §14–§19, §23, §102; asked for in
// chat). Abstract and non-graphic: nothing happens to the child but being
// kept from home. It comes only from a real person in real straits: someone
// grown, hard by nature (neither pious nor generous, short-tempered), poor
// for a whole year, with no children of their own, a place to keep a child
// out of sight (an empty house, or their own if they live alone), and a
// family nearby with coin and a child of three to twelve out playing on
// their own. Even then it's a small chance on any day. Most villages never
// see it.
//
// What follows isn't settled in advance:
//
//   - the family misses the child by nightfall and raises the alarm; the
//     warden searches, house by house, and may find them, and the taker
//     goes to the cells;
//   - the taker sends word asking coin for the child's return; a family
//     that has it may pay, and the child comes home;
//   - the taker may come to regret it and let the child go;
//   - or, after days with none of that, the taker may leave the valley with
//     the child, who is then missing to their family and raised far away.
//
// The child stays who they are throughout (name, parents, memories,
// potential); only where they are and who keeps them changes.

// heldOf: a child's held state, player or villager.
func heldOf(c *Actor) **HeldChild {
	if c.P != nil {
		return &c.P.Held
	}
	return &c.NPC.Held
}

// HeldChild: a child kept from home.
type HeldChild struct {
	By     int // the taker
	Since  int // the day
	Where  int // building ID +1
	Demand int // coin asked for their return (0 until word is sent)
	Missed bool
}

// takenDay: the chance of a taking, and the days of those held.
func (w *World) takenDay(alive []*Actor) {
	for _, c := range alive {
		if c.NPC != nil && c.NPC.Held != nil {
			w.heldDay(c)
		}
	}
	if p := w.Player; p != nil && p.P != nil && p.P.Held != nil {
		w.heldDay(p)
	}
	today := w.dayIndex()
	for _, t := range alive {
		n := t.NPC
		if n == nil || isChild(t) || n.Holding != 0 || n.Jailed || n.Away != "" || n.PoorDays < DaysPerYear || len(n.Children) > 0 {
			continue
		}
		if n.Tr.Pious > 0.3 || n.Tr.Generous > 0.3 || n.Tr.Temper < 0.5 {
			continue
		}
		if hash01(fmt.Sprintf("take:%d:%d", t.ID, today)) >= 0.004 {
			continue
		}
		place := w.hidingPlace(t)
		if place == nil {
			continue
		}
		if c := w.childToTake(t, alive); c != nil {
			w.carryOffChild(t, c, place)
			return // one at most, on any day
		}
	}
}

// hidingPlace: an empty house, or the taker's own if they live alone.
func (w *World) hidingPlace(t *Actor) *Building {
	if h := t.NPC.Home; h != nil && isDwelling(h) && len(h.Residents) == 1 {
		return h
	}
	for _, b := range w.Buildings {
		if isDwelling(b) && len(b.Residents) == 0 && !b.Locked && !w.houseSpoken(b) {
			return b
		}
	}
	return nil
}

// childToTake: a child of three to twelve, of a family with coin, out on
// their own: no grown person within a few strides.
func (w *World) childToTake(t *Actor, alive []*Actor) *Actor {
	kids := alive
	if p := w.Player; p != nil && p.P != nil && bornInWorld(p) && w.isMinor(p) && p.P.Away == "" && p.P.Journey == nil {
		kids = append(append([]*Actor(nil), alive...), p) // you, as any child
	}
	for _, c := range kids {
		if !isChild(c) && c.P == nil || *heldOf(c) != nil || c.CarriedBy != nil || w.ageYears(c) < 3 || w.ageYears(c) > 12 || c.Map == nil || c.Map.Indoor {
			continue
		}
		coin := 0
		for _, pid := range w.parentIDs(c) {
			if pa := w.actorByID(pid); pa != nil && pa.NPC != nil && !pa.NPC.Dead {
				coin += pa.Coins
			}
		}
		if coin < 150 {
			continue
		}
		watched := false
		for _, o := range alive {
			if o != c && o != t && !isChild(o) && o.Map == c.Map && dist(o.X, o.Y, c.X, c.Y) < 6*TS {
				watched = true
				break
			}
		}
		if !watched {
			return c
		}
	}
	return nil
}

// carryOffChild: the child is taken to the hiding place.
func (w *World) carryOffChild(t, c *Actor, place *Building) {
	*heldOf(c) = &HeldChild{By: t.ID, Since: w.dayIndex(), Where: place.ID + 1}
	t.NPC.Holding = c.ID
	x, y := place.Center()
	w.Teleport(c, place.Map, x, y)
	if c.P != nil {
		w.Message("Taken", fmt.Sprintf("%s catches hold of you in the lane, hushes you, and takes you to %s, and won't let you go home.", t.Name, place.Name))
	} else {
		c.NPC.Act, c.Path = nil, nil
		c.NPC.Remember(w, MemThreat, t.ID, 1, "taken from the lane by "+firstName(t.Name)+" and kept in "+place.Name)
		c.NPC.Emo.Fear = 1
	}
	w.ChronicleKind(HCrime, 2, fmt.Sprintf("%s took %s, a child, and kept them hidden in %s.", t.Name, c.Name, place.Name), t.ID, c.ID)
}

// heldDay: a day held, and whatever it brings.
func (w *World) heldDay(c *Actor) {
	h := *heldOf(c)
	t := w.actorByID(h.By)
	today := w.dayIndex()
	key := fmt.Sprintf("held:%d:%d", c.ID, today)
	if t == nil || t.NPC == nil || t.NPC.Dead || t.NPC.Jailed {
		w.releaseChild(c, "with nobody keeping them any more, found their own way home")
		return
	}
	// the family misses them by nightfall
	if !h.Missed {
		h.Missed = true
		for _, pid := range w.parentIDs(c) {
			if pa := w.actorByID(pid); pa != nil && pa.NPC != nil && !pa.NPC.Dead {
				pa.NPC.Remember(w, MemGrief, c.ID, 1, firstName(c.Name)+" didn't come home")
				pa.NPC.Emo.Fear = 1
			}
		}
		w.ChronicleKind(HGeneral, 2, fmt.Sprintf("%s didn't come home; the warden is searching.", c.Name), c.ID)
		return
	}
	// the warden searches, house by house
	if wd := w.wardenOnDuty(); wd != nil && hash01(key+":search") < 0.15 {
		w.imprison(t, 30)
		t.NPC.Holding = 0
		wd.NPC.Remember(w, MemHelped, c.ID, 0.8, "found "+firstName(c.Name)+" hidden and brought them home")
		w.releaseChild(c, "was found by "+wd.Name+", searching house by house, and brought home; "+t.Name+" went to the cells")
		return
	}
	// word asking coin, and a family that can pay may
	if h.Demand == 0 && today-h.Since >= 2 {
		h.Demand = 50 + int(hash01(key+":ask")*100)
		w.ChronicleKind(HCrime, 1, fmt.Sprintf("Word came to %s's family asking %d coins for their return.", c.Name, h.Demand), c.ID)
	} else if h.Demand > 0 {
		var payers []*Actor
		coin := 0
		for _, pid := range w.parentIDs(c) {
			if pa := w.actorByID(pid); pa != nil && pa.NPC != nil && !pa.NPC.Dead {
				payers = append(payers, pa)
				coin += pa.Coins
			}
		}
		if coin >= h.Demand && hash01(key+":pay") < 0.5 {
			left := h.Demand
			for _, pa := range payers {
				give := min(left, pa.Coins)
				pa.Coins -= give
				left -= give
			}
			t.Coins += h.Demand
			t.NPC.Holding = 0
			w.releaseChild(c, fmt.Sprintf("came home: their family paid %d coins", h.Demand))
			return
		}
	}
	// regret
	soft := t.NPC.Tr.Cheer + t.NPC.Tr.Pious + t.NPC.Tr.Generous
	if hash01(key+":regret") < 0.02+0.04*soft {
		t.NPC.Holding = 0
		t.NPC.Remember(w, MemGrief, c.ID, 0.8, "let "+firstName(c.Name)+" go, ashamed")
		w.releaseChild(c, "was let go at the chapel door at first light: "+t.Name+" couldn't go on with it")
		return
	}
	// or away with them (not yet for you: your life goes on in the valley)
	if c.NPC != nil && today-h.Since >= 10 && hash01(key+":away") < 0.05 {
		w.takenAway(t, c)
	}
}

// wardenOnDuty: a warden in the valley, free to search.
func (w *World) wardenOnDuty() *Actor {
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Away == "" && !a.NPC.Jailed && a.NPC.Role == RoleWarden {
			return a
		}
	}
	return nil
}

// releaseChild: home again.
func (w *World) releaseChild(c *Actor, how string) {
	h := *heldOf(c)
	*heldOf(c) = nil
	if t := w.actorByID(h.By); t != nil && t.NPC != nil && t.NPC.Holding == c.ID {
		t.NPC.Holding = 0
	}
	if home := w.homeOfChild(c); home != nil && len(home.Doors) > 0 {
		dx, dy := home.DoorTile(0)
		w.Teleport(c, home.Map, float64(dx)*TS+TS/2, float64(dy+1)*TS+TS/2)
	}
	days := w.dayIndex() - h.Since
	if c.P != nil {
		w.Message("Home", fmt.Sprintf("After %d days kept from home: you %s.", days, how))
	} else {
		c.NPC.Act, c.Path = nil, nil
		c.NPC.Remember(w, MemRescued, 0, 1, "came home after "+itoa(days)+" days kept from it")
		c.NPC.Emo.Fear = math.Max(0, c.NPC.Emo.Fear-0.5)
	}
	for _, pid := range w.parentIDs(c) {
		if pa := w.actorByID(pid); pa != nil && pa.NPC != nil && !pa.NPC.Dead {
			pa.NPC.Remember(w, MemRescued, c.ID, 1, firstName(c.Name)+" came home")
			pa.NPC.Emo.Fear = 0
		}
	}
	w.ChronicleKind(HGeneral, 2, fmt.Sprintf("%s %s.", c.Name, how), c.ID)
}

// takenAway: the taker leaves the valley with the child, who is missing to
// their family from then on, and raised far off.
func (w *World) takenAway(t, c *Actor) {
	place := "the far side of the mountains"
	if w.Realm != nil {
		for _, s := range w.Realm.Settlements {
			if !s.Home && !s.Abandoned {
				place = s.Name
				break
			}
		}
	}
	c.NPC.Held = nil
	t.NPC.Holding = 0
	c.NPC.Guardian = t.ID // who raises them now, by no right
	w.leaveHome(c)
	c.NPC.Missing = &Missing{Since: w.dayIndex(), Where: "taken by " + t.Name, Story: "taken to " + place + " by " + t.Name + " and raised there", Alive: true}
	w.MoveAway(t, place)
	c.Removed = true
	c.NPC.Away = place
	w.ChronicleKind(HCrime, 3, fmt.Sprintf("%s left the valley, and %s was never brought home.", t.Name, c.Name), t.ID, c.ID)
}

// heldPlayerTick: held, you can't simply walk out: your taker, awake and
// near, catches you at the door. Asleep or away, you can slip out and run.
func (w *World) heldPlayerTick() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Held == nil {
		return
	}
	h := p.P.Held
	if h.Where < 1 || h.Where > len(w.Buildings) {
		return
	}
	place := w.Buildings[h.Where-1]
	if p.Map == place.Map && w.BuildingAt(p.Map, p.X, p.Y) == place {
		return // still inside
	}
	t := w.actorByID(h.By)
	if t != nil && t.NPC != nil && !t.Sleeping && !t.Removed && t.Map == place.Map && dist2b(t, place) < 10*TS {
		x, y := place.Center()
		w.Teleport(p, place.Map, x, y)
		w.Toast(firstName(t.Name)+" catches you at the door and pulls you back in.", 0xffb0a0)
		return
	}
	who := "nobody watching"
	if t != nil {
		who = firstName(t.Name) + " asleep"
		if !t.Sleeping {
			who = firstName(t.Name) + " away"
		}
	}
	p.P.Held = nil
	if t != nil && t.NPC != nil {
		t.NPC.Holding = 0
	}
	w.Message("Free", "With "+who+", you slip out and run. Home is that way.")
	w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s slipped away from %s and ran home.", p.Name, place.Name), p.ID)
}
