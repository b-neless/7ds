package game

import (
	"strings"
	"testing"
)

// cageTestSetup: a cage and an aviary put up on grass near trees, in one
// part of the valley, its small songbirds cleared but for the ones given.
func cageTestSetup(t *testing.T, birds map[string]float64) (*World, *Object, *Object, *EcoRegion) {
	g := newTestGame(t)
	w := g.W
	outdoorsAt(t, w, nearTrees(w, 4))
	p := w.Player
	m := p.Map
	tx, ty := p.TileXY()
	var cage, aviary *Object
	for dy := 2; dy < 8 && (cage == nil || aviary == nil); dy++ {
		for dx := -6; dx <= 6; dx++ {
			x, y := tx+dx, ty+dy
			if m.At(x, y) != TGrass || !m.Walkable(x, y) || !m.Walkable(x+1, y) || m.BldAt(x, y) >= 0 || againstWall(m, x, y) || w.objAtTile(m, x, y) != nil || w.objAtTile(m, x+1, y) != nil {
				continue
			}
			if cage == nil {
				cage = w.makePenPiece(m, IBirdCage, x, y)
			} else if aviary == nil && (y != cage.TY || x > cage.TX+1 || x < cage.TX-2) {
				aviary = w.makePenPiece(m, IAviary, x, y)
			}
		}
	}
	if cage == nil || aviary == nil {
		t.Skip("no room")
	}
	ri := w.ecoRegionAt(m, cage.X, cage.Y)
	if ri < 0 || w.ecoRegionAt(m, aviary.X, aviary.Y) != ri {
		t.Skip("not in one part of the valley")
	}
	rg := w.Eco.Regions[ri]
	for i, b := range Birds {
		if ok, _ := cageable(b); ok {
			rg.Birds[i].Adult = 0
		}
	}
	for k, n := range birds {
		rg.Birds[birdIdx(k)].Adult = n
	}
	w.Weather.Rain, w.Weather.Snow, w.Weather.Wind = 0, 0, 0
	w.groundWet = 0
	return w, cage, aviary, rg
}

// cageDays: let n mornings go by at the cages.
func cageDays(w *World, n int, each func()) {
	for d := 0; d < n; d++ {
		if each != nil {
			each()
		}
		w.DayOffset++
		w.birdCagesDay()
	}
}

