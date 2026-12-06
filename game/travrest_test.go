package game

import (
	"strings"
	"testing"
)

// A traveller hurt in the valley with nowhere to mend: the elder puts a
// travellers' rest among the works; built, it has a cot kept for them,
// a hurt traveller is nursed there, and a hurt fighter stays till well.
func TestTravellersRest(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	if wk := w.currentWork(); wk != nil && wk.Key == "travrest" {
		t.Fatal("wanted before any traveller was hurt")
	}
	d := tourneyDefOf("bouts")
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("bouts", w.dayIndex()+1)
	f := w.visitingFighter(tt)
	for i := 0; f == nil && i < 10; i++ {
		tt.Day += 977
		f = w.visitingFighter(tt)
	}
	if f == nil {
		t.Fatal("no travelling fighter")
	}
	w.fighterArrives(f)
	tt.Visitors = append(tt.Visitors, f.ID)
	f.NPC.Injured = true
	w.planHeal(f)
	if w.TravHurt == 0 {
		t.Fatal("a hurt traveller went unnoticed")
	}
	told := false
	for _, n := range w.Notices {
		told = told || strings.Contains(n, "travellers' rest")
	}
	if !told {
		t.Fatal("nobody said the valley needs one")
	}
	wk := w.currentWork()
	if wk == nil || wk.Key != "travrest" {
		t.Fatalf("the travellers' rest isn't the work wanted (%v)", wk)
	}
	for id, n := range workDefFor("travrest").Needs {
		wk.Have[id] = n
	}
	w.finishWork(wk)
	cot := w.travellersCot(f)
	if cot == nil {
		t.Fatal("no cot for travellers once built")
	}
	act := w.planHeal(f)
	if act == nil || act.Steps[0].Obj != cot {
		t.Fatal("the hurt traveller isn't nursed at the travellers' cot")
	}
	// a hurt fighter stays till they're well
	tt.Day = w.dayIndex() - 1
	w.tourneyDay()
	if f.NPC.Away != "" || f.NPC.Act != nil && f.NPC.Act.Label == "on the road" {
		t.Fatal("took the road home hurt")
	}
}
