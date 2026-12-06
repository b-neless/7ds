package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Ferries. Where two places face each other across a lake or a narrow
// stretch of sea, a ferryman runs a boat between them every day: a short,
// cheap crossing that saves days of road round the water. Each crossing
// has its landing at either end, a jetty and the ferryman's hut, on the
// route between the two. Book a seat like any other passage.

const (
	ferryReach   = 14 // the farthest two places a ferry joins, in realm cells
	ferryMaxWide = 6  // the widest water it crosses
)

// waterBetween: how many cells of water a straight crossing from a to b
// takes, and whether it's water at all (not land the whole way).
func (r *Realm) waterBetween(a, b *Settlement) int {
	n := int(math.Max(math.Abs(float64(b.X-a.X)), math.Abs(float64(b.Y-a.Y))))
	if n == 0 {
		return 0
	}
	water := 0
	for i := 1; i < n; i++ {
		x := a.X + (b.X-a.X)*i/n
		y := a.Y + (b.Y-a.Y)*i/n
		switch r.at(x, y) {
		case RBSea, RBLake:
			water++
		}
	}
	return water
}

// passageBetween: a service already joining the two.
func (r *Realm) passageBetween(a, b string) bool {
	for _, s := range r.Passages {
		if s.From == a && s.To == b || s.From == b && s.To == a {
			return true
		}
	}
	return false
}

// addFerries: the crossings, laid out once (and added to an older save's
// passages the first time it's loaded).
func (w *World) addFerries() {
	r := w.Realm
	if r == nil || r.FerriesSet {
		return
	}
	r.FerriesSet = true
	var places []*Settlement
	for _, s := range r.Settlements {
		if !s.Home && !s.Abandoned && s.Kind != "hamlet" {
			places = append(places, s)
		}
	}
	sort.Slice(places, func(i, j int) bool { return places[i].Name < places[j].Name })
	id := 0
	for _, s := range r.Passages {
		id = max(id, s.ID)
	}
	for i, a := range places {
		for _, b := range places[i+1:] {
			d := math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))
			wet := r.waterBetween(a, b)
			if d > ferryReach || wet == 0 || wet > ferryMaxWide || r.passageBetween(a.Name, b.Name) {
				continue
			}
			op := givenNames[int(hash01("fy:"+a.Name+b.Name)*float64(len(givenNames)))%len(givenNames)] + " " + surnames[int(hash01("fys:"+a.Name+b.Name)*float64(len(surnames)))%len(surnames)]
			price := 2 + wet
			id++
			r.Passages = append(r.Passages, &Passage{ID: id, Kind: "ferry", Operator: op, From: a.Name, To: b.Name, Every: 1, Hour: 8, Seats: 8, Price: price, Days: 1})
			id++
			r.Passages = append(r.Passages, &Passage{ID: id, Kind: "ferry", Operator: op, From: b.Name, To: a.Name, Every: 1, Hour: 15, Seats: 8, Price: price, Days: 1})
			rt := w.route(a.Name, b.Name)
			if !hasStr(rt.Built, ferryLanding) {
				rt.Built = append(rt.Built, ferryLanding)
			}
		}
	}
}

const ferryLanding = "a ferry landing at each shore, with a jetty and the ferryman's hut"

// crossDay: the crossing itself: an hour or two on the water, unless the
// wind's too high to put out, when the ferryman waits for it to drop.
func (g *Game) crossDay(j *Journey) string {
	w := g.W
	var parts []string
	if w.Weather.Kind == WStorm || hash01(fmt.Sprintf("ferrywind:%d:%d", j.Passage, w.dayIndex())) < 0.06 {
		j.Delay++
		g.PassTimeAway(math.Floor(w.Clock/1440)*1440 + 1440 + 8*60)
		parts = append(parts, "The wind's too high to put out; you wait at the landing and the ferryman's wife finds you a bench by her fire for the night.")
	} else {
		parts = append(parts, w.ferryLine(j))
		j.Day = j.Days + j.Delay
		g.PassTimeAway(w.Clock + 100)
		parts = append(parts, w.arrive(j))
	}
	j.Log = append(j.Log, strings.Join(parts, " "))
	return strings.Join(parts, " ")
}

