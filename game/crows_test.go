package game

import (
	"strings"
	"testing"
)

func gardenWithCrops(t *testing.T) (*Game, *World, *Actor, []*Object) {
	t.Helper()
	g := newTestGame(t)
	w := g.W
	p := w.Player
	tx, ty := w.openMeadow(0, 0, 10, 6)
	if tx < 0 {
		t.Skip("no room for a garden")
	}
	var crops []*Object
	for i := 0; i < 4; i++ {
		x, y := tx+1+i, ty+2
		w.Over.Set(x, y, TFarm)
		c := w.put(w.Over, OCrop, x, y, 0, 0, nil)
		c.Var, c.Growth, c.Stage, c.Planted, c.Owner = 1, 2.5, 2, true, p
		c.Art = cropArt(c.Var, c.Stage)
		crops = append(crops, c)
	}
	// keep the player well away
	x, y := tileCenter(tx+5, ty+30)
	w.Teleport(p, w.Over, x, y)
	return g, w, p, crops
}

func growthOf(cs []*Object) float64 {
	s := 0.0
	for _, c := range cs {
		s += c.Growth
	}
	return s
}

// Crows set unguarded crops back and wait in the rows till you come;
// they don't touch a garden with a scarecrow.
func TestCrowsAndScarecrows(t *testing.T) {
	_, w, p, crops := gardenWithCrops(t)
	w.Clock = float64(w.Day()-1)*1440 + 6*60
	before := growthOf(crops)
	for i := 0; i < 30 && growthOf(crops) == before; i++ {
		w.crowsDay()
	}
	if growthOf(crops) >= before {
		t.Fatal("the crows never came")
	}
	n := 0
	var crow *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCrow {
			n++
			crow = o
		}
	}
	if n == 0 {
		t.Fatal("no crows in the rows")
	}
	for _, c := range crops {
		if c.Growth < 1 {
			t.Fatal("the crows dug up a seedling entirely")
		}
	}
	// walk up: they fly off
	w.Teleport(p, w.Over, crow.X+20, crow.Y)
	w.updateCrows()
	for _, o := range w.Over.Objects {
		if o.Kind == OCrow && dist(o.X, o.Y, p.X, p.Y) < 4*TS {
			t.Fatal("the crows stayed put with you standing over them")
		}
	}
	// a scarecrow keeps them off
	p.Inv.Add(IScarecrow, 1)
	w.Teleport(p, w.Over, crops[1].X, crops[1].Y-TS)
	p.Dir = DirUp
	if msg := w.PutUpScarecrow(p); !strings.Contains(msg, "crows") {
		t.Fatalf("couldn't put up the scarecrow: %q", msg)
	}
	before = growthOf(crops)
	for i := 0; i < 40; i++ {
		w.crowsDay()
	}
	if growthOf(crops) != before {
		t.Fatal("crows got past the scarecrow")
	}
}

// A scarecrow put up stays up through a save, and comes down again.
func TestScarecrowSaved(t *testing.T) {
	g, w, p, crops := gardenWithCrops(t)
	p.Inv.Add(IScarecrow, 1)
	w.Teleport(p, w.Over, crops[0].X, crops[0].Y-TS)
	p.Dir = DirUp
	w.PutUpScarecrow(p)
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	var sc *Object
	n := 0
	for _, o := range w.Over.Objects {
		if o.Kind == OScarecrow {
			sc = o
			n++
		}
	}
	if n != 1 || sc.Owner != p {
		t.Fatalf("%d scarecrows after loading", n)
	}
	w.UseObject(p, sc)
	if p.Inv.Count(IScarecrow) != 1 || len(p.P.Scarecrows) != 0 {
		t.Fatal("taking it down didn't work")
	}
}
