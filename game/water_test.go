package game

import (
	"testing"
)

// shoreSpot: a dry tile with water right beside it, facing the water;
// near the village or far from it.
func shoreSpot(m *Map, near bool) (float64, float64, int, bool) {
	dirs := []struct {
		d      int
		dx, dy int
	}{{DirUp, 0, -1}, {DirDown, 0, 1}, {DirLeft, -1, 0}, {DirRight, 1, 0}}
	for ty := 2; ty < m.H-2; ty++ {
		for tx := 2; tx < m.W-2; tx++ {
			if !m.Walkable(tx, ty) || m.At(tx, ty).IsWater() {
				continue
			}
			village := false
			for dy := -8; dy <= 8 && !village; dy += 2 {
				for dx := -8; dx <= 8; dx += 2 {
					if m.BldAt(tx+dx, ty+dy) >= 0 {
						village = true
						break
					}
				}
			}
			if village != near {
				continue
			}
			for _, d := range dirs {
				if m.At(tx+d.dx, ty+d.dy).IsWater() {
					x, y := tileCenter(tx, ty)
					return x, y, d.d, true
				}
			}
		}
	}
	return 0, 0, DirDown, false
}

// A flask drunk leaves an empty flask; a well fills it clean; the river
// fills it with river water, which boils clean over a fire; you can drink
// from the river itself; still water and the river by the village are
// riskier than open water away from people; bad water brings on the flux
// some hours later, which dries you out faster and leaves no immunity; a
// Radiance-born clears water with a word; the watering can runs dry and
// is filled at the water.
func TestWaterAndTheFlux(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	m := w.Over
	p.Inv.Take(IWater, p.Inv.Count(IWater))
	p.Inv.Take(IEmptyFlask, p.Inv.Count(IEmptyFlask))
	p.Inv.Add(IWater, 2)
	g.UseItem(IWater)
	if p.Inv.Count(IEmptyFlask) != 1 || p.Inv.Count(IWater) != 1 {
		t.Fatalf("drinking a flask left %d empty, %d full", p.Inv.Count(IEmptyFlask), p.Inv.Count(IWater))
	}
	if w.FillFlasks(p, true) == "" || p.Inv.Count(IWater) != 2 || p.Inv.Count(IEmptyFlask) != 0 {
		t.Fatal("the well didn't fill the flask")
	}
	// the river far from the village
	x, y, d, ok := shoreSpot(m, false)
	if !ok {
		t.Skip("no open shore in this world")
	}
	w.Teleport(p, m, x, y)
	p.Dir = d
	tx, ty, ok := w.waterAhead(p)
	if !ok {
		t.Fatal("no water ahead at the shore")
	}
	far := w.waterRisk(m, tx, ty)
	if far > 0.2 {
		t.Fatalf("open water far from anyone is %.2f risky", far)
	}
	p.Inv.Add(IEmptyFlask, 1)
	p.P.Needs.Thirst = 30
	p.P.CanUsed = 5
	it := w.FindInteract(p)
	if it == nil || !it.Drink {
		t.Fatalf("no drink at the water's edge: %+v", it)
	}
	g.doInteract(it)
	if p.P.Needs.Thirst < 70 || p.Inv.Count(IRiverWater) != 1 || p.P.CanUsed != 0 {
		t.Fatalf("at the water: thirst %.0f, river flasks %d, can %d", p.P.Needs.Thirst, p.Inv.Count(IRiverWater), p.P.CanUsed)
	}
	// boil it
	boiled := false
	for _, r := range Recipes {
		if r.Out == IWater && r.In[IRiverWater] == 1 && r.Station == StCampfire {
			boiled = true
		}
	}
	if !boiled {
		t.Fatal("no boiling river water over a campfire")
	}
	// the village reach and still water are worse
	if nx, ny, nd, ok := shoreSpot(m, true); ok {
		w.Teleport(p, m, nx, ny)
		p.Dir = nd
		if vx, vy, ok := w.waterAhead(p); ok && w.waterRisk(m, vx, vy) < 0.12 {
			t.Fatalf("the river by the village is only %.2f risky", w.waterRisk(m, vx, vy))
		}
	}
	// bad water: the flux, hours later
	p.P.Sick, p.P.ImmuneUntil = nil, w.dayIndex()+30
	w.fluxLater(p)
	w.fluxTick()
	if p.P.Sick != nil {
		t.Fatal("the flux came on at once")
	}
	w.Clock += 7 * 60
	w.fluxTick()
	if p.P.Sick == nil || p.P.Sick.Kind != 3 {
		t.Fatal("bad water gave no flux, even though immune to colds and fevers")
	}
	n0 := p.P.Needs
	p.P.Needs.Thirst = 80
	p.P.Sick = nil
	w.updatePlayerNeeds(p, 60)
	well := 80 - p.P.Needs.Thirst
	p.P.Needs = n0
	p.P.Needs.Thirst = 80
	p.P.Sick = &Illness{Kind: 3, Days: 1, Sev: 0.4}
	w.updatePlayerNeeds(p, 60)
	if 80-p.P.Needs.Thirst <= well*1.5 {
		t.Fatalf("the flux doesn't dry you out: %.1f vs %.1f", 80-p.P.Needs.Thirst, well)
	}
	p.P.ImmuneUntil = 0
	p.P.Sick.Days = 0.5
	w.diseaseDay()
	if p.P.Sick != nil || p.P.ImmuneUntil > w.dayIndex() {
		t.Fatal("the flux didn't pass, or left you immune")
	}
	// a Radiance-born clears it
	p.P.Aff = AffRadiance
	p.MP = p.MaxMP
	p.Inv.Add(IEmptyFlask, 1)
	w.Teleport(p, m, x, y)
	p.Dir = d
	if w.FillFlasks(p, false); p.Inv.Count(IWater) < 1 || p.MP >= p.MaxMP {
		t.Fatal("radiance didn't clear the water")
	}
	// the watering can
	p.P.CanUsed = canHolds
	var crop *Object
	for _, o := range m.Objects {
		if o.Kind == OCrop && !o.Hidden {
			crop = o
			break
		}
	}
	if crop != nil {
		crop.Owner, crop.Lit = p, false
		w.Weather.Rain = 0
		if w.WaterCrop(p, crop); crop.Lit {
			t.Fatal("watered from an empty can")
		}
		p.P.CanUsed = 0
		if w.WaterCrop(p, crop); !crop.Lit || p.P.CanUsed != 1 {
			t.Fatal("a full can didn't water")
		}
	}
}
