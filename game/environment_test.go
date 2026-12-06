package game

import (
	"strings"
	"testing"
)

// toYearSeason moves the calendar to the first day of a season of a year.
func toYearSeason(w *World, year, season int) {
	want := (year-StartYear)*DaysPerYear + season*DaysPerSeason
	w.DayOffset += want - w.dayIndex()
}

func findYear(t *testing.T, f func(int) bool) int {
	for y := StartYear + 1; y < StartYear+200; y++ {
		if f(y) {
			return y
		}
	}
	t.Fatal("no such year in two centuries")
	return 0
}

// LIFE §96–97: the soil tires and rests; Gil turns to resting his fields.
func TestSoilTiresAndRests(t *testing.T) {
	w := newTestWorld(t)
	fs := w.gilsFields()
	if len(fs) < 10 {
		t.Fatal("no farm fields")
	}
	o := fs[0]
	if w.soilAt(o) != 1 {
		t.Fatal("fresh ground should be at its best")
	}
	w.workSoil(o)
	once := w.soilAt(o)
	w.workSoil(o)
	if once >= 1 || w.soilAt(o) >= once-0.15 {
		t.Fatalf("the same crop twice should tire the ground more: %.2f then %.2f", once, w.soilAt(o))
	}
	if w.soilGrowth(o) >= 1 {
		t.Fatal("tired ground grows as fast as fresh")
	}
	tired := w.soilAt(o)
	w.DayOffset += DaysPerSeason
	w.restSoil()
	if w.soilAt(o) <= tired {
		t.Fatal("a season's rest did nothing for the ground")
	}
	// manure dug in all but spares it
	b := fs[1]
	b.Fed = true
	w.workSoil(b)
	if w.soilAt(b) < 0.95 {
		t.Fatalf("manured ground tired as much as bare: %.2f", w.soilAt(b))
	}
	// the whole farm tired: Gil rests half of it each year
	for _, f := range fs {
		k, _ := w.tileKey(f)
		w.env().Soil[k] = 0.5
		w.env().Worked[k] = w.dayIndex()
	}
	toYearSeason(w, w.Year()+1, 0)
	w.envSeason()
	if !w.env().Rotation {
		t.Fatal("Gil didn't take to resting his fields")
	}
	resting, working := 0, 0
	for _, f := range fs {
		if w.fallowRow(f) {
			resting++
		} else {
			working++
		}
	}
	if resting == 0 || working == 0 {
		t.Fatalf("rotation: %d resting, %d working", resting, working)
	}
	posted := false
	for _, n := range w.Notices {
		posted = posted || strings.Contains(n, "resting half")
	}
	if !posted {
		t.Fatal("nobody heard about the rotation")
	}
}

// LIFE §96–98: a drought summer, the wells kept for drinking, and the
// cistern the village builds after.
func TestDroughtAndCistern(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	y := findYear(t, w.droughtYear)
	toYearSeason(w, y, 1)
	if !w.inDrought() {
		t.Fatal("not in the drought")
	}
	fair := 0
	for i := 0; i < 300; i++ {
		if w.rollOutlook() == OutFair {
			fair++
		}
	}
	if fair < 180 {
		t.Fatalf("a drought summer had only %d fair days in 300", fair)
	}
	var well *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OWell && !o.Hidden {
			well = o
			break
		}
	}
	if well == nil || !w.wellsLow(well) {
		t.Fatal("the wells should be kept for drinking")
	}
	w.envSeason()
	if !hasYear(w.env().Droughts, y) {
		t.Fatal("the drought wasn't recorded")
	}
	// the gardens stand still unwatered
	c := w.gilsFields()[0]
	c.Stage, c.Growth, c.Lit = 0, 0, false
	w.Weather.Rain = 0
	w.Weather.Kind = WClear
	w.newDay()
	if c.Growth > 0.1 {
		t.Fatalf("an unwatered crop grew %.2f in a drought", c.Growth)
	}
	// the village puts a cistern first
	toYearSeason(w, y, 2)
	if wk := w.currentWork(); wk == nil || wk.Key != "cistern" {
		t.Fatalf("after the drought the works are %v", w.currentWork())
	}
	p.Inv.Add(IStone, 20)
	p.Inv.Add(IWood, 4)
	p.Inv.Add(IRope, 1)
	w.GiveToWorks(p)
	var cistern *Object
	for _, o := range w.Over.Objects {
		if o.Name == "Rain cistern" {
			cistern = o
		}
	}
	if !w.cisternBuilt() || cistern == nil {
		t.Fatal("no cistern built")
	}
	// next dry summer, the cistern has water for gardens
	y2 := findYear(t, func(yy int) bool { return yy > y && w.droughtYear(yy) })
	toYearSeason(w, y2, 1)
	if w.wellsLow(cistern) {
		t.Fatal("the cistern's for the gardens too")
	}
	c.Stage, c.Growth, c.Lit = 0, 0, true
	w.newDay()
	if c.Growth < 0.5 {
		t.Fatalf("a watered field grew only %.2f with the cistern", c.Growth)
	}
}

