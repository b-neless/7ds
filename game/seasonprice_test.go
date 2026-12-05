package game

import "testing"

// Seasonal goods are cheap in season and dear out of it.
func TestSeasonalPrices(t *testing.T) {
	w := newTestWorld(t)
	store := w.BuildingByKind(BStore)
	price := func(s int, id ItemID) int {
		atSeason(w, s)
		return w.Price(store, id, true)
	}
	if price(2, IApple) >= price(1, IApple) {
		t.Fatal("apples no cheaper at harvest")
	}
	if price(3, IFirewood) <= price(1, IFirewood) {
		t.Fatal("firewood no dearer in winter")
	}
	if price(1, IStrawberry) >= price(3, IStrawberry) {
		t.Fatal("strawberries no cheaper in summer")
	}
	if price(0, IBread) != price(2, IBread) {
		t.Fatal("bread shouldn't follow the season")
	}
	// selling follows it too
	atSeason(w, 3)
	winter := w.Price(store, IFleece, false)
	atSeason(w, 0)
	if w.Price(store, IFleece, false) >= winter {
		t.Fatal("fleece fetches no more in winter than just after the shearing")
	}
}
