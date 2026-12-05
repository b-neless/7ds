package game

import (
	"strings"
	"testing"
)

// buildPen fences in a w×h patch of open grass in a part of the valley
// with rabbits, with a gate on its south side. Returns a tile inside and
// the gate.
func buildPen(t *testing.T, w *World, kit ItemID, pw, ph int) (int, int, *Object) {
	t.Helper()
	m := w.Over
	ec := w.eco()
	for y := 4; y < m.H-ph-4; y++ {
		for x := 4; x < m.W-pw-4; x++ {
			ri := w.ecoRegionAt(m, float64(x*TS), float64(y*TS))
			if ri < 0 || ec.Living(spIdx("rabbit"), true) == 0 {
				continue
			}
			ok := true
			for yy := y - 1; yy <= y+ph && ok; yy++ {
				for xx := x - 1; xx <= x+pw && ok; xx++ {
					ok = m.At(xx, yy) == TGrass && m.Walkable(xx, yy) && m.BldAt(xx, yy) < 0 && w.objAtTile(m, xx, yy) == nil && !w.objAt(m, xx, yy)
				}
			}
			if !ok {
				continue
			}
			var gate *Object
			for yy := y - 1; yy <= y+ph; yy++ {
				for xx := x - 1; xx <= x+pw; xx++ {
					if xx > x-1 && xx < x+pw && yy > y-1 && yy < y+ph {
						continue
					}
					if yy == y+ph && xx == x {
						gate = w.makePenPiece(m, IGateKit, xx, yy)
						continue
					}
					w.makePenPiece(m, kit, xx, yy)
				}
			}
			return x, y, gate
		}
	}
	t.Skip("no room for a pen")
	return 0, 0, nil
}

