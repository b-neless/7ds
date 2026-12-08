package game

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"testing"
)

// The world's lives begin anywhere a real birth happens (WORLD BIRTH §3-6,
// §20-30). These tests use controlled births (a test may limit which of
// the world's pregnancies can be chosen) to show what's mechanically
// possible; the natural spread is TestBirthsFollowThePeople.

// placeOf: a pregnancy's settlement (nil: the valley, or a camp).
func placeOf(w *World, p Pregnancy) *Settlement {
	if p.Valley {
		return nil
	}
	return w.Realm.S(p.Place)
}

// checkBornAbroad: a life begun out in the realm is the real birth of a real
// household's child, at their real home, with nothing made up.
func checkBornAbroad(t *testing.T, w *World, lodging string) (*Actor, *LivePlace) {
	t.Helper()
	p := w.Player
	if !bornInWorld(p) || w.stageOf(p) != StageNewborn {
		t.Fatal("not a newborn")
	}
	mo := w.actorByID(p.P.Parents[0])
	if mo == nil || mo.NPC == nil || mo.NPC.Region == "" {
		t.Fatal("no mother out in the realm")
	}
	lp := w.livePlace(mo.NPC.Region)
	if lp == nil || w.liveMap(lp) == nil {
		t.Fatal("her place wasn't made live")
	}
	if w.livePlaceOf(p.Map) != lp {
		t.Fatalf("born on %s, not in %s", p.Map.ID, lp.Name)
	}
	f := w.folkIdx().byID[mo.ID]
	if f == nil || !f.Live || f.Name != mo.Name || f.Born != mo.NPC.Born || f.At != lp.Name {
		t.Fatal("the mother isn't the realm's own record of her")
	}
	// her household, and only her household, are people now (and her
	// kin's, if she was round at theirs when it came: birth_away.go)
	hh := map[int]bool{}
	kin := -1
	if rec := w.Realm.Births[len(w.Realm.Births)-1]; rec.Child == p.ID && rec.Lodging == "visiting" {
		kin = w.kinHouseOf(lp, f)
	}
	for _, g := range w.folkIdx().living(lp.Name) {
		if g.House == kin {
			hh[g.ID] = true
		}
		if g.House == f.House && g.ID != p.ID {
			hh[g.ID] = true
			a := w.actorByID(g.ID)
			if a == nil || a.NPC == nil || a.NPC.Region != lp.Name || a.Name != g.Name {
				t.Fatalf("%s of the household isn't living as themselves", g.Name)
			}
		}
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Region == lp.Name && !hh[a.ID] && a.ID != p.ID {
			t.Fatalf("%s was made up for the birth", a.Name)
		}
	}
	// their home is what they had
	switch lodging {
	case "none", "camp", "road":
		if mo.NPC.Home != nil {
			t.Fatal("a family with no roof was given a house")
		}
		if mo.NPC.Bed == nil || mo.NPC.Bed.Kind != OBedroll {
			t.Fatal("no bedroll where they keep their things")
		}
	case "house", "rooms":
		h := mo.NPC.Home
		if h == nil || h.Map != w.liveMap(lp) {
			t.Fatal("no home in their place")
		}
		if want := map[string]string{"house": "house", "rooms": "rooms"}[lodging]; !strings.Contains(h.Name, want) {
			t.Fatalf("their %s is %q", lodging, h.Name)
		}
	}
	// the valley's people weren't told of a birth far away
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Region == "" && a.NPC.Rel[p.ID] != nil {
			t.Fatalf("%s in the valley knows of the baby", a.Name)
		}
	}
	return mo, lp
}

