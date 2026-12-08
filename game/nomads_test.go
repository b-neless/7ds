package game

import (
	"strings"
	"testing"
)

// Nomads (WORLD BIRTH §2, §6, §7): in herding country some households live
// with their herds, a community together at their summer or winter
// grazing, moving between them as the year turns, counted as their
// village's people; they marry, conceive and die there.
func TestNomadsMoveWithTheYear(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.worldCensus()
	day := w.dayIndex()
	places := map[string]bool{}
	for _, f := range w.Folk {
		if f.Died != 0 || f.Keep != "nomad" {
			continue
		}
		places[f.Ret] = true
		s := w.Realm.S(f.Ret)
		if !pastoral(s) || f.Lodging != "camp" || f.Work == "" && w.folkAge(f, day) >= adultAge(f.Race) {
			t.Fatalf("%s a nomad of %s (%v), lodging %s, work %q", f.Name, f.Ret, pastoral(s), f.Lodging, f.Work)
		}
		if f.To == "" && f.At != nomadCampOn(f.Ret, day) {
			t.Fatalf("%s at %s, not this half-year's grazing", f.Name, f.At)
		}
		st := w.siteOfCamp(f.At)
		if st == nil || st.Kind != "pasture" || w.Realm.at(st.X, st.Y) == RBSea {
			t.Fatalf("%s's grazing isn't on the land", f.At)
		}
	}
	if len(places) == 0 {
		t.Fatal("nobody in the realm lives on the move")
	}
	if !strings.Contains(w.worldCensus(), "Nomads: ") {
		t.Fatal("the census doesn't count them")
	}
	// a year: twice on the move, and the places' counts right every day
	where := map[int]map[string]bool{}
	moved := 0
	for d := 1; d <= DaysPerYear+5; d++ {
		w.Clock += 1440
		w.realmDayAt(w.dayIndex())
		ix := w.folkIdx()
		for _, s := range w.Realm.Settlements {
			if !s.Home && !s.Abandoned && ix.live[s.Name]+ix.incoming[s.Name]+w.explorersAway()[s.Name] != s.Pop {
				t.Fatalf("day %d: %s counts %d but has %d people, %d on the way and %d away", d, s.Name, s.Pop, ix.live[s.Name], ix.incoming[s.Name], w.explorersAway()[s.Name])
			}
		}
		for _, f := range w.Folk {
			if f.Died != 0 || f.Keep != "nomad" {
				continue
			}
			if where[f.House] == nil {
				where[f.House] = map[string]bool{}
			}
			if f.To != "" {
				moved++
			} else {
				where[f.House][f.At] = true
			}
		}
	}
	both := 0
	for _, camps := range where {
		if len(camps) >= 2 {
			both++
		}
	}
	if moved == 0 || both == 0 {
		t.Fatalf("no nomads moved between their grazing (%d days on the road, %d at both)", moved, both)
	}
	// their own lives there: a married woman of an age to conceives there
	var mo *Folk
	for _, f := range w.Folk {
		if f.Died == 0 && f.Keep == "nomad" && f.Fem && f.Spouse != 0 && f.Due == 0 && w.folkFertile(f, w.dayIndex()) && f.To == "" {
			mo = f
			break
		}
	}
	if mo == nil {
		t.Skip("no nomad woman of an age to")
	}
	mo.Last = 0
	for i := 0; i < 4000 && mo.Due == 0; i++ {
		w.folkNomadsDay(w.dayIndex(), w.realmRand(i*7+1))
	}
	if mo.Due == 0 {
		t.Fatalf("nobody conceives at the grazing (%s at %s; this half-year %s; %d there)", mo.Name, mo.At, nomadCampOn(mo.Ret, w.dayIndex()), len(w.folkIdx().living(mo.At)))
	}
}

// A child born to nomads (WORLD BIRTH §7, §8): at whichever grazing the
// community's at when the time comes: the family's tent, the community's
// tents round the fire, the herd's hurdles; and when the half-year turns,
// carried along the road to the other grazing.
func TestBornAmongNomads(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		f := w.folkIdx().byID[p.Mother]
		return f != nil && f.Keep == "nomad" && f.To == "" && nomadMoveDay(f.Ret, w.dayIndex()) > p.Due+1 // (at the grazing when it comes)
	})
	w := g.W
	p := w.Player
	mo := w.actorByID(p.P.Parents[0])
	if mo == nil || mo.NPC == nil {
		t.Fatal("no mother")
	}
	camp := mo.NPC.Region
	place, _, ok := grazingOf(camp)
	if !ok {
		t.Fatalf("not born at a grazing: %s", camp)
	}
	lp := w.livePlace(camp)
	if lp == nil || w.livePlaceOf(p.Map) != lp || lp.Facts.S.Kind != "wild" {
		t.Fatal("the grazing wasn't made live, or you weren't born there")
	}
	tents, hurdles := 0, 0
	for _, o := range w.liveMap(lp).Objects {
		if o.Kind == OTent {
			tents++
		}
		if o.Kind == OFence && o.Var == fenceHurdle {
			hurdles++
		}
	}
	others := map[int]bool{}
	for _, f := range w.folkIdx().living(camp) {
		others[f.House] = true
	}
	if tents < min(len(others), 6) || hurdles == 0 {
		t.Fatalf("%d tents for %d households, %d hurdles", tents, len(others), hurdles)
	}
	herd := 0
	for _, a := range w.Actors {
		if a.Pet != nil && a.Map == w.liveMap(lp) && (a.Pet.Kind == PetGoat || a.Pet.Kind == PetSheep) {
			herd++
		}
	}
	if herd == 0 {
		t.Fatal("no herd in the pen")
	}
	if !w.isolatedPlace(lp.Name) {
		t.Fatal("a nomads' camp counted as near the towns")
	}
	if k := w.folkKingdom(w.folkIdx().byID[mo.ID]); k == "" || k != w.kingdomOf(place) {
		t.Fatalf("a nomad of %s's kingdom is of %q (their children named so)", place, k)
	}
	// the half-year turns: along the road to the other grazing, carried
	f := w.folkIdx().byID[mo.ID]
	for _, g := range w.folkHousehold(camp, f.House) {
		g.Arr = w.dayIndex() + 1
	}
	road := false
	for i := 0; i < 80 && regionOf(mo) == camp || i < 80 && onTheRoad(regionOf(mo)); i++ {
		runMinutes(w, 360)
		if onTheRoad(regionOf(mo)) {
			road = true
		}
	}
	other, _, _ := grazingOf(regionOf(mo))
	if !road || other != place || regionOf(mo) == camp {
		t.Fatalf("the family didn't take the road to their other grazing: at %s", regionOf(mo))
	}
	if l := w.livePlaceOf(p.Map); l == nil || l.Name != regionOf(mo) {
		t.Fatal("the baby wasn't carried along")
	}
}
