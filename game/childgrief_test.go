package game

import (
	"strings"
	"testing"
)

// A child's grief (BIRTH §121): a grandmother dies; a child of six is told
// by a parent, misses her each morning for days, and keeps it; a baby only
// knows a face gone and is harder to settle.
func TestAChildsGrief(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	mo := w.actorByID(p.P.Parents[0])
	var gran *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && (mo.NPC.Parents[0] == a.ID || mo.NPC.Parents[1] == a.ID) {
			gran = a
		}
	}
	if gran == nil {
		// (controlled: the mother's mother, if the valley has none living)
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && a.NPC.Pron == "she" && w.AgeOf(a) > 55 && a != mo {
				gran = a
				mo.NPC.Parents[0] = a.ID
				break
			}
		}
	}
	if gran == nil || w.familyLoss(p, gran) == "" {
		t.Skip("no grandparent")
	}
	ageTo(g, 6)
	n := len(w.devOf(p).Memories)
	w.KillActor(gran, "old age", nil)
	if p.P.Mourning <= 0 || p.P.MournFor != gran.ID {
		t.Fatal("a child of six doesn't miss their grandparent")
	}
	lost := false
	for _, m := range w.devOf(p).Memories[n:] {
		lost = lost || strings.Contains(m.Text, "lost my grand") && m.Who == gran.ID
	}
	if !lost {
		t.Fatal("the loss isn't kept")
	}
	days := p.P.Mourning
	for i := 0; i < days; i++ {
		w.mourningDay()
	}
	if p.P.Mourning != 0 {
		t.Fatal("the missing doesn't ease")
	}
	if last := w.devOf(p).Memories[len(w.devOf(p).Memories)-1]; !strings.Contains(last.Text, "hurt a little less") {
		t.Fatalf("the easing isn't kept: %q", last.Text)
	}
}
