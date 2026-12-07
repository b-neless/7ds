package game

import (
	"fmt"
	"sort"
)

// Changing trades and fortunes (NO PREDETERMINED LIFE §11, §12, §52). A
// grown villager's work isn't fixed at coming of age:
//
//   - when a workplace loses its keeper (the baker dies, the smith leaves),
//     someone real takes it up: whoever inherited it, if grown; else one of
//     the keeper's own household; else someone struggling for a living. A
//     child who inherits waits till they're grown, and the house stands
//     meanwhile in the hands of whoever raises them;
//   - someone poor for a long time (under five coins for a year) may take
//     up a workplace that stands vacant, if there is one.
//
// So a farmer's child may grow up over a bakery, and a family's fortunes
// rise and fall with the work. It's decided by hash, not drawn, and rare.

// keeperRole: the trade that keeps each kind of workplace.
var keeperRole = map[BKind]Role{
	BForge: RoleSmith, BBakery: RoleBaker, BTavern: RoleInnkeeper, BStore: RoleMerchant,
	BChapel: RolePriest, BLibrary: RoleScholar, BHerbalist: RoleHerbalist,
}

// workDay: workplaces whose keeper has gone taken up; someone poor for a
// year takes up one nobody has.
func (w *World) workDay(alive []*Actor) {
	today := w.dayIndex()
	for _, b := range w.Buildings {
		role, ok := keeperRole[b.Kind]
		if !ok || b.Vacant == 0 {
			continue
		}
		if w.keeperOf(b, role, alive) != nil {
			b.Vacant = 0
			continue
		}
		if a := w.takerFor(b, role, alive); a != nil {
			w.takeUpTrade(a, b, role, "took up "+b.Name)
			b.Vacant = 0
		}
	}
	for _, a := range alive {
		n := a.NPC
		if isChild(a) || n.Role == RoleElder || n.Away != "" {
			continue
		}
		if a.Coins < 5 {
			n.PoorDays++
		} else {
			n.PoorDays = 0
		}
		if n.PoorDays < DaysPerYear || hash01(fmt.Sprintf("trade:%d:%d", a.ID, today)) >= 0.05 {
			continue
		}
		for _, b := range w.Buildings {
			role, ok := keeperRole[b.Kind]
			if ok && b.Vacant != 0 && role != n.Role && w.keeperOf(b, role, alive) == nil {
				w.takeUpTrade(a, b, role, "gave up "+RoleTitles[n.Role]+"'s work, which wasn't feeding them, for "+b.Name)
				b.Vacant, n.PoorDays = 0, 0
				break
			}
		}
	}
}

// keeperGone: a workplace's keeper has died, left or gone missing: it
// stands vacant until someone takes it up.
func (w *World) keeperGone(a *Actor) {
	n := a.NPC
	if n == nil || n.Work == nil {
		return
	}
	if role, ok := keeperRole[n.Work.Kind]; ok && role == n.Role {
		n.Work.Vacant = w.dayIndex() + 1
	}
}

// keeperOf: whoever keeps a workplace now.
func (w *World) keeperOf(b *Building, role Role, alive []*Actor) *Actor {
	for _, a := range alive {
		if a.NPC.Work == b && a.NPC.Role == role && !a.Removed && a.NPC.Away == "" {
			return a
		}
	}
	return nil
}

// takerFor: who takes up a workplace with nobody keeping it: the grown
// heir, then the old keeper's household, then someone struggling.
func (w *World) takerFor(b *Building, role Role, alive []*Actor) *Actor {
	free := func(a *Actor) bool {
		n := a.NPC
		if a == nil || n == nil || n.Dead || a.Removed || n.Away != "" || isChild(a) || n.Jailed || n.Role == RoleElder {
			return false
		}
		_, keeps := keeperRole[kindOfWork(n.Work)]
		return !keeps || n.Work == b
	}
	if o := b.Owner; o != nil && o.NPC != nil && free(o) {
		return o
	}
	var cands []*Actor
	for _, a := range alive {
		if free(a) && (a.NPC.Home == b || a.NPC.Work == b) {
			cands = append(cands, a)
		}
	}
	if len(cands) == 0 {
		for _, a := range alive {
			if free(a) && a.NPC.PoorDays >= DaysPerYear/8 {
				cands = append(cands, a)
			}
		}
	}
	if len(cands) == 0 {
		return nil
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	return cands[0]
}

func kindOfWork(b *Building) BKind {
	if b == nil {
		return -1
	}
	return b.Kind
}

// takeUpTrade: a new trade, and a workplace with it.
func (w *World) takeUpTrade(a *Actor, b *Building, role Role, why string) {
	n := a.NPC
	old := RoleTitles[n.Role]
	n.Role = role
	n.Title = RoleTitles[role]
	w.keeperGone(a) // whatever they kept before stands vacant now
	if b != nil {
		n.Work = b
	}
	n.Sched = schedFor(role, 0, false)
	n.Act, a.Path = nil, nil
	n.Remember(w, MemQuestDone, 0, 0.7, why)
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s, %s, %s.", a.Name, old, why), a.ID)
}
