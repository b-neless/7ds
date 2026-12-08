package game

import (
	"strings"
	"testing"
)

// Childhood friends (BIRTH §106): coming of age, the children you were
// closest to are childhood friends from then on: they remember it, and
// greet you as an old friend.
func TestChildhoodFriends(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 15)
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && w.isChildNPC(a) && !w.isParentOf(a, p) && (a.NPC.R(p.ID).Family == false) {
			friend = a
			break
		}
	}
	if friend == nil {
		t.Skip("no other child in the valley")
	}
	r := friend.NPC.R(p.ID)
	r.Aff, r.Fam = 80, 70 // (controlled: years of play together)
	got := w.childhoodFriends(p)
	found := false
	for _, a := range got {
		found = found || a == friend
	}
	if !found || r.Tag != "childhood friend" {
		t.Fatal("the closest friend of childhood isn't one for life")
	}
	remembered := false
	for _, m := range friend.NPC.Mem {
		remembered = remembered || m.Who == p.ID && strings.Contains(m.Note, "grew up with")
	}
	if !remembered {
		t.Fatal("they don't remember growing up together")
	}
	old := false
	for i := 0; i < 60 && !old; i++ {
		l := w.greetLine(friend, p)
		old = strings.Contains(l, "old") || strings.Contains(l, "small")
	}
	if !old {
		t.Fatal("never greeted as an old friend")
	}
}
