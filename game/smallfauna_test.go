package game

import (
	"strings"
	"testing"
)

func valleyRegion(w *World, pred func(rg *EcoRegion) bool) int {
	for ri, rg := range w.eco().Regions {
		if rg.Valley && ri < 9 && pred(rg) {
			return ri
		}
	}
	return -1
}

// LIFE §114–115, §117: small creatures as counted populations: they grow
// in their seasons, die back or sleep in winter, eat and are eaten, and
// can die out and come back from neighbouring country.
func TestSmallLifePopulations(t *testing.T) {
	w := newTestWorld(t)
	sl := w.small()
	bi, fi := smallIdx("butterfly"), smallIdx("frog")
	ri := valleyRegion(w, func(rg *EcoRegion) bool { return rg.Meadow > 50 && rg.Water > 5 })
	if ri < 0 {
		t.Skip("no wet meadow")
	}
	for _, k := range []string{"frog", "toad", "lizard", "snail", "squirrel", "butterfly", "bumblebee", "ant", "beetle", "dragonfly", "moth"} {
		if w.smallInValley(smallIdx(k)) <= 0 && k != "dragonfly" {
			t.Fatalf("no %s in the valley", k)
		}
	}
	// spring and summer: they grow
	sl.Pop[bi][ri] *= 0.3
	b0 := sl.Pop[bi][ri]
	toYearSeason(w, w.Year()+1, 1)
	for i := 0; i < 5; i++ {
		w.smallDay()
	}
	if sl.Pop[bi][ri] <= b0 {
		t.Fatal("butterflies didn't increase in summer")
	}
	// winter: insects die back to their eggs, frogs sleep
	f0 := sl.Pop[fi][ri]
	b1 := sl.Pop[bi][ri]
	toYearSeason(w, w.Year(), 3)
	w.smallDay()
	if sl.Pop[bi][ri] > b1*0.5 {
		t.Fatal("the butterflies didn't die back in the winter")
	}
	if sl.Pop[fi][ri] < f0*0.95 || sl.Pop[fi][ri] > f0 {
		t.Fatalf("the frogs didn't sleep through it: %.2f → %.2f", f0, sl.Pop[fi][ri])
	}
	// pests are eaten where the toads and hedgehogs are
	toYearSeason(w, w.Year()+1, 1)
	pi, ti := smallIdx("pest"), smallIdx("toad")
	gr := valleyRegion(w, func(rg *EcoRegion) bool { return rg.Garden > 10 })
	if gr >= 0 {
		sl.Pop[pi][gr] = w.eco().Regions[gr].Garden * 3
		sl.Pop[ti][gr] = 0
		w.smallDay()
		with := sl.Pop[pi][gr]
		sl.Pop[pi][gr] = w.eco().Regions[gr].Garden * 3
		sl.Pop[ti][gr] = w.eco().Regions[gr].Garden * 0.08
		w.smallDay()
		if sl.Pop[pi][gr] >= with {
			t.Fatal("toads ate no pests")
		}
	}
	// dying out, and coming back
	si := smallIdx("snail")
	for r := range sl.Pop[si] {
		if w.eco().Regions[r].Valley {
			sl.Pop[si][r] = 0.3
		}
	}
	w.smallDay()
	if w.smallInValley(si) != 0 || sl.Gone["snail"] == 0 {
		t.Fatal("the last snails didn't die out")
	}
	back := false
	for d := 0; d < 400 && !back; d++ {
		w.DayOffset++
		if w.Season() == 3 {
			continue
		}
		w.smallDay()
		back = w.smallInValley(si) > 0
	}
	if !back {
		t.Fatal("snails never came back from the country round about")
	}
}

// LIFE §118: pollinators set the fruit; pests eat the gardens; seed comes
// to a stump only as fast as something carries it.
func TestPollinationAndSeedRain(t *testing.T) {
	w := newTestWorld(t)
	sl := w.small()
	ri := valleyRegion(w, func(rg *EcoRegion) bool { return rg.Garden > 10 })
	if ri < 0 {
		t.Skip("no gardens")
	}
	rg := w.eco().Regions[ri]
	// a bean plant and a cabbage in that region
	var bean, cab *Object
	for _, o := range w.Over.Objects {
		if w.ecoRegionAt(o.Map, o.X, o.Y) == ri && o.Kind != OTree {
			bean = &Object{Kind: OCrop, Var: 4, Map: o.Map, X: o.X, Y: o.Y}
			cab = &Object{Kind: OCrop, Var: 1, Map: o.Map, X: o.X, Y: o.Y}
			break
		}
	}
	if bean == nil {
		t.Skip("no ground in the region")
	}
	for _, k := range []string{"butterfly", "bumblebee", "moth", "pest", "snail"} {
		sl.Pop[smallIdx(k)][ri] = 0
	}
	if w.cropLife(bean) >= w.cropLife(cab) {
		t.Fatal("beans with no bees grow as well as cabbages")
	}
	sl.Pop[smallIdx("bumblebee")][ri] = (rg.Meadow*0.4 + rg.Garden) * 2
	if w.cropLife(bean) < 0.99 {
		t.Fatalf("well-visited beans: %.2f", w.cropLife(bean))
	}
	sl.Pop[smallIdx("pest")][ri] = rg.Garden * 3
	if w.cropLife(cab) > 0.8 {
		t.Fatal("a garden full of caterpillars grew unharmed")
	}
	// apples: a spring with no pollinators sets no fruit
	for k := range sl.Pop {
		if smallKinds[k].Role == "pollinator" {
			for r := range sl.Pop[k] {
				sl.Pop[k][r] = 0
			}
		}
	}
	toYearSeason(w, w.Year()+1, 1)
	w.smallDay()
	toYearSeason(w, w.Year(), 2)
	if w.hivesIn(ri) == 0 && w.applesOn() {
		t.Fatalf("apples with no bees in the blossom (set %.2f)", sl.AppleSet)
	}
	// seed rain
	stump := &Object{Kind: OTree, Map: w.Over, X: float64((rg.X0 + rg.X1) / 2 * TS), Y: float64((rg.Y0 + rg.Y1) / 2 * TS)}
	sl.Pop[smallIdx("squirrel")][ri] = 0
	rg.Mice = 0
	saved := rg.Birds
	rg.Birds = nil
	bare := w.seedRain(stump)
	rg.Birds = saved
	sl.Pop[smallIdx("squirrel")][ri] = rg.Forest * 0.04
	rg.Mice = 50
	if w.seedRain(stump) <= bare || bare > 0.2 {
		t.Fatalf("seed rain with no carriers %.2f, with %.2f", bare, w.seedRain(stump))
	}
}