// ferryLine: the crossing, on the day of it.
func (w *World) ferryLine(j *Journey) string {
	s := w.service(j.Passage)
	if s == nil || s.Kind != "ferry" {
		return ""
	}
	return fmt.Sprintf("You board at the landing below %s. %s poles the ferry off the jetty and rows you over, the far shore growing, the water slapping the boards; you step off at %s's landing in an hour or two.", s.From, firstName(s.Operator), s.To)
}

// Sendings: the rarest passage of all. In a few of the realm's capitals a
// magister of the Gale thread will, for a great deal of money and once in
// a long while, send one traveller to another capital where a magister
// keeps the other end: you stand in the circle, the air folds, and you're
// there, sick and shaking, in an hour that should have been weeks of road.
// It's magic, not a machine: one person at a time, by a living mage, and
// it costs them as well as you.

const (
	sendingPrice = 90
	sendingEvery = 10
)

// addSendings: between the greatest capitals, a sending each way.
func (w *World) addSendings() {
	r := w.Realm
	if r == nil || r.SendingsSet {
		return
	}
	r.SendingsSet = true
	var caps []*Settlement
	for _, k := range r.Kingdoms {
		if s := r.S(k.Capital); s != nil && !s.Abandoned && !s.Home && (s.Kind == "city" || s.Kind == "town") {
			caps = append(caps, s)
		}
	}
	sort.Slice(caps, func(i, j int) bool {
		return caps[i].Pop > caps[j].Pop || caps[i].Pop == caps[j].Pop && caps[i].Name < caps[j].Name
	})
	if len(caps) > 3 {
		caps = caps[:3] // only the greatest keep a magister
	}
	id := 0
	for _, s := range r.Passages {
		id = max(id, s.ID)
	}
	for i, a := range caps {
		for _, b := range caps[i+1:] {
			op := givenNames[int(hash01("mg:"+a.Name+b.Name)*float64(len(givenNames)))%len(givenNames)] + " " + surnames[int(hash01("mgs:"+a.Name+b.Name)*float64(len(surnames)))%len(surnames)]
			ph := int(hash01("mgp:"+a.Name+b.Name) * sendingEvery)
			id++
			r.Passages = append(r.Passages, &Passage{ID: id, Kind: "sending", Operator: op, From: a.Name, To: b.Name, Every: sendingEvery, Phase: ph, Hour: 12, Seats: 1, Price: sendingPrice, Days: 0})
			id++
			r.Passages = append(r.Passages, &Passage{ID: id, Kind: "sending", Operator: op, From: b.Name, To: a.Name, Every: sendingEvery, Phase: (ph + 5) % sendingEvery, Hour: 12, Seats: 1, Price: sendingPrice, Days: 0})
		}
	}
}

// surname: the last of someone's names.
func surname(name string) string {
	f := strings.Fields(name)
	if len(f) == 0 {
		return name
	}
	return f[len(f)-1]
}

// sendDay: the sending itself.
func (g *Game) sendDay(j *Journey) string {
	w := g.W
	s := w.service(j.Passage)
	p := w.Player
	parts := []string{fmt.Sprintf("Magister %s chalks the circle and has you stand in it. The air folds round you like a cloak drawn tight, there's a roar like wind in a chimney, and you're on your knees on cold stone in %s, sick and shaking.", surname(s.Operator), s.To)}
	j.Day = j.Days + j.Delay
	drained := math.Max(5, p.P.Needs.Energy-45)
	g.skipInterruptible = false
	g.SkipTime(w.Clock+60, "The air folds...", func() {
		w.Player.P.Needs.Energy = drained // it takes it out of you
	})
	parts = append(parts, w.arrive(j))
	j.Log = append(j.Log, strings.Join(parts, " "))
	return strings.Join(parts, " ")
}
