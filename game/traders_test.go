package game

import (
	"fmt"
	"strings"
	"testing"
)

// Travelling merchants (BIRTH §240; WORLD BIRTH §7): a few households of the
// towns live on the roads between markets: in a market town a few days, in
// rooms, then on the road to the next; going round more than one market in
// a season; every place's count right each day as they come and go.
func TestTravellingMerchants(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.worldCensus()
	houses := map[int]bool{}
	for _, f := range w.Folk {
		if f.Died == 0 && f.Work == "trader" {
			houses[f.House] = true
		}
	}
	if len(houses) == 0 {
		t.Fatal("nobody in the realm lives by travelling between markets")
	}
	seen := map[int]map[string]bool{}
	onRoad := 0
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
			if f.Died != 0 || f.Work != "trader" {
				continue
			}
			if f.To != "" {
				onRoad++
				continue
			}
			if w.Realm.S(f.At) != nil {
				if f.Lodging != "rooms" {
					t.Fatalf("%s in %s, a trader, lodging %s", f.Name, f.At, f.Lodging)
				}
				if seen[f.House] == nil {
					seen[f.House] = map[string]bool{}
				}
				seen[f.House][f.At] = true
			}
		}
	}
	round := 0
	for _, towns := range seen {
		if len(towns) >= 2 {
			round++
		}
	}
	if onRoad == 0 || round == 0 {
		t.Fatalf("no travelling household went round the markets (%d days on the road, %d went round)", onRoad, round)
	}
}

// A travelling merchant's child (BIRTH §240): born in a market town to a
// household that lives on the roads, carried along when they take the road
// on (the cart and the fire by the road), and into the next market town,
// where they take rooms. Controlled: their days in the town are made up
// the day after the birth.
func TestATradersChild(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		f := w.folkIdx().byID[p.Mother]
		return f != nil && placeOf(w, p) != nil && (f.Work == "trader" || w.traderHouse(f))
	})
	w := g.W
	p := w.Player
	mo, lp := checkBornAbroad(t, w, "rooms")
	var lead *Folk
	for _, f := range w.folkHousehold(lp.Name, mo.NPC.House) {
		if f.Work == "trader" {
			lead = f
		}
	}
	if lead == nil {
		t.Fatal("no trader in the household")
	}
	for _, f := range w.folkHousehold(lp.Name, mo.NPC.House) {
		f.Arr = w.dayIndex() + 1
	}
	home := lp.Name
	road := false
	for i := 0; i < 120 && (regionOf(mo) == home || onTheRoad(regionOf(mo))); i++ {
		runMinutes(w, 360)
		if onTheRoad(regionOf(mo)) {
			road = true
			if l := w.livePlaceOf(p.Map); l == nil || l.Name != regionOf(mo) {
				t.Fatal("the baby wasn't carried along the road")
			}
		}
	}
	next := regionOf(mo)
	if !road || next == home || w.Realm.S(next) == nil {
		t.Fatalf("the family didn't take the road on to another market (now %q)", next)
	}
	if l := w.livePlaceOf(p.Map); l == nil || l.Name != next {
		t.Fatal("the baby didn't come into the next town with them")
	}
	if f := w.folkIdx().byID[mo.ID]; f.Lodging != "rooms" || f.Arr <= w.dayIndex()-1 {
		t.Fatal("no rooms, or no days in the next market")
	}
}

// Companions of the road (BIRTH §240): coming into a market town with
// their own travelling family, a child meets the other travelling
// households staying there (controlled: one is put in the town the family
// goes on to), who become people; meeting them again, the child knows them
// as companions of the road.
func TestCompanionsOfTheRoad(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		f := w.folkIdx().byID[p.Mother]
		return f != nil && placeOf(w, p) != nil && (f.Work == "trader" || w.traderHouse(f))
	})
	w := g.W
	p := w.Player
	mo, lp := checkBornAbroad(t, w, "rooms")
	next := w.nextMarket(lp.Name, mo.NPC.House, w.dayIndex()+1)
	if next == "" {
		t.Skip("no market in reach")
	}
	var other *Folk
	for _, f := range w.Folk {
		if f.Died == 0 && !f.Live && f.To == "" && f.Work == "trader" && f.House != mo.NPC.House && w.Realm.S(f.At) != nil {
			other = f
			break
		}
	}
	if other == nil {
		t.Skip("no other travelling household")
	}
	hh := w.folkHousehold(other.At, other.House)
	w.moveCounts(other.At, next, len(hh))
	for _, f := range hh {
		f.Arr = 0
		w.folkIdx().live[f.At]--
		w.folkArrive(f, next) // (controlled: staying in the town the family goes on to)
		f.Arr = w.dayIndex() + 30
	}
	for _, f := range w.folkHousehold(lp.Name, mo.NPC.House) {
		f.Arr = w.dayIndex() + 1
	}
	home := lp.Name
	for i := 0; i < 120 && (regionOf(mo) == home || onTheRoad(regionOf(mo))); i++ {
		runMinutes(w, 360)
	}
	if regionOf(mo) != next {
		t.Fatalf("the family went to %s, not %s", regionOf(mo), next)
	}
	met := false
	for _, m := range w.devOf(p).Memories {
		met = met || m.Who == other.ID || strings.Contains(m.Text, "who travel the markets too")
	}
	if !met {
		var ls []string
		for _, f := range w.folkIdx().living(next) {
			if f.House == other.House {
				ls = append(ls, fmt.Sprintf("%s to%q live%v", f.Name, f.To, f.Live))
			}
		}
		rec := w.Realm.Births[len(w.Realm.Births)-1]
		t.Fatalf("the other travelling household wasn't met (postonce %v; theirs at %s: %v; other at %q to %q; you on %s, born %q)", p.P.PostOnce, next, ls, other.At, other.To, p.Map.ID, rec.Lodging)
	}
	if a := w.actorByID(other.ID); a == nil || a.NPC == nil || a.NPC.Region != next {
		t.Fatal("the companions aren't people there")
	}
	w.travellingCompanions(w.livePlace(next), mo.NPC.House)
	again := false
	for _, m := range w.devOf(p).Memories {
		again = again || strings.Contains(m.Text, "companions of the road")
	}
	if !again {
		t.Fatal("met again, not known again")
	}
}
