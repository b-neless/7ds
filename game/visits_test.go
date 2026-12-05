package game

import (
	"strings"
	"testing"
)

func TestFriendsCallRound(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	hettie := w.ByName["Hettie Crumb"]
	hettie.NPC.R(p.ID).Aff = 70

	// friends do arrange to call, now and then
	arranged := false
	for i := 0; i < 30 && !arranged; i++ {
		w.Clock += 1440
		w.visitsDay()
		arranged = w.Visit != nil
	}
	if !arranged {
		t.Fatal("no friend called in a month")
	}

	// at home: a knock, and in they come
	day := w.dayIndex() + 1
	w.Clock = float64(day-w.DayOffset)*1440 + 17.9*60
	w.Visit = &Visit{Who: hettie.ID, Day: day, Hour: 18, Gift: IBread}
	cx, cy := cottage.Center()
	w.Teleport(p, cottage.Map, cx, cy-10)
	hettie.NPC.Act = nil
	runMinutes(w, 70)
	if !w.Visit.Told {
		t.Fatalf("Hettie never knocked (doing %v)", hettie.NPC.Act)
	}
	if w.BuildingAt(hettie.Map, hettie.X, hettie.Y) != cottage {
		t.Fatalf("Hettie didn't come in (doing %v at %.0f,%.0f)", hettie.NPC.Act, hettie.X, hettie.Y)
	}
	hettie.Sleeping = false
	opt := false
	for _, o := range g.talkOptions(hettie) {
		opt = opt || o.label == "Thanks for coming by"
	}
	if !opt {
		t.Fatal("no way to thank her")
	}
	bread, aff := p.Inv.Count(IBread), hettie.NPC.R(p.ID).Aff
	if msg := w.ThankVisitor(hettie); !strings.Contains(msg, "leaves you") || p.Inv.Count(IBread) != bread+1 || hettie.NPC.R(p.ID).Aff <= aff {
		t.Fatalf("thanks: %q", msg)
	}

	// out: a note through the door instead
	day += 2
	w.Clock = float64(day-w.DayOffset)*1440 + 17.9*60
	w.Visit = &Visit{Who: hettie.ID, Day: day, Hour: 18}
	tav := w.BuildingByKind(BTavern)
	tx, ty := tav.Center()
	w.Teleport(p, tav.Map, tx, ty)
	hettie.NPC.Act = nil
	runMinutes(w, 100)
	note := false
	for _, m := range p.P.Post {
		note = note || m.Subject == "I called round" && m.From == hettie.Name
	}
	if !note {
		t.Fatal("no note when you were out")
	}
}
