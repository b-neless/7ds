package game

import (
	"encoding/json"
	"testing"
)

// Families who explore (WORLD BIRTH §10, §7): in the realm as it runs, a
// few households in the towns live by exploring; they set out for a site in
// the wild, camp there some days and come home, still counted as their
// town's people while away.
func TestExplorersSetOutAndComeHome(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.worldCensus()
	explorers := 0
	for _, f := range w.Folk {
		if f.Died == 0 && f.Work == "adventurer" {
			explorers++
		}
	}
	if explorers == 0 {
		t.Fatal("nobody in the realm lives by exploring")
	}
	camped := map[int]string{}
	for d := 1; d <= 3*DaysPerYear; d++ {
		w.Clock += 1440 // (the realm's days, one by one: the valley's own life aside)
		w.realmDayAt(w.dayIndex())
		ix := w.folkIdx()
		for _, s := range w.Realm.Settlements {
			if !s.Home && !s.Abandoned && ix.live[s.Name]+ix.incoming[s.Name]+w.explorersAway()[s.Name] != s.Pop {
				t.Fatalf("day %d: %s counts %d but has %d people, %d on the way and %d away exploring", d, s.Name, s.Pop, ix.live[s.Name], ix.incoming[s.Name], w.explorersAway()[s.Name])
			}
		}
		for _, f := range w.Folk {
			if f.Died == 0 && wildCamp(f.At) {
				if f.Ret == "" || f.Lodging != "camp" || w.siteOfCamp(f.At) == nil {
					t.Fatalf("%s at %s with no home to go back to (%q, %s)", f.Name, f.At, f.Ret, f.Lodging)
				}
				camped[f.ID] = f.Ret
			}
		}
	}
	if len(camped) == 0 {
		t.Fatal("no explorers camped out in the wild in three years")
	}
	home := 0
	for id, ret := range camped {
		f := w.folkIdx().byID[id]
		if f != nil && f.Died == 0 && f.At == ret && f.Ret == "" && f.Keep == "" && f.Lodging != "camp" {
			home++
		}
	}
	if home == 0 {
		t.Fatal("no explorer ever came home")
	}
}

// A child born at their family's camp in the wild (WORLD BIRTH §10, §24).
// Controlled: a town household due in a few days is sent out exploring by
// the realm's own setting-out (folkSetOut) to a site they can reach first.
// The birth comes at the camp, not back in town; there's their tent and
// fire and what they came to see, and when their days there are up they
// take the road home, the baby with them, to the house they left.
func TestABirthInTheWild(t *testing.T) {
	reach := func(w *World, s *Settlement, due int) *Site {
		for _, st := range w.sites() {
			rd := w.roadDays(s.Name, "the camp at "+st.Name)
			if abs(st.X-s.X)+abs(st.Y-s.Y) <= 25 && due >= w.dayIndex()+rd+1 && due <= w.dayIndex()+rd+3 {
				return st
			}
		}
		return nil
	}
	g, m, f := heldBirth(t, 4242, func(w *World, p Pregnancy) bool {
		s := placeOf(w, p)
		return s != nil && (s.Kind == "town" || s.Kind == "city") && (p.Lodging == "house" || p.Lodging == "rooms") && reach(w, s, p.Due) != nil
	})
	w := m.w
	home := f.At
	st := reach(w, w.Realm.S(home), f.Due)
	if st == nil {
		t.Fatal("the site out of reach after all")
	}
	keep := f.Lodging
	w.folkSetOut(w.folkHousehold(home, f.House), home, st)
	camp := "the camp at " + st.Name
	finishBirth(t, g, m)
	w = g.W
	mo, lp := checkBornAbroad(t, w, "camp")
	if lp.Facts.S.Kind != "wild" || lp.Name != camp {
		t.Fatalf("born at %s (%s), not at %s", lp.Name, lp.Facts.S.Kind, camp)
	}
	tent, sight := false, false
	for _, o := range w.liveMap(lp).Objects {
		tent = tent || o.Name == "Their tent"
		sight = sight || o.Name == capFirst(st.Name)
	}
	if !tent || !sight {
		t.Fatalf("the camp has no tent (%v) or nothing of %s (%v)", tent, st.Name, sight)
	}
	rec := w.Realm.Births[len(w.Realm.Births)-1]
	if rec.Child != w.Player.ID || rec.Place != camp || rec.Settled {
		t.Fatalf("the birth isn't recorded at the camp: %+v", rec)
	}
	// saved and loaded there: the same camp, the same way home
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(sd)
	var sd2 SaveData
	if err := json.Unmarshal(b, &sd2); err != nil {
		t.Fatal(err)
	}
	g2 := NewGame(DefaultSettings(), t.TempDir(), nil)
	if err := g2.loadSave(&sd2); err != nil {
		t.Fatal(err)
	}
	w2 := g2.W
	lp2 := w2.livePlace(camp)
	if lp2 == nil || w2.liveMap(lp2) == nil || w2.livePlaceOf(w2.Player.Map) != lp2 {
		t.Fatal("the camp wasn't there after a load, or you weren't in it")
	}
	tent2 := false
	for _, o := range w2.liveMap(lp2).Objects {
		tent2 = tent2 || o.Name == "Their tent"
	}
	if f2 := w2.folkIdx().byID[mo.ID]; !tent2 || f2 == nil || f2.Ret != home || f2.Keep != keep || f2.Arr == 0 {
		t.Fatal("the camp or their way home wasn't kept")
	}
	// their days at the camp, the road, and home
	ff := w.folkIdx().byID[mo.ID]
	for i := 0; i < 200 && regionOf(w.actorByID(mo.ID)) != home; i++ {
		runMinutes(w, 360)
	}
	mo = w.actorByID(mo.ID)
	if regionOf(mo) != home || w.livePlaceOf(mo.Map) == nil || w.livePlaceOf(mo.Map).Name != home {
		t.Fatalf("the family never came home: %s", regionOf(mo))
	}
	if lpp := w.livePlaceOf(w.Player.Map); lpp == nil || lpp.Name != home {
		t.Fatalf("the baby didn't come home with them: %s", w.Player.Map.ID)
	}
	if mo.NPC.Home == nil || mo.NPC.Home.Map != w.liveMap(w.livePlace(home)) {
		t.Fatal("not back in the home they left")
	}
	if w.livePlace(camp) != nil || w.livePlace(roadName(camp, home)) != nil {
		t.Fatal("the camp or the road is still lived in")
	}
	if ff.At != home || ff.Ret != "" || ff.Keep != "" || ff.Lodging != keep {
		t.Fatalf("the records don't have her home: at %s, back to %q, lodging %s", ff.At, ff.Ret, ff.Lodging)
	}
	if b := w.folkIdx().byID[w.Player.ID]; b == nil || b.At != home || b.BornAt != camp {
		t.Fatal("the records don't have you home, born at the camp")
	}
}

