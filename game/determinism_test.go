package game

import (
	"fmt"
	"hash/fnv"
	"sort"
	"testing"
)

// fingerprint: everyone, everything they carry and every shop's stock.
func fingerprint(w *World) (uint64, []string) {
	var lines []string
	for _, a := range w.Actors {
		inv := ""
		if a.Inv != nil {
			keys := []int{}
			for k := range a.Inv.Items {
				keys = append(keys, int(k))
			}
			sort.Ints(keys)
			for _, k := range keys {
				inv += fmt.Sprintf("%d:%d,", k, a.Inv.Items[ItemID(k)])
			}
		}
		act := ""
		if a.NPC != nil && a.NPC.Act != nil {
			act = a.NPC.Act.Label
		}
		mp := ""
		if a.Map != nil {
			mp = a.Map.ID
		}
		lines = append(lines, fmt.Sprintf("%d %s %s %.3f %.3f %.3f %d %s [%s]", a.ID, a.Name, mp, a.X, a.Y, a.HP, a.Coins, act, inv))
	}
	for _, b := range w.Buildings {
		keys := []int{}
		for k := range b.Stock {
			keys = append(keys, int(k))
		}
		sort.Ints(keys)
		s := b.Name + ":"
		for _, k := range keys {
			s += fmt.Sprintf("%d=%d,", k, b.Stock[ItemID(k)])
		}
		lines = append(lines, s)
	}
	h := fnv.New64a()
	for _, l := range lines {
		h.Write([]byte(l))
	}
	return h.Sum64(), lines
}

// One seed, one world, for a fortnight: two worlds of the same seed lived
// side by side for fourteen days end up the same to the last coin, item
// and step. (Past two days the map order of a pantry once decided what a
// villager ate, and the worlds drifted apart from there.)
func TestOneSeedOneFortnight(t *testing.T) {
	w1 := newTestWorld(t)
	w2 := newTestWorld(t)
	for d := 0; d < 14; d++ {
		runMinutes(w1, 1440)
		runMinutes(w2, 1440)
		h1, l1 := fingerprint(w1)
		h2, l2 := fingerprint(w2)
		if h1 != h2 {
			for i := range l1 {
				if i < len(l2) && l1[i] != l2[i] {
					t.Fatalf("day %d: the same seed lived differently:\n  %s\n  %s", d+1, l1[i], l2[i])
				}
			}
			t.Fatalf("day %d: different numbers of people (%d, %d)", d+1, len(l1), len(l2))
		}
	}
}
