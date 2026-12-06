package game

import "testing"

// LIFE §146: a villager short of coin borrows from a friend; the money
// moves; it's paid back when they have it, or the friendship pays.
func TestVillagersLendToOneAnother(t *testing.T) {
	w := newTestWorld(t)
	var a, b *Actor
	for _, x := range w.Actors {
		if x.NPC == nil || x.Kind != KNPC || isChild(x) {
			continue
		}
		if a == nil {
			a = x
		} else if b == nil {
			b = x
		}
	}
	for _, x := range w.Actors {
		if x.NPC != nil && x != a && x != b {
			x.Coins = 10 // not hard up, and not able to lend
		}
	}
	a.Coins, b.Coins = 1, 100
	b.NPC.R(a.ID).Aff, b.NPC.R(a.ID).Trust = 60, 20
	total := a.Coins + b.Coins
	w.villagersLendDay()
	if a.Coins <= 1 || a.Coins+b.Coins != total || !w.owesAnyone(a.ID) {
		t.Fatalf("no loan: %d and %d", a.Coins, b.Coins)
	}
	lent := a.Coins - 1
	// they earn, and pay it back
	a.NPC.Tr.Diligent = 1
	a.Coins += 30
	for d := 0; d < 10 && w.owesAnyone(a.ID); d++ {
		w.Clock += 1440
		w.villagersLendDay()
	}
	if w.owesAnyone(a.ID) || b.Coins != 100-lent+lent {
		t.Fatalf("not paid back: %d owed, lender has %d", lent, b.Coins)
	}
	// one who never pays sours it
	a.Coins = 1
	a.NPC.Tr.Diligent = 0
	w.villagersLendDay()
	if !w.owesAnyone(a.ID) {
		t.Fatal("no second loan")
	}
	a.Coins = 0
	trust := b.NPC.R(a.ID).Trust
	for d := 0; d < 12; d++ {
		w.Clock += 1440
		w.villagersLendDay()
	}
	if b.NPC.R(a.ID).Trust >= trust || b.NPC.RecallAbout(a.ID, MemBrokenPromise) == nil {
		t.Fatal("an unpaid debt cost nothing")
	}
}
