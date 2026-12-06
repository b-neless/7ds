package game

import "testing"

func TestSowWaterHarvest(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	a := w.Allotment
	if a[2] == 0 {
		t.Fatal("no village allotment")
	}
	// stand south of the allotment's first square, facing it
	x, y := tileCenter(a[0], a[1]+a[3])
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirUp
	tx, ty := facingSquare(p)
	if !w.inAllotment(w.Over, tx, ty) {
		t.Fatalf("facing (%d,%d), not the allotment at %v", tx, ty, a)
	}
	p.Inv.Take(ISeeds, p.Inv.Count(ISeeds))
	p.Inv.Add(ISeeds, 3)
	for w.Season() == 3 {
		w.Clock += 1440
	}
	g.UseItem(ISeeds)
	c := w.cropAt(w.Over, tx, ty)
	if c == nil || c.Owner != p || !c.Planted || p.Inv.Count(ISeeds) != 2 {
		t.Fatal("using seeds didn't sow the square ahead")
	}
	// Gil's field refuses
	for _, o := range w.Over.Objects {
		if o.Kind == OCrop && !o.Planted {
			w.Teleport(p, w.Over, o.X+float64(TS), o.Y+8)
			p.Dir = DirLeft
			if msg := w.Sow(p, ISeeds); p.Inv.Count(ISeeds) != 2 {
				t.Fatalf("sowing in Gil's field should be refused: %q", msg)
			}
			break
		}
	}
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirUp
	// water it through the interaction, three days, harvest
	p.Inv.Add(IHoe, 1) // and keep the weeds down
	for d := 0; d < 3; d++ {
		w.Weather.Kind = WClear
		it := w.FindInteract(p)
		if it == nil || it.Obj != c {
			t.Fatalf("day %d: facing the crop should offer it: %+v", d, it)
		}
		if c.Weeds >= 0.4 {
			g.doInteract(it) // hoe first
			if c.Weeds != 0 {
				t.Fatal("hoeing left the weeds")
			}
			it = w.FindInteract(p)
		}
		g.doInteract(it)
		if !c.Lit {
			t.Fatal("watering didn't take")
		}
		w.Clock += 1440
		w.newDay()
	}
	if c.Stage < 3 {
		t.Fatalf("watered three days and only stage %d", c.Stage)
	}
	if w.Crime.Offences != 0 {
		t.Fatal("tending your own crop shouldn't be a crime")
	}
	before := p.Inv.Count(ICarrot) + p.Inv.Count(ICabbage)
	off := w.Crime.Offences
	if msg := w.UseObject(p, c); msg == "" {
		t.Fatal("harvest said nothing")
	}
	if p.Inv.Count(ICarrot)+p.Inv.Count(ICabbage) <= before || w.Crime.Offences != off {
		t.Fatal("harvesting your own crop should give produce and no crime")
	}
	if w.cropAt(w.Over, tx, ty) != nil {
		t.Fatal("the square should be free to sow again")
	}
	// sow again and save mid-growth
	g.UseItem(ISeeds)
	c = w.cropAt(w.Over, tx, ty)
	c.Growth, c.Stage = 1.5, 1
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	c2 := g.W.cropAt(g.W.Over, tx, ty)
	if c2 == nil || c2.Owner != g.W.Player || c2.Stage != 1 || c2.Growth != 1.5 {
		t.Fatal("the sown crop wasn't saved")
	}
}
