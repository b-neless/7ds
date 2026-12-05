package game

import (
	"strings"
	"testing"
)

// Throw a stick in a meadow: the dog runs it down and brings it back,
// a little fonder of you. Cats won't; nobody throws sticks indoors.
func TestFetch(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	dog := findPetKind(w, PetDog)
	cat := findPetKind(w, PetCat)
	if dog == nil || cat == nil {
		t.Skip("no dog or cat")
	}
	for _, a := range []*Actor{dog, cat} {
		a.Pet.Owner, a.Pet.PetName, a.Pet.Mode = p.ID, "Rook", PetFollow
	}
	for _, a := range w.Actors {
		if a.Mon != nil {
			a.Removed = true
		}
	}
	tx, ty := w.openMeadow(0, 0, 12, 5)
	if tx < 0 {
		t.Skip("no meadow")
	}
	x, y := tileCenter(tx+1, ty+2)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirRight
	w.Teleport(dog, w.Over, x, y+20)
	if msg := w.ThrowStick(p, cat); !strings.Contains(msg, "lost your mind") {
		t.Fatalf("the cat fetched: %q", msg)
	}
	aff := dog.Pet.Affection
	if msg := w.ThrowStick(p, dog); msg != "" {
		t.Fatalf("couldn't throw: %q", msg)
	}
	var stick *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OStick {
			stick = o
		}
	}
	if stick == nil || dist(stick.X, stick.Y, p.X, p.Y) < 4*TS {
		t.Fatal("the stick didn't fly")
	}
	fetched := false
	for i := 0; i < 30*60 && dog.Pet.fetch != nil; i++ {
		w.updatePets(tick)
		if dog.Pet.fetch != nil && dog.Pet.fetch.back {
			fetched = true
		}
	}
	if !fetched || dog.Pet.fetch != nil {
		t.Fatal("the dog never brought the stick back")
	}
	if dog.Pet.Affection <= aff {
		t.Fatal("a game of fetch and no fonder of you")
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OStick {
			t.Fatal("a stick left lying about")
		}
	}
	// indoors
	m := w.ByName["Marta Hollis"]
	w.Teleport(p, m.Map, m.X, m.Y)
	if w.BuildingAt(p.Map, p.X, p.Y) != nil || p.Map.Indoor {
		w.Teleport(dog, p.Map, p.X, p.Y+10)
		if msg := w.ThrowStick(p, dog); !strings.Contains(msg, "indoors") {
			t.Fatalf("threw a stick indoors: %q", msg)
		}
	}
}
