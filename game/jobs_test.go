package game

import (
	"strings"
	"testing"
)

// Ask someone at work for a shift: three hours, paid from their purse,
// once a day; not drunk, not bloody, not half asleep.
func TestOddJobs(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var boss *Actor
	for i := 0; i < 12*60*60 && boss == nil; i++ {
		w.Step(tick)
		if i%600 != 0 {
			continue
		}
		for _, a := range w.Actors {
			if a.NPC != nil && !a.Removed {
				if j, why := w.jobFor(a); j != nil && why == "" {
					boss = a
					break
				}
			}
		}
	}
	if boss == nil {
		t.Fatal("nobody in the village had a shift going all day")
	}
	pd := p.P
	pd.Drink = 6
	if _, why := w.jobFor(boss); !strings.Contains(why, "state") {
		t.Fatalf("hired drunk: %q", why)
	}
	pd.Drink = 0
	pd.Blood = 0.8
	if _, why := w.jobFor(boss); !strings.Contains(why, "washed") {
		t.Fatalf("hired bloody: %q", why)
	}
	pd.Blood = 0
	pd.Needs.Energy, pd.Needs.Hunger = 80, 80
	coins, bc := p.Coins, boss.Coins
	start := w.Clock
	msg := g.WorkShift(boss)
	if g.skipTo == 0 || !strings.HasSuffix(msg, "#close") {
		t.Fatalf("the shift didn't start: %q", msg)
	}
	w.Clock = g.skipTo
	g.skipTo = 0
	g.skipDone()
	if p.Coins <= coins || boss.Coins >= bc || p.Coins-coins != bc-boss.Coins {
		t.Fatalf("pay: you %d->%d, %s %d->%d", coins, p.Coins, boss.Name, bc, boss.Coins)
	}
	if w.Clock-start < 179 {
		t.Fatal("the shift was short")
	}
	if pd.ShiftsDone != 1 {
		t.Fatal("the shift wasn't counted")
	}
	if _, why := w.jobFor(boss); why == "" && w.Day() == int(start/1440)+1 {
		t.Fatal("two shifts for the same boss in a day")
	}
}
