package game

import (
	"strings"
	"testing"
)

// The Winter Wendrun: a bracket at the Kettle's table; each game really
// played out by the rules, throw by throw; you play from your seat at the
// Kettle; a champion is crowned; no bout hurts; no book or hat at a table.
func TestWinterWendrun(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	d := tourneyDefOf("wendrun")
	if d == nil {
		t.Fatal("no Wendrun championship")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("wendrun", w.dayIndex()+1)
	p := w.Player
	p.Coins = 10
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't register: %s", msg)
	}
	if fightTourney(tt) {
		t.Fatal("a book and a hat at a board-game table")
	}
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour-0.3 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	if len(tt.Entrants) < 2 {
		t.Skip("nobody else entered")
	}
	// sit at the Kettle for it
	kettle := w.BuildingByKind(BTavern)
	m, cx, cy, _ := w.venue(tt)
	stay := func() {
		if p.Map != m {
			w.Teleport(p, m, cx, cy+2*TS)
		}
	}
	_ = kettle
	for i := 0; i < 8*60 && tt.State < 2; i++ {
		stay()
		runMinutes(w, 1)
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no champion (state %d): %s", tt.State, strings.Join(w.bracketLines(tt), "; "))
	}
	played := false
	for _, mt := range tt.Matches {
		if !mt.Done || mt.Win == 0 && mt.B != 0 {
			t.Fatal("a game left undecided")
		}
		if strings.Contains(mt.How, "throws") {
			played = true
		}
		if mt.A == p.ID || mt.B == p.ID {
			if mt.How == "walkover" && mt.Win != p.ID {
				t.Fatalf("you sat at the Kettle and still didn't get to play: %s", mt.How)
			}
		}
	}
	t.Logf("%s", strings.Join(w.bracketLines(tt), "; "))
	if !played {
		t.Fatal("no game was played out by the rules")
	}
	for _, id := range tt.Entrants {
		if a := w.actorByID(id); a != nil && a.NPC != nil && a.NPC.Injured {
			t.Fatal("hurt at a board game")
		}
	}
	// the rules themselves play out: the stronger player wins more often
	wins := 0
	for s := uint64(0); s < 200; s++ {
		if playBoard(wendrun, [2]float64{0.95, 0.3}, s).Winner == 0 {
			wins++
		}
	}
	if wins <= 100 {
		t.Fatalf("skill counts for nothing at Wendrun: %d of 200", wins)
	}
}
