package game

import (
	"strings"
	"testing"
)

// Bird feeding: seed scattered is a real pile; the seed-eating birds that
// live there find it in time and eat it a peck at a time; with no
// seed-eaters about it lies untouched and nothing turns up to eat it.
func TestBirdFeeding(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 4))
	p := w.Player
	p.Inv.Add(IBirdSeed, 3)
	p.Dir = DirDown
	before := map[int]float64{}
	ri := w.ecoRegionAt(p.Map, p.X, p.Y)
	rg := w.Eco.Regions[ri]
	for bi := range Birds {
		before[bi] = rg.Birds[bi].count()
	}
	msg := w.ScatterSeed(p)
	if len(w.BirdFood) != 1 || p.Inv.Count(IBirdSeed) != 2 || !strings.Contains(msg, "scatter") {
		t.Fatalf("scattering: %q, %d piles", msg, len(w.BirdFood))
	}
	fp := w.BirdFood[0]
	start := fp.Left
	// step back and watch (nothing comes down to seed at your feet)
	w.Teleport(p, p.Map, p.X, p.Y-5*TS)
	ate := map[string]bool{}
	for i := 0; i < 240 && fp.Left > 0.01; i++ {
		runMinutes(w, 1)
		for _, b := range w.LiveBirds {
			if b.Food != nil && b.Food.Pile == fp {
				ate[Birds[b.Sp].Key] = true
				if !seedEater(Birds[b.Sp]) {
					t.Fatalf("a %s at the seed", Birds[b.Sp].Name)
				}
				if rg.Birds[b.Sp].count() < 0.5 {
					t.Fatal("a bird at the seed that doesn't live here")
				}
			}
		}
	}
	if fp.Left >= start || len(ate) == 0 {
		t.Fatalf("the seed lay untouched (%.1f of %.1f left)", fp.Left, start)
	}
	// nothing was conjured up to eat it
	for bi := range Birds {
		if rg.Birds[bi].count() > before[bi]+0.01 {
			t.Fatalf("more %s than before the seed went down", Birds[bi].Plural)
		}
	}
	// no seed-eaters: it lies there
	for bi, b := range Birds {
		if seedEater(b) {
			rg.Birds[bi] = BirdStock{}
		}
	}
	w.BirdFood = nil
	w.Teleport(p, p.Map, p.X, p.Y+5*TS)
	w.ScatterSeed(p)
	fp = w.BirdFood[0]
	w.Teleport(p, p.Map, p.X, p.Y-5*TS)
	runMinutes(w, 120)
	if fp.Left < handful-0.01 {
		t.Fatal("seed eaten where no seed-eaters live")
	}
	for _, b := range w.LiveBirds {
		if b.Food != nil && b.Food.Pile == fp {
			t.Fatalf("a %s at seed where none should come", Birds[b.Sp].Name)
		}
	}
}

