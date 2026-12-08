package game

import (
	"strings"
	"testing"
)

// Noble houses (WORLD BIRTH §6, §9): a few households of each city are of
// the great houses, with a manor in one of the kingdom's villages as well
// as their house in town; they keep both, the summer at the manor and the
// rest of the year in town, all together, the places' counts right; lived
// in, a large house, its means, its people lords and ladies.
func TestNobleHousesKeepTwoSeats(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.worldCensus()
	nobles := map[int]*Folk{}
	for _, f := range w.Folk {
		if f.Died == 0 && f.Keep == "noble" {
			nobles[f.House] = f
			es := w.Realm.S(f.Ret)
			if es == nil || es.Kind != "village" && es.Kind != "hamlet" || es.Kingdom != w.Realm.S(f.At).Kingdom || f.Lodging != "house" {
				t.Fatalf("%s's other seat %q isn't a village of their kingdom", f.Name, f.Ret)
			}
		}
	}
	if len(nobles) == 0 {
		t.Fatal("no great houses in the cities")
	}
	seats := map[int]map[string]bool{}
	for d := 1; d <= DaysPerYear+8; d++ {
		w.Clock += 1440
		w.realmDayAt(w.dayIndex())
		ix := w.folkIdx()
		for _, s := range w.Realm.Settlements {
			if !s.Home && !s.Abandoned && ix.live[s.Name]+ix.incoming[s.Name]+w.explorersAway()[s.Name] != s.Pop {
				t.Fatalf("day %d: %s counts %d but has %d people and %d on the way", d, s.Name, s.Pop, ix.live[s.Name], ix.incoming[s.Name])
			}
		}
		for house := range nobles {
			for _, f := range w.Folk {
				if f.House == house && f.Died == 0 && f.To == "" && w.Realm.S(f.At) != nil {
					if seats[house] == nil {
						seats[house] = map[string]bool{}
					}
					seats[house][f.At] = true
				}
			}
		}
	}
	both := 0
	for _, s := range seats {
		if len(s) >= 2 {
			both++
		}
	}
	if both == 0 {
		t.Fatal("no great house went between its seats in a year")
	}
	// lived in: the townhouse or the manor, its means, its lords and ladies
	for house, f := range nobles {
		if f.Died != 0 || f.To != "" || w.Realm.S(f.At) == nil {
			continue
		}
		lp, h := w.activate(f.At, house)
		if lp == nil || h == nil {
			continue
		}
		if h.Means != 2 || !strings.Contains(h.Name, "townhouse") && !strings.Contains(h.Name, "manor") {
			t.Fatalf("a great house lives in %q with means %d", h.Name, h.Means)
		}
		lord := false
		for _, g := range w.folkHousehold(f.At, house) {
			if a := w.actorByID(g.ID); a != nil && a.NPC != nil && (a.NPC.Title == "Lord" || a.NPC.Title == "Lady") {
				lord = true
			}
		}
		if !lord {
			t.Fatal("no lord or lady of the house")
		}
		return
	}
	t.Fatal("no great house at a seat to live in")
}
