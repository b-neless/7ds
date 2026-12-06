package game

import (
	"fmt"
	"math"
)

// Lending clothes and horses, on the same terms as tools and books (in
// sharing.go): who lent what to whom, until when, and what's thought of a
// promise broken.
//
// Clothes. Lend a villager a cloak, a hood, a jerkin and they wear it
// while it's theirs to wear, and give it back with the rest. Cold or wet
// through, ask a friend for a cloak and they'll take the one off their
// own back for you (and go without until you bring it back).
//
// Horses. Gil Barrow will let you have one of his for three days: free to
// a friend, for a hire fee to anyone else. It's yours to ride, feed and
// lead while you have it; bring it back to him (near enough to see it)
// and he takes it home. Bring it back blown or hungry and he'll say so;
// keep it past the day and he minds, as anyone would.

// clothing: something worn that changes how you look (not a relic, not
// the Wardens' own cloak, which is earned).
func clothing(id ItemID) bool {
	it := Items[id]
	if it == nil || it.Look == nil || it.Cat == CatQuest || id == IWardenCloak {
		return false
	}
	switch it.Slot {
	case SlotHead, SlotBody, SlotCloak, SlotFeet:
		return true
	}
	return false
}

// wearLent: a villager puts on the clothes you've lent them.
func (w *World) wearLent(a *Actor, id ItemID) {
	if a.NPC == nil || !clothing(id) {
		return
	}
	a.NPC.WearsLent = id
	w.dressForWeather()
}

// unequipTake: take something you're wearing off, to hand it back.
func (w *World) unequipTake(p *Actor, id ItemID) bool {
	if p.P == nil {
		return false
	}
	for s, e := range p.P.Equip {
		if e == id {
			p.P.Equip[s] = INone
			w.RefreshLook(p)
			return true
		}
	}
	return false
}

// cloakBack: their own cloak on their back again.
func (w *World) cloakBack(a *Actor) {
	n := a.NPC
	n.CloakLent = false
	if a.Sheet != nil && plainLook(a).Cape {
		w.gearOf(a)[SlotCloak] = ITravelCloak
	}
	w.dressForWeather()
}

// hasCloak: you've a cloak on or in the bag.
func hasCloak(p *Actor) bool {
	if p.P != nil && p.P.Equip[SlotCloak] != INone {
		return true
	}
	for id, n := range p.Inv.Items {
		if n > 0 && Items[id] != nil && Items[id].Slot == SlotCloak {
			return true
		}
	}
	return false
}

// BorrowCloak: ask for the cloak off their back.
func (w *World) BorrowCloak(p, npc *Actor) string {
	n := npc.NPC
	r := n.R(p.ID)
	switch {
	case isChild(npc):
		return "\"Mine wouldn't fit you!\""
	case n.CloakLent:
		return "\"You've got it already!\""
	case w.owesUnpaid(p.ID, npc.ID):
		return "\"You've not given back what I lent you last time.\""
	case hasCloak(p):
		return "\"You've a cloak of your own, haven't you?\""
	}
	cold := p.P != nil && (p.P.Wet > 0.5 || p.P.Needs.Warmth < 35)
	if r.Aff < 25 && !(cold && r.Aff >= 10) || r.Trust < -10 {
		return "\"My cloak? I'll be needing that myself.\""
	}
	n.CloakLent = true
	delete(w.gearOf(npc), SlotCloak)
	p.Inv.Add(ITravelCloak, 1)
	w.Loans = append(w.Loans, &Loan{Item: ITravelCloak, N: 1, Lender: npc.ID, Borrower: p.ID, Due: w.dayIndex() + 2, OffBack: true})
	r.Aff = math.Min(100, r.Aff+1)
	w.dressForWeather()
	if cold {
		return "\"Look at the state of you. Here, take mine; bring it back in a couple of days.\" (Put it on from your pack.)"
	}
	return "\"Go on, take it. Back in two days, mind, before the weather turns.\" (Put it on from your pack.)"
}

// ---- horses

const (
	horseLoanDays = 3
	horseHireDay  = 4 // coins a day, to anyone who isn't a friend
)

// lentHorse: the horse you have of someone's, and the loan.
func (w *World) lentHorse(p *Actor) (*Actor, *Loan) {
	for _, l := range w.Loans {
		if !l.Done && l.Horse != 0 && l.Borrower == p.ID {
			return w.loanHorse(l), l
		}
	}
	return nil, nil
}

