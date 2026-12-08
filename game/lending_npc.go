package game

import (
	"fmt"
	"math"
	"sort"
)

// Villagers lending to one another (LIFE §146). A villager down to their
// last coppers asks a friend who's comfortable for a few coins to see them
// through, to be paid back within the week. The money really moves, both
// ways. A dependable borrower pays it back when they have it to spare; one
// who doesn't, or drags it out, sours the friendship: the lender trusts
// them less and remembers it, and others hear of it.

// villagersLendDay: who's hard up asks a friend; who owes pays back.
func (w *World) villagersLendDay() {
	today := w.dayIndex()
	// paying back
	for _, l := range w.Loans {
		if l.Done || l.Item != INone {
			continue
		}
		lender, borrower := w.actorByID(l.Lender), w.actorByID(l.Borrower)
		if lender == nil || borrower == nil || lender.NPC == nil || borrower.NPC == nil {
			continue
		}
		if borrower.NPC.Dead || lender.NPC.Dead {
			l.Done = true // death settles it; the family may remember
			continue
		}
		bn := borrower.NPC
		reliable := 0.25 + 0.65*bn.Tr.Diligent
		if borrower.Coins >= l.N+3 && today >= l.Due-3 && w.amb().Chance(reliable) {
			borrower.Coins -= l.N
			lender.Coins += l.N
			l.Done = true
			r := lender.NPC.R(borrower.ID)
			r.Trust = math.Min(100, r.Trust+4)
			r.Aff = math.Min(100, r.Aff+1)
			bn.Remember(w, MemHelped, lender.ID, 0.3, fmt.Sprintf("paid back the %d coins %s lent me", l.N, firstName(lender.Name)))
			continue
		}
		if today == l.Due+4 {
			r := lender.NPC.R(borrower.ID)
			r.Trust = math.Max(-100, r.Trust-12)
			r.Aff = math.Max(-100, r.Aff-5)
			r.Resent += 8
			lender.NPC.Remember(w, MemBrokenPromise, borrower.ID, -0.5, fmt.Sprintf("is late paying back the %d coins I lent", l.N))
		}
	}
	// asking
	var hard []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Kind != KNPC || a.Removed || n.Dead || isChild(a) || n.Away != "" || n.Region != "" || a.Coins >= 4 {
			continue
		}
		if w.owesAnyone(a.ID) {
			continue // they won't ask twice
		}
		hard = append(hard, a)
	}
	sort.Slice(hard, func(i, j int) bool { return hard[i].ID < hard[j].ID })
	for _, a := range hard {
		var best *Actor
		bs := 0.0
		for _, b := range w.Actors {
			m := b.NPC
			if m == nil || b == a || b.Kind != KNPC || b.Removed || m.Dead || isChild(b) || b.Coins < 40 {
				continue
			}
			r := m.Rel[a.ID]
			if r == nil || r.Aff < 25 || r.Trust < -10 {
				continue
			}
			if s := r.Aff + r.Trust + 30*m.Tr.Generous; s > bs {
				best, bs = b, s
			}
		}
		if best == nil {
			continue
		}
		n := min(20, max(8, best.Coins/8))
		best.Coins -= n
		a.Coins += n
		w.Loans = append(w.Loans, &Loan{Item: INone, N: n, Lender: best.ID, Borrower: a.ID, Due: today + 7})
		a.NPC.Remember(w, MemHelped, best.ID, 0.4, fmt.Sprintf("lent me %d coins when I was short", n))
		best.NPC.Remember(w, MemHelped, a.ID, 0.2, fmt.Sprintf("lent %s %d coins", firstName(a.Name), n))
	}
}

// owesAnyone: an unpaid loan of coin in their name.
func (w *World) owesAnyone(id int) bool {
	for _, l := range w.Loans {
		if !l.Done && l.Borrower == id && l.Item == INone {
			return true
		}
	}
	return false
}
