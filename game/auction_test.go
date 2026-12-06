package game

import (
	"strings"
	"testing"
)

// What the kinless dead leave is really kept at the chapel; unclaimed a
// while, it's sold at auction in the square: posted, cried lot by lot,
// bid for by you and by villagers who'd want it, paid for into the poor
// box; unsold lots go back; it all survives a save.
func TestChapelAuction(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	// a body with no heir, laid to rest: its things go to the chapel
	o := w.put(w.Over, OProp, 60, 50, 0, 0, nil)
	o.Items = map[ItemID]int{ISword: 1, IBread: 3, IGoldCoin: 5}
	w.layToRest(o, nil)
	if len(w.ChapelKeep) != 1 || w.PoorBox != 5 {
		t.Fatalf("not kept at the chapel: %d kept, poor box %d", len(w.ChapelKeep), w.PoorBox)
	}
	// not sold before kin have had their time
	w.auctionDay()
	if w.Auction != nil {
		t.Fatal("sold off at once")
	}
	w.Clock += float64(auctionKeepDays) * 1440
	w.auctionDay()
	a := w.Auction
	if a == nil || len(a.Lots) != 2 || len(w.ChapelKeep) != 0 {
		t.Fatal("no auction called")
	}
	posted := false
	for _, n := range w.Notices {
		posted = posted || strings.Contains(n, "auction")
	}
	if !posted {
		t.Fatal("not on the board")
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
	p = w.Player
	a = w.Auction
	if a == nil || len(a.Lots) != 2 {
		t.Fatal("the auction was lost in the save")
	}
	// the day: in the square
	w.Clock = float64(a.Day-w.DayOffset)*1440 + 13.9*60
	x, y := auctionSpot()
	p.Coins = 200
	before := p.Coins
	box := w.PoorBox
	bid := false
	for i := 0; i < 300 && !a.Done; i++ {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		if p.Map != w.Over || dist(p.X, p.Y, x, y) > 3*TS {
			w.Teleport(p, w.Over, x, y+2*TS)
		}
		if w.auctionOn() && a.Cur == 0 && a.LastAt > 0 && !bid {
			if msg := w.BidAtAuction(p); !strings.Contains(msg, "You bid") {
				t.Fatalf("couldn't bid: %s", msg)
			}
			bid = true
		}
		runMinutes(w, 1)
	}
	if !a.Done {
		t.Fatal("the auction never finished")
	}
	sold := 0
	for _, l := range a.Lots {
		if l.Sold {
			sold++
			buyer := w.actorByID(l.By)
			if buyer == nil || buyer.Inv.Count(l.Item) < l.N {
				t.Fatal("a lot sold and never handed over")
			}
		}
	}
	if sold == 0 {
		t.Fatal("nothing sold, with you bidding")
	}
	spent := before - p.Coins
	if w.PoorBox-box != a.Took || spent > a.Took {
		t.Fatalf("the money doesn't add up: took %d, poor box up %d, you spent %d", a.Took, w.PoorBox-box, spent)
	}
	// unsold lots went back to the chapel
	for _, l := range a.Lots {
		if !l.Sold {
			back := false
			for _, k := range w.ChapelKeep {
				back = back || k.Items[l.Item] > 0
			}
			if !back {
				t.Fatal("an unsold lot vanished")
			}
		}
	}
}
