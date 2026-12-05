package game

import (
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// Haymaking. The hay meadow by Gil's farm grows long through spring and
// early summer. On the first fine day after the Midsummer Games, Gil and
// whoever he can talk into it mow it: a line of scythes working across the
// meadow, the long grass falling where they pass. When it's all down it's
// raked into haycocks that stand in rows on the stubble for the rest of
// summer (the children can't keep out of them), and by autumn it's been
// carted in for the winter. You can lend a hand for a shift: ask Gil while
// he's mowing. The grass comes back in spring.
//
// The meadow's state comes from the date and the day it was last mown
// (saved), so the tufts and haycocks themselves are never saved.

const (
	hayFromDay     = 6 // summer: the first day they'll mow
	hayW, hayH     = 9, 6
	mowFrom, mowTo = 8.0, 17.0
	hayCocked      = 16.5 // on mowing day, the haycocks are up by supper
	maxMowers      = 4
	hayRegrowDay   = 3 // spring: when the grass is long again
)

// placeHayMeadow finds the meadow near the farm and sows it with long
// grass.
func (w *World) placeHayMeadow(m *Map) {
	var farm *Building
	for _, b := range w.Buildings {
		if b.Kind == BFarmhouse && b.Map == m {
			farm = b
		}
	}
	if farm == nil {
		return
	}
	px, py, havePasture := w.pastureSpot(m, farm)
	fx, fy := farm.X+farm.W/2, farm.Y+farm.H/2
	// wild long grass and flowers may be there already (the meadow takes
	// them in); nothing else may. Which tiles are taken is worked out once.
	taken := takenTiles(m, func(o *Object) bool { return o.Kind == OGrass || o.Kind == OFlowers })
	free := func(tx, ty int) bool {
		return m.In(tx, ty) && m.At(tx, ty) == TGrass && m.Walkable(tx, ty) && m.BldAt(tx, ty) < 0 && !taken[ty*m.W+tx] && !w.inAllotment(m, tx, ty)
	}
	best, bx, by := math.Inf(1), 0, 0
	for y := fy - 22; y <= fy+22; y++ {
		for x := fx - 24; x <= fx+24; x++ {
			ok := true
			for ty := y; ty < y+hayH && ok; ty++ {
				for tx := x; tx < x+hayW && ok; tx++ {
					ok = free(tx, ty)
				}
			}
			// a way in along the west side, where the mowers start
			for ty := y; ty < y+hayH && ok; ty++ {
				ok = m.Walkable(x-1, ty)
			}
			if !ok {
				continue
			}
			cx, cy := float64(x)+hayW/2.0, float64(y)+hayH/2.0
			if havePasture && math.Abs(cx*TS-px) < (hayW/2.0+5)*TS && math.Abs(cy*TS-py) < (hayH/2.0+4)*TS {
				continue // the sheep's grazing
			}
			d := math.Hypot(cx-float64(fx), cy-float64(fy))
			if d < 7 {
				continue
			}
			if d < best {
				best, bx, by = d, x, y
			}
		}
	}
	if math.IsInf(best, 1) {
		return
	}
	w.HayField = [4]int{bx, by, hayW, hayH}
	for _, o := range append([]*Object(nil), m.Objects...) {
		if (o.Kind == OGrass || o.Kind == OFlowers) && w.inHayField(o.TX, o.TY) {
			w.RemoveObject(o)
		}
	}
	r := e.NewRand(uint64(m.Seed) + 4417)
	for y := by; y < by+hayH; y++ {
		for x := bx; x < bx+hayW; x++ {
			g := w.put(m, OGrass, x, y, 0, 0, withPlant(&Art{Frames: []*Img{PaintTallGrass(uint32(x*9+y), 0), PaintTallGrass(uint32(x*9+y), 1)}, OX: 18, OY: 31}, plantGrass))
			g.AnimRate = 0.8 + r.Float()*0.5
			g.Anim = r.Float() * 5
			g.hay = true
			w.hayTufts = append(w.hayTufts, g)
		}
	}
}

// takenTiles: which tiles of a map have something (shown) on them, the
// same as objAtTile would say, worked out in one pass. Objects ignore
// says yes to are left out.
func takenTiles(m *Map, ignore func(*Object) bool) []bool {
	taken := make([]bool, m.W*m.H)
	for _, o := range m.Objects {
		if o.Hidden || (ignore != nil && ignore(o)) {
			continue
		}
		for ty := o.TY; ty < o.TY+max(o.TH, 1); ty++ {
			for tx := o.TX; tx < o.TX+max(o.TW, 1); tx++ {
				if m.In(tx, ty) {
					taken[ty*m.W+tx] = true
				}
			}
		}
	}
	return taken
}

// inHayField: a tile of the hay meadow.
func (w *World) inHayField(tx, ty int) bool {
	f := w.HayField
	return f[2] > 0 && tx >= f[0] && tx < f[0]+f[2] && ty >= f[1] && ty < f[1]+f[3]
}

// hayMownThisYear: the meadow's been cut this summer.
func (w *World) hayMownThisYear() bool {
	d := w.HayDay - 1
	return w.HayDay > 0 && d/DaysPerYear == w.dayIndex()/DaysPerYear && d%DaysPerYear >= DaysPerSeason
}

// hayStanding: the grass is long.
func (w *World) hayStanding() bool {
	switch w.Season() {
	case 0:
		return w.SeasonDay() >= hayRegrowDay
	case 1:
		return !w.hayMownThisYear()
	}
	return false
}

// haycocksOut: summer, after the mowing (by supper on the day itself).
func (w *World) haycocksOut() bool {
	return w.Season() == 1 && w.hayMownThisYear() && (w.HayDay != w.today1() || w.Hour() >= hayCocked)
}

// applyHay puts the meadow in keeping with the date.
func (w *World) applyHay() {
	if len(w.hayTufts) == 0 {
		return
	}
	stand := w.hayStanding()
	for _, o := range w.hayTufts {
		if stand {
			w.ShowObject(o)
		} else {
			w.HideObject(o)
		}
	}
	w.syncHaycocks()
}

// haycockArt: a rounded cock of hay, raked up and combed down.
func haycockArt(seed int) *Art {
	m := e.NewImage(40, 38)
	c := e.Hex(0xd8b85a)
	m.FillEllipse(2, 6, 36, 34, e.Shade(c, 0.8))
	m.FillEllipse(4, 4, 32, 30, c)
	m.FillEllipse(9, 6, 16, 12, e.Lighten(c, 0.2))
	r := e.NewRand(uint64(seed)*31 + 7)
	for i := 0; i < 28; i++ {
		x, y := 6+r.Intn(28), 8+r.Intn(24)
		m.Line(x, y, x+r.Intn(3)-1, y+3, e.Shade(c, 0.72))
	}
	m.HLine(5, 34, 34, e.Shade(c, 0.6))
	m.Outline(cOutline)
	return single(m, 20, 36)
}

// syncHaycocks raises or clears the haycocks on the stubble.
func (w *World) syncHaycocks() {
	want := w.haycocksOut()
	if !want {
		for _, o := range w.haycocks {
			w.RemoveObject(o)
		}
		w.haycocks = nil
		return
	}
	if len(w.haycocks) > 0 || w.HayField[2] == 0 {
		return
	}
	f := w.HayField
	i := 0
	for _, dy := range []int{1, 4} {
		for dx := 1; dx < f[2]; dx += 3 {
			o := w.put(w.Over, OProp, f[0]+dx, f[1]+dy, 0, 0, haycockArt(i))
			o.Name = "Haycock"
			w.haycocks = append(w.haycocks, o)
			i++
		}
	}
}

// mowingDay: today's the day, if the weather's kind (on the last day of
// summer they mow whatever it's doing).
func (w *World) mowingDay() bool {
	if w.Season() != 1 || w.SeasonDay() < hayFromDay || len(w.hayTufts) == 0 {
		return false
	}
	if w.HayDay == w.today1() {
		return true // started: they see it through
	}
	if w.hayMownThisYear() {
		return false
	}
	o := w.Weather.Outlook
	return w.SeasonDay() == DaysPerSeason || (o != OutWet && o != OutStormy)
}

// mowingOn: scythes out right now.
func (w *World) mowingOn() bool {
	h := w.Hour()
	return w.mowingDay() && h >= mowFrom && h < mowTo && !w.Weather.Raining()
}

// mowCrew: Gil, and the hands he's talked into it today. It comes from
// the date, so a reload brings the same crew.
func (w *World) mowCrew() []*Actor {
	if w.mowDay == w.today1() {
		return w.mowers
	}
	w.mowDay, w.mowers = w.today1(), nil
	w.mowCalled = map[*Actor]bool{}
	usable := func(a *Actor) bool {
		n := a.NPC
		return n != nil && !a.Removed && !n.Dead && !n.Jailed && !n.Companion && n.Away == "" && a.Kind == KNPC && !isChild(a) && !n.Injured
	}
	if gil := w.ByName["Gil Barrow"]; gil != nil && usable(gil) {
		w.mowers = append(w.mowers, gil)
	}
	r := e.NewRand(w.Seed ^ uint64(w.dayIndex()+53)*2654435761)
	var pool []*Actor
	for _, a := range w.Actors {
		if !usable(a) || (len(w.mowers) > 0 && a == w.mowers[0]) {
			continue
		}
		switch a.NPC.Role {
		case RoleFarmer, RoleWoodcutter:
			pool = append(pool, a)
		case RoleInnkeeper, RoleCook, RoleWarden, RolePriest, RoleTraveller, RoleElder, RoleScholar:
		default:
			if r.Chance(0.25 + 0.3*a.NPC.Tr.Brave) {
				pool = append(pool, a)
			}
		}
	}
	sort.SliceStable(pool, func(i, j int) bool {
		return (pool[i].NPC.Role == RoleFarmer || pool[i].NPC.Role == RoleWoodcutter) && !(pool[j].NPC.Role == RoleFarmer || pool[j].NPC.Role == RoleWoodcutter)
	})
	for _, a := range pool {
		if len(w.mowers) >= maxMowers {
			break
		}
		w.mowers = append(w.mowers, a)
	}
	return w.mowers
}

// calledAway: a mower or a derby entrant who's not there yet gets called
// to it, once a day each.
func (w *World) calledAway(a *Actor) bool {
	cur := a.NPC.Act
	if w.mowingOn() && w.Hour() < hayCocked && cur.Label != "mowing the hay" && cur.Label != "turning the hay" && cur.Label != "raking the hay" {
		for _, c := range w.mowCrew() {
			if c == a && !w.mowCalled[a] {
				w.mowCalled[a] = true
				return true
			}
		}
	}
	if d := w.derby; d != nil && d.day == w.today1() && w.derbyOn() && cur.Label != "fishing in the derby" && cur.Label != "running the derby" && !d.called[a] {
		in := a == w.derbyHost()
		for _, c := range d.entrants {
			in = in || c == a
		}
		if in {
			d.called[a] = true
			return true
		}
	}
	return false
}

// standingIn: tufts still uncut in a row of the meadow.
func (w *World) standingIn(ty int) int {
	n := 0
	for _, o := range w.hayTufts {
		if o.TY == ty && !o.Hidden {
			n++
		}
	}
	return n
}

// cutHay: the scythe goes through the grass round a tile.
func (w *World) cutHay(a *Actor, tx, ty int) {
	for _, o := range w.hayTufts {
		if !o.Hidden && o.TY == ty && o.TX == tx {
			w.HideObject(o)
			w.EmitAmb(w.Over, PLeaf, o.X, o.Y-6, 4, 3, 0x9ab84a)
		}
	}
	for _, o := range w.hayTufts {
		if !o.Hidden {
			return
		}
	}
	w.finishMowing(a)
}

// finishMowing: the last of it down and raked into cocks.
func (w *World) finishMowing(by *Actor) {
	if w.hayMownThisYear() {
		return
	}
	for _, o := range w.hayTufts {
		w.HideObject(o)
	}
	w.HayDay = w.today1()
	w.syncHaycocks()
	if by != nil && by.NPC != nil {
		by.Say("That's the meadow down! Turn it, rake it, and we'll have it in cocks by supper.", 3.5)
	}
	w.Say("The hay meadow is mown")
}

// planMowing: a mower's share of the meadow, row by row.
func (w *World) planMowing(a *Actor) *Activity {
	if !w.mowingOn() || a.Map != w.Over {
		return nil
	}
	crew := w.mowCrew()
	idx := -1
	for i, c := range crew {
		if c == a {
			idx = i
		}
	}
	if idx < 0 {
		return nil
	}
	f := w.HayField
	var st []*Step
	rows := 0
	for k := idx; k < f[3]; k += len(crew) {
		ty := f[1] + k // each mows their own rows, so nobody's in anyone's way
		if w.standingIn(ty) == 0 {
			continue
		}
		if rows == 1 {
			break
		}
		rows++
		x0, y := tileCenter(f[0], ty)
		st = append(st, goTo(w.Over, x0-TS/2, y), &Step{Kind: SFace, X: x0 + TS, Y: y})
		for tx := f[0]; tx < f[0]+f[2]; tx++ {
			x, _ := tileCenter(tx, ty)
			cx, cy := tx, ty
			st = append(st, goTo(w.Over, x-TS/3, y), use(AnSweep, HScythe, 4, func(w *World, a *Actor) bool {
				w.cutHay(a, cx, cy)
				if a.BubbleT <= 0 && w.amb().Chance(0.06) {
					a.Say(pickAmb(w, "Long sweeps!", "Mind your feet.", "Smell that grass.", "Good drying weather, this.", "Keep the blade low."), 2.2)
				}
				return true
			}))
		}
	}
	if rows == 0 {
		if w.Hour() >= hayCocked {
			return nil // it's in cocks: home for supper
		}
		// their rows are down: turn what's cut to dry, then rake it up
		label := "turning the hay"
		if w.Hour() >= 13 {
			label = "raking the hay"
		}
		ty := f[1] + (idx*2+w.Rng.Intn(2))%f[3]
		x0, y := tileCenter(f[0], ty)
		x1, _ := tileCenter(f[0]+f[2]-1, ty)
		for _, x := range []float64{x0, (x0 + x1) / 2, x1} {
			st = append(st, goTo(w.Over, x, y), useTick(AnSweep, HBroom, 8, func(w *World, a *Actor, dm float64) {
				if w.amb().Chance(dm * 0.6) {
					w.EmitAmb(a.Map, PLeaf, a.X+w.amb().FRange(-10, 10), a.Y-4, 6, 1, 0xc8c060)
				}
			}, nil))
		}
		act := newAct(ActWork, label, st...)
		act.Until = w.Clock + 30
		return act
	}
	act := newAct(ActWork, "mowing the hay", st...)
	act.Until = w.Clock + 90
	return act
}

// hayTick: at the end of the day they finish off what's left, by lantern
// if need be, so the meadow's never left half-cut.
func (w *World) hayTick() {
	if w.HayDay == w.today1() && w.Hour() >= hayCocked && len(w.haycocks) == 0 {
		w.syncHaycocks() // up in cocks by supper
	}
	if !w.mowingDay() || w.Hour() < mowTo {
		return
	}
	for _, o := range w.hayTufts {
		if o.Hidden {
			w.finishMowing(nil) // they made a start; it's finished tonight
			return
		}
	}
}

// planHayPlay: the children in the haycocks.
func (w *World) planHayPlay(a *Actor) *Activity {
	if len(w.haycocks) == 0 || a.Map != w.Over {
		return nil
	}
	var st []*Step
	for i := 0; i < 4; i++ {
		o := w.haycocks[w.Rng.Intn(len(w.haycocks))]
		st = append(st, runTo(w.Over, o.X+w.Rng.FRange(-10, 10), o.Y+4), useTick(AnPlay, HNone, 2+w.Rng.Float()*2, func(w *World, a *Actor, dm float64) {
			if w.amb().Chance(dm * 0.8) {
				w.EmitAmb(a.Map, PLeaf, a.X, a.Y-10, 6, 2, 0xe0c060)
			}
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.15) {
				a.Say(pickAmb(w, "Wheee!", "Bury me!", "I'm a hedgehog!", "There's hay in my ears!", "Don't tell Gil!"), 2)
			}
		}, nil))
	}
	act := newAct(ActPlay, "jumping in the hay", st...)
	act.Until = w.Clock + 40
	return act
}
