package game

import (
	"fmt"
	"math"
)

// Parents may separate (NO PREDETERMINED LIFE §10). Nothing decides it but
// the marriage itself: husband and wife quarrel, and their feeling for each
// other rises and falls with everything else in their lives. When it has
// been sour on both sides (or bitter on one) for a whole year, they part:
//
//   - the one who doesn't own the house moves out: to a house of their
//     own, an empty one, their own family's, or a room at the inn;
//   - the children stay at the family home with the parent who stays, and
//     the other remains their parent, by blood and in their memory;
//   - both are free to marry again, so a child may come to have a
//     stepmother or stepfather, and half-brothers and sisters;
//   - the parting is remembered by both, by their children and in the
//     chronicle; nobody's history is rewritten.
//
// It's rare: most marriages never sour that far for that long.

const (
	sourBoth = -20 // both this cold...
	sourOne  = -45 // ...or one this bitter
	sourYear = DaysPerYear
)

// marriagesDay: each marriage's year of feeling, and a parting when it's
// been sour for one.
func (w *World) marriagesDay(alive []*Actor) {
	for _, a := range alive {
		n := a.NPC
		if n == nil || n.Spouse == 0 || a.ID > n.Spouse || a.Removed || n.Away != "" {
			continue
		}
		b := w.actorByID(n.Spouse)
		if b == nil || b.NPC == nil || b.NPC.Dead || b.Removed || b.NPC.Away != "" {
			continue
		}
		ra, rb := n.R(b.ID).Aff, b.NPC.R(a.ID).Aff
		if ra < sourBoth && rb < sourBoth || math.Min(ra, rb) < sourOne {
			n.SourDays++
		} else if n.SourDays > 0 {
			n.SourDays -= 2 // good days mend faster than bad ones break
			if n.SourDays < 0 {
				n.SourDays = 0
			}
		}
		if n.SourDays >= sourYear {
			w.separate(a, b)
		}
	}
}

// separate: they part. Exported for tests through the same rules.
func (w *World) separate(a, b *Actor) {
	na, nb := a.NPC, b.NPC
	home := na.Home
	// who goes: not the owner; else the one who most wants out
	leaver, stayer := b, a
	switch {
	case home != nil && home.Owner == b:
		leaver, stayer = a, b
	case home != nil && home.Owner == a:
	case na.R(b.ID).Aff < nb.R(a.ID).Aff:
		leaver, stayer = a, b
	}
	na.Spouse, nb.Spouse = 0, 0
	na.SourDays, nb.SourDays = 0, 0
	na.Former = append(na.Former, b.ID)
	nb.Former = append(nb.Former, a.ID)
	for _, p := range [][2]*Actor{{a, b}, {b, a}} {
		r := p[0].NPC.R(p[1].ID)
		r.Romance, r.Kin, r.Tag = 0, "former spouse", "former spouse"
		p[0].NPC.Remember(w, MemGrief, p[1].ID, 0.8, "parted from "+firstName(p[1].Name))
	}
	to := w.whereToLive(leaver)
	if to != nil && to != leaver.NPC.Home {
		w.MoveHouse(leaver, to)
		if to.Owner == nil && to.Kind != BTavern {
			to.Owner = leaver
		}
	}
	leaver.NPC.Act, leaver.Path = nil, nil
	// the children: the home stays theirs; both stay their parents
	for _, id := range append(append([]int(nil), na.Children...), nb.Children...) {
		c := w.actorByID(id)
		if c == nil || c.NPC == nil || c.NPC.Dead || c.Removed || !isChild(c) {
			continue
		}
		c.NPC.Remember(w, MemGrief, leaver.ID, 0.6, "my mother and father parted")
	}
	where := "a room at the inn"
	if to != nil && to.Kind != BTavern {
		where = to.Name
	}
	w.ChronicleKind(HGeneral, 2, fmt.Sprintf("%s and %s parted; %s went to live at %s.", a.Name, b.Name, firstName(leaver.Name), where), a.ID, b.ID)
	if p := w.Player; p != nil && p.P != nil && (p.P.Parents[0] == a.ID || p.P.Parents[1] == a.ID) && w.isMinor(p) {
		w.Message("Your parents", fmt.Sprintf("%s and %s have parted. %s has gone to live at %s; home is still home, with %s.", firstName(a.Name), firstName(b.Name), firstName(leaver.Name), where, firstName(stayer.Name)))
	}
}

// whereToLive: somewhere for the one who leaves: their own empty house, an
// empty one with no owner, their parents' or a grown child's, or the inn.
func (w *World) whereToLive(a *Actor) *Building {
	if h := w.houseFor(a, a); h != nil && (h.Owner == a || h.Owner == nil) {
		return h
	}
	for _, id := range a.NPC.Parents {
		if pa := w.actorByID(id); pa != nil && pa.NPC != nil && !pa.NPC.Dead && !pa.Removed && pa.NPC.Home != nil && pa.NPC.Home != a.NPC.Home {
			return pa.NPC.Home
		}
	}
	for _, id := range a.NPC.Children {
		if k := w.actorByID(id); k != nil && k.NPC != nil && !k.NPC.Dead && !k.Removed && !isChild(k) && k.NPC.Home != nil && k.NPC.Home != a.NPC.Home {
			return k.NPC.Home
		}
	}
	return w.BuildingByKind(BTavern)
}
