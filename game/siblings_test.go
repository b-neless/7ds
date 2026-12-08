package game

import (
	"strings"
	"testing"
)

// Brothers and sisters (BIRTH §105, §118): a big brother or sister minds a
// little one; near in age they play and squabble; each kept, and felt.
func TestBrothersAndSisters(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	mo := w.actorByID(p.P.Parents[0])
	fa := w.actorByID(p.P.Parents[1])
	sib := w.Birth(mo, fa)
	if sib == nil {
		t.Skip("no brother or sister to be had")
	}
	ageTo(g, 4)
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	sib.NPC.Born = w.dayIndex() - 12*DaysPerYear // (controlled: a big one of twelve)
	run := func(want string) bool {
		for i := 0; i < 40; i++ {
			w.Teleport(sib, p.Map, p.X+TS, p.Y)
			sib.Sleeping, p.Sleeping = false, false
			w.siblingsDay()
			for _, m := range w.devOf(p).Memories {
				if strings.Contains(m.Text, want) && m.Who == sib.ID {
					return true
				}
			}
			w.Clock += 1440
		}
		return false
	}
	if !run("minded by my big") {
		t.Fatal("a big brother or sister never minded the little one")
	}
	sib.NPC.Born = w.dayIndex() - int(w.ageYears(p)/growScale(p)*DaysPerYear) - DaysPerYear // (and one a year older)
	if !run("played") && !run("squabbled") {
		t.Fatal("brothers and sisters near in age never played or squabbled")
	}
}
