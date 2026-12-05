package game

import (
	"math"
	"sort"
)

// Smell. The air carries what's really there: bread from the bakery's
// ovens of a morning, cooking and ale from the Kettle at mealtimes, wood
// smoke from fires and chimneys (and a burning field, strongest of all),
// flowers in bloom, animals in their pens and yards, damp after rain,
// spoiled food, someone who hasn't washed, drink on someone's breath, and
// a carcass going off. A smell carries further downwind and hardly at all
// upwind, and a wall between keeps most of it out.
//
// You notice a smell when you come into it, now and then and not over and
// over: a line telling you what it is and roughly which way, never exactly
// where (wood smoke might be a chimney or something burning). Villagers
// notice too: the hungry at the bakery's door, a nose wrinkled at someone
// unwashed or a whiff of drink, someone who smells something dead and
// goes to look, and anyone who smells smoke from a fire too far off to
// see, who raises the alarm. The wild animals smell you: a deer or a boar
// downwind of you bolts from much further off, so a hunter keeps the wind
// in their face.

type scentKind int

const (
	scBread scentKind = iota
	scCooking
	scAle
	scSmoke
	scBurning
	scFlowers
	scAnimals
	scDamp
	scSpoiled
	scUnwashed
	scDecay
	nScents
)

var scentWords = [nScents]string{
	"fresh bread", "cooking", "ale", "wood smoke", "smoke", "flowers", "animals", "damp", "something gone off", "someone unwashed", "something dead",
}

// scentSrc: something giving off a smell.
type scentSrc struct {
	Kind     scentKind
	Map      *Map
	X, Y     float64
	Strength float64
	Reach    float64 // tiles, in still air
	Bld      int     // the building it's inside, or -1 outdoors
	By       *Actor  // whose smell it is (unwashed, drink, spoiled food on them)
}

// windVec: which way the wind blows (towards), and how hard.
func (w *World) windVec() (float64, float64, float64) {
	a := w.Weather.WindDir
	return math.Cos(a), math.Sin(a), w.Weather.Wind
}

// windDrift: the wind backs and veers a little through the day.
func (w *World) windDrift(dm float64) {
	w.Weather.WindDir += w.amb().FRange(-0.02, 0.02) * dm
}

// scentSources: everything smelling, gathered once a game minute.
func (w *World) scentSources() []scentSrc {
	if w.scents != nil && w.scentAt == int(w.Clock) {
		return w.scents
	}
	w.scentAt = int(w.Clock)
	var out []scentSrc
	add := func(k scentKind, m *Map, x, y, s, reach float64, bld int, by *Actor) {
		out = append(out, scentSrc{k, m, x, y, s, reach, bld, by})
	}
	h := w.Hour()
	for i, b := range w.Buildings {
		if b.Map != w.Over || len(b.Doors) == 0 {
			continue
		}
		dx, dy := tileCenter(b.X+b.Doors[0], b.Y+b.H)
		switch b.Kind {
		case BBakery:
			if h >= 5 && h < 13 && b.Stock[IBread] > 0 {
				add(scBread, w.Over, dx, dy, 1, 11, -1, nil)
				add(scBread, w.Over, dx, dy-TS*2, 1.2, 6, i, nil)
			}
		case BTavern:
			if h >= 11 && h < 14 || h >= 17 && h < 22 {
				add(scCooking, w.Over, dx, dy, 0.8, 8, -1, nil)
				add(scCooking, w.Over, dx, dy-TS*2, 1, 6, i, nil)
			}
			if h >= 17 || h < 1 {
				add(scAle, w.Over, dx, dy-TS*2, 0.7, 5, i, nil)
			}
		}
	}
	m := w.Over
	for _, o := range m.Objects {
		if o.Hidden {
			continue
		}
		switch o.Kind {
		case OCampfire, OFire:
			if o.Lit {
				add(scSmoke, m, o.X, o.Y, 1, 12, -1, nil)
			}
		case OCarcass:
			// it gets worse as the days go
			add(scDecay, m, o.X, o.Y, 0.6+math.Min(1, math.Max(0, 2880-o.Life)/2880), 13, -1, nil)
		case OFlowers:
			if s := w.Season(); s <= 1 {
				add(scFlowers, m, o.X, o.Y, 0.25, 3, -1, nil)
			}
		case OPantry, OCrate, OChest:
			if o.Items[ISpoiled] > 0 {
				add(scSpoiled, o.Map, o.X, o.Y, 0.4+0.1*math.Min(5, float64(o.Items[ISpoiled])), 3, o.Bld, nil)
			}
		}
	}
	for _, f := range w.Fires {
		x, y := tileCenter(f.TX, f.TY)
		add(scBurning, f.Map, x, y, 1.6, 26, -1, nil)
	}
	if w.Weather.Rain > 0.3 || w.Weather.Fog > 0.4 {
		// (damp is everywhere outdoors: one source at the player will do)
		if p := w.Player; p != nil && p.Map == m {
			add(scDamp, m, p.X, p.Y, 0.5, 99, -1, nil)
		}
	}
	for _, a := range w.Actors {
		if a.Removed || a.Map == nil {
			continue
		}
		bld := -1
		if a.Map.Indoor {
			bld = 0
		}
		if a.Pet != nil || a.Horse != nil {
			add(scAnimals, a.Map, a.X, a.Y, 0.3, 4, bld, nil)
		}
		if a.P != nil {
			if a.P.Needs.Hygiene < 25 {
				add(scUnwashed, a.Map, a.X, a.Y, (25-a.P.Needs.Hygiene)/25+0.3, 2.5, bld, a)
			}
			if drunkLevel(a.P.Drink) >= 1 {
				add(scAle, a.Map, a.X, a.Y, 0.5, 1.5, bld, a)
			}
			if a.Inv != nil && a.Inv.Count(ISpoiled) > 0 {
				add(scSpoiled, a.Map, a.X, a.Y, 0.5, 2.5, bld, a)
			}
		}
	}
	w.scents = out
	return out
}

