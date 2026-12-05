package game

import (
	"strings"
	"testing"
)

func TestHensAndEggs(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	farm := 0
	for _, a := range w.pets() {
		if a.Pet.Kind == PetHen && a.Pet.Sex == 0 {
			farm++
		}
	}
	if farm != 3 {
		t.Fatalf("Gil should keep three hens, found %d", farm)
	}
	gil := w.ByName["Gil Barrow"]
	if msg := w.BuyHen(p); !strings.Contains(msg, "house") {
		t.Fatalf("no house, no hen: %q", msg)
	}
	// buy the vacant cottage the quick way
	var home *Building
	for _, b := range w.Buildings {
		if b.Name == "Vacant Cottage" {
			home = b
		}
	}
	home.Owner = p
	p.Coins = 100
	gc := gil.Coins
	msg := w.BuyHen(p)
	var hen *Actor
	for _, a := range w.PlayerPets() {
		if a.Pet.Kind == PetHen {
			hen = a
		}
	}
	if hen == nil || p.Coins != 75 || gil.Coins != gc+25 {
		t.Fatalf("buying a hen: %q", msg)
	}
	// feed her through the interaction
	p.Inv.Add(IWheat, 2)
	w.Teleport(p, hen.Map, hen.X, hen.Y+20)
	p.Dir = DirUp
	it := w.FindInteract(p)
	if it == nil || it.Act != hen || !strings.HasPrefix(it.Label, "Scatter grain") {
		t.Fatalf("facing your hen with grain: %+v", it)
	}
	g.doInteract(it)
	if hen.Pet.FedDay != w.Day() || p.Inv.Count(IWheat) != 1 {
		t.Fatal("feeding didn't take")
	}
	// a fed hen lays by morning (nine times in ten)
	eggs := 0
	for d := 0; d < 6; d++ {
		w.Clock += 1440
		w.petsDay()
		w.spawnForage() // the morning sweep must leave eggs alone
		hen.Pet.FedDay = w.Day()
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OForage && ItemID(o.Var) == IEgg {
			eggs++
		}
	}
	if eggs < 3 {
		t.Fatalf("six fed nights gave only %d eggs", eggs)
	}
	// Gil's hens fill his crate
	crate := w.objNamedKind(w.Over, OCrate, 32, 59)
	if crate == nil || crate.Items[IEgg] == 0 {
		t.Fatal("Gil's hens laid nothing in his crate")
	}
	// gather an egg
	for _, o := range w.Over.Objects {
		if o.Kind == OForage && ItemID(o.Var) == IEgg {
			n := p.Inv.Count(IEgg)
			w.PickForage(p, o)
			if p.Inv.Count(IEgg) <= n {
				t.Fatal("gathering an egg gave none")
			}
			break
		}
	}
	// hens never wear a collar and peck when idle
	hen.Moving = false
	if petFrame(hen) == nil {
		t.Fatal("no hen art")
	}
}
