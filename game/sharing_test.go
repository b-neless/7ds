package game

import (
	"strings"
	"testing"
)

// Things put down stay put and come back up; a loan comes back (and one
// not returned is minded); a shared meal feeds you both; the first taste
// tells you whether you like it; reading with someone teaches; a friend
// remembers the food you love and brings it.
func TestSharingThings(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	tx, ty := w.openMeadow(60, 40, 6, 4)
	x, y := tileCenter(tx+2, ty+1)
	w.Teleport(p, w.Over, x, y)
	// put down and pick up, across a save
	p.Inv.Add(IFlint, 2)
	w.DropItem(p, IFlint)
	w.DropItem(p, IFlint)
	var o *Object
	for _, ob := range w.Over.Objects {
		if ob.Kind == OItem && ItemID(ob.Var) == IFlint {
			o = ob
		}
	}
	if o == nil || o.Stage != 2 || p.Inv.Count(IFlint) != 0 {
		t.Fatal("put down two flints and they didn't lie together")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w, p = g.W, g.W.Player
	o = nil
	for _, ob := range w.Over.Objects {
		if ob.Kind == OItem && ItemID(ob.Var) == IFlint {
			o = ob
		}
	}
	if o == nil {
		t.Fatal("what you put down didn't survive a save")
	}
	w.PickUpItem(p, o)
	if p.Inv.Count(IFlint) != 2 {
		t.Fatal("couldn't pick them back up")
	}
	// lend, and it comes back
	friend := w.ByName["Hettie Crumb"]
	friend.NPC.R(p.ID).Aff = 40
	friend.NPC.Tr.Diligent = 1
	p.Inv.Add(IStoneAxe, 1)
	if msg := w.LendTo(p, friend, IStoneAxe, 2); !strings.Contains(msg, "back") || friend.Inv.Count(IStoneAxe) == 0 {
		t.Fatalf("couldn't lend: %q", msg)
	}
	for d := 0; d < 6 && p.Inv.Count(IStoneAxe) == 0; d++ {
		w.Clock += 1440
		w.loansDay()
	}
	if p.Inv.Count(IStoneAxe) == 0 {
		t.Fatal("the axe never came back")
	}
	// borrow, and don't give it back
	friend.Inv.Add(IHammer, 1)
	if msg := w.BorrowFrom(p, friend, 1); !strings.Contains(msg, "take my") {
		t.Fatalf("couldn't borrow: %q", msg)
	}
	trust := friend.NPC.R(p.ID).Trust
	for d := 0; d < 4; d++ {
		w.Clock += 1440
		w.loansDay()
	}
	if friend.NPC.R(p.ID).Trust >= trust || friend.NPC.RecallAbout(p.ID, MemBrokenPromise) == nil {
		t.Fatal("never giving back a loan went unminded")
	}
	if msg := w.BorrowFrom(p, friend, 1); !strings.Contains(msg, "don't think") {
		t.Fatalf("lent again with the last one unreturned: %q", msg)
	}
	w.ReturnLoan(p, friend)
	// a shared meal
	friend.NPC.Needs[NHunger] = 40
	p.P.Needs.Hunger = 40
	p.Inv.Items = map[ItemID]int{IBread: 1}
	friend.NPC.Dislikes = nil
	if msg := w.ShareMeal(p, friend); !strings.Contains(msg, "share") || friend.NPC.Needs[NHunger] <= 40 || p.P.Needs.Hunger <= 40 || p.Inv.Count(IBread) != 0 {
		t.Fatalf("no shared meal: %q", msg)
	}
	if _, ok := p.P.Tastes[IBread]; !ok {
		t.Fatal("no taste found out")
	}
	// reading together
	aldo := w.ByName["Brother Aldo"]
	p.Inv.Add(IBook, 1)
	if msg := w.ReadTogether(p, aldo); !strings.Contains(msg, "explains") {
		t.Fatalf("no reading together: %q", msg)
	}
	// a remembered favourite
	if l := w.TellFavourite(friend, newUtter("My favourite food is honey")); !strings.Contains(l, "Honey") {
		t.Fatalf("didn't take in the favourite: %q", l)
	}
	if w.giftFor(friend, IApple) != IHoney {
		t.Fatal("a friend who knows doesn't bring what you love")
	}
}
