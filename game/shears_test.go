package game

import (
	"strings"
	"testing"
)

// Shearing your own sheep takes shears (from the anvil): without them she
// can't be shorn; with them she gives her fleece, and can't be shorn again
// till it's grown back.
func TestShearYourOwnSheep(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	f := w.flock()[0]
	s := w.SpawnPet(f.Map, f.X+TS, f.Y, PetSheep, 0)
	s.Pet.Owner, s.Pet.PetName, s.Pet.Shorn = p.ID, "Clover", false
	w.Teleport(p, s.Map, s.X-TS, s.Y)
	if msg := w.ShearOwn(p, s); !strings.Contains(msg, "shears") || s.Pet.Shorn {
		t.Fatalf("sheared without shears: %s", msg)
	}
	if !hasRecipeFor(IShears, StAnvil) {
		t.Fatal("no shears at the anvil")
	}
	p.Inv.Add(IShears, 1)
	if l := w.petInteractLabel(s); !strings.HasPrefix(l, "Shear Clover") {
		t.Fatalf("no shearing offered: %q", l)
	}
	n := p.Inv.Count(IFleece)
	w.ShearOwn(p, s)
	if !s.Pet.Shorn || p.Inv.Count(IFleece) <= n {
		t.Fatal("no fleece")
	}
	if again := w.ShearOwn(p, s); !strings.Contains(again, "grown back") {
		t.Fatalf("shorn twice: %s", again)
	}
}

func hasRecipeFor(id ItemID, st Station) bool {
	for _, r := range Recipes {
		if r.Out == id && r.Station == st {
			return true
		}
	}
	return false
}
