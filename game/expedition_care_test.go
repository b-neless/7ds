package game

import (
	"strings"
	"testing"
)

// Parents on expeditions (BIRTH §151): a parent with a baby goes only if
// the other stays home; with older children and both going, the children
// are left with someone trusted, and come home when a parent does; with
// nobody to leave them with, the parent says no.
func TestParentsOnExpeditions(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var mother, father *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Spouse != 0 && a.NPC.Pron == "she" && w.AgeOf(a) < 45 {
			mother, father = a, w.actorByID(a.NPC.Spouse)
			break
		}
	}
	if mother == nil || father == nil {
		t.Skip("no couple")
	}
	for _, a := range []*Actor{mother, father} {
		r := a.NPC.R(p.ID)
		r.Aff, r.Respect = 90, 50
		for _, id := range a.NPC.Children {
			if c := w.actorByID(id); c != nil {
				c.NPC.Born = w.dayIndex() - 30*DaysPerYear // grown: only the new one counts
			}
		}
	}
	baby := w.Birth(mother, father)
	x := &Expedition{ID: 99, Name: "the test company"}
	if msg := w.Recruit(x, father, "labourer"); len(x.Members) != 1 {
		t.Fatalf("a father with the mother at home refused: %q", msg)
	}
	if msg := w.Recruit(x, mother, "cook"); len(x.Members) != 1 || !strings.Contains(msg, "baby") {
		t.Fatalf("both parents of a baby signed on: %q", msg)
	}
	// the child grows: eight, and both may go if someone will mind them
	baby.NPC.Born = w.dayIndex() - 8*DaysPerYear
	child := baby
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a != mother && a != father && !isChild(a) && a.NPC.Home != nil && a.NPC.Home != mother.NPC.Home && a.NPC.Home.Kind != BTavern && w.AgeOf(a) > 25 && w.AgeOf(a) < 60 {
			friend = a
			break
		}
	}
	if friend == nil {
		t.Fatal("no friend to mind the child")
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a != friend {
			a.NPC.R(mother.ID).Aff = 0 // nobody else she'd trust
		}
	}
	friend.NPC.R(mother.ID).Aff = 60
	friend.NPC.Tr.Generous = 1
	friend.NPC.R(child.ID).Aff, friend.NPC.R(child.ID).Fam = 60, 60
	if msg := w.Recruit(x, mother, "cook"); len(x.Members) != 2 {
		t.Fatalf("a mother with a friend to mind her child refused: %q", msg)
	}
	from := child.NPC.Home
	for _, m := range x.Members {
		a := w.actorByID(m.ID)
		w.leaveChildrenMinded(x, a)
		a.NPC.Expedition, a.Removed = x.ID, true
	}
	minder := w.actorByID(child.NPC.MindedBy)
	if minder == nil || child.NPC.Home != minder.NPC.Home || !w.grownAtHome(child) {
		t.Fatal("the child wasn't left with anyone")
	}
	if minder == mother || minder == father {
		t.Fatal("left with a parent who's going")
	}
	// a parent home: the child goes home too
	mother.NPC.Expedition, mother.Removed = 0, false
	w.childrenBackHome(mother)
	if child.NPC.Home != from || child.NPC.MindedBy != 0 {
		t.Fatal("the child didn't go home with their mother back")
	}
	// nobody at all to leave them with: no
	y := &Expedition{ID: 100, Name: "another company"}
	friend.NPC.R(mother.ID).Aff = 0
	for _, k := range w.kinToRaise(child) {
		k.NPC.Away = "Kingsbridge" // no kin at hand: grown brothers and sisters, grandparents all away
	}
	w.Recruit(y, father, "labourer")
	if msg := w.Recruit(y, mother, "cook"); len(y.Members) != 1 || !strings.Contains(msg, "nobody") {
		t.Fatalf("both parents went with nobody to mind the child: %q (%d)", msg, len(y.Members))
	}
}
