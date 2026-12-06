package game

import (
	"strings"
	"testing"
)

// LIFE §68: keeping at a trade for days: shifts wherever someone will
// take you on, paid from their purses; or days behind your market stall,
// rented each morning, selling to real customers.
func TestWorkAndStallRoutines(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	for w.IsRestDay() || w.Weather.Raining() {
		w.Clock += 1440
		w.Weather = NewWeather()
	}
	w.Clock = float64(w.Day()-1)*1440 + 8.5*60
	p.Inv.Add(IBread, 6)
	p.P.RentDays = 5
	purses := 0
	for _, a := range w.Actors {
		if a.NPC != nil {
			purses += a.Coins
		}
	}
	coins := p.Coins
	if msg := g.StartRoutine("work", 2); msg != "" {
		t.Fatal(msg)
	}
	for i := 0; i < 60000 && g.routine != nil; i++ {
		g.Update()
		if g.UI.top() != nil && !g.UI.TopIs("time") {
			g.UI.reset()
		}
	}
	if !strings.Contains(g.routineReport, "shifts worked") || p.Coins <= coins {
		t.Fatalf("two days for hire: %q (coins %d to %d)", g.routineReport, coins, p.Coins)
	}
	after := 0
	for _, a := range w.Actors {
		if a.NPC != nil {
			after += a.Coins
		}
	}
	if after >= purses {
		t.Fatal("the wages came from nowhere: no one's purse is lighter")
	}
	t.Logf("work: %s", g.routineReport)
	// a stall
	for w.IsRestDay() || w.Weather.Raining() {
		w.Clock += 1440
		w.Weather = NewWeather()
	}
	w.Clock = float64(w.Day()-1)*1440 + 8.2*60
	p.Coins = 60
	for _, id := range []ItemID{IApple, IPie, IHoney, IFlowers, ICarrot} {
		p.Inv.Add(id, 6)
	}
	w.RentStall(p)
	for _, id := range []ItemID{IApple, IPie, IHoney, IFlowers, ICarrot} {
		w.SetOut(p, id, 6)
	}
	if msg := g.StartRoutine("stall", 1); msg != "" {
		t.Fatal(msg)
	}
	for i := 0; i < 60000 && g.routine != nil; i++ {
		g.Update()
		if g.UI.top() != nil && !g.UI.TopIs("time") {
			g.UI.reset()
		}
	}
	if p.P.Stall == nil || p.P.Stall.Sold == 0 {
		t.Fatalf("a day at the stall sold nothing: %q", g.routineReport)
	}
	t.Logf("stall: %s", g.routineReport)
}
