package game

import (
	"fmt"
	"math"
	"sort"
)

// Your family moves house (BIRTH §152, §122). While you're a child at home,
// your parents may move out of a crowded house just as any couple in the
// valley does (family_care.go), and you live it:
//
//   - a parent tells you two days ahead where you're going and why, and to
//     gather up anything of yours;
//   - neighbours and friends from the old house come to say goodbye;
//   - on the day the family goes, your mother or father walks you down the
//     lane to the new house, your brothers and sisters with you; your bed
//     is there, and the old house and everyone in it stay as they were;
//   - the new neighbours (the three nearest households) come over, one by
//     one, to say hello;
//   - and from then on home, lessons, chores and bedtime are there.
//
// Anything of yours you left in the old house is still there to fetch.

// FamilyMove: a move your parents have settled on.
type FamilyMove struct {
	From, To int // building IDs
	Day      int // the day they go
	A, B     int // the parents
}

// houseSpoken: the house your family is moving into, not to be taken by
// another family meanwhile.
func (w *World) houseSpoken(h *Building) bool {
	p := w.Player
	return p != nil && p.P != nil && p.P.FamilyMove != nil && p.P.FamilyMove.To == h.ID
}

// planFamilyMove: your parents settle on a move, if there's a house for
// you; you're told, and the goodbyes begin.
func (w *World) planFamilyMove(a *Actor, from *Building) {
	p := w.Player
	pd := p.P
	if pd.FamilyMove != nil || pd.Away != "" || pd.Journey != nil || pd.Booking != nil {
		return
	}
	sp := w.actorByID(a.NPC.Spouse)
	if sp == nil || sp.NPC == nil || sp.NPC.Home != from {
		return
	}
	to := w.houseFor(a, sp)
	if to == nil {
		return
	}
	pd.FamilyMove = &FamilyMove{From: from.ID, To: to.ID, Day: w.dayIndex() + 2, A: a.ID, B: sp.ID}
	tell := a
	if sp.NPC.R(p.ID).Aff > a.NPC.R(p.ID).Aff {
		tell = sp
	}
	w.Message("Moving house", fmt.Sprintf("%s: \"We're moving to %s the day after tomorrow. There's no room to turn round here any more. Gather up anything of yours you want to bring.\"", firstName(tell.Name), to.Name))
	// goodbyes: those you'd miss, and who'd miss you
	if pd.Greeters == nil {
		pd.Greeters = map[int]string{}
	}
	for _, o := range w.Actors {
		n := o.NPC
		if n == nil || n.Dead || o.Removed || o.ID == a.ID || o.ID == sp.ID || w.isSibling(o) {
			continue
		}
		r := n.Rel[p.ID]
		if n.Home == from || r != nil && r.Fam >= 25 && r.Aff >= 20 {
			pd.Greeters[o.ID] = "farewell"
		}
	}
	w.ChronicleKind(HPlayer, 0, fmt.Sprintf("%s's family made ready to move from %s to %s.", p.Name, from.Name, to.Name), p.ID, a.ID, sp.ID)
}

// isSibling: one of the player's brothers or sisters.
func (w *World) isSibling(o *Actor) bool {
	p := w.Player
	if o.NPC == nil || p.P == nil {
		return false
	}
	for _, pid := range p.P.Parents {
		if pid != 0 && (o.NPC.Parents[0] == pid || o.NPC.Parents[1] == pid) {
			return true
		}
	}
	return false
}

