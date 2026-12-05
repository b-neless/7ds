package game

import "testing"

func findPet(w *World, k PetKind) *Actor { return findPetKind(w, k) }

func stepFor(w *World, secs float64) {
	for i := 0; i < int(secs/tick); i++ {
		w.Step(tick)
	}
}

func TestPetsTameFollowGuardAndSave(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	pl := w.Player
	dog, cat, fox := findPet(w, PetDog), findPet(w, PetCat), findPet(w, PetFox)
	if dog == nil || cat == nil || fox == nil {
		t.Fatalf("the valley should start with a stray dog, cat and fox (%v %v %v)", dog != nil, cat != nil, fox != nil)
	}
	if dog.Map != w.Over || !w.Over.Walkable(int(dog.X)/TS, int(dog.Y)/TS) {
		t.Fatal("the dog spawned somewhere it can't stand")
	}
	if petFrame(dog) == nil || petFrame(dog).W < 12 {
		t.Fatal("no art for the dog")
	}
	// a stranger with empty hands: it keeps its distance
	pl.Inv = NewInv()
	w.Teleport(pl, dog.Map, dog.X+20, dog.Y)
	d0 := dist(dog.X, dog.Y, pl.X, pl.Y)
	for i := 0; i < 60; i++ {
		w.updatePets(tick)
	}
	if d1 := dist(dog.X, dog.Y, pl.X, pl.Y); d1 <= d0 {
		t.Fatalf("the stray should back away from a stranger (%.0f -> %.0f)", d0, d1)
	}
	if msg, tamed := w.FeedPet(pl, dog); tamed || dog.Pet.Trust != 0 {
		t.Fatalf("fed with no food: %q", msg)
	}
	// a little bread each day
	pl.Inv.Add(IBread, 5)
	w.Teleport(pl, dog.Map, dog.X+20, dog.Y)
	if lbl := w.petInteractLabel(dog); lbl != "Offer bread loaf to the stray dog" {
		t.Fatalf("label %q", lbl)
	}
	w.FeedPet(pl, dog)
	if dog.Pet.Trust <= 0 || pl.Inv.Count(IBread) != 4 {
		t.Fatal("feeding did nothing")
	}
	if _, tamed := w.FeedPet(pl, dog); tamed || pl.Inv.Count(IBread) != 4 {
		t.Fatal("a stray should only eat once a day")
	}
	for day := 2; day <= 3; day++ {
		w.Clock += 1440
		w.petsDay()
		w.Teleport(pl, dog.Map, dog.X+20, dog.Y)
		if day == 3 {
			g.petInteract(dog) // the third meal wins it over, through the real prompt
		} else {
			w.FeedPet(pl, dog)
		}
	}
	if dog.Pet.Owner != pl.ID {
		t.Fatalf("three days of bread should tame the dog (trust %.2f)", dog.Pet.Trust)
	}
	// it asks for a name
	m, ok := g.UI.top().(*PetMenu)
	if !ok || !m.naming {
		t.Fatal("taming should open the naming prompt")
	}
	m.Update(g) // arms the text field
	m.name = nil
	g.In.Text = []rune("Biscuit\n")
	m.Update(g)
	g.In.Text = nil
	if dog.Pet.PetName != "Biscuit" || dog.Name != "Biscuit" {
		t.Fatalf("named %q", dog.Pet.PetName)
	}
	g.UI.reset()

	// it follows, across the valley and through doors
	w.Teleport(pl, w.Over, dog.X+7*TS, dog.Y)
	stepFor(w, 4)
	if dog.Map != pl.Map || dist(dog.X, dog.Y, pl.X, pl.Y) > 3*TS {
		t.Fatalf("the dog didn't follow (%.0f px away)", dist(dog.X, dog.Y, pl.X, pl.Y))
	}
	var inside *Map
	for _, mp := range w.MapList {
		if mp != w.Over && mp.Indoor {
			inside = mp
			break
		}
	}
	if inside != nil {
		for y := 0; y < inside.H && pl.Map != inside; y++ {
			for x := 0; x < inside.W; x++ {
				if inside.Walkable(x, y) {
					cx, cy := tileCenter(x, y)
					w.Teleport(pl, inside, cx, cy)
					break
				}
			}
		}
		stepFor(w, 1.5)
		if dog.Map != inside {
			t.Fatal("the dog didn't come through the door after you")
		}
		w.Teleport(pl, w.Over, dog.Pet.HomeX, dog.Pet.HomeY)
		stepFor(w, 1.5)
	}

	// it guards you
	wolf := w.SpawnWolf(w.Over, pl.X+40, pl.Y, false, false, false)
	wolf.Mon.Dmg = 0.01
	stepFor(w, 6)
	if wolf.HP >= wolf.MaxHP && !wolf.Removed {
		t.Fatal("the dog never went for the wolf")
	}
	wolf.Removed = true

	// stay means stay
	w.SetPetMode(dog, PetStay)
	sx, sy := dog.X, dog.Y
	w.Teleport(pl, w.Over, pl.X+5*TS, pl.Y)
	stepFor(w, 3)
	if dist(dog.X, dog.Y, sx, sy) > 10 {
		t.Fatal("the dog wandered off when told to stay")
	}
	w.SetPetMode(dog, PetFollow)

	// petting and gifts
	if msg := w.PetAnimal(pl, dog); msg == "" || dog.Pet.PetDay != w.Day() {
		t.Fatal("petting did nothing")
	}
	dog.Pet.Affection = 0.9
	for i := 0; i < 60 && dog.Pet.Gift == INone; i++ {
		dog.Pet.FedDay = w.Day()
		w.petsDay()
	}
	if dog.Pet.Gift == INone {
		t.Fatal("a well fed, fond dog never brought anything")
	}
	gift := dog.Pet.Gift
	before := pl.Inv.Count(gift)
	w.Teleport(dog, pl.Map, pl.X+10, pl.Y)
	w.updatePets(tick)
	if pl.Inv.Count(gift) != before+1 {
		t.Fatal("the gift never reached the player")
	}

	// pets and strays survive a save, without doubling up
	dog.Pet.FedDay = w.Day()
	cat.Pet.Trust = 0.5
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w2 := g.W
	strays := 0
	for _, a := range w2.pets() {
		if !a.Pet.species().Livestock {
			strays++
		}
	}
	if strays != 3 {
		t.Fatalf("%d strays and pets after loading, want 3", strays)
	}
	d2 := findPet(w2, PetDog)
	if d2.Pet.Owner != w2.Player.ID || d2.Pet.PetName != "Biscuit" || d2.Name != "Biscuit" {
		t.Fatalf("the dog didn't come back as Biscuit (%q, owner %d vs %d)", d2.Pet.PetName, d2.Pet.Owner, w2.Player.ID)
	}
	if c2 := findPet(w2, PetCat); c2.Pet.Trust != 0.5 || c2.Pet.Owner != 0 {
		t.Fatal("the cat forgot how far it trusts you")
	}

	// neglect: days without food and it leaves
	for i := 0; i < 20 && d2.Pet.Owner != 0; i++ {
		w2.Clock += 1440
		w2.petsDay()
	}
	if d2.Pet.Owner != 0 || d2.Name != "Stray dog" {
		t.Fatal("a pet nobody feeds should go back to the streets")
	}
}

func TestPetsOnlyHurtByWildThings(t *testing.T) {
	w := newTestWorld(t)
	dog := findPet(w, PetDog)
	pl := w.Player
	hp := dog.HP
	w.Damage(pl, dog, 50, 1, 0, 0, false)
	if dog.HP != hp {
		t.Fatal("the player's swing hurt a stray")
	}
	wolf := w.SpawnWolf(w.Over, dog.X+20, dog.Y, false, false, false)
	w.Damage(wolf, dog, 500, 1, 0, 0, false)
	if dog.Removed || dog.HP != 1 || dog.Pet.HurtDay != w.Day() {
		t.Fatal("a mauled animal should limp off, not die")
	}
}
