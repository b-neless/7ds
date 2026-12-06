package game

import "math"

// Villagers' own thirst, cleanliness and cold (LIFE §18). Alongside their
// hunger, sleep and the privy, every villager now gets thirsty (faster in
// the heat and at hard work; a meal or the Kettle slakes it, or a drink at
// the well or from the water butt at home), gets grimy (from work, mud and
// rain; washed off at their washstand, at the well or in the river of a
// morning or evening), and gets cold (from the season, the night, rain and
// wet, as you do, against the warmth of walls, a fire or a stove; they go
// home to the fire, or to the Kettle's hearth). Each is counted up from
// nothing, so a villager from an older save starts slaked, clean and warm.
// They weigh on comfort and mood, and past a point they'll stop what
// they're doing and see to it.

// bodyTick: thirst, grime and cold, reckoned every ten minutes or so
// (working out what's warming someone means looking round them, which is
// too dear to do every moment for everyone).
func (w *World) bodyTick(a *Actor, dm float64) {
	n := a.NPC
	n.bodyAcc += dm
	if n.bodyAcc < 10 {
		return
	}
	dm, n.bodyAcc = n.bodyAcc, 0
	act := ActIdle
	if n.Act != nil {
		act = n.Act.Kind
	}
	outdoors := a.Map == w.Over && w.BuildingAt(a.Map, a.X, a.Y) == nil
	// thirst
	th := 0.07
	if a.Sleeping {
		th *= 0.3
	}
	if outdoors && w.hot() && !w.shaded(a) {
		th *= 1 + 2*w.heat()
	}
	if act == ActWork {
		th *= 1.4
	}
	switch act {
	case ActEat, ActTavern:
		n.Thirst -= dm * 3 // a meal comes with a drink
	default:
		n.Thirst += dm * th
	}
	// grime
	gr := 0.004
	switch {
	case a.Sleeping:
		gr = 0
	case act == ActWork:
		gr = 0.016
	}
	if outdoors && w.Weather.Raining() {
		gr += 0.01 // mud
	}
	n.Grime += dm * gr
	// rain soaks them through unless they're under something; they dry
	// slowly outdoors, quicker indoors, fastest by a fire
	wasWet := n.Wet
	switch {
	case a.Swimming:
		n.Wet = 1
	case outdoors && w.Weather.Raining() && w.shelterAt(a.Map, a.X, a.Y) == 0:
		k := (0.6 + 0.6*w.Weather.Rain) / 60
		if sh := a.Sheet; sh != nil && (sh.Look.Cape || sh.Look.Hat == HatHood) {
			k *= 0.55 // a hood and a good cloak keep the worst off
		}
		n.Wet = math.Min(1, n.Wet+dm*k)
	default:
		dry := 0.25
		switch {
		case w.nearHeat(a):
			dry = 1.2
		case !outdoors:
			dry = 0.5
		case w.hot():
			dry = 0.6
		}
		n.Wet = math.Max(0, n.Wet-dm*dry/60)
	}
	if n.Wet >= 0.7 && wasWet < 0.7 && a.BubbleT <= 0 && !a.Sleeping {
		a.Say(pickAmb(w, "Soaked to the skin.", "Wet through. Look at me.", "I'm wringing wet.", "Not a dry stitch on me."), 2.2)
	}
	// cold, as it is for you, against what's warming them
	cold := w.ambientCold(a) - w.shelterWarmth(a)
	if cold > 0 {
		n.Chill += dm * cold * 0.02
	} else {
		n.Chill -= dm * 0.4
	}
	n.Thirst = math.Max(0, math.Min(100, n.Thirst))
	n.Grime = math.Max(0, math.Min(100, n.Grime))
	n.Chill = math.Max(0, math.Min(100, n.Chill))
	// what it costs them
	if n.Thirst > 60 {
		n.Needs[NComfort] -= dm * 0.05
	}
	if n.Grime > 70 {
		n.Needs[NComfort] -= dm * 0.03
	}
	if n.Wet > 0.6 {
		n.Needs[NComfort] -= dm * 0.03
	}
	if n.Chill > 40 {
		n.Needs[NComfort] -= dm * 0.06
		n.Emo.Stress = math.Min(1, n.Emo.Stress+dm*0.001)
	}
}

