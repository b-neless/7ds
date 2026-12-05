package game

import (
	"strings"
	"testing"
)

func buyMount(t *testing.T, w *World, kind int) *Actor {
	t.Helper()
	gil := w.ByName["Gil Barrow"]
	p := w.Player
	p.Coins += mountKinds[kind].Price
	before := map[*Actor]bool{}
	for _, a := range w.Actors {
		before[a] = true
	}
	w.BuyMount(gil, kind)
	for _, a := range w.Actors {
		if !before[a] && a.Horse != nil {
			return a
		}
	}
	t.Fatal("nothing bought")
	return nil
}

// Horses, ponies, donkeys and mules: each its own pace; Gil's horses and
// ponies come broken and tacked, his donkeys and mules need working on
// the rein and a bridle before they'll carry you; bareback is slower than
// saddled; a packed animal isn't ridden but carries a great deal, led
// behind you; mounts tire and recover; a mule goes through mud a horse
// slows in.
func TestMountKinds(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	x, y := w.openMeadow(60, 40, 10, 4)
	cx, cy := tileCenter(x+2, y+2)
	w.Teleport(p, w.Over, cx, cy)
	horse := buyMount(t, w, mHorse)
	pony := buyMount(t, w, mPony)
	donkey := buyMount(t, w, mDonkey)
	if horse.Horse.Kind != mHorse || pony.Horse.Kind != mPony || donkey.Horse.Kind != mDonkey {
		t.Fatal("wrong kinds")
	}
	pace := func(h *Actor, run bool) float64 {
		w.Teleport(h, w.Over, p.X, p.Y)
		p.Riding = h
		v := w.mountPace(p, run)
		p.Riding = nil
		return v
	}
	if !(pace(horse, true) > pace(pony, true) && pace(pony, true) > pace(donkey, true)) {
		t.Fatalf("gallops: horse %.2f pony %.2f donkey %.2f", pace(horse, true), pace(pony, true), pace(donkey, true))
	}
	// the donkey: not broken, no bridle
	if msg := w.Mount(p, donkey); p.Riding != nil || !strings.Contains(msg, "rein") {
		t.Fatalf("rode an unbroken donkey: %q", msg)
	}
	for d := 0; d < 3; d++ {
		p.St = p.MaxSt
		if msg := w.TrainOnRein(p, donkey); d < 2 && !strings.Contains(msg, "rein") && !strings.Contains(msg, "weight") {
			t.Fatalf("training: %q", msg)
		}
		if msg := w.TrainOnRein(p, donkey); !strings.Contains(msg, "today") && !strings.Contains(msg, "already") {
			t.Fatalf("trained twice in a day: %q", msg)
		}
		w.Clock += 1440
	}
	if msg := w.Mount(p, donkey); p.Riding != nil || !strings.Contains(msg, "bridle") {
		t.Fatalf("rode with no bridle: %q", msg)
	}
	p.Inv.Add(IBridle, 1)
	w.Tack(p, donkey, IBridle, true)
	if msg := w.Mount(p, donkey); p.Riding != donkey {
		t.Fatalf("broken and bridled, still refused: %q", msg)
	}
	bare := w.mountPace(p, true)
	w.Dismount(p)
	p.Inv.Add(ISaddle, 1)
	w.Tack(p, donkey, ISaddle, true)
	w.Mount(p, donkey)
	if saddled := w.mountPace(p, true); saddled <= bare {
		t.Fatalf("bareback %.2f, saddled %.2f", bare, saddled)
	}
	w.Dismount(p)
	// packed: not ridden, carries a lot, led
	p.Inv.Add(IPackSaddle, 1)
	if msg := w.Tack(p, donkey, IPackSaddle, true); !strings.Contains(msg, "other") {
		t.Fatalf("a pack saddle over a riding saddle: %q", msg)
	}
	w.Tack(p, donkey, ISaddle, false)
	w.Tack(p, donkey, IPackSaddle, true)
	if !donkey.Horse.Pack || mountCapacity(donkey.Horse) <= mountKinds[mHorse].Carry {
		t.Fatal("a packed donkey carries no more than a horse's bags")
	}
	if msg := w.Mount(p, donkey); p.Riding != nil || !strings.Contains(msg, "packed") {
		t.Fatalf("rode a packed donkey: %q", msg)
	}
	p.Inv.Add(IWood, 50)
	n := 0
	for i := 0; i < 60; i++ {
		if w.loadMount(p, donkey, IWood) == "" {
			n++
		}
	}
	if n != mountCapacity(donkey.Horse) || mountLoad(donkey.Horse) != n {
		t.Fatalf("loaded %d of %d", n, mountCapacity(donkey.Horse))
	}
	donkey.Horse.Led = true
	w.Teleport(donkey, w.Over, p.X+8*TS, p.Y)
	for i := 0; i < 600; i++ {
		w.Step(tick)
	}
	if dist(donkey.X, donkey.Y, p.X, p.Y) > 2*TS {
		t.Fatal("a led donkey doesn't follow")
	}
	// tiring: a long gallop
	w.Mount(p, horse)
	p.Moving = true
	fresh := w.mountPace(p, true)
	for i := 0; i < 60*60*4; i++ {
		w.mountTick(p, 1.0/60, true)
	}
	if horse.Horse.Tire < 0.85 || w.mountPace(p, true) >= fresh {
		t.Fatalf("a long gallop: tire %.2f, pace %.2f→%.2f", horse.Horse.Tire, fresh, w.mountPace(p, true))
	}
	p.Moving = false
	for i := 0; i < 60*60*2; i++ {
		w.mountTick(p, 1.0/60, false)
	}
	if horse.Horse.Tire > 0.5 {
		t.Fatal("rest didn't help")
	}
	w.Dismount(p)
	// a save keeps it all
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	var d2 *Actor
	for _, a := range g.W.Actors {
		if a.Horse != nil && a.Horse.Kind == mDonkey {
			d2 = a
		}
	}
	if d2 == nil || !d2.Horse.Pack || d2.Horse.Trained != 3 || mountLoad(d2.Horse) != n {
		t.Fatal("the donkey and her pack didn't survive a save")
	}
}

