package game

import e "github.com/b-neless/7ds/engine"

// Willow fish traps. Make one at the bench from wood and rope and sink it
// in the shallows in front of you. Overnight it may take an eel or a
// trout, or now and then a perch; check it in the morning to take the
// catch and set it again. In winter the shallows freeze and the trap
// with them: nothing swims in till the thaw.

func init() {
	Items[IFishTrap] = &ItemDef{Name: "Fish trap", Cat: CatTool, Price: 10, Desc: "A willow basket with a narrowing mouth. Set it in shallow water in front of you; check it in the morning."}
	finishItems(IFishTrap)
	Recipes = append(Recipes, Recipe{IFishTrap, 1, StBench, map[ItemID]int{IWood: 2, IRope: 1}, 1})
}

func paintFishTrapIcon(m *Img, id ItemID) bool {
	if id != IFishTrap {
		return false
	}
	c, d := e.Hex(0xb89058), e.Hex(0x8a6a3a)
	m.FillEllipse(1, 4, 13, 8, c)
	m.FillEllipse(11, 6, 4, 4, d)
	for x := 3; x < 12; x += 3 {
		m.VLine(x, 5, 10, d)
	}
	return true
}

// shallowAhead: open shallow water in front of you.
func (w *World) shallowAhead(a *Actor) (int, int, bool) {
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	nx, ny := tx+int(fx), ty+int(fy)
	m := a.Map
	if m.Indoor || m.Under || !m.In(nx, ny) || m.At(nx, ny) != TWater || m.BldAt(nx, ny) >= 0 || w.objAtTile(m, nx, ny) != nil {
		return 0, 0, false
	}
	return nx, ny, true
}

// SetFishTrap sinks it in the shallows.
func (w *World) SetFishTrap(a *Actor) string {
	tx, ty, ok := w.shallowAhead(a)
	if !ok {
		return "Face shallow water: a trap needs to sit on the bottom near the bank."
	}
	if !a.Inv.Take(IFishTrap, 1) {
		return ""
	}
	w.placeFishTrap(a.Map, tx, ty, INone)
	w.Sound("splash", a)
	return "You wedge the trap among the stones, mouth downstream. Check it in the morning."
}

func (w *World) placeFishTrap(m *Map, tx, ty int, caught ItemID) *Object {
	o := w.put(m, OFishTrap, tx, ty, 0, 0, fishTrapImg(caught != INone))
	o.Flat, o.Placed, o.Kit = true, true, IFishTrap
	o.Owner = w.Player
	o.Stage = int(caught)
	return o
}

// fishTrapDay: overnight, something may swim in.
func (w *World) fishTrapDay(o *Object) {
	if o.Stage != 0 || o.Map.At(o.TX, o.TY) != TWater {
		return // already full, or frozen in
	}
	ec := w.eco()
	if ec == nil {
		return
	}
	c := FishCast{Region: w.ecoRegionAt(o.Map, o.X, o.Y), Pond: w.pondAt(o.Map, o.TX, o.TY)}
	fi := ec.trapCatch(ec.waterOf(c), w.amb())
	if fi < 0 || ec.takeCast(c, fi) == 0 {
		return // nothing swam in: a trap in fished-out water stays empty
	}
	o.Stage = int(Fishes[fi].Item)
	o.Art = fishTrapImg(true)
}

// CheckFishTrap: take the catch, or take it up.
func (w *World) CheckFishTrap(a *Actor, o *Object) string {
	if o.Map.At(o.TX, o.TY) == TIce {
		w.RemoveObject(o)
		a.Inv.Add(IFishTrap, 1)
		return "You break the trap out of the ice. Nothing's swum into it since the freeze."
	}
	if o.Stage == 0 {
		w.RemoveObject(o)
		a.Inv.Add(IFishTrap, 1)
		return "Empty. You lift the trap out and shake the water off it."
	}
	id := ItemID(o.Stage)
	o.Stage = 0
	o.Art = fishTrapImg(false)
	a.Inv.Add(id, 1)
	logCatch(a, id, 1)
	a.P.GrowSkill("trapping", 0.6)
	a.PlayAnim(AnFarm, HNone, 1)
	w.Sound("splash", a)
	return "There's " + aOrAn(lower(Items[id].Name)) + " in the trap. You take it and sink the trap again."
}

// fishTrapImg: the basket, with a tail flicking in it when there's a catch.
func fishTrapImg(full bool) *Art {
	m := e.NewImage(20, 12)
	c, d := e.Hex(0xb89058), e.Hex(0x7a5a2a)
	m.FillEllipse(1, 2, 16, 9, c)
	m.FillEllipse(14, 4, 5, 5, d)
	for x := 3; x < 15; x += 3 {
		m.VLine(x, 3, 9, d)
	}
	// the water line over the lower half
	for y := 7; y < 12; y++ {
		for x := 0; x < 20; x++ {
			if m.At(x, y)>>24 != 0 {
				m.Set(x, y, e.Mix(m.At(x, y), e.Hex(0x3a78b4), 0.55))
			}
		}
	}
	if full {
		m.FillEllipse(5, 3, 6, 3, e.Hex(0x8aa0b0))
		m.Set(4, 4, e.Hex(0xc0d0d8))
	}
	m.Outline(cOutline)
	return single(m, 10, 9)
}
