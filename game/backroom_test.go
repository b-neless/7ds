package game

import "testing"

// Oswin's shelves are refilled only from his back room, and the back room
// only by the caravan: with the back room empty, the shelves run down and
// stay down; the caravan's goods go into the back and then out onto the
// shelves.
func TestStoreStockedByTrade(t *testing.T) {
	w := newTestWorld(t)
	store := w.BuildingByKind(BStore)
	if store.Back == nil || store.Back[ISeeds] == 0 {
		t.Fatal("nothing in the store's back room to begin with")
	}
	for id := range store.Stock {
		store.Stock[id] = 0
	}
	store.Back = map[ItemID]int{}
	for i := 0; i < 300; i++ {
		w.restock(store)
	}
	for id, n := range store.Stock {
		if n > 0 {
			t.Fatalf("%d %s appeared on the shelves from nowhere", n, Items[id].Name)
		}
	}
	w.spawnCaravan()
	for i := 0; i < 60*60*6 && store.Back[ISeeds] == 0; i++ {
		w.Step(tick)
	}
	if store.Back[ISeeds] == 0 {
		t.Fatal("the caravan delivered nothing to the back room")
	}
	for i := 0; i < 100; i++ {
		w.restock(store)
	}
	if store.Stock[ISeeds] == 0 || store.Stock[ISeeds]+store.Back[ISeeds] > store.StockTarget[ISeeds]*2 {
		t.Fatalf("seeds: shelf %d, back %d", store.Stock[ISeeds], store.Back[ISeeds])
	}
}

// The crafting list can be searched (by product or ingredient) and cut
// down to what you have the makings of; each recipe says what else its
// product is used for.
func TestCraftCatalogue(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cm := &CraftMenu{St: StBench}
	cm.Update(g)
	all := len(cm.recs)
	cm.search = "rope"
	cm.Update(g)
	if len(cm.recs) == 0 || len(cm.recs) >= all {
		t.Fatalf("searching rope: %d of %d", len(cm.recs), all)
	}
	for _, r := range cm.recs {
		if !recipeMatches(r, "rope") {
			t.Fatalf("%s doesn't involve rope", Items[r.Out].Name)
		}
	}
	cm.search = ""
	cm.onlyCan = true
	for id := range p.Inv.Items {
		p.Inv.Take(id, p.Inv.Count(id))
	}
	cm.Update(g)
	if len(cm.recs) != 0 {
		t.Fatalf("with nothing in the bag, %d things can be made", len(cm.recs))
	}
	p.Inv.Add(IWood, 1)
	cm.Update(g)
	if len(cm.recs) == 0 {
		t.Fatal("a piece of timber makes nothing at the bench")
	}
	if recipeUses(IWood) == "" || recipeUses(IHoney) == "" {
		t.Fatal("no uses listed for timber or honey")
	}
}