// Controlled births in different kinds of place, peoples' kingdoms,
// country and homes (WORLD BIRTH §24): a capital, a village, hill country,
// a desert town, a coast, rented rooms, and a family with no roof.
func TestBirthsAcrossTheRealm(t *testing.T) {
	cases := []struct {
		name    string
		seed    uint64
		lodging string
		ok      func(w *World, p Pregnancy) bool
	}{
		{"a capital city", 777, "", func(w *World, p Pregnancy) bool {
			s := placeOf(w, p)
			k := (*Kingdom)(nil)
			if s != nil {
				k = w.Realm.K(s.Kingdom)
			}
			return s != nil && k != nil && k.Capital == s.Name
		}},
		{"a village", 12345, "", func(w *World, p Pregnancy) bool {
			s := placeOf(w, p)
			return s != nil && (s.Kind == "village" || s.Kind == "hamlet")
		}},
		{"hill country", 99, "", func(w *World, p Pregnancy) bool {
			s := placeOf(w, p)
			return s != nil && RBiomeNames[s.Biome] == "hills"
		}},
		{"a desert settlement", 99, "", func(w *World, p Pregnancy) bool {
			s := placeOf(w, p)
			return s != nil && RBiomeNames[s.Biome] == "desert"
		}},
		{"rented rooms", 3, "rooms", func(w *World, p Pregnancy) bool {
			return placeOf(w, p) != nil && p.Lodging == "rooms"
		}},
		{"no roof of their own", 21, "none", func(w *World, p Pregnancy) bool {
			return placeOf(w, p) != nil && p.Lodging == "none"
		}},
		{"a founding's camp", 12345, "camp", func(w *World, p Pregnancy) bool {
			fd := w.founding(p.Place)
			return fd != nil && fd.Fate == ""
		}},
	}
	kingdoms := map[string]bool{}
	for _, c := range cases {
		var g *Game
		if c.lodging == "camp" {
			// a crown sends out settlers (the realm's own way of it), and a
			// child is born among them
			g = bornGameHow(t, c.seed, c.ok, func(w *World) {
				for _, k := range w.Realm.Kingdoms {
					if !k.Fallen && w.sendSettlers(k, w.dayIndex(), w.realmRand(7)) != nil {
						return
					}
				}
			})
		} else {
			g = bornGameWhere(t, c.seed, c.ok)
		}
		w := g.W
		mo, lp := checkBornAbroad(t, w, c.lodging)
		s := &lp.Facts.S
		kingdoms[s.Kingdom] = true
		t.Logf("%s: born to %s in %s (%s of %s, %s), %s", c.name, mo.Name, lp.Name, s.Kind, s.Kingdom, RBiomeNames[s.Biome], w.liveHomeOf(mo).Lodging)
		if c.lodging == "camp" && (s.Kind != "camp" || w.commonStore(lp) == nil) {
			t.Fatal("not a founding's camp, with its common store")
		}
		// and the baby's looked after there: a few hours of care
		cr := w.careOf(w.Player)
		f0 := cr.Feeds
		for i := 0; i < 60*60*8; i++ {
			g.Update()
			g.UI.reset()
		}
		if cr.Feeds == f0 {
			t.Fatalf("%s: not fed in eight hours", c.name)
		}
	}
	if len(kingdoms) < 2 {
		t.Fatal("every controlled birth fell in one kingdom")
	}
}

// Natural births follow the people (WORLD BIRTH §4, §14, §25): over many
// days of several worlds, the life chosen each day falls in each kind of
// place, home and region (the valley among them) as often as that day's
// pregnancies there would have it, and no more.
func TestBirthsFollowThePeople(t *testing.T) {
	type tally struct{ got, want float64 }
	by := map[string]*tally{}
	add := func(k string, got bool, share float64) {
		t := by[k]
		if t == nil {
			t = &tally{}
			by[k] = t
		}
		if got {
			t.got++
		}
		t.want += share
	}
	seeds := []uint64{777, 12345, 99}
	picks, eligible := 0, 0
	for _, seed := range seeds {
		w := GenerateWorld(seed)
		w.prehistBegin(30)
		for w.prehist {
			w.prehistStep(60)
		}
		w.SpawnRoster()
		w.unbornPlayer()
		for d := 0; d < 40; d++ {
			ps := w.pregnancies()
			pick := w.pickPregnancy()
			if pick == nil {
				w.preBirthDay()
				continue
			}
			picks++
			n := 0
			cnt := map[string]float64{}
			for _, p := range ps {
				if fd := w.founding(p.Place); !p.Valley && w.Realm.S(p.Place) == nil && (fd == nil || fd.Fate != "") {
					continue
				}
				n++
				cnt["kind:"+p.Kind]++
				cnt["home:"+p.Lodging]++
				cnt["kingdom:"+p.Kingdom]++
				if p.Valley {
					cnt["valley"]++
				}
			}
			eligible += n
			keys := map[string]bool{}
			for k := range cnt {
				keys[k] = true
			}
			for k := range by {
				keys[k] = true
			}
			keys["valley"] = true
			for k := range keys {
				hit := false
				switch {
				case k == "valley":
					hit = pick.Valley
				case strings.HasPrefix(k, "kind:"):
					hit = "kind:"+pick.Kind == k
				case strings.HasPrefix(k, "home:"):
					hit = "home:"+pick.Lodging == k
				case strings.HasPrefix(k, "kingdom:"):
					hit = "kingdom:"+pick.Kingdom == k
				}
				add(k, hit, cnt[k]/float64(n))
			}
			w.preBirthDay()
		}
	}
	if picks < 100 {
		t.Fatalf("only %d births chosen", picks)
	}
	var keys []string
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		tl := by[k]
		// within four standard deviations of what the people would give
		p := tl.want / float64(picks)
		sd := math.Sqrt(float64(picks) * p * (1 - p))
		t.Logf("%-28s chosen %3.0f, expected %6.1f (±%.1f)", k, tl.got, tl.want, sd)
		if math.Abs(tl.got-tl.want) > 4*sd+2 {
			t.Fatalf("%s: chosen %.0f times, its pregnancies would give %.1f", k, tl.got, tl.want)
		}
	}
	t.Logf("%d worlds, %d births chosen from %d eligible pregnancies (counted day by day)", len(seeds), picks, eligible)
}

