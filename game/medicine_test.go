package game

import (
	"strings"
	"testing"
)

// LIFE §91: the troubles people get, each with its own nature.
func TestIllnessKinds(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if len(IllnessNames) != len(illnessDefs) || IllnessNames[IllMarsh] != "the marsh fever" {
		t.Fatalf("illness names: %v", IllnessNames)
	}
	elsie := w.ByName["Elsie Ironvale"]
	var plain *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Home != nil && a != elsie && !isHealer(a) {
			plain = a
			break
		}
	}
	// hay fever: mild, up and about, and nobody catches it from you
	if !w.Sicken(plain, IllHayFever, "the spring flowers") || plain.NPC.Sick.bedridden() {
		t.Fatal("hay fever should be caught, and not keep anyone in bed")
	}
	for i := 0; i < 20; i++ {
		w.diseaseDay()
	}
	for _, a := range w.Actors {
		if a != plain && a.NPC != nil && a.NPC.Sick != nil && a.NPC.Sick.Kind == IllHayFever {
			t.Fatalf("%s caught hay fever from someone", a.Name)
		}
	}
	// aching joints never go, though they can be eased
	plain.NPC.Sick = nil
	plain.NPC.ImmuneUntil = w.dayIndex() + 30
	if !w.Sicken(plain, IllJoints, "the years") {
		t.Fatal("being lately over a cold shouldn't stop your joints aching")
	}
	for i := 0; i < 500; i++ {
		w.diseaseDay()
	}
	if plain.NPC.Sick == nil || plain.NPC.Sick.Kind != IllJoints {
		t.Fatal("aching joints passed by themselves")
	}
	if plain.NPC.Sick.Sev > 0.41 {
		t.Fatalf("aching joints got dangerous: %.2f", plain.NPC.Sick.Sev)
	}
	// the marsh fever can come back
	p.P.Sick = &Illness{Kind: IllMarsh, Days: 0.5, Sev: 0.4, Treated: true}
	back := false
	for d := 0; d < 30 && !back; d++ {
		p.P.Sick = &Illness{Kind: IllMarsh, Days: 0.5, Sev: 0.4, Treated: true}
		p.P.MarshRelapse = 0
		w.DayOffset++
		w.diseaseDay()
		back = p.P.MarshRelapse > w.dayIndex()
	}
	if !back {
		t.Fatal("the marsh fever never threatened to return")
	}
	w.DayOffset += p.P.MarshRelapse - w.dayIndex()
	w.medicineDay()
	if p.P.Sick == nil || p.P.Sick.Kind != IllMarsh {
		t.Fatal("the marsh fever didn't come back on its day")
	}
	// a festering wound grows worse untreated
	p.P.Sick = nil
	w.Sicken(p, IllWound, "a wound left open")
	sev := p.P.Sick.Sev
	w.diseaseDay()
	w.diseaseDay()
	if p.P.Sick == nil || p.P.Sick.Sev <= sev {
		t.Fatal("a festering wound left alone should get worse")
	}
	// raw meat can give you worms
	p.P.Sick = nil
	p.P.ImmuneUntil = 0
	for i := 0; i < 60 && p.P.Sick == nil; i++ {
		p.Inv.Add(IVenison, 1)
		p.P.Needs.Hunger = 10
		g.UseItem(IVenison)
	}
	if p.P.Sick == nil || p.P.Sick.Kind != IllWorms {
		t.Fatal("eating raw venison sixty times gave you no worms")
	}
}

