package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// fishIn: a kind's catchable fish in one water.
func fishIn(ec *Eco, ri int, key string) float64 {
	fi := fishIdx(key)
	return ec.Regions[ri].Fish[fi].hookable(Fishes[fi])
}

// A century of the waters left alone: every kind that lives in the Wend
// is still there, nothing has died out, the salmon still run up the
// valley in autumn, and the peat pools of the moor still hold no fish.
func TestFishStocksPersist(t *testing.T) {
	ec := NewEcosystem(2, 4)
	moor := -1
	for ri, rg := range ec.Regions {
		if rg.Kind == WPeat {
			moor = ri
		}
	}
	if moor < 0 {
		t.Fatal("no peat moor")
	}
	sawRun := false
	for y := 0; y < 100; y++ {
		for d := 0; d < DaysPerYear; d++ {
			ec.Step()
			if ec.season(ec.Day) == 2 && emod(ec.Day, DaysPerSeason) == 5 && fishIn(ec, 3, "salmon") >= 1 {
				sawRun = true
			}
		}
	}
	for fi, f := range Fishes {
		if !ec.fishAlive(fi) {
			t.Errorf("%s died out in a century with nobody fishing", f.Plural)
		}
		if ec.fishValleyKind(fi) {
			if _, v := ec.fishCount(fi); v == 0 {
				t.Errorf("no %s left in the Wend", f.Plural)
			}
		}
	}
	if !sawRun {
		t.Error("the salmon never ran up the valley")
	}
	for fi := range Fishes {
		if ec.Regions[moor].Fish[fi].count() > 0 {
			t.Errorf("%s in the peat pools", Fishes[fi].Plural)
		}
	}
	t.Logf("after 100 years: %s", ec.FishCensusLine())
}

// Fished hard, a reach holds fewer fish and catches fall; left alone it
// fills again from its own spawning and from fish moving in. Nothing is
// restocked by magic: the only fish that come back are born or swim in.
func TestOverfishingAndRecovery(t *testing.T) {
	ec := NewEcosystem(777, 4)
	r := e.NewRand(7)
	trout0 := fishIn(ec, 3, "trout")
	perch0 := fishIn(ec, 3, "perch")
	var first, last int
	for y := 0; y < 8; y++ {
		got := 0
		for d := 0; d < DaysPerYear; d++ {
			ec.Step()
			for _, ri := range []int{0, 3, 6} {
				got += ec.Angle(ri, 120, r)
			}
		}
		if y == 0 {
			first = got
		}
		last = got
	}
	trout1, perch1 := fishIn(ec, 3, "trout"), fishIn(ec, 3, "perch")
	if trout1 > trout0*0.6 || perch1 > perch0*0.5 || last >= first {
		t.Fatalf("eight years' hard fishing: trout %.0f→%.0f, perch %.0f→%.0f, catch %d→%d", trout0, trout1, perch0, perch1, first, last)
	}
	for y := 0; y < 15; y++ {
		for d := 0; d < DaysPerYear; d++ {
			ec.Step()
		}
	}
	trout2, perch2 := fishIn(ec, 3, "trout"), fishIn(ec, 3, "perch")
	if trout2 < trout0*0.75 || perch2 < perch0*0.6 {
		t.Fatalf("fifteen years' rest: trout %.0f (was %.0f, fished to %.0f), perch %.0f (was %.0f, fished to %.0f)", trout2, trout0, trout1, perch2, perch0, perch1)
	}
	t.Logf("trout %.0f → %.0f → %.0f, perch %.0f → %.0f → %.0f; catch %d → %d a year", trout0, trout1, trout2, perch0, perch1, perch2, first, last)
}

// The sturgeon are few and slow: net every one that comes up the rivers
// and within a few decades they're gone for good, and stay gone.
func TestSturgeonCanBeLost(t *testing.T) {
	ec := NewEcosystem(5, 4)
	fi := fishIdx("sturgeon")
	years := 0
	for ; years < 80 && ec.fishAlive(fi); years++ {
		for d := 0; d < DaysPerYear; d++ {
			ec.Step()
			for ri := range ec.Regions {
				if len(ec.Regions[ri].Fish) == len(Fishes) {
					ec.TakeFish(ri, fi, 1000)
				}
			}
		}
	}
	if ec.fishAlive(fi) {
		t.Fatal("eighty years of netting every sturgeon run and they're still about")
	}
	if _, ok := ec.Extinct["fish:sturgeon"]; !ok {
		t.Fatal("their passing wasn't noted")
	}
	for y := 0; y < 30; y++ {
		for d := 0; d < DaysPerYear; d++ {
			ec.Step()
		}
	}
	if ec.fishAlive(fi) {
		t.Fatal("sturgeon came back from nowhere")
	}
	t.Logf("the sturgeon lasted %d years of netting", years)
}

