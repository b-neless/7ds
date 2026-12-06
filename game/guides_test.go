package game

import (
	"strings"
	"testing"
)

// LIFE §81: a villager who knows the valley leads you somewhere for a few
// coins, waits if you fall behind, and is paid when you're there together.
func TestHireAGuide(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	var guide *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && w.canGuide(a) && a.NPC.Role != RoleWarden {
			guide = a
			break
		}
	}
	if guide == nil {
		t.Skip("no one to guide")
	}
	spots := w.guideSpots()
	if len(spots) < 3 {
		t.Fatalf("only %d places to be shown: %v", len(spots), spots)
	}
	var to guideSpot
	for _, s := range spots {
		if s.Name == "the old watchtower" {
			to = s
		}
	}
	if to.Name == "" {
		to = spots[0]
	}
	guide.Sleeping, guide.NPC.Act = false, nil
	w.Teleport(guide, w.Over, p.X+TS, p.Y)
	w.Teleport(p, w.Over, guide.X-TS, guide.Y)
	if p.Map != w.Over {
		t.Skip("not outdoors")
	}
	guide.NPC.R(p.ID).Aff = 0
	p.Coins = 50
	fee := w.guideFee(guide, to)
	msg := w.HireGuide(guide, to)
	if !strings.Contains(msg, "Keep up") {
		t.Fatalf("hiring: %q", msg)
	}
	// stay behind: they wait
	runMinutes(w, 20)
	if dist(guide.X, guide.Y, to.X, to.Y) < 3*TS && dist(guide.X, guide.Y, p.X, p.Y) > 5*TS {
		t.Fatal("they went on without you")
	}
	// follow them
	gc := guide.Coins
	i := 0
	for ; i < 400 && guide.NPC.Act != nil && strings.HasPrefix(guide.NPC.Act.Label, "guiding"); i++ {
		// a couple of steps behind them, out of their way
		dx, dy := to.X-guide.X, to.Y-guide.Y
		l := dist(0, 0, dx, dy) + 1
		w.Teleport(p, guide.Map, guide.X-dx/l*2.5*TS, guide.Y-dy/l*2.5*TS)
		runMinutes(w, 1)
	}
	if act := guide.NPC.Act; act != nil {
		t.Logf("after %d minutes: %q step %d/%d failed %v", i, act.Label, act.I, len(act.Steps), act.Failed)
	}
	if dist(guide.X, guide.Y, to.X, to.Y) > 3*TS {
		t.Fatalf("never got there (%.0f tiles off)", dist(guide.X, guide.Y, to.X, to.Y)/TS)
	}
	if p.Coins != 50-fee || guide.Coins != gc+fee || !p.P.Codex["place:"+capFirst(to.Name)] {
		t.Fatalf("not paid (%d, fee %d) or not remembered", p.Coins, fee)
	}
}