// loanHorse: the horse a loan is of (found again by its owners after a
// load, when every actor has a new number).
func (w *World) loanHorse(l *Loan) *Actor {
	if h := w.actorByID(l.Horse); h != nil && h.Horse != nil && h.Horse.Lent == l.Lender {
		return h
	}
	for _, a := range w.Actors {
		if a.Horse != nil && !a.Removed && a.Horse.Lent == l.Lender && a.Horse.Owner == l.Borrower {
			l.Horse = a.ID
			return a
		}
	}
	return nil
}

// hireTerms: what Gil asks of you for one of his horses.
func (w *World) hireTerms(p, gil *Actor) int {
	if gil.NPC.R(p.ID).Aff >= 40 {
		return 0
	}
	return horseHireDay * horseLoanDays
}

// BorrowHorse: one of Gil's horses for three days.
func (w *World) BorrowHorse(p, gil *Actor) string {
	if h, _ := w.lentHorse(p); h != nil {
		return "\"You've one of mine already. Bring " + h.Name + " back first.\""
	}
	if w.owesUnpaid(p.ID, gil.ID) {
		return "\"Not till you've brought back what you had off me last time.\""
	}
	if gil.NPC.R(p.ID).Trust < -10 {
		return "\"Lend you a horse? I'd not see her again.\""
	}
	fee := w.hireTerms(p, gil)
	if p.Coins < fee {
		return fmt.Sprintf("\"%d coins for three days, and she's yours to ride. Come back when you've got it.\"", fee)
	}
	p.Coins -= fee
	gil.Coins += fee
	name := horseNames[int(hash01(fmt.Sprintf("hire%d", w.dayIndex()))*float64(len(horseNames)))%len(horseNames)]
	coat := int(hash01(fmt.Sprintf("hirecoat%d", w.dayIndex())) * float64(len(horseCoats)))
	h := w.SpawnHorse(gil.Map, gil.X+30, gil.Y+10, coat%len(horseCoats), name, p.ID)
	if gil.Map != w.Over {
		h.Map = w.Over
		h.X, h.Y = tileCenter(40, 62)
	}
	hs := h.Horse
	hs.Lent = gil.ID
	hs.Trained, hs.Saddle, hs.Bridle = 3, true, true
	hs.Bond, hs.FedDay = 20, w.today1()
	w.Loans = append(w.Loans, &Loan{Lender: gil.ID, Borrower: p.ID, Due: w.dayIndex() + horseLoanDays, Horse: h.ID, Fee: fee})
	if fee == 0 {
		return fmt.Sprintf("\"Take %s. No charge, for a friend. Three days, and bring her back fed.\"", name)
	}
	return fmt.Sprintf("\"%s's saddled and bridled. %d coins for three days; bring her back fed and not run into the ground.\"", name, fee)
}

// returnHorse: the horse back to Gil, if it's here to be seen.
func (w *World) returnHorse(p, gil *Actor, l *Loan) string {
	h := w.loanHorse(l)
	if h == nil || h.Removed {
		l.Done = true
		return "\"Gone? You've lost my horse?\""
	}
	if h.Map != gil.Map || dist(h.X, h.Y, gil.X, gil.Y) > 6*TS {
		return "\"Where is she, then? Bring her here where I can see her.\""
	}
	if p.Riding == h {
		w.Dismount(p)
	}
	r := gil.NPC.R(p.ID)
	hs := h.Horse
	var say string
	switch {
	case hs.Tire > 0.6:
		r.Aff = math.Max(-100, r.Aff-5)
		say = "\"She's blown! What have you been doing with her?\""
	case w.today1()-hs.FedDay > 1:
		r.Aff = math.Max(-100, r.Aff-4)
		say = "\"She's hungry. Did you feed her at all?\""
	case w.dayIndex() <= l.Due:
		r.Trust = math.Min(100, r.Trust+5)
		r.Aff = math.Min(100, r.Aff+2)
		say = "\"Back on the day, and looked after. Any time.\""
	default:
		r.Trust = math.Min(100, r.Trust+1)
		say = "\"Late, but she's back. Next time say if you need her longer.\""
	}
	l.Done = true
	h.Removed = true // back to his paddock
	return say
}
