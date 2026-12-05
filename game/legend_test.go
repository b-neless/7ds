package game

import (
	"strings"
	"testing"
)

func TestTheOldKing(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var boat *Actor
	for _, a := range w.Actors {
		if a.Boat != nil {
			boat = a
		}
	}
	if boat == nil {
		t.Fatal("no boat")
	}
	dx, dy := -1, -1
	for y := 0; y < w.Over.H && dx < 0; y++ {
		for x := 0; x < w.Over.W; x++ {
			if w.Over.At(x, y) == TDeep {
				dx, dy = x, y
				break
			}
		}
	}
	if dx < 0 {
		t.Fatal("no deep water")
	}
	x, y := tileCenter(dx, dy)
	p.Map, p.X, p.Y = w.Over, x, y
	p.InBoat = boat
	// not in spring, not at noon
	for w.Season() != 0 {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 6*60
	for i := 0; i < 300; i++ {
		if w.legendBites(p) {
			t.Fatal("the Old King bit in spring")
		}
	}
	for w.Season() != 2 {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 12*60
	for i := 0; i < 300; i++ {
		if w.legendBites(p) {
			t.Fatal("the Old King bit at noon")
		}
	}
	// autumn dawn over deep water
	w.Clock = float64(int(w.Clock/1440))*1440 + 6*60
	bit := false
	for i := 0; i < 500 && !bit; i++ {
		bit = w.legendBites(p)
	}
	if !bit {
		t.Fatal("five hundred casts at autumn dawn and nothing")
	}
	w.landLegend(p)
	if p.Inv.Count(ILegendPike) != 1 || !w.LegendCaught || !strings.Contains(w.History[len(w.History)-1].Text, "Old King") {
		t.Fatal("landing the Old King wasn't recorded")
	}
	for i := 0; i < 500; i++ {
		if w.legendBites(p) {
			t.Fatal("there's only the one")
		}
	}
	// Marta hangs it over the bar, for good
	marta := w.ByName["Marta Hollis"]
	marta.Sleeping = false
	p.InBoat = nil
	if msg := w.HangTheKing(marta); msg == "" || p.Inv.Count(ILegendPike) != 0 {
		t.Fatal("Marta didn't take it")
	}
	count := func() int {
		n := 0
		for _, o := range g.W.BuildingByKind(BTavern).Map.Objects {
			if o.Kind == OTrophy {
				n++
			}
		}
		return n
	}
	if count() != 1 {
		t.Fatal("no trophy over the bar")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if count() != 1 || !g.W.LegendCaught {
		t.Fatal("the trophy didn't survive a save")
	}
}
