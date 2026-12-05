package game

import (
	"strings"
	"testing"
)

// SIN's ecology tools work on the real records.
func TestSinEcology(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	out, err := g.SinExec("eco census")
	if err != nil || !strings.Contains(out, "Roe deer") {
		t.Fatalf("census: %q %v", out, err)
	}
	if out, err = g.SinExec("eco species deer"); err != nil || !strings.Contains(out, "alive") {
		t.Fatalf("species: %q %v", out, err)
	}
	// inspect and ancestry of a born animal
	var kid *Animal
	for _, a := range w.Eco.Animals {
		if a.alive() && a.Mother != 0 && w.Eco.Animal(a.Mother) != nil {
			kid = a
			break
		}
	}
	if kid == nil {
		t.Fatal("no animal with a known mother")
	}
	id := itoa(int(kid.ID))
	if out, err = g.SinExec("eco inspect " + id); err != nil || !strings.Contains(out, "Traits") {
		t.Fatalf("inspect: %q %v", out, err)
	}
	if out, err = g.SinExec("eco ancestry " + id); err != nil || !strings.Contains(out, "Mother #") {
		t.Fatalf("ancestry: %q %v", out, err)
	}
	// cull everywhere: extinct, and it stays so
	if _, err = g.SinExec("eco cull boar all"); err != nil {
		t.Fatal(err)
	}
	if out, err = g.SinExec("eco accelerate 2"); err != nil {
		t.Fatal(err)
	}
	if n := w.Eco.Living(spIdx("boar"), false); n != 0 {
		t.Fatalf("%d boar after culling them all and two years", n)
	}
	if w.Eco.BeastStatus(spIdx("boar")) != "Extinct" {
		t.Fatal("culled boar not extinct")
	}
	// the world's calendar didn't move, and the ecology is still in step
	day := w.Eco.Day
	w.ecoDay()
	if w.Eco.Day != day {
		t.Fatalf("the ecology ran on by itself after accelerating: %d -> %d", day, w.Eco.Day)
	}
	// introducing is explicit and logged
	w.Teleport(w.Player, w.Over, 20*TS, 20*TS)
	if _, err = g.SinExec("eco introduce boar 4"); err != nil {
		t.Fatal(err)
	}
	if n := w.Eco.Living(spIdx("boar"), false); n != 4 {
		t.Fatalf("%d boar after bringing in 4", n)
	}
	if l := w.Eco.Log[len(w.Eco.Log)-1]; !strings.Contains(l, "brought into") {
		t.Fatalf("introduction not logged: %q", l)
	}
	// a spawned wolf is a real one
	if _, err = g.SinExec("spawn wolf"); err != nil {
		t.Fatal(err)
	}
	for _, a := range w.Actors {
		if a.Kind == KWolf && !a.Removed && a.Mon != nil && !a.Mon.Corrupt && a.Mon.Rec == 0 && w.ecoRegionAt(a.Map, a.X, a.Y) >= 0 {
			t.Fatal("a spawned wolf with no record")
		}
	}
}
