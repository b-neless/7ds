package game

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
)

// The people of your place become real people as you come to know them
// (WORLD BIRTH §17, §16): a passer-by you stop and talk to steps out of the
// records with their household, into the house in the street that's
// theirs; a small child gets to know the street's children near their age,
// and their families; their houses are kept over a save, the street laid
// out the same. (Controlled: the child is made three for the playmates.)
func TestNeighboursBecomeReal(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		s := placeOf(w, p)
		return s != nil && (s.Kind == "town" || s.Kind == "city") && p.Lodging == "house"
	})
	w := g.W
	p := w.Player
	_, lp := checkBornAbroad(t, w, "house")
	m := w.liveMap(lp)
	w.peopleTheTown(m, w.Realm.S(lp.Name)) // its people out walking
	var walker *Actor
	for _, a := range w.townFolk {
		if f := w.folkIdx().byID[a.folk.who]; f != nil && !f.Live && (f.Lodging == "house" || f.Lodging == "rooms") {
			walker = a
			break
		}
	}
	if walker == nil {
		t.Fatal("nobody with a house out walking")
	}
	fronts := len(m.Facades)
	f := w.folkIdx().byID[walker.folk.who]
	a := w.meetFolk(walker)
	if a == nil || a.NPC == nil || a.NPC.Region != lp.Name || a.Name != f.Name || !f.Live {
		t.Fatal("the passer-by you talked to isn't a real person now")
	}
	if a.Map != m || dist(a.X, a.Y, walker.X, walker.Y) > 1 {
		t.Fatal("they aren't where the passer-by stood")
	}
	for _, x := range w.townFolk {
		if x == walker {
			t.Fatal("the passer-by still walking as well")
		}
	}
	h := w.liveHomeOf(a)
	if h == nil || !h.Facade || a.NPC.Home == nil || a.NPC.Home.Name != h.Name || a.NPC.Home.Map != m || len(m.Facades) != fronts-1 {
		t.Fatal("their house in the street isn't theirs")
	}
	if w.objIn(a.NPC.Home, OStove) == nil || a.NPC.Bed == nil {
		t.Fatal("nothing of theirs in it")
	}
	for _, g := range w.folkHousehold(lp.Name, f.House) {
		if b := w.actorByID(g.ID); b == nil || b.NPC == nil || b.NPC.Region != lp.Name || b.NPC.Home != a.NPC.Home {
			t.Fatalf("%s of the household isn't real too", g.Name)
		}
	}
	// the town's strays, and a household's hens laying into their own pantry
	stray := false
	for _, x := range w.Actors {
		stray = stray || x.Pet != nil && !x.Removed && x.Map == m && (x.Name == "Stray dog" || x.Name == "Stray cat")
	}
	if !stray {
		t.Fatal("no strays in the streets")
	}
	ox, oy := a.NPC.Home.Outside()
	hx, hy := tileCenter(ox, oy+1)
	hen := w.SpawnPet(m, hx, hy, PetHen, 0)
	hen.Pet.Owner, hen.Pet.FedDay = a.ID, w.Day()
	pan := w.homeStore(a)
	eggs := pan.Items[IEgg]
	for i := 0; i < 60 && pan.Items[IEgg] == eggs; i++ {
		w.layEgg(hen, 1)
	}
	if pan.Items[IEgg] == eggs {
		t.Fatal("their hen's eggs didn't go to their pantry")
	}
	hen.Removed = true
	// a village household's hens by its door (controlled: the place taken
	// for a village, the household's own roll for keeping hens)
	sv := w.Realm.S(lp.Name)
	kind := sv.Kind
	sv.Kind = "village"
	for _, lh := range lp.Homes {
		hb := w.liveHomeBld(lh)
		if hb == nil || !(lh.Means > 0 || hash01(fmt.Sprintf("hens:%d", lh.House)) < 0.5) {
			continue
		}
		w.householdAnimals(lp, lh, w.folkHousehold(lp.Name, lh.House))
		hens := 0
		for _, x := range w.pets() {
			if k := w.actorByID(x.Pet.Owner); x.Pet.Kind == PetHen && k != nil && k.NPC != nil && k.NPC.House == lh.House && x.Map == m {
				hens++
			}
		}
		if hens < 2 {
			t.Fatalf("the %s household keeps no hens by the door", lh.Family)
		}
		break
	}
	sv.Kind = kind
	// a little child and the street's children
	p.P.BornAt -= 3 * DaysPerYear * 1440 * growScale(p) // (three in a human child's years, by their own people's growing)
	homes := len(lp.Homes)
	w.playmatesDay()
	if len(lp.Homes) != homes+1 {
		t.Fatal("no family of a child near your age got to know")
	}
	me, kid := w.ageYears(p)/growScale(p), false
	for _, g := range w.folkHousehold(lp.Name, lp.Homes[len(lp.Homes)-1].House) {
		kid = kid || math.Abs(w.folkAge(g, w.dayIndex())/(adultAge(g.Race)/16)-me) <= 2.5
	}
	if !kid {
		t.Fatal("the family met has no child near your age")
	}
	// and the place's dead are buried there, by its chapel or at the edge
	// of the houses, the stone with their name on it
	var dead *Actor
	for _, g := range w.folkHousehold(lp.Name, f.House) {
		if g.ID != a.ID {
			dead = w.actorByID(g.ID)
		}
	}
	if dead == nil {
		dead = a
	}
	w.KillActor(dead, "old age", nil)
	w.addGrave(dead)
	var stone *Object
	for _, o := range m.Objects {
		if o.Kind == OGrave && o.Name == dead.Name {
			stone = o
		}
	}
	if stone == nil || len(lp.Graves) != 1 || lp.Graves[0].ID != dead.ID {
		t.Fatal("not buried in their own place")
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OGrave && o.Name == dead.Name {
			t.Fatal("buried in the valley's yard")
		}
	}
	for _, n := range w.Notices {
		if strings.Contains(n, dead.Name) {
			t.Fatalf("the valley's notice board calls them to a funeral at its chapel: %q", n)
		}
	}
	for _, c := range w.Ceremonies {
		for _, id := range c.Who {
			if id == dead.ID {
				t.Fatal("a funeral at the valley's chapel for one of the realm's dead")
			}
		}
	}
	// saved and loaded: the same houses, the same street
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
	m2 := w2.liveMap(w2.livePlace(lp.Name))
	if m2 == nil || len(m2.Facades) != len(m.Facades) {
		t.Fatal("the street isn't laid out the same")
	}
	for i, fb := range m.Facades {
		if fb2 := m2.Facades[i]; fb2.X != fb.X || fb2.Y != fb.Y || fb2.Name != fb.Name {
			t.Fatal("the street's houses moved")
		}
	}
	for _, h := range lp.Homes {
		if !h.Facade {
			continue
		}
		hb := w2.buildingNamed(h.Name)
		if hb == nil || hb.Map != m2 || hb.X != h.X || hb.Y != h.Y || hb.W != h.W {
			t.Fatalf("%s wasn't kept", h.Name)
		}
	}
	if dead != a {
		if a2 := w2.actorByID(a.ID); a2 == nil || a2.NPC.Home == nil || a2.NPC.Home.Name != h.Name {
			t.Fatal("the neighbour isn't at home after a load")
		}
	}
	kept := false
	for _, o := range m2.Objects {
		kept = kept || o.Kind == OGrave && o.Name == dead.Name && o.TX == stone.TX && o.TY == stone.TY
	}
	if !kept {
		t.Fatal("the grave wasn't there after a load")
	}
}