// LIFE §92: healers who know different amounts, look things up, treat,
// and look in on you after.
func TestHealersExamineAndTreat(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	elsie, aldo := w.ByName["Elsie Ironvale"], w.ByName["Brother Aldo"]
	if w.healerSkill(elsie) <= w.healerSkill(aldo) || w.healerSkill(aldo) <= 0.3 {
		t.Fatalf("healers' knowledge: Elsie %.2f, Aldo %.2f", w.healerSkill(elsie), w.healerSkill(aldo))
	}
	if !strings.Contains(w.Examine(elsie), "You're well") {
		t.Fatal("a healer found something wrong with a well player")
	}
	// the marsh fever is past Aldo's knowledge, until he looks it up
	w.Sicken(p, IllMarsh, "the marsh")
	if w.knowsIllness(aldo, IllMarsh) {
		t.Fatal("Brother Aldo shouldn't know the marsh fever by heart")
	}
	msg := w.Examine(aldo)
	if !strings.Contains(msg, "the marsh fever") || !strings.Contains(msg, "infirmarer's book") || !w.knowsIllness(aldo, IllMarsh) {
		t.Fatalf("Aldo didn't look it up: %q", msg)
	}
	// Elsie treats it, for a fee, and comes by after
	p.Coins = 10
	p.P.Patient = elsie.ID
	sev := p.P.Sick.Sev
	msg = w.HealerTreat(elsie)
	if p.Coins != 6 || p.P.Sick == nil || p.P.Sick.Sev >= sev || !p.P.Sick.Treated || elsie.NPC.Healed != 1 {
		t.Fatalf("Elsie's treatment: %q, coins %d", msg, p.Coins)
	}
	sev = p.P.Sick.Sev
	w.lookInOnPlayer()
	if p.P.Sick != nil && p.P.Sick.Sev >= sev {
		t.Fatal("Elsie looking in did nothing")
	}
	// worms she purges; a tooth wants the smith
	p.P.Sick = nil
	w.Sicken(p, IllWorms, "raw fish")
	w.HealerTreat(elsie)
	if p.P.Sick != nil {
		t.Fatal("the wormwood purge didn't work")
	}
	w.Sicken(p, IllTooth, "a bad tooth")
	p.Coins = 10
	if msg := w.HealerTreat(elsie); !strings.Contains(msg, "smith") || p.P.Sick == nil {
		t.Fatalf("Elsie can't pull teeth: %q", msg)
	}
	var smith *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleSmith && smith == nil {
			smith = a
		}
	}
	p.Coins = 5
	w.PullTooth(smith)
	if p.P.Sick != nil || p.Coins != 2 {
		t.Fatal("the smith didn't pull the tooth")
	}
	// the talk options are there
	w.Sicken(p, IllWound, "a cut")
	var ls []string
	for _, o := range g.talkOptions(elsie) {
		ls = append(ls, o.label)
	}
	labels := strings.Join(ls, "|")
	if !strings.Contains(labels, "Ask them to look at you") || !strings.Contains(labels, "Ask them to treat you") {
		t.Fatalf("Elsie's talk options: %s", labels)
	}
}

// LIFE §93–94: the village raises sick beds; the very ill go to them,
// are visited, and someone minds the shop.
func TestInfirmaryAndCare(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	for !w.currentWorkIs("infirmary") {
		cw := w.currentWork()
		for id, n := range workDefFor(cw.Key).Needs {
			cw.Have[id] = n
		}
		w.finishWork(cw)
	}
	cots := func() int {
		n := 0
		for _, o := range w.Over.Objects {
			if o.Kind == OBed && o.Name == "Healing cot" && o.Infirmary {
				n++
			}
		}
		return n
	}
	wk := w.currentWork()
	p.Inv.Add(IWood, 6)
	p.Inv.Add(ICloth, 4)
	p.Inv.Add(IHerb, 6)
	p.Inv.Add(IBandage, 2)
	w.GiveToWorks(p)
	if !wk.Done || cots() != 2 || len(wk.Placed) != 2 {
		t.Fatalf("sick beds built: %d (placed %v)", cots(), wk.Placed)
	}
	// the very ill go to them
	oswin := w.ByName["Oswin Pell"]
	oswin.NPC.Sick = &Illness{Kind: 1, Days: 6, Sev: 0.7}
	oswin.NPC.Act = nil
	runMinutes(w, 120)
	if oswin.Seat == nil || oswin.Seat.Name != "Healing cot" || !oswin.Sleeping {
		t.Fatalf("Oswin isn't in a sick bed: %v at %.0f,%.0f", oswin.NPC.Act, oswin.X/TS, oswin.Y/TS)
	}
	// someone minds his counter
	oswin.NPC.Sick.Days = 20
	oswin.NPC.Sick.Sev = 0.7
	w.medicineDay()
	var cover *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.CoverDay == w.dayIndex() && a.NPC.CoverFor != 0 {
			cover = a
		}
	}
	if cover == nil {
		t.Fatal("nobody minds the store while Oswin's ill")
	}
	store := w.BuildingByKind(BStore)
	runUntil(w, 11, w.Day())
	if w.Hour() < 9 {
		runUntil(w, 11, w.Day())
	}
	seen := false
	for i := 0; i < 240*60 && !seen; i++ {
		w.Step(tick)
		seen = w.ShopOf(cover) == store && w.ShopKeeper(store) == cover
	}
	if !seen && !w.IsRestDay() {
		t.Fatalf("%s never stood at the store's counter (doing %v)", cover.Name, cover.NPC.Act)
	}
	// friends call, and the cots survive a save
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if cots() != 2 {
		t.Fatalf("sick beds after loading: %d", cots())
	}
}

// LIFE §95: after the flux, the village boils its water.
func TestFluxLesson(t *testing.T) {
	w := newTestWorld(t)
	n := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && n < 3 && w.Sicken(a, 3, "bad water") {
			n++
		}
	}
	r0 := w.fluxRisk()
	w.fluxLesson()
	if !w.boiling() || w.fluxRisk() >= r0 {
		t.Fatal("the village didn't learn to boil its water")
	}
	posted := false
	for _, s := range w.Notices {
		posted = posted || strings.Contains(s, "boil all water")
	}
	if !posted {
		t.Fatal("the elder's word wasn't posted")
	}
}

