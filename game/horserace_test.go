package game

import (
	"strings"
	"testing"
)

// The Harvest Gallop: held by the farmer; horses from his string lent to
// riders without one; villagers really ride the course on them, their
// horses under them all the way; you ride yours round the flags in
// order; first past the post wins and the rest are placed by when they
// came in; the string goes back to the farmer after, and everyone's down
// from the saddle.
func TestHarvestGallop(t *testing.T) {
	w := newTestWorld(t)
	d := tourneyDefOf("gallop")
	if d == nil {
		t.Fatal("no horse race")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("gallop", w.dayIndex()+1)
	if org := w.tOrg(tt); org == nil || org.NPC.Role != RoleFarmer {
		t.Fatal("the farmer doesn't hold it")
	}
	p := w.Player
	p.Coins = 20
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
	course := raceCourse()
	// to the start, and up on the horse you're lent
	var mine *Actor
	for i := 0; i < 90 && (w.race == nil || !w.race.started); i++ {
		if mine == nil && w.race != nil {
			if rd := w.race.rider(p.ID); rd != nil {
				mine = rd.Horse
				if !rd.Lent || mine.Horse.Lent == 0 {
					t.Fatal("not lent a horse from the string")
				}
			}
		}
		if mine != nil && p.Riding == nil {
			w.Teleport(p, w.Over, course[0][0], course[0][1])
			mine.X, mine.Y = p.X, p.Y
			if why := w.Mount(p, mine); why != "" {
				t.Fatalf("can't mount the lent horse: %s", why)
			}
		}
		runMinutes(w, 1)
	}
	if w.race == nil || !w.race.started {
		t.Fatal("the race never started")
	}
	// villagers in the saddle, riding
	riding := 0
	type at struct{ x, y float64 }
	was := map[int]at{}
	for _, rd := range w.race.riders {
		a := w.actorByID(rd.ID)
		if a != p && rd.Out == "" {
			if a.Riding != rd.Horse {
				t.Fatalf("%s isn't up on %s", a.Name, rd.Horse.Name)
			}
			riding++
			was[a.ID] = at{a.X, a.Y}
		}
	}
	if riding == 0 {
		t.Fatal("no villager rode")
	}
	// round the flags in order (you: a flag a few minutes apart)
	for i, c := range course[1:] {
		runMinutes(w, 4)
		w.Teleport(p, w.Over, c[0], c[1])
		w.Player.Riding.X, w.Player.Riding.Y = p.X, p.Y
		if w.race != nil {
			runMinutes(w, 0.05)
			if rd := w.race.rider(p.ID); rd != nil && rd.Next != i+2 && rd.Done == 0 {
				t.Fatalf("flag %d not counted (next %d)", i+1, rd.Next)
			}
		}
	}
	// mid-race, the villagers' horses are under them, far from the start
	if w.race != nil {
		for _, rd := range w.race.riders {
			a := w.actorByID(rd.ID)
			if a == p || rd.Out != "" || rd.Done != 0 {
				continue
			}
			if dist(a.X, a.Y, rd.Horse.X, rd.Horse.Y) > 1 {
				t.Fatalf("%s's horse isn't under them", a.Name)
			}
			if dist(a.X, a.Y, was[a.ID].x, was[a.ID].y) < 10*TS {
				t.Fatalf("%s hasn't ridden anywhere", a.Name)
			}
		}
	}
	for i := 0; i < 60 && tt.State < 2; i++ {
		runMinutes(w, 1)
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no winner: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	t.Log(strings.Join(w.bracketLines(tt), "; "))
	home := 0
	for _, m := range tt.Matches {
		if m.How == "marked" && strings.Contains(m.What, "home in") {
			home++
		}
	}
	if home < 2 {
		t.Fatal("fewer than two came home")
	}
	// the string's back with the farmer, everyone's down
	for _, h := range w.Actors {
		if h.Horse != nil && !h.Removed && h.Horse.Lent != 0 {
			if o := w.actorByID(h.Horse.Owner); o != nil && (o.NPC != nil || o == p) {
				t.Fatalf("%s is still out with %s", h.Name, o.Name)
			}
		}
	}
	for _, id := range tt.Entrants {
		if a := w.actorByID(id); a != nil && a.NPC != nil && (a.Riding != nil || a.Speed > 60) {
			t.Fatalf("%s is still in the saddle or at a gallop", a.Name)
		}
	}
	if p.Riding != nil {
		t.Fatal("still up on the farmer's horse")
	}
}
