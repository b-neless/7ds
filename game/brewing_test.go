package game

import (
	"strings"
	"testing"
)

// Wheat makes ale (and with a herb, gruit) in the barrel over days; a
// used barrel must be scrubbed with water before the next brew; ale left
// past its time turns to vinegar; bramble wine left to age comes out
// fine; juice by hand and herb tea at a fire need no barrel and the tea
// gives the flask back; the barrel's state and its lees keep through a
// save.
func TestHomeBrewing(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	barrel := placeAtHome(t, w, p, cottage, IBrewBarrelKit)
	p.Inv.Take(IApple, p.Inv.Count(IApple))
	p.Inv.Take(IHoney, p.Inv.Count(IHoney))
	p.Inv.Add(IWheat, 3)
	p.Inv.Add(IHerb, 1)
	if lbl := w.objectAction(p, barrel); !strings.HasPrefix(lbl, "Make gruit") {
		t.Fatalf("barrel offers %q with wheat and a herb", lbl)
	}
	w.UseVessel(p, barrel)
	if barrel.Items[IGruit] < 4 || barrel.Stage != 4 || p.Inv.Count(IWheat) != 0 || p.Inv.Count(IHerb) != 0 {
		t.Fatalf("gruit not started: %v stage %d", barrel.Items, barrel.Stage)
	}
	for i := 0; i < 4; i++ {
		w.vesselsDay()
	}
	if lbl := w.objectAction(p, barrel); !strings.Contains(lbl, "Take the thistledown gruit") || !strings.Contains(lbl, "turns") {
		t.Fatalf("ready gruit offers %q", lbl)
	}
	w.UseVessel(p, barrel)
	if p.Inv.Count(IGruit) < 4 || !barrel.Foul {
		t.Fatal("didn't get the gruit, or the barrel's clean without scrubbing")
	}
	// the lees: refuse to brew until scrubbed with water
	p.Inv.Add(IWheat, 3)
	p.Inv.Take(IWater, p.Inv.Count(IWater))
	p.Inv.Take(IRiverWater, p.Inv.Count(IRiverWater))
	if lbl := w.objectAction(p, barrel); lbl != "Scrub out the barrel" {
		t.Fatalf("a foul barrel offers %q", lbl)
	}
	if msg := w.UseVessel(p, barrel); !strings.Contains(msg, "no water") || len(barrel.Items) != 0 {
		t.Fatalf("scrubbed without water, or brewed in the lees: %q", msg)
	}
	p.Inv.Add(IWater, 1)
	w.UseVessel(p, barrel)
	if barrel.Foul || p.Inv.Count(IEmptyFlask) == 0 {
		t.Fatal("scrubbing didn't clean it or kept the flask")
	}
	w.UseVessel(p, barrel)
	if barrel.Items[IAle] < 4 {
		t.Fatalf("no ale brewing: %v", barrel.Items)
	}
	// left too long, it turns
	for i := 0; i < 4+5; i++ {
		w.vesselsDay()
	}
	if barrel.Items[ISpoiled] == 0 || barrel.Items[IAle] != 0 {
		t.Fatalf("ale left nine days didn't turn: %v", barrel.Items)
	}
	w.UseVessel(p, barrel)
	p.Inv.Add(IWater, 1)
	w.UseVessel(p, barrel) // scrub
	// bramble wine ages to fine
	p.Inv.Add(IBerries, 3)
	p.Inv.Add(IHoney, 1)
	w.UseVessel(p, barrel)
	if barrel.Items[IBrambleWine] < 3 || barrel.Stage != 6 {
		t.Fatalf("no bramble wine: %v", barrel.Items)
	}
	for i := 0; i < 6+10; i++ {
		w.vesselsDay()
	}
	if barrel.Items[IFineWine] < 3 {
		t.Fatalf("bramble wine didn't age: %v", barrel.Items)
	}
	// a save keeps a foul barrel foul
	w.UseVessel(p, barrel)
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w, p = g.W, g.W.Player
	for _, o := range w.buildingNamed("Vacant Cottage").Map.Objects {
		if o.Kind == OBrewBarrel && !o.Foul {
			t.Fatal("the lees were forgotten in the save")
		}
	}
	if Items[IFineWine].Price <= Items[IBrambleWine].Price*2 {
		t.Fatal("aged wine isn't worth much more")
	}
	// no barrel: juice by hand, tea at a fire (the flask comes back)
	for _, r := range Recipes {
		if r.Out == IHerbTea && r.Station == StCampfire {
			p.Inv.Add(IHerb, 1)
			p.Inv.Add(IWater, 1)
			p.Inv.Take(ICookingPot, p.Inv.Count(ICookingPot))
			if r.canMake(p) {
				t.Fatal("brewed tea over a campfire without a pot")
			}
			p.Inv.Add(ICookingPot, 1)
			fl := p.Inv.Count(IEmptyFlask)
			r.TakeMaterials(p)
			w.FinishCraft(p, r, 1)
			if p.Inv.Count(IHerbTea) < 2 || p.Inv.Count(IEmptyFlask) != fl+1 {
				t.Fatal("tea not made or the flask kept")
			}
		}
	}
	p.P.Needs.Warmth = 50
	g.UseItem(IHerbTea)
	if p.P.Needs.Warmth < 60 {
		t.Fatal("tea didn't warm")
	}
	if perishRate(IAppleJuice) <= 0 {
		t.Fatal("juice keeps forever")
	}
}