// LIFE §96–98: a hard winter, and the woodshed after.
func TestHardWinterAndWoodshed(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	y := findYear(t, func(yy int) bool { return w.hardWinterYear(yy) && !w.droughtYear(yy) })
	toYearSeason(w, y-1, 3)
	ordinary := -1.0
	if !w.hardWinterYear(y - 1) {
		ordinary = w.ambientCold(p)
	}
	toYearSeason(w, y, 3)
	if !w.hardWinter() || (ordinary >= 0 && w.ambientCold(p) <= ordinary) {
		t.Fatal("a hard winter isn't any colder")
	}
	w.envSeason()
	if !hasYear(w.env().HardWinters, y) {
		t.Fatal("the hard winter wasn't recorded")
	}
	if wk := w.currentWork(); wk == nil || wk.Key != "woodshed" {
		t.Fatalf("after the hard winter the works are %v", w.currentWork())
	}
	wk := w.currentWork()
	for id, n := range workDefFor("woodshed").Needs {
		wk.Have[id] = n
	}
	w.finishWork(wk)
	toYearSeason(w, y+1, 2)
	w.envSeason()
	if w.env().Woodshed < 20 {
		t.Fatal("Dorrin didn't fill the woodshed in the autumn")
	}
	var shed *Object
	for _, o := range w.Over.Objects {
		if o.Name == "Village woodshed" {
			shed = o
		}
	}
	if shed == nil || w.objectAction(p, shed) != "Take firewood from the woodshed" {
		t.Fatal("no woodshed to take from")
	}
	n := p.Inv.Count(IFirewood)
	w.UseObject(p, shed)
	if p.Inv.Count(IFirewood) != n+3 {
		t.Fatal("no firewood from the woodshed")
	}
}

// LIFE §96–98: a great flood takes the meadow for good; the bank keeps
// it from taking more; it all survives a save.
func TestGreatFloodMovesTheRiver(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	if len(w.plain) < 8 {
		t.Skip("no flood plain")
	}
	plain0 := len(w.plain)
	took := w.scourBanks()
	if took == 0 || len(w.plain) != plain0-took {
		t.Fatalf("the great flood took %d squares (plain %d → %d)", took, plain0, len(w.plain))
	}
	sq := w.env().Scoured[0]
	if w.Over.T[sq] != TWater {
		t.Fatal("the scoured square isn't river")
	}
	// an ordinary flood going down doesn't give it back
	w.applyFlood()
	if w.Over.T[sq] != TWater {
		t.Fatal("the river gave the meadow back")
	}
	if wk := w.currentWork(); wk == nil || wk.Key != "floodbank" {
		t.Fatalf("after the great flood the works are %v", w.currentWork())
	}
	wk := w.currentWork()
	for id, n := range workDefFor("floodbank").Needs {
		wk.Have[id] = n
	}
	w.finishWork(wk)
	banks := 0
	for _, o := range w.Over.Objects {
		if o.Name == "Flood bank" {
			banks++
		}
	}
	if banks == 0 || len(w.plain) >= plain0-took {
		t.Fatalf("the bank: %d pieces; plain %d", banks, len(w.plain))
	}
	if w.scourBanks() != 0 {
		t.Fatal("the river took more behind the bank")
	}
	after := len(w.plain)
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if w.Over.T[sq] != TWater || len(w.plain) != after {
		t.Fatalf("after loading: square %v, plain %d (want %d)", w.Over.T[sq], len(w.plain), after)
	}
	banks = 0
	for _, o := range w.Over.Objects {
		if o.Name == "Flood bank" {
			banks++
		}
	}
	if banks == 0 {
		t.Fatal("the flood bank was lost in the save")
	}
}

// LIFE §97: a farm nobody works goes to scrub, then to young trees.
func TestFieldsGoWild(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	for _, a := range w.Actors {
		if a.NPC != nil && (a.NPC.Role == RoleFarmer || a.Name == "Gil Barrow") {
			a.NPC.Dead = true
		}
	}
	fs := w.gilsFields()
	w.envDay()
	w.DayOffset += DaysPerYear
	w.envDay()
	hidden := 0
	for _, o := range fs {
		if o.Hidden {
			hidden++
		}
	}
	if hidden != len(fs) || len(w.env().Wild) != len(fs) {
		t.Fatalf("a year untended: %d of %d fields gone to scrub", hidden, len(fs))
	}
	w.DayOffset += 3 * DaysPerYear
	w.envDay()
	trees := 0
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden && o.TY >= 62 && o.TY <= 71 && o.TX >= 30 && o.TX <= 48 {
			trees++
		}
	}
	if trees < len(fs) {
		t.Fatalf("only %d young trees on %d old fields", trees, len(fs))
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	trees = 0
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden && o.TY >= 62 && o.TY <= 71 && o.TX >= 30 && o.TX <= 48 {
			trees++
		}
	}
	if trees < len(fs) {
		t.Fatalf("after loading, %d young trees", trees)
	}
}