// familyMoveDay: on the day, the family goes.
func (w *World) familyMoveDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.FamilyMove == nil {
		return
	}
	fm := p.P.FamilyMove
	if w.dayIndex() < fm.Day {
		return
	}
	p.P.FamilyMove = nil
	a, b := w.actorByID(fm.A), w.actorByID(fm.B)
	var from, to *Building
	if fm.From >= 0 && fm.From < len(w.Buildings) {
		from = w.Buildings[fm.From]
	}
	if fm.To >= 0 && fm.To < len(w.Buildings) {
		to = w.Buildings[fm.To]
	}
	if a == nil || b == nil || a.NPC == nil || b.NPC == nil || a.NPC.Dead || b.NPC.Dead || from == nil || to == nil || a.NPC.Home != from || len(to.Residents) > 0 {
		w.Message("Moving house", "The move's off: it can't be done as things are now. You stay where you are.")
		return
	}
	w.familyMoves(a, b, from, to)
	// your bed comes too
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OBed && o.Owner == p && o.Bld == from.ID {
				o.Owner = nil
			}
		}
	}
	w.claimChildBed(p, to)
	// the walk down the lane, if you're at the old place
	walked := ""
	if w.careAge(p) {
		// a little one is carried: picked up and taken down the lane
		w.SetActivity(a, w.planCarryHome(a, p, to))
		walked = fmt.Sprintf("%s picks you up to carry you down the lane to %s. ", firstName(a.Name), to.Name)
	} else if p.Map == from.Map && (w.BuildingAt(p.Map, p.X, p.Y) == from || dist2b(p, from) < 8*TS) || from.Upstairs != nil && p.Map == from.Upstairs {
		dx, dy := to.DoorTile(0)
		x, y := tileCenter(dx, dy+1)
		w.Teleport(p, to.Map, x, y)
		walked = fmt.Sprintf("%s takes your hand and you carry what's yours down the lane to %s. ", firstName(a.Name), to.Name)
	}
	w.Message("A new home", walked+"This is home now: have a look round. Your bed's here, and the old house is where it always was.")
	// the new neighbours will come over
	if p.P.Greeters == nil {
		p.P.Greeters = map[int]string{}
	}
	for k, v := range p.P.Greeters {
		if v == "farewell" {
			delete(p.P.Greeters, k) // gone without a goodbye now
		}
	}
	// the neighbours: whoever lives in the three nearest lived-in houses
	tx, ty := to.Center()
	type near struct {
		b *Building
		d float64
	}
	var houses []near
	for _, h := range w.Buildings {
		if h == to || h == from || h.Map != to.Map || len(h.Residents) == 0 {
			continue
		}
		hx, hy := h.Center()
		houses = append(houses, near{h, math.Hypot(hx-tx, hy-ty)})
	}
	sort.Slice(houses, func(i, j int) bool {
		return houses[i].d < houses[j].d || houses[i].d == houses[j].d && houses[i].b.ID < houses[j].b.ID
	})
	for i := 0; i < len(houses) && i < 3; i++ {
		for _, o := range houses[i].b.Residents {
			if o.NPC != nil && !o.NPC.Dead && !o.Removed && o != a && o != b && !w.isSibling(o) {
				p.P.Greeters[o.ID] = "welcome"
			}
		}
	}
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s's family moved from %s to %s.", p.Name, from.Name, to.Name), p.ID, a.ID, b.ID)
}

// dist2b: how far you are from a building's middle.
func dist2b(p *Actor, b *Building) float64 {
	x, y := b.Center()
	return dist(p.X, p.Y, x, y)
}

// claimChildBed: a bed in the new house for you: one with room in it, or
// one to share with a brother or sister, or any bed in the house at worst.
// A baby sleeps in the cradle, which came with the family.
func (w *World) claimChildBed(p *Actor, h *Building) {
	if w.careAge(p) && w.objIn(h, OCradle) != nil {
		return
	}
	var spare, shared, anyBed *Object
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind != OBed || o.Bld != h.ID || o.Name != "" {
				continue
			}
			if anyBed == nil {
				anyBed = o
			}
			used := 0
			for _, r := range h.Residents {
				if r.NPC != nil && r.NPC.Bed == o {
					used++
					if w.isSibling(r) && shared == nil {
						shared = o
					}
				}
			}
			if used < max(1, len(o.Spots)) && spare == nil {
				spare = o
			}
		}
	}
	for _, o := range []*Object{spare, shared, anyBed} {
		if o != nil {
			o.Owner = p
			return
		}
	}
}

// movingGreeting: someone due to say goodbye, or hello.
func (w *World) movingGreeting(a *Actor) approachWhy {
	p := w.Player
	if p.P == nil || p.P.Greeters == nil {
		return whyNone
	}
	switch p.P.Greeters[a.ID] {
	case "farewell":
		return whyFarewell
	case "welcome":
		return whyWelcome
	}
	return whyNone
}

// movingWords: what they say, and what's remembered.
func (w *World) movingWords(a *Actor, why approachWhy) string {
	p := w.Player
	n := a.NPC
	delete(p.P.Greeters, a.ID)
	n.Approached = w.today1()
	r := n.R(p.ID)
	if why == whyFarewell {
		n.Remember(w, MemMet, p.ID, 0.3, "said goodbye to "+firstName(p.Name)+" before they moved")
		r.Aff = math.Min(100, r.Aff+2)
		return pickAmb(w, "So you're off! It won't be the same here without you. Come and see us.", "I hear you're moving. Mind you visit, {p}.", "*ruffles your hair* Don't forget us now.")
	}
	n.Remember(w, MemMet, p.ID, 0.3, "welcomed "+firstName(p.Name)+"'s family as neighbours")
	r.Fam = math.Min(100, r.Fam+10)
	r.Aff = math.Min(100, r.Aff+3)
	return pickAmb(w, "You'll be the new family along the lane! Welcome. I'm "+firstName(a.Name)+".", "Hello there, neighbour. Settling in?", "So you're the ones who've moved in. Knock if you need anything.")
}
