package game

import (
	"strings"
	"testing"
)

// Every kind of bird lives somewhere in the country from the start (here,
// or away for the season), the common ones in the valley, and they're in
// the bestiary's bird pages, locked until seen.
func TestBirdsOfTheCountry(t *testing.T) {
	w := newTestWorld(t)
	ec := w.eco()
	for bi, b := range Birds {
		if !ec.birdAlive(bi) {
			t.Fatalf("no %s anywhere", b.Plural)
		}
	}
	if ec.BirdRng.S == 0 {
		t.Fatal("the birds' chances were never seeded")
	}
	// two worlds grown from the same country don't share their birds
	w2 := newTestWorld(t)
	ec.Regions[0].Birds[0].Adult = 12345
	if w2.eco().Regions[0].Birds[0].Adult == 12345 {
		t.Fatal("two worlds share one flock")
	}
	for _, k := range []string{"sparrow", "robin", "blackbird", "magpie", "crow"} {
		if ec.BirdCount(birdIdx(k), true) == 0 {
			t.Fatalf("no %s in the valley", Birds[birdIdx(k)].Plural)
		}
	}
	rows, idx := w.bestiaryRows()
	n := 0
	for i, r := range rows {
		if idx[i] <= birdRowBase && idx[i] > smallRowBase {
			n++
			if !strings.Contains(r, "???") {
				t.Fatal("a bird unlocked before it was seen")
			}
		}
	}
	if n != len(Birds) {
		t.Fatalf("%d bird rows for %d kinds", n, len(Birds))
	}
	w.birdNoted("robin", "seen")
	if title, lines := w.bestiaryPage(birdRowBase - birdIdx("robin")); title != "Robin" || len(lines) < 3 {
		t.Fatalf("robin page: %q %v", title, lines)
	}
}

// openingRegion: a part of the valley with trees in it, the raiders gone
// so a nest's fate is down to food and time.
func quietValleyRegion(t *testing.T, w *World) *EcoRegion {
	ec := w.eco()
	for _, rg := range ec.Regions {
		if rg.Valley && len(w.valleyNestSites(rg.ID, NestCanopy)) > 4 {
			for oi, o := range Birds {
				if o.Raider > 0 {
					rg.Birds[oi].Adult, rg.Birds[oi].Young = 0, 0
				}
			}
			return rg
		}
	}
	t.Skip("no wooded part of the valley")
	return nil
}

// A bird family: pairs build nests in real trees; the eggs come a couple of
// days later, are sat on, and only the good ones hatch; the chicks are fed
// and leave the nest; the young join the count. Spring nests from the
// valley's own pairs.
func TestBirdFamily(t *testing.T) {
	w := newTestWorld(t)
	ec := w.eco()
	rg := quietValleyRegion(t, w)
	bi := birdIdx("chaffinch")
	b := Birds[bi]
	st := &rg.Birds[bi]
	st.Adult, st.Young, st.Cond = 10, 0, 1
	ec.Nests = nil
	day := ec.Day
	ec.buildNests(rg, bi, b, st, day)
	if len(ec.Nests) == 0 {
		t.Fatal("no nests built")
	}
	for _, n := range ec.Nests {
		o := w.Obj(n.Obj)
		if o == nil || o.Kind != OTree || int(n.TX) != o.TX || int(n.TY) != o.TY {
			t.Fatal("a nest isn't in a real tree")
		}
	}
	young0 := st.Young
	fledged := 0
	for d := 1; d < 20; d++ {
		ec.Day = day + d
		st.Cond = 1
		ec.nestsDay(ec.Day, 0)
		for _, n := range ec.Nests {
			if n.Viable > n.Eggs && n.Hatched == 0 {
				t.Fatal("more good eggs than eggs")
			}
		}
	}
	laid := 0
	for _, n := range ec.Nests {
		if n.Laid != 0 {
			laid++
		}
		if n.Laid != 0 && int(n.Laid)-int(n.Built) < 2 {
			t.Fatal("eggs laid before the nest was built")
		}
		if n.Hatched != 0 && int(n.Hatched)-int(n.Laid) < b.Incubate {
			t.Fatal("hatched before they were sat on long enough")
		}
		if n.Fate == "fledged" && int(ec.Day) < int(n.Hatched)+b.Fledge {
			t.Fatal("fledged too soon")
		}
		fledged += int(n.Fledged)
		if n.Fate == "the eggs never hatched" && n.Viable != 0 {
			t.Fatal("good eggs called bad")
		}
	}
	if laid == 0 || fledged == 0 {
		t.Fatalf("%d nests laid, %d young fledged", laid, fledged)
	}
	if st.Young-young0 != float64(fledged) {
		t.Fatalf("%d fledged but the young went up by %.0f", fledged, st.Young-young0)
	}
	// a starving pair loses its chicks
	ec.Nests = nil
	ec.buildNests(rg, bi, b, st, ec.Day)
	for d := 1; d < 20; d++ {
		ec.Day++
		st.Cond = 0.1
		ec.nestsDay(ec.Day, 0)
	}
	for _, n := range ec.Nests {
		if n.Fledged > 0 && n.Hatched != 0 {
			t.Fatal("chicks fledged from a nest with no food")
		}
	}
}