// bodyPlan: whether thirst, grime or cold should stop what they're doing.
func (w *World) bodyPlan(a *Actor, blk ActKind) *Activity {
	n := a.NPC
	if blk == ActSleep || a.Sleeping {
		return nil
	}
	switch {
	case n.Soiled:
		return w.planWash(a) // after an accident, whatever they were doing
	case n.Thirst > 72:
		return w.planDrink(a)
	case n.Chill > 60 && blk != ActWork || n.Chill > 85:
		if act := w.planWarmUp(a); act != nil {
			return act // a fire close by
		}
		return w.planGetWarm(a)
	case n.Wet > 0.6 && !w.Weather.Raining() && blk != ActWork:
		// in from the rain: dry off by a fire
		if act := w.planWarmUp(a); act != nil {
			return act
		}
		return w.planGetWarm(a)
	case n.Grime > 75 && blk != ActWork && (w.Hour() < 9 || w.Hour() > 18):
		return w.planWash(a)
	}
	return nil
}

// planDrink: the well, if it's handy; the Kettle if they've the coin and
// it's nearer to hand; or the water butt at home.
func (w *World) planDrink(a *Actor) *Activity {
	n := a.NPC
	drunk := func(w *World, a *Actor) bool {
		n.Thirst = 0
		if a.BubbleT <= 0 && w.amb().Chance(0.3) {
			a.Say(pickAmb(w, "Ahh. That's better.", "I was parched.", "Cold as winter, that water."), 2)
		}
		return true
	}
	if x, y, ok := w.nearBank(a, 15); ok && w.Season() != 3 {
		// the river's nearer than any well: a drink from it
		act := newAct(ActEat, "a drink at the river", goTo(w.Over, x, y), use(AnDrink, HNone, 3, drunk))
		act.Until = w.Clock + 40
		return act
	}
	if a.Map == w.Over {
		if well := w.nearestWell(a); well != nil && dist(well.X, well.Y, a.X, a.Y) < 30*TS {
			act := newAct(ActEat, "a drink at the well", goObj(well, SpUse), use(AnDrink, HNone, 3, drunk))
			act.Until = w.Clock + 40
			return act
		}
	}
	if h := n.Home; h != nil {
		cx, cy := h.Center()
		act := newAct(ActEat, "a drink at home", goTo(h.Map, cx, cy), use(AnDrink, HNone, 3, drunk))
		act.Until = w.Clock + 60
		return act
	}
	return nil
}

// planGetWarm: home to the fire, or to the Kettle's hearth.
func (w *World) planGetWarm(a *Actor) *Activity {
	n := a.NPC
	var fire *Object
	for _, b := range []*Building{n.Home, w.BuildingByKind(BTavern)} {
		if b == nil {
			continue
		}
		for _, o := range b.Map.Objects {
			if o.Bld == b.ID && (o.Kind == OHearth || o.Kind == OStove) && w.heatOn(o) {
				fire = o
				break
			}
		}
		if fire != nil {
			break
		}
	}
	if fire == nil {
		if n.Home == nil {
			return nil
		}
		cx, cy := n.Home.Center()
		return newAct(ActRelax, "getting out of the cold", goTo(n.Home.Map, cx, cy), useTick(AnIdle, HNone, 30, func(w *World, a *Actor, dm float64) {}, nil))
	}
	label := "warming up by the fire"
	if n.Wet > 0.4 {
		label = "drying off by the fire"
	}
	act := newAct(ActRelax, label, goTo(fire.Map, fire.X, fire.Y+TS), useTick(AnIdle, HNone, 40, func(w *World, a *Actor, dm float64) {
		a.FaceToward(fire.X, fire.Y)
		if n.Wet > 0.3 && a.BubbleT <= 0 && w.amb().Chance(dm*0.04) {
			a.Say(pickAmb(w, "Steaming like a pudding.", "Nearly dry.", "That's the damp going."), 2)
		}
		if n.Chill <= 5 && a.BubbleT <= 0 && w.amb().Chance(dm*0.05) {
			a.Say(pickAmb(w, "That's my fingers back.", "Nothing like a fire on a cold day.", "Brr. Better."), 2)
		}
	}, nil))
	act.Until = w.Clock + 60
	return act
}