// Bird cages and aviaries (WORLD §75): made at the bench and put up in the
// yard; food in one draws a small songbird that lives in that part of the
// valley (one fewer out there), never one conjured; a little cage holds one
// small bird, an aviary six and the bigger kinds; they eat their own food
// and drink; three bad days and one dies; they sing of a morning; they're
// on show at a park; they're saved; let one go and it's one of the land's
// again.
func TestBirdCages(t *testing.T) {
	made := map[ItemID]bool{}
	for _, r := range Recipes {
		if (r.Out == IBirdCage || r.Out == IAviary) && r.Station == StBench {
			made[r.Out] = true
		}
	}
	if !made[IBirdCage] || !made[IAviary] || buildCatOf(IBirdCage) != "Animals" || !isOutdoorKit(IAviary) {
		t.Fatalf("cage made %v, build category %q", made, buildCatOf(IBirdCage))
	}
	w, cage, aviary, rg := cageTestSetup(t, map[string]float64{"sparrow": 12})
	p := w.Player
	sp := birdIdx("sparrow")
	if got := w.useCage(p, cage); got != "cage" {
		t.Fatalf("using a cage: %q", got)
	}
	// no food, no bird: nothing is conjured
	cageDays(w, 20, nil)
	if len(keptBirds(cage)) != 0 || rg.Birds[sp].Adult != 12 {
		t.Fatalf("a bird in a cage with nothing in it: %v", keptBirds(cage))
	}
	p.Inv.Add(IBirdSeed, 6)
	if msg := w.cageBait(p, cage, IBirdSeed); !strings.Contains(msg, "door") || cage.Items[IBirdSeed] != 3 {
		t.Fatalf("baiting: %q, seed %d", msg, cage.Items[IBirdSeed])
	}
	w.cageWater(p, cage)
	if cage.Items[cageWaterKey] == 0 && nearWater(cage.Map, cage.TX, cage.TY) {
		t.Fatal("the dish not filled")
	}
	for d := 0; d < 30 && len(keptBirds(cage)) == 0; d++ {
		cage.Items[cageWaterKey] = 4
		w.DayOffset++
		w.birdCagesDay()
	}
	if len(keptBirds(cage)) != 1 || keptBirds(cage)[0] != sp {
		t.Fatalf("no bird in the cage after a month of seed: %v", keptBirds(cage))
	}
	if rg.Birds[sp].Adult != 12-1 {
		t.Fatalf("a sparrow caged but the valley's count is %v", rg.Birds[sp].Adult)
	}
	// a cage holds one; a sparrow lives on seed and water, a seed a day
	cage.Items[IBirdSeed] = 30
	cage.Stage = 0
	cageDays(w, 20, func() { cage.Items[cageWaterKey] = 4 })
	if len(keptBirds(cage)) != 1 || len(keptBirds(aviary)) != 0 {
		t.Fatalf("a cage holding %d; an empty aviary %d", len(keptBirds(cage)), len(keptBirds(aviary)))
	}
	if cage.Items[IBirdSeed] != 30-20 || cage.Stage != 0 {
		t.Fatalf("the bird ate %d seed in 20 days; stage %d", 30-cage.Items[IBirdSeed], cage.Stage)
	}
	// an aviary fills up to six, never more, and only from the valley's birds
	w.cageBait(p, aviary, IBirdSeed)
	cageDays(w, 150, func() {
		aviary.Items[IBirdSeed] = 50
		aviary.Items[cageWaterKey] = 4
		cage.Items[IBirdSeed] = 5
		cage.Items[cageWaterKey] = 4
		cage.HP = 100
		aviary.HP = 100
	})
	if n := len(keptBirds(aviary)); n != 6 || rg.Birds[sp].Adult != 12-1-6 {
		t.Fatalf("aviary %d, valley %v", n, rg.Birds[sp].Adult)
	}
	// they sing of a morning when you're near
	p.X, p.Y = cage.X, cage.Y+TS
	w.Messages = nil
	w.birdCagesMorning()
	sang := false
	for _, tt := range w.Messages {
		sang = sang || strings.Contains(tt.Text, "sings")
	}
	if !sang {
		t.Fatal("no song of a morning")
	}
	// drawn with its bird in it
	if a := w.cageArt(cage); a == nil || a == w.cageArt(&Object{Kind: OBirdCage}) {
		t.Fatal("the cage looks the same with a bird in it")
	}
	// on show by a park sign, and seen
	w.Park = &Park{SignX: cage.TX + 2, SignY: cage.TY, Rating: 0.5}
	if l := w.parkLooks(); l.birds != 7 || w.parkAppeal() <= 0 {
		t.Fatalf("the park sees %d birds, appeal %.2f", l.birds, w.parkAppeal())
	}
	if _, _, ok := w.cageViewpoint(cage); !ok {
		t.Fatal("nowhere to stand and look at the cage")
	}
	// saved with its bird
	found := false
	for _, f := range w.saveFurniture() {
		found = found || f.Kit == IBirdCage && f.Items[caged(sp)] == 1
	}
	if !found {
		t.Fatal("the caged bird isn't saved")
	}
	// a cage with a bird in it isn't taken down
	if msg := w.cageTakeDown(p, cage); !strings.Contains(msg, "let them go") {
		t.Fatalf("taking down a cage with a bird in it: %q", msg)
	}
	// neglect: three days with nothing to eat and it dies
	delete(cage.Items, IBirdSeed)
	before := rg.Birds[sp].Adult
	cageDays(w, 3, func() { cage.Items[cageWaterKey] = 4; cage.HP = 100 })
	if len(keptBirds(cage)) != 0 || rg.Birds[sp].Adult != before {
		t.Fatalf("starved three days and still kept: %v (valley %v)", keptBirds(cage), rg.Birds[sp].Adult)
	}
	// let one go from the aviary: back in the valley's count
	if msg := w.cageRelease(aviary, sp); !strings.Contains(msg, "away over the hedge") {
		t.Fatalf("letting go: %q", msg)
	}
	if len(keptBirds(aviary)) != 5 || rg.Birds[sp].Adult != before+1 {
		t.Fatalf("let go: aviary %d, valley %v", len(keptBirds(aviary)), rg.Birds[sp].Adult)
	}
}