// Fell a tree with a nest in it and the nest comes down with it; a
// woodcutter who knows may spare it for now; you can see into it first.
func TestTreeNests(t *testing.T) {
	w := newTestWorld(t)
	ec := w.eco()
	rg := quietValleyRegion(t, w)
	bi := birdIdx("woodpigeon")
	st := &rg.Birds[bi]
	st.Adult, st.Cond = 6, 1
	rg.birdAllot[bi] = 3 // room for three pairs here (allotBirds)
	ec.Nests = nil
	ec.buildNests(rg, bi, Birds[bi], st, ec.Day)
	if len(ec.Nests) == 0 {
		t.Fatal("no nest")
	}
	n := ec.Nests[0]
	tree := w.Obj(n.Obj)
	n.Laid, n.Eggs, n.Viable = int32(ec.Day), 2, 2
	if !w.treeHasNest(tree) {
		t.Fatal("the tree doesn't know its nest")
	}
	if l := w.nestLook(tree.ID, tree.TX, tree.TY); len(l) == 0 || !strings.Contains(l[0], "egg") {
		t.Fatalf("looking up: %v", l)
	}
	if a := w.objectAction(w.Player, tree); a != "Look up into the tree" && a != "Climb the tree" {
		t.Fatalf("tree offers %q", a)
	}
	spared := 0
	cutter := w.ByName["Tobin Reed"]
	for i := 0; i < 50; i++ {
		if w.spareTree(cutter, tree) {
			spared++
		}
	}
	if spared == 0 {
		t.Fatal("no woodcutter ever spares a tree with a nest")
	}
	w.FellTree(tree)
	if n.active() || !strings.Contains(n.Fate, "tree") || n.Eggs != 0 {
		t.Fatalf("the nest survived the felling: %+v", n)
	}
}

// Nest boxes: a box put up is a hole for the birds that nest in holes,
// taken when they're short of them.
func TestNestBox(t *testing.T) {
	w := newTestWorld(t)
	ec := w.eco()
	rg := quietValleyRegion(t, w)
	m := w.Over
	var bx *Object
	for y := rg.Y0 + 2; y < rg.Y1-2 && bx == nil; y++ {
		for x := rg.X0 + 2; x < rg.X1-2 && bx == nil; x++ {
			if m.At(x, y) == TGrass && m.Walkable(x, y) && w.objAtTile(m, x, y) == nil {
				bx = w.makePenPiece(m, INestBox, x, y)
			}
		}
	}
	if bx == nil || bx.Kind != ONestBox {
		t.Fatal("no box")
	}
	found := false
	for _, s := range w.valleyNestSites(rg.ID, NestBox) {
		found = found || s.Obj == bx.ID
	}
	if !found || !ec.isBox(bx.ID) {
		t.Fatal("the box isn't a nest site")
	}
	if w.objectAction(w.Player, bx) != "Look in the nest box" || !strings.Contains(w.lookInBox(bx), "empty") {
		t.Fatalf("an empty box: %q", w.lookInBox(bx))
	}
	bi := birdIdx("bluetit")
	st := &rg.Birds[bi]
	st.Adult = 400
	rg.birdAllot[bi] = 2 // room here for a pair or two of tits (allotBirds)
	// the starlings have every hole in the trees already
	ec.Nests = nil
	si := birdIdx("starling")
	for _, s := range w.valleyNestSites(rg.ID, NestCavity) {
		for k := 0; k < s.Cap; k++ {
			ec.Nests = append(ec.Nests, &Nest{ID: ec.nextNestID(), Sp: uint8(si), Region: uint8(rg.ID), Site: NestCavity, TX: int16(s.TX), TY: int16(s.TY), Obj: s.Obj, Built: int32(ec.Day), Fed: 1})
		}
	}
	ec.buildNests(rg, bi, Birds[bi], st, ec.Day)
	in := false
	for _, n := range ec.Nests {
		if n.Obj == bx.ID && n.Site == NestBox {
			in = true
		}
	}
	if !in {
		t.Fatal("blue tits short of holes didn't take the box")
	}
	if l := w.lookInBox(bx); !strings.Contains(l, "blue tit") {
		t.Fatalf("looking in the box: %q", l)
	}
	if n := w.birdNote("bluetit"); n == nil || n.Nests == 0 {
		t.Fatal("the nest in the box isn't in your bird book")
	}
}

