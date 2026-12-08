package game

import (
	"strings"
	"testing"
)

// Seafaring households (WORLD BIRTH §6, §7, §9): a few households of the
// coast's ports live by the sea trade, in rooms ashore in a port, then at
// sea for the next port, faster than the road; the places' counts right
// every day.
func TestShipsSailPortToPort(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.worldCensus()
	sailors := 0
	for _, f := range w.Folk {
		if f.Died == 0 && f.Work == "sailor" {
			sailors++
			if !port(w.Realm.S(f.At)) || f.Lodging != "rooms" {
				t.Fatalf("%s, a sailor, at %s in %s", f.Name, f.At, f.Lodging)
			}
		}
	}
	if sailors == 0 {
		t.Fatal("nobody on the coast lives by the sea")
	}
	atSea, ports := 0, map[int]map[string]bool{}
	for d := 1; d <= 2*DaysPerSeason+10; d++ {
		w.Clock += 1440
		w.realmDayAt(w.dayIndex())
		ix := w.folkIdx()
		for _, s := range w.Realm.Settlements {
			if !s.Home && !s.Abandoned && ix.live[s.Name]+ix.incoming[s.Name]+w.explorersAway()[s.Name] != s.Pop {
				t.Fatalf("day %d: %s counts %d but has %d people and %d on the way", d, s.Name, s.Pop, ix.live[s.Name], ix.incoming[s.Name])
			}
		}
		for _, f := range w.Folk {
			if f.Died != 0 || f.Work != "sailor" {
				continue
			}
			if onTheSea(f.At) {
				atSea++
				if !port(w.Realm.S(f.To)) {
					t.Fatalf("%s at sea for %s, no port", f.Name, f.To)
				}
			} else if w.Realm.S(f.At) != nil {
				if ports[f.House] == nil {
					ports[f.House] = map[string]bool{}
				}
				ports[f.House][f.At] = true
			}
		}
	}
	round := 0
	for _, ps := range ports {
		if len(ps) >= 2 {
			round++
		}
	}
	if atSea == 0 || round == 0 {
		t.Fatalf("no ship went from port to port (%d days at sea, %d went round)", atSea, round)
	}
}

// Born at sea (WORLD BIRTH §5, §7, §8): controlled (a sailor's wife made
// due, the household sent the longest passage it can make): the child is
// born aboard, on the deck under the sail, recorded so; the ship arrives,
// the baby with them.
func TestBornAtSea(t *testing.T) {
	var target string
	var mother int
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	m := &BirthLoading{seed: 777, years: 30, only: func(w *World, p Pregnancy) bool { return p.Mother == mother }, prepare: func(w *World) {
		best := 0
		for _, f := range w.Folk {
			if f.Died != 0 || !f.Fem || f.Spouse == 0 || f.Due != 0 || f.To != "" || !w.folkFertile(f, w.dayIndex()) || !port(w.Realm.S(f.At)) {
				continue
			}
			hh := w.folkHousehold(f.At, f.House)
			if !seafaring(hh) {
				continue
			}
			for _, s := range w.Realm.Settlements {
				if port(s) && s.Name != f.At {
					if d := w.seaDays(f.At, s.Name); d > best {
						best, target, mother = d, s.Name, f.ID
					}
				}
			}
		}
		if f := w.folkIdx().byID[mother]; f != nil {
			f.Due = w.dayIndex() + max(1, best/2)
			w.folkIdx().due[f.Due] = append(w.folkIdx().due[f.Due], f)
		}
	}}
	g.UI.open(m)
	for i := 0; i < 400000 && m.stage < 3; i++ {
		m.step(g)
	}
	m.step(g) // (the controlled choice made: prepare)
	if mother == 0 {
		t.Skip("no seafaring household on this coast")
	}
	for i := 0; i < 400000 && m.stage < 4; i++ {
		m.step(g)
	}
	w := m.w
	f := w.folkIdx().byID[mother]
	if f == nil || target == "" {
		t.Skip("no seafaring household on this coast")
	}
	from := f.At
	if w.seaDays(from, target) < 2 {
		t.Skip("no passage long enough")
	}
	moveHousehold(w, f, target)
	if !onTheSea(f.At) || f.To != target {
		t.Fatalf("the household didn't put to sea: %s", f.At)
	}
	finishBirth(t, g, m)
	w = g.W
	mo, lp := checkBornAbroad(t, w, "road")
	if lp.Facts.S.Kind != "sea" || lp.Name != seaName(from, target) {
		t.Fatalf("born at %s (%s), not at sea", lp.Name, lp.Facts.S.Kind)
	}
	mast := false
	for _, o := range w.liveMap(lp).Objects {
		mast = mast || strings.Contains(o.Name, "mast")
	}
	if !mast || !strings.Contains(w.liveMap(lp).Name, "at sea") {
		t.Fatal("no ship")
	}
	if rec := w.Realm.Births[len(w.Realm.Births)-1]; rec.Child != w.Player.ID || rec.Place != lp.Name || rec.Settled {
		t.Fatalf("the birth isn't recorded at sea: %+v", rec)
	}
	for i := 0; i < 80 && onTheSea(regionOf(mo)); i++ {
		runMinutes(w, 360)
	}
	if regionOf(mo) != target {
		t.Fatalf("the ship didn't make port: %s", regionOf(mo))
	}
	if l := w.livePlaceOf(w.Player.Map); l == nil || l.Name != target {
		t.Fatal("the baby didn't come ashore with them")
	}
}