// Cut-off tarns hold whichever fish happened to reach them, so the fell
// waters differ from world to world.
func TestTarnsDifferByWorld(t *testing.T) {
	seen := map[string]bool{}
	for seed := uint64(1); seed <= 8; seed++ {
		ec := NewEcosystem(seed, 0)
		key := ""
		for _, rg := range ec.Regions {
			if rg.Kind != WTarn {
				continue
			}
			for fi, f := range Fishes {
				if rg.Fish[fi].count() > 0 {
					key += f.Key + ","
				}
			}
			key += "|"
		}
		seen[key] = true
	}
	if len(seen) < 2 {
		t.Fatalf("every world's tarns hold the same fish: %v", seen)
	}
}

// A fish on your hook is one out of the water: the reach holds one fewer
// of that kind. One that gets away is still there. It goes in the
// bestiary with its weight, and you get better at it.
func TestCatchTakesFromWater(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	sx, sy := s.SpotPos(0)
	w.Teleport(p, w.Over, sx, sy)
	p.Dir = DirRight
	if dirOfSpot(s) < 0 {
		p.Dir = DirLeft
	}
	c, ok := w.castFor(p, IWorm)
	if !ok {
		t.Fatal("no water ahead of the spot")
	}
	ec := w.eco()
	before := make([]float64, len(Fishes))
	for fi, f := range Fishes {
		before[fi] = ec.Regions[c.Region].Fish[fi].hookable(f)
	}
	var got ItemID
	for i := 0; i < 300 && got == INone; i++ {
		got = w.resolveCast(p, INone)
	}
	if got == INone {
		t.Fatal("three hundred casts and nothing landed")
	}
	fi := fishOfItem(got)
	for k, f := range Fishes {
		now := ec.Regions[c.Region].Fish[k].hookable(f)
		want := before[k]
		if k == fi {
			want--
		}
		if now != want {
			t.Fatalf("%s: %.1f in the water before, %.1f after (landed a %s)", f.Key, before[k], now, Fishes[fi].Key)
		}
	}
	n := p.P.Angling[Fishes[fi].Key]
	if n == nil || n.Caught != 1 || n.Best <= 0 || n.BestAt == "" || p.P.Skill("fishing") <= 0 || p.Inv.Count(got) != 1 {
		t.Fatalf("not logged: %+v, skill %.2f", n, p.P.Skill("fishing"))
	}
	if title, lines := w.bestiaryPage(-1 - fi); title != Fishes[fi].Name || len(lines) < 3 {
		t.Fatalf("bestiary page: %q %v", title, lines)
	}
	rows, idx := w.bestiaryRows()
	found := false
	for i, r := range rows {
		found = found || idx[i] == -1-fi && r == "~ "+Fishes[fi].Name
	}
	if !found {
		t.Fatalf("not in the bestiary list: %v", rows)
	}
}

// Fish from any bank: face open water and the line goes in.
func TestFishFromAnyBank(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	ec := w.eco()
	bx, by, wx, _, ok := w.bankIn(0)
	if !ok {
		t.Fatal("no bank in the north of the valley")
	}
	x, y := tileCenter(bx, by)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirRight
	if wx < bx {
		p.Dir = DirLeft
	}
	it := w.FindInteract(p)
	if it == nil || !it.Bank || it.Label != "Fish here" {
		t.Fatalf("facing the water: %+v", it)
	}
	g.doInteract(it)
	if g.fishT <= 0 {
		t.Fatal("no line in the water")
	}
	c, _ := w.castFor(p, IWorm)
	if c.Region != 0 || ec.BiteChance(c) <= 0 {
		t.Fatalf("cast into region %d, chance %.2f", c.Region, ec.BiteChance(c))
	}
	// facing away from the water, nothing
	p.Dir = DirUp
	if it := w.FindInteract(p); it != nil && it.Bank {
		t.Fatal("offered to fish facing dry land")
	}
}

