package game

import (
	"strings"
	"testing"
)

// LIFE §200: a crown sends real families out of its capital to found a
// place; they build it stage by stage with the crown's means; it's founded
// with the families who came and the children born in the building years,
// a road to its mother town, rules its people agreed and its crown over it;
// and it goes on developing for decades in the realm's own life.
func TestNPCsFoundASettlement(t *testing.T) {
	w := GenerateWorld(11)
	r := w.Realm
	if r == nil {
		t.Skip("no realm")
	}
	var k *Kingdom
	for _, x := range r.Kingdoms {
		if !x.Fallen {
			k = x
			break
		}
	}
	k.Wealth = 95
	cap0 := r.S(k.Capital).Pop
	var f *Founding
	day := 0
	for ; f == nil && day < 20000; day++ {
		w.foundingsDay(day, w.realmRand(day*17+3))
		for _, x := range r.Foundings {
			if x.Kingdom == k.Name && !x.Player {
				f = x
			}
		}
	}
	if f == nil {
		t.Fatal("the crown never sent settlers")
	}
	if got := cap0 - r.S(k.Capital).Pop; got < f.Settlers*familySize {
		t.Fatalf("%d families left %s but it lost only %d people", f.Settlers, k.Capital, got)
	}
	began := day
	for ; f.Fate == "" && day < began+40*DaysPerYear; day++ {
		w.foundingsDay(day, w.realmRand(day*17+3))
	}
	if f.Fate != "founded" {
		t.Fatalf("the founding %s: %q at stage %d", f.Name, f.Fate, f.Stage)
	}
	s := r.S(f.Name)
	if s == nil || s.Pop < f.Settlers*familySize || s.Founder != f.Founder || f.Rules == "" {
		t.Fatalf("the new place: %+v", s)
	}
	if r.OwnerAt(s.X, s.Y) != k {
		t.Fatal("the new place isn't under its crown")
	}
	road := false
	for _, rt := range r.Routes {
		if (rt.A == s.Name || rt.B == s.Name) && hasStr(rt.Built, "the founders' road") {
			road = true
		}
	}
	if !road {
		t.Fatal("no road to the mother town")
	}
	news := false
	for _, h := range w.History {
		news = news || strings.Contains(h.Text, f.Name+" is founded")
	}
	if !news {
		t.Fatal("the founding isn't in the chronicle")
	}
	// decades of its own life in the realm
	pop0 := s.Pop
	for end := day + 30*DaysPerYear; day < end; day++ {
		w.realmDayAt(day)
	}
	t.Logf("%s: founded by %s with %d families (%d people), agreeing that %s; thirty years on, %d people, a %s, prosperity %.0f", s.Name, s.Founder, f.Settlers, pop0, f.Rules, s.Pop, s.Kind, s.Prosper)
	if s.Abandoned {
		t.Log("it didn't last: abandoned, as places can be")
	} else if s.Pop == pop0 {
		t.Fatal("thirty years and nothing changed")
	}
}
