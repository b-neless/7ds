package game

import (
	"math"
	"strings"
	"testing"
)

// The Midwinter Vigil: out on the common from dusk to the midnight bell in
// the real cold; villagers go in when their nerve gives out against how
// chilled they are; you stay as long as you're warm enough and on the
// common; those who see midnight are placed above those who went in, and
// there's a winner.
func TestMidwinterVigil(t *testing.T) {
	w := newTestWorld(t)
	w.Clock = float64(3*DaysPerSeason+4)*1440 + 12*60 // midwinter
	d := tourneyDefOf("vigil")
	if d == nil {
		t.Fatal("no vigil")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("vigil", w.dayIndex()+1)
	p := w.Player
	p.Coins = 10
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't enter: %s", msg)
	}
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour-0.3 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	if len(tt.Entrants) < 2 {
		t.Skip("nobody else entered")
	}
	x, y := vigilSpot(7)
	var keen *Actor
	peak := 0.0
	for i := 0; i < 7*60 && tt.State < 2; i++ {
		if w.vigil != nil {
			w.Teleport(p, w.Over, x, y)
			p.P.Needs.Warmth = 80 // well wrapped up
			if keen == nil {
				for _, id := range tt.Entrants {
					if a := w.actorByID(id); a != nil && a.NPC != nil {
						keen = a
						break
					}
				}
			}
		}
		runMinutes(w, 1)
		if keen != nil && onCommon(keen) && w.vigil != nil && w.vigil.begun {
			peak = math.Max(peak, keen.NPC.Chill) // (out there: not after, home by the fire)
		}
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no winner: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	t.Log(strings.Join(w.bracketLines(tt), "; "))
	var you *TMatch
	sawIt, wentIn := 0, 0
	for _, m := range tt.Matches {
		if m.A == p.ID {
			you = m
		}
		if strings.Contains(m.What, "midnight") {
			sawIt++
		}
		if strings.Contains(m.What, " after ") {
			wentIn++
		}
	}
	if you == nil || !strings.Contains(you.What, "midnight") {
		t.Fatalf("you kept the vigil but weren't placed for it: %+v", you)
	}
	for _, m := range tt.Matches {
		if strings.Contains(m.What, " after ") && m.Score >= you.Score {
			t.Fatal("someone who went in was placed above someone who saw midnight")
		}
	}
	if keen != nil && peak == 0 {
		t.Fatal("a night on the common in midwinter, and not a chill")
	}
	_ = wentIn
	_ = sawIt
}

// Lighting a fire, or leaving the common, puts you out.
func TestVigilRules(t *testing.T) {
	w := newTestWorld(t)
	w.Clock = float64(3*DaysPerSeason+4)*1440 + 12*60
	d := tourneyDefOf("vigil")
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("vigil", w.dayIndex()+1)
	p := w.Player
	p.Coins = 10
	w.Register(tt)
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour-0.3 {
		runMinutes(w, 10)
	}
	if len(tt.Entrants) < 2 {
		t.Skip("nobody else entered")
	}
	x, y := vigilSpot(7)
	for i := 0; i < 60 && (w.vigil == nil || !w.vigil.begun); i++ {
		w.Teleport(p, w.Over, x, y)
		runMinutes(w, 1)
	}
	if w.vigil == nil || !w.vigil.begun {
		t.Fatal("the vigil didn't begin")
	}
	p.Inv.Add(IFirewood, 3)
	w.BuildCampfire(p)
	runMinutes(w, 2)
	if why := w.vigil.why[p.ID]; why != "warmed themselves at a fire" {
		t.Fatalf("lit a fire at the vigil and stayed in: %q", why)
	}
}
