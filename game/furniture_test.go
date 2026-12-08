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
	for _, k := range []ObjKind{OChair, OTable, OBookshelf, OShelf, OChest, OPantry, OCandle, ORock, OOre} {
		if !kinds[k] {
			t.Fatalf("no redrawn %s in the world", objNames[k])
		}
	}
	// the market stalls too, wherever they stand, with the town's stalls
	// and the roadside's drawn the same way
	stalls := 0
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OStall && o.Art != nil {
				stalls++
				if !o.Art.Native || o.Art.Frames[0].W > 4*16 || o.Art.Frames[0].H > 3*16 {
					t.Fatalf("%s drawn from a halved painting or out of scale", o.Label())
				}
			}
		}
	}
	if sa := stallArt(0xc86a30, 2); stalls == 0 || !sa.Native || len(sa.Frames) != 2 {
		t.Fatal("no stall at the game's scale")
	}
	// kept animals' homes (the hutch, the mews, the pigeon loft) and the
	// yard's pieces
	for _, k := range []ObjKind{OHutch, OMews, OLoft, OTrough, OFeedBin, OTrainingPost, ONestBox, OBirdTable, OHangingFeeder, OBirdBath, OParkSign, OGate, OFence} {
		if a, _ := w.furnLook(&Object{Kind: k, TW: 1, TH: 1, Art: nativeArt(8, 17, paintHutchN())}); a == nil || !a.Native || a.Frames[0].W > 2*16 {
			t.Fatalf("a %s isn't drawn at the game's scale", objNames[k])
		}
	}
	// the standing props and the rest of the room's pieces drawn at the
	// game's scale wherever they're put: signposts, the notice board, the
	// well, graves, weapon racks, training dummies, rugs, plants,
	// washstands, stairs
	props := map[ObjKind]bool{OSign: true, ONotice: true, OWell: true, OGrave: true, ORack: true, ODummy: true, ORug: true, OPlant: true, OWashstand: true, OStairs: true,
		OCampfire: true, OTent: true, OBedroll: true, OCairn: true, OHay: true, ODig: true, OScarecrow: true, OLamp: true, OShrine: true}
	seenProp := map[ObjKind]bool{}
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if props[o.Kind] && o.Art != nil {
				seenProp[o.Kind] = true
				if !o.Art.Native {
					t.Fatalf("%s on %s drawn from a halved painting", o.Label(), m.ID)
				}
			}
		}
	}
	for _, k := range []ObjKind{OWell, ONotice, OGrave, ORack, ODummy, ORug, OStairs, OCampfire, OHay, OLamp} {
		if !seenProp[k] {
			t.Fatalf("no %s in the world to look at", objNames[k])
		}
	}
	for _, a := range []*Art{signArt(), picnicArt(1), graveArt(2), tentArt(), cairnArt(), bedrollArt(), cartArt(), campfireArt(), scarecrowArt(), hayArt(), digArt(), lampArt(), shrineArt()} {
		if !a.Native || a.Frames[0].W > 3*16 {
			t.Fatal("a signpost, picnic blanket, grave, tent, cairn, bedroll, cart or campfire from a halved painting")
		}
	}
	// every kind of fence a tile wide, and rot showing on a rotten one
	for _, k := range fenceKinds {
		f := &Object{Kind: OFence, Var: k.Var, TW: 1, TH: 1, Art: single(PaintFenceH(), 16, 25), MaxHP: 10, HP: 10}
		sound, _ := w.furnLook(f)
		rot, _ := w.furnLook(&Object{Kind: OFence, Var: k.Var, TW: 1, TH: 1, Art: f.Art, MaxHP: 10, HP: 1})
		if sound == nil || !sound.Native || sound.Frames[0].W != 16 || k.Var != fenceWorld && rot.Frames[0] == sound.Frames[0] {
			t.Fatalf("a %s isn't drawn at the game's scale, or doesn't show rot", k.Name)
		}
	}
	// a one-tile settle (a bench kit's) too, a tile wide
	if a, _ := w.furnLook(&Object{Kind: OBench, TW: 1, TH: 1, Art: single(PaintBench(true), 25, 26)}); a == nil || !a.Native || a.Frames[0].W != 16 {
		t.Fatal("a one-tile settle isn't drawn at the game's scale")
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
