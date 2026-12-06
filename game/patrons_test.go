package game

import (
	"strings"
	"testing"
)

// A villager of means puts on a contest of their own (LIFE §52): their
// coin in the purse, their name on the notice, a free day a week or so
// off; on the day they open and run it, and the purse goes to the winner.
// About one year in two, never twice in a year.
func TestPatronPutsOnAContest(t *testing.T) {
	w := newTestWorld(t)
	var a *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && x.Kind == KNPC && !isChild(x) && w.livingFree(x) && patronKind(x) == "dancing" {
			a = x
			break
		}
	}
	if a == nil {
		t.Skip("nobody to be a patron")
	}
	a.Coins = 600
	tt := w.patronAnnounce(a)
	if tt == nil {
		t.Fatal("no contest put on")
	}
	if tt.OrgID != a.ID || w.tOrg(tt) != a || tt.Gold != 40 || a.Coins != 560 {
		t.Fatalf("not theirs, or not their coin: org %d gold %d coins %d", tt.OrgID, tt.Gold, a.Coins)
	}
	if tt.Day-w.dayIndex() < 6 || (tt.Day%DaysPerSeason)+1 == festivalDay {
		t.Fatal("not a free day a week or so off")
	}
	found := false
	for _, n := range w.Notices {
		found = found || strings.HasPrefix(n, a.Name+"'s ")
	}
	if !found {
		t.Fatal("no notice in their name")
	}
	for i := 0; i < 20*1440 && tt.State < 2; i += 30 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 30)
		if tt.State == 1 && i%120 == 0 {
			jx, jy := w.judgeSpot(tt)
			if dist(a.X, a.Y, jx, jy) > 6*TS && w.Hour() > tt.def().Hour+0.5 {
				t.Logf("the patron isn't at their post at %.1f", w.Hour())
			}
		}
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("their contest never ran: state %d, %s", tt.State, strings.Join(w.bracketLines(tt), "; "))
	}
	if tt.Gold != 0 {
		t.Fatal("the purse wasn't paid out")
	}
	// once a year at most
	before := len(w.Tourneys)
	a.Coins = 600
	clock := w.Clock
	for d := 0; d < DaysPerYear && StartYear+w.dayIndex()/DaysPerYear == tt.Year; d++ {
		w.patronsDay()
		w.Clock += 1440
	}
	w.Clock = clock
	mine := 0
	for _, x := range w.Tourneys[before:] {
		if x.OrgID == a.ID && x.Year == tt.Year {
			mine++
		}
	}
	if mine > 0 {
		t.Fatal("a second one the same year")
	}
}
