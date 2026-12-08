package game

import "testing"

func framesDiffer(a, b *Img) bool {
	if a.W != b.W || a.H != b.H {
		return true
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return true
		}
	}
	return false
}

// LIFE §132: swimming, jumping, climbing, riding and cooking each have
// their own movement, and no one glides: anyone whose feet are moving is
// shown walking, frame by frame with the ground covered.
func TestMovementShowsAsItHappens(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	a := villager(w)
	s := a.Sheet
	for _, an := range []Anim{AnSwim, AnRide, AnClimb, AnCook} {
		moves := false
		for f := 1; f < animFrames[an]; f++ {
			moves = moves || framesDiffer(s.Frame(an, DirDown, 0, HNone), s.Frame(an, DirDown, f, HNone))
		}
		if animFrames[an] < 2 || !moves {
			t.Fatalf("anim %d doesn't move", an)
		}
	}
	if !framesDiffer(s.Frame(AnJump, DirDown, 0, HNone), s.Frame(AnJump, DirDown, 1, HNone)) {
		t.Fatal("the jump has no spring")
	}
	// in the water: swimming
	a.Sleeping, a.Seat = false, nil
	a.Swimming = true
	if an, _, ok := movementAnim(a, AnWalk); !ok || an != AnSwim {
		t.Fatal("swimming isn't shown")
	}
	a.Swimming = false
	// mid-leap: in the air
	a.hopDur, a.hopT = 1, 0.5
	if an, f, _ := movementAnim(a, AnIdle); an != AnJump || f != 1 {
		t.Fatal("a leap isn't shown")
	}
	a.hopDur, a.hopT = 0, 0
	// up a tree
	a.InTree = 1
	if an, _, _ := movementAnim(a, AnIdle); an != AnClimb {
		t.Fatal("up a tree isn't shown")
	}
	a.InTree = 0
	// talking while walking: the feet still walk, with the ground
	a.Anim, a.Moving = AnTalk, true
	an, f0, ok := movementAnim(a, a.Anim)
	if !ok || an != AnWalk {
		t.Fatal("someone glides across the floor")
	}
	a.stride += TS
	if _, f1, _ := movementAnim(a, a.Anim); f1 == f0 {
		t.Fatal("the walk doesn't follow the ground covered")
	}
	// still, they talk; seated, they stay seated
	a.Moving = false
	if _, _, ok := movementAnim(a, AnTalk); ok {
		t.Fatal("standing still, they walk")
	}
	// riding: the rider rises and falls with the horse
	p := w.Player
	for _, h := range w.Actors {
		if h.Horse != nil && !h.Removed {
			p.Riding = h
			h.Moving = true
			var frames []*Img
			for i := 0; i < 4; i++ {
				h.AnimT = float64(i) / 8
				frames = append(frames, g.actorFrame(p))
			}
			if !framesDiffer(frames[0], frames[1]) && !framesDiffer(frames[0], frames[3]) {
				t.Fatal("the rider sits like a statue on a moving horse")
			}
			p.Riding = nil
			break
		}
	}
	// at a station: the hammer at the anvil, the spoon at the stove
	if an, h := stationAnim(StAnvil); an != AnWork || h != HHammer {
		t.Fatal("the anvil's not hammered")
	}
	if an, _ := stationAnim(StStove); an != AnCook {
		t.Fatal("the pot's not stirred")
	}
}

// LIFE §133: whoever sits or lies down is where the seat is, facing the
// way it faces, and stays seated however they're drawn.
func TestSeatsAreOccupied(t *testing.T) {
	w := newTestWorld(t)
	a := villager(w)
	n := 0
	for _, m := range w.Maps {
		for _, o := range m.Objects {
			for i, s := range o.Spots {
				if s.Kind != SpSit && s.Kind != SpSleep || s.Res != nil {
					continue
				}
				x, y := o.SpotPos(i)
				w.Teleport(a, o.Map, x, y)
				w.SitOn(a, o, i)
				if dist(a.X, a.Y, x, y) > 0.5 || a.Dir != s.Dir || a.Map != m && a.Map != o.Map {
					t.Fatalf("on %s: at %.0f,%.0f not %.0f,%.0f", o.Label(), a.X, a.Y, x, y)
				}
				a.Moving = true
				if _, _, ok := movementAnim(a, AnSit); ok && !a.Sleeping {
					t.Fatal("seated, and drawn walking")
				}
				a.Moving = false
				w.StandUp(a)
				n++
			}
		}
	}
	if n < 20 {
		t.Fatalf("only %d seats in the valley", n)
	}
}

// LIFE §134: the field's wheat is a stand of stalks, not a dark block, and
// the smithy's charcoal heap isn't a hay bale.
func TestBetterPropArt(t *testing.T) {
	ripe := PaintCrop(0, 3)
	dark, lit := 0, 0
	for _, c := range ripe.Pix {
		if c>>24 == 0 {
			continue
		}
		r, g, b := c>>16&255, c>>8&255, c&255
		if r+g+b < 150 {
			dark++
		} else {
			lit++
		}
	}
	if dark > lit/4 {
		t.Fatalf("ripe wheat is mostly dark: %d dark, %d lit", dark, lit)
	}
	if !framesDiffer(paintCharcoalHeapN(), paintHayN()) {
		t.Fatal("the charcoal heap is a hay bale")
	}
	w := newTestWorld(t)
	for _, o := range w.Over.Objects {
		if o.Name == "Charcoal heap" && !framesDiffer(o.Art.Frames[0], paintCharcoalHeapN()) {
			return
		}
	}
	t.Fatal("the smithy has no charcoal heap")
}