// smellOf: how strongly something reaches a nose at (x, y) on map m,
// inside building bld (-1 outdoors).
func (w *World) smellOf(s *scentSrc, m *Map, x, y float64, bld int) float64 {
	if s.Map != m {
		return 0
	}
	dx, dy := x-s.X, y-s.Y
	d := math.Hypot(dx, dy) / TS
	reach := s.Reach
	if d > 0.5 {
		// downwind it carries, upwind it doesn't
		wx, wy, wk := w.windVec()
		reach *= 1 + 0.9*wk*(dx*wx+dy*wy)/(d*TS)
	}
	if reach <= 0 || d > reach {
		return 0
	}
	v := s.Strength * (1 - d/reach)
	if s.Bld != bld && !(s.Bld < 0 && bld < 0) {
		v *= 0.2 // a wall between
	}
	return v
}

// smellsAt: what can be smelt at a place, strongest first.
func (w *World) smellsAt(m *Map, x, y float64, bld int, skip *Actor) []sensed {
	var best [nScents]sensed
	for i := range w.scentSources() {
		s := &w.scents[i]
		if s.By != nil && s.By == skip {
			continue // (you don't smell yourself)
		}
		if v := w.smellOf(s, m, x, y, bld); v > best[s.Kind].V {
			best[s.Kind] = sensed{s.Kind, v, s}
		}
	}
	var out []sensed
	for _, b := range best {
		if b.V > 0.15 {
			out = append(out, b)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].V > out[j].V })
	return out
}

type sensed struct {
	K   scentKind
	V   float64
	Src *scentSrc
}

// whichWay: roughly where a smell is coming from: upwind, or a quarter of
// the compass, never exactly where.
func (w *World) whichWay(fromX, fromY float64, s *scentSrc) string {
	dx, dy := s.X-fromX, s.Y-fromY
	if math.Hypot(dx, dy) < 3*TS {
		return "close by"
	}
	wx, wy, wk := w.windVec()
	if wk > 0.3 && -(dx*wx+dy*wy)/math.Hypot(dx, dy) > 0.7 {
		return "on the wind"
	}
	switch {
	case math.Abs(dx) > math.Abs(dy)*1.5:
		if dx > 0 {
			return "from the east"
		}
		return "from the west"
	case math.Abs(dy) > math.Abs(dx)*1.5:
		if dy > 0 {
			return "from the south"
		}
		return "from the north"
	}
	return "from somewhere about"
}

// playerBld: the building the player is in, for walls between.
func (w *World) actorBld(a *Actor) int {
	if a.Map != nil && a.Map.Indoor {
		return 0
	}
	return -1
}

// smellTick, once a game minute: you notice a smell you've come into
// (each kind not more than once an hour), and so do the villagers.
func (w *World) smellTick() {
	p := w.Player
	if p == nil || p.P == nil || p.Map == nil {
		return
	}
	w.windDrift(1)
	if w.smelt == nil {
		w.smelt = map[scentKind]float64{}
	}
	if !p.Sleeping {
		for _, s := range w.smellsAt(p.Map, p.X, p.Y, w.actorBld(p), p) {
			if s.V < 0.35 || w.Clock-w.smelt[s.K] < 60 || w.Clock-w.smeltAny < 20 {
				continue
			}
			w.smelt[s.K], w.smeltAny = w.Clock, w.Clock
			if line := w.smellLine(s, p); line != "" {
				w.Toast(line, 0xc8d0b8)
			}
			break
		}
	}
	w.npcSmells()
}

