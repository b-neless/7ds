package game

import (
	"strings"
	"testing"
)

// Born away from home (WORLD BIRTH §5): where the mother is when her time
// comes is where the child is born: at the market by the stalls, or round
// at her kin's house; the family come to her there, the midwife's fetched,
// it's recorded so, and the parents remember it. (Where labour finds her is
// the controlled choice here; in play it's her own day's.)
func TestBornAwayFromHome(t *testing.T) {
	for _, kind := range []string{"market", "visiting", "inn"} {
		g, m, f := heldBirth(t, 4242, func(w *World, p Pregnancy) bool {
			s := placeOf(w, p)
			if s == nil || p.Lodging != "house" || (kind == "market" || kind == "inn") && s.Kind != "town" && s.Kind != "city" {
				return false
			}
			mo := w.folkIdx().byID[p.Mother]
			if kind == "visiting" {
				lp := &LivePlace{Name: p.Place}
				return mo != nil && w.kinHouseOf(lp, mo) != 0
			}
			return mo != nil
		})
		w := m.w
		w.labourTest = kind
		finishBirth(t, g, m)
		w = g.W
		mo, lp := checkBornAbroad(t, w, "house")
		p := w.Player
		rec := w.Realm.Births[len(w.Realm.Births)-1]
		if rec.Child != p.ID || rec.Lodging != kind {
			t.Fatalf("the birth isn't recorded as %s: %+v", kind, rec)
		}
		if p.CarriedBy != mo || p.Map != mo.Map {
			t.Fatal("the baby isn't with their mother")
		}
		home := mo.NPC.Home
		switch kind {
		case "market":
			if w.BuildingAt(mo.Map, mo.X, mo.Y) == home || mo.Map != w.liveMap(lp) || w.foodStall(mo.Map) == nil {
				t.Fatal("not born at the market")
			}
		case "inn":
			if !strings.Contains(mo.Map.Name, "a room upstairs") || w.livePlaceOf(mo.Map) != lp {
				t.Fatalf("not born at the inn: on %q", mo.Map.Name)
			}
		case "visiting":
			// in the home of a household of her kin (her parents', or a
			// brother's or sister's), as they were that day
			h := w.liveHomeOf(mo)
			at := w.BuildingAt(mo.Map, mo.X, mo.Y)
			var kh *LiveHome
			for _, x := range lp.Homes {
				if at != nil && w.liveHomeBld(x) == at {
					kh = x
				}
			}
			fm := w.folkIdx().byID[mo.ID] // (the mother as the records have her)
			isKin := false
			for _, g := range w.Folk {
				if kh != nil && fm != nil && g.House == kh.House && g.House != fm.House && (g.ID == fm.Parents[0] || g.ID == fm.Parents[1] || fm.Parents[0] != 0 && g.Parents[0] == fm.Parents[0]) {
					isKin = true
				}
			}
			if kh == nil || h == kh || !isKin {
				var who []string
				for _, g := range w.Folk {
					if kh != nil && g.House == kh.House {
						who = append(who, g.Name+" "+strings.TrimSpace(strings.Repeat(" ", 0))+itoa(g.ID)+" p"+itoa(g.Parents[0])+","+itoa(g.Parents[1]))
					}
				}
				t.Fatalf("not born at her kin's house: in %v, her own %v, kin %v; she's %s %d (the test's %s); there: %v", at != nil, h == kh, isKin, mo.Name, mo.ID, f.Name, who)
			}
		}
		// the family came to her there
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Region == lp.Name && a.NPC.House == mo.NPC.House && a != mo && !w.careAge(a) && dist(a.X, a.Y, mo.X, mo.Y) > 8*TS {
				t.Fatalf("%s didn't come to her", a.Name)
			}
		}
		found := false
		for _, mm := range mo.NPC.Mem {
			found = found || strings.Contains(mm.Note, map[string]string{"market": "at the market", "visiting": "kin's house", "inn": "at the inn"}[kind])
		}
		if !found {
			t.Fatal("she doesn't remember where it came")
		}
	}
}