// heldBirth: a world made and lived until a realm mother's pregnancy is
// chosen (one the test allows), stopped before her time comes.
func heldBirth(t *testing.T, seed uint64, only func(w *World, p Pregnancy) bool) (*Game, *BirthLoading, *Folk) {
	t.Helper()
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	m := &BirthLoading{seed: seed, years: 30, only: only}
	g.UI.open(m)
	for i := 0; i < 400000 && m.stage < 4; i++ {
		m.step(g)
	}
	f := m.w.heldFolk()
	if f == nil {
		t.Fatal("no birth on the way")
	}
	return g, m, f
}

// finishBirth: the world goes on to the birth.
func finishBirth(t *testing.T, g *Game, m *BirthLoading) {
	t.Helper()
	for i := 0; i < 400000 && g.State != StPlay; i++ {
		if m.step(g) {
			break
		}
	}
	if g.State != StPlay {
		t.Fatal("the birth never came")
	}
}

// moveHousehold: the realm's own move of a household (as its economy and
// its foundings move them) to another place, by a test's choice of where.
func moveHousehold(w *World, f *Folk, to string) {
	var hh []*Folk
	for _, g := range w.folkIdx().living(f.At) {
		if g.House == f.House {
			hh = append(hh, g)
		}
	}
	w.folkMoveHousehold(hh, to)
}

// A household that moves before the birth and gets there in time has the
// child where it went (WORLD BIRTH §5, §26): not sent back home for it.
func TestTheBirthIsWhereSheIs(t *testing.T) {
	g, m, f := heldBirth(t, 12345, func(w *World, p Pregnancy) bool {
		return placeOf(w, p) != nil && p.Due >= w.dayIndex()+4 // due in a few days: time to move
	})
	w := m.w
	from := f.At
	var to *Settlement
	for _, s := range w.Realm.Settlements {
		if s.Name != from && !s.Home && !s.Abandoned && w.roadDays(from, s.Name) <= f.Due-w.dayIndex()-2 {
			to = s
			break
		}
	}
	if to == nil {
		t.Skip("nowhere near enough to move to")
	}
	name, born := f.Name, f.Born
	moveHousehold(w, f, to.Name)
	if !onTheRoad(f.At) || f.To != to.Name {
		t.Fatal("the household didn't take the road")
	}
	finishBirth(t, g, m)
	w = g.W
	mo, lp := checkBornAbroad(t, w, "")
	if lp.Name != to.Name || lp.Name == from {
		t.Fatalf("born in %s, not %s where she'd gone (from %s)", lp.Name, to.Name, from)
	}
	if mo.Name != name || mo.NPC.Born != born {
		t.Fatal("not the same woman")
	}
	if w.livePlace(from) != nil {
		t.Fatal("the place she'd left was made live")
	}
}

