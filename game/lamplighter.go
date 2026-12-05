package game

import "math"

// The lamplighter. The village's street lamps don't light themselves: as
// the sun goes down (earlier in winter, later in summer) one of the
// Wardens (or, if none is free, some other grown-up) takes a torch and
// walks the round, lamp by lamp from the nearest, and at first light
// someone goes round again putting them out. So the lamps come on one at
// a time across the village as the light goes. If the round is broken off
// (a wolf, a fire, supper), whatever's still dark is lit a couple of hours
// after sunset all the same, and anything still burning goes out a few
// hours after sunrise. Fog lights them regardless, as before.

// lampHours: when the evening round sets out (as the sun goes), when the
// morning round goes (first light), and the catch-up times after each.
func (w *World) lampHours() (dusk, dawn, lateNight, lateDay float64) {
	rise, set := w.sunTimes()
	dusk, dawn = set-0.75, rise+0.1
	return dusk, dawn, dusk + 2.75, dawn + 3
}

// lamps: the street lamps of the valley.
func (w *World) lamps() []*Object {
	return w.ObjectsOf(w.Over, OLamp)
}

// lampsWant: should the lamps be burning at this hour?
func (w *World) lampsWant() bool {
	h := w.Hour()
	dusk, dawn, _, _ := w.lampHours()
	return h >= dusk || h < dawn
}

// syncLamps sets every lamp by the clock (a loaded game).
func (w *World) syncLamps() {
	_, dawn, late, _ := w.lampHours()
	on := w.Hour() >= late || w.Hour() < dawn
	for _, o := range w.lamps() {
		o.Lit = on
	}
}

// lampTick runs once a game minute: sends out the rounds, and catches up
// on anything the rounds missed.
func (w *World) lampTick() {
	h := w.Hour()
	today := w.today1()
	want := w.lampsWant()
	lampDusk, lampDawn, lampLateNight, lampLateDay := w.lampHours()
	var todo []*Object
	for _, o := range w.lamps() {
		if !o.Hidden && o.Lit != want {
			todo = append(todo, o)
		}
	}
	if len(todo) == 0 {
		return
	}
	switch {
	case want && h >= lampLateNight || !want && h >= lampLateDay && h < lampDusk:
		for _, o := range todo {
			o.Lit = want // the round was broken off: done all the same
		}
		return
	case want && h >= lampDusk && w.lampEve != today:
		w.lampEve = today
		w.sendLamplighter(todo, true)
	case !want && h >= lampDawn && h < lampLateDay && w.lampMorn != today:
		w.lampMorn = today
		w.sendLamplighter(todo, false)
	}
}

// lamplighterFor: a Warden on duty if one's free, else a free grown-up,
// nearest the first lamp.
func (w *World) lamplighterFor(first *Object) *Actor {
	return w.freeHandNear(first.X, first.Y)
}

// sendLamplighter plans the round, nearest lamp first.
func (w *World) sendLamplighter(todo []*Object, light bool) {
	sq := todo[0]
	for _, o := range todo {
		// start from the square's lamps (the middle of the village)
		if dist(o.X, o.Y, 60*TS, 45*TS) < dist(sq.X, sq.Y, 60*TS, 45*TS) {
			sq = o
		}
	}
	a := w.lamplighterFor(sq)
	if a == nil {
		return // the catch-up later lights them
	}
	// nearest-neighbour route from the first lamp
	route := []*Object{sq}
	left := map[*Object]bool{}
	for _, o := range todo {
		if o != sq {
			left[o] = true
		}
	}
	for len(left) > 0 {
		cur := route[len(route)-1]
		var nx *Object
		nd := math.Inf(1)
		for o := range left {
			if d := dist(cur.X, cur.Y, o.X, o.Y); d < nd || d == nd && o.ID < nx.ID {
				nx, nd = o, d
			}
		}
		delete(left, nx)
		route = append(route, nx)
	}
	held, label := HTorch, "lighting the lamps"
	if !light {
		held, label = HNone, "putting out the lamps"
	}
	var st []*Step
	for _, o := range route {
		o := o
		st = append(st, goTo(o.Map, o.X, o.Y+14), &Step{Kind: SFace, X: o.X, Y: o.Y - 20},
			use(AnWork, held, 0.5, func(w *World, a *Actor) bool {
				if o.Lit != light {
					o.Lit = light
					if light {
						w.EmitAmb(o.Map, PEmber, o.X, o.Y-50, 8, 4, 0xffc060)
					} else {
						w.EmitAmb(o.Map, PSmoke, o.X, o.Y-50, 8, 1, 0xa0a0a8)
					}
				}
				return true
			}))
	}
	act := newAct(ActPatrol, label, st...)
	act.Until = w.Clock + 3*60
	w.SetActivity(a, act)
	if light {
		a.Say(pickAmb(w, "Lamps, then.", "Dark's coming on.", "Round the lamps again."), 2.5)
	}
}
