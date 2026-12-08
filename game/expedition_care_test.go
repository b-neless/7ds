package game

import (
	"fmt"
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

// Older children going along when it's safe (BIRTH §151): with no other
// parent at home and nobody to mind them, a parent of children of twelve
// and over brings them on a short company into gentle country (and only
// such a one); they eat with it, aren't paid or counted among its four,
// are kept back from harm, and come home with it.
func TestOlderChildrenGoAlong(t *testing.T) {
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
				c.NPC.Born = w.dayIndex() - 30*DaysPerYear
			}
		}
	}
	child := w.Birth(mother, father)
	child.NPC.Born = w.dayIndex() - 13*DaysPerYear // (controlled: thirteen)
	for _, a := range w.Actors {
		if a.NPC != nil {
			a.NPC.R(mother.ID).Aff = 0 // nobody she'd leave them with
		}
	}
	for _, k := range w.kinToRaise(child) {
		k.NPC.Away = "Kingsbridge"
	}
	// gentle country two days out, and a hard road into the mountains
	var gentle, hard [2]int
	r := w.Realm
	found := 0
	for y := 0; y < r.H && found < 3; y++ {
		for x := 0; x < r.W && found < 3; x++ {
			switch r.at(x, y) {
			case RBMountain, RBSnow:
				hard, found = [2]int{x, y}, found|2
			case RBPlains, RBForest:
				gentle, found = [2]int{x, y}, found|1
			}
		}
	}
	if found != 3 {
		t.Fatal("no gentle country or no mountains in the realm")
	}
	far := &Expedition{ID: 101, Name: "into the peaks", TX: hard[0], TY: hard[1], Days: 3}
	w.Recruit(far, father, "labourer")
	if msg := w.Recruit(far, mother, "cook"); len(far.Members) != 1 {
		t.Fatalf("a mother took her child into the mountains: %q", msg)
	}
	near := &Expedition{ID: 102, Name: "to the near downs", TX: gentle[0], TY: gentle[1], Days: 2}
	w.Recruit(near, father, "labourer")
	msg := w.Recruit(near, mother, "cook")
	if !near.hasMember(child.ID) || !strings.Contains(msg, firstName(child.Name)) {
		t.Fatalf("the child didn't come along: %q", msg)
	}
	if near.expGrown() != 2 || near.wages() != (expWage["labourer"]+expWage["cook"])*near.total() {
		t.Fatal("the child counted among the company, or was paid")
	}
	// out: kept back from harm; and home with the company
	for _, m := range near.Members {
		a := w.actorByID(m.ID)
		w.leaveChildrenMinded(near, a)
		a.NPC.Expedition, a.Removed = near.ID, true
	}
	if child.NPC.MindedBy != 0 {
		t.Fatal("a child along was left to be minded too")
	}
	for i := 0; i < 40; i++ {
		if m := w.expMemberAt(near, fmt.Sprintf("hurt:%d", i)); m == nil || m.ID == child.ID {
			t.Fatal("the child along came to harm before the grown-ups")
		}
	}
	near.Camp = ""
	w.expeditionHome(near)
	if child.Removed || child.NPC.Expedition != 0 || near.Members[len(near.Members)-1].Stays != "" {
		t.Fatal("the child didn't come home with the company")
	}
}
