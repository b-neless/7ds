package game

import (
	"math"
	"testing"
)

// meshSpan: the extent of a fence mesh along x and z.
func meshSpan(ms *mesh3) (x0, x1, z0, z1 float64) {
	x0, z0 = math.Inf(1), math.Inf(1)
	x1, z1 = math.Inf(-1), math.Inf(-1)
	for _, t := range ms.tris {
		for _, v := range [3]float64{t.a.X, t.b.X, t.c.X} {
			x0, x1 = math.Min(x0, v), math.Max(x1, v)
		}
		for _, v := range [3]float64{t.a.Z, t.b.Z, t.c.Z} {
			z0, z1 = math.Min(z0, v), math.Max(z1, v)
		}
	}
	return
}

// openPatch: a clear w×h stretch of grass, tufts and flowers cleared.
func openPatch(t *testing.T, w *World, pw, ph int) (int, int) {
	t.Helper()
	m := w.Over
	for y := 30; y < m.H-ph-2; y++ {
		for x := 20; x < m.W-pw-2; x++ {
			ok := true
			for yy := y; yy < y+ph && ok; yy++ {
				for xx := x; xx < x+pw && ok; xx++ {
					o := w.objAtTile(m, xx, yy)
					ok = m.At(xx, yy) == TGrass && m.Walkable(xx, yy) && m.BldAt(xx, yy) < 0 && (o == nil || o.Kind == OFlowers || o.Kind == OGrass)
				}
			}
			// and no fence or gate on its edge to join up with
			for yy := y - 1; yy <= y+ph && ok; yy++ {
				for xx := x - 1; xx <= x+pw && ok; xx++ {
					if o := w.objAtTile(m, xx, yy); o != nil && (o.Kind == OFence || o.Kind == OGate) {
						ok = false
					}
				}
			}
			if ok {
				for _, o := range append([]*Object(nil), m.Objects...) {
					if (o.Kind == OFlowers || o.Kind == OGrass) && o.TX >= x && o.TX < x+pw && o.TY >= y && o.TY < y+ph {
						w.RemoveObject(o)
					}
				}
				return x, y
			}
		}
	}
	t.Skip("no open patch")
	return 0, 0
}

// Fences are one connected structure: each tile knows which sides meet
// another fence or a gate, its rails run right to the shared edge so
// neighbours meet without a gap, corners, T-junctions and crossings join,
// a lone panel still stands as a whole length, a gate lies in the line of
// its fence and swings a quarter turn when opened, and the geometry is
// rebuilt when a neighbour is added.
func TestConnectedFences(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	x, y := openPatch(t, w, 8, 8)
	s := &scene3{}
	g := &Game{W: w}
	a := w.makePenPiece(m, IRailFence, x+1, y+1)
	lone := g.fenceMesh(s, m, fenceIndex(m), a)
	lx0, lx1, _, _ := meshSpan(lone)
	if lx1-lx0 < TS-1 {
		t.Fatalf("a lone panel is only %.0f wide", lx1-lx0)
	}
	b := w.makePenPiece(m, IRailFence, x+2, y+1)
	c := w.makePenPiece(m, IRailFence, x+2, y+2) // a corner at b
	d := w.makePenPiece(m, IRailFence, x+3, y+1) // a T at b
	e := w.makePenPiece(m, IRailFence, x+2, y)   // and now a crossing
	idx := fenceIndex(m)
	if fenceLinks(m, idx, b) != lkN|lkE|lkS|lkW || fenceLinks(m, idx, a) != lkE || fenceLinks(m, idx, c) != lkN || fenceLinks(m, idx, d) != lkW || fenceLinks(m, idx, e) != lkS {
		t.Fatal("links wrong")
	}
	am := g.fenceMesh(s, m, idx, a)
	if am == lone {
		t.Fatal("the cached lone panel wasn't rebuilt when a neighbour came")
	}
	edge := float64((x + 2) * TS)
	_, ax1, _, _ := meshSpan(am)
	bx0, _, bz0, bz1 := meshSpan(g.fenceMesh(s, m, idx, b))
	if math.Abs(ax1-edge) > 0.01 || math.Abs(bx0-edge) > 0.01 {
		t.Fatalf("a gap between neighbours: %.2f and %.2f against the edge %.2f", ax1, bx0, edge)
	}
	if bz0 > float64(y*TS+TS)+0.01 || bz1 < float64((y+2)*TS)-0.01 {
		t.Fatal("the crossing doesn't reach north and south")
	}
	// every kind joins the same way
	for _, id := range []ItemID{IHurdle, IPalisade, IPlankFence, IPicketFence, IStoneWall, IIronRailing} {
		o1 := w.makePenPiece(m, id, x+5, y+5)
		o2 := w.makePenPiece(m, id, x+6, y+5)
		idx := fenceIndex(m)
		_, r1, _, _ := meshSpan(g.fenceMesh(s, m, idx, o1))
		l2, _, _, _ := meshSpan(g.fenceMesh(s, m, idx, o2))
		if r1 < float64((x+6)*TS)-4 || l2 > float64((x+6)*TS)+4 {
			t.Fatalf("%s: a gap at the join (%.1f, %.1f)", Items[id].Name, r1, l2)
		}
		w.RemoveObject(o1)
		w.RemoveObject(o2)
	}
	// a gate in a north-south fence runs north-south, and swings
	n1 := w.makePenPiece(m, IRailFence, x+6, y+1)
	gate := w.makePenPiece(m, IGateKit, x+6, y+2)
	n2 := w.makePenPiece(m, IRailFence, x+6, y+3)
	_, _ = n1, n2
	idx = fenceIndex(m)
	links := fenceLinks(m, idx, gate)
	if !gateRunsNS(links) {
		t.Fatal("the gate isn't in the line of its fence")
	}
	sx0, sx1, sz0, sz1 := meshSpan(g.fenceMesh(s, m, idx, gate))
	if sz1-sz0 < TS-1 || sx1-sx0 > 10 {
		t.Fatalf("a shut north-south gate spans %.0f by %.0f", sx1-sx0, sz1-sz0)
	}
	w.ToggleGate(w.Player, gate)
	ox0, ox1, _, _ := meshSpan(g.fenceMesh(s, m, idx, gate))
	if ox1-ox0 < TS/2 {
		t.Fatal("the open gate didn't swing")
	}
}

