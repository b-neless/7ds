package game

import "fmt"

// The village goes after a dangerous animal loose from a pen (ZOO §community
// response). When a boar or a wolf gets out, the Wardens don't wait for it
// to gore someone: each day from mid-morning to dusk they go out after it,
// with a woodcutter or a hunter if there's one about. If it's about the
// valley's fields where they can find it, they go to it and kill it there;
// if it's gone off into the country, each day out they may find its track
// and run it down, or not. After three days they give it up for gone wild.
// It goes on the notice board either way, and the owner hears.

// LooseHunt: one under way.
type LooseHunt struct {
	Rec   int32 // the animal
	Kind  string
	Owner int
	Day   int // when it got out
	Done  bool
}

// beginHunt: a dangerous animal's out: the Wardens will go after it.
func (w *World) beginHunt(an *Animal, owner int) {
	sp := Species[an.Sp]
	for _, h := range w.Hunts {
		if h.Rec == an.ID && !h.Done {
			return
		}
	}
	w.Hunts = append(w.Hunts, &LooseHunt{Rec: an.ID, Kind: sp.Key, Owner: owner, Day: w.dayIndex()})
}

// hunters: the Wardens, and a woodcutter or hunter, awake and about.
func (w *World) hunters() []*Actor {
	var out []*Actor
	extra := 0
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || n.Away != "" || n.Jailed || a.Sleeping || n.Injured || isChild(a) || n.Region != "" {
			continue
		}
		switch {
		case n.Role == RoleWarden:
			out = append(out, a)
		case (n.Role == RoleWoodcutter || n.Occupation == "hunter") && extra == 0:
			out = append(out, a)
			extra++
		}
	}
	return out
}

// loosePrey: the loose animal, as it's seen about the valley, if it is.
func (w *World) loosePrey(h *LooseHunt) *Actor {
	for _, a := range w.Actors {
		if !a.Removed && a.Map == w.Over && actorRec(a) == h.Rec {
			return a
		}
	}
	return nil
}

// huntsHour: each hour of the day, the hunt goes on.
func (w *World) huntsHour() {
	hr := w.Hour()
	for _, h := range w.Hunts {
		if h.Done {
			continue
		}
		an := w.Eco.Animal(h.Rec)
		if an == nil || !an.alive() {
			h.Done = true // dead already, of its own end or someone's
			continue
		}
		if w.dayIndex()-h.Day > 3 {
			h.Done = true
			w.PostNotice(fmt.Sprintf("Day %d: the Wardens have given up the %s that got out; it's gone off wild.", w.Day(), h.Kind))
			continue
		}
		if hr < 10 || hr > 19 {
			continue // they go out by day
		}
		hs := w.hunters()
		if len(hs) == 0 {
			continue
		}
		if prey := w.loosePrey(h); prey != nil {
			// it's about the fields: they go to it
			for _, a := range hs {
				if a.NPC.Act != nil && a.NPC.Act.Label == "after the loose "+h.Kind {
					continue
				}
				prey := prey
				act := newAct(ActRespond, "after the loose "+h.Kind, &Step{Kind: SFollow, Who: prey, Fx: func(w *World, x *Actor) bool {
					w.huntKill(h, prey, x)
					return true
				}})
				act.Interruptible = false
				w.SetActivity(a, act)
			}
			continue
		}
		// off in the country: a day's tracking may run it down
		if int(hr) == 15 && hash01(fmt.Sprintf("hunt:%d:%d", h.Rec, w.dayIndex())) < 0.4 {
			w.Eco.kill(an, w.Eco.Day, "hunted down by the Wardens")
			w.huntDone(h, hs[0])
		}
	}
}

// huntKill: they've come up with it.
func (w *World) huntKill(h *LooseHunt, prey, by *Actor) {
	if h.Done || prey.Removed {
		return
	}
	if prey.Map != by.Map || dist(prey.X, prey.Y, by.X, by.Y) > 5*TS {
		return // (within a spear's throw or a bowshot)
	}
	by.Say(pickAmb(w, "Got it!", "There. It's done.", "That's the end of that."), 3)
	switch {
	case prey.Wild != nil:
		w.killWild(by, prey)
	default:
		w.KillActor(prey, "hunted down by the Wardens", by)
	}
	w.huntDone(h, by)
}

// huntsMinute: hunters closing on it: within a spear's throw or a bowshot,
// they bring it down.
func (w *World) huntsMinute() {
	for _, h := range w.Hunts {
		if h.Done {
			continue
		}
		prey := w.loosePrey(h)
		if prey == nil {
			continue
		}
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "after the loose "+h.Kind && !h.Done {
				w.huntKill(h, prey, a)
			}
		}
	}
}

func (w *World) huntDone(h *LooseHunt, by *Actor) {
	h.Done = true
	who := "the Wardens"
	if by != nil {
		who = by.Name + " and the Wardens"
	}
	w.PostNotice(fmt.Sprintf("Day %d: the %s that got out has been hunted down by %s.", w.Day(), h.Kind, who))
	if h.Owner == w.Player.ID {
		w.Message("The hunt", fmt.Sprintf("The %s that got out of your pen has been hunted down by %s.", h.Kind, who))
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "after the loose "+h.Kind {
			a.NPC.Act = nil
		}
	}
}
