package game

import (
	"strings"
	"testing"
)

// Parents bring children up their own ways and hope for different things;
// children lean their own ways; keen parents spend real coin on it; the
// hopes pull on apprenticeships; and coming of age is taken well or badly.
func TestParentsHopesAndChildrensLeanings(t *testing.T) {
	w := newTestWorld(t)
	styles := map[Parenting]bool{}
	hopes := map[string]bool{}
	var parent, child *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || len(a.NPC.Children) == 0 {
			continue
		}
		styles[parentingOf(a.NPC)] = true
		hopes[w.hopesOf(a)] = true
		for _, id := range a.NPC.Children {
			if c := w.actorByID(id); c != nil && c.NPC != nil && c.NPC.Role == RoleChild {
				parent, child = a, c
			}
		}
	}
	if len(styles) < 2 {
		t.Fatal("every parent brings children up the same way")
	}
	if parent == nil {
		t.Skip("no parent with a child in this village")
	}
	if s := w.hopesTalk(parent); !strings.Contains(s, firstName(child.Name)) {
		t.Fatalf("a parent can't say what they hope: %q", s)
	}
	if s := w.leaningTalk(child); s == "" {
		t.Fatal("a child can't say what they want to be")
	}
	// a keen parent hoping for a scholar buys a book, with their own coin
	parent.NPC.Hopes = "scholar"
	parent.NPC.Tr.Diligent, parent.NPC.Tr.Curious = 1, 1
	parent.Coins = 100
	store := w.BuildingByKind(BStore)
	store.Stock[IBook] = 3
	till := store.Till
	if !w.invest(parent, child, "scholar") {
		t.Fatal("a keen parent didn't invest")
	}
	if parent.Coins >= 100 || store.Till <= till || child.Inv.Count(IBook) == 0 || store.Stock[IBook] != 2 {
		t.Fatal("the book wasn't really bought")
	}
	// a strict parent's hopes pull on the trade chosen
	parent.NPC.Hopes = "priest"
	parent.NPC.Tr.Diligent, parent.NPC.Tr.Pious, parent.NPC.Tr.Temper = 1, 1, 1
	parent.NPC.Tr.Brave, parent.NPC.Tr.Curious = 0, 0
	if w.hopeFit(child, RolePriest) <= w.hopeFit(child, RoleFisher) {
		t.Fatal("a strict parent's hope doesn't pull")
	}
	// coming of age against the hopes of an impatient parent: a falling out
	child.NPC.Role = RoleFisher
	parent.NPC.Hopes = "priest"
	parent.NPC.Tr.Brave, parent.NPC.Tr.Curious, parent.NPC.Tr.Temper = 0, 0, 1
	w.comeOfAgeHopes(child)
	if parent.NPC.RecallAbout(child.ID, MemBrokenPromise) == nil {
		t.Fatal("the disappointed parent doesn't remember it")
	}
	// and with a patient, easy-going one, they come round
	c2 := child
	parent.NPC.Tr.Temper, parent.NPC.Tr.Brave, parent.NPC.Tr.Curious = 0, 1, 1
	parent.NPC.Hopes = "priest"
	c2.NPC.Role = RoleBard
	w.comeOfAgeHopes(c2)
	if parent.NPC.Hopes != "artist" {
		t.Fatalf("an easy-going parent didn't come round: hopes %q", parent.NPC.Hopes)
	}
}