// The realm's people marry (WORLD BIRTH §17, §2): a grown, unmarried person
// living in a place out in the realm is matched with someone of the place
// from its records, of their people and the other sex, not kin; the one
// marrying in steps out of the records into their home, she takes the
// family's name, and the wedding is in the place's own chapel or temple
// (not the valley's). Controlled: the match is asked for on the day.
func TestTheRealmsPeopleMarry(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		s := placeOf(w, p)
		return s != nil && (s.Kind == "town" || s.Kind == "city") && p.Lodging == "house"
	})
	w := g.W
	_, lp := checkBornAbroad(t, w, "house")
	day := w.dayIndex()
	// someone free, of a household met in the street if not of yours
	var single *Actor
	find := func() {
		var all []*Actor
		for _, a := range w.Actors {
			if w.liveMarriageable(a, lp, day) {
				all = append(all, a)
			}
		}
		if len(all) > 0 {
			single = all[0]
		}
	}
	find()
	for _, f := range w.folkIdx().living(lp.Name) {
		if single != nil {
			break
		}
		if !f.Live && f.Spouse == 0 && w.folkMarriageable(f, day) && (f.Lodging == "house" || f.Lodging == "rooms") {
			w.meetHousehold(lp, f.House)
			find()
		}
	}
	if single == nil {
		t.Fatal("nobody free to marry")
	}
	b := w.liveMatch(single, lp, nil, day)
	if b == nil || b.NPC == nil || b.NPC.Region != lp.Name || !w.folkIdx().byID[b.ID].Live {
		t.Fatal("no match from the place's records")
	}
	fa, fb := w.folkIdx().byID[single.ID], w.folkIdx().byID[b.ID]
	if fa.Fem == fb.Fem || fa.Race != fb.Race || folkKin(fa, fb) || w.folkAge(fb, day) < adultAge(fb.Race) {
		t.Fatal("a match the records wouldn't make")
	}
	w.regionMarry(single, b, lp)
	if single.NPC.Spouse != b.ID || b.NPC.Spouse != single.ID || fa.Spouse != fb.ID || fb.Spouse != fa.ID {
		t.Fatal("not married, or not on record")
	}
	if fa.House != fb.House || b.NPC.Home != single.NPC.Home {
		t.Fatal("not living together")
	}
	wife, husband := single, b
	if b.NPC.Pron == "she" {
		wife, husband = b, single
	}
	if lastName(wife.Name) != lastName(husband.Name) || w.folkIdx().byID[wife.ID].Name != wife.Name {
		t.Fatal("she didn't take the family's name")
	}
	last := w.History[len(w.History)-1]
	if strings.Contains(last.Text, "Chapel of the Dawn") || !strings.Contains(last.Text, lp.Name) {
		t.Fatalf("the wedding wasn't in their own place: %q", last.Text)
	}
}