// A family living as itself who explore set out from their town (WORLD
// BIRTH §10): their house is kept for them; you, a baby, are carried along
// the road to their camp, live their days there, and come home with them to
// the same house. Controlled: they set out on a day the test chooses, by the
// realm's own setting-out for a household living as itself (liveSetOut).
func TestAFamilyGoesExploring(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		s := placeOf(w, p)
		if s == nil || s.Kind != "town" && s.Kind != "city" || p.Lodging != "house" {
			return false
		}
		for _, st := range w.sites() {
			if abs(st.X-s.X)+abs(st.Y-s.Y) <= 25 {
				return true
			}
		}
		return false
	})
	w := g.W
	mo, lp := checkBornAbroad(t, w, "house")
	house := mo.NPC.Home
	h := w.liveHomeOf(mo)
	st := w.siteFor(w.Realm.S(lp.Name), h.House, w.dayIndex())
	if st == nil {
		t.Fatal("nowhere in reach after all")
	}
	runMinutes(w, 60*24*2) // a couple of days at home first
	w.liveSetOut(lp, h, st)
	camp := "the camp at " + st.Name
	baby := func(where string) {
		t.Helper()
		if l := w.livePlaceOf(w.Player.Map); l == nil || l.Name != where {
			t.Fatalf("the baby isn't with them at %s: on %s", where, w.Player.Map.ID)
		}
	}
	if r := regionOf(mo); r != roadName(lp.Name, camp) && r != camp {
		t.Fatalf("they didn't set out: %s", r)
	}
	baby(regionOf(mo))
	if mo.NPC.Home != nil {
		t.Fatal("still living in the house out on the road")
	}
	if ff := w.folkIdx().byID[mo.ID]; ff == nil || ff.Ret != lp.Name {
		t.Fatal("the records don't have them coming home")
	}
	for i := 0; i < 100 && regionOf(mo) != camp; i++ {
		runMinutes(w, 360)
	}
	if regionOf(mo) != camp {
		t.Fatalf("they never reached their camp: %s", regionOf(mo))
	}
	baby(camp)
	if mo.NPC.Bed == nil || mo.NPC.Bed.Kind != OBedroll {
		t.Fatal("no bedroll at the camp")
	}
	for i := 0; i < 200 && regionOf(mo) != lp.Name; i++ {
		runMinutes(w, 360)
	}
	if regionOf(mo) != lp.Name || mo.NPC.Home != house {
		t.Fatalf("not home in the house they left: %s", regionOf(mo))
	}
	baby(lp.Name)
	if w.livePlace(camp) != nil {
		t.Fatal("the camp is still lived in")
	}
}
