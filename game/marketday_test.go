package game

import "testing"

func toWeekDay(w *World, wd int, hour float64) {
	for w.WeekDay() != wd {
		w.Clock += 1440
	}
	w.Clock = float64(w.Day()-1)*1440 + hour*60
}

// On Starday the stalls stay open till three, people go browsing, and
// your own stall does better business.
func TestMarketDay(t *testing.T) {
	w := newTestWorld(t)
	w.ensureCommonStall()
	d := stallDefs["Fish stall"]
	toWeekDay(w, 2, 14)
	if w.marketDay() {
		t.Fatal("market day on a Wyndsday")
	}
	_, to := w.marketHours(d)
	if to != d.to {
		t.Fatal("market hours on an ordinary day")
	}
	p := w.Player
	s := p.P.stall()
	s.Goods[IApple] = 5
	ordinary := w.stallRate(s)
	toWeekDay(w, marketWeekDay, 7)
	if !w.marketDay() {
		t.Fatal("no market on Starday")
	}
	if _, to := w.marketHours(d); to < 15 {
		t.Fatal("stalls close early on market day")
	}
	w.Clock = float64(w.Day()-1)*1440 + 14*60
	if w.stallRate(s) <= ordinary {
		t.Fatal("no extra trade on market day")
	}
	// the morning
	w.Clock = float64(w.Day()-1)*1440 + 7*60
	browsed := map[string]bool{}
	for i := 0; i < 6*60*60; i++ {
		w.Step(tick)
		if i%60 == 0 {
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "browsing the market" {
					browsed[a.Name] = true
				}
			}
		}
	}
	if len(browsed) == 0 {
		t.Fatal("nobody went to the market")
	}
	t.Logf("browsing: %v", browsed)
}
