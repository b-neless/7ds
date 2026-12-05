package game

import (
	"fmt"
	"math"
	"strings"
)

// The hearth tax. Everyone with a house of their own owes the Wardens a
// little each season for the roads, the watch and the bridge. Once you own
// a house, the Captain writes at the start of every season; pay any Warden
// by the eighth. Late, and there's a fee and a reminder; a whole season in
// arrears, and the Wardens bar your door until it's settled. Paying when
// asked earns their respect.

const (
	hearthTax = 8
	taxDueDay = 8
	taxLate   = 2
)

// taxHouse: the house you're taxed on (yours, not a spouse's: they pay
// their own).
func (w *World) taxHouse() *Building {
	p := w.Player
	if p == nil {
		return nil
	}
	for _, b := range w.Buildings {
		if b.Owner == p && (b.Kind == BHouse || b.Kind == BCabin || b.Kind == BFarmhouse) {
			return b
		}
	}
	return nil
}

// taxOwed: everything owed right now.
func (pd *PlayerData) taxOwed() int { return pd.TaxDue + pd.TaxArrears }

// taxCollector: who signs the letters.
func (w *World) taxCollector() *Actor {
	var any *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.NPC.Dead || a.NPC.Role != RoleWarden {
			continue
		}
		if strings.HasPrefix(a.Name, "Captain") {
			return a
		}
		if any == nil {
			any = a
		}
	}
	return any
}

func (w *World) taxLetter(subject, body string) {
	m := Mail{From: "the Wardens of Thistledown", Sign: "The Wardens", Subject: subject, Body: body, Day: w.dayIndex()}
	if c := w.taxCollector(); c != nil {
		m.From, m.Sign = c.Name, firstName(c.Name)
	}
	w.sendLetter(m)
}

// taxDay: the morning's business with the hearth tax.
func (w *World) taxDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Dead || p.Name == "" {
		return
	}
	pd := p.P
	b := w.taxHouse()
	if b == nil {
		return
	}
	switch w.SeasonDay() {
	case 1:
		season := w.Year()*4 + w.Season()
		if pd.TaxSeason == season {
			return
		}
		if pd.TaxSeason == 0 {
			// the first season you own it is on the house
			pd.TaxSeason = season
			return
		}
		pd.TaxSeason = season
		if pd.TaxDue > 0 {
			if pd.TaxArrears > 0 && !pd.TaxBarred {
				pd.TaxArrears += pd.TaxDue
				pd.TaxDue = hearthTax
				pd.TaxBarred = true
				b.Locked = true
				w.taxLetter("Your door is barred", fmt.Sprintf("You have paid nothing for two seasons. By order of the Wardens your door is barred until the %d gold owed is settled. Any Warden can take it.", pd.taxOwed()))
				return
			}
			pd.TaxArrears += pd.TaxDue
		}
		pd.TaxDue = hearthTax
		body := fmt.Sprintf("The hearth tax for %s is %d gold, for the roads, the watch and the bridge. Pay any Warden by the %d%s.", MonthNames[w.Season()], hearthTax, taxDueDay, ordinal(taxDueDay))
		if pd.TaxArrears > 0 {
			body += fmt.Sprintf(" You still owe %d from last season; settle both, or we'll have to bar your door.", pd.TaxArrears)
		}
		w.taxLetter("Hearth tax", body)
	case taxDueDay + 1:
		if pd.TaxDue > 0 && !pd.TaxLate {
			pd.TaxLate = true
			pd.TaxDue += taxLate
			w.taxLetter("Hearth tax: overdue", fmt.Sprintf("Your hearth tax was due yesterday. With the late fee it's now %d gold. Don't make us come knocking.", pd.taxOwed()))
		}
	}
}

// PayTax settles everything owed with a Warden.
func (w *World) PayTax(warden *Actor) string {
	p := w.Player
	pd := p.P
	owed := pd.taxOwed()
	if owed <= 0 {
		return "You don't owe us anything. Off you go."
	}
	if p.Coins < owed {
		return fmt.Sprintf("That's %d gold. You've %d on you; come back when you have it all.", owed, p.Coins)
	}
	p.Coins -= owed
	early := pd.TaxArrears == 0 && !pd.TaxLate
	pd.TaxDue, pd.TaxArrears, pd.TaxLate = 0, 0, false
	msg := pickAmb(w, "Paid in full. I'll mark the book.", "That's you square with the Wardens. Thank you.", "Good. The bridge thanks you, and so do I.")
	if pd.TaxBarred {
		pd.TaxBarred = false
		if b := w.taxHouse(); b != nil {
			b.Locked = false
		}
		msg = "Paid in full. I'll send someone to take the bar off your door."
	}
	if early && warden.NPC != nil {
		r := warden.NPC.R(p.ID)
		r.Respect = math.Min(100, r.Respect+3)
	}
	w.Sound("coin", nil)
	return msg + fmt.Sprintf(" (Paid %d gold.)", owed)
}

// taxBarred: the Wardens' bar keeps you out of your own house.
func (w *World) taxBarred(a *Actor, b *Building) bool {
	return a.P != nil && a.P.TaxBarred && b.Owner == a
}
