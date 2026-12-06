package game

import (
	"strings"
	"testing"
)

// Travelling fighters have lives after the ring: in time they retire to a
// farm, a school or an inn, as suits them; the realm hears; they stop
// coming to the valley's tourneys; and in their town you can train at the
// school (a real lesson in their style), stay at the inn or visit.
func TestFightersRetire(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	d := tourneyDefOf("bouts")
	w.announceTourney(d, w.dayIndex()+3)
	tt := w.tourneyFor("bouts", w.dayIndex()+3)
	var fs []*Actor
	for i := 0; i < 6 && len(fs) < 3; i++ {
		tt.Day += 977 // different dice for each new face
		if a := w.visitingFighter(tt); a != nil && !containsActor(fs, a) {
			fs = append(fs, a)
		}
	}
	if len(fs) == 0 {
		t.Fatal("no travelling fighters")
	}
	// one who's won enough to have a name: a school
	a := fs[0]
	n := a.NPC
	n.Wins = 5
	n.Bio = strings.Replace(n.Bio, "is saving for a farm of their own", "wants a name that'll be remembered", 1)
	for i := 0; i < 2000 && n.Retired == ""; i++ {
		w.Clock += 1440
		w.fighterLivesDay()
	}
	if n.Retired != retSchool || n.Teaches == "" || !strings.Contains(n.Title, "school") {
		t.Fatalf("a famous fighter didn't open a school: %q %q", n.Retired, n.Title)
	}
	heard := false
	for _, nw := range w.Realm.News {
		heard = heard || strings.Contains(nw.Text, a.Name) && strings.Contains(nw.Text, "school")
	}
	if !heard {
		t.Fatal("the realm never heard")
	}
	// they don't come back to fight
	for i := 0; i < 20; i++ {
		tt.Day += 977
		if v := w.visitingFighter(tt); v == a {
			t.Fatal("a retired fighter came back to fight")
		}
	}
	// in their town: a real lesson in their style
	town := w.homeTown(a)
	p := w.Player
	p.P.Away = town
	w.Clock = float64(w.dayIndex()-w.DayOffset)*1440 + 10*60
	p.St = p.MaxSt
	var train func(*Game) bool
	m := &JourneyMenu{}
	w.townOptions(g, func(s string, f func(*Game) bool) {
		if strings.HasPrefix(s, "Train at "+firstName(a.Name)) {
			train = f
		}
	}, m)
	if train == nil {
		t.Fatal("no school to train at in their town")
	}
	before := w.styleLevel(p, n.Teaches)
	p.Coins = 50
	train(g)
	for k := 0; k < 100000 && g.skipTo != 0; k++ {
		g.Update()
	}
	if w.styleLevel(p, n.Teaches) <= before {
		t.Fatalf("a lesson at the school taught nothing: %s", m.msg)
	}
	// one saving for a farm buys one
	if len(fs) > 1 {
		b := fs[1]
		b.NPC.Bio = strings.Replace(b.NPC.Bio, b.NPC.Bio[strings.Index(b.NPC.Bio, " who ")+5:], "is saving for a farm of their own.", 1)
		b.NPC.Wins = 0
		w.retireFighter(b)
		if b.NPC.Retired != retFarm {
			t.Fatalf("saving for a farm, and retired to %q", b.NPC.Retired)
		}
	}
}