// What they need: water (three dry days and one dies); a robin wants worms
// and gets thin on seed alone; a little cage has no room for a blackbird,
// which goes into the aviary after worms; a snowy winter in an open cage
// is a cold place; worn wicker and a gale let them out, back to the land.
func TestCagedBirdsNeeds(t *testing.T) {
	w, cage, aviary, rg := cageTestSetup(t, map[string]float64{"robin": 8, "blackbird": 8})
	p := w.Player
	robin, blackbird := birdIdx("robin"), birdIdx("blackbird")
	// worms in both: a robin goes in the little cage, never a blackbird
	p.Inv.Add(IWorm, 6)
	w.cageBait(p, cage, IWorm)
	w.cageBait(p, aviary, IWorm)
	cageDays(w, 80, func() {
		for _, o := range []*Object{cage, aviary} {
			o.Items[IWorm] = 5
			o.Items[cageWaterKey] = 4
			o.HP = 100
		}
	})
	for _, b := range keptBirds(cage) {
		if b == blackbird {
			t.Fatal("a blackbird in a little cage")
		}
	}
	gotBlack := false
	for _, b := range keptBirds(aviary) {
		gotBlack = gotBlack || b == blackbird
	}
	if len(keptBirds(cage)) != 1 || keptBirds(cage)[0] != robin || !gotBlack {
		t.Fatalf("cage %v, aviary %v", keptBirds(cage), keptBirds(aviary))
	}
	// water: three dry days and one dies
	delete(cage.Items, cageWaterKey)
	cage.Stage = 0
	cageDays(w, 3, func() { cage.Items[IWorm] = 5 })
	if len(keptBirds(cage)) != 0 {
		t.Fatal("a robin three days without water and still alive")
	}
	// a robin on seed alone gets thin, then fails
	rg.Birds[robin].Adult--
	cage.Items = map[ItemID]int{caged(robin): 1, IBirdSeed: 40}
	cage.Stage = 0
	thin, died := false, false
	for d := 0; d < 12 && !died; d++ {
		cage.Items[cageWaterKey] = 4
		w.DayOffset++
		w.birdCagesDay()
		thin = thin || cage.Items[cageThinKey] > 0
		died = len(keptBirds(cage)) == 0
	}
	if !thin || !died {
		t.Fatalf("a robin on seed alone: thin %v, died %v", thin, died)
	}
	// the cold: a snowy winter morning in an open cage
	rg.Birds[robin].Adult--
	cage.Items = map[ItemID]int{caged(robin): 1, IWorm: 10, cageWaterKey: 4}
	cage.Stage = 0
	for w.Season() != 3 {
		w.DayOffset++
	}
	w.Weather.Snow = 0.8
	w.birdCagesDay()
	if cage.Stage == 0 {
		t.Fatal("snow on an open cage and the bird none the worse")
	}
	if !strings.Contains(strings.Join(w.cageState(cage), " "), "wall") {
		t.Fatalf("no word of shelter: %v", w.cageState(cage))
	}
	w.Weather.Snow = 0
	// worn wicker: a gap, and the bird finds it, back among the land's own
	cage.Stage = 0
	cage.HP = 20
	before := rg.Birds[robin].Adult
	for d := 0; d < 40 && len(keptBirds(cage)) > 0; d++ {
		cage.Items[cageWaterKey] = 4
		cage.Items[IWorm] = 5
		w.DayOffset++
		w.birdCagesDay()
	}
	if len(keptBirds(cage)) != 0 || rg.Birds[robin].Adult != before+1 {
		t.Fatalf("worn cage: kept %v, valley %v (was %v)", keptBirds(cage), rg.Birds[robin].Adult, before)
	}
	// mended, it holds again
	p.Inv.Add(IWood, 1)
	if msg := w.cageMend(p, cage); !strings.Contains(msg, "sound again") || cage.HP != 100 {
		t.Fatalf("mending: %q", msg)
	}
	// a gale throws a hung cage down
	rg.Birds[robin].Adult--
	cage.Items = map[ItemID]int{caged(robin): 1, IWorm: 10, cageWaterKey: 4}
	before = rg.Birds[robin].Adult
	for d := 0; d < 40 && len(keptBirds(cage)) > 0; d++ {
		w.Weather.Wind = 0.95
		cage.Items[cageWaterKey] = 4
		cage.Items[IWorm] = 5
		cage.HP = 100
		w.DayOffset++
		w.birdCagesDay()
	}
	if len(keptBirds(cage)) != 0 || rg.Birds[robin].Adult != before+1 {
		t.Fatalf("a gale: kept %v", keptBirds(cage))
	}
}