// A household on a long road when her time comes has the child on the road
// (WORLD BIRTH §4, §5, §7, §26): by their cart, at their camp, in the
// country the road runs through; then the journey goes on, and they arrive
// where they were going, as themselves, the baby with them.
func TestABirthOnTheRoad(t *testing.T) {
	g, m, f := heldBirth(t, 99, func(w *World, p Pregnancy) bool {
		return placeOf(w, p) != nil && p.Due >= w.dayIndex()+2 && p.Due <= w.dayIndex()+4
	})
	w := m.w
	from := f.At
	var to *Settlement
	for _, s := range w.Realm.Settlements {
		if s.Name != from && !s.Home && !s.Abandoned && w.roadDays(from, s.Name) >= f.Due-w.dayIndex()+3 {
			to = s
			break
		}
	}
	if to == nil {
		t.Skip("nowhere far enough")
	}
	name := f.Name
	moveHousehold(w, f, to.Name)
	arrive := f.Arr
	finishBirth(t, g, m)
	w = g.W
	mo, lp := checkBornAbroad(t, w, "road")
	if lp.Facts.S.Kind != "road" || lp.Name != roadName(from, to.Name) || mo.Name != name {
		t.Fatalf("born at %s (%s), not on the road from %s to %s", lp.Name, lp.Facts.S.Kind, from, to.Name)
	}
	if mo.NPC.Bed == nil || mo.NPC.Bed.Kind != OBedroll {
		t.Fatal("no bedroll by the road")
	}
	cart := false
	for _, o := range w.liveMap(lp).Objects {
		cart = cart || o.Name == "Their cart"
	}
	if !cart {
		t.Fatal("no cart")
	}
	rec := w.Realm.Births[len(w.Realm.Births)-1]
	if rec.Child != w.Player.ID || rec.Place != lp.Name || rec.Settled {
		t.Fatalf("the birth isn't recorded on the road: %+v", rec)
	}
	// saved and loaded on the road (FIXES §101: travelling): the same road,
	// the cart, the family's way on, nobody twice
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
	if l2 := w2.livePlaceOf(w2.Player.Map); l2 == nil || l2.Name != lp.Name {
		t.Fatal("not on the road after a load")
	}
	cart2 := false
	for _, o := range w2.liveMap(w2.livePlace(lp.Name)).Objects {
		cart2 = cart2 || o.Name == "Their cart"
	}
	if f2 := w2.folkIdx().byID[mo.ID]; !cart2 || f2 == nil || f2.To != to.Name || f2.Arr != arrive {
		t.Fatal("the road or the family's way on wasn't kept")
	}
	ids := map[int]bool{}
	for _, a := range w2.Actors {
		if a.Removed {
			continue
		}
		if ids[a.ID] {
			t.Fatalf("%s twice after a load", a.Name)
		}
		ids[a.ID] = true
	}
	// the days on the road, and the arrival
	for w.dayIndex() <= arrive {
		runMinutes(w, 360)
	}
	runMinutes(w, 60)
	p := w.Player
	mo = w.actorByID(mo.ID)
	if regionOf(mo) != to.Name || w.livePlaceOf(mo.Map) == nil || w.livePlaceOf(mo.Map).Name != to.Name {
		t.Fatalf("the mother didn't arrive: %s on %s", regionOf(mo), mo.Map.ID)
	}
	if lpp := w.livePlaceOf(p.Map); lpp == nil || lpp.Name != to.Name {
		t.Fatalf("the baby didn't come with them: %s", p.Map.ID)
	}
	if w.livePlace(lp.Name) != nil {
		t.Fatal("the road is still lived in")
	}
	if ff := w.folkIdx().byID[mo.ID]; ff == nil || ff.At != to.Name || ff.To != "" {
		t.Fatal("the records don't have her arrived")
	}
}

// Born out in the realm, saved and loaded (WORLD BIRTH §28, §29): the same
// place laid out the same, the same people in the same home, you where
// you were; nothing reset, nothing moved to the valley.
func TestABirthAbroadSavesAndLoads(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool { return placeOf(w, p) != nil && p.Lodging == "house" })
	w := g.W
	p := w.Player
	mo, lp := checkBornAbroad(t, w, "house")
	// a while of life first
	for i := 0; i < 60*60*3; i++ {
		g.Update()
		g.UI.reset()
	}
	home := mo.NPC.Home
	pan := w.pantryOf(home)
	pan.Items[IHoney] = 2 // something of theirs that wasn't there to begin with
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
	p2 := w2.Player
	if p2.ID != p.ID || p2.P.Parents != p.P.Parents || p2.P.BornAt != p.P.BornAt {
		t.Fatal("not the same baby")
	}
	if p2.Map == nil || p2.Map.ID != p.Map.ID || math.Abs(p2.X-p.X) > 1 && p2.CarriedBy == nil {
		t.Fatalf("not where they were: %v", p2.Map.ID)
	}
	mo2 := w2.actorByID(mo.ID)
	if mo2 == nil || mo2.NPC.Region != lp.Name || mo2.NPC.Home == nil || mo2.NPC.Home.Name != home.Name {
		t.Fatal("the mother isn't at home in the same place")
	}
	h2 := mo2.NPC.Home
	if h2.X != home.X || h2.Y != home.Y || h2.W != home.W || h2.H != home.H {
		t.Fatal("the house moved")
	}
	if pan2 := w2.pantryOf(h2); pan2 == nil || pan2.Items[IHoney] != 2 {
		t.Fatal("what was in the house wasn't kept")
	}
	if mo2.NPC.Bed == nil || mo2.NPC.Bed.Bld != h2.ID {
		t.Fatal("no bed of her own")
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Region == lp.Name {
			b := w2.actorByID(a.ID)
			if b == nil || b.NPC.Region != lp.Name || b.Name != a.Name || b.NPC.Home != nil && b.NPC.Home.Name != a.NPC.Home.Name {
				t.Fatalf("%s didn't come back the same", a.Name)
			}
		}
	}
	if w2.liveMap(w2.livePlace(lp.Name)) == nil || len(w2.Live) != len(w.Live) {
		t.Fatal("the place wasn't laid out again")
	}
	// and life goes on there
	for i := 0; i < 60*60*2; i++ {
		g2.Update()
		g2.UI.reset()
	}
	if p2.Map.Town != lp.Name || mo2.Map.Town != lp.Name {
		t.Fatal("someone left for the valley")
	}
}

