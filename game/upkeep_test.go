package game

import (
	"strings"
	"testing"
)

// LIFE §175: buildings weather; storms more; worn roofs leak and badly
// worn houses hold less warmth; owners buy timber from the woodcutter and
// mend; you can mend with a hammer and timber; it's saved.
func TestBuildingsWeatherAndAreMended(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var home *Building
	for _, b := range w.Buildings {
		if b.Kind == BHouse && w.mender(b) != nil {
			home = b
			break
		}
	}
	if home == nil {
		t.Skip("no owned house")
	}
	w.SetWeather(WStorm)
	w.upkeepDay()
	if home.Wear <= 0 {
		t.Fatal("a storm and no wear")
	}
	// badly worn: the rain gets in, the warmth gets out
	home.Wear, home.Dirt = 0.9, 0
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	w.upkeepDay()
	if home.Dirt <= 0 {
		t.Fatal("a leaking roof let no rain in")
	}
	owner := w.mender(home)
	cx, cy := home.Center()
	w.Teleport(owner, home.Map, cx, cy)
	worn := w.shelterWarmth(owner)
	home.Wear = 0
	if w.shelterWarmth(owner) <= worn {
		t.Fatal("a house falling apart is as warm as a sound one")
	}
	// the owner buys timber and mends
	home.Wear = 0.6
	crate := w.objNamedKind(w.Over, OCrate, 34, 15)
	if crate == nil {
		t.Skip("no woodcutter's crate")
	}
	crate.Items[IWood] = 10
	var cutter *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWoodcutter {
			cutter = a
		}
	}
	owner.Coins, owner.Inv.Items[IWood] = 100, 0
	cc := cutter.Coins
	for i := 0; i < 20 && owner.NPC.MendFor == 0; i++ {
		w.ownersMendDay()
	}
	if owner.NPC.MendFor != home.ID || owner.Inv.Count(IWood) == 0 || (owner != cutter && cutter.Coins <= cc) {
		t.Fatalf("the owner didn't get timber to mend with (mend %d, wood %d, cutter %d->%d)", owner.NPC.MendFor, owner.Inv.Count(IWood), cc, cutter.Coins)
	}
	act := w.planMend(owner)
	if act == nil || !strings.HasPrefix(act.Label, "mending") {
		t.Fatal("no mending planned")
	}
	w.SetWeather(WClear)
	w.Clock = float64(int(w.Clock/1440))*1440 + 10*60
	w.SetActivity(owner, act)
	for i := 0; i < 240 && home.Wear >= 0.6; i++ {
		runMinutes(w, 1)
	}
	if home.Wear >= 0.6 {
		t.Fatalf("the owner never mended it (wear %.2f, doing %v)", home.Wear, owner.NPC.Act)
	}
	// you, with a hammer and timber
	p := w.Player
	home.Wear = 0.5
	w.Teleport(p, home.Map, cx, cy)
	p.Inv.Add(IHammer, 1)
	p.Inv.Add(IWood, 3)
	g.UseItem(IHammer)
	if home.Wear >= 0.5 || p.Inv.Count(IWood) >= 3 {
		t.Fatalf("mending it yourself: wear %.2f", home.Wear)
	}
	// saved
	home.Wear = 0.42
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if b := g.W.buildingNamed(home.Name); b == nil || b.Wear != 0.42 {
		t.Fatal("the wear wasn't kept")
	}
}
