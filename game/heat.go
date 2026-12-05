package game

import (
	"math"
	"sort"
)

// Summer heat. Some of summer's fair days are scorchers: from late morning
// until the shadows lengthen the sun beats down on the valley. Out in it
// you get thirsty and worn out faster, the more so in a cloak or armour
// (and less if your blood runs hot); the shade of a tree, a roof, a dip in
// the Wend or a splash at the well spares you for a while. The village
// slows to match: grown-ups take their leisure in the shade or stop at the
// well to cool their faces, the children go paddling at the river's edge,
// and everyone has something to say about it. Food turns faster. Gil
// Barrow can tell you the evening before.
//
// Whether a day is a scorcher comes from the date and the world's seed,
// so nothing new needs saving.

const (
	heatFrom = 10.5 // solar hours: the heat builds from late morning
	heatPeak = 14.0
	heatTo   = 18.0
	coolMins = 50.0 // how long a dip or a splash keeps you cool
)

// scorcher: is this day (a dayIndex) one of summer's hot ones, given fair
// weather?
func (w *World) scorcher(day int) bool {
	if (day/DaysPerSeason)%4 != 1 {
		return false
	}
	return hash3(uint32(day), uint32(w.Seed), 0x5c0c4e)%100 < 55
}

// heat: how hard the sun is beating down right now, 0..1.
func (w *World) heat() float64 {
	wt := w.Weather
	if wt.Outlook != OutFair || wt.Raining() || wt.Fog > 0.4 || wt.Cloud > 0.6 || !w.scorcher(w.dayIndex()) {
		return 0
	}
	h := w.solarHour()
	if h <= heatFrom || h >= heatTo {
		return 0
	}
	var t float64
	if h < heatPeak {
		t = (h - heatFrom) / (heatPeak - heatFrom)
	} else {
		t = (heatTo - h) / (heatTo - heatPeak)
	}
	return math.Sin(t*math.Pi/2) * (1 - wt.Cloud*0.8)
}

// hot: hot enough for the village to notice.
func (w *World) hot() bool { return w.heat() > 0.35 }

// underTree: standing in a tree's shade.
func (w *World) underTree(a *Actor) bool {
	for _, o := range w.treesOf(a.Map) {
		if !o.Hidden && math.Abs(o.X-a.X) < 1.4*TS && a.Y-o.Y > -1.2*TS && a.Y-o.Y < 1.3*TS {
			return true
		}
	}
	return false
}

// shaded: out of the sun, one way or another.
func (w *World) shaded(a *Actor) bool {
	return a.Map != w.Over || a.Map.Indoor || a.Swimming || w.BuildingAt(a.Map, a.X, a.Y) != nil || w.underTree(a)
}

// heatBody: how much the sun gets to you, by what you wear and what you are.
func (p *PlayerData) heatBody() float64 {
	k := 1.0
	if p.Equip[SlotCloak] != INone {
		k += 0.45
	}
	switch p.Equip[SlotBody] {
	case IPlateArmour:
		k += 0.6 // an oven with you inside it
	case IChainShirt:
		k += 0.35
	case ILeatherJerkin:
		k += 0.15
	}
	switch p.Equip[SlotHead] {
	case INone:
	case IHoodItem, ILeatherCap:
		k += 0.15
	default:
		k -= 0.1 // a brim keeps the sun off
	}
	switch p.Race {
	case Cinderkin:
		k *= 0.25 // ember skin: this is nothing
	case Wyrmblood:
		k *= 0.6
	case Stoneborn, Giant:
		k *= 1.2
	case Sylph:
		k *= 0.85
	}
	return k
}

// coolOff: a splash or a dip; the heat leaves you be for a while.
func (w *World) coolOff(a *Actor) {
	if a.P != nil {
		a.P.coolUntil = w.Clock + coolMins
		a.P.heatLoad = 0
	}
}