// Trap a rabbit alive, carry it, let it into a pen: it's the same animal,
// out of the wild count and into keeping. Unwatered it dies; fed and
// watered with a hutch it settles. Leave the gate open and it walks out,
// wild again. A pair in a good pen breeds, and the young have them for
// parents. A kind with none left in the wild but some in pens isn't
// extinct. Pens, gates and kept animals come through a save.
func TestKeepingWildAnimals(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	ec := w.eco()
	atSeason(w, 0)
	px, py, gate := buildPen(t, w, IPalisade, 5, 4)
	m := w.Over
	if tiles := w.enclosure(m, px, py); len(tiles) != 20 {
		t.Fatalf("the pen has %d tiles", len(tiles))
	}
	w.ToggleGate(p, gate)
	if w.enclosure(m, px, py) != nil {
		t.Fatal("an open gate still closes the pen")
	}
	w.ToggleGate(p, gate)
	// trap a rabbit out of the wild
	rabbit := spIdx("rabbit")
	tx, ty := px+8, py
	for ; tx < m.W-2; tx++ {
		if m.At(tx, ty) == TGrass && m.Walkable(tx, ty) && w.objAtTile(m, tx, ty) == nil && m.BldAt(tx, ty) < 0 {
			break
		}
	}
	x, y := tileCenter(tx-1, ty)
	w.Teleport(p, m, x, y)
	p.Dir = DirRight
	p.Inv.Add(ILiveTrap, 1)
	if msg := w.SetLiveTrap(p); !strings.Contains(msg, "bait") {
		t.Fatalf("setting the trap: %q", msg)
	}
	var trap *Object
	for _, o := range m.Objects {
		if o.Kind == OLiveTrap {
			trap = o
		}
	}
	wild0 := ec.Living(rabbit, false)
	for i := 0; i < 80 && trap.Stage == 0; i++ {
		w.liveTrapsDay()
	}
	if trap.Stage == 0 {
		t.Skip("no rabbit walked in")
	}
	id := int32(trap.Stage)
	an := ec.Animal(id)
	if an == nil || Species[an.Sp].Key != "rabbit" && Species[an.Sp].Key != "hedgehog" || ec.Living(int(an.Sp), false) != wild0-1 && Species[an.Sp].Key == "rabbit" {
		t.Fatalf("the catch: %+v, wild rabbits %d→%d", an, wild0, ec.Living(rabbit, false))
	}
	for _, a := range ec.Animals {
		if a.ID == id {
			t.Fatal("the trapped animal is still counted in the wild")
		}
	}
	if msg := w.TakeUpTrap(p, trap); !strings.Contains(msg, "in it") || p.P.Cage == nil || p.Inv.Count(IFullTrap) != 1 {
		t.Fatalf("taking it up: %q", msg)
	}
	// let it into the pen, facing in over the gate's neighbour
	gx, gy := tileCenter(px+1, py+5)
	w.Teleport(p, m, gx, gy)
	p.Dir = DirUp // outside, facing the fence: let it out over it
	if msg := w.LetOut(p); !strings.Contains(msg, "keep") {
		t.Fatalf("letting it into the pen: %q", msg)
	}
	c := w.captiveOf(id)
	if c == nil || c.actor == nil || c.actor.Wild.Kept != id || c.actor.Wild.Rec != 0 {
		t.Fatal("no kept animal in the pen")
	}
	// no water, no food: it dies
	for d := 0; d < 6 && w.captiveOf(id) != nil; d++ {
		w.capturesDay()
	}
	if w.captiveOf(id) != nil || ec.Animal(id) == nil || ec.Animal(id).alive() {
		t.Fatal("a rabbit lived a week in a pen with no water")
	}
	// a pair, with a hutch, water and food, in the breeding season
	var doe, buck *Animal
	for _, a := range ec.Animals {
		if a.alive() && int(a.Sp) == rabbit && a.ageYears(ec.Day) > 1 && a.Due == 0 {
			if a.Sex == 0 && doe == nil {
				doe = a
			} else if a.Sex == 1 && buck == nil {
				buck = a
			}
		}
	}
	if doe == nil || buck == nil {
		t.Skip("no pair of rabbits")
	}
	trough := w.makePenPiece(m, ITrough, px+2, py+1)
	w.makePenPiece(m, IHutch, px+3, py+2)
	trough.Stage = 99
	trough.Items[ICarrot] = 200
	for _, a := range []*Animal{doe, buck} {
		w.retireActorOf(a.ID)
		ec.Capture(a.ID)
		a.Fed = 0.9
		cp := &Captive{Rec: a.ID, PenX: px, PenY: py, Since: w.Day(), Owner: p.ID}
		w.Captives = append(w.Captives, cp)
		w.showCaptive(cp)
	}
	var young []*Animal
	for d := 0; d < 3*DaysPerYear && len(young) == 0; d++ {
		ec.Day++
		w.capturesDay()
		trough.Stage = 99
		for _, a := range ec.Kept {
			if a.Mother == doe.ID && a.Father == buck.ID {
				young = append(young, a)
			}
		}
	}
	if len(young) == 0 {
		t.Fatalf("a settled pair never bred (doe stress %.2f fed %.2f)", w.captiveOf(doe.ID).Stress, doe.Fed)
	}
	if w.captiveOf(young[0].ID) == nil {
		t.Fatal("the young aren't kept with their mother")
	}
	if cp := w.captiveOf(doe.ID); cp == nil || cp.Stress > 0.4 {
		t.Fatal("the doe never settled")
	}
	// through a save
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	ec = w.Eco
	m = w.Over
	if cp := w.captiveOf(doe.ID); cp == nil || cp.actor == nil || ec.Animal(doe.ID) == nil || w.enclosure(m, px, py) == nil {
		t.Fatal("the pen and its rabbits didn't come through a save")
	}
	// the gate left open: they walk out, wild again
	var g2 *Object
	for _, o := range m.Objects {
		if o.Kind == OGate && o.TX == gate.TX && o.TY == gate.TY {
			g2 = o
		}
	}
	w.ToggleGate(w.Player, g2)
	w.capturesDay()
	if w.captiveOf(doe.ID) != nil {
		t.Fatal("the doe stayed in a pen with the gate open")
	}
	found := false
	for _, a := range ec.Animals {
		found = found || a.ID == doe.ID && a.alive()
	}
	if !found {
		t.Fatal("the escaped doe isn't back in the wild")
	}
	// gone from the wild but alive in keeping: not extinct
	hh := spIdx("hedgehog")
	for _, a := range append([]*Animal(nil), ec.Animals...) {
		if a.alive() && int(a.Sp) == hh {
			ec.Capture(a.ID)
		}
	}
	if ec.keptCount(hh) == 0 {
		t.Skip("no hedgehogs")
	}
	ec.Step()
	if _, ext := ec.Extinct["hedgehog"]; ext {
		t.Fatal("hedgehogs alive in captivity were called extinct")
	}
	if _, gone := ec.Gone["wild:hedgehog"]; !gone {
		t.Fatal("their loss from the wild wasn't noted")
	}
}
