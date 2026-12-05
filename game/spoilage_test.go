package game

import (
	"strings"
	"testing"
)

// atSeason moves the clock to a day in the given season.
func atSeason(w *World, s int) {
	for w.Season() != s {
		w.Clock += 1440
	}
}

// Fresh fish and milk go off in the bag; cooked food, apples and cheese
// keep; what turns becomes spoiled food, and you hear about it.
func TestFoodSpoils(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	w.Survival = 2
	atSeason(w, 0)
	p.Inv = NewInv()
	p.Inv.Add(IFish, 40)
	p.Inv.Add(IMilk, 20)
	p.Inv.Add(IApple, 20)
	p.Inv.Add(IGrilledFish, 10)
	p.Inv.Add(ICheese, 5)
	for i := 0; i < 3; i++ {
		w.spoilDay()
	}
	fish, milk := 40-p.Inv.Count(IFish), 20-p.Inv.Count(IMilk)
	if fish < 10 || fish > 36 || milk < 5 {
		t.Fatalf("after three days: %d of 40 fish and %d of 20 milk went off", fish, milk)
	}
	if p.Inv.Count(IApple) != 20 || p.Inv.Count(IGrilledFish) != 10 || p.Inv.Count(ICheese) != 5 {
		t.Fatal("food that keeps went off")
	}
	if p.Inv.Count(ISpoiled) != fish+milk || p.P.Spoiled[IFish] != fish || p.P.Spoiled[IMilk] != milk {
		t.Fatalf("spoiled %d, log %v", p.Inv.Count(ISpoiled), p.P.Spoiled)
	}
	// awake: you're told, once
	w.Messages = nil
	w.spoilTick()
	if len(w.Messages) != 1 || !strings.Contains(w.Messages[0].Text, "river trout") || len(p.P.Spoiled) != 0 {
		t.Fatalf("no word of it: %+v", w.Messages)
	}
	w.spoilTick()
	if len(w.Messages) != 1 {
		t.Fatal("told twice")
	}
	// the inventory says what keeps
	if keepsLine(IFish, 1) == "" || keepsLine(IApple, 1) != "" || keepsLine(IFish, 0) != "" {
		t.Fatal("keeping notes wrong")
	}
	// you can't eat it
	if Items[ISpoiled].Food > 0 || Items[ISpoiled].Cat == CatFood || p.Inv.FirstFood() == ISpoiled {
		t.Fatal("spoiled food counts as food")
	}
}

// Needs off: nothing turns. Winter keeps better than summer, and a pantry
// at home better than your bag.
func TestSpoilageRates(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	lost := func(season, survival int) int {
		atSeason(w, season)
		w.Survival = survival
		p.Inv = NewInv()
		p.Inv.Add(IFish, 1000)
		w.spoilDay()
		return 1000 - p.Inv.Count(IFish)
	}
	if n := lost(0, 0); n != 0 {
		t.Fatalf("%d fish went off with survival needs off", n)
	}
	summer, winter := lost(1, 2), lost(3, 2)
	gentle := lost(1, 1)
	if summer < 250 || summer > 400 || winter > summer/2+40 || gentle > summer*2/3 {
		t.Fatalf("lost in a day: summer %d, winter %d, summer on gentle %d", summer, winter, gentle)
	}
	// your own pantry
	var house *Building
	for _, b := range w.Buildings {
		if b.Name == "Vacant Cottage" {
			house = b
		}
	}
	house.Owner = p
	stores := w.homeStores()
	if len(stores) == 0 {
		t.Fatal("no pantry or crate in your house")
	}
	atSeason(w, 1)
	stores[0].Items = map[ItemID]int{IFish: 1000}
	p.Inv = NewInv()
	p.Inv.Add(IFish, 1000)
	w.spoilDay()
	bag, kept := 1000-p.Inv.Count(IFish), 1000-stores[0].Items[IFish]
	if kept >= bag*2/3 || stores[0].Items[ISpoiled] != kept {
		t.Fatalf("the pantry lost %d, the bag %d", kept, bag)
	}
}

// Spoiled food digs in round a crop (it grows faster) or feeds the hens;
// both survive a save.
func TestCompostAndScraps(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	atSeason(w, 0)
	a := w.Allotment
	x, y := tileCenter(a[0], a[1]+a[3])
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirUp
	p.Inv.Add(ISeeds, 2)
	p.Inv.Add(ISpoiled, 3)
	if msg := w.Compost(p); !strings.Contains(msg, "Face one of your crops") || p.Inv.Count(ISpoiled) != 3 {
		t.Fatalf("composted nothing: %q", msg)
	}
	g.UseItem(ISeeds)
	tx, ty := facingSquare(p)
	fed := w.cropAt(w.Over, tx, ty)
	g.UseItem(ISpoiled)
	if fed == nil || !fed.Fed || p.Inv.Count(ISpoiled) != 2 {
		t.Fatal("using spoiled food didn't feed the crop ahead")
	}
	if msg := w.Compost(p); !strings.Contains(msg, "already") || p.Inv.Count(ISpoiled) != 2 {
		t.Fatalf("fed twice: %q", msg)
	}
	// a plain crop beside it
	w.Teleport(p, w.Over, x+TS, y)
	g.UseItem(ISeeds)
	plain := w.cropAt(w.Over, tx+1, ty)
	if plain == nil || plain == fed {
		t.Fatal("no second crop")
	}
	w.SetWeather(WClear)
	w.Weather.Forced = true
	for d := 0; d < 2; d++ {
		fed.Lit, plain.Lit = true, true
		w.Clock += 1440
		w.newDay()
	}
	if fed.Growth <= plain.Growth {
		t.Fatalf("fed %.2f vs plain %.2f", fed.Growth, plain.Growth)
	}
	// hens take scraps when there's no grain
	inv := NewInv()
	inv.Add(ISpoiled, 1)
	if petFood(inv, &Pet{Kind: PetHen}) != ISpoiled {
		t.Fatal("hens won't eat scraps")
	}
	inv.Add(IWheat, 1)
	if petFood(inv, &Pet{Kind: PetHen}) != IWheat {
		t.Fatal("hens should prefer grain")
	}
	// saved
	p.P.Spoiled = map[ItemID]int{IMilk: 2}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	c := w.cropAt(w.Over, tx, ty)
	if c == nil || !c.Fed || w.Player.P.Spoiled[IMilk] != 2 {
		t.Fatal("fed bed or the spoiled list lost in the save")
	}
}
