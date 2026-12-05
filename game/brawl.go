package game

import (
	"fmt"
	"math"
)

// Tavern brawls. Late in the evening, when the ale has been flowing, two
// patrons who've had too much (or never liked each other) may come to
// blows. The room takes sides, Marta shouts, and a Warden on hand will
// break it up. So can you: talk to either of them and tell them to stop,
// and the Kettle remembers who kept the peace. Left alone it blows itself
// out, but the two of them won't forget it, and neither will the notice
// board.

// Brawl is a fight in progress.
type Brawl struct {
	A, B  int
	Until float64
	Bld   int
}

func (br *Brawl) in(id int) bool { return br != nil && (br.A == id || br.B == id) }

// brawlCheck: every ten minutes of the evening, the Kettle might boil over.
func (w *World) brawlCheck() {
	if w.Brawl != nil || w.Hour() < 20 || w.Hour() > 23.5 || w.postOnceWorld("brawl") == w.today1() {
		return
	}
	t := w.BuildingByKind(BTavern)
	if t == nil {
		return
	}
	var here []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Kind != KNPC || a.Removed || n.Dead || a.Sleeping || a.KO || isChild(a) || n.Role == RoleInnkeeper || n.Role == RoleCook || n.Role == RoleWarden || n.Companion {
			continue
		}
		if w.BuildingAt(a.Map, a.X, a.Y) == t {
			here = append(here, a)
		}
	}
	var best [2]*Actor
	heat := 0.0
	for _, a := range here {
		if a.NPC.Tipsy < 2.5 {
			continue
		}
		for _, b := range here {
			if b == a {
				continue
			}
			h := a.NPC.Tipsy + b.NPC.Tipsy*0.5
			if r := a.NPC.Rel[b.ID]; r != nil {
				h += math.Max(0, 10-r.Aff) / 10
				if r.Family || r.Aff > 50 {
					continue // not with family or a close friend
				}
			}
			if h > heat {
				best, heat = [2]*Actor{a, b}, h
			}
		}
	}
	if best[0] == nil || !w.amb().Chance(math.Min(0.4, 0.05*heat)) {
		return
	}
	w.startBrawl(best[0], best[1], t)
}

// postOnceWorld: like postOnce, but for things the world (not the post)
// remembers.
func (w *World) postOnceWorld(k string) int {
	if w.Player == nil || w.Player.P == nil {
		return 0
	}
	return w.postOnce("w:" + k)
}

func (w *World) startBrawl(a, b *Actor, t *Building) {
	w.Brawl = &Brawl{A: a.ID, B: b.ID, Until: w.Clock + 8, Bld: t.ID}
	if w.Player != nil && w.Player.P != nil {
		w.markPost("w:brawl", w.today1())
	}
	for _, x := range []*Actor{a, b} {
		other := b
		if x == b {
			other = a
		}
		if x.Seat != nil {
			w.StandUp(x)
		}
		w.SetActivity(x, w.planBrawl(x, other))
		x.NPC.Emo.Anger = 1
	}
	a.Say(pickAmb(w, "Say that again. Go on. Say it again!", "You've been asking for this all night!", "Outside? No. Here."), 3)
	w.Sound("hit", a)
	for _, o := range w.Actors {
		if o.NPC == nil || o == a || o == b || o.Map != a.Map || dist(o.X, o.Y, a.X, a.Y) > 8*TS || o.Sleeping {
			continue
		}
		switch o.NPC.Role {
		case RoleInnkeeper:
			o.Say(pickAmb(w, "NOT in my tavern! Pack it in, the pair of you!", "Oi! Take it outside!"), 3.5)
		case RoleWarden:
			o.Say("Right. That's enough.", 3)
		default:
			if w.amb().Chance(0.5) {
				o.Say(pickAmb(w, "Fight! Fight!", "Stop it, you two!", "My money's on the tall one.", "Somebody fetch a Warden!"), 2.5)
			}
		}
	}
}