// Gil's stable: two coins a day for keep, feeding and brushing; no money
// and she's turned out. The caravan's pack mule comes with it, is stabled
// at Gil's while it trades, and goes with it.
func TestStablesAndTheCaravanMule(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	h := buyMount(t, w, mPony)
	p.Coins = 10
	w.StableMount(p, h)
	if !h.Horse.Stabled {
		t.Fatal("not stabled")
	}
	h.Horse.FedDay = 1
	w.Clock += 1440
	w.mountsDay()
	if p.Coins != 10-stableFee || h.Horse.FedDay != w.today1() || !h.Horse.Stabled {
		t.Fatalf("a day in the stable: coins %d, fed %d", p.Coins, h.Horse.FedDay)
	}
	p.Coins = 0
	w.mountsDay()
	if h.Horse.Stabled {
		t.Fatal("kept on with no money")
	}
	// the caravan
	kettle := w.BuildingByKind(BTavern)
	wheat0, wine0 := w.pantryOf(kettle).Items[IWheat], kettle.Stock[IWine]
	w.spawnCaravan()
	cv := w.Caravan
	var mule *Actor
	for _, a := range w.Actors {
		if a.Horse != nil && a.Horse.Owner == cv.ID {
			mule = a
		}
	}
	if mule == nil || mule.Horse.Kind != mMule || !mule.Horse.Pack || mountLoad(mule.Horse) == 0 {
		t.Fatal("no pack mule with the caravan")
	}
	for i := 0; i < 60*60*6 && !mule.Horse.Stabled; i++ {
		w.Step(tick)
	}
	if !mule.Horse.Stabled || mountLoad(mule.Horse) != 0 {
		t.Fatal("the caravan's mule was never unloaded and stabled")
	}
	if w.pantryOf(kettle).Items[IWheat] <= wheat0 || kettle.Stock[IWine] <= wine0 || kettle.Stock[IBeer] == 0 {
		t.Fatal("the caravan brought the Kettle no malt, wine or beer")
	}
	cv.Removed = true
	w.Step(tick)
	if !mule.Removed {
		t.Fatal("the mule stayed when the caravan went")
	}
}

// A horse near a wolf may rear and throw you (a donkey hardly ever); a
// horse goes slower in mud after rain, a mule doesn't.
func TestMountFrightAndMud(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	x, y := w.openMeadow(60, 40, 10, 4)
	cx, cy := tileCenter(x+2, y+2)
	w.Teleport(p, w.Over, cx, cy)
	horse := buyMount(t, w, mHorse)
	horse.Horse.Bond = 0
	w.Mount(p, horse)
	w.SpawnWolf(w.Over, p.X+3*TS, p.Y, false, false, true)
	for i := 0; i < 60*60 && p.Riding != nil; i++ {
		p.Moving = true
		w.mountTick(p, 1.0/60, false)
	}
	if p.Riding != nil {
		t.Fatal("a nervous horse never shied at a wolf beside her")
	}
	mule := buyMount(t, w, mMule)
	mule.Horse.Trained, mule.Horse.Bridle, mule.Horse.Saddle = 3, true, true
	horse.Horse.Bond = 80
	// mud
	for w.Season() != 0 {
		w.Clock += 1440
	}
	w.SetWeather(WRain)
	w.Weather.Forced, w.Weather.Rain = true, 1
	w.groundWet = 1 // (a day of it)
	var dirt [2]int
	found := false
	for yy := 2; yy < w.Over.H-2 && !found; yy++ {
		for xx := 2; xx < w.Over.W-2 && !found; xx++ {
			if w.Over.At(xx, yy) == TDirt && w.Over.Walkable(xx, yy) {
				dirt, found = [2]int{xx, yy}, true
			}
		}
	}
	if !found || w.puddleWet() <= 0.5 {
		t.Skip("no mud to be had")
	}
	dx, dy := tileCenter(dirt[0], dirt[1])
	w.Teleport(p, w.Over, dx, dy)
	pace := func(h *Actor) float64 {
		p.Riding = h
		h.Horse.Tire = 0
		v := w.mountPace(p, false) / mkOf(h.Horse).Ride / w.horseSpeed(h.Horse)
		p.Riding = nil
		return v
	}
	if pace(horse) >= 0.99 || pace(mule) < 0.99 {
		t.Fatalf("in the mud: horse %.2f, mule %.2f", pace(horse), pace(mule))
	}
}
