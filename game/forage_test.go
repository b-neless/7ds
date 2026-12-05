package game

import "testing"

func TestForagingAndFish(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	count := func() (n int, kinds map[ItemID]int) {
		kinds = map[ItemID]int{}
		for _, o := range w.Over.Objects {
			if o.Kind == OForage {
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
		if x.Kind == OForage {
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
	// what bites depends on season, hour and water
	sample := func() map[ItemID]int {
		got := map[ItemID]int{}
		for i := 0; i < 400; i++ {
			got[w.FishCatch(p)]++
		}
		return got
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 12*60 // autumn noon
	if got := sample(); got[ISalmon] == 0 || got[IPerch] == 0 || got[IEel] > 0 {
		t.Fatalf("autumn noon: %v", got)
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 23*60
	if got := sample(); got[IEel] == 0 {
		t.Fatalf("night should bring eels: %v", got)
	}
	for w.Season() != 3 {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 12*60
	if got := sample(); got[IFish] != 400 {
		t.Fatalf("a winter noon from the bank is trout only: %v", got)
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
	if got := sample(); got[IPike] == 0 {
		t.Fatalf("deep water from a boat should hold pike: %v", got)
	}
	p.InBoat = nil
	rows := logRows(p)
	if len(rows) != len(fishKinds)+len(forageKinds)+len(huntKinds)+len(bugKinds)+4 {
		t.Fatalf("log rows %v", rows)
	}
}
