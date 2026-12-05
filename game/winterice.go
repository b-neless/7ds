package game

// Winter ice. A couple of days into winter the shallows of the Wend freeze
// over: the margins and the slow pools turn to ice you can walk on, while
// the deep channel keeps running. Boats are frozen in at the bank until
// the thaw, and the village children take to the ice to slide about,
// arms out, shrieking. When spring comes it all melts back to water.
// The ice comes from the date, so nothing needs saving: a loaded winter
// freezes again.

const iceFromDay = 3 // the day of winter the shallows freeze

// shouldIce: is it ice weather?
func (w *World) shouldIce() bool {
	return w.Season() == 3 && w.SeasonDay() >= iceFromDay
}

// noteWaters remembers the river as the world made it, before any save
// or spell changed a tile, so the ice always knows what to melt back to.
func (w *World) noteWaters() {
	m := w.Over
	w.shallows, w.deeps = nil, nil
	for i, t := range m.T {
		switch t {
		case TWater:
			w.shallows = append(w.shallows, int32(i))
		case TDeep:
			w.deeps = append(w.deeps, int32(i))
		}
	}
}

// iceOn: the shallows are frozen right now.
func (w *World) iceOn() bool {
	m := w.Over
	for _, i := range w.shallows {
		if m.T[i] == TIce {
			return true
		}
	}
	return false
}

// applyIce makes the river match the season: the shallows ice over in
// winter and melt in spring. It also melts any ice a spell (or an old
// save) left on the river out of season.
func (w *World) applyIce() {
	m := w.Over
	if m == nil {
		return
	}
	set := func(i int32, t Tile) {
		w.SetTile(m, int(i)%m.W, int(i)/m.W, t)
	}
	if w.shouldIce() {
		if p := w.Player; p != nil && p.InBoat != nil {
			return // not with you out on the water; tomorrow
		}
		for _, i := range w.shallows {
			if m.T[i] == TWater {
				set(i, TIce)
			}
		}
		return
	}
	for _, i := range w.shallows {
		if m.T[i] == TIce {
			set(i, TWater)
		}
	}
	for _, i := range w.deeps {
		if m.T[i] == TIce && !w.thawing(m, i) {
			set(i, TDeep)
		}
	}
}

// thawing: a spell's ice that will melt by itself.
func (w *World) thawing(m *Map, i int32) bool {
	tx, ty := int(i)%m.W, int(i)/m.W
	for _, c := range w.thaw {
		if c.m == m && c.tx == tx && c.ty == ty {
			return true
		}
	}
	return false
}

// frozenIn: a boat stuck in the ice.
func (w *World) frozenIn(b *Actor) bool {
	if b == nil || b.Map == nil {
		return false
	}
	tx, ty := int(b.X)/TS, int(b.Y)/TS
	return b.Map.At(tx, ty) == TIce
}

// iceSpot: somewhere on the ice near the village, for sliding.
func (w *World) iceSpot(a *Actor) (float64, float64, bool) {
	m := w.Over
	best, bd := int32(-1), 1e18
	for k := 0; k < 40 && len(w.shallows) > 0; k++ {
		i := w.shallows[w.amb().Intn(len(w.shallows))]
		if m.T[i] != TIce {
			continue
		}
		x, y := tileCenter(int(i)%m.W, int(i)/m.W)
		if d := dist(a.X, a.Y, x, y); d < bd {
			best, bd = i, d
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	x, y := tileCenter(int(best)%m.W, int(best)/m.W)
	return x, y, true
}

// planIcePlay: off to slide on the frozen river.
func (w *World) planIcePlay(a *Actor) *Activity {
	x, y, ok := w.iceSpot(a)
	if !ok {
		return nil
	}
	m := w.Over
	var st []*Step
	st = append(st, goTo(m, x, y))
	for i := 0; i < 5; i++ {
		// along the ice and back, a run and a long slide
		dx := w.amb().FRange(-2.5, 2.5) * TS
		tx, ty := int(x+dx)/TS, int(y)/TS
		if m.At(tx, ty) != TIce {
			dx = -dx
		}
		st = append(st, runTo(m, x+dx, y), useTick(AnIdle, HNone, 1.2, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.2) {
				a.Say(pickAmb(w, "Wheee!", "Look, no hands!", "I'm sliding!", "Whoa, whoa, whoa!"), 1.6)
			}
		}, nil))
	}
	act := newAct(ActPlay, "sliding on the ice", st...)
	act.Until = w.Clock + 90 // the walk down to the river, and a good long play
	return act
}