// LIFE §116: animals change the land: beavers dam a brook into a pond
// that stays; ants raise anthills.
func TestBeaversAndAnthills(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	sl := w.small()
	w.smallDay()
	hills := 0
	for _, o := range w.Over.Objects {
		if o.Name == "Anthill" {
			hills++
		}
	}
	if hills == 0 {
		t.Fatal("no anthills in the meadows")
	}
	bi := smallIdx("beaver")
	placed := false
	for ri, rg := range w.eco().Regions {
		if rg.Valley && ri < 9 && rg.Water > 0 {
			sl.Pop[bi][ri] = 2
			placed = true
		}
	}
	if !placed {
		t.Skip("no water in the valley")
	}
	for d := 0; d < 200 && len(sl.Dams) == 0; d++ {
		w.DayOffset++
		w.beaversDay()
	}
	if len(sl.Dams) == 0 {
		t.Fatal("the beavers never built a dam")
	}
	d := sl.Dams[0]
	for _, i := range d.Pond {
		if w.Over.T[i] != TWater {
			t.Fatal("the pond isn't water")
		}
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if w.Over.T[d.Pond[0]] != TWater {
		t.Fatal("the pond drained away in the save")
	}
	dam := false
	for _, o := range w.Over.Objects {
		dam = dam || o.Name == "Beaver dam"
	}
	if !dam {
		t.Fatal("the dam was lost in the save")
	}
}

// LIFE §114: the small life goes in the bestiary as you notice it.
func TestSmallLifeBestiary(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	w.small()
	toYearSeason(w, w.Year()+1, 1)
	w.Teleport(p, w.Over, 40*TS, 50*TS)
	for i := 0; i < 600 && len(p.P.SmallSeen) == 0; i++ {
		w.Clock += 10
		w.smallNotice()
	}
	if len(p.P.SmallSeen) == 0 {
		t.Fatal("a summer's day in the meadows and nothing noticed")
	}
	rows, idx := w.bestiaryRows()
	found := false
	for i, r := range rows {
		if strings.HasPrefix(r, "+ ") {
			found = true
			title, lines := w.bestiaryPage(idx[i])
			if title == "???" || len(lines) < 3 {
				t.Fatalf("the page for %s: %v", r, lines)
			}
		}
	}
	if !found {
		t.Fatal("no small life in the bestiary")
	}
}

// LIFE §119: the seas' populations: fished, hunted, sheltered by reefs,
// and able to die out for good.
func TestSeas(t *testing.T) {
	w := newTestWorld(t)
	r := w.Realm
	zones := w.seas()
	if len(zones) == 0 {
		t.Skip("no sea")
	}
	reefs, warm := 0, 0
	for _, z := range zones {
		if z.Warm {
			warm++
		}
		if z.Pop[marineIdx("reef")] > 0 {
			reefs++
			if !z.Warm {
				t.Fatal("a reef in the cold northern sea")
			}
		}
	}
	if warm > 0 && reefs == 0 {
		t.Fatal("no reefs in the warm sea")
	}
	// overfished
	var town *Settlement
	for _, s := range r.Settlements {
		if s.Biome == int(RBCoast) && !s.Abandoned && w.seaOf(s) != nil {
			town = s
			break
		}
	}
	if town == nil {
		t.Skip("no fishing town")
	}
	f0 := w.fishFactor(town)
	pop := town.Pop
	town.Pop = 60000
	for d := 1; d < 400; d++ {
		w.marineDay(d)
	}
	town.Pop = pop
	if w.fishFactor(town) >= f0 {
		t.Fatalf("a huge fleet didn't thin the shoals: %.2f → %.2f", f0, w.fishFactor(town))
	}
	// whales hunted out of every sea
	wi := marineIdx("whale")
	for _, z := range zones {
		if z.Pop[wi] > 0 {
			z.Pop[wi] = 0.02
		}
	}
	w.marineDay(500)
	if !r.marineExtinct(wi) || !hasStr(r.MarineGone, "whale") {
		t.Fatal("the last whales didn't die out")
	}
	for d := 501; d < 900; d++ {
		w.marineDay(d)
	}
	if !r.marineExtinct(wi) {
		t.Fatal("whales came back from nowhere")
	}
	if !strings.Contains(strings.Join(w.marineLines(), " "), "Great whales: gone from every sea") {
		t.Fatal("the Archive doesn't know the whales are gone")
	}
}
