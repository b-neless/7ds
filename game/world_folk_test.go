package game

import "testing"

// The realm's people (WORLD BIRTH §2, §8, §21): every settlement beyond the
// valley is its people, counted; they marry, conceive and are born where
// their mothers are; families move whole; a founding's families camp; and
// they survive a save.
func TestTheRealmIsPeople(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.worldCensus() // made on first sight, as on the realm's first day
	count := func() {
		ix := w.folkIdx()
		for _, s := range w.Realm.Settlements {
			if !s.Home && !s.Abandoned && ix.live[s.Name] != s.Pop {
				t.Fatalf("%s counts %d but has %d people", s.Name, s.Pop, ix.live[s.Name])
			}
		}
	}
	count()
	start := w.dayIndex()
	w.PassYears(3)
	count()
	born := 0
	ix := w.folkIdx()
	for _, f := range w.Folk {
		if f.Born >= start && f.BornAt != "" {
			born++
			m := ix.byID[f.Parents[0]]
			if m == nil || !m.Fem {
				t.Fatalf("%s born to no mother on record", f.Name)
			}
		}
	}
	if born == 0 || len(w.Realm.Births) == 0 {
		t.Fatal("nobody born out in the realm in three years")
	}
	for _, b := range w.Realm.Births {
		if b.Place == "" {
			t.Fatal("a birth with no place")
		}
	}
	// a family moves whole, children with their parents
	var from, to *Settlement
	for _, s := range w.Realm.Settlements {
		if !s.Home && !s.Abandoned && s.Pop > 40 {
			if from == nil {
				from = s
			} else if to == nil {
				to = s
			}
		}
	}
	before := w.folkIdx().live[to.Name]
	w.folkMove(from.Name, to.Name, 4)
	moved := w.folkIdx().live[to.Name] - before
	if moved < 4 {
		t.Fatalf("only %d moved", moved)
	}
	// to a founding's camp: camping
	w.folkMove(from.Name, "Newfield", 4)
	for _, f := range w.folkIdx().living("Newfield") {
		if f.Lodging != "camp" {
			t.Fatal("settlers on a founding not in camp")
		}
	}
	// a save keeps them
	n, camp := len(w.Folk), w.folkIdx().live["Newfield"]
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if len(g.W.Folk) != n || g.W.folkIdx().live["Newfield"] != camp {
		t.Fatalf("the realm's people lost in a load: %d of %d, %d at Newfield", len(g.W.Folk), n, g.W.folkIdx().live["Newfield"])
	}
}
