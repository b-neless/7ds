package game

import (
	"strings"
	"testing"
)

// A grandparent comes to visit (BIRTH §239): of a rest day afternoon a
// grandparent from another house walks round, spends the hour with the
// child, and both keep it.
func TestAGrandparentVisits(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 3)
	home := w.homeOfParents(p)
	pars := w.playerParents()
	if home == nil || len(pars) == 0 {
		t.Skip("no home")
	}
	var gp *Actor
	for _, par := range pars {
		for _, id := range par.NPC.Parents {
			if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead && a.NPC.Home != home {
				gp = a
			}
		}
	}
	if gp == nil {
		for _, a := range w.Actors { // (controlled: a grandmother of another house, if the valley gives none)
			if a.NPC != nil && !a.NPC.Dead && w.AgeOf(a) > 50 && a.NPC.Home != nil && a.NPC.Home != home {
				gp = a
				pars[0].NPC.Parents[0] = a.ID
				break
			}
		}
	}
	if gp == nil {
		t.Skip("no grandparent")
	}
	x, y := w.insidePoint(home)
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	came := false
	for d := 0; d < 40 && !came; d++ {
		w.Clock = float64(w.dayIndex()+1)*1440 + 14*60
		if !w.IsRestDay() {
			continue
		}
		w.Teleport(p, home.Map, x, y)
		gp.Sleeping, p.Sleeping = false, false
		gp.NPC.Act = nil
		w.grandparentsVisit()
		if gp.NPC.Act == nil || gp.NPC.Act.Label != "visiting the grandchild" {
			continue
		}
		for i := 0; i < 60*60*3 && !came; i++ {
			w.Teleport(p, home.Map, x, y)
			w.Step(tick)
			for _, m := range w.devOf(p).Memories {
				came = came || m.Who == gp.ID && strings.Contains(m.Text, "came to visit")
			}
		}
	}
	if !came {
		t.Fatal("no grandparent ever came round")
	}
}