// A family abroad lives its own days (WORLD BIRTH §8, §17): to work and
// home with pay, food bought with it, meals at home; none of them off to
// the valley's chapel, tavern or fairs.
func TestAFamilyAbroadLivesItsDays(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool { return placeOf(w, p) != nil && p.Lodging == "house" })
	w := g.W
	_, lp := checkBornAbroad(t, w, "house")
	worked, ate, bought := map[int]bool{}, map[int]bool{}, map[int]bool{}
	coins0 := map[int]int{}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Region == lp.Name {
			coins0[a.ID] = a.Coins
		}
	}
	for i := 0; i < 60*60*30; i++ {
		g.Update()
		g.UI.reset()
		if i%120 != 0 {
			continue
		}
		for _, a := range w.Actors {
			n := a.NPC
			if n == nil || n.Region != lp.Name || n.Act == nil {
				continue
			}
			if a.Map.Town != lp.Name {
				t.Fatalf("%s went off to %s", a.Name, a.Map.ID)
			}
			switch n.Act.Kind {
			case ActWork:
				worked[a.ID] = true
			case ActEat:
				ate[a.ID] = true
			case ActShop:
				bought[a.ID] = true
			}
		}
	}
	adults := 0
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Region != lp.Name || a.NPC.Dead || isChild(a) {
			continue
		}
		adults++
		if !ate[a.ID] {
			t.Fatalf("%s never ate in a day and a quarter", a.Name)
		}
	}
	if adults == 0 || len(worked) == 0 {
		t.Fatal("nobody went to work")
	}
	t.Logf("%d grown, %d worked, %d ate, %d went to buy food", adults, len(worked), len(ate), len(bought))
}

// The title shows the world, not a starting valley (WORLD BIRTH §12, §30):
// no valley named as the game's place, no region to choose, and its
// scenery more than one kind of place (none of it anyone's birthplace).
func TestTheTitleIsTheWorld(t *testing.T) {
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	g.toTitle()
	tm := &TitleMenu{}
	tm.Update(g)
	for _, it := range tm.l.items {
		l := strings.ToLower(it)
		if strings.Contains(l, "valley") || strings.Contains(l, "region") || strings.Contains(l, "start") {
			t.Fatalf("the title offers %q", it)
		}
	}
	for _, k := range worldOptions {
		if strings.Contains(worldOptionDesc[k], "beyond the valley") {
			t.Fatalf("%s still measures the world from the valley", k)
		}
	}
	towns := 0
	for _, m := range g.menuViews {
		if m.Town != "" {
			towns++
		}
	}
	if towns < 2 {
		t.Fatalf("the title shows %d places besides the valley", towns)
	}
	lines := (&BirthLoading{stage: 3}).drawLines(nil)
	for _, l := range lines {
		if strings.Contains(strings.ToLower(l), "valley") {
			t.Fatalf("making the world still speaks of the valley: %q", l)
		}
	}
	_ = fmt.Sprint
}