// The Kettle's ale is brewed: no ale appears on the shelves from nowhere;
// Marta taps ready casks and brews into empty ones from the pantry's
// grain over three days; with no grain, the ale runs out; Gil brings
// wheat; the caravan brings malt, southern wine and Kingsbridge beer.
func TestKettleBrewsItsAle(t *testing.T) {
	w := newTestWorld(t)
	b := w.BuildingByKind(BTavern)
	kegs := w.kettleKegs(b)
	pantry := w.pantryOf(b)
	if len(kegs) < 2 || pantry == nil || !w.brewsOwnAle(b) {
		t.Fatal("no casks at the Kettle")
	}
	// nothing from the back room
	b.Stock[IAle] = 0
	for i := 0; i < 200; i++ {
		w.restock(b)
	}
	if b.Stock[IAle] != 0 {
		t.Fatal("ale came onto the shelves from nowhere")
	}
	// a week: brewed and tapped
	brewed := 0
	pantry.Items[IWheat] = 12
	w.Caravan = nil
	for d := 0; d < 7; d++ {
		before := map[*Object]int{}
		for _, k := range kegs {
			before[k] = k.Stage
		}
		runMinutes(w, 1440)
		for _, k := range kegs {
			if k.Stage > before[k] && k.Stage >= kegDays-1 {
				brewed++
			}
		}
	}
	if brewed == 0 || pantry.Items[IWheat] >= 12+8 {
		t.Fatalf("Marta didn't brew in a week (wheat %d)", pantry.Items[IWheat])
	}
	if b.Stock[IAle] == 0 {
		t.Fatal("no ale on tap after a week of brewing")
	}
	// no grain anywhere: the ale runs out
	crate := w.objNamedKind(w.Over, OCrate, 32, 59)
	for i := 0; i < 10*48; i++ {
		pantry.Items[IWheat] = 0 // nor from Gil, nor the caravan's malt
		if crate != nil {
			crate.Items[IWheat] = 0
		}
		runMinutes(w, 30)
	}
	left := b.Stock[IAle]
	for _, k := range kegs {
		left += k.Items[IAle]
	}
	if left > 4 {
		t.Fatalf("ten days without grain and still %d mugs", left)
	}
	// Gil brings wheat over when the Kettle runs low
	if crate != nil {
		crate.Items[IWheat] = 10
		gil := w.ByName["Gil Barrow"]
		got := false
		for i := 0; i < 6*24 && !got; i++ {
			runMinutes(w, 60)
			// (Marta may have it in the mash before anyone looks in the pantry)
			got = pantry.Items[IWheat] > 0 || crate.Items[IWheat] <= 6
		}
		if !got {
			t.Fatalf("Gil never brought wheat over (doing %v)", gil.NPC.Act)
		}
	}
}
