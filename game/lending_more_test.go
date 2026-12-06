package game

import (
	"strings"
	"testing"
)

// Clothes lent both ways: a friend takes the cloak off their back for you
// and goes without until it's back; a hood you lend is worn while it's
// theirs and comes back with the rest.
func TestLendingClothes(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.SetWeather(WClear)
	w.Weather.Rain, w.Weather.Snow = 0, 0
	p := w.Player
	p.P.Equip[SlotCloak] = INone
	for id := range p.Inv.Items {
		if Items[id] != nil && Items[id].Slot == SlotCloak {
			delete(p.Inv.Items, id)
		}
	}
	a := villager(w)
	n := a.NPC
	n.R(p.ID).Aff = 30
	// a cloak off their back: in cloak weather so they'd be wearing one
	w.Clock = float64(w.dayIndex())*1440 + 6*60
	for w.Season() != 2 {
		w.Clock += 1440 * DaysPerSeason
	}
	w.dressForWeather()
	if !a.Sheet.Look.Cape {
		t.Fatal("not wearing a cloak on a cold autumn morning")
	}
	msg := w.BorrowCloak(p, a)
	if !n.CloakLent || p.Inv.Count(ITravelCloak) != 1 {
		t.Fatalf("no cloak lent: %s", msg)
	}
	if a.Sheet.Look.Cape {
		t.Fatal("still wearing the cloak they've lent you")
	}
	back := false
	a.Sleeping = false
	for _, o := range g.talkOptions(a) {
		back = back || o.label == "Give back what you borrowed"
	}
	if !back {
		t.Fatal("no way to give it back")
	}
	// wear it, then give it back off your own back
	p.Inv.Take(ITravelCloak, 1)
	p.P.Equip[SlotCloak] = ITravelCloak
	if msg := w.ReturnLoan(p, a); n.CloakLent || p.P.Equip[SlotCloak] != INone {
		t.Fatalf("the cloak didn't go back: %s", msg)
	}
	if !a.Sheet.Look.Cape {
		t.Fatal("back, but they're not wearing it")
	}
	// a hood lent to them is worn
	w.Clock += 6 * 60 // midday: no cloak weather
	w.dressForWeather()
	if a.Sheet.Look.Hat == HatHood {
		t.Skip("they wear a hood of their own")
	}
	p.Inv.Add(IHoodItem, 1)
	w.LendTo(p, a, IHoodItem, 1)
	if a.Sheet.Look.Hat != HatHood || n.WearsLent != IHoodItem {
		t.Fatal("not wearing the hood you lent them")
	}
	// they bring it back (by three days late at the latest) and take it off
	for i := 0; i < 6 && n.WearsLent != INone; i++ {
		w.Clock += 1440
		w.loansDay()
	}
	if n.WearsLent != INone || p.Inv.Count(IHoodItem) != 1 {
		t.Fatal("the hood never came back")
	}
	if a.Sheet.Look.Hat == HatHood {
		t.Fatal("still wearing your hood after giving it back")
	}
}

// One of Gil's horses for three days: hired by a stranger, free to a
// friend; yours to ride; it survives a save; it goes back only if it's
// there to be seen; kept too long, he minds.
func TestBorrowingAHorse(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	gil := w.ByName["Gil Barrow"]
	if gil == nil {
		t.Fatal("no Gil")
	}
	gil.NPC.R(p.ID).Aff = 0
	p.Coins = 50
	before := gil.Coins
	msg := w.BorrowHorse(p, gil)
	h, l := w.lentHorse(p)
	if h == nil || p.Coins != 50-horseHireDay*horseLoanDays || gil.Coins != before+horseHireDay*horseLoanDays {
		t.Fatalf("hire went wrong: %s (coins %d)", msg, p.Coins)
	}
	if h.Horse.Owner != p.ID || h.Horse.Lent != gil.ID || l.Due != w.dayIndex()+horseLoanDays {
		t.Fatal("whose horse it is, and until when, isn't kept")
	}
	if why := w.Mount(p, h); why != "" {
		t.Fatalf("can't ride the hired horse: %s", why)
	}
	w.Dismount(p)
	if again := w.BorrowHorse(p, gil); !strings.Contains(again, "already") {
		t.Fatalf("lent a second horse: %s", again)
	}
	// it survives a save
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p, gil = w.Player, w.ByName["Gil Barrow"]
	h, l = w.lentHorse(p)
	if h == nil || h.Horse.Lent != gil.ID {
		t.Fatal("the hired horse was lost in the save")
	}
	// far off, he can't take it back
	h.Map, h.X, h.Y = w.Over, gil.X+40*TS, gil.Y
	if s := w.ReturnLoan(p, gil); !strings.Contains(s, "Where is she") || l.Done {
		t.Fatalf("handed back a horse that isn't there: %s", s)
	}
	h.Map, h.X, h.Y = gil.Map, gil.X+TS, gil.Y
	h.Horse.FedDay, h.Horse.Tire = w.today1(), 0
	trust := gil.NPC.R(p.ID).Trust
	w.ReturnLoan(p, gil)
	if !l.Done || !h.Removed || gil.NPC.R(p.ID).Trust <= trust {
		t.Fatal("brought back on the day, and not taken back gladly")
	}
	// a friend's is free; kept too long, he minds
	gil.NPC.R(p.ID).Aff = 60
	coins := p.Coins
	w.BorrowHorse(p, gil)
	if p.Coins != coins {
		t.Fatal("a friend was charged")
	}
	_, l = w.lentHorse(p)
	trust = gil.NPC.R(p.ID).Trust
	for w.dayIndex() <= l.Due+2 {
		w.Clock += 1440
		w.loansDay()
	}
	if gil.NPC.R(p.ID).Trust >= trust {
		t.Fatal("kept past the day and he doesn't mind")
	}
}
