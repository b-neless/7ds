package game

import (
	"fmt"
	"math"
	"strings"
)

// Lessons and apprenticeships. On working days the village's younger
// children sit lessons at the Archive (or the chapel, if the Archive has no
// keeper) in the morning; what they learn adds up. A few years before they
// come of age each child is taken on by a master whose trade suits them
// (and often a parent's), spends working mornings at the master's side,
// and comes of age in that trade: a journeyman if they stuck at it.

// apprentice trades and what suits them
var masterTrades = []Role{RoleSmith, RoleBaker, RoleHerbalist, RoleMerchant, RoleInnkeeper, RoleCook, RoleFarmer, RoleFisher, RoleWoodcutter, RoleScholar, RolePriest, RoleBard}

func tradeFit(n *NPC, r Role) float64 {
	t := n.Tr
	switch r {
	case RoleSmith, RoleWoodcutter:
		return t.Brave*0.5 + t.Diligent*0.5
	case RoleBaker, RoleFarmer, RoleFisher:
		return t.Diligent*0.7 + (1-t.Social)*0.3
	case RoleHerbalist, RoleScholar:
		return t.Curious*0.7 + t.Diligent*0.3
	case RoleMerchant, RoleInnkeeper, RoleCook:
		return t.Social*0.6 + t.Generous*0.4
	case RolePriest:
		return t.Pious*0.8 + t.Generous*0.2
	case RoleBard:
		return t.Social*0.5 + t.Cheer*0.5
	}
	return 0
}

func (w *World) apprenticeAge(a *Actor) bool {
	return a.NPC != nil && a.NPC.Role == RoleChild && w.AgeOf(a) >= adultAge(raceOf(a))-4
}

// apprenticeshipsDay finds a master for every child old enough.
func (w *World) apprenticeshipsDay() {
	taken := map[int]int{}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Master != 0 {
			taken[a.NPC.Master]++
		}
	}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Dead || n.Away != "" || n.Master != 0 || !w.apprenticeAge(a) {
			continue
		}
		var best *Actor
		bs := -1.0
		for _, m := range w.Actors {
			mn := m.NPC
			if mn == nil || m == a || m.Removed || mn.Dead || mn.Away != "" || mn.Jailed {
				continue
			}
			ok := false
			for _, r := range masterTrades {
				if mn.Role == r {
					ok = true
				}
			}
			if !ok {
				continue
			}
			s := tradeFit(n, mn.Role) - 0.4*float64(taken[m.ID]) + w.hopeFit(a, mn.Role)
			if m.ID == n.Parents[0] || m.ID == n.Parents[1] {
				s += 0.35 // the family trade pulls hardest
			}
			if s > bs {
				bs, best = s, m
			}
		}
		if best == nil {
			continue
		}
		n.Master, n.Trade = best.ID, best.NPC.Role
		taken[best.ID]++
		n.R(best.ID).Aff = math.Min(100, n.R(best.ID).Aff+10)
		best.NPC.R(a.ID).Aff = math.Min(100, best.NPC.R(a.ID).Aff+6)
		where := ""
		if best.NPC.Work != nil {
			where = " at " + best.NPC.Work.Name
		}
		w.PostNotice(fmt.Sprintf("Day %d: %s has been taken on as %s's apprentice%s.", w.Day(), a.Name, firstName(best.Name), where))
		w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s was apprenticed to %s, the %s.", a.Name, best.Name, strings.ToLower(RoleTitles[best.NPC.Role])), a.ID, best.ID)
	}
}

// schoolMorning: a working day for a child. Apprentices keep their
// master's hours (whenever the master is at work in the daytime); the rest
// sit lessons in the morning.
func (w *World) schoolMorning(a *Actor) *Activity {
	if w.IsRestDay() || w.Festival {
		return nil
	}
	h := w.Hour()
	if h < 8.5 || h >= 18 {
		return nil
	}
	if a.NPC.Master != 0 {
		return w.planApprentice(a)
	}
	if h < 11.5 {
		return w.planLesson(a)
	}
	return nil
}

// teacher is who keeps lessons, and where.
func (w *World) teacher() (*Actor, *Building) {
	for _, r := range []Role{RoleScholar, RolePriest} {
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Role == r && !a.Removed && !a.NPC.Dead && a.NPC.Work != nil {
				return a, a.NPC.Work
			}
		}
	}
	return nil, nil
}