// Each kind keeps animals in by its own nature: rails and railings let a
// rabbit through, wattle and paling let it dig under, stone holds it; a
// deer clears paling far more readily than palisade; a boar breaks wattle
// but not stone; stone never rots, wood does; a stone wall is mended with
// stone.
func TestFenceKinds(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	x, y := openPatch(t, w, 5, 5)
	ring := func(id ItemID) ([]*Object, penWeak) {
		var made []*Object
		for yy := y; yy < y+4; yy++ {
			for xx := x; xx < x+4; xx++ {
				if xx == x || yy == y || xx == x+3 || yy == y+3 {
					made = append(made, w.makePenPiece(m, id, xx, yy))
				}
			}
		}
		tiles := w.enclosure(m, x+1, y+1)
		if tiles == nil {
			t.Fatalf("%s didn't close a pen", Items[id].Name)
		}
		_, weak := w.penFences(m, tiles)
		return made, weak
	}
	clear := func(os []*Object) {
		for _, o := range os {
			w.RemoveObject(o)
		}
	}
	os, wk := ring(IStoneWall)
	if wk.dig || wk.gaps || wk.boar || wk.jump > 0.2 {
		t.Fatalf("a stone wall lets things through: %+v", wk)
	}
	hp := os[0].HP
	for i := 0; i < 50; i++ {
		w.fencesDay()
	}
	if os[0].HP != hp {
		t.Fatal("a stone wall rotted")
	}
	os[0].HP = 10
	p := w.Player
	p.Inv.Take(IStone, p.Inv.Count(IStone))
	p.Inv.Add(IWood, 3)
	if w.MendFence(p, os[0]); os[0].HP == os[0].MaxHP {
		t.Fatal("a stone wall mended with wood")
	}
	p.Inv.Add(IStone, 1)
	if w.MendFence(p, os[0]); os[0].HP != os[0].MaxHP {
		t.Fatal("a stone wall not mended with stone")
	}
	clear(os)
	os, wk = ring(IRailFence)
	if !wk.gaps || wk.jump < 0.2 {
		t.Fatalf("a rail fence holds rabbits and deer: %+v", wk)
	}
	hp = os[0].HP
	w.fencesDay()
	if os[0].HP >= hp {
		t.Fatal("wood doesn't rot")
	}
	clear(os)
	_, pick := ring(IPicketFence)
	if !pick.dig || !pick.boar || pick.jump < 0.4 {
		t.Fatalf("garden paling: %+v", pick)
	}
	words := pick.words()
	if len(words) == 0 {
		t.Fatal("the pen report doesn't say what's wrong with paling")
	}
}
