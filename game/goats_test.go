package game

import (
	"strings"
	"testing"
)

func goatHome(t *testing.T) (*Game, *World, *Actor) {
	t.Helper()
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if msg := w.BuyGoat(p); !strings.Contains(msg, "house") {
		t.Fatalf("no house, no goat: %q", msg)
	}
	for _, b := range w.Buildings {
		if b.Name == "Vacant Cottage" {
			b.Owner = p
		}
	}
	return g, w, p
}

func playerGoat(w *World) *Actor {
	for _, a := range w.PlayerPets() {
		if a.Pet.Kind == PetGoat {
			return a
		}
	}
	return nil
}

// Buy a goat from Gil, feed her, milk her once a day; three jugs in a
// crock make cheese.
func TestGoatMilk(t *testing.T) {
	_, w, p := goatHome(t)
	p.Coins = 10
	if msg := w.BuyGoat(p); !strings.Contains(msg, "coins") {
		t.Fatalf("a goat on credit: %q", msg)
	}
	p.Coins = 100
	gil := w.ByName["Gil Barrow"]
	gc := gil.Coins
	w.BuyGoat(p)
	goat := playerGoat(w)
	if goat == nil || p.Coins != 100-goatPrice || gil.Coins != gc+goatPrice {
		t.Fatal("bought no goat, or the money went astray")
	}
	if petFrame(goat) == nil {
		t.Fatal("the goat has no picture")
	}
	if w.goatMilkable(goat.Pet) || w.MilkGoat(p, goat) != "" {
		t.Fatal("milk from a goat that hasn't been fed")
	}
	p.Inv.Add(ICarrot, 3)
	w.FeedGoat(p, goat)
	if !strings.Contains(w.petInteractLabel(goat), "Milk") {
		t.Fatalf("fed goat label: %q", w.petInteractLabel(goat))
	}
	milk := p.Inv.Count(IMilk)
	w.MilkGoat(p, goat)
	if p.Inv.Count(IMilk) <= milk {
		t.Fatal("no milk")
	}
	if w.goatMilkable(goat.Pet) {
		t.Fatal("milked twice in a day")
	}
	// next morning she still has milk from yesterday's feed
	w.Clock += 1440
	if !w.goatMilkable(goat.Pet) {
		t.Fatal("no milk the morning after a feed")
	}
	// cheese
	r := artisanRuleFor(&Object{Kind: OCrock}, &Inventory{Items: map[ItemID]int{IMilk: 3}})
	if r == nil || r.Out != ICheese {
		t.Fatal("a crock can't make cheese")
	}
}

// Leave her hungry and she gets out; feed her and she goes home. She's
// saved, loose or not.
func TestGoatGetsOut(t *testing.T) {
	g, w, p := goatHome(t)
	p.Coins = 100
	w.BuyGoat(p)
	goat := playerGoat(w)
	yard := [2]float64{goat.Pet.YardX, goat.Pet.YardY}
	goat.Pet.FedDay = w.Day()
	for i := 0; i < 8 && !goat.Pet.Loose; i++ {
		w.Clock += 1440
		w.goatDay(goat, w.Day()-goat.Pet.FedDay)
	}
	if !goat.Pet.Loose {
		t.Fatal("a hungry goat never got out")
	}
	if dist(goat.Pet.HomeX, goat.Pet.HomeY, yard[0], yard[1]) < 6*TS {
		t.Fatal("she got out but stayed in the yard")
	}
	if w.goatMilkable(goat.Pet) {
		t.Fatal("milked a goat that's run off")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	goat = playerGoat(w)
	if goat == nil || !goat.Pet.Loose || goat.Pet.YardX != yard[0] {
		t.Fatal("the goat wasn't saved as she was")
	}
	p.Inv.Add(IApple, 2)
	msg := w.FeedGoat(p, goat)
	if goat.Pet.Loose || goat.Pet.HomeX != yard[0] || goat.Pet.HomeY != yard[1] || !strings.Contains(msg, "home") {
		t.Fatalf("fed, but she didn't go home: %q", msg)
	}
}