// A family living out in the realm has its own place's days out (BIRTH
// §107; WORLD BIRTH §16): on a rest day a parent takes the child round the
// place's market, for a walk out to open ground, or to sit in its temple,
// on the place's own streets (never sent to the valley's river or its
// Archive); they really go, stay a while, come home, and the child
// remembers it. (Controlled: the child is made five, the outing asked for
// until one's planned.)
func TestDaysOutInTheirOwnPlace(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		s := placeOf(w, p)
		return s != nil && (s.Kind == "town" || s.Kind == "city") && p.Lodging == "house"
	})
	w := g.W
	p := w.Player
	_, lp := checkBornAbroad(t, w, "house")
	m := w.liveMap(lp)
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	p.P.BornAt -= 5 * DaysPerYear * 1440 * growScale(p)
	for !w.IsRestDay() {
		w.Clock += 1440 // (controlled: on to the next rest day)
		p.P.BornAt += 1440
	}
	runMinutes(w, 10)
	if w.livePlaceOf(p.Map) != lp {
		t.Fatal("the child isn't at home in their place")
	}
	var o *Outing
	for i := 0; i < 60 && o == nil; i++ {
		w.Outing = nil
		w.outingPlan()
		o = w.Outing
	}
	if o == nil {
		t.Fatal("no day out planned in forty tries")
	}
	if o.Map != m.ID || o.Kind != "walk" && o.Kind != "market" && o.Kind != "temple" && o.Kind != "grandparents" {
		t.Fatalf("a day out that isn't their own place's: %s on %q", o.Kind, o.Map)
	}
	par := w.actorByID(o.Parent)
	o.Hour = w.Hour()
	par.Sleeping, par.NPC.Act = false, nil
	hx, hy := par.NPC.Home.DoorTile(0)
	x, y := tileCenter(hx, hy+1)
	w.Teleport(par, m, x, y)
	w.Teleport(p, m, x+TS, y)
	before := len(w.devOf(p).Memories)
	there := false
	for i := 0; i < 60*60*6 && w.Outing != nil; i++ {
		if dist(par.X, par.Y, p.X, p.Y) > 2*TS && par.Map == m {
			w.Teleport(p, m, par.X+TS, par.Y) // keeping up
		}
		there = there || o.Stage == 2
		w.Step(tick)
	}
	if !there || w.Outing != nil || len(w.devOf(p).Memories) <= before {
		t.Fatalf("the day out didn't happen (stage %d)", o.Stage)
	}
	if par.Map != m && w.livePlaceOf(par.Map) != lp {
		t.Fatal("the parent ended up somewhere else than their own place")
	}
}

