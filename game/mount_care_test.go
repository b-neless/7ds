package game

import (
	"encoding/json"
	"testing"
)

// A mount needs water as well as feed: she drinks for herself grazing by
// the river, stabled, or when you let her at the water; dry, she slows,
// won't gallop, and at last won't be ridden. Galloped while blown or
// through mud she may go lame, and then walks only until it mends, faster
// stabled or with a poultice of silverleaf. Kept through saves.
func TestMountsDrinkAndGoLame(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	h := buyMount(t, w, mHorse)
	hs := h.Horse
	hs.Trained, hs.Saddle, hs.Bridle, hs.Bond = 3, true, true, 30
	// out in a dry field, far from water
	dry := false
	for ty := 4; ty < 80 && !dry; ty += 3 {
		for tx := 40; tx < 100 && !dry; tx += 3 {
			x, y := tileCenter(tx, ty)
			h.X, h.Y = x, y
			if w.horseCanStand(w.Over, x, y) && !w.mountWater(h, 4) {
				dry = true
				hs.HomeX, hs.HomeY = x, y
			}
		}
	}
	if !dry {
		t.Skip("no dry field")
	}
	hs.WaterDay = w.today1()
	for d := 0; d < 2; d++ {
		w.Clock += 1440
		w.mountsCareDay()
	}
	if w.thirstyDays(hs) < 2 {
		t.Fatalf("two days in a dry field and not thirsty (%d)", w.thirstyDays(hs))
	}
	w.Teleport(p, w.Over, h.X, h.Y)
	p.Riding = h
	if run, walk := w.mountPace(p, true), w.mountPace(p, false); run > walk*1.05 {
		t.Fatal("she gallops dry")
	}
	p.Riding = nil
	if msg := w.LetHerDrink(h); w.thirstyDays(hs) != 2 || msg == "" {
		t.Fatal("drank with no water near")
	}
	// down to the river
	var wx, wy float64
	for ty := 0; ty < w.Over.H && wx == 0; ty++ {
		for tx := 0; tx < w.Over.W; tx++ {
			x, y := tileCenter(tx, ty)
			h.X, h.Y = x, y
			if w.horseCanStand(w.Over, x, y) && w.mountWater(h, 1) {
				wx, wy = x, y
				break
			}
		}
	}
	h.X, h.Y = wx, wy
	w.LetHerDrink(h)
	if w.thirstyDays(hs) != 0 {
		t.Fatal("didn't drink at the river")
	}
	// lame: galloping blown
	p.Riding = h
	hs.Tire = 0.95
	for i := 0; i < 5000 && hs.Lame == 0; i++ {
		p.Moving = true
		w.lameTick(p, h, 1, true)
	}
	if hs.Lame == 0 {
		t.Fatal("ran blown and never stumbled")
	}
	if run, walk := w.mountPace(p, true), w.mountPace(p, false); run > walk*1.05 {
		t.Fatal("galloping lame")
	}
	p.Riding = nil
	lame := hs.Lame
	p.Inv.Add(IHerb, 2)
	w.PoulticeLeg(p, h)
	if hs.Lame != max(0, lame-2) || p.Inv.Count(IHerb) != 1 {
		t.Fatal("the poultice did nothing")
	}
	if again := w.PoulticeLeg(p, h); hs.Lame != max(0, lame-2) && again != "" {
		t.Fatal("two poultices in a day")
	}
	// kept through a save
	hs.Lame, hs.WaterDay = 4, w.today1()-1
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(sd)
	var back SaveData
	json.Unmarshal(raw, &back)
	if err := g.loadSave(&back); err != nil {
		t.Fatal(err)
	}
	w = g.W
	var h2 *Actor
	for _, a := range w.Actors {
		if a.Horse != nil && !a.Removed && a.Horse.Owner == w.Player.ID {
			h2 = a
		}
	}
	if h2 == nil || h2.Horse.Lame != 4 || w.thirstyDays(h2.Horse) != 1 {
		t.Fatal("water and lameness lost in the save")
	}
	// mends day by day
	w.Clock += 1440
	w.mountsCareDay()
	if h2.Horse.Lame != 3 {
		t.Fatalf("didn't mend overnight: %d", h2.Horse.Lame)
	}
}
