package game

import (
	"math"
	"strings"
	"testing"
)

func TestSnaresAndBeehives(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	// a quiet patch of meadow, well away from the square
	gx, gy := -1, -1
	m := w.Over
	for ty := 5; ty < m.H-5 && gx < 0; ty++ {
		for tx := 5; tx < m.W-5; tx++ {
			if math.Hypot(float64(tx)-60, float64(ty)-45.5) < 24 {
				continue
			}
			ok := true
			for dy := -1; dy <= 1 && ok; dy++ {
				for dx := -1; dx <= 2; dx++ {
					if m.At(tx+dx, ty+dy) != TGrass || !m.Walkable(tx+dx, ty+dy) || m.BldAt(tx+dx, ty+dy) >= 0 || w.objAt(m, tx+dx, ty+dy) || w.objAtTile(m, tx+dx, ty+dy) != nil {
						ok = false
						break
					}
				}
			}
			if ok {
				gx, gy = tx, ty
				break
			}
		}
	}
	if gx < 0 {
		t.Fatal("no meadow")
	}
	x, y := tileCenter(gx, gy)
	w.Teleport(p, m, x, y)
	p.Dir = DirRight
	p.Inv.Add(ISnare, 1)
	if msg := w.SetTrap(p, ISnare); !strings.Contains(msg, "peg") {
		t.Fatalf("couldn't set the snare: %q", msg)
	}
	var snare *Object
	for _, o := range m.Objects {
		if o.Kind == OSnare {
			snare = o
		}
	}
	if snare == nil || w.objectAction(p, snare) != "Check the snare" {
		t.Fatal("no snare to check")
	}
	for i := 0; i < 30 && snare.Stage == 0; i++ {
		w.trapsDay()
	}
	if snare.Stage == 0 {
		t.Fatal("thirty nights and no rabbit")
	}
	// it survives a save, catch and all
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w, p, m = g.W, g.W.Player, g.W.Over
	snare = nil
	for _, o := range m.Objects {
		if o.Kind == OSnare {
			snare = o
		}
	}
	if snare == nil || snare.Stage != 1 || snare.Owner != p {
		t.Fatal("the snare wasn't saved")
	}
	meat := p.Inv.Count(IRabbitMeat)
	w.UseTrap(p, snare)
	if p.Inv.Count(IRabbitMeat) != meat+1 {
		t.Fatal("no rabbit from the snare")
	}
	if !snare.Hidden && snare.Stage == 0 {
		// still set: check it while empty and it comes up
		snares := p.Inv.Count(ISnare)
		w.UseTrap(p, snare)
		if p.Inv.Count(ISnare) != snares+1 {
			t.Fatal("an empty snare didn't come up")
		}
	}

	// a hive fills over three days outside winter
	w.Teleport(p, m, x, y)
	p.Dir = DirRight
	p.Inv.Add(IBeehiveKit, 1)
	w.SetTrap(p, IBeehiveKit)
	var hive *Object
	for _, o := range m.Objects {
		if o.Kind == OHive && !o.Hidden {
			hive = o
		}
	}
	if hive == nil {
		t.Fatal("no hive")
	}
	if msg := w.UseTrap(p, hive); !strings.Contains(msg, "busy") {
		t.Fatalf("an empty hive gave: %q", msg)
	}
	for i := 0; i < 3; i++ {
		w.trapsDay()
	}
	if w.objectAction(p, hive) != "Take the honey" {
		t.Fatal("the hive isn't full after three days")
	}
	honey := p.Inv.Count(IHoney)
	p.Held = HTorch
	msg := w.UseTrap(p, hive)
	if p.Inv.Count(IHoney) < honey+2 || strings.Contains(msg, "sting") {
		t.Fatalf("honey: %q", msg)
	}
	// nothing in winter
	for w.Season() != 3 {
		w.Clock += 1440
	}
	for i := 0; i < 5; i++ {
		w.trapsDay()
	}
	if hive.Stage != 0 {
		t.Fatal("the bees made honey in winter")
	}
	// the hive is your own furniture, not a plant, after loading
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	hives, plants := 0, 0
	for _, o := range g.W.Over.Objects {
		if o.Kind == OHive {
			hives++
		}
		if o.Kind == OPlant && o.Placed {
			plants++
		}
	}
	if hives != 1 || plants != 0 {
		t.Fatalf("after loading: %d hives, %d stray plants", hives, plants)
	}
}
