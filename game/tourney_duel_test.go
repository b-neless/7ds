package game

import (
	"strings"
	"testing"
)

// The Archive's Weaving Duel: the keeper of the Archive organises it (a
// school holding a contest); only the gifted may stand between the stones;
// the stones go up in the square; every duel is woven out weave by weave
// until a ward breaks (or it's given on the stronger ward), your weaves
// cost your own mana, nobody is hurt, and there's a champion.
func TestWeavingDuel(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	d := tourneyDefOf("duel")
	if d == nil {
		t.Fatal("no Weaving Duel")
	}
	gifted := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && w.gifted(a) && w.AgeOf(a) >= 16 {
			gifted++
		}
	}
	if gifted < 2 {
		t.Skip("fewer than two gifted villagers")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("duel", w.dayIndex()+1)
	if org := w.tOrg(tt); org == nil || org != w.archiveKeeper() {
		t.Fatal("the Archive doesn't hold its duel")
	}
	if fightTourney(tt) {
		t.Fatal("a duel treated as a fight in the ring")
	}
	p := w.Player
	p.Coins = 10
	// a player with no gift can't enter; with one, can
	aff := p.P.Aff
	p.P.Aff = -1
	if msg := w.Register(tt); tt.entered(p.ID) || !strings.Contains(msg, "gift") {
		t.Fatalf("entered without a gift: %s", msg)
	}
	p.P.Aff = aff
	if p.MaxMP <= 0 {
		p.MaxMP, p.MP = 60, 60
	}
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't register: %s", msg)
	}
	for _, id := range tt.Entrants {
		if a := w.actorByID(id); a != nil && !w.gifted(a) {
			t.Fatalf("%s entered without a gift", a.Name)
		}
	}
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour-0.3 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	if len(tt.Entrants) < 2 {
		t.Skip("nobody else entered")
	}
	hp := map[int]float64{}
	for _, id := range tt.Entrants {
		if a := w.actorByID(id); a != nil {
			hp[id] = a.HP
		}
	}
	mp0 := p.MP
	spent := false
	for i := 0; i < 8*60 && tt.State < 2; i++ {
		// stand at whichever stone you're called to
		if m := tt.match(); m != nil && (m.A == p.ID || m.B == p.ID) {
			side := 0
			if m.B == p.ID {
				side = 1
			}
			if !atStone(p, side) {
				x, y := duelSpot(side)
				w.Teleport(p, w.Over, x, y)
			}
		}
		if p.MP < mp0 {
			spent = true
		}
		runMinutes(w, 1)
		if tt.State == 1 && w.tring != nil && len(w.tring.posts) < 2 {
			t.Fatal("the ward stones didn't go up")
		}
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no champion (state %d): %s", tt.State, strings.Join(w.bracketLines(tt), "; "))
	}
	woven := false
	for _, mt := range tt.Matches {
		if !mt.Done || mt.Win == 0 && mt.B != 0 {
			t.Fatal("a duel left undecided")
		}
		if strings.Contains(mt.How, "weaves") || strings.Contains(mt.How, "stronger ward") {
			woven = true
		}
		if (mt.A == p.ID || mt.B == p.ID) && mt.How == "walkover" && mt.Win != p.ID {
			t.Fatal("you stood at your stone and didn't get to duel")
		}
	}
	t.Logf("%s", strings.Join(w.bracketLines(tt), "; "))
	if !woven {
		t.Fatal("no duel was woven out")
	}
	if !spent {
		t.Fatal("your weaves cost you no mana")
	}
	for id, h := range hp {
		if a := w.actorByID(id); a != nil && (a.HP < h-1 || a.NPC != nil && a.NPC.Injured) {
			t.Fatalf("%s was hurt in a duel of wards", a.Name)
		}
	}
}