// Out in the realm, a sign of a gift is taken to someone of the child's own
// place who knows the threads (WORLD BIRTH §18, §16; BIRTH §137-141): a
// scholar of the place with the old learning, made a real person, visited
// at home in the evening; they look, and find it. Never Mira in the valley.
// (Controlled: the child made seven with a strong gift, the sign seen by a
// parent.)
func TestAScholarLooksAtASign(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		s := placeOf(w, p)
		if s == nil || (s.Kind != "town" && s.Kind != "city") || p.Lodging != "house" {
			return false
		}
		return w.knowingScholar(&LivePlace{Name: s.Name}) != nil
	})
	w := g.W
	p := w.Player
	_, lp := checkBornAbroad(t, w, "house")
	m := w.liveMap(lp)
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	p.P.BornAt -= 7 * DaysPerYear * 1440 * growScale(p)
	p.P.Gift, p.P.Aff = giftStrong, AffGale
	seer := w.actorByID(p.P.Parents[0])
	p.P.SignSeenBy = seer.ID
	for w.IsRestDay() {
		w.Clock += 1440 // (controlled: on to a working day)
		p.P.BornAt += 1440
	}
	runMinutes(w, 10)
	w.Outing = nil
	w.outingPlan()
	o := w.Outing
	if o == nil || o.Kind != "scholar" || o.Map != m.ID || o.Parent != seer.ID {
		t.Fatal("the parent who saw it didn't plan to take the child to a scholar of their own place")
	}
	sch := w.actorByID(o.Who)
	if sch == nil || sch.NPC == nil || sch.NPC.Region != lp.Name || w.folkIdx().byID[sch.ID].Work != "scholar" || sch.Name == "Mira Venn" {
		t.Fatal("not a scholar of the place, living as themselves")
	}
	o.Hour = w.Hour()
	w.LyingIn = nil
	seer.Sleeping, seer.NPC.Act = false, nil
	hx, hy := seer.NPC.Home.DoorTile(0)
	x, y := tileCenter(hx, hy+1)
	w.Teleport(seer, m, x, y)
	w.Teleport(p, m, x+TS, y)
	for i := 0; i < 60*60*4 && w.Outing != nil && !p.P.MagicKnown; i++ {
		if dist(seer.X, seer.Y, p.X, p.Y) > 2*TS && seer.Map == m {
			w.Teleport(p, m, seer.X+TS, seer.Y)
		}
		if o.Stage == 1 && dist(seer.X, seer.Y, o.X, o.Y) < 3*TS && (sch.Map != m || dist(sch.X, sch.Y, o.X, o.Y) > 6*TS) {
			w.Teleport(sch, m, o.X+TS, o.Y) // at home of an evening, as they would be
			sch.Sleeping, sch.NPC.Act = false, nil
		}
		w.Step(tick)
	}
	if !p.P.MagicKnown {
		t.Fatalf("the scholar didn't find a strong gift (stage %d)", o.Stage)
	}
	// and teaches it, as Mira does in the valley: a modest gift woken by
	// the place's own scholar's lessons, a day apart, paid for
	if !w.knowsThreads(sch) || w.placeTeacher(lp.Name) == nil {
		t.Fatal("the scholar who looked isn't one who teaches the threads")
	}
	p.P.Gift, p.P.WakeLessons, p.P.DeepGift = giftModest, 0, false
	p.Coins = 200
	r := sch.NPC.R(p.ID)
	msg := ""
	for d := 0; d < 10 && !p.P.awake(); d++ {
		w.Clock += 1440
		msg = w.magicLesson(sch, p, r)
	}
	if !p.P.awake() || p.Coins != 200-20*lessonsToWake(giftModest) {
		t.Fatalf("lessons with the scholar: awake %v, %d coins left (%q)", p.P.awake(), p.Coins, msg)
	}
	if !strings.Contains(w.teacherWord(p), "scholar") {
		t.Fatalf("a child of %s told to go to %q", lp.Name, w.teacherWord(p))
	}
}
