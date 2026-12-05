package game

import (
	"testing"

	e "github.com/b-neless/7ds/engine"
)

func benchNear(w *World) *Object {
	for _, o := range w.Over.Objects {
		if o.Kind == OBench {
			return o
		}
	}
	return nil
}

// Sit on a bench, interact again and wait: the world runs on, you stay
// put, and you get up again in the evening.
func TestWaitOnABench(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	b := benchNear(w)
	w.Clock = float64(w.Day()-1)*1440 + 9*60
	w.Teleport(p, b.Map, b.X, b.Y+20)
	w.UseObject(p, b)
	if p.Seat != b {
		t.Fatal("didn't sit down")
	}
	if w.objectAction(p, b) != "Wait a while" || w.UseObject(p, b) != "wait" {
		t.Fatal("no waiting while seated")
	}
	m := &WaitMenu{Seat: b}
	g.UI.open(m)
	m.Update(g)
	var evening = -1
	for i, o := range m.opts {
		if o.label == "Wait until evening" {
			evening = i
		}
	}
	if evening < 0 {
		t.Fatalf("no 'until evening' at nine in the morning: %+v", m.opts)
	}
	m.l.sel = evening
	g.In = &e.Input{}
	g.In.SetAction(e.AConfirm, true)
	hunger := p.P.Needs.Hunger
	if !m.Update(g) || g.skipTo == 0 {
		t.Fatal("waiting didn't start")
	}
	g.In = &e.Input{}
	for i := 0; i < 20000 && g.skipTo > 0; i++ {
		g.Update()
	}
	if h := w.Hour(); h < 17.9 || h > 18.5 {
		t.Fatalf("waited until %.2f", h)
	}
	if p.Seat != b {
		t.Fatal("got up during the wait")
	}
	if p.P.Needs.Hunger >= hunger {
		t.Fatal("nine hours sitting and no hungrier")
	}
}

// Not with a wolf at your elbow.
func TestNoWaitingInDanger(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	b := benchNear(w)
	w.Teleport(p, b.Map, b.X, b.Y+20)
	w.UseObject(p, b)
	w.SpawnWolf(w.Over, p.X+3*TS, p.Y, false, false, false)
	if w.waitDanger(p) == "" {
		t.Fatal("happy to sit with a wolf beside you")
	}
	m := &WaitMenu{Seat: b}
	g.UI.open(m)
	m.Update(g)
	m.l.sel = 0
	g.In = &e.Input{}
	g.In.SetAction(e.AConfirm, true)
	m.Update(g)
	if g.skipTo != 0 {
		t.Fatal("waited anyway")
	}
}
