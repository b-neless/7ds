package game

import (
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// A villager with a great many things to talk about: the choices scroll
// and stay on screen.
func TestWheelScrolls(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	marta := w.ByName["Marta Hollis"]
	marta.Sleeping = false
	w.Teleport(w.Player, marta.Map, marta.X+20, marta.Y)
	m := &Wheel{NPC: marta}
	m.Update(g)
	for i := 0; i < 20; i++ {
		m.opts = append(m.opts, wheelOpt{"Extra", nil})
	}
	_, y, _, h := m.frame()
	if y < 0 || y+h > ScreenH {
		t.Fatalf("the choices run off the screen: %d..%d", y, y+h)
	}
	for i := 0; i < len(m.opts)-1; i++ {
		g.In = &e.Input{}
		g.In.SetAction(e.ADown, true)
		m.Update(g)
		_, ry, _, rh := m.rowRect(m.sel)
		if ry < y || ry+rh > y+h {
			t.Fatalf("choice %d scrolled out of view", m.sel)
		}
	}
}