// heatTick runs each game minute: the player's exposure, a warning, and
// the village grumbling about the weather.
func (w *World) heatTick() {
	ht := w.heat()
	p := w.Player
	if p != nil && p.P != nil {
		pd := p.P
		if p.Swimming {
			w.coolOff(p)
		}
		pd.heatLoad = 0
		if ht > 0 && !w.shaded(p) && w.Clock >= pd.coolUntil {
			pd.heatLoad = ht * pd.heatBody()
		}
		if pd.heatLoad > 0.45 && pd.heatWarned != w.today1() && w.Survival > 0 {
			pd.heatWarned = w.today1()
			w.Toast("The sun's beating down. Keep to the shade, and drink when you can.", 0xffd080)
		}
	}
	if ht < 0.35 || p == nil {
		return
	}
	r := w.amb()
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.NPC.Dead || a.Sleeping || a.Map != w.Over || a.BubbleT > 0 || a.NPC.Companion {
			continue
		}
		if dist(a.X, a.Y, p.X, p.Y) > 14*TS || !r.Chance(0.012*ht) {
			continue
		}
		if w.shaded(a) {
			if a.NPC.Act != nil && a.NPC.Act.Label == "resting in the shade" {
				a.Say(pickAmb(w, "Not moving till it cools.", "Best place in the village, this.", "Too hot to think."), 2.5)
			}
			continue
		}
		switch {
		case isChild(a):
			a.Say(pickAmb(w, "It's sooo hot.", "Can we go to the river?", "My feet are burning!"), 2.2)
		case a.NPC.Act != nil && a.NPC.Act.Kind == ActWork:
			a.Say(pickAmb(w, "Hot work, this.", "Phew. Sun's fierce today.", "I'll be glad of the evening."), 2.5)
		default:
			a.Say(pickAmb(w, "Phew, it's close.", "Hot enough to bake bread on the doorstep.", "Not a breath of wind.", "Mind you don't burn."), 2.5)
		}
	}
}

// heatStatus: how the sun's treating you, for the HUD.
func (p *PlayerData) heatStatus() string {
	switch {
	case p.heatLoad > 0.8:
		return "sweltering"
	case p.heatLoad > 0.45:
		return "hot"
	}
	return ""
}

// shadeSpot: a patch of shade under a tree you can walk to.
func (w *World) shadeSpot(a *Actor, rad float64) (float64, float64, *Object, bool) {
	m := w.Over
	var near []*Object
	for _, o := range w.treesOf(m) {
		if !o.Hidden && dist(o.X, o.Y, a.X, a.Y) < rad && m.BldAt(o.TX, o.TY) < 0 {
			near = append(near, o)
		}
	}
	// a lone tree near home beats the depths of the wood
	score := func(o *Object) float64 {
		s := dist(o.X, o.Y, a.X, a.Y)
		for _, q := range near {
			if q != o && dist(q.X, q.Y, o.X, o.Y) < 2.5*TS {
				s += 3 * TS
			}
		}
		return s
	}
	sc := map[*Object]float64{}
	for _, o := range near {
		sc[o] = score(o)
	}
	sort.Slice(near, func(i, j int) bool { return sc[near[i]] < sc[near[j]] })
	if len(near) > 6 {
		near = near[:6]
	}
	sx, sy := a.TileXY()
	for k := 0; k < 6 && len(near) > 0; k++ {
		o := near[w.Rng.Intn(len(near))]
		for _, d := range [][2]int{{0, 1}, {-1, 0}, {1, 0}, {-1, 1}, {1, 1}} {
			tx, ty := o.TX+d[0], o.TY+d[1]
			t := m.At(tx, ty)
			if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || (t != TGrass && t != TDirt) || w.objAt(m, tx, ty) || behindRoof(m, tx, ty) {
				continue
			}
			if w.FindPath(a, m, sx, sy, tx, ty, nil) == nil {
				break // this tree's in a thicket; try another
			}
			x, y := tileCenter(tx, ty)
			return x, y, o, true
		}
	}
	return 0, 0, nil, false
}

// behindRoof: a tile just north of a building, hidden under its roof.
func behindRoof(m *Map, tx, ty int) bool {
	for dy := 1; dy <= 3; dy++ {
		if m.In(tx, ty+dy) && m.BldAt(tx, ty+dy) >= 0 {
			return true
		}
	}
	return false
}

// planShade: sit out the worst of it under a tree.
func (w *World) planShade(a *Actor) *Activity {
	if a.Map != w.Over {
		return nil
	}
	x, y, _, ok := w.shadeSpot(a, 22*TS)
	if !ok {
		return nil
	}
	x += w.Rng.FRange(-6, 6)
	act := newAct(ActRelax, "resting in the shade", goTo(w.Over, x, y), &Step{Kind: SFace, X: x, Y: y + TS},
		useTick(AnSit, HNone, 60+w.Rng.Float()*40, func(w *World, a *Actor, dm float64) {
			a.NPC.Needs[NComfort] = math.Min(100, a.NPC.Needs[NComfort]+dm*0.3)
			a.NPC.Needs[NEnergy] = math.Min(100, a.NPC.Needs[NEnergy]+dm*0.05)
		}, nil))
	return act
}

// nearestWell: the closest well or fountain on the map.
func (w *World) nearestWell(a *Actor) *Object {
	var best *Object
	bd := math.Inf(1)
	for _, o := range a.Map.Objects {
		if o.Kind == OWell && !o.Hidden {
			if d := dist(o.X, o.Y, a.X, a.Y); d < bd {
				best, bd = o, d
			}
		}
	}
	return best
}

