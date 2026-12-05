package game

import (
	"strings"
	"testing"
)

func TestArrangements(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	dorrin, hettie, gil := w.ByName["Dorrin Ashby"], w.ByName["Hettie Crumb"], w.ByName["Gil Barrow"]
	for _, a := range []*Actor{dorrin, hettie, gil} {
		a.Sleeping = false
	}
	opt := ""
	for _, o := range g.talkOptions(dorrin) {
		if strings.HasPrefix(o.label, "Arrange") {
			opt = o.label
		}
	}
	if !strings.Contains(opt, "firewood") {
		t.Fatalf("Dorrin offers %q", opt)
	}
	if msg := w.ArrangeService(dorrin, "firewood"); !strings.Contains(msg, "Come back") {
		t.Fatalf("arranged with an empty purse: %q", msg)
	}
	p.Coins = 100
	w.ArrangeService(dorrin, "firewood")
	w.ArrangeService(hettie, "bread")
	w.ArrangeService(gil, "watering")
	if len(p.P.Services) != 3 || p.Coins != 100-10-8-5 {
		t.Fatalf("services %d, coins %d", len(p.P.Services), p.Coins)
	}
	// a crop of your own on the allotment
	a := w.Allotment
	c := w.put(w.Over, OCrop, a[0], a[1], 0, 0, cropArt(1, 0))
	c.Var, c.Owner, c.Planted = 1, p, true
	// the first day of the week: paid, delivered, watered
	for w.WeekDay() != 0 {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 8*60
	coins := p.Coins
	w.postMorning()
	if p.Coins != coins-23 {
		t.Fatalf("weekly payments: %d -> %d", coins, p.Coins)
	}
	wood, bread := false, false
	for _, m := range p.P.Post {
		wood = wood || m.Gift == IFirewood && m.GiftN == 6
		bread = bread || m.Gift == IBread
	}
	if !wood || !bread || !c.Lit {
		t.Fatalf("deliveries: wood %v, bread %v, watered %v", wood, bread, c.Lit)
	}
	// stop one
	w.StopService(hettie, "bread")
	if p.P.hasService("bread") != nil {
		t.Fatal("the bread didn't stop")
	}
	// next week, nothing to pay with: it lapses
	p.Coins, p.P.Bank = 0, 0
	w.Clock += 7 * 1440
	w.postMorning()
	if len(p.P.Services) != 0 {
		t.Fatal("arrangements continued unpaid")
	}
	lapsed := false
	for _, m := range p.P.Post {
		lapsed = lapsed || m.Subject == "Our arrangement"
	}
	if !lapsed {
		t.Fatal("nobody wrote to say it had stopped")
	}
}
