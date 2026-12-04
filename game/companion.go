package game

import (
	"math"
)

// Companions. A villager who likes you enough, and isn't needed elsewhere,
// may come along: they follow you between places, sit with you when you
// sit, fight beside you, and keep their own needs. While they travel with
// you their work goes undone. They go home when you tell them, when they're
// exhausted, or when they've had enough of you.

const maxCompanions = 2

func (w *World) companions() []*Actor {
	var out []*Actor
	p := w.Player
	if p == nil || p.P == nil {
		return nil
	}
	for _, id := range p.P.Companions {
		if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Companion {
			out = append(out, a)
		}
	}
	return out
}

// canCompanion: who could be asked along at all.
func (w *World) canCompanion(npc *Actor) bool {
	n := npc.NPC
	if n == nil || n.Dead || n.Jailed || n.Role == RoleChild || n.Role == RoleElder || npc == w.Caravan {
		return false
	}
	return w.AgeOf(npc) >= adultAge(raceOf(npc))
}

// AskCompanion asks someone to come along.
func (w *World) AskCompanion(npc *Actor) string {
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	if !w.canCompanion(npc) {
		return "I can't go off adventuring. Not me."
	}
	if n.Companion {
		return "I'm already with you."
	}
	if len(w.companions()) >= maxCompanions {
		return "You've company enough already."
	}
	if n.Sick.bedridden() || npc.HP < npc.MaxHP*0.4 {
		return "I'm in no state to go anywhere."
	}
	need := 50.0
	if n.Tr.Brave > 0.6 {
		need = 40
	}
	if r.Romance == RomMarried || r.Romance == RomCourting || r.Romance == RomEngaged {
		need = 20
	}
	if r.Aff < need {
		return pickStr(w, "With you? I hardly know you.", "No, thank you.", "I've my own life to see to.")
	}
	if n.Role == RoleWarden && n.BlockAt(w.Hour()) == ActWork && n.Role != RoleNone {
		if r.Aff < 75 {
			return "I'm on duty. The Captain would have my hide."
		}
	}
	n.Companion = true
	p.P.Companions = append(p.P.Companions, npc.ID)
	n.Remember(w, MemHelped, p.ID, 0.3, "set out with them")
	w.endActivity(npc)
	w.SetActivity(npc, w.planCompanion(npc))
	return pickStr(w, "Alright. Lead the way.", "I'll grab my things. Let's go.", "Why not? Somebody has to keep you alive.")
}

// Dismiss sends a companion home.
func (w *World) Dismiss(npc *Actor, why string) string {
	n := npc.NPC
	n.Companion = false
	p := w.Player
	if p != nil && p.P != nil {
		ids := p.P.Companions[:0]
		for _, id := range p.P.Companions {
			if id != npc.ID {
				ids = append(ids, id)
			}
		}
		p.P.Companions = ids
	}
	if n.Act != nil && n.Act.Kind == ActCompanion {
		w.endActivity(npc)
	}
	if why != "" {
		npc.Say(why, 3)
	}
	return pickStr(w, "I'll head home, then.", "Right. See you around.", "Back to work for me.")
}

// planCompanion: stay near the player, sit when they sit, fight what threatens them.
func (w *World) planCompanion(a *Actor) *Activity {
	p := w.Player
	act := newAct(ActCompanion, "travelling with "+firstName(p.Name))
	act.Interruptible = false
	act.Until = w.Clock + 60*24*365
	act.Loop = func(w *World, a *Actor) []*Step {
		n := a.NPC
		if !n.Companion {
			return nil
		}
		// a bite to eat from their own pack
		if n.Needs[NHunger] < 25 && p.Map == a.Map {
			return []*Step{use(AnEat, HBread, 2, func(w *World, a *Actor) bool {
				a.NPC.Needs[NHunger] = 85
				return true
			})}
		}
		// a threat to either of you
		if t := w.threatNear(a, p); t != nil {
			if a.BubbleT <= 0 && w.Rng.Chance(0.4) {
				a.Say(pickStr(w, "Behind you!", "I've got this one!", "Stay close!"), 2)
			}
			return []*Step{{Kind: SFollow, Who: t, Run: true, Dur: 20, Fx: func(w *World, a *Actor) bool {
				w.NPCAttack(a, t)
				return true
			}}, use(AnIdle, HSword, 0.5, nil)}
		}
		// sit with the player
		if p.Seat != nil && p.Map == a.Map && a.Seat == nil {
			if seat := w.seatNear(a, p); seat != nil {
				return []*Step{goObj(seat, SpSit), useTick(AnSit, HNone, 20, nil, nil)}
			}
		}
		if a.Seat != nil {
			if p.Seat == nil || p.Map != a.Map {
				w.StandUp(a)
			} else {
				return []*Step{useTick(AnSit, HNone, 10, nil, nil)}
			}
		}
		// keep up
		if p.Map != a.Map || dist(a.X, a.Y, p.X, p.Y) > 2.5*TS {
			run := p.Map != a.Map || dist(a.X, a.Y, p.X, p.Y) > 7*TS
			return []*Step{{Kind: SFollow, Who: p, Run: run, Dur: 60, Fx: func(w *World, a *Actor) bool { return true }}}
		}
		return []*Step{waitS(1)}
	}
	return act
}

// threatNear: a monster close to the companion or the player.
func (w *World) threatNear(a, p *Actor) *Actor {
	var best *Actor
	bd := 7.0 * TS
	for _, m := range w.Actors {
		if m.Mon == nil || m.Removed || m.KO || m.Map != a.Map {
			continue
		}
		d := math.Min(dist(m.X, m.Y, a.X, a.Y), dist(m.X, m.Y, p.X, p.Y))
		if d < bd {
			bd, best = d, m
		}
	}
	return best
}

// seatNear: a free seat close to where the player sits.
func (w *World) seatNear(a, p *Actor) *Object {
	var best *Object
	bd := 4.0 * TS
	for _, o := range a.Map.Objects {
		if o.Kind != OChair && o.Kind != OStool && o.Kind != OBench && o.Kind != OPew {
			continue
		}
		if o.FreeSpot(SpSit, a) < 0 {
			continue
		}
		if d := dist(o.X, o.Y, p.X, p.Y); d < bd {
			bd, best = d, o
		}
	}
	return best
}

// companionDay: companions keep their own needs and opinions.
func (w *World) companionCheck(a *Actor) {
	n := a.NPC
	if !n.Companion {
		return
	}
	switch {
	case n.Needs[NEnergy] < 12:
		w.Dismiss(a, "I'm dead on my feet. I'm going home to sleep. Come and find me tomorrow.")
	case n.R(w.Player.ID).Aff < 20:
		w.Dismiss(a, "I've had enough. I'm going home.")
	case n.Sick.bedridden():
		w.Dismiss(a, "I don't feel well... I need my bed.")
	}
}
