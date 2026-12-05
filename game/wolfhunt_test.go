package game

import (
	"strings"
	"testing"
)

// A hungry wolf creeps up on a rabbit, sprints when it bolts, kills it
// and eats; the pack comes to the kill; there's nothing much left.
func TestWolvesHunt(t *testing.T) {
	w := newTestWorld(t)
	tx, ty := w.openMeadow(0, 0, 12, 5)
	if tx < 0 {
		t.Skip("no open meadow")
	}
	p := w.Player
	// keep the player on the map but well away
	px, py := tileCenter(tx+7, ty+30)
	w.Teleport(p, w.Over, px, py)
	w.Admin.Cheats[CheatInvisible] = true
	for _, a := range w.Actors {
		if a.Mon != nil || a.Wild != nil {
			a.Removed = true
		}
	}
	x, y := tileCenter(tx+1, ty+2)
	wolf := w.SpawnWolf(w.Over, x, y, false, false, false)
	mate := w.SpawnWolf(w.Over, x-20, y+10, false, false, false)
	wolf.Mon.hungerT = 0
	mate.Mon.hungerT = 500
	rx, ry := tileCenter(tx+8, ty+2)
	rabbit := w.SpawnWild(w.Over, rx, ry, WildRabbit)
	stalked, bolted := false, false
	for i := 0; i < 90*60 && !rabbit.Removed; i++ {
		w.Step(tick)
		if wolf.Mon.Prey == rabbit {
			stalked = true
		}
		if rabbit.Wild.fleeT > 0 && rabbit.Wild.from == wolf {
			bolted = true
		}
	}
	if !stalked {
		t.Fatal("the wolf never went after the rabbit")
	}
	if !bolted {
		t.Fatal("the rabbit never ran from the wolf")
	}
	if !rabbit.Removed {
		t.Fatal("the wolf never caught the rabbit")
	}
	var carcass *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCarcass {
			carcass = o
		}
	}
	if carcass == nil {
		t.Fatal("no carcass where it fell")
	}
	if wolf.Mon.feedT <= 0 || mate.Mon.kill != carcass {
		t.Fatal("the pack isn't eating")
	}
	if msg := w.PickCarcass(p, carcass); !strings.Contains(msg, "wolves") {
		t.Fatalf("picked a carcass the wolves were eating: %q", msg)
	}
	// the wolves move on; the rabbit is picked clean
	for i := 0; i < 80*60; i++ {
		w.Step(tick)
	}
	if msg := w.PickCarcass(p, carcass); !strings.Contains(msg, "clean") {
		t.Fatalf("a rabbit carcass: %q", msg)
	}
	// and a day later it's gone
	if carcass.Life < 20*60 {
		t.Fatalf("the carcass would only last %.0f minutes", carcass.Life)
	}
	carcass.Life = 2
	runMinutes(w, 4)
	for _, o := range w.Over.Objects {
		if o == carcass {
			t.Fatal("the carcass never went")
		}
	}
}

// A deer carcass still has a haunch and the hide on it.
func TestDeerCarcass(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	o := w.placeCarcass(w.Over, 100, 100, WildDeer)
	n, h := p.Inv.Count(IVenison), p.Inv.Count(IDeerHide)
	w.PickCarcass(p, o)
	if p.Inv.Count(IVenison) != n+1 || p.Inv.Count(IDeerHide) != h+1 {
		t.Fatal("nothing taken from the deer")
	}
	if msg := w.PickCarcass(p, o); !strings.Contains(msg, "clean") {
		t.Fatal("picked the same carcass twice")
	}
}

// Deer run from a wolf on their trail, and tire if it keeps on.
func TestDeerRunFromWolves(t *testing.T) {
	w := newTestWorld(t)
	tx, ty := w.openMeadow(0, 0, 12, 5)
	if tx < 0 {
		t.Skip("no open meadow")
	}
	for _, a := range w.Actors {
		if a.Mon != nil || a.Wild != nil {
			a.Removed = true
		}
	}
	x, y := tileCenter(tx+6, ty+2)
	deer := w.SpawnWild(w.Over, x, y, WildDeer)
	wolf := w.SpawnWolf(w.Over, x-100, y, false, false, false)
	if w.threatTo(deer, wildSpeciesList[WildDeer].Flee) != wolf {
		t.Fatal("a wolf two lengths off and the deer doesn't care")
	}
	wl := deer.Wild
	run := wildSpeciesList[WildDeer].Run
	if wildSpeed(wl, run) != run {
		t.Fatal("a fresh deer runs slow")
	}
	wl.runT = 8
	if wildSpeed(wl, run) >= run*0.8 {
		t.Fatal("a deer never tires")
	}
}

// Wolves don't go for butterflies.
func TestWolvesIgnoreInsects(t *testing.T) {
	w := newTestWorld(t)
	for _, a := range w.Actors {
		if a.Mon != nil || a.Wild != nil || a.Pet != nil {
			a.Removed = true
		}
	}
	w.Admin.Cheats[CheatInvisible] = true
	x, y := tileCenter(40, 40)
	wolf := w.SpawnWolf(w.Over, x, y, false, false, false)
	w.SpawnBug(w.Over, x+30, y, BugCabbageWhite)
	for i := 0; i < 30; i++ {
		w.updateMonster(wolf, tick)
	}
	if wolf.Mon.Target != nil {
		t.Fatalf("the wolf went for %s", wolf.Mon.Target.Name)
	}
}