// The place a life begins in wasn't walked before (WORLD BIRTH §28): made
// live for the birth, its people are as the realm had them that morning
// (names, ages, parents, marriages, work, homes), no one is added to it
// but the child, and it's laid out from the place as it stood.
func TestTheirPlaceIsAsItWas(t *testing.T) {
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	m := &BirthLoading{seed: 99, years: 30, only: func(w *World, p Pregnancy) bool { return placeOf(w, p) != nil }}
	g.UI.open(m)
	for i := 0; i < 400000 && m.stage < 5; i++ {
		m.step(g)
	}
	w := m.w
	f := w.heldFolk()
	if f == nil {
		t.Fatal("no birth on the way")
	}
	place := f.At
	if w.livePlace(place) != nil || w.Maps[liveID(place)] != nil {
		t.Fatal("her place was walked before the birth")
	}
	type rec struct {
		name          string
		born, spouse  int
		parents       [2]int
		work, lodging string
	}
	before := map[int]rec{}
	for _, g := range w.folkIdx().living(place) {
		if g.House == f.House {
			before[g.ID] = rec{g.Name, g.Born, g.Spouse, g.Parents, g.Work, g.Lodging}
		}
	}
	pop := len(w.folkIdx().living(place))
	s := w.Realm.S(place)
	kind, prosper := s.Kind, s.Prosper
	for i := 0; i < 400000 && g.State != StPlay; i++ {
		if m.step(g) {
			break
		}
	}
	w = g.W
	checkBornAbroad(t, w, "")
	for id, r := range before {
		a := w.actorByID(id)
		if a == nil || a.NPC == nil {
			t.Fatalf("%s isn't living", r.name)
		}
		n := a.NPC
		if a.Name != r.name || n.Born != r.born || n.Spouse != r.spouse || n.Parents != r.parents || n.Occupation != r.work || w.liveHomeOf(a).Lodging != lodgingOrNone(r.lodging) {
			t.Fatalf("%s isn't as the realm had them: %+v", r.name, r)
		}
	}
	if got := len(w.folkIdx().living(place)); got != pop {
		t.Fatalf("the place had %d people, now %d: someone was made up", pop, got)
	}
	lp := w.livePlace(place)
	if lp.Facts.S.Kind != kind || lp.Facts.S.Prosper != prosper {
		t.Fatal("the place wasn't laid out as it stood")
	}
	// grandparents the records know of are on the family tree, by name,
	// though they aren't living near
	inTree := map[int]bool{}
	for _, row := range w.familyTree(w.Player) {
		for _, n := range row {
			inTree[n.id] = n.a != nil || n.f != nil
		}
	}
	for _, pid := range w.Player.P.Parents {
		if par := w.actorByID(pid); par != nil {
			for _, gp := range par.NPC.Parents {
				if gp != 0 && w.folkIdx().byID[gp] != nil && !inTree[gp] {
					t.Fatalf("a grandparent in the records (%d) isn't on the tree", gp)
				}
			}
		}
	}
	// the next day the realm counts the child among its people
	runMinutes(w, 1440)
	if c := w.folkIdx().byID[w.Player.ID]; c == nil || c.At != place || !c.Live || c.Parents != w.Player.P.Parents {
		t.Fatal("the child isn't one of the place's people")
	}
}

func lodgingOrNone(l string) string {
	if l == "" || l == "camp" {
		return "none"
	}
	return l
}

// SIN sees the whole world's births and can go to anyone in it (WORLD
// BIRTH §23); ordinary play doesn't (the registry is only SIN's).
func TestSinSeesTheWorldsBirths(t *testing.T) {
	g := bornGameWhere(t, 12345, func(w *World, p Pregnancy) bool { return placeOf(w, p) != nil })
	w := g.W
	out := sin(t, g, "births")
	if !strings.Contains(out, "Pregnancies in the world now") || !strings.Contains(out, "by kingdom") || !strings.Contains(out, "Next due") || !strings.Contains(out, "faring:") {
		t.Fatalf("births: %s", out)
	}
	for _, p := range w.pregnancies() {
		if p.Health == "" {
			t.Fatal("a pregnancy with nothing said of how she's faring")
		}
		if f := w.folkIdx().byID[p.Mother]; f != nil && f.To != "" && !strings.Contains(p.Health, "on the road") && p.Lodging == "road" {
			t.Fatal("a mother on the road said to be faring as if at home")
		}
	}
	if out := sin(t, g, "world"); !strings.Contains(out, "Travelling now:") || !strings.Contains(out, "on the road,") {
		t.Fatalf("world: %s", out)
	}
	if out := sin(t, g, "live"); !strings.Contains(out, w.livePlace(w.actorByID(w.Player.P.Parents[0]).NPC.Region).Name) {
		t.Fatalf("live: %s", out)
	}
	// someone in another place, by name
	var f *Folk
	here := regionOf(w.actorByID(w.Player.P.Parents[0]))
	for _, g := range w.Folk {
		if g.Died == 0 && !g.Live && g.At != here && w.Realm.S(g.At) != nil {
			f = g
			break
		}
	}
	out = sin(t, g, "realm person "+f.Name)
	if !strings.Contains(out, "Teleported") {
		t.Fatalf("realm person: %s", out)
	}
	a := w.actorByID(f.ID)
	if a == nil || w.Player.Map != a.Map || regionOf(a) != f.At {
		t.Fatal("not taken to them, living as themselves")
	}
}

