package game

import (
	"strings"
	"testing"
)

// A plot bought on credit: a quarter down, yours at once, the rest a
// season at a time into the village chest (taken when due if you have it,
// paid early if you like); fall behind past a season's grace and it goes
// back, and the council won't give you credit again.
func TestLandOnCredit(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	vp := w.pol()
	var pl *Plot
	for _, x := range vp.Plots {
		if x.Owner == 0 {
			pl = x
			break
		}
	}
	if pl == nil {
		t.Skip("no free plot")
	}
	down := creditDown(pl)
	p.Coins = down - 1
	if s := w.BuyPlotOnCredit(pl); pl.Owner != 0 || !strings.Contains(s, "down") {
		t.Fatalf("bought without the money down: %s", s)
	}
	p.Coins = down + 3
	chest := vp.Chest
	if s := w.BuyPlotOnCredit(pl); pl.Owner != p.ID || pl.Owes != pl.Price-down || vp.Chest != chest+down || p.Coins != 3 {
		t.Fatalf("credit purchase went wrong: %s (owes %d)", s, pl.Owes)
	}
	// one at a time
	for _, x := range vp.Plots {
		if x.Owner == 0 {
			p.Coins += 1000
			if s := w.BuyPlotOnCredit(x); x.Owner != 0 || !strings.Contains(s, "first") {
				t.Fatalf("a second plot on credit: %s", s)
			}
			p.Coins -= 1000
			break
		}
	}
	// the first payment falls due and is taken from your purse
	owed := pl.Owes
	p.Coins = 500
	w.Clock = float64(pl.PayDue-w.DayOffset)*1440 + 8*60
	w.politicsDay()
	if pl.Owes != owed-pl.Install || p.Coins != 500-pl.Install {
		t.Fatalf("the season's payment wasn't taken (owes %d, was %d)", pl.Owes, owed)
	}
	// pay one early
	if s := w.PayOnPlot(pl); !strings.Contains(s, "Paid") {
		t.Fatalf("couldn't pay early: %s", s)
	}
	// then fall behind: grace, then it goes back
	p.Coins = 0
	w.Clock = float64(pl.PayDue-w.DayOffset)*1440 + 8*60
	w.politicsDay()
	if pl.Owner != p.ID {
		t.Fatal("no grace")
	}
	w.Clock += float64(DaysPerSeason) * 1440
	w.politicsDay()
	if pl.Owner != 0 || !p.P.Defaulted {
		t.Fatal("never went back after the grace")
	}
	p.Coins = 1000
	if s := w.BuyPlotOnCredit(pl); pl.Owner != 0 || !strings.Contains(s, "won't sell") {
		t.Fatalf("credit again after letting one go: %s", s)
	}
	// what the chest holds pays for the works
	if wk := w.currentWork(); wk != nil && len(wk.needs()) > 0 {
		vp.Chest = 1000
		w.BuildingByKind(BStore).Stock[wk.needs()[0]] += 5 // the store has some in
		before := 0
		for _, n := range wk.Have {
			before += n
		}
		for d := 0; d < 7; d++ {
			w.Clock += 1440
			w.chestDay()
		}
		after := 0
		for _, n := range wk.Have {
			after += n
		}
		if after <= before && vp.Chest == 1000 {
			t.Fatal("the chest bought nothing for the works in a week")
		}
	}
}