// LIFE §96–99: across the realm, the land's hazards by its nature, the
// lessons learnt, roads shut and opened, and forest over old fields.
func TestRealmEnvironment(t *testing.T) {
	w := GenerateWorld(777)
	if w.Realm == nil {
		t.Skip("no realm")
	}
	r := w.Realm
	w.Prehistory(100)
	kinds := map[string]bool{}
	for _, nw := range r.News {
		for _, k := range []string{"Flood", "landslide", "Drought", "hard winter", "earthquake", "sea took", "avalanche", "resting their fields", "built"} {
			if strings.Contains(nw.Text, k) {
				kinds[k] = true
			}
		}
	}
	for _, h := range w.History {
		for _, k := range []string{"Flood", "landslide", "Drought", "hard winter", "earthquake", "sea took", "avalanche", "resting their fields", "built"} {
			if strings.Contains(h.Text, k) {
				kinds[k] = true
			}
		}
	}
	if len(kinds) < 4 {
		t.Fatalf("a hundred years brought only %v", kinds)
	}
	adapted := 0
	for _, s := range r.Settlements {
		if s.Adapt != 0 {
			adapted++
		}
		// nothing out of keeping with the land
		if s.Slides > 0 && !(s.Biome == int(RBHills) || s.Biome == int(RBMountain) || s.Biome == int(RBPine)) && !s.Abandoned && s.Lost == 0 {
			t.Fatalf("a landslide at %s, a %s town", s.Name, RBiomeNames[s.Biome])
		}
	}
	if adapted == 0 {
		t.Fatal("no town learnt anything from its troubles")
	}
	// stable places stay stable: most towns came through the century
	alive := 0
	for _, s := range r.Settlements {
		if !s.Abandoned {
			alive++
		}
	}
	if alive < len(r.Settlements)*2/3 {
		t.Fatalf("only %d of %d places survived the century", alive, len(r.Settlements))
	}
	// forest over abandoned fields
	var s0 *Settlement
	for _, s := range r.Settlements {
		if !s.Home && (s.Biome == int(RBPlains) || s.Biome == int(RBHills)) {
			s0 = s
			break
		}
	}
	if s0 != nil {
		s0.Abandoned, s0.Left, s0.LeftDay, s0.Regrown = true, true, -200, false
		w.realmEnvDay(0, 0, s0)
		if r.at(s0.X, s0.Y) != RBForest || s0.Biome != int(RBForest) {
			t.Fatal("no forest over the old fields")
		}
	}
}

// LIFE §97: a shut road holds up passages, trade and travellers.
func TestRoadsShut(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	r := w.Realm
	kb := r.S("Kingsbridge")
	if kb == nil {
		t.Skip("no Kingsbridge")
	}
	kb.RoadsShut, kb.RoadsWhy = w.Day()+10, "a landslide"
	var sv *Passage
	for _, s := range w.services() {
		if s.To == "Kingsbridge" && s.From == r.Home().Name {
			sv = s
		}
	}
	if sv == nil {
		t.Skip("no passage to Kingsbridge")
	}
	p.Coins = 100
	if msg := w.BookPassage(sv); !strings.Contains(msg, "shut") || p.Coins != 100 {
		t.Fatalf("booked on a shut road: %q", msg)
	}
	if !strings.Contains(envLine(kb, w.Day()), "landslide") {
		t.Fatal("the map doesn't say the roads are shut")
	}
	w.econ()
	var other *Settlement
	for _, s := range r.Settlements {
		if s != kb && !s.Home && !s.Abandoned && r.Econ.Markets[s.Name] != nil {
			other = s
			break
		}
	}
	if other != nil && len(r.Econ.Merchants) > 0 {
		if run := w.startRun(r.Econ.Merchants[0], other, kb, "grain", w.Day(), 0); run != nil {
			t.Fatal("a trade run set out on a shut road")
		}
	}
	// on the road, you wait
	j := &Journey{Passage: sv.ID, From: sv.From, To: sv.To, Days: 2, Talked: map[int]bool{}}
	p.P.Journey = j
	msg := g.travelDay(j)
	if j.Delay == 0 || !strings.Contains(msg, "shut") {
		t.Fatalf("a shut road didn't hold you up: %q", msg)
	}
}
