package game

import (
	"strings"
	"testing"
)

// The shallows freeze a few days into winter (the deep channel doesn't),
// boats are frozen in, children slide; spring thaws it all.
func TestWinterIce(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	m := w.Over
	count := func(k Tile) int {
		n := 0
		for _, t := range m.T {
			if t == k {
				n++
			}
		}
		return n
	}
	water, deep := count(TWater), count(TDeep)
	// first day of winter: not yet
	w.Clock = float64(3*DaysPerSeason-w.DayOffset)*1440 + 8*60
	w.applySeason(true)
	w.applyIce()
	if w.Season() != 3 || count(TIce) != 0 {
		t.Fatalf("ice on day %d of winter", w.SeasonDay())
	}
	for w.SeasonDay() < iceFromDay {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 - 1
	runMinutes(w, 2) // midnight passes: a new day
	if count(TIce) != water || count(TWater) != 0 || count(TDeep) != deep || !w.iceOn() {
		t.Fatalf("ice %d of %d shallows; deep %d of %d", count(TIce), water, count(TDeep), deep)
	}
	// boats frozen in
	for _, b := range w.Actors {
		if b.Boat != nil && w.frozenIn(b) {
			if msg := w.Board(w.Player, b); !strings.Contains(msg, "frozen") {
				t.Fatalf("boarded a frozen boat: %q", msg)
			}
			break
		}
	}
	// a child goes sliding
	var kid *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && isChild(a) {
			kid = a
			break
		}
	}
	if kid != nil {
		act := w.planIcePlay(kid)
		if act == nil || act.Label != "sliding on the ice" {
			t.Fatal("no sliding with the river frozen")
		}
	}
	// a loaded winter freezes again
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	m = w.Over
	if count(TIce) != water {
		t.Fatal("the ice didn't come back with the save")
	}
	// spring
	for w.Season() == 3 {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 - 1
	runMinutes(w, 2) // the first night of spring
	if count(TIce) != 0 || count(TWater) != water {
		t.Fatalf("spring: ice %d, water %d of %d", count(TIce), count(TWater), water)
	}
}

// Ice a spell left on the river doesn't outlast a save out of season.
func TestSpellIceThawsAfterLoad(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	m := w.Over
	if len(w.deeps) == 0 {
		t.Skip("no deep water")
	}
	i := w.deeps[len(w.deeps)/2]
	tx, ty := int(i)%m.W, int(i)/m.W
	w.Freeze(m, tx, ty)
	if m.At(tx, ty) != TIce {
		t.Fatal("the spell didn't freeze it")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if g.W.Over.At(tx, ty) != TDeep {
		t.Fatal("spell ice saved for good")
	}
}