// The fish come through a save, every water and the sea.
func TestFishSaveLoad(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	ec := w.eco()
	ec.TakeFish(3, fishIdx("trout"), 25)
	before := ec.FishCensusLine()
	sea := ec.Sea[fishIdx("salmon")]
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	ec2 := g.W.eco()
	if got := ec2.FishCensusLine(); got != before {
		t.Fatalf("before %s\nafter  %s", before, got)
	}
	if ec2.Sea[fishIdx("salmon")] != sea {
		t.Fatal("the salmon at sea changed")
	}
	// a save from before the fish were counted gets its waters stocked
	s := ec2.save()
	s.Sea = nil
	for i := range s.Regions {
		s.Regions[i].Fish = nil
	}
	g.W.loadEco(s)
	if a, v := g.W.Eco.fishCount(fishIdx("trout")); a == 0 || v == 0 {
		t.Fatal("an older save's waters are empty")
	}
}

// Land a fish and, while it's still alive in the keepnet, let it go at
// the water: it's back among the fish of that reach. A dead one can't be.
func TestCatchAndRelease(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	sx, sy := s.SpotPos(0)
	w.Teleport(p, w.Over, sx, sy)
	p.Dir = DirRight
	if dirOfSpot(s) < 0 {
		p.Dir = DirLeft
	}
	c, _ := w.castFor(p, IWorm)
	var got ItemID
	for i := 0; i < 300 && got == INone; i++ {
		got = w.resolveCast(p, INone)
	}
	if got == INone {
		t.Fatal("nothing landed")
	}
	fi := fishOfItem(got)
	ec := w.eco()
	before := ec.Regions[c.Region].Fish[fi].hookable(Fishes[fi])
	if !w.canRelease(p, got) {
		t.Fatal("can't let a fresh fish go at the water")
	}
	if msg := w.ReleaseFish(p, got); !strings.Contains(msg, "back into the water") {
		t.Fatalf("releasing: %q", msg)
	}
	if after := ec.Regions[c.Region].Fish[fi].hookable(Fishes[fi]); after != before+1 || p.Inv.Count(got) != 0 {
		t.Fatalf("released fish: %.1f → %.1f in the water, %d in the bag", before, after, p.Inv.Count(got))
	}
	if n := p.P.Angling[Fishes[fi].Key]; n == nil || n.Released != 1 {
		t.Fatalf("not noted: %+v", n)
	}
	// one kept too long is dead
	p.Inv.Add(got, 1)
	p.P.Live = append(p.P.Live, LiveFish{Item: got, Clock: w.Clock, Oz: 10, Age: 3})
	w.Clock += keepnetMinutes + 30
	if w.canRelease(p, got) {
		t.Fatal("a fish two hours out of the water swam off")
	}
}

// When the catches are thin, the fishers rest the worst-fished reach for
// the spawning, post it, keep off it themselves, and don't like seeing
// anyone fish it; small fish go back meanwhile.
func TestFishersRestAPoorReach(t *testing.T) {
	w := newTestWorld(t)
	w.FishTally = [][2]float64{{20, 6}, {}, {}, {40, 2}, {}, {}, {30, 5}, {}, {}}
	w.fishClosingDay()
	if !w.fishClosed(3) || w.fishClosed(0) || w.fishClosed(6) {
		t.Fatalf("closed: %v", w.FishClosed)
	}
	found := false
	for _, n := range w.Notices {
		found = found || strings.Contains(n, "no fishing in "+w.Eco.Regions[3].Name)
	}
	if !found {
		t.Fatalf("not posted: %v", w.Notices)
	}
	for i := 0; i < 50; i++ {
		if w.fishersReach() == 3 {
			t.Fatal("a fisher chose the closed reach")
		}
	}
	var wen *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleFisher {
			wen = a
		}
	}
	if wen == nil {
		t.Skip("no fisher")
	}
	p := w.Player
	w.Teleport(p, w.Over, wen.X+20, wen.Y)
	r0 := wen.NPC.R(p.ID).Respect
	w.closedWaterSeen(p, 3)
	if wen.NPC.R(p.ID).Respect >= r0 {
		t.Fatal("the fisher didn't mind")
	}
	// reopened when its time is up
	w.Clock += float64(w.FishClosed[3]-w.Day()+1) * 1440
	w.fishClosingDay()
	if w.fishClosed(3) {
		t.Fatal("still closed after its time")
	}
}

