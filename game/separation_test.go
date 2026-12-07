package game

import (
	"strings"
	"testing"
)

// Parents may separate (NO PREDETERMINED LIFE §10): a bad season that
// mends doesn't end a marriage; a year soured on both sides does. The one
// who doesn't own the house moves out, the children stay at home, both
// remain their parents, the parting is remembered, and both may marry again.
func TestParentsCanSeparate(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var a, b *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && x.NPC.Spouse != 0 && x.ID < x.NPC.Spouse && !x.NPC.Dead {
			a, b = x, w.actorByID(x.NPC.Spouse)
			break
		}
	}
	if a == nil {
		t.Skip("no married couple")
	}
	mother, father := a, b
	if a.NPC.Pron != "she" {
		mother, father = b, a
	}
	kid := w.Birth(mother, father)
	kid.NPC.Born -= 6 * DaysPerYear
	home := a.NPC.Home
	if home == nil || b.NPC.Home != home {
		t.Skip("the couple don't share a house")
	}
	home.Owner = a
	alive := func() []*Actor {
		var out []*Actor
		for _, x := range w.Actors {
			if x.NPC != nil && !x.NPC.Dead && !x.Removed {
				out = append(out, x)
			}
		}
		return out
	}
	feel := func(v float64) { a.NPC.R(b.ID).Aff, b.NPC.R(a.ID).Aff = v, v }
	// a bad season, then it mends
	feel(-30)
	for i := 0; i < DaysPerYear/2; i++ {
		w.marriagesDay(alive())
	}
	feel(40)
	for i := 0; i < DaysPerYear/2; i++ {
		w.marriagesDay(alive())
	}
	if a.NPC.Spouse != b.ID || a.NPC.SourDays != 0 {
		t.Fatal("a season's quarrels that mended ended the marriage, or weren't forgotten")
	}
	// a year soured
	feel(-30)
	for i := 0; i < DaysPerYear+1 && a.NPC.Spouse != 0; i++ {
		w.marriagesDay(alive())
	}
	if a.NPC.Spouse != 0 || b.NPC.Spouse != 0 {
		t.Fatal("a year soured on both sides and still together")
	}
	if a.NPC.Home != home || b.NPC.Home == home {
		t.Fatal("the owner moved out, or the other stayed")
	}
	if kid.NPC.Home != home || kid.NPC.Parents[0] != mother.ID || kid.NPC.Parents[1] != father.ID {
		t.Fatal("the child moved, or lost a parent on paper")
	}
	if len(a.NPC.Former) != 1 || a.NPC.Former[0] != b.ID || a.NPC.R(b.ID).Kin != "former spouse" {
		t.Fatal("the marriage's history wasn't kept")
	}
	if !w.unmarriedAdult(a) || !w.unmarriedAdult(b) {
		t.Fatal("not free to marry again")
	}
	found := false
	for _, h := range w.History {
		if strings.Contains(h.Text, "parted") && strings.Contains(h.Text, a.Name) {
			found = true
		}
	}
	if !found {
		t.Fatal("not in the chronicle")
	}
}
