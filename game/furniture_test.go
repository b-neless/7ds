package game

import (
	"strings"
	"testing"
)

// Furniture is drawn at the game's own scale, in the one projection, with
// a contact shadow; a candle stands where it really is (on a table's top,
// in a sconce on the wall, or on a stand); something put down on a table
// lies on its top, and stays there over a save (FIXES §18-28).
func TestFurniture(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	kinds := map[ObjKind]bool{}
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			a, _ := w.furnLook(o)
			if a == nil {
				continue
			}
			kinds[o.Kind] = true
			if !a.Native {
				t.Fatalf("%s drawn from a halved painting", o.Label())
			}
			img := a.Frames[0]
			if img.W > 4*16 || img.H > 3*16 {
				t.Fatalf("%s is %dx%d: out of scale", o.Label(), img.W, img.H)
			}
			if a.OY >= img.H+40 || a.OX < 0 || a.OX > img.W {
				t.Fatalf("%s anchored off its picture", o.Label())
			}
		}
	}
	for _, k := range []ObjKind{OChair, OTable, OBookshelf, OShelf, OChest, OPantry, OCandle} {
		if !kinds[k] {
			t.Fatalf("no redrawn %s in the world", objNames[k])
		}
	}
	// chairs face four ways, each its own picture
	seen := map[*Img]bool{}
	for _, d := range []int{DirDown, DirUp, DirLeft, DirRight} {
		seen[paintChairN(d, woodPlain)] = true
	}
	if len(seen) != 4 {
		t.Fatal("a chair doesn't change with the way it faces")
	}
	// a contact shadow under a barrel: see-through dark pixels at its foot
	b := paintBarrelN(false)
	shadow := 0
	for x := 0; x < b.W; x++ {
		if c := b.At(x, b.H-1); c>>24 > 0 && c>>24 < 0xff {
			shadow++
		}
	}
	if shadow < 4 {
		t.Fatal("a barrel with no shadow under it")
	}
	// candles: on a table, on the wall, on the floor
	var table *Object
	var tm *Map
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OTable && !o.Hidden && table == nil {
				table, tm = o, m
			}
		}
	}
	if table == nil {
		t.Fatal("no table")
	}
	c := w.put(tm, OCandle, table.TX, table.TY, 0, 0, single(PaintCandle(), 6, 29))
	onTable, up := w.candleLook(c)
	floor := &Object{Kind: OCandle, Map: tm, TX: table.TX, TY: table.TY + 2, Art: c.Art}
	stand, _ := w.candleLook(floor)
	if up <= 0 || onTable.OY <= stand.OY-10 || onTable.Frames[0] == stand.Frames[0] {
		t.Fatalf("a candle on a table drawn as one on the floor (anchor %d, %d)", onTable.OY, stand.OY)
	}
	w.RemoveObject(c)
	// put something down on the table in front of you
	p := w.Player
	w.Teleport(p, tm, table.X, table.Y+TS/2)
	p.Dir = DirUp
	p.Inv.Add(IApple, 1)
	if w.tableAhead(p) != table {
		t.Fatal("the table in front of you isn't found")
	}
	msg := w.DropItem(p, IApple)
	var on *Object
	for _, o := range tm.Objects {
		if o.Kind == OItem && ItemID(o.Var) == IApple && !o.Hidden {
			on = o
		}
	}
	if on == nil || on.Table != table || on.Flat {
		t.Fatalf("not on the table: %q", msg)
	}
	if a, up := w.furnLook(on); a == nil || up <= 0 || a.OY < 12 {
		t.Fatal("an apple on the table drawn on the floor")
	}
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w = g.W
	found := false
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OItem && ItemID(o.Var) == IApple && o.Table != nil {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("after a load, the apple's no longer on the table")
	}
}

// The inspector finds what's wrong with where a piece stands: over another
// piece, in a wall (FIXES §25, §86).
func TestFurnitureInspector(t *testing.T) {
	w := newTestWorld(t)
	var ch *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OChest && !o.Hidden && o.Solid() {
			ch = o
			break
		}
	}
	if ch == nil {
		t.Skip("no chest")
	}
	if probs := w.furnitureProblems(ch); len(probs) != 0 {
		t.Fatalf("a chest the world put down has problems: %v", probs)
	}
	clash := w.put(ch.Map, OCrate, ch.TX, ch.TY, 1, 1, single(PaintCrate(), 13, 25))
	if len(w.furnitureProblems(clash)) == 0 {
		t.Fatal("a crate in a chest went unnoticed")
	}
	rep := w.furnitureReport(ch)
	for _, want := range []string{"Chest", "Footprint", "Whose", "Placement"} {
		if !strings.Contains(rep, want) {
			t.Fatalf("the report leaves out %q:\n%s", want, rep)
		}
	}
}
