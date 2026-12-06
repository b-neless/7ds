package game

import (
	"fmt"
	"testing"
)

// realmSig sums up the realm on one day: enough that any draw landing on a
// different kingdom or town shows up at once.
func realmSig(w *World) string {
	r := w.Realm
	s := fmt.Sprintf("n%d h%d f%d w%d", len(r.News), len(w.History), len(r.Foundings), len(r.Wars))
	for _, k := range r.Kingdoms {
		s += fmt.Sprintf(" %s:%.4f:%.4f:%s", k.Name, k.Wealth, k.Strength, k.Ruler)
		for _, o := range r.Kingdoms {
			s += fmt.Sprintf(",%.4f", k.Rel[o.Name])
		}
	}
	for _, st := range r.Settlements {
		s += fmt.Sprintf(" %d", st.Pop)
	}
	return s
}

// The same seed makes the same history: two realms from one seed, run side by
// side for decades, never part ways. (Ranging over a map while drawing from
// the realm's dice gave each kingdom a different draw from run to run.)
func TestRealmHistoryIsDeterministic(t *testing.T) {
	for try := 0; try < 2; try++ {
		a, b := GenerateWorld(777), GenerateWorld(777)
		if a.Realm == nil {
			t.Skip("no realm")
		}
		a.prehist, b.prehist = true, true
		for d := -60 * DaysPerYear; d < 0; d++ {
			a.prehistDay, b.prehistDay = d, d
			a.realmDayAt(d)
			b.realmDayAt(d)
			if sa, sb := realmSig(a), realmSig(b); sa != sb {
				t.Fatalf("two realms from one seed parted on day %d:\n%s\n%s", d, sa, sb)
			}
		}
	}
}