// planBrawl: square up, swing, swear.
func (w *World) planBrawl(a, foe *Actor) *Activity {
	act := newAct(ActBrawl, "in a brawl", &Step{Kind: SFollow, Who: foe, Dur: 30}, useTick(AnAttack, HNone, 8, func(w *World, a *Actor, dm float64) {
		a.FaceToward(foe.X, foe.Y)
		if w.amb().Chance(dm * 0.8) {
			a.PlayAnim(AnAttack, HNone, 0.35)
			if dist(a.X, a.Y, foe.X, foe.Y) < 28 {
				foe.HP = math.Max(foe.MaxHP*0.5, foe.HP-2)
				foe.HurtT = 0.15
				w.Emit(foe.Map, PSpark, foe.X, foe.Y-16, 6, 4, 0xfff0d0)
			}
		}
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.2) {
			a.Say(pickAmb(w, "Take that!", "Ow! You great lump!", "Is that all you've got?", "*hic* I'll have you!"), 2)
		}
	}, nil))
	act.Interruptible = false
	act.Until = w.Clock + 8
	return act
}

// brawlTick: Wardens step in; time runs out; it ends.
func (w *World) brawlTick() {
	br := w.Brawl
	if br == nil {
		return
	}
	a, b := w.actorByID(br.A), w.actorByID(br.B)
	if a == nil || b == nil || a.Removed || b.Removed || a.KO || b.KO {
		w.Brawl = nil
		return
	}
	// a Warden in the room breaks it up
	for _, o := range w.Actors {
		if o.NPC != nil && o.NPC.Role == RoleWarden && !o.Sleeping && !o.KO && o.Map == a.Map && dist(o.X, o.Y, a.X, a.Y) < 6*TS && w.Clock > br.Until-6 {
			o.Say(pickAmb(w, "Break it up! Now!", "Enough! Home, both of you, or a night in the cells."), 3)
			w.endBrawl(nil)
			return
		}
	}
	if w.Clock >= br.Until {
		w.endBrawl(nil)
	}
}

// endBrawl: who stopped it (nil if it blew itself out or a Warden did).
func (w *World) endBrawl(by *Actor) {
	br := w.Brawl
	if br == nil {
		return
	}
	w.Brawl = nil
	a, b := w.actorByID(br.A), w.actorByID(br.B)
	for _, x := range []*Actor{a, b} {
		if x == nil || x.NPC == nil {
			continue
		}
		other := b
		if x == b {
			other = a
		}
		if x.NPC.Act != nil && x.NPC.Act.Kind == ActBrawl {
			x.NPC.Act.Done = true
		}
		x.NPC.Emo.Anger = 0.3
		if other != nil {
			r := x.NPC.R(other.ID)
			r.Aff = math.Max(-100, r.Aff-10)
			x.NPC.Remember(w, MemAssault, other.ID, 0.4, "fought me at the Kettle")
		}
	}
	if a != nil && b != nil {
		w.PostNotice(fmt.Sprintf("Day %d: A scuffle at the Gilded Kettle last night between %s and %s. Marta is not pleased.", w.Day(), a.Name, b.Name))
	}
	if by == nil || by.P == nil {
		return
	}
	for _, x := range []*Actor{a, b} {
		if x != nil && x.NPC != nil {
			r := x.NPC.R(by.ID)
			r.Respect = math.Min(100, r.Respect+5)
			x.NPC.Remember(w, MemHelped, by.ID, 0.3, "stopped me making a fool of myself")
		}
	}
	for _, o := range w.Actors {
		if o.NPC != nil && o.NPC.Role == RoleInnkeeper && !o.NPC.Dead {
			o.NPC.R(by.ID).Aff = math.Min(100, o.NPC.R(by.ID).Aff+4)
		}
	}
	w.AddFame(1)
}

// BreakUpBrawl: the player steps between them.
func (w *World) BreakUpBrawl(npc *Actor) string {
	if !w.Brawl.in(npc.ID) {
		return ""
	}
	w.endBrawl(w.Player)
	return pickAmb(w, "...Fine. FINE. He started it, though.", "All right, all right. I'm going. *hic*", "You're right. I'm sorry. I'm... going to sit down.")
}
