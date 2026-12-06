package game

import (
	"testing"
)

// Every hand recipe can be reached from what the land gives, with no
// circle of requirements; the shelves cover every hand recipe; and the
// tools a recipe needs can themselves be made or found.
func TestHandCraftingHasNoDeadEnds(t *testing.T) {
	// what the land gives, and what you start being able to pick up
	have := map[ItemID]bool{}
	for _, f := range wildFinds {
		have[f.Item] = true
	}
	for _, id := range []ItemID{IFlowers, IBread, IFang} {
		have[id] = true // picked in the meadow, bought for coppers, taken from a wolf
	}
	// close over hand recipes only
	for changed := true; changed; {
		changed = false
		for _, r := range Recipes {
			if r.Station != StHand || have[r.Out] {
				continue
			}
			ok := true
			for id := range r.In {
				if !have[id] {
					ok = false
				}
			}
			if ts, need := handTools[r.Out]; need {
				any := false
				for _, tl := range ts {
					if have[tl] {
						any = true
					}
				}
				ok = ok && any
			}
			if ok {
				have[r.Out] = true
				changed = true
			}
		}
	}
	// the essentials must come from the land and your hands alone
	for _, id := range []ItemID{ICord, IRope, IStoneAxe, IStoneHammer, IScraper, IStonePick, IWoodShovel, IClub, IWalkStick,
		IFishLine, IHooks, IRodHazel, IFishTrap, IBasket, ILargeBasket, IWoodCup, IWoodBowl, ILeafWrap, ITinder, ITorch,
		IStrawMat, ILeafBed, ILeanTo, IWovenBall, IWoodToy, IFlowerCrown, IBracelet, INecklace, IFlute, IFeedBundle, IBrush,
		IHangingFeeder, IBirdBath, IBreadPaste, IWorkbenchKit, IFireRingKit, IRainCoverKit, ISpit, IDryRackKit, IReedMat, ISignKit,
		ICairnKit, IRaftKit, IBarkBox} {
		if !have[id] {
			t.Errorf("%s can't be reached from what the land gives", Items[id].Name)
		}
	}
	// every hand recipe sits on a shelf, has a description that says what it does, and an icon
	for _, r := range Recipes {
		if r.Station != StHand {
			continue
		}
		if _, ok := handCat[r.Out]; !ok {
			t.Errorf("%s is on no shelf", Items[r.Out].Name)
		}
		if d := Items[r.Out]; d == nil || len(d.Desc) < 20 || d.Icon == nil {
			t.Errorf("%s has no proper description or icon", Items[r.Out].Name)
		}
	}
}

