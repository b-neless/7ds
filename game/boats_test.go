package game

import "testing"

func TestRowboat(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	bs := w.boats()
	if len(bs) != 1 {
		t.Fatalf("%d boats, want one moored on the river", len(bs))
	}
	b := bs[0]
	if !w.boatCanFloat(b.Map, b.X, b.Y, b.Dir) {
		t.Fatal("the boat is moored half on land")
	}
	// walk up to it from the bank
	bx, by := int(b.X)/TS, int(b.Y)/TS
	found := false
	for r := 1; r <= 3 && !found; r++ {
		for _, d := range [][2]int{{0, -r}, {0, r}, {r, 0}, {-r, 0}} {
			if w.Over.Walkable(bx+d[0], by+d[1]) {
				x, y := tileCenter(bx+d[0], by+d[1])
				w.Teleport(p, w.Over, x, y)
				found = true
				break
			}
		}
	}
	p.FaceToward(b.X, b.Y)
	it := w.FindInteract(p)
	if it == nil || it.Act != b || it.Label != "Board the rowboat" {
		t.Fatalf("facing the boat from the bank should offer to board it: %+v", it)
	}
	g.doInteract(it)
	if p.InBoat != b || p.X != b.X || p.Y != b.Y {
		t.Fatal("boarding didn't put the player in the boat")
	}
	// row about: never onto land, the boat comes along
	moved := 0.0
	for _, dir := range [][2]float64{{-1, 0}, {0, 1}, {1, 0}, {0, -1}} {
		for i := 0; i < 120; i++ {
			ox, oy := p.X, p.Y
			if dir[0] != 0 {
				p.Dir = map[float64]int{-1: DirLeft, 1: DirRight}[dir[0]]
			} else {
				p.Dir = map[float64]int{-1: DirUp, 1: DirDown}[dir[1]]
			}
			w.movePlayer(p, dir[0]*1.5, dir[1]*1.5)
			moved += dist(ox, oy, p.X, p.Y)
			if !w.boatCanFloat(p.Map, p.X, p.Y, b.Dir) {
				t.Fatal("the boat ran aground on land")
			}
			if b.X != p.X || b.Y != p.Y || p.Swimming {
				t.Fatal("the boat didn't come along, or the rower got wet")
			}
		}
	}
	if moved < 40 {
		t.Fatalf("rowing barely moved the boat (%.0f)", moved)
	}
	// save and load aboard
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	if len(w.boats()) != 1 || p.InBoat == nil || p.InBoat != w.boats()[0] {
		t.Fatal("still aboard after loading, with one boat")
	}
	b = p.InBoat
	// head for a bank and step ashore
	ashore := false
	for _, dir := range []int{DirLeft, DirRight, DirUp, DirDown} {
		for i := 0; i < 400 && !ashore; i++ {
			p.Dir = dir
			fx, fy := dirVec(dir)
			if it := w.FindInteract(p); it != nil && it.Label == "Go ashore" {
				g.doInteract(it)
				ashore = true
				break
			}
			w.movePlayer(p, fx*1.5, fy*1.5)
		}
		if ashore {
			break
		}
	}
	if !ashore || p.InBoat != nil {
		t.Fatal("couldn't find a bank to step onto")
	}
	if !w.Over.Walkable(int(p.X)/TS, int(p.Y)/TS) || p.Map.At(int(p.X)/TS, int(p.Y)/TS).IsWater() {
		t.Fatal("stepped ashore into the water")
	}
	if !w.boatCanFloat(b.Map, b.X, b.Y, b.Dir) {
		t.Fatal("the boat should stay afloat where it was left")
	}
}