// Bait: grubs from the woodpiles (not in winter, not twice a day), only a
// pocketful without a tin, a chosen bait goes on the hook, flies outlast
// a fish or two, each bait draws its own fish, nets bring up minnows from
// the stock, and loose worms die faster than tinned ones.
func TestBait(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	atSeason(w, 1)
	piles := w.ObjectsOf(w.Over, OWoodpile)
	if len(piles) == 0 {
		t.Fatal("no woodpiles")
	}
	if w.objectAction(p, piles[0]) != "Pick grubs from the bark" {
		t.Fatalf("woodpile action %q", w.objectAction(p, piles[0]))
	}
	if msg := w.PickGrubs(p, piles[0]); !strings.Contains(msg, "grub") || p.Inv.Count(IGrub) == 0 {
		t.Fatalf("no grubs: %q", msg)
	}
	n := p.Inv.Count(IGrub)
	if msg := w.PickGrubs(p, piles[0]); !strings.Contains(msg, "already") || p.Inv.Count(IGrub) != n {
		t.Fatalf("picked the same pile twice: %q", msg)
	}
	// a pocketful at most without a tin
	p.Inv.Add(IWorm, 10-n)
	if msg := w.PickGrubs(p, piles[1]); !strings.Contains(msg, "bait tin") {
		t.Fatalf("over a pocketful: %q (%d live bait)", msg, liveBaitCount(p))
	}
	p.Inv.Add(IBaitTin, 1)
	if msg := w.PickGrubs(p, piles[1]); !strings.Contains(msg, "grub") || liveBaitCount(p) <= 10 {
		t.Fatalf("with a tin: %q", msg)
	}
	// choose the bait
	if msg := w.SetBait(p, IGrub); !strings.Contains(msg, "grubs") || w.baitOn(p) != IGrub {
		t.Fatalf("setting bait: %q", msg)
	}
	// each bait its fish
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	sx, sy := s.SpotPos(0)
	w.Teleport(p, w.Over, sx, sy)
	p.Dir = DirRight
	if dirOfSpot(s) < 0 {
		p.Dir = DirLeft
	}
	ec := w.eco()
	share := func(bait ItemID, key string) float64 {
		c, _ := w.castFor(p, bait)
		ws, tot := ec.biteWeights(c)
		return ws[fishIdx(key)] / tot
	}
	if share(IFly, "trout") <= share(IBreadPaste, "trout") || share(IBreadPaste, "roach") <= share(IFly, "roach") || share(IMinnow, "pike") <= share(IWorm, "pike") {
		t.Fatalf("baits don't sort the fish: fly trout %.2f, paste trout %.2f; paste roach %.2f, fly roach %.2f; minnow pike %.3f, worm pike %.3f",
			share(IFly, "trout"), share(IBreadPaste, "trout"), share(IBreadPaste, "roach"), share(IFly, "roach"), share(IMinnow, "pike"), share(IWorm, "pike"))
	}
	// a fly isn't used up by a cast
	p.Inv.Add(IFly, 8)
	w.SetBait(p, IFly)
	if w.baitOn(p) != IFly || p.Inv.Count(IFly) != 8 {
		t.Fatal("a fly was used up by casting it")
	}
	// a net in the shallows brings up little fish, out of the stock
	bx, by, ok := bankBy(w)
	if !ok {
		t.Skip("no bank by shallows")
	}
	x, y := tileCenter(bx, by)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirRight
	tx, ty, _ := w.shallowAhead(p)
	cx, cy := tileCenter(tx, ty)
	ri := w.ecoRegionAt(w.Over, cx, cy)
	before := fishIn(ec, ri, "minnow") + fishIn(ec, ri, "gudgeon") + fishIn(ec, ri, "crayfish")
	got := 0
	for i := 0; i < 20; i++ {
		if strings.Contains(w.NetShallows(p), "Out of the shallows") {
			got++
		}
	}
	taken := p.Inv.Count(IMinnow) + p.Inv.Count(IGudgeon) + p.Inv.Count(ICrayfish)
	after := fishIn(ec, ri, "minnow") + fishIn(ec, ri, "gudgeon") + fishIn(ec, ri, "crayfish")
	if got == 0 || taken == 0 || before-after != float64(taken) {
		t.Fatalf("netting: %d hauls, %d fish in the bag, %.0f → %.0f in the water", got, taken, before, after)
	}
	// loose worms die faster than tinned ones
	w.Survival = 2
	loose, tinned := 0, 0
	for trial := 0; trial < 2; trial++ {
		p.Inv = NewInv()
		p.Inv.Add(IWorm, 10)
		if trial == 1 {
			p.Inv.Add(IBaitTin, 1)
		}
		for d := 0; d < 3; d++ {
			w.spoilDay()
		}
		if trial == 0 {
			loose = p.Inv.Count(IWorm)
		} else {
			tinned = p.Inv.Count(IWorm)
		}
	}
	if loose >= tinned {
		t.Fatalf("worms in a pocket (%d left) kept as well as in a tin (%d)", loose, tinned)
	}
}

