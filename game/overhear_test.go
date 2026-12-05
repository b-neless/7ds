package game

import (
	"strings"
	"testing"
)

// Stand near two villagers gossiping and you hear it; too far and you
// don't; sneaking you hear from further; it all goes on the Rumours page.
func TestOverhearingGossip(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	marta, bram := w.ByName["Marta Hollis"], w.ByName["Bram Ironvale"]
	w.Teleport(marta, w.Over, 70*TS, 50*TS)
	w.Teleport(bram, w.Over, 71*TS, 50*TS)
	gossip := func(who *Actor) *Conv {
		ev := w.NewEvent(EvHeroic, who, nil, "the square", 0.6, false)
		marta.NPC.Knows[ev.ID] = true
		return &Conv{A: marta, B: bram, Ev: ev, EvText: w.eventText(ev, marta)}
	}
	// too far
	w.Teleport(p, w.Over, 70*TS, 59*TS)
	c := gossip(bram)
	w.overhear(c)
	if p.P.Heard[c.Ev.ID] {
		t.Fatal("overheard from nine tiles off")
	}
	// near enough
	w.Teleport(p, w.Over, 70*TS, 53*TS)
	c = gossip(bram)
	w.overhear(c)
	if !p.P.Heard[c.Ev.ID] {
		t.Fatal("didn't overhear from three tiles")
	}
	rs := p.P.Rumours
	if len(rs) == 0 || !strings.Contains(rs[len(rs)-1].How, "Overheard Marta telling Bram") {
		t.Fatalf("rumours: %+v", rs)
	}
	// sneaking, a little further off
	w.Teleport(p, w.Over, 70*TS, 55.5*TS)
	p.P.Sneaking = true
	c = gossip(bram)
	w.overhear(c)
	p.P.Sneaking = false
	if !p.P.Heard[c.Ev.ID] {
		t.Fatal("sneaking, didn't overhear from five and a half tiles")
	}
	// about you
	w.Teleport(p, w.Over, 70*TS, 52*TS)
	c = gossip(p)
	w.Messages = nil
	w.overhear(c)
	found := false
	for _, m := range w.Messages {
		found = found || strings.Contains(m.Text, "talking about you")
	}
	if !found {
		t.Fatal("no word that they're talking about you")
	}
	// at their elbow, plainly listening
	w.Teleport(p, w.Over, 70.5*TS, 51*TS)
	before := marta.NPC.R(p.ID).Aff
	for i := 0; i < 20 && marta.NPC.R(p.ID).Aff == before; i++ {
		w.overhear(gossip(bram))
	}
	if marta.NPC.R(p.ID).Aff >= before {
		t.Fatal("nobody minded you listening in at their elbow")
	}
	// told to your face goes in too
	ev := w.NewEvent(EvHeroic, bram, nil, "the forge", 0.9, false)
	marta.NPC.Knows[ev.ID] = true
	w.rumour(marta)
	if last := p.P.Rumours[len(p.P.Rumours)-1]; last.Ev != ev.ID || last.How != "Marta told you" {
		t.Fatalf("told rumour noted as %+v", last)
	}
	jm := &JournalMenu{tab: jtRumours}
	if rows := jm.rows(g); len(rows) < 5 || !strings.HasPrefix(rows[0], "Day ") {
		t.Fatalf("rumours page: %v", rows)
	}
}
