package game

import (
	"strings"
	"testing"
)

func TestLockpicking(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var house *Building
	for _, b := range w.Buildings {
		if b.Kind == BHouse && len(b.Residents) > 0 && b.Map == w.Over && len(b.Doors) > 0 {
			house = b
			break
		}
	}
	if house == nil {
		t.Fatal("no house to try")
	}
	w.Clock = 23 * 60
	for _, r := range house.Residents {
		r.Sleeping = true
	}
	house.Locked = true
	dx, dy := house.DoorTile(0)
	x, y := tileCenter(dx, dy+1)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirUp
	if w.canEnter(p, w.Over, dx, dy) {
		t.Fatal("walked through a locked door")
	}
	it := w.FindInteract(p)
	if it == nil || it.Door != house || !strings.Contains(it.Label, "locked") {
		t.Fatalf("no locked door ahead: %+v", it)
	}
	// craft some picks at the anvil
	var rec Recipe
	for _, r := range Recipes {
		if r.Out == ILockpick {
			rec = r
		}
	}
	if rec.N != 4 || rec.In[IIronIngot] != 1 {
		t.Fatal("no lockpick recipe")
	}
	p.Inv.Add(ILockpick, 4)
	if it = w.FindInteract(p); !strings.HasPrefix(it.Label, "Pick the lock (4)") {
		t.Fatalf("label %q", it.Label)
	}
	// set every pin cleanly
	m := &LockMenu{Bld: house}
	m.Update(g)
	for i := 0; i < m.pins; i++ {
		m.pos = m.spot
		m.strike(g)
	}
	if !m.done || !w.pickedOpen(p, house) || !w.canEnter(p, w.Over, dx, dy) {
		t.Fatalf("the lock didn't open (%q)", m.result)
	}
	if p.P.Skill("lockpicking") <= 0 {
		t.Fatal("no practice gained")
	}
	// by morning it's locked to you again
	w.Clock += 9 * 60
	if w.pickedOpen(p, house) {
		t.Fatal("a picked door stays open forever")
	}

	// fumbling snaps picks...
	w.Clock = 23 * 60
	p.Inv.Add(ILockpick, 20)
	picks := p.Inv.Count(ILockpick)
	fumble := func() {
		m := &LockMenu{Bld: house}
		m.Update(g)
		for i := 0; i < 30 && !m.done; i++ {
			m.pos = m.spot + 0.5
			if m.pos > 1 {
				m.pos = m.spot - 0.5
			}
			m.strike(g)
		}
	}
	for _, r := range house.Residents {
		r.Sleeping = false // nobody to wake, for now
	}
	fumble()
	if p.Inv.Count(ILockpick) >= picks {
		t.Fatal("thirty fumbles and no pick broke")
	}
	// ...and the noise wakes sleepers, who tell the Wardens
	for _, r := range house.Residents {
		r.Sleeping = true
	}
	off := w.Crime.Offences
	fumble()
	woke := false
	for _, r := range house.Residents {
		woke = woke || !r.Sleeping
	}
	if !woke || w.Crime.Offences <= off {
		t.Fatal("all that noise woke nobody")
	}
}