// From nothing: gather what lies about, make cord, an axe, fell a tree,
// make a hammer, a scraper, a cup and a bowl, put up a lean-to, light a
// fire, drink from the river, make a rod and hooks by hand, pick worms in
// the rain and catch a fish: no workbench, no shop, no SIN.
func TestFromNothingByHand(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Inv.Items = map[ItemID]int{}
	p.P.Equip = [len(p.P.Equip)]ItemID{}
	p.P.Weapon = INone
	w.Clock += float64(DaysPerSeason) * 1440 // summer: flax and dry grass
	// a few mornings of finds
	for d := 0; d < 4; d++ {
		w.wildFindsDay()
	}
	try := func(id ItemID, want int) bool {
		for day := 0; day < 12 && p.Inv.Count(id) < want; day++ {
			for _, o := range append([]*Object{}, w.Over.Objects...) {
				if o.Kind == OForage && !o.Hidden && ItemID(o.Var) == id && isWildFind(o) && p.Inv.Count(id) < want {
					w.PickForage(p, o)
				}
			}
			w.wildFindsDay()
		}
		return p.Inv.Count(id) >= want
	}
	gather := func(id ItemID, want int) {
		for day := 0; day < 12 && p.Inv.Count(id) < want; day++ {
			for _, o := range append([]*Object{}, w.Over.Objects...) {
				if p.Inv.Count(id) >= want {
					return
				}
				if o.Kind == OForage && !o.Hidden && ItemID(o.Var) == id && isWildFind(o) {
					w.PickForage(p, o)
				}
			}
			w.wildFindsDay() // come back tomorrow
		}
		if p.Inv.Count(id) < want {
			t.Fatalf("couldn't gather %d %s (got %d)", want, Items[id].Name, p.Inv.Count(id))
		}
	}
	gather(IPlantFibre, 15)
	gather(IStraightBranch, 6)
	gather(IFlint, 2)
	gather(IStone, 1)
	gather(IReed, 6)
	gather(IFirewood, 2)
	make := func(out ItemID) {
		for _, r := range Recipes {
			if r.Station == StHand && r.Out == out && r.canMake(p) {
				r.TakeMaterials(p)
				w.FinishCraft(p, r, r.Strikes)
				return
			}
		}
		t.Fatalf("couldn't make %s by hand", Items[out].Name)
	}
	for i := 0; i < 3; i++ {
		make(ICord)
	}
	make(IStoneAxe)
	make(IStoneHammer)
	make(IScraper)
	// fell a tree for timber
	p.P.Weapon = IStoneAxe
	var tree *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden && o.Var != 3 && o.Bld < 0 {
			if n, _ := timberOf(o); n >= 2 {
				tree = o
				break
			}
		}
	}
	if tree == nil {
		t.Fatal("no tree to fell")
	}
	for i := 0; i < 200 && !tree.Hidden; i++ {
		w.hitObject(p, tree, Items[IStoneAxe].Weapon, false)
	}
	if p.Inv.Count(IWood) < 2 {
		t.Fatalf("felled nothing useful: %d timber", p.Inv.Count(IWood))
	}
	make(IWoodCup)
	make(IWoodBowl)
	if p.Inv.Count(IScraper) == 0 || p.Inv.Count(IStoneHammer) == 0 {
		t.Fatal("the tools were used up")
	}
	// shelter
	make(ICord)
	make(ICord)
	make(ILeanTo)
	if p.Inv.Count(ILeanTo) == 0 {
		t.Fatal("no lean-to")
	}
	// a fire
	tx, ty := w.openMeadow(60, 40, 4, 4)
	px, py := tileCenter(tx+1, ty+1)
	w.Teleport(p, w.Over, px, py)
	p.Dir = DirRight
	msg := w.BuildCampfire(p)
	fire := false
	for _, o := range w.Over.Objects {
		if o.Kind == OCampfire && o.Owner == p && !o.Hidden {
			fire = true
		}
	}
	if !fire {
		t.Fatalf("no fire: %q", msg)
	}
	// water, with a cup
	p.P.Needs.Thirst = 10
	before := p.P.Needs.Thirst
	wx, wy, d, ok := shoreSpot(w.Over, false)
	if !ok {
		t.Skip("no open shore in this world")
	}
	w.Teleport(p, w.Over, wx, wy)
	p.Dir = d
	if w.DrinkFromWater(p) == "" || p.P.Needs.Thirst-before < 69 {
		t.Fatalf("a cup made no difference: %.0f -> %.0f", before, p.P.Needs.Thirst)
	}
	// food: a rod of your own making, worms after rain, and a fish (LIFE §186)
	gather(IWithy, 1)
	if !try(IShell, 1) && !try(IBone, 1) {
		t.Fatal("neither shells by the water nor old bones in the woods for hooks")
	}
	if p.Inv.Count(IPlantFibre) < 2 {
		gather(IPlantFibre, 2)
	}
	make(IFishLine)
	make(IHooks)
	make(IRodHazel)
	if p.Inv.Count(IRodHazel) == 0 {
		t.Fatalf("no rod made by hand (withy %d, line %d, hooks %d)", p.Inv.Count(IWithy), p.Inv.Count(IFishLine), p.Inv.Count(IHooks))
	}
	// worms come up in the rain: out in it for a few hours, picking them up
	for i := 0; i < 24 && p.Inv.Count(IWorm) < 10; i++ {
		w.SetWeather(WRain)
		runMinutes(w, 30)
		for _, o := range w.ObjectsOf(w.Over, OWorm) {
			w.PickWorm(p, o)
		}
	}
	w.SetWeather(WClear)
	if p.Inv.Count(IWorm) == 0 {
		t.Fatal("no worms after rain to bait the hook")
	}
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	sx, sy := s.SpotPos(0)
	w.Teleport(p, w.Over, sx, sy)
	p.Dir = DirRight
	if dirOfSpot(s) < 0 {
		p.Dir = DirLeft
	}
	g.Set.SimpleFishing = true
	caught := false
	for cast := 0; cast < 40 && !caught && p.Inv.Count(IWorm) > 0; cast++ {
		bag := fishInBag(p)
		g.fishT = 0.0001
		g.updatePlayer(1.0/60, false)
		caught = fishInBag(p) > bag
	}
	if !caught {
		_, _, _, fi := w.biteFor(p, w.baitOn(p))
		tx, ty, ok := w.fishTileAhead(p)
		t.Fatalf("forty casts with a hand-made rod and nothing (bite %d, bait %v, worms %d, water %d,%d %v, hour %.1f, swimming %v, seat %v, ui %v)", fi, w.baitOn(p), p.Inv.Count(IWorm), tx, ty, ok, w.Hour(), p.Swimming, p.Seat != nil, g.UI.top() != nil)
	}
	if tackleOf(p).Item != IRodHazel {
		t.Fatal("the catch wasn't on the hand-made rod")
	}
}
