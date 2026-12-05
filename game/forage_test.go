package game

import "testing"

func TestForagingAndFish(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	count := func() (n int, kinds map[ItemID]int) {
		kinds = map[ItemID]int{}
		for _, o := range w.Over.Objects {
			if o.Kind == OForage && !isWildFind(o) {
				n++
				kinds[ItemID(o.Var)]++
				if w.Over.At(o.TX, o.TY) != TGrass {
					t.Fatal("forage off the grass")
				}
			}
		}
		return
	}
	n, kinds := count()
	if n == 0 || kinds[IMushroom] > 0 {
		t.Fatalf("spring forage: %d %v", n, kinds)
	}
	// pick one through the interaction
	var o *Object
	for _, x := range w.Over.Objects {
		if x.Kind == OForage && !isWildFind(x) {
			o = x
			break
		}
	}
	x, y := tileCenter(o.TX, o.TY+1)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirUp
	it := w.FindInteract(p)
	if it == nil || it.Obj != o {
		t.Fatalf("facing the forage should offer it: %+v", it)
	}
	id := ItemID(o.Var)
	before := p.Inv.Count(id)
	g.doInteract(it)
	if p.Inv.Count(id) <= before || p.P.Caught[id] == 0 {
		t.Fatal("gathering gave nothing or wasn't logged")
	}
	// autumn brings mushrooms and nuts
	for w.Season() != 2 {
		w.Clock += 1440
	}
	w.spawnForage()
	n, kinds = count()
	if n == 0 || kinds[IMushroom]+kinds[IHazelnuts] != n {
		t.Fatalf("autumn forage: %d %v", n, kinds)
	}
	// what bites depends on season, hour and water: from a bank spot,
	// out of the fish that live in that reach
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	sx, sy := s.SpotPos(0)
	w.Teleport(p, w.Over, sx, sy)
	p.Dir = DirRight
	if dirOfSpot(s) < 0 {
		p.Dir = DirLeft
	}
	at := func(hour float64) {
		w.Clock = float64(int(w.Clock/1440))*1440 + hour*60
		w.ecoDay()
	}
	sample := func() map[ItemID]int {
		got := map[ItemID]int{}
		for i := 0; i < 400; i++ {
			got[w.FishCatch(p)]++
		}
		return got
	}
	for w.Season() != 2 || w.SeasonDay() < 2 {
		w.Clock += 1440
	}
	// autumn noon: the salmon are running (some day this autumn they
	// reach this bank; the run's timing is the fish's own)
	var noon map[ItemID]int
	for w.Season() == 2 {
		at(12)
		if noon = sample(); noon[ISalmon] > 0 {
			break
		}
		w.Clock += 1440
	}
	if noon[ISalmon] == 0 || noon[IPerch] == 0 || noon[IFish] == 0 {
		t.Fatalf("autumn noon: %v", noon)
	}
	at(23)
	if night := sample(); night[IEel] < 30 || night[IEel] < noon[IEel]*3 {
		t.Fatalf("night should bring the eels out: noon %v, night %v", noon, night)
	}
	for w.Season() != 3 {
		w.Clock += 1440
	}
	at(12)
	got := sample()
	warm := got[IEel] + got[ITench] + got[IBream] + got[ICarp] + got[IRoach]
	cold := got[IFish] + got[IGrayling] + got[IPerch] + got[IBurbot] + got[IPike] + got[IChub]
	if warm*8 > cold || got[ISalmon] > 0 {
		t.Fatalf("a winter noon is for the cold-water fish: %v", got)
	}
	// pike from the boat on deep water
	b := w.boats()[0]
	for ty := 0; ty < w.Over.H; ty++ {
		for tx := 0; tx < w.Over.W; tx++ {
			if w.Over.At(tx, ty) == TDeep {
				cx, cy := tileCenter(tx, ty)
				p.InBoat, p.X, p.Y = b, cx, cy
				ty = w.Over.H
				break
			}
		}
	}
	if got := sample(); got[IPike]+got[IBurbot] == 0 {
		t.Fatalf("deep water from a boat should hold pike and burbot: %v", got)
	}
	p.InBoat = nil
	rows := logRows(p)
	if len(rows) != len(fishKinds)+len(forageKinds)+len(huntKinds)+len(bugKinds)+4 {
		t.Fatalf("log rows %v", rows)
	}
}
