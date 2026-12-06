package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// A newborn start: born to a real household, the first years chosen a
// moment at a time, each shaping the child who begins to play at about
// four: pastimes, closeness to a parent, who you already know.
func TestNewbornFirstYears(t *testing.T) {
	g := childGame(t, StartBorn)
	w := g.W
	p := w.Player
	if len(w.playerParents()) != 2 {
		t.Fatal("not born to a household")
	}
	born := false
	for _, h := range w.History {
		born = born || h.Kind == HBirth && strings.Contains(h.Text, p.Name)
	}
	if !born {
		t.Fatal("the birth isn't in the chronicle")
	}
	if !w.earlyYearsDue() {
		t.Fatal("no first years to choose")
	}
	g.UI.reset()
	g.Update()
	m, ok := g.UI.top().(*EarlyYearsMenu)
	if !ok {
		t.Fatalf("the first years don't open (top %T)", g.UI.top())
	}
	mum := w.parentOf(p, 0)
	aff := mum.NPC.R(p.ID).Aff
	// choose: the buttons, mum's name, the Warden, the river bank
	picks := []int{0, 0, 0, 0}
	for _, c := range picks {
		m.l.sel = c
		g.In = &e.Input{}
		g.In.SetAction(e.AConfirm, true)
		m.Update(g)
	}
	if !p.P.EarlyDone || len(p.P.EarlyYears) != 4 {
		t.Fatalf("the first years weren't all told: %v", p.P.EarlyYears)
	}
	if p.P.Hobbies["crafting"] < 1.5 || p.P.Hobbies["fishing"] < 1.5 || p.P.Hobbies["fighting"] < 1 {
		t.Fatalf("the moments didn't shape your pastimes: %v", p.P.Hobbies)
	}
	if mum.NPC.R(p.ID).Aff <= aff {
		t.Fatal("your first word didn't bring you closer to them")
	}
	known := false
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && a.NPC.Rel[p.ID] != nil && a.NPC.Rel[p.ID].Fam >= 25 {
			known = true
		}
	}
	if !known {
		t.Fatal("the Warden who found you doesn't know you")
	}
	if w.earlyYearsDue() {
		t.Fatal("asked again")
	}
	if p.P.Age < 3 || p.P.Age > 6 {
		t.Fatalf("play begins at %.0f, not about four", p.P.Age)
	}
}
