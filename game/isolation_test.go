package game

import (
	"strings"
	"testing"
)

// An isolated childhood (BIRTH §150, §243): born in a hamlet or village far
// from any town, a child comes to know their own country further than a
// town child would and very little beyond: the far cities and other
// kingdoms are unknown until they go there; the first time they come to a
// town it's a sight they remember, and once seen, it's known.
func TestAnIsolatedChildhood(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		return placeOf(w, p) != nil && w.isolatedPlace(p.Place)
	})
	w := g.W
	p := w.Player
	mo := w.actorByID(p.P.Parents[0])
	home := w.Realm.S(regionOf(mo))
	if home == nil || !w.isolatedPlace(home.Name) || !w.grewUpIsolated(p) {
		t.Fatal("not an isolated place")
	}
	p.P.BornAt -= 10 * DaysPerYear * 1440 * growScale(p) // (controlled: ten, in a human child's years)
	var farCity, nearPlace *Settlement
	for _, s := range w.Realm.Settlements {
		if s.Home || s.Abandoned || s == home {
			continue
		}
		d := abs(s.X-home.X) + abs(s.Y-home.Y)
		if s.Kind == "city" && d > 15 && farCity == nil {
			farCity = s
		}
		if d <= 12 && nearPlace == nil {
			nearPlace = s
		}
	}
	if farCity == nil {
		t.Skip("no far city")
	}
	if w.playerKnowsPlace(farCity) {
		t.Fatal("a child of an isolated place knows a far city they've never seen")
	}
	if nearPlace != nil && !w.playerKnowsPlace(nearPlace) {
		t.Fatal("a child of an isolated place doesn't know their own country")
	}
	for _, k := range w.Realm.Kingdoms {
		if k.Name != home.Kingdom && !k.Fallen && w.playerKnowsKingdom(k) && w.Realm.S(k.Capital) != nil {
			t.Fatalf("a child of an isolated place knows of %s, never having been there", k.Name)
		}
	}
	// the first time they come to a city
	before := len(w.devOf(p).Memories)
	w.cameTo(p, farCity.Name)
	ms := w.devOf(p).Memories
	if len(ms) <= before || !strings.Contains(ms[len(ms)-1].Text, "first time") {
		t.Fatal("their first city wasn't remembered")
	}
	if !w.playerKnowsPlace(farCity) {
		t.Fatal("a city they've been to isn't known")
	}
	n := len(w.devOf(p).Memories)
	w.cameTo(p, farCity.Name)
	if len(w.devOf(p).Memories) != n {
		t.Fatal("the first sight came twice")
	}
}