// The birds eat from the same country: hawks take real voles, herons and
// kingfishers real fish.
func TestBirdsEatTheCountry(t *testing.T) {
	w := newTestWorld(t)
	ec := w.eco()
	vi := spIdx("vole")
	var meadow, water *EcoRegion
	for _, rg := range ec.Regions {
		if meadow == nil && rg.Agg[vi] > 20 {
			meadow = rg
		}
		if water == nil && rg.Water > 50 && len(rg.Fish) == len(Fishes) {
			water = rg
		}
	}
	if meadow == nil || water == nil {
		t.Skip("no meadow with voles or water with fish")
	}
	ki := birdIdx("kestrel")
	meadow.Birds[ki].Adult = 30
	v0 := meadow.Agg[vi]
	ec.birdsEat(meadow, ec.Day, 1)
	if meadow.Agg[vi] >= v0 {
		t.Fatal("the kestrels took no voles")
	}
	hi := birdIdx("heron")
	water.Birds[hi].Adult = 40
	fish0 := 0.0
	for fi, f := range Fishes {
		if f.AvgOz <= 8 {
			fish0 += water.Fish[fi].Young
		}
	}
	ec.birdsEat(water, ec.Day, 1)
	fish1 := 0.0
	for fi, f := range Fishes {
		if f.AvgOz <= 8 {
			fish1 += water.Fish[fi].Young
		}
	}
	if fish1 >= fish0 {
		t.Fatal("the herons took no fish")
	}
}

// Thirty years left alone: no kind of bird is lost, and the swallows go and
// come back with the seasons.
func TestBirdsKeepGoing(t *testing.T) {
	ec := NewEcosystem(777, 4)
	si := birdIdx("swallow")
	sawAway, sawHere := false, false
	for d := 0; d < 30*DaysPerYear; d++ {
		ec.Step()
		if d%5 == 0 {
			here := ec.BirdCount(si, false)
			if here == 0 {
				sawAway = true
			} else {
				sawHere = true
			}
		}
	}
	for bi, b := range Birds {
		if _, gone := ec.BirdExtinct(bi); gone {
			t.Fatalf("the %s died out in thirty years", b.Plural)
		}
	}
	if !sawAway || !sawHere {
		t.Fatal("the swallows didn't come and go")
	}
}

// Birds and nests come through a save.
func TestBirdsSave(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	ec := w.eco()
	rg := quietValleyRegion(t, w)
	bi := birdIdx("blackbird")
	rg.Birds[bi].Adult = 17
	ec.Nests = nil
	ec.buildNests(rg, bi, Birds[bi], &rg.Birds[bi], ec.Day)
	nn := len(ec.Nests)
	if nn == 0 {
		t.Fatal("no nests")
	}
	w.birdNoted("blackbird", "seen")
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	ec2 := g.W.eco()
	if ec2.Regions[rg.ID].Birds[bi].Adult != 17 || len(ec2.Nests) != nn || g.W.birdNote("blackbird") == nil {
		t.Fatal("birds didn't survive a save")
	}
}

// SIN: the census of the birds, the nests about you, and a kind's numbers
// set.
func TestSinBirds(t *testing.T) {
	g := newTestGame(t)
	out, err := g.SinExec("eco birds")
	if err != nil || !strings.Contains(out, "Robin") || !strings.Contains(out, "Golden eagle") {
		t.Fatalf("eco birds: %q %v", out, err)
	}
	w := g.W
	if out, err = g.SinExec("eco birdset robin 77"); err == nil || !strings.Contains(err.Error(), "valley") {
		t.Fatalf("birdset indoors: %q %v", out, err)
	}
	for _, rg := range w.eco().Regions {
		if rg.Valley {
			x, y := (rg.X0+rg.X1)/2, (rg.Y0+rg.Y1)/2
			w.Teleport(w.Player, w.Over, float64(x*TS+TS/2), float64(y*TS+TS/2))
			break
		}
	}
	if out, err = g.SinExec("eco birdset robin 77"); err != nil || !strings.Contains(out, "77 robins") {
		t.Fatalf("birdset: %q %v", out, err)
	}
	ri := w.ecoRegionAt(w.Player.Map, w.Player.X, w.Player.Y)
	if ri < 0 || w.eco().Regions[ri].Birds[birdIdx("robin")].Adult != 77 {
		t.Fatal("birdset changed nothing")
	}
	if _, err = g.SinExec("eco birdset dragon 3"); err == nil {
		t.Fatal("set a bird that isn't one")
	}
	if out, err = g.SinExec("eco insight"); err != nil || !strings.Contains(out, "In sight") {
		t.Fatalf("eco insight: %q %v", out, err)
	}
	if out, err = g.SinExec("eco nests"); err != nil || out == "" {
		t.Fatalf("eco nests: %q %v", out, err)
	}
}