// planCoolWell: a drink and a splash at the well.
func (w *World) planCoolWell(a *Actor) *Activity {
	if a.Map != w.Over {
		return nil
	}
	well := w.nearestWell(a)
	if well == nil || dist(well.X, well.Y, a.X, a.Y) > 40*TS {
		return nil
	}
	act := newAct(ActRelax, "cooling off at the well", goObj(well, SpUse),
		useTick(AnDrink, HNone, 4, func(w *World, a *Actor, dm float64) {
			if w.amb().Chance(dm * 0.5) {
				w.EmitAmb(a.Map, PSplash, a.X, a.Y-28, 6, 4, 0xa0d0ff)
			}
		}, func(w *World, a *Actor) bool {
			a.Say(pickAmb(w, "Ahh. That's better.", "Cold as winter, that water.", "I needed that."), 2.2)
			return true
		}))
	act.Until = w.Clock + 25
	return act
}

// paddleBank: a land tile at the edge of the shallows, and the water
// tile beside it.
type paddleBank struct{ bx, by, wx, wy int }

// paddleBanks: every bit of bank along the shallows, found once.
func (w *World) paddleBanks() []paddleBank {
	if w.banks != nil {
		return w.banks
	}
	m := w.Over
	w.banks = []paddleBank{}
	for _, i := range w.shallows {
		wx, wy := int(i)%m.W, int(i)/m.W
		for _, d := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
			tx, ty := wx+d[0], wy+d[1]
			t := m.At(tx, ty)
			if m.Walkable(tx, ty) && m.BldAt(tx, ty) < 0 && (t == TGrass || t == TSand || t == TDirt) {
				w.banks = append(w.banks, paddleBank{tx, ty, wx, wy})
			}
		}
	}
	return w.banks
}

// paddleSpot: a bank of the shallows near you a child can stand at the
// edge of, and where the water is.
func (w *World) paddleSpot(a *Actor) (float64, float64, float64, float64, bool) {
	m := w.Over
	sx, sy := a.TileXY()
	banks := w.paddleBanks()
	if len(banks) == 0 {
		return 0, 0, 0, 0, false
	}
	// the dozen nearest, one picked at random
	near := make([]int, 0, 12)
	far := func(k int) int { return abs(banks[k].bx-sx) + abs(banks[k].by-sy) }
	for k := range banks {
		if far(k) > 60 {
			continue
		}
		if len(near) < cap(near) {
			near = append(near, k)
			continue
		}
		worst := 0
		for j := range near {
			if far(near[j]) > far(near[worst]) {
				worst = j
			}
		}
		if far(k) < far(near[worst]) {
			near[worst] = k
		}
	}
	for tries := 0; tries < 4 && len(near) > 0; tries++ {
		j := w.Rng.Intn(len(near))
		b := banks[near[j]]
		near = append(near[:j], near[j+1:]...)
		if m.At(b.wx, b.wy) != TWater || !m.Walkable(b.bx, b.by) || w.objAt(m, b.bx, b.by) {
			continue // iced over, flooded, or someone's left something there
		}
		if w.FindPath(a, m, sx, sy, b.bx, b.by, nil) == nil {
			continue
		}
		x, y := tileCenter(b.bx, b.by)
		fx, fy := tileCenter(b.wx, b.wy)
		// stand right at the edge, toes in
		return x + float64(b.wx-b.bx)*10, y + float64(b.wy-b.by)*10, fx, fy, true
	}
	return 0, 0, 0, 0, false
}

// planPaddle: down to the river to paddle in the shallows.
func (w *World) planPaddle(a *Actor) *Activity {
	if a.Map != w.Over {
		return nil
	}
	x, y, fx, fy, ok := w.paddleSpot(a)
	if !ok {
		return nil
	}
	st := []*Step{goTo(w.Over, x, y), &Step{Kind: SFace, X: fx, Y: fy}}
	for i := 0; i < 4; i++ {
		st = append(st, useTick(AnPlay, HNone, 4+w.Rng.Float()*4, func(w *World, a *Actor, dm float64) {
			if w.amb().Chance(dm * 1.5) {
				w.EmitAmb(a.Map, PSplash, (a.X+fx)/2, (a.Y+fy)/2, 2, 3, 0xb0e0ff)
			}
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.12) {
				a.Say(pickAmb(w, "It's freezing!", "Splash fight!", "I saw a fish!", "There's a crab! No, a stone.", "My toes have gone wrinkly."), 2)
			}
		}, nil), useTick(AnIdle, HNone, 1, nil, nil))
	}
	act := newAct(ActPlay, "paddling in the river", st...)
	act.Until = w.Clock + 50
	return act
}
