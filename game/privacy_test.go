package game

import (
	"strings"
	"testing"
)

// Where villagers go: the modest walk to a proper privy, others use the
// trees out of sight if they're nearer; nobody uses a spot anyone can see;
// a stranger doesn't use a household's privy they don't know; urgency
// settles for nearer; at home it's the chamber pot; underground a side
// passage out of sight.
func TestPrivacyChoices(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	a := villager(w)
	n := a.NPC
	n.Jailed = false
	// out in the trees a long way from any house, with a privy at a
	// distance: find such a spot
	var sx, sy float64
	found := false
	m := w.Over
	for ty := 4; ty < m.H-4 && !found; ty++ {
		for tx := 4; tx < m.W-4 && !found; tx++ {
			if m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || w.treesNear(tx, ty, 4) < 4 || w.nearHouses(tx, ty, 10) {
				continue
			}
			x, y := tileCenter(tx, ty)
			near := 1e9
			for _, o := range m.Objects {
				if o.Kind == OPrivy && !o.Hidden {
					near = min(near, dist(o.X, o.Y, x, y))
				}
			}
			if near > 18*TS && near < 30*TS {
				sx, sy, found = x, y, true
			}
		}
	}
	if !found {
		t.Skip("no wooded spot at the right distance from a privy")
	}
	put := func() {
		a.Map, a.X, a.Y = w.Over, sx, sy
		a.Sleeping = false
		w.Player.Map, w.Player.X, w.Player.Y = w.Over, 2*TS, 2*TS
	}
	// make them very modest, or not at all, through their traits
	n.Tr.Pious, n.Tr.Social = 1, 0
	put()
	n.Relief = 80
	act := w.planPrivate(a)
	if modesty(a) > 0.6 && (act == nil || act.Label != "at the privy") {
		t.Fatalf("a modest person (%.2f) didn't walk to a privy: %v", modesty(a), act)
	}
	n.Tr.Pious, n.Tr.Social = 0, 1
	put()
	act = w.planPrivate(a)
	if modesty(a) < 0.4 && (act == nil || !strings.Contains(act.Label, "trees")) {
		t.Fatalf("someone who doesn't mind (%.2f) walked further than the trees: %v", modesty(a), act)
	}
	// the spot they choose is out of everyone's sight
	if act != nil && strings.Contains(act.Label, "trees") {
		st := act.Steps[0]
		if w.seenFrom(a, w.Over, st.X, st.Y, 6*TS) {
			t.Fatal("chose a spot where someone could see")
		}
		// someone standing there: somewhere else
		w.Player.Map, w.Player.X, w.Player.Y = w.Over, st.X, st.Y
		if act2 := w.planPrivate(a); act2 != nil && strings.Contains(act2.Label, "trees") && dist(act2.Steps[0].X, act2.Steps[0].Y, st.X, st.Y) < 3*TS {
			t.Fatal("went right where you were standing")
		}
		w.Player.Map, w.Player.X, w.Player.Y = w.Over, 2*TS, 2*TS
	}
	// a stranger won't use a household's privy: only the Kettle's
	for _, o := range w.Over.Objects {
		if o.Kind != OPrivy || o.Hidden {
			continue
		}
		b := w.privyHouse(o)
		if b == nil || b.Kind == BTavern {
			continue
		}
		trav := &Actor{ID: 999999, Kind: KNPC, NPC: &NPC{Role: RoleTraveller}}
		trav.Map, trav.X, trav.Y = w.Over, o.X+3*TS, o.Y
		if w.privyFor(trav, o) {
			t.Fatalf("a traveller would use %s's privy", b.Name)
		}
		owner := (*Actor)(nil)
		for _, x := range w.Actors {
			if x.NPC != nil && x.NPC.Home == b {
				owner = x
			}
		}
		if owner != nil && !w.privyFor(owner, o) {
			t.Fatal("the household won't use their own privy")
		}
		break
	}
	// a traveller keeps the custom of home: from a hamlet of pits and the
	// woods they take to the trees; from a town with drains and a
	// bathhouse they want the Kettle's privy
	if w.Realm != nil {
		var pits, drains *Settlement
		for _, s := range w.Realm.Settlements {
			if s.Home || s.Abandoned {
				continue
			}
			if s.Works == 0 && pits == nil {
				pits = s
			}
			if s.Works >= 2 && drains == nil {
				drains = s
			}
		}
		for _, s := range []*Settlement{pits, drains} {
			if s == nil {
				continue
			}
			trav := &Actor{ID: 999998, Kind: KNPC, NPC: &NPC{Role: RoleTraveller, Bio: "A pedlar from " + s.Name + " who travels the roads."}}
			trav.NPC.Tr.Pious, trav.NPC.Tr.Social = 0.5, 0.5
			trav.Map, trav.X, trav.Y = w.Over, sx, sy
			if w.customWorks(trav) != s.Works {
				t.Fatalf("a traveller from %s doesn't keep its custom", s.Name)
			}
			trav.NPC.Relief = 80
			act := w.planPrivate(trav)
			if s.Works == 0 && (act == nil || !strings.Contains(act.Label, "trees")) {
				t.Fatalf("from a hamlet of pits and woods (%s), and not to the trees: %v", s.Name, act)
			}
			if s.Works >= 2 && act != nil && strings.Contains(act.Label, "trees") {
				t.Fatalf("from a town with drains (%s), and off to the trees: %v", s.Name, act)
			}
		}
	}
	// at home: the chamber pot
	if h := n.Home; h != nil && h.Map != w.Over {
		a.Map = h.Map
		a.X, a.Y = h.Center()
		if act := w.planPrivate(a); act == nil || !strings.Contains(act.Label, "chamber pot") {
			t.Fatalf("at home and not the chamber pot: %v", act)
		}
	}
	// underground: a side passage out of sight
	for _, mm := range w.MapList {
		if !mm.Under {
			continue
		}
		for ty := 2; ty < mm.H-2; ty++ {
			for tx := 2; tx < mm.W-2; tx++ {
				if mm.Walkable(tx, ty) {
					a.Map = mm
					a.X, a.Y = tileCenter(tx, ty)
					act := w.planPrivate(a)
					if act == nil || !strings.Contains(act.Label, "side passage") {
						t.Fatalf("underground and not a side passage: %v", act)
					}
					return
				}
			}
		}
	}
}

// Over a few days, ordinary villagers never relieve themselves in the
// street: every visit is to a privy, a chamber pot, the trees or a side
// passage.
func TestNoOneUsesTheStreet(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	seen := map[string]int{}
	for i := 0; i < 3*144; i++ {
		runMinutes(w, 10)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil {
				switch l := a.NPC.Act.Label; l {
				case "at the privy", "using the chamber pot", "out of sight among the trees", "stepping into a side passage", "using the bucket", "stepping aside":
					seen[l]++
				}
			}
		}
	}
	if seen["at the privy"]+seen["using the chamber pot"] == 0 {
		t.Fatalf("nobody used a privy or a chamber pot in three days: %v", seen)
	}
	total := 0
	for _, v := range seen {
		total += v
	}
	if seen["stepping aside"]*10 > total {
		t.Fatalf("too many just stepping aside where they stood: %v", seen)
	}
	t.Logf("%v", seen)
}
