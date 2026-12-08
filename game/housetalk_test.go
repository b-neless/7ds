package game

import (
	"strings"
	"testing"
)

// Household talk (BIRTH §113): of an evening at home, two of the
// household talk about real things and the child there hears it; a child
// old enough tells a parent about their day.
func TestHouseholdTalk(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 6)
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	home := w.homeOfParents(p)
	if home == nil {
		t.Skip("no home")
	}
	x, y := w.insidePoint(home)
	var grown []*Actor
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead {
			grown = append(grown, a)
		}
	}
	if len(grown) < 2 {
		t.Skip("one parent at home")
	}
	day := float64(w.dayIndex()) * 1440
	talked := ""
	for m := 0; m < 200 && talked == ""; m++ {
		w.Clock = day + 19*60 + float64(m)
		w.Teleport(p, home.Map, x, y)
		p.Sleeping = false
		for i, a := range grown {
			w.Teleport(a, home.Map, x+float64(i+1)*TS/2, y)
			a.Sleeping, a.BubbleT = false, 0
		}
		w.householdTalk()
		for _, a := range grown {
			if a.BubbleT > 0 {
				talked = a.Bubble
			}
		}
	}
	if talked == "" {
		t.Fatal("the household never talked of an evening")
	}
	w.rememberChildhood(p, 0, "found a bird's nest in the hedge,")
	if got := w.tellYourDay(grown[0]); !strings.Contains(got, "bird's nest") {
		t.Fatalf("telling them about your day: %q", got)
	}
}