// Strike and reel: the float goes under and you must strike in time or
// it's gone; hooked, you reel while it rests and ease off when it runs,
// and it comes to the bank; reel hard through a big pike's runs and the
// line snaps, and the pike is still in the river. Simple fishing plays it
// out for you.
func TestStrikeAndReel(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	g.Set.SimpleFishing = false
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	sx, sy := s.SpotPos(0)
	w.Teleport(p, w.Over, sx, sy)
	p.Dir = DirRight
	if dirOfSpot(s) < 0 {
		p.Dir = DirLeft
	}
	p.Inv.Add(IWorm, 400)
	frame := func(strike bool) {
		if strike {
			g.In.SetAction(e.AInteract, true)
		}
		g.updatePlayer(1.0/60, false)
		g.In.EndTick()
		g.In.SetAction(e.AInteract, false)
	}
	bite := func() bool {
		for i := 0; i < 300; i++ {
			g.fishT = 0.0001
			frame(false)
			if g.fight != nil {
				return true
			}
		}
		return false
	}
	if !bite() {
		t.Fatal("three hundred casts and never a bite")
	}
	ec := w.eco()
	f := g.fight
	before := ec.Regions[f.Cast.Region].Fish[f.Fi].hookable(Fishes[f.Fi])
	for i := 0; i < 200 && g.fight != nil; i++ {
		frame(false) // watching the float go under and doing nothing
	}
	if g.fight != nil || ec.Regions[f.Cast.Region].Fish[f.Fi].hookable(Fishes[f.Fi]) != before {
		t.Fatal("a missed bite should leave the fish where it was")
	}
	// strike and play it properly
	landed := 0
	for tries := 0; tries < 6 && landed == 0; tries++ {
		if !bite() {
			t.Fatal("no bite")
		}
		frame(true)
		if g.fight == nil || g.fight.Phase != fightPlay {
			t.Fatal("striking didn't hook it")
		}
		bag := fishInBag(p)
		for i := 0; i < 6000 && g.fight != nil; i++ {
			p.St = p.MaxSt
			frame(g.fight.Run <= 0 && g.fight.Tension < 0.75)
		}
		if g.fight != nil {
			t.Fatal("a fight that never ends")
		}
		if fishInBag(p) == bag+1 {
			landed++
		}
	}
	if landed == 0 {
		t.Fatal("played carefully, six fish and not one landed")
	}
	// haul a big pike in through its runs and the line goes
	pike := fishIdx("pike")
	c, _ := w.castFor(p, IWorm)
	tx, ty, _ := w.fishTileAhead(p)
	pk := ec.Regions[c.Region].Fish[pike].hookable(Fishes[pike])
	g.fight = &fishFight{Phase: fightPlay, Cast: c, TX: tx, TY: ty, Bait: IWorm, Fi: pike, Oz: 420, Dist: 1, Tension: 0.35, Stam: 1}
	for i := 0; i < 6000 && g.fight != nil; i++ {
		p.St = p.MaxSt
		frame(true)
	}
	if g.fight != nil || p.Inv.Count(IPike) > 0 || ec.Regions[c.Region].Fish[pike].hookable(Fishes[pike]) != pk {
		t.Fatalf("hauling a big pike in by force: fight %v, pike in bag %d", g.fight != nil, p.Inv.Count(IPike))
	}
	// simple fishing never asks for a strike
	g.Set.SimpleFishing = true
	for i := 0; i < 50; i++ {
		g.fishT = 0.0001
		frame(false)
		if g.fight != nil {
			t.Fatal("simple fishing started a fight")
		}
	}
}

