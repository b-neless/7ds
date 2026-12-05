package game

import (
	"strings"
	"testing"
)

func TestHearthTax(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	pd := p.P
	morning := func(day int) {
		w.Clock = float64(day-w.DayOffset)*1440 + 8*60
		w.postMorning()
	}
	lastLetter := func() Mail {
		for i := len(pd.Post) - 1; i >= 0; i-- {
			if strings.HasPrefix(pd.Post[i].Subject, "Hearth tax") || strings.Contains(pd.Post[i].Subject, "barred") {
				return pd.Post[i]
			}
		}
		return Mail{}
	}

	// no house, no tax
	start := (w.dayIndex()/DaysPerSeason + 1) * DaysPerSeason
	morning(start)
	if pd.taxOwed() != 0 {
		t.Fatal("taxed without a house")
	}
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	if pd.taxOwed() != 0 {
		t.Fatal("taxed the day you bought it")
	}
	// the next season, the Captain writes
	next := start + DaysPerSeason
	morning(next)
	if pd.TaxDue != hearthTax || !strings.Contains(lastLetter().Body, "hearth tax") {
		t.Fatalf("no hearth tax letter (due %d)", pd.TaxDue)
	}
	if !strings.HasPrefix(lastLetter().From, "Captain") {
		t.Fatalf("the letter is from %q", lastLetter().From)
	}
	if !strings.Contains(lastLetter().Body, "8th") {
		t.Fatalf("no due date in %q", lastLetter().Body)
	}
	found := false
	for _, n := range w.calendarRows()[taxDueDay-1].notes {
		found = found || strings.HasPrefix(n, "Hearth tax due")
	}
	if !found {
		t.Fatal("the due date isn't on the calendar")
	}
	// late: a fee and a reminder
	morning(next + taxDueDay)
	if pd.TaxDue != hearthTax+taxLate || !strings.Contains(lastLetter().Subject, "overdue") {
		t.Fatalf("no late fee (due %d)", pd.TaxDue)
	}
	// a season unpaid: arrears
	morning(next + DaysPerSeason)
	if pd.TaxArrears != hearthTax+taxLate || pd.TaxDue != hearthTax || pd.TaxBarred {
		t.Fatalf("arrears %d, due %d, barred %v", pd.TaxArrears, pd.TaxDue, pd.TaxBarred)
	}
	// two: the door is barred
	morning(next + 2*DaysPerSeason)
	if !pd.TaxBarred || w.HasKey(p, cottage) {
		t.Fatal("the door isn't barred after two seasons unpaid")
	}
	// pay a Warden and it's lifted
	tobin := w.ByName["Tobin Reed"]
	tobin.Sleeping = false
	owed := pd.taxOwed()
	p.Coins = 5
	if msg := w.PayTax(tobin); pd.taxOwed() != owed || !strings.Contains(msg, "come back") {
		t.Fatalf("paid without the money: %q", msg)
	}
	opt := false
	for _, o := range g.talkOptions(tobin) {
		opt = opt || strings.HasPrefix(o.label, "Pay the hearth tax")
	}
	if !opt {
		t.Fatal("Wardens don't offer to take the tax")
	}
	p.Coins = 100
	w.PayTax(tobin)
	if pd.taxOwed() != 0 || pd.TaxBarred || !w.HasKey(p, cottage) || p.Coins != 100-owed {
		t.Fatalf("paying didn't settle it (owed %d, coins %d)", pd.taxOwed(), p.Coins)
	}
	// paying on time earns respect
	morning(next + 3*DaysPerSeason)
	before := tobin.NPC.R(p.ID).Respect
	w.PayTax(tobin)
	if tobin.NPC.R(p.ID).Respect <= before {
		t.Fatal("paying on time earns no respect")
	}
}