// planWash: the washstand at home, or a wash at the well.
func (w *World) planWash(a *Actor) *Activity {
	n := a.NPC
	label := "washing"
	if n.Soiled {
		label = "washing their clothes"
	}
	washed := func(w *World, a *Actor) bool {
		n.Grime = 0
		n.Soiled = false
		n.Emo.Embarrass = math.Min(n.Emo.Embarrass, 0.2)
		n.Needs[NComfort] = math.Min(100, n.Needs[NComfort]+10)
		return true
	}
	if h := n.Home; h != nil {
		for _, o := range h.Map.Objects {
			if o.Bld == h.ID && o.Kind == OWashstand {
				act := newAct(ActRelax, label, goObj(o, SpUse), use(AnDrink, HNone, 6, washed))
				act.Until = w.Clock + 40
				return act
			}
		}
	}
	if x, y, ok := w.nearBank(a, 15); ok && w.Season() != 3 {
		act := newAct(ActRelax, label+" in the river", goTo(w.Over, x, y), use(AnDrink, HNone, 8, washed))
		act.Until = w.Clock + 50
		return act
	}
	if well := w.villageWell(a); well != nil {
		act := newAct(ActRelax, label+" at the well", goObj(well, SpUse), useTick(AnDrink, HNone, 6, func(w *World, a *Actor, dm float64) {
			if w.amb().Chance(dm * 0.4) {
				w.EmitAmb(a.Map, PSplash, a.X, a.Y-24, 4, 3, 0xa0d0ff)
			}
		}, washed))
		act.Until = w.Clock + 50
		return act
	}
	return nil
}

// villageWell: the well they'd go to: the nearest, if they're out of doors
// on the valley floor; otherwise the village well (they walk down to it).
func (w *World) villageWell(a *Actor) *Object {
	if a.Map == w.Over {
		if well := w.nearestWell(a); well != nil && dist(well.X, well.Y, a.X, a.Y) < 40*TS {
			return well
		}
		return nil
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OWell && !o.Hidden {
			return o
		}
	}
	return nil
}

// nearBank: the nearest spot on the river's edge, if it's within reach
// (tiles) and nearer than the nearest well; out of doors on the valley
// floor only.
func (w *World) nearBank(a *Actor, reach int) (float64, float64, bool) {
	if a.Map != w.Over {
		return 0, 0, false
	}
	m := w.Over
	sx, sy := a.TileXY()
	best, bd := -1, reach+1
	banks := w.paddleBanks()
	for k, b := range banks {
		d := abs(b.bx-sx) + abs(b.by-sy)
		if d < bd && m.At(b.wx, b.wy) == TWater && m.Walkable(b.bx, b.by) {
			best, bd = k, d
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	if well := w.nearestWell(a); well != nil && int(dist(well.X, well.Y, a.X, a.Y)/TS) <= bd {
		return 0, 0, false // the well's as near
	}
	x, y := tileCenter(banks[best].bx, banks[best].by)
	return x, y, true
}

// bodyMoodLine: what a villager says of how they are when it's their
// body that's bothering them: wet through, frozen, parched, filthy.
func bodyMoodLine(a *Actor) string {
	n := a.NPC
	switch {
	case n.Wet > 0.6:
		return "Soaked to the skin, since you ask. I'll be glad of a fire."
	case n.Chill > 60:
		return "Frozen to the bone. I can't feel my fingers."
	case n.Thirst > 72:
		return "Parched. I'd kill for a drink of water."
	case n.Grime > 80:
		return "Filthy, after the day I've had. I want a wash."
	}
	return ""
}

// updateDrips: someone wet through drips as they go, where you'd see it.
// Purely to look at; the world's own dice aren't touched.
func (w *World) updateDrips(dt float64) {
	p := w.Player
	if p == nil {
		return
	}
	for _, a := range w.Actors {
		if a.Removed || a.Map != p.Map || a.Swimming || a.InBoat != nil || dist(a.X, a.Y, p.X, p.Y) > 14*TS {
			continue
		}
		wet := 0.0
		switch {
		case a.P != nil:
			wet = a.P.Wet
		case a.NPC != nil:
			wet = a.NPC.Wet
		}
		if wet < 0.45 {
			continue
		}
		r := w.amb()
		if !r.Chance(dt * wet * 2.2) {
			continue
		}
		_, up, ok := breathHeight(a)
		if !ok {
			continue
		}
		before := len(w.Parts)
		w.EmitAmb(a.Map, PSplash, a.X+r.FRange(-6, 6), a.Y, up*r.FRange(0.3, 0.8), 1, 0x9cc8f0)
		if len(w.Parts) > before {
			pt := w.Parts[len(w.Parts)-1]
			pt.VX, pt.VY, pt.VZ = 0, 0, -30 // a drop falling from the hem
			pt.Max = 0.5
		}
	}
}
