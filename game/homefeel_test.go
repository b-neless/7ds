package game

import (
	"strings"
	"testing"
)

// Home, known (BIRTH §95): minutes awake at home make it known; taken out
// of its place once it's known, being away is marked; back home, it's a
// comfort, and the first homecoming is kept.
func TestHomeIsKnown(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	home := w.homeOfParents(p)
	if home == nil {
		t.Skip("no home")
	}
	x, y := w.insidePoint(home)
	w.Teleport(p, home.Map, x, y)
	if w.BuildingAt(p.Map, p.X, p.Y) != home {
		t.Fatal("not at home")
	}
	d := w.devOf(p)
	for i := 0; i < 600; i++ {
		w.homeFeel(p)
	}
	if d.HomeFam < 0.3 {
		t.Fatalf("home isn't known after ten hours in it: %.2f", d.HomeFam)
	}
	var away *Map
	for _, m := range w.MapList {
		if m != home.Map && m != w.Over && !m.Indoor && w.livePlaceOf(m) == nil {
			away = m
			break
		}
	}
	if away == nil {
		t.Skip("nowhere away to go")
	}
	w.Teleport(p, away, float64(away.W/2*TS), float64(away.H/2*TS))
	w.homeFeel(p)
	if d.Away == 0 {
		t.Fatal("being away from home isn't marked")
	}
	c := w.ensureCare(p)
	c.Comfort = 40
	w.Teleport(p, home.Map, x, y)
	w.homeFeel(p)
	if d.Away != 0 || c.Comfort <= 40 {
		t.Fatal("coming home isn't a comfort")
	}
	kept := false
	for _, m := range d.Memories {
		kept = kept || strings.Contains(m.Text, "came home again")
	}
	if !kept {
		t.Fatal("the homecoming isn't kept")
	}
}
