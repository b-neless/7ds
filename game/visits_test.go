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

func TestSupperGuests(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	hettie := w.ByName["Hettie Crumb"]
	hettie.Sleeping = false
	r := hettie.NPC.R(p.ID)
	r.Aff, r.Fam = 40, 30
	opt := false
	for _, o := range g.talkOptions(hettie) {
		opt = opt || o.label == "Come round for supper tomorrow?"
	}
	if !opt {
		t.Fatal("no way to invite a friend")
	}
	w.InviteToSupper(hettie)
	v := w.Visit
	if v == nil || !v.Invited || v.Day != w.dayIndex()+1 {
		t.Fatal("the invitation didn't stick")
	}
	w.Clock = float64(v.Day-w.DayOffset)*1440 + 18.4*60
	cx, cy := cottage.Center()
	w.Teleport(p, cottage.Map, cx, cy-10)
	hettie.NPC.Act = nil
	for i := 0; i < 9 && w.BuildingAt(hettie.Map, hettie.X, hettie.Y) != cottage; i++ {
		runMinutes(w, 10)
	}
	if w.BuildingAt(hettie.Map, hettie.X, hettie.Y) != cottage {
		t.Fatal("the guest never arrived")
	}
	hettie.Sleeping = false
	serve := false
	for _, o := range g.talkOptions(hettie) {
		serve = serve || o.label == "Serve supper"
	}
	if !serve {
		t.Fatal("nothing to offer the guest")
	}
	if msg := w.ServeSupper(hettie); !strings.Contains(msg, "nothing") {
		t.Fatalf("served supper from an empty larder: %q", msg)
	}
	p.Inv.Add(IStew, 1)
	aff := r.Aff
	if msg := w.ServeSupper(hettie); !strings.Contains(msg, "stew") || r.Aff < aff+6 || p.Inv.Count(IStew) != 0 {
		t.Fatalf("serving supper: %q", msg)
	}
	// ask someone and be out: that stings
	gil := w.ByName["Gil Barrow"]
	gr := gil.NPC.R(p.ID)
	gr.Aff, gr.Fam = 50, 30
	w.Visit = nil
	w.InviteToSupper(gil)
	v = w.Visit
	w.Clock = float64(v.Day-w.DayOffset)*1440 + 18.4*60
	tav := w.BuildingByKind(BTavern)
	tx, ty := tav.Center()
	w.Teleport(p, tav.Map, tx, ty)
	gil.NPC.Act = nil
	aff = gr.Aff
	runMinutes(w, 110)
	if gr.Aff >= aff || gil.NPC.RecallAbout(p.ID, MemBrokenPromise) == nil {
		t.Fatal("standing up a supper guest cost nothing")
	}
}
