package game

import (
	"strings"
	"testing"
)

// After an expedition, a member may marry someone met in a town (and
// settle there with them, or bring them home to live in the valley), or
// stay in a town and take up the trade they practised on the road.
func TestLivesAfterExpedition(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	if w.Realm == nil || w.Realm.S("Kingsbridge") == nil {
		t.Skip("no realm")
	}
	kb := w.Realm.S("Kingsbridge")
	x := &Expedition{ID: 77, Name: "the Long Road", Player: true, Finds: []string{"traded at Kingsbridge"}}
	var singles []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Spouse == 0 && !a.NPC.Dead && a.NPC.Home != nil && w.AgeOf(a) >= 18 {
			singles = append(singles, a)
		}
	}
	if len(singles) < 3 {
		t.Skip("not enough unmarried adults")
	}
	people := len(w.Actors)
	brought, stayed := false, false
	for i, a := range singles {
		if i >= 6 {
			break
		}
		m := &ExpMember{ID: a.ID, Name: a.Name + "x", Role: "physician"}
		if !w.lifeAfterAbroad(x, m, a, kb, 0.27) {
			t.Fatal("no marriage abroad for an unmarried member")
		}
		sp := w.actorByID(a.NPC.Spouse)
		if sp == nil || sp.NPC.Spouse != a.ID || !strings.Contains(sp.NPC.Bio, "Kingsbridge") {
			t.Fatal("married to nobody real")
		}
		if m.Stays == "" {
			brought = true
			if sp.NPC.Home != a.NPC.Home || sp.Removed || sp.Map != w.Over {
				t.Fatal("brought home, but not living in the valley")
			}
		} else {
			stayed = true
			if m.Stays != "Kingsbridge" || sp.NPC.Away != "Kingsbridge" {
				t.Fatal("settled abroad, but not together in Kingsbridge")
			}
		}
	}
	if !brought && !stayed {
		t.Fatal("neither")
	}
	if len(w.Actors) <= people {
		t.Fatal("the spouses aren't people in the world")
	}
	wed := false
	for _, h := range w.History {
		wed = wed || h.Kind == HMarriage && strings.Contains(h.Text, "Kingsbridge")
	}
	if !wed {
		t.Fatal("no marriage in the chronicle")
	}
	// a new trade in a town
	a := singles[len(singles)-1]
	if a.NPC.Spouse == 0 {
		m := &ExpMember{ID: a.ID, Name: a.Name, Role: "cartographer"}
		if !w.lifeAfterAbroad(x, m, a, kb, 0.33) || m.Stays != "Kingsbridge" || !strings.Contains(a.NPC.Title, "Map-maker") {
			t.Fatalf("no new trade: %q, %q", m.Fate, a.NPC.Title)
		}
	}
}