// A child doesn't know where they were born, or the world (WORLD BIRTH
// §19): nothing at first; home by about three; then, growing up, what
// their own place knows of the world (not the valley's, and never all of
// it); and anywhere they've been.
func TestAChildLearnsTheWorld(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool { return placeOf(w, p) != nil })
	w := g.W
	p := w.Player
	home := w.Realm.S(w.playerHome())
	if home == nil || home.Home {
		t.Fatal("not born out in the realm")
	}
	known := func() int {
		n := 0
		for _, s := range w.Realm.Settlements {
			if w.playerKnowsPlace(s) {
				n++
			}
		}
		return n
	}
	if known() != 0 || w.whereLabel(p) == home.Name {
		t.Fatal("a newborn knows where they are")
	}
	age := func(y float64) {
		p.P.BornAt = w.absMinute() - y*DaysPerYear*1440*growScale(p)
	}
	age(4)
	if !w.playerKnowsPlace(home) || known() != 1 {
		t.Fatalf("at four: knows home %v, %d places", w.playerKnowsPlace(home), known())
	}
	age(12)
	n := known()
	if n < 2 || n >= len(w.Realm.Settlements) {
		t.Fatalf("at twelve knows %d of %d places", n, len(w.Realm.Settlements))
	}
	if valley := w.Realm.Home(); valley != nil && w.playerKnowsPlace(valley) && abs(valley.X-home.X)+abs(valley.Y-home.Y) > 8 && valley.Kind != "city" && valley.Kingdom != home.Kingdom {
		t.Fatal("knows the valley's village from the far side of the realm")
	}
	// somewhere they've been
	for _, s := range w.Realm.Settlements {
		if !w.playerKnowsPlace(s) && !s.Abandoned {
			if p.P.Visited == nil {
				p.P.Visited = map[string]int{}
			}
			p.P.Visited[s.Name] = w.dayIndex()
			if !w.playerKnowsPlace(s) {
				t.Fatal("doesn't know a place they've been to")
			}
			break
		}
	}
	// the map says whose knowledge it is
	if !strings.Contains(w.realmMapNote(), "your own place") {
		t.Fatalf("the realm map's note: %q", w.realmMapNote())
	}
}

// Schooling where there is any (WORLD BIRTH §16, §17): a child of a town
// with a faith's school goes to lessons there (and a strict parent hears
// if they don't); a child of a place without one isn't scolded for missing
// lessons that don't exist.
func TestLessonsWhereThereAreAny(t *testing.T) {
	school := func(w *World, place string) bool {
		for _, h := range w.Realm.FaithHouses {
			if h.Where == place && h.Kind == "school" && h.Closed == 0 {
				return true
			}
		}
		return false
	}
	for _, withSchool := range []bool{true, false} {
		g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
			return placeOf(w, p) != nil && p.Lodging == "house" && school(w, p.Place) == withSchool
		})
		w := g.W
		p := w.Player
		if p.CarriedBy != nil {
			p.CarriedBy.CarryingActor = nil
			p.CarriedBy, p.Cuddled = nil, false
		}
		p.P.BornAt -= 8 * DaysPerYear * 1440 * growScale(p)
		p.P.Age = w.ageYears(p)
		has, who := w.schoolFor(p)
		if has != withSchool {
			t.Fatalf("school %v, but the place has one: %v", has, withSchool)
		}
		if !withSchool {
			for w.IsRestDay() || w.Hour() < 11 || w.Hour() > 11.05 {
				w.Step(tick)
			}
			p.P.TruantDay = 0
			for _, pa := range w.playerParents() {
				pa.NPC.Tr.Diligent, pa.NPC.Tr.Pious, pa.NPC.Tr.Temper = 1, 1, 1 // as strict as parents come
			}
			w.childTick()
			for _, m := range w.pendingMsgs {
				if strings.Contains(m[1], "lessons") {
					t.Fatalf("scolded for lessons there aren't: %q", m[1])
				}
			}
			continue
		}
		// the school's door: lessons, from the faith's brothers
		m := w.liveMap(w.familyPlace(p))
		var door *Object
		for _, o := range m.Objects {
			if strings.HasPrefix(o.Town, "faith:") {
				var i int
				fmt.Sscanf(o.Town, "faith:%d", &i)
				if w.Realm.FaithHouses[i].Kind == "school" {
					door = o
				}
			}
		}
		if door == nil {
			t.Fatal("no school in the streets")
		}
		if got := w.UseTown(p, door); got != "#lessons" {
			t.Fatalf("at the school's door: %q", got)
		}
		for w.IsRestDay() || w.Hour() < 8.5 || w.Hour() > 9 {
			w.Step(tick)
		}
		if msg := g.SitLessons(); msg != "#close" {
			t.Fatalf("lessons: %q", msg)
		}
		if p.P.SchoolDay != w.dayIndex()+1 || !strings.HasPrefix(who, "the ") {
			t.Fatalf("not at lessons with %s", who)
		}
	}
}

