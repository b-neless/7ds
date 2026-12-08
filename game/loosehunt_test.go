package game

import (
	"strings"
	"testing"
)

// A loose boar is hunted down (ZOO, community response): a boar out of a
// pen goes on the notice board, and the Wardens go out after it by day;
// about the fields, they come up with it and kill it; it's posted, and the
// owner hears. One gone off into the country they track by day, and give
// up after three days if they haven't found it.
func TestLooseBoarIsHunted(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if len(w.hunters()) == 0 {
		t.Skip("no Wardens")
	}
	var recs []*Animal
	si := spIdx("boar")
	for _, an := range w.Eco.Animals {
		if an.alive() && int(an.Sp) == si && len(recs) < 2 {
			shown := false
			for _, a := range w.Actors {
				shown = shown || actorRec(a) == an.ID
			}
			if !shown {
				recs = append(recs, an)
			}
		}
	}
	if len(recs) < 2 {
		t.Skip("no boar")
	}
	m := w.Over
	var wd *Actor
	for _, a := range w.hunters() {
		if a.NPC.Role == RoleWarden {
			wd = a
		}
	}
	x, y := wd.X+8*TS, wd.Y
	if wd.Map != m {
		x, y = p.X+8*TS, p.Y
	}
	boar := w.SpawnWild(m, x, y, WildBoar)
	boar.Wild.Rec = recs[0].ID
	day := float64(int(w.Clock/1440)) * 1440
	w.Clock = day + 11*60
	w.looseWarning(recs[0], p.ID)
	if len(w.Hunts) != 1 || !strings.Contains(strings.Join(w.Notices, " "), "loose") {
		t.Fatal("no hunt, or no notice")
	}
	w.huntsHour()
	for i := 0; i < 60*60*3 && !w.Hunts[0].Done; i++ {
		w.Step(tick)
		if int(w.Clock)%60 == 0 && w.Hour() < 19 {
			w.huntsHour()
		}
	}
	if !w.Hunts[0].Done || !boar.Removed || recs[0].alive() {
		t.Fatalf("the boar wasn't hunted down (done %v, removed %v, alive %v)", w.Hunts[0].Done, boar.Removed, recs[0].alive())
	}
	if !strings.Contains(strings.Join(w.Notices, " "), "hunted down") {
		t.Fatal("not posted")
	}
	// one off in the country: tracked by day, or given up after three days
	w.looseWarning(recs[1], 0)
	h := w.Hunts[len(w.Hunts)-1]
	for d := 0; d < 5 && !h.Done; d++ {
		w.Clock = day + float64(d+1)*1440 + 15*60
		w.huntsHour()
		w.Clock = day + float64(d+1)*1440 + 15*60 + 1
	}
	if !h.Done {
		t.Fatal("hunting it for ever")
	}
}
