package game

import (
	"strings"
	"testing"
)

// The valley has a few patches of sinking mud, only on soft banks where
// the river's cut in, each with a post; you sink faster for struggling
// and running, float up keeping still (not in mail), get stuck past the
// waist, and a villager comes to pull you out when you call; a rope round
// a post gets you out on your own; the villagers' paths go round them.
func TestSinkingMud(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	ms := m.mireSpots()
	if len(ms) == 0 {
		t.Skip("no soft banks in this world")
	}
	for _, p := range ms {
		for _, c := range p {
			wet := 0
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if m.At(c[0]+d[0], c[1]+d[1]) == TWater {
					wet++
				}
			}
			if wet == 0 || (m.At(c[0], c[1]) != TGrass && m.At(c[0], c[1]) != TSand) {
				t.Fatal("sinking mud away from the water's edge")
			}
		}
	}
	p := w.Player
	c := ms[0][0]
	x, y := tileCenter(c[0], c[1])
	w.Teleport(p, m, x, y)
	p.St = p.MaxSt
	for i := 0; i < 60; i++ {
		w.mireStep(p, 1.0/60, true, false)
	}
	walked := p.Sink
	p.Sink = 0
	for i := 0; i < 60; i++ {
		w.mireStep(p, 1.0/60, true, true)
	}
	if p.Sink <= walked || walked <= 0 {
		t.Fatalf("walking sank you %.2f, running %.2f", walked, p.Sink)
	}
	if p.mireSpeed() >= 1 {
		t.Fatal("the mud doesn't slow you")
	}
	// stuck, then keep still
	p.Sink = 0.9
	if p.mireSpeed() != 0 {
		t.Fatal("stuck to the waist and still walking")
	}
	if it := w.FindInteract(p); it == nil || !it.Mire {
		t.Fatal("no call for help offered")
	}
	for i := 0; i < 60*12; i++ {
		w.mireStep(p, 1.0/60, false, false)
	}
	if p.Sink >= 0.9 {
		t.Fatal("keeping still didn't help")
	}
	// in plate you don't float out
	p.P.Equip[SlotBody] = IPlateArmour
	p.Sink = 0.9
	for i := 0; i < 60*40; i++ {
		w.mireStep(p, 1.0/60, false, false)
	}
	if p.Sink < 0.6 {
		t.Fatalf("floated out in plate (%.2f)", p.Sink)
	}
	p.P.Equip[SlotBody] = INone
	// call for help: someone comes
	msg := w.CallForHelp(p)
	if !strings.Contains(msg, "coming") {
		t.Skipf("nobody near: %q", msg)
	}
	for i := 0; i < 60*120 && p.Sink > 0; i++ {
		w.Step(tick)
		if p.Sink > 0 {
			p.Sink = 0.9 // (stuck till they get here)
		}
	}
	if p.Sink > 0 || m.mireAt(p.TileXY()) {
		t.Fatal("nobody pulled you out")
	}
	// a rope round a post
	w.Teleport(p, m, x, y)
	p.Sink = 0.9
	p.Inv.Add(IRope, 1)
	if w.ropeAnchor(p) != nil {
		if msg := w.HaulOut(p); !strings.Contains(msg, "rope") || p.Sink != 0 {
			t.Fatalf("rope: %q", msg)
		}
	}
	// villagers' paths go round
	var nan *Actor
	for _, a := range w.Actors {
		if a.NPC != nil {
			nan = a
			break
		}
	}
	for _, pt := range ms {
		for _, cc := range pt {
			for _, d := range [][2]int{{-3, 0}, {0, -3}} {
				sx, sy := cc[0]+d[0], cc[1]+d[1]
				gx, gy := cc[0]-d[0], cc[1]-d[1]
				if !m.Walkable(sx, sy) || !m.Walkable(gx, gy) || m.mireAt(gx, gy) {
					continue
				}
				for _, q := range w.FindPath(nan, m, sx, sy, gx, gy, nil) {
					if m.mireAt(q.X, q.Y) {
						t.Fatal("a villager's path through the mud")
					}
				}
			}
		}
	}
}