func (w *World) planLesson(a *Actor) *Activity {
	t, b := w.teacher()
	if b == nil {
		return w.planHomeLesson(a) // nobody to keep lessons: taught at home (family_care.go)
	}
	var seat *Object
	for _, o := range b.Map.Objects {
		if o.Bld == b.ID && !o.Hidden && (o.Kind == OChair || o.Kind == OBench || o.Kind == OPew || o.Kind == OStool) && o.FreeSpot(SpSit, a) >= 0 {
			seat = o
			break
		}
	}
	var steps []*Step
	if seat != nil {
		steps = append(steps, goObj(seat, SpSit))
	} else {
		x, y := b.Center()
		steps = append(steps, goTo(b.Map, x+w.amb().FRange(-20, 20), y+w.amb().FRange(-10, 10)))
	}
	steps = append(steps, useTick(AnSitRead, HNone, 50, func(w *World, a *Actor, dm float64) {
		a.NPC.Lessons += dm / 60 * 0.05
		if t != nil && w.BuildingAt(t.Map, t.X, t.Y) == b && t.BubbleT <= 0 && w.amb().Chance(dm*0.02) {
			t.Say(pickAmb(w, "Again: the seven relics, in order.", "Sums first, then the old letters.", "Who can tell me where the Wend meets the sea?", "Quietly, please. Copy it out twice."), 3)
		} else if a.BubbleT <= 0 && w.amb().Chance(dm*0.01) {
			a.Say(pickAmb(w, "Seven nines are... sixty-three!", "Is it nearly lunch?", "I know this one!", "*yawn*"), 2)
		}
	}, nil))
	return newAct(ActLesson, "at lessons", steps...)
}

// tradeAnim is what an apprentice is seen doing at the master's side.
func tradeAnim(r Role) (Anim, Held) {
	switch r {
	case RoleSmith:
		return AnWork, HHammer
	case RoleFarmer:
		return AnFarm, HNone
	case RoleFisher:
		return AnFish, HRod
	case RoleWoodcutter:
		return AnWork, HAxe
	case RoleScholar, RolePriest:
		return AnRead, HBook
	case RoleBard:
		return AnPlay, HLute
	case RoleInnkeeper, RoleMerchant:
		return AnSweep, HNone
	}
	return AnWork, HNone
}

func (w *World) planApprentice(a *Actor) *Activity {
	n := a.NPC
	m := w.actorByID(n.Master)
	if m == nil || m.Removed || m.NPC == nil || m.NPC.Dead || m.Sleeping || m.NPC.Away != "" {
		return nil
	}
	// at the master's side, wherever the master is working
	if m.NPC.Act == nil || m.NPC.Act.Kind != ActWork {
		return nil
	}
	an, held := tradeAnim(n.Trade)
	x, y := m.X+w.amb().FRange(-22, 22), m.Y+w.amb().FRange(8, 16)
	trade := strings.ToLower(RoleTitles[n.Trade])
	return newAct(ActApprentice, "learning the "+trade+"'s trade", goTo(m.Map, x, y), useTick(an, held, 45, func(w *World, a *Actor, dm float64) {
		if dist(a.X, a.Y, m.X, m.Y) > 5*TS || m.Map != a.Map {
			// the master moved on: go and find them again
			if a.NPC.Act != nil {
				a.NPC.Act.Done = true
			}
			return
		}
		a.NPC.Craft = math.Min(1, a.NPC.Craft+dm/60*0.025)
		if m.BubbleT <= 0 && w.amb().Chance(dm*0.015) {
			m.Say(pickAmb(w, "Watch how I do it, "+firstName(a.Name)+".", "Not like that. Like this.", "Good. Again.", "Steady hands. Patience."), 2.5)
		} else if a.BubbleT <= 0 && w.amb().Chance(dm*0.008) {
			a.Say(pickAmb(w, "Like this?", "I think I've got it!", "Can I try?"), 2)
		}
	}, nil))
}

// apprenticeTalk: what a child says about their mornings.
func (w *World) apprenticeTalk(a *Actor) string {
	n := a.NPC
	if n.Role != RoleChild {
		return ""
	}
	if n.Master != 0 {
		trade := strings.ToLower(RoleTitles[n.Trade])
		p := "I'm learning to be a " + trade + " with " + firstName(w.nameOf(n.Master)) + "!"
		switch {
		case n.Craft > 0.6:
			p += " " + firstName(w.nameOf(n.Master)) + " says I'm nearly as good as they were at my age."
		case n.Craft > 0.25:
			p += " I'm getting better. Mostly."
		default:
			p += " I keep getting it wrong, but I'll get there."
		}
		return p
	}
	if n.Lessons > 1 {
		return "I go to lessons most mornings. I can read the old letters now!"
	}
	return "I go to lessons in the mornings. I want to be something when I'm grown."
}