func (w *World) smellLine(s sensed, p *Actor) string {
	way := w.whichWay(p.X, p.Y, s.Src)
	switch s.K {
	case scBread:
		return "The smell of fresh bread, " + way + "."
	case scCooking:
		return "Something good cooking, " + way + "."
	case scAle:
		if s.Src.By != nil {
			return "There's drink on someone's breath."
		}
		return "Ale and wood smoke."
	case scSmoke:
		return "Wood smoke on the air, " + way + ". A chimney, or something burning?"
	case scBurning:
		return "Smoke, thick and close, " + way + ". Something's burning."
	case scFlowers:
		return "Flowers, sweet on the air."
	case scAnimals:
		return "A warm smell of animals, " + way + "."
	case scDamp:
		return "Everything smells of wet earth."
	case scSpoiled:
		if s.Src.By == p {
			return "Something in your bag has gone off."
		}
		return "Something's gone off, " + way + "."
	case scUnwashed:
		return "Someone near you needs a wash."
	case scDecay:
		return "A sweetish, rotten smell, " + way + ". Something dead, somewhere."
	}
	return ""
}

// npcSmells: a few villagers out and about notice what's on the air.
func (w *World) npcSmells() {
	r := w.amb()
	p := w.Player
	for k := 0; k < 3; k++ {
		if len(w.Actors) == 0 {
			return
		}
		a := w.Actors[r.Intn(len(w.Actors))]
		n := a.NPC
		if n == nil || a.Removed || a.Sleeping || a.Map == nil || a.BubbleT > 0 || n.Dead {
			continue
		}
		ss := w.smellsAt(a.Map, a.X, a.Y, w.actorBld(a), a)
		if len(ss) == 0 {
			continue
		}
		s := ss[0]
		switch s.K {
		case scBread, scCooking:
			if n.Needs[NHunger] < 50 && r.Chance(0.3) {
				a.Say(pickAmb(w, "Mm. Fresh bread.", "Smell that. My stomach's talking.", "Is that the Kettle's stew?"), 2.5)
			}
		case scUnwashed:
			if s.Src.By == p && r.Chance(0.3) {
				a.Say(pickAmb(w, "Phew.", "Someone's been working hard, I see.", "There's a washstand at the Kettle, you know."), 2.5)
				n.R(p.ID).Aff -= 0.5
			}
		case scAle:
			if s.Src.By == p && r.Chance(0.2) {
				a.Say(pickAmb(w, "Been at the Kettle, have we?", "Smells like a good evening."), 2.5)
			}
		case scDecay:
			if s.V > 0.5 && r.Chance(0.4) {
				a.Say(pickAmb(w, "Ugh. Something's died out here.", "What's that smell?", "Something dead, nearby."), 2.5)
			}
		case scBurning:
			// too far to see it, near enough to smell it: raise the alarm
			if s.V > 0.3 && dist(a.X, a.Y, s.Src.X, s.Src.Y) > 12*TS {
				a.Say(pickAmb(w, "Smoke! Something's burning!", "I smell burning. Fire!"), 3)
				w.Broadcast(&Stimulus{Kind: StFire, Map: s.Src.Map, X: s.Src.X, Y: s.Src.Y, Radius: 30 * TS, Severity: 0.6})
			}
		case scSmoke:
			if n.Role == RoleWarden && s.V > 0.6 && r.Chance(0.1) {
				a.Say("Somebody's got a fire going.", 2)
			}
		}
	}
}

// smeltBy: does a wild creature catch your scent? Downwind of you it does,
// from further off than it would see you; the wind in your face, it
// doesn't till you're close.
func (w *World) smeltBy(a *Actor, flee float64, nose float64) bool {
	p := w.Player
	if p == nil || p.Map != a.Map || nose <= 0 {
		return false
	}
	dx, dy := a.X-p.X, a.Y-p.Y
	d := math.Hypot(dx, dy)
	if d < 1 {
		return true
	}
	wx, wy, wk := w.windVec()
	down := (dx*wx + dy*wy) / d // 1: right downwind of you
	if down <= 0.3 || wk < 0.1 {
		return false
	}
	return d < flee*(1+nose*wk*down*2.2)
}