// LIFE §91: the animals sicken too, and a dose of herbs helps.
func TestLivestockIllness(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	var goat *Actor
	for _, a := range w.pets() {
		if a.Pet.Kind == PetGoat && a.Pet.Sex == 0 {
			goat = a
			break
		}
	}
	if goat == nil {
		t.Skip("no nanny goat in this valley")
	}
	gp := goat.Pet
	gp.Owner, gp.PetName = p.ID, "Clover"
	gp.FedDay = w.Day()
	w.stockOf(goat)
	gp.Born = 0
	if !w.goatMilkable(gp) {
		t.Fatal("a fed nanny should be milkable")
	}
	gp.Ill, gp.IllK = w.dayIndex()+9, 0
	if w.goatMilkable(gp) || !strings.Contains(w.stockLine(goat), "foot-rot") {
		t.Fatal("a sick goat still gives milk, or the herdbook doesn't say she's sick")
	}
	if msg := w.DoseAnimal(p, goat); !strings.Contains(msg, "no herbs") {
		t.Fatalf("dosed without herbs: %q", msg)
	}
	p.Inv.Add(IHerb, 1)
	w.DoseAnimal(p, goat)
	if !gp.IllTreated || gp.Ill > w.dayIndex()+4 || p.Inv.Count(IHerb) != 0 {
		t.Fatal("the dose didn't take")
	}
	for i := 0; i < 5; i++ {
		w.DayOffset++
		w.husbandryDay()
	}
	if gp.ill(w) {
		t.Fatal("the goat never got over it")
	}
	// over a few years the flock has its sick spells, and gets through them
	spells := 0
	for d := 0; d < 3*DaysPerYear; d++ {
		w.DayOffset++
		for _, a := range w.pets() {
			if a.Pet.Ill == w.dayIndex()+7 || a.Pet.Ill == w.dayIndex()+8 {
				spells++
			}
		}
		w.husbandryDay()
	}
	if spells == 0 {
		t.Fatal("no animal was ever ill in three years")
	}
}

// LIFE §93, §95: the realm's healthcare, built by real healers and paid
// for by the crown, easing the sickness.
func TestRealmHealthcare(t *testing.T) {
	w := newTestWorld(t)
	r := w.Realm
	w.realmDay()
	hosp, school := 0, 0
	for _, s := range r.Settlements {
		if s.Care == 3 {
			hosp++
			if s.Healers < careStaff[3] {
				t.Fatalf("%s runs a hospital with %d healers", s.Name, s.Healers)
			}
		}
		if s.MedSchool {
			school++
		}
	}
	if hosp == 0 || school == 0 {
		t.Fatalf("no hospitals (%d) or physicians' schools (%d) anywhere", hosp, school)
	}
	var town *Settlement
	for _, s := range r.Settlements {
		if s.Kind == "town" && !s.Home && !s.Abandoned && r.InWar(s.Kingdom) == nil {
			town = s
			break
		}
	}
	if town == nil {
		t.Skip("no town")
	}
	if !strings.Contains(careLine(town), "care:") {
		t.Fatal("no care line for the map")
	}
	if careEase(&Settlement{Care: 3}) >= careEase(&Settlement{Care: 0}) {
		t.Fatal("a hospital should ease the sickness")
	}
	// a town that's had the sickness builds sooner
	town.Care, town.Healers, town.Prosper = 1, 5, 70
	k := r.K(town.Kingdom)
	k.Wealth = 80
	town.PlagueSeen, town.HadPlague = w.dayIndex(), true
	built := false
	for d := 0; d < 10*DaysPerYear && !built; d++ {
		w.careDay(w.dayIndex()+d, 0, town)
		town.Prosper, k.Wealth, town.Healers = 70, 80, 5
		town.PlagueSeen = w.dayIndex() + d
		built = town.Care >= 2
	}
	if !built {
		t.Logf("%s %s care %d healers %d prosper %.0f wealth %.0f war %v want %d", town.Name, town.Kind, town.Care, town.Healers, town.Prosper, k.Wealth, r.InWar(k.Name) != nil, careWant(town))
		t.Fatal("the town never opened an infirmary")
	}
	// a physician on your travels
	p := w.Player
	p.P.Away = town.Name
	w.Sicken(p, 1, "the road")
	p.Coins = 20
	if msg := w.TownPhysician(town); !strings.Contains(msg, "physician") || p.Coins >= 20 {
		t.Fatalf("the town's physician: %q", msg)
	}
	// the wet lowlands have their own fever
	var marsh *Settlement
	for _, s := range r.Settlements {
		if (s.Biome == int(RBMarsh) || s.Biome == int(RBJungle)) && !s.Abandoned && !s.Home && s.Plague == 0 {
			marsh = s
			break
		}
	}
	if marsh != nil {
		p.P.Sick, p.P.Away = nil, marsh.Name
		for d := 0; d < 60 && p.P.Sick == nil; d++ {
			w.DayOffset++
			w.playerAwaySickness()
		}
		if p.P.Sick == nil || p.P.Sick.Kind != IllMarsh {
			t.Fatalf("two months in %s and no marsh fever", marsh.Name)
		}
	}
	p.P.Away = ""
}