// Kingdoms have their own ways (WORLD BIRTH §18): how they build, dress,
// name their children, greet a stranger and carry their babies, from the
// country they grew in and how they're ruled; a town of one is unlike a
// town of another.
func TestKingdomsHaveTheirOwnWays(t *testing.T) {
	var w *World
	var g *Game
	fams := map[string]*Kingdom{}
	for _, seed := range []uint64{777, 12345, 99, 3} {
		g = NewGame(DefaultSettings(), t.TempDir(), nil)
		g.StartNew("Look", NewPlayerData(), seed)
		w = g.W
		w.worldCensus()
		fams = map[string]*Kingdom{}
		for _, k := range w.Realm.Kingdoms {
			if !k.Fallen && w.Realm.S(k.Capital) != nil {
				fams[w.cultureOf(k.Name).Family] = k
			}
		}
		if len(fams) >= 3 {
			break
		}
	}
	if len(fams) < 3 {
		t.Fatalf("only %d kinds of country among the kingdoms", len(fams))
	}
	seen := map[string]bool{}
	for fam, k := range fams {
		c := w.cultureOf(k.Name)
		key := fmt.Sprint(c.Wall, c.Roof, c.Robes, c.Cloaks, c.Greet, c.Carry, c.Staple)
		if seen[key] {
			t.Fatalf("%s's ways are another's (%s)", k.Name, fam)
		}
		seen[key] = true
		// its own food, eaten and bought there (staples.go)
		if seen["food:"+Items[c.Staple].Name] || Items[c.Staple].Food <= 0 {
			t.Fatalf("%s eats what another country eats (%s)", k.Name, Items[c.Staple].Name)
		}
		seen["food:"+Items[c.Staple].Name] = true
		if lp := (&LivePlace{Name: k.Capital, Facts: w.townFacts(w.Realm.S(k.Capital))}); c.CoSleep {
			if h := w.newLiveHome(lp, []*Folk{{ID: -5, House: -5, Fem: true, Born: w.dayIndex() - 30, Due: w.dayIndex() + 3, Lodging: "house"}}); h.Cradle {
				t.Fatalf("%s readies a cradle where babies sleep in with their mothers", k.Name)
			}
		}
		if lp := (&LivePlace{Name: k.Capital, Facts: w.townFacts(w.Realm.S(k.Capital))}); w.stapleOf(lp) != c.Staple || w.stapleprice(lp, c.Staple) < 2 {
			t.Fatalf("%s's market doesn't sell its own food", k.Capital)
		}
		// its towns are built its way
		s := w.Realm.S(k.Capital)
		m := w.layTown(w.townFacts(s), "test:"+s.Name, true, nil)
		houses, its := 0, 0
		for _, b := range m.Facades {
			if b.Kind == BHouse {
				houses++
				if b.Style.Wall == c.Wall && b.Style.Roof == c.Roof || s.Kind == "city" && b.Style.Wall == 1 {
					its++ // (a city's better houses are stone, whatever its ways)
				}
			}
		}
		if houses == 0 || its < houses*3/4 {
			t.Fatalf("%s: %d of %d houses built its way", s.Name, its, houses)
		}
		// its people dress and are named its way
		for _, f := range w.folkIdx().living(s.Name) {
			if w.folkAge(f, w.dayIndex()) < adultAge(f.Race)+1 {
				continue
			}
			l := w.folkLook(f, w.dayIndex())
			if c.Robes && l.Top != TopRobe {
				t.Fatalf("%s of %s isn't in a robe", f.Name, s.Name)
			}
			hasCol := false
			for _, col := range c.Dress {
				hasCol = hasCol || l.C1 == col
			}
			if !hasCol {
				t.Fatalf("%s of %s isn't in the kingdom's colours", f.Name, s.Name)
			}
			if snd, ok := nameSounds[fam]; ok && f.BornAt == s.Name {
				first := strings.SplitN(f.Name, " ", 2)[0]
				ok := false
				for _, st := range snd[0] {
					ok = ok || strings.HasPrefix(first, st)
				}
				if !ok {
					t.Fatalf("%s, born in %s, hasn't a %s name", f.Name, s.Name, fam)
				}
			}
			break
		}
	}
}
