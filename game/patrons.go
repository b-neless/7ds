package game

import (
	"fmt"
)

// Patrons (LIFE §52): a villager of means now and then puts on a contest
// of their own, in their own name and with their own coin in the purse,
// as you can: the innkeeper a music night on the Kettle's stage, a
// merchant a craft fair, a Warden bouts in the ring, a farmer with horses
// a gallop, anyone else a dance. It's announced on the notice board a week
// or so ahead, villagers register as for any other, and on the day the
// patron opens it and runs it. Someone well-off does this about one year
// in two.

const patronWealth = 200

// patronKind: what a villager would put on.
func patronKind(a *Actor) string {
	switch a.NPC.Role {
	case RoleInnkeeper, RoleBard:
		return "minstrels"
	case RoleMerchant, RoleSmith:
		return "craftfair"
	case RoleWarden:
		return "bouts"
	case RoleFarmer:
		return "gallop"
	}
	return "dancing"
}

// patronsDay: each morning, a well-off villager may decide to put one on.
func (w *World) patronsDay() {
	day := w.dayIndex()
	year := StartYear + day/DaysPerYear
	for _, a := range w.Actors {
		n := a.NPC
		if !w.livingFree(a) || a.Kind != KNPC || isChild(a) || a.Coins < patronWealth || n.Role == RoleTraveller {
			continue
		}
		if hash01(fmt.Sprintf("patron%d:%d", day, a.ID)) >= 0.5/DaysPerYear*(0.5+n.Tr.Social) {
			continue
		}
		done := false
		for _, t := range w.Tourneys {
			if t.OrgID == a.ID && t.Year == year {
				done = true // once a year is plenty
			}
		}
		if done {
			continue
		}
		w.patronAnnounce(a)
	}
}

// patronAnnounce: the notice goes up for a villager's own contest.
func (w *World) patronAnnounce(a *Actor) *Tourney {
	d := tourneyDefOf(patronKind(a))
	if d == nil {
		return nil
	}
	// a free day a week or so off: no other contest, not a festival
	day := -1
	for off := 6; off <= 14; off++ {
		c := w.dayIndex() + off
		if c%DaysPerSeason+1 == festivalDay {
			continue
		}
		clash := false
		for _, t := range w.Tourneys {
			if t.Day == c && t.State != 3 {
				clash = true
			}
		}
		for _, x := range tourneyDefs {
			if x.eventDay(c) == c {
				clash = true // a yearly one falls then
			}
		}
		if !clash {
			day = c
			break
		}
	}
	if day < 0 {
		return nil
	}
	purse := min(40, a.Coins/10)
	a.Coins -= purse
	t := &Tourney{Key: d.Key, Year: StartYear + day/DaysPerYear, Day: day, Fee: 1, Own: true, OrgID: a.ID, Sponsor: a.Name, Gold: purse}
	w.Tourneys = append(w.Tourneys, t)
	when := fmt.Sprintf("%d %s", day%DaysPerSeason+1, MonthNames[(day/DaysPerSeason)%4])
	w.PostNotice(fmt.Sprintf("%s's %s: %s, %s from %s. %s Entry %d penny; register with %s or here.", a.Name, d.Kind, d.Where, when, clockWord(d.Hour), w.prizeLine(t), t.Fee, firstName(a.Name)))
	a.NPC.Bright, a.NPC.BrightWhy = 0.6, fmt.Sprintf("I'm putting on a %s, with my own coin in the purse!", d.Kind)
	w.registerNPCs(t, day-w.dayIndex())
	return t
}