// Tackle: a hand line casts one tile out, a hazel rod two, an ash rod
// three; better rods take more strain and worn ones less; a rod worn
// through cracks when a line parts; without a landing net some big fish
// flap off at the bank; without a keepnet a fish dies before long.
func TestTackle(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	m := w.Over
	// a bank with three tiles of water ahead
	bx, by, dir, found := 0, 0, DirRight, false
	for y := 0; y < m.H && !found; y++ {
		for x := 1; x < m.W-4 && !found; x++ {
			if !m.Walkable(x, y) || m.At(x, y).IsWater() || m.BldAt(x, y) >= 0 {
				continue
			}
			if m.At(x+1, y).IsWater() && m.At(x+2, y).IsWater() && m.At(x+3, y).IsWater() {
				bx, by, dir, found = x, y, DirRight, true
			}
		}
	}
	if !found {
		t.Skip("no wide water")
	}
	x, y := tileCenter(bx, by)
	w.Teleport(p, m, x, y)
	p.Dir = dir
	reach := func() int {
		tx, _, ok := w.fishTileAhead(p)
		if !ok {
			return 0
		}
		return tx - bx
	}
	if r := reach(); r != 1 {
		t.Fatalf("a hand line reaches %d tiles", r)
	}
	p.Inv.Add(IRodHazel, 1)
	if r := reach(); r != 2 {
		t.Fatalf("a hazel rod reaches %d tiles", r)
	}
	p.Inv.Add(IRodAsh, 1)
	if r := reach(); r != 3 {
		t.Fatalf("an ash rod reaches %d tiles", r)
	}
	if !(tackles[0].Snap < tackles[1].Snap && tackles[1].Snap < tackles[2].Snap) {
		t.Fatal("better rods should take more strain")
	}
	p.Inv.Take(IRodAsh, 1)
	fresh := snapAt(p, tackleOf(p))
	p.P.Wear = map[ItemID]float64{IRodHazel: 0.95}
	if snapAt(p, tackleOf(p)) >= fresh {
		t.Fatal("a worn rod takes as much strain as a sound one")
	}
	w.wearRod(p, true)
	if p.Inv.Count(IRodHazel) != 0 {
		t.Fatal("a rod worn right through survived a parted line")
	}
	// the landing net
	c, _ := w.castFor(p, IWorm)
	tx, ty, _ := w.fishTileAhead(p)
	trout := fishIdx("trout")
	land := func() (landed int) {
		for i := 0; i < 40; i++ {
			g.fight = &fishFight{Phase: fightPlay, Cast: c, TX: tx, TY: ty, Fi: trout, Oz: 120, Dist: 0.0001, Tension: 0.3, Stam: 0.1}
			before := p.Inv.Count(IFish)
			for k := 0; k < 30 && g.fight != nil; k++ {
				g.In.SetAction(e.AInteract, true)
				g.updatePlayer(1.0/60, false)
				g.In.EndTick()
			}
			g.fight = nil
			if p.Inv.Count(IFish) > before {
				landed++
			}
		}
		return
	}
	without := land()
	p.Inv.Add(ILandingNet, 1)
	with := land()
	if with != 40 || without >= with {
		t.Fatalf("big trout landed: %d of 40 without a net, %d with", without, with)
	}
	// the keepnet
	p.P.Live = []LiveFish{{Item: IFish, Clock: w.Clock, Oz: 12, Age: 4}}
	w.Clock += 30
	if w.canRelease(p, IFish) {
		t.Fatal("half an hour out of the water without a keepnet and it's still alive")
	}
	p.Inv.Add(IKeepnet, 1)
	if !w.canRelease(p, IFish) {
		t.Fatal("a keepnet doesn't keep it alive")
	}
	// the store sells rods
	store := w.BuildingByKind(BStore)
	if store == nil || store.StockTarget[IRodHazel] == 0 || store.StockTarget[IHooks] == 0 {
		t.Fatal("the store has no rods or hooks")
	}
}
