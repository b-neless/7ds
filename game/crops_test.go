package game

import (
	"strings"
	"testing"
)

func TestSeasonalCrops(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	a := w.Allotment
	x, y := tileCenter(a[0], a[1]+a[3])
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirUp
	tx, ty := facingSquare(p)
	for w.Season() != 0 {
		w.Clock += 1440
	}
	p.Inv.Add(ISeedPumpkin, 2)
	p.Inv.Add(ISeedStrawberry, 2)
	// pumpkins wait for summer
	if msg := w.Sow(p, ISeedPumpkin); !strings.Contains(msg, "summer") || p.Inv.Count(ISeedPumpkin) != 2 {
		t.Fatalf("pumpkins sown in spring: %q", msg)
	}
	// strawberries go in now, and come quickly
	if msg := w.Sow(p, ISeedStrawberry); w.cropAt(w.Over, tx, ty) == nil {
		t.Fatalf("strawberries not sown: %q", msg)
	}
	c := w.cropAt(w.Over, tx, ty)
	days := 0
	for c.Stage < 3 && days < 10 {
		c.Lit = true
		w.Weather.Kind = WClear
		w.Clock += 1440
		w.newDay()
		days++
	}
	if days > 3 {
		t.Fatalf("strawberries took %d watered days", days)
	}
	berries := p.Inv.Count(IStrawberry)
	w.UseObject(p, c)
	if p.Inv.Count(IStrawberry) < berries+3 {
		t.Fatal("no strawberries at harvest")
	}
	// summer: pumpkins, slower
	for w.Season() != 1 {
		w.Clock += 1440
	}
	if msg := w.Sow(p, ISeedPumpkin); w.cropAt(w.Over, tx, ty) == nil {
		t.Fatalf("pumpkin not sown in summer: %q", msg)
	}
	c = w.cropAt(w.Over, tx, ty)
	days = 0
	for c.Stage < 3 && days < 12 {
		c.Lit = true
		w.Clock += 1440
		w.newDay()
		days++
	}
	if days <= 3 || c.Stage < 3 {
		t.Fatalf("pumpkins took %d days (stage %d): should be slower than three", days, c.Stage)
	}
	if c.Art != cropArt(2, 3) {
		t.Fatal("a ripe pumpkin doesn't look like one")
	}
	w.UseObject(p, c)
	if p.Inv.Count(IPumpkin) == 0 {
		t.Fatal("no pumpkin")
	}
	// the seeds are in the shop, and the harvest has its dishes
	store := w.BuildingByKind(BStore)
	if store.StockTarget[ISeedPumpkin] == 0 || store.StockTarget[ISeedBean] == 0 {
		t.Fatal("Oswin doesn't sell the new seeds")
	}
	found := 0
	for _, r := range Recipes {
		if r.Out == IPumpkinPie || r.Out == IStrawberryTart || r.Out == IBeanBroth {
			found++
		}
	}
	if found != 3 {
		t.Fatal("missing harvest recipes")
	}
}