// A hanging feeder only the small birds use; a bird table the pigeons too.
// A bird bath
// needs carried water and dries out. Piles of seed come through a save.
func TestFeedersAndBath(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	outdoorsAt(t, w, nearTrees(w, 4))
	p := w.Player
	m := p.Map
	tx, ty := p.TileXY()
	var feeder, table, bath *Object
	for dy := 2; dy < 8 && (feeder == nil || table == nil || bath == nil); dy++ {
		for dx := -6; dx <= 6; dx++ {
			x, y := tx+dx, ty+dy
			if m.At(x, y) != TGrass || !m.Walkable(x, y) || m.BldAt(x, y) >= 0 || w.objAtTile(m, x, y) != nil {
				continue
			}
			switch {
			case feeder == nil:
				feeder = w.makePenPiece(m, IHangingFeeder, x, y)
			case table == nil:
				table = w.makePenPiece(m, IBirdTable, x, y)
			case bath == nil:
				bath = w.makePenPiece(m, IBirdBath, x, y)
			}
		}
	}
	if feeder == nil || table == nil || bath == nil {
		t.Skip("no room")
	}
	if !strings.Contains(w.FillFeeder(p, feeder), "no bird seed") {
		t.Fatal("filled a feeder from nothing")
	}
	p.Inv.Add(IBirdSeed, 8)
	w.FillFeeder(p, feeder)
	w.FillFeeder(p, table)
	if feeder.Items[IBirdSeed] != 4 || table.Items[IBirdSeed] != 4 || p.Inv.Count(IBirdSeed) != 0 {
		t.Fatalf("feeder %d, table %d", feeder.Items[IBirdSeed], table.Items[IBirdSeed])
	}
	big, small := false, false
	for i := 0; i < 300; i++ {
		runMinutes(w, 1)
		for _, b := range w.LiveBirds {
			if b.Food != nil && b.Food.Obj == feeder && Birds[b.Sp].Size > 1 {
				t.Fatalf("a %s at the hanging feeder", Birds[b.Sp].Name)
			}
			if b.Food != nil && b.Food.Obj == table {
				if Birds[b.Sp].Size > 1 {
					big = true
				} else {
					small = true
				}
			}
		}
	}
	if feeder.Items[IBirdSeed] >= 4 && table.Items[IBirdSeed] >= 4 {
		t.Fatal("nothing taken from the feeders")
	}
	if !small && !big {
		t.Fatal("nobody came to the table")
	}
	// the bath
	msg := w.FillBirdBath(p, bath)
	if bath.Stage > 0 {
		st := bath.Stage
		w.birdBathsDay()
		if bath.Stage >= st {
			t.Fatal("the bath never dries")
		}
	} else if !strings.Contains(msg, "No well or river") {
		t.Fatalf("bath: %q", msg)
	}
	// a save keeps the seed on the ground
	w.BirdFood = []*FoodPile{{Map: m.ID, X: p.X, Y: p.Y, Left: 12, Day: w.Day()}}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if len(g.W.BirdFood) != 1 || g.W.BirdFood[0].Left != 12 {
		t.Fatal("the seed didn't survive a save")
	}
}

// Where you aren't, the birds find and finish food put out; and none is
// eaten where no seed-eating bird lives.
func TestFoodEatenUnseen(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	var rg *EcoRegion
	for _, r := range w.Eco.Regions {
		if r.Valley {
			rg = r
			break
		}
	}
	x, y := tileCenter((rg.X0+rg.X1)/2, (rg.Y0+rg.Y1)/2)
	w.Clock = float64(int(w.Clock/1440))*1440 + 9*60
	fp := w.putFood(m, x, y, 0, handful)
	for k := 0; k < 8; k++ {
		w.birdFoodTick()
	}
	if fp.Left >= handful {
		t.Fatal("seed left out was never found")
	}
	for bi, b := range Birds {
		if seedEater(b) {
			rg.Birds[bi] = BirdStock{}
		}
	}
	fp2 := w.putFood(m, x+5*TS, y, 1, handful)
	fp2.Found = 0
	for k := 0; k < 8; k++ {
		w.birdFoodTick()
	}
	if fp2.Left < handful {
		t.Fatal("crumbs eaten where no seed-eaters live")
	}
}

// Nanette scatters real crumbs from her bench.
func TestNanetteFeedsTheBirds(t *testing.T) {
	w := newTestWorld(t)
	nan := w.ByName["Nanette Fairweather"]
	if nan == nil {
		t.Skip("no Nanette")
	}
	for d := 0; d < 6 && len(w.BirdFood) == 0; d++ {
		runUntil(w, 20, w.Day()+1)
	}
	for _, fp := range w.BirdFood {
		if fp.Kind == 1 {
			return
		}
	}
	t.Skip("Nanette didn't sit out these days")
}

// Put food out at the same place day after day and the birds come to
// expect it: it's found at once. Somewhere new, they have to find it.
func TestFeedingHabit(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	x, y := tileCenter(60, 47)
	if fp := w.putFood(m, x, y, 0, handful); fp.Found != 0 {
		t.Fatal("a new spot already known")
	}
	for d := 0; d < 4; d++ {
		w.Clock += 1440
		w.putFood(m, x+float64(d*40), y, 0, handful) // (a new pile each day, a step aside)
	}
	w.Clock += 1440
	fp := w.putFood(m, x, y, 0, handful)
	if fp.Found < 120 {
		t.Fatalf("a regular feeding spot isn't expected (%.0f)", fp.Found)
	}
	far := w.putFood(m, x+20*TS, y+10*TS, 0, handful)
	if far.Found != 0 {
		t.Fatal("somewhere new already known")
	}
}
