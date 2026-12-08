package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The realm's politics beyond war. Kingdoms are governed in different
// ways (a crown, a prince, a high priest and his conclave, a merchant
// league's elected speaker, clan chiefs in council, or a council of the
// realm) and those can change: a regency council after a weak reign, a
// strongman over a bankrupt league, a crown over a fractured priesthood,
// clans that grow rich and crown a king. Every town has someone who
// governs it, by the kingdom's custom (a lord, a prior, a guild-master, a
// chief, a reeve), unless it has a charter and elects its own mayor; a
// chartered town in a failing kingdom can be let go to govern itself.
// Land is held by the kingdom's custom too.
//
// Kingdoms negotiate as well as fight, by named envoys: trade agreements
// that lift the tolls at their borders, alliances that make an attacker
// think twice, roads and bridges built together that shorten the way,
// treaties ending wars that keep the peace for years. They change their
// laws. Two friendly crowns can unite by marriage, and a sprawling,
// unsettled kingdom can divide itself peacefully in two.
//
// New places are founded in stages, never all at once: the land found,
// the means gathered, shelter built, water and food secured, the work
// organised, rules agreed, families drawn in, roads laid. A founding can
// fail. The player can found one too, from a town abroad, by the custom of
// the land: bought outright, granted by the crown, leased from a temple,
// or given by the clans to someone they know.

type Pact struct {
	Kind  string // trade, alliance, road, treaty
	A, B  string
	Day   int
	Until int    `json:",omitempty"` // a treaty's term
	Envoy string `json:",omitempty"`
}

var govNames = map[string]string{
	"kingdom": "a monarchy", "principality": "a principality", "theocracy": "a theocracy ruled by a high priest",
	"merchant league": "a merchant league under an elected speaker", "clanholds": "clanholds whose chiefs sit in council", "council": "a council of the realm",
}

var landCustom = map[string]string{
	"kingdom": "land held of the crown", "principality": "fiefs held of the prince", "theocracy": "temple land, leased",
	"merchant league": "freehold, bought and sold", "clanholds": "land held in common by the clans", "council": "freehold under the council's charter",
}

var governorTitle = map[string]string{
	"kingdom": "Lord", "principality": "Lord", "theocracy": "Prior", "merchant league": "Guild-master", "clanholds": "Chief", "council": "Reeve",
}

func (r *Realm) hasPact(kind, a, b string, day int) bool {
	for _, p := range r.Pacts {
		if p.Kind == kind && (p.A == a && p.B == b || p.A == b && p.B == a) && (p.Until == 0 || p.Until > day) {
			return true
		}
	}
	return false
}

func (r *Realm) pactsOf(k string, day int) []*Pact {
	var l []*Pact
	for _, p := range r.Pacts {
		if (p.A == k || p.B == k) && (p.Until == 0 || p.Until > day) {
			l = append(l, p)
		}
	}
	return l
}

// allyStrength: what a kingdom's allies would bring.
func (r *Realm) allyStrength(k *Kingdom, day int) float64 {
	s := 0.0
	for _, p := range r.pactsOf(k.Name, day) {
		if p.Kind != "alliance" {
			continue
		}
		other := p.A
		if other == k.Name {
			other = p.B
		}
		if o := r.K(other); o != nil && !o.Fallen && r.InWar(o.Name) == nil {
			s += o.Strength * 0.5
		}
	}
	return s
}

// toll: what a border costs a trader (none under a trade agreement).
func (r *Realm) toll(from, to *Settlement, day int) float64 {
	if from == nil || to == nil || from.Kingdom == to.Kingdom || r.hasPact("trade", from.Kingdom, to.Kingdom, day) || from.Free || to.Free {
		return 1
	}
	return 0.95
}

func (w *World) envoyName(rng *e.Rand) string {
	h := &histGen{w: w, r: rng}
	return h.person()
}

// governorOf: whoever governs a town.
func (r *Realm) governorOf(s *Settlement) string {
	if s.Governor == "" {
		return ""
	}
	if s.Charter || s.Free {
		return "Mayor " + s.Governor
	}
	k := r.K(s.Kingdom)
	t := "Lord"
	if k != nil && governorTitle[k.Gov] != "" {
		t = governorTitle[k.Gov]
	}
	return t + " " + s.Governor
}

// politicsRealmDay: governors, charters, laws, pacts, unions, divisions,
// governments, and foundings. Its own dice.
func (w *World) politicsRealmDay(day int) {
	r := w.Realm
	rng := w.realmRand(day*13 + 7)
	h := &histGen{w: w, r: rng}
	// governors come and go
	for _, s := range r.Settlements {
		if s.Abandoned || s.Home || s.Kind == "hamlet" {
			continue
		}
		if s.Governor == "" || rng.Chance(0.0008) {
			old := s.Governor
			s.Governor = h.person()
			if old != "" && (s.Kind == "city" || s.Charter) {
				how := "was appointed to govern"
				if s.Charter || s.Free {
					how = "was elected mayor of"
				}
				w.realmNews(day, s, 0.15, HGeneral, fmt.Sprintf("%s %s %s.", s.Governor, how, s.Name))
			}
		}
		// a prosperous town buys its charter
		if !s.Charter && (s.Kind == "town" || s.Kind == "city") && s.Prosper > 62 && rng.Chance(0.0005) {
			s.Charter = true
			w.realmNews(day, s, 0.3, HFounding, fmt.Sprintf("%s bought a charter: its burgesses will elect their own mayor.", s.Name))
		}
	}
	for _, k := range r.Kingdoms {
		if k.Fallen {
			continue
		}
		// a chartered town in a failing kingdom may be let go
		if k.Stability < 20 && r.InWar(k.Name) == nil {
			for _, s := range r.Settlements {
				if s.Kingdom == k.Name && s.Charter && !s.Free && s.Name != k.Capital && !s.Abandoned && rng.Chance(0.002) {
					s.Free = true
					w.realmNews(day, s, 0.5, HFounding, fmt.Sprintf("%s, too weak to hold it, has let %s go: it is a free town now, governing itself.", k.Name, s.Name))
				}
			}
		}
		// laws
		if rng.Chance(0.002) {
			w.changeLaw(k, day, rng)
		}
		// governments change, rarely, with circumstances
		if rng.Chance(0.0012) {
			w.changeGov(k, day, rng)
		}
	}
	// standing agreements warm relations day by day
	for _, p := range r.Pacts {
		if p.Until != 0 && p.Until <= day {
			continue
		}
		a, b := r.K(p.A), r.K(p.B)
		if a == nil || b == nil || a.Fallen || b.Fallen {
			continue
		}
		warm := map[string]float64{"trade": 0.04, "alliance": 0.06, "road": 0.03, "treaty": 0.03}[p.Kind]
		a.Rel[b.Name] = math.Min(100, a.Rel[b.Name]+warm)
		b.Rel[a.Name] = math.Min(100, b.Rel[a.Name]+warm)
	}
	// diplomacy between neighbours at peace
	for i, a := range r.Kingdoms {
		for _, b := range r.Kingdoms[i+1:] {
			if a.Fallen || b.Fallen || r.AtWar(a.Name, b.Name) != nil {
				continue
			}
			rel := (a.Rel[b.Name] + b.Rel[a.Name]) / 2
			switch {
			case rel > 15 && !r.hasPact("trade", a.Name, b.Name, day) && rng.Chance(0.003) && r.neighbours(a, b):
				w.signPact("trade", a, b, day, 0, rng)
			case rel > 28 && !r.hasPact("alliance", a.Name, b.Name, day) && rng.Chance(0.002) && r.neighbours(a, b):
				w.signPact("alliance", a, b, day, 0, rng)
			case rel > 12 && !r.hasPact("road", a.Name, b.Name, day) && a.Wealth > 40 && b.Wealth > 40 && rng.Chance(0.0012) && r.neighbours(a, b):
				w.signPact("road", a, b, day, 0, rng)
			case rel > 45 && r.hasPact("alliance", a.Name, b.Name, day) && r.InWar(a.Name) == nil && r.InWar(b.Name) == nil && rng.Chance(0.0003) && r.neighbours(a, b):
				w.unite(a, b, day, rng)
			}
		}
	}
	// a sprawling, restless kingdom may divide itself in peace
	for _, k := range r.Kingdoms {
		if k.Fallen || r.InWar(k.Name) != nil || k.Stability > 35 {
			continue
		}
		n := 0
		for _, s := range r.Settlements {
			if s.Kingdom == k.Name && !s.Abandoned {
				n++
			}
		}
		if n >= 7 && len(r.Kingdoms) < 9 && rng.Chance(0.0006) {
			w.partition(k, day, rng)
		}
	}
	// foundings
	w.foundingsDay(day, rng)
	// the faiths' houses
	w.faithHousesDay(day)
	// the seas
	w.marineDay(day)
	w.farLifeDay(day)
}

func (w *World) signPact(kind string, a, b *Kingdom, day, until int, rng *e.Rand) *Pact {
	r := w.Realm
	p := &Pact{Kind: kind, A: a.Name, B: b.Name, Day: day, Until: until, Envoy: w.envoyName(rng)}
	r.Pacts = append(r.Pacts, p)
	a.Rel[b.Name] = math.Min(100, a.Rel[b.Name]+8)
	b.Rel[a.Name] = math.Min(100, b.Rel[a.Name]+8)
	var text string
	switch kind {
	case "trade":
		text = fmt.Sprintf("%s and %s signed a trade agreement, negotiated by the envoy %s: no more tolls at their border.", a.Name, b.Name, p.Envoy)
	case "alliance":
		text = fmt.Sprintf("%s and %s swore an alliance at %s, through the envoy %s.", a.Name, b.Name, a.Capital, p.Envoy)
	case "road":
		text = fmt.Sprintf("%s and %s agreed to build a bridge and a road between their capitals together, paid for by both crowns.", a.Name, b.Name)
		a.Wealth = math.Max(0, a.Wealth-1.5)
		b.Wealth = math.Max(0, b.Wealth-1.5)
		if ca, cb := r.S(a.Capital), r.S(b.Capital); ca != nil && cb != nil {
			rt := w.route(ca.Name, cb.Name)
			rt.Built = append(rt.Built, "a bridge built by both crowns")
		}
	case "treaty":
		text = fmt.Sprintf("By the treaty of %s, sealed by the envoy %s, %s and %s will keep the peace for %d years.", a.Capital, p.Envoy, a.Name, b.Name, (until-day)/DaysPerYear)
	}
	w.realmNews(day, r.S(a.Capital), 0.4, HGeneral, text)
	return p
}

var lawsBy = []struct {
	Text              string
	Wealth, Stability float64
	Rel               float64 // with every neighbour
	Charters          bool
}{
	{"lowered the salt tax", -1, 4, 0, false},
	{"raised a levy for the walls", 0, -3, 0, false},
	{"opened its roads to foreign merchants", 1, 0, 4, false},
	{"granted its towns the right to elect their own councils", -0.5, 3, 0, true},
	{"forbade private feuds and duels", 0, 3, 0, false},
	{"fixed the price of bread in hard years", -0.5, 4, 0, false},
	{"let its debtors out of prison to work off what they owe", 0.5, 2, 0, false},
	{"standardised its weights and measures", 1, 1, 1, false},
	{"doubled the tolls on its bridges", 1.5, -3, -4, false},
}

func (w *World) changeLaw(k *Kingdom, day int, rng *e.Rand) {
	r := w.Realm
	l := lawsBy[rng.Intn(len(lawsBy))]
	for _, x := range k.Laws {
		if x == l.Text {
			return
		}
	}
	k.Laws = append(k.Laws, l.Text)
	if len(k.Laws) > 8 {
		k.Laws = k.Laws[1:]
	}
	k.Wealth = e_clamp(k.Wealth+l.Wealth, 0, 100)
	k.Stability = e_clamp(k.Stability+l.Stability, 0, 100)
	for other := range k.Rel {
		k.Rel[other] = e_clamp(k.Rel[other]+l.Rel, -100, 100)
	}
	if l.Charters {
		for _, s := range r.Settlements {
			if s.Kingdom == k.Name && (s.Kind == "town" || s.Kind == "city") {
				s.Charter = true
			}
		}
	}
	w.realmNews(day, r.S(k.Capital), 0.3, HGeneral, fmt.Sprintf("%s %s.", k.Name, l.Text))
}

// changeGov: a government gives way to another, as circumstances push.
func (w *World) changeGov(k *Kingdom, day int, rng *e.Rand) {
	r := w.Realm
	h := &histGen{w: w, r: rng}
	old := k.Gov
	if k.GovSince != 0 && day-k.GovSince < 15*DaysPerYear {
		return // too soon after the last change
	}
	var to, text string
	switch {
	case (old == "kingdom" || old == "principality") && k.Stability < 35:
		to = "council"
		text = fmt.Sprintf("In %s, the great houses set up a council of the realm to govern beside %s.", k.Name, k.Ruler)
	case old == "merchant league" && k.Wealth < 40:
		to = "principality"
		k.Ruler = h.person()
		text = fmt.Sprintf("With its treasury empty, the league of %s gave power to %s, who rules now as prince.", k.Name, k.Ruler)
	case old == "theocracy" && k.Stability < 45:
		to = "kingdom"
		k.Ruler = h.person()
		text = fmt.Sprintf("The priesthood of %s split; the lords crowned %s, and the temple went back to its prayers.", k.Name, k.Ruler)
	case old == "clanholds" && k.Wealth > 52:
		to = "kingdom"
		text = fmt.Sprintf("The clan chiefs of %s raised %s on a shield and named them king.", k.Name, k.Ruler)
	case old == "council" && k.RulerAge >= 21 && k.Stability > 50:
		to = "kingdom"
		text = fmt.Sprintf("The council of %s handed the realm back to %s, its work done.", k.Name, k.Ruler)
	case old == "principality" && k.Wealth > 55 && k.Stability > 55:
		to = "merchant league"
		text = fmt.Sprintf("The merchant houses of %s bought out the prince's powers; the league's speaker, %s, governs now.", k.Name, k.Ruler)
	default:
		return
	}
	k.Gov = to
	k.GovSince = day
	k.KnownRuler = k.Ruler
	nw := w.realmNews(day, r.S(k.Capital), 0.6, HRuler, text)
	nw.RulerOf, nw.NewRuler = k.Name, k.Ruler
}

// unite: two crowns become one, by marriage and consent.
func (w *World) unite(a, b *Kingdom, day int, rng *e.Rand) {
	r := w.Realm
	big, small := a, b
	if b.Wealth+b.Strength > a.Wealth+a.Strength {
		big, small = b, a
	}
	if h := r.Home(); h != nil && h.Kingdom == small.Name {
		big, small = small, big // (the valley's own crown is the one that stays)
	}
	for _, wr := range r.Wars {
		if wr.End == 0 && (wr.A == small.Name || wr.B == small.Name || wr.A == big.Name || wr.B == big.Name) {
			return // (never mid-war)
		}
	}
	for _, s := range r.Settlements {
		if s.Kingdom == small.Name {
			s.Kingdom = big.Name
		}
	}
	small.Fallen = true
	small.United = big.Name
	big.Strength = math.Min(100, big.Strength+small.Strength*0.6)
	big.Wealth = (big.Wealth + small.Wealth) / 2
	r.computeOwners()
	nw := w.realmNews(day, r.S(big.Capital), 0.9, HRuler, fmt.Sprintf("By the marriage of their houses, %s and %s are united under %s; %s's towns fly %s's banner now, by their own consent.", big.Name, small.Name, big.Ruler, small.Name, big.Name))
	nw.RulerOf, nw.NewRuler = big.Name, big.Ruler
}

// partition: a kingdom divides itself peacefully.
func (w *World) partition(k *Kingdom, day int, rng *e.Rand) {
	r := w.Realm
	h := &histGen{w: w, r: rng}
	cap := r.S(k.Capital)
	if cap == nil {
		return
	}
	var far []*Settlement
	for _, s := range r.Settlements {
		if s.Kingdom == k.Name && !s.Abandoned && s != cap && !s.Home {
			far = append(far, s)
		}
	}
	sort.Slice(far, func(i, j int) bool {
		di := math.Hypot(float64(far[i].X-cap.X), float64(far[i].Y-cap.Y))
		dj := math.Hypot(float64(far[j].X-cap.X), float64(far[j].Y-cap.Y))
		return di > dj || di == dj && far[i].Name < far[j].Name
	})
	far = far[:len(far)/2]
	if len(far) < 2 {
		return
	}
	newCap := far[0]
	for _, s := range far {
		if s.Pop > newCap.Pop {
			newCap = s
		}
	}
	nk := &Kingdom{Name: h.name(2), Gov: "principality", Ruler: k.Heir, RulerAge: rng.FRange(20, 40), Capital: newCap.Name,
		Strength: k.Strength * 0.4, Wealth: k.Wealth, Stability: 55, Rel: map[string]float64{k.Name: 40}, CX: newCap.X, CY: newCap.Y, GovSince: day}
	nk.Color = kingdomColors[len(r.Kingdoms)%len(kingdomColors)]
	nk.KnownRuler = nk.Ruler
	nk.Heir = h.name(1) + " " + h.pick("the Younger", "of "+nk.Capital, "the Quiet")
	for _, o := range r.Kingdoms {
		if o != k {
			nk.Rel[o.Name] = k.Rel[o.Name]
			o.Rel[nk.Name] = o.Rel[k.Name]
		}
	}
	k.Rel[nk.Name] = 40
	k.Strength *= 0.65
	if ec := r.Econ; ec != nil && ec.Rate != nil {
		ec.Rate[nk.Name] = math.Max(0.5, ec.Rate[k.Name])
		ec.Coin[nk.Name] = coinNames[int(hash01("coin:"+nk.Name)*float64(len(coinNames)))%len(coinNames)]
	}
	k.Heir = h.name(1) + " " + h.pick("the Younger", "of "+k.Capital, "the Second")
	r.Kingdoms = append(r.Kingdoms, nk)
	for _, s := range far {
		s.Kingdom = nk.Name
	}
	k.Stability = math.Min(100, k.Stability+15)
	r.computeOwners()
	w.signPact("treaty", k, nk, day, day+10*DaysPerYear, rng)
	nw := w.realmNews(day, newCap, 0.85, HRuler, fmt.Sprintf("%s has divided itself in peace between its heirs: its far towns are the principality of %s now, under %s, with %s as its seat.", k.Name, nk.Name, nk.Ruler, newCap.Name))
	nw.RulerOf, nw.NewRuler = nk.Name, nk.Ruler
}

// ---------------------------------------------------------------------------
// Foundings: a new place, stage by stage.

type Founding struct {
	Name     string
	Kingdom  string
	From     string // the town the settlers set out from
	X, Y     int
	Founder  string
	Player   bool    `json:",omitempty"`
	Stage    int     // index into foundingStages
	Progress float64 // towards the next stage
	Settlers int
	Funds    float64
	Began    int
	Ended    int    `json:",omitempty"`
	Fate     string `json:",omitempty"` // founded, failed
	Rules    string `json:",omitempty"`
}

var foundingStages = []string{"looking for land", "gathering tools and timber", "building shelters", "digging a well and breaking ground", "organising the work", "agreeing its rules", "drawing in families", "laying a road"}

var foundingRules = []string{"every family gives a day a week to the common work", "the well and the mill belong to all", "disputes go to three elders chosen each spring",
	"newcomers get a strip of field for their labour", "no one fences the common grazing"}

func (f *Founding) stageName() string {
	if f.Stage < len(foundingStages) {
		return foundingStages[f.Stage]
	}
	return "founded"
}

// foundingsDay: work goes on at each founding; some fail.
func (w *World) foundingsDay(day int, rng *e.Rand) {
	r := w.Realm
	for _, f := range r.Foundings {
		if f.Fate != "" {
			continue
		}
		from := r.S(f.From)
		k := r.K(f.Kingdom)
		// hard times can end it
		if k != nil && r.InWar(k.Name) != nil && f.Stage < 3 && rng.Chance(0.01) || f.Settlers < 2 && day-f.Began > 2*DaysPerYear {
			w.failFounding(f, day, "the settlers gave it up")
			continue
		}
		rate := 0.03 + 0.004*float64(f.Settlers)
		if w.realmSeasonOf(day) == 3 {
			rate *= 0.3 // little gets done in winter
		}
		if f.Player {
			rate *= 0.5 // the settlers alone; the founder's presence doubles it (see WorkAtFounding)
		}
		switch f.Stage {
		case 1: // the means
			need := 30.0
			if f.Funds < need {
				if !f.Player && k != nil && k.Wealth > 30 {
					k.Wealth -= 0.5
					f.Funds = need
				} else {
					rate = 0
				}
			}
		case 2: // shelters want hands
			if f.Settlers < 6 {
				rate *= 0.3
			}
		case 6: // families come from the parent town
			if from != nil && from.Pop > 60 && rng.Chance(0.15) {
				from.Pop -= familySize
				f.Settlers += 1
				w.folkMove(from.Name, f.Name, familySize) // to the founding's camp (world_folk.go)
			}
		}
		f.Progress += rate
		if f.Progress >= 1 {
			f.Progress = 0
			f.Stage++
			if f.Stage == 5 && f.Rules == "" {
				f.Rules = foundingRules[rng.Intn(len(foundingRules))]
			}
			if f.Stage >= len(foundingStages) {
				w.completeFounding(f, day)
			}
		}
	}
	// the crowns send out settlers (in stages now, not all at once)
	for _, k := range r.Kingdoms {
		if k.Fallen || k.Wealth <= 55 || !rng.Chance(0.003) {
			continue
		}
		busy := 0
		for _, f := range r.Foundings {
			if f.Kingdom == k.Name && f.Fate == "" {
				busy++
			}
		}
		if busy > 0 {
			continue
		}
		w.sendSettlers(k, day, rng)
	}
}

// sendSettlers: a crown sends families out of its capital to found a new
// place on good land of its own (nil if there's none, or none to spare).
func (w *World) sendSettlers(k *Kingdom, day int, rng *e.Rand) *Founding {
	r := w.Realm
	for t := 0; t < 40; t++ {
		x, y := k.CX+rng.Intn(23)-11, k.CY+rng.Intn(23)-11
		if !w.goodLand(x, y) || r.OwnerAt(x, y) != k {
			continue
		}
		h := &histGen{w: w, r: rng}
		f := &Founding{Name: h.name(2), Kingdom: k.Name, From: k.Capital, X: x, Y: y, Founder: h.person(), Began: day, Settlers: 4 + rng.Intn(5)}
		// the families really leave the capital
		if from := r.S(k.Capital); from != nil {
			f.Settlers = min(f.Settlers, max(0, (from.Pop-60)/familySize))
			from.Pop -= f.Settlers * familySize
			w.folkMove(from.Name, f.Name, f.Settlers*familySize)
		}
		if f.Settlers < 2 {
			return nil // no one to spare
		}
		r.Foundings = append(r.Foundings, f)
		w.realmNews(day, r.S(k.Capital), 0.2, HFounding, fmt.Sprintf("%s led settlers out of %s to found a new place; they're %s.", f.Founder, k.Capital, f.stageName()))
		return f
	}
	return nil
}

// familySize: the people in a settling family.
const familySize = 4

// goodLand: somewhere a place could be founded.
func (w *World) goodLand(x, y int) bool {
	r := w.Realm
	if !r.land(x, y) {
		return false
	}
	switch r.at(x, y) {
	case RBAshland, RBHollow, RBSnow, RBMountain:
		return false
	}
	for _, s := range r.Settlements {
		if abs(s.X-x)+abs(s.Y-y) < 4 {
			return false
		}
	}
	for _, f := range r.Foundings {
		if f.Fate == "" && abs(f.X-x)+abs(f.Y-y) < 4 {
			return false
		}
	}
	return true
}

func (w *World) completeFounding(f *Founding, day int) {
	r := w.Realm
	f.Fate, f.Ended = "founded", day
	// its people: the families who came, and the children born to them in
	// the years of building
	years := max(0, day-f.Began) / DaysPerYear
	w.folkSettled(f.Name) // the camp's families under roofs now (world_folk.go)
	s := &Settlement{Name: f.Name, Kingdom: f.Kingdom, Kind: "hamlet", Pop: f.Settlers*familySize + min(f.Settlers*2, years*f.Settlers/2), Prosper: 45, X: f.X, Y: f.Y, Biome: int(r.at(f.X, f.Y)),
		Founder: f.Founder, FoundedDay: day, Known: f.Player}
	if f.Player {
		s.PlayerFounded = true
		if w.Player != nil {
			s.Elder, s.DuesFrom = w.Player.Name, day // its first elder (govern.go)
		}
	}
	r.Settlements = append(r.Settlements, s)
	rt := w.route(f.Name, f.From)
	rt.Built = append(rt.Built, "the founders' road")
	r.computeOwners()
	text := fmt.Sprintf("%s is founded: %s and %d families from %s built it, stage by stage, and agreed that %s.", f.Name, f.Founder, f.Settlers, f.From, f.Rules)
	w.realmNews(day, s, 0.35, HFounding, text)
	if f.Player && w.Player != nil {
		w.Toast(fmt.Sprintf("%s is founded! Its families have chosen you as its first elder.", f.Name), 0xffe080)
		w.AddFame(5)
		w.ChronicleKind(HPlayer, 3, fmt.Sprintf("%s founded %s.", w.Player.Name, f.Name), w.Player.ID)
	}
}

func (w *World) failFounding(f *Founding, day int, why string) {
	f.Fate, f.Ended = "failed", day
	if from := w.Realm.S(f.From); from != nil && !from.Abandoned {
		from.Pop += f.Settlers * familySize // the families go home
		w.folkMove(f.Name, from.Name, 1<<30)
	}
	w.realmNews(day, w.Realm.S(f.From), 0.2, HDisaster, fmt.Sprintf("The founding of %s came to nothing: %s.", f.Name, why))
	if f.Player && w.Player != nil {
		w.Toast(fmt.Sprintf("Your founding at %s has failed: %s.", f.Name, why), 0xffa070)
	}
}

// ---------------------------------------------------------------------------
// The player's own founding, and the player as envoy.

// playerFounding: the one in hand.
func (w *World) playerFounding() *Founding {
	for _, f := range w.Realm.Foundings {
		if f.Player && f.Fate == "" {
			return f
		}
	}
	return nil
}

// landTerms: how a newcomer gets land to found on, here.
func (w *World) landTerms(s *Settlement) (cost int, why string) {
	k := w.Realm.K(s.Kingdom)
	gov := "kingdom"
	if k != nil {
		gov = k.Gov
	}
	p := w.Player
	switch gov {
	case "merchant league":
		return 120, "" // freehold, bought
	case "theocracy":
		return 50, "" // the temple leases
	case "clanholds":
		if p.P.Visited[s.Name] < 3 {
			return 0, "The clans hold their land in common. They'd give the use of some to someone they know; you're a stranger here yet."
		}
		return 10, "" // a gift, and a feast
	}
	fame := 0.0
	if p.P.Fame != nil && k != nil {
		fame = p.P.Fame[k.Name] + p.P.Fame["Hearthmoor"]
	}
	if fame < 3 {
		return 0, "The crown's land is granted to those it has heard of. Make a name for yourself first."
	}
	return 80, "" // a grant, and the clerk's fees
}

// BeginFounding: from a town abroad, set out to found a place nearby.
func (w *World) BeginFounding(s *Settlement) string {
	r := w.Realm
	p := w.Player
	if w.playerFounding() != nil {
		return "You've a founding in hand already."
	}
	if w.isMinor(p) {
		return "You're too young to lead settlers."
	}
	cost, why := w.landTerms(s)
	if why != "" {
		return why
	}
	if p.Coins < cost {
		return fmt.Sprintf("The land will cost you %d coins (%s).", cost, landCustom[r.K(s.Kingdom).Gov])
	}
	for rad := 3; rad <= 6; rad++ {
		for _, d := range [][2]int{{rad, 0}, {-rad, 0}, {0, rad}, {0, -rad}, {rad, rad}, {-rad, -rad}, {rad, -rad}, {-rad, rad}} {
			x, y := s.X+d[0], s.Y+d[1]
			if !w.goodLand(x, y) {
				continue
			}
			p.Coins -= cost
			h := &histGen{w: w, r: e.NewRand(w.Seed ^ uint64(w.dayIndex()*31+x*7+y))}
			f := &Founding{Name: h.name(2), Kingdom: s.Kingdom, From: s.Name, X: x, Y: y, Founder: p.Name, Player: true, Stage: 1, Began: w.dayIndex()}
			r.Foundings = append(r.Foundings, f)
			w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s took up land near %s to found a new place, %s.", p.Name, s.Name, f.Name), p.ID)
			return fmt.Sprintf("You take up land a day's walk from %s (%s, %d coins) and name it %s. Now: tools and timber, then settlers. See to it from %s's market.", s.Name, landCustom[r.K(s.Kingdom).Gov], cost, f.Name, s.Name)
		}
	}
	return "There's no good land left near " + s.Name + "."
}

// FundFounding: put money into tools and timber.
func (w *World) FundFounding(f *Founding, amt int) string {
	p := w.Player
	if p.Coins < amt {
		return "You haven't that much."
	}
	p.Coins -= amt
	f.Funds += float64(amt)
	return fmt.Sprintf("%d coins for tools and timber (%d put in).", amt, int(f.Funds))
}

// RecruitSettlers: families from the town, for a start in life.
func (w *World) RecruitSettlers(f *Founding) string {
	p := w.Player
	s := w.Realm.S(f.From)
	if p.Coins < 10 {
		return "A family wants 10 coins to see them through to the first harvest."
	}
	if s == nil || s.Pop < 40 {
		return "There's nobody here who wants to go."
	}
	p.Coins -= 10
	s.Pop -= familySize
	f.Settlers++
	return fmt.Sprintf("A family from %s agrees to come (%d families now).", f.From, f.Settlers)
}

// WorkAtFounding: a week on site with the settlers, organising the work.
func (w *World) WorkAtFounding(g *Game, f *Founding) string {
	before := f.stageName()
	for i := 0; i < 7; i++ {
		f.Progress += 0.06 + 0.006*float64(f.Settlers)
	}
	for f.Progress >= 1 && f.Fate == "" {
		f.Progress--
		f.Stage++
		if f.Stage == 5 && f.Rules == "" {
			f.Rules = foundingRules[int(hash01(f.Name)*float64(len(foundingRules)))%len(foundingRules)]
		}
		if f.Stage >= len(foundingStages) {
			w.completeFounding(f, w.Day())
		}
	}
	if f.Stage == 1 && f.Funds < 30 {
		f.Stage, f.Progress = 1, math.Min(f.Progress, 0.9) // nothing to build with
	}
	g.PassTimeAway(w.Clock + 7*1440)
	w.Player.P.GrowSkill("leadership", 2)
	if f.Fate == "founded" {
		return fmt.Sprintf("A week on the land with the settlers... and %s is founded.", f.Name)
	}
	return fmt.Sprintf("A week on the land with the settlers. They were %s; they're %s now.", before, f.stageName())
}

// EnvoyTask: carrying a crown's letter to another court.
type EnvoyTask struct {
	From, To   string // kingdoms
	Court      string // the capital to deliver to
	Due        int
	Pay        int
	Done, Late bool
}

// OfferAsEnvoy: at a capital, offer to carry a letter to a friendly court.
func (w *World) OfferAsEnvoy(s *Settlement) string {
	r := w.Realm
	p := w.Player
	k := r.K(s.Kingdom)
	if k == nil || k.Capital != s.Name {
		return "Envoys are sent from the capital."
	}
	if p.P.Envoy != nil && !p.P.Envoy.Done {
		return "You've a letter to deliver already."
	}
	fame := 0.0
	if p.P.Fame != nil {
		fame = p.P.Fame[k.Name] + p.P.Fame["Hearthmoor"]
	}
	if fame < 2 {
		return "The chancellor doesn't know your name. Make one first."
	}
	var best *Kingdom
	for _, o := range r.Kingdoms {
		if o != k && !o.Fallen && r.AtWar(k.Name, o.Name) == nil && (best == nil || k.Rel[o.Name] > k.Rel[best.Name]) {
			best = o
		}
	}
	if best == nil {
		return "There's no court to write to."
	}
	p.P.Envoy = &EnvoyTask{From: k.Name, To: best.Name, Court: best.Capital, Due: w.Day() + 20, Pay: 30}
	return fmt.Sprintf("The chancellor of %s seals a letter for the court of %s at %s. Deliver it within twenty days; you'll be paid 30 coins there.", k.Name, best.Name, best.Capital)
}

// DeliverLetter: at the court it was meant for.
func (w *World) DeliverLetter() string {
	r := w.Realm
	p := w.Player
	t := p.P.Envoy
	if t == nil || t.Done || p.P.Away != t.Court {
		return ""
	}
	t.Done = true
	a, b := r.K(t.From), r.K(t.To)
	if w.Day() > t.Due {
		t.Late = true
		return "The letter's late: the court reads it coldly, and pays you nothing."
	}
	p.Coins += t.Pay
	warm, how := w.envoyTongue(t.To) // in their own tongue, or through a clerk (languages_more.go)
	if a != nil && b != nil {
		a.Rel[b.Name] = math.Min(100, a.Rel[b.Name]+8*warm)
		b.Rel[a.Name] = math.Min(100, b.Rel[a.Name]+8*warm)
	}
	w.AddFame(2)
	w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s carried a letter from the court of %s to %s, as envoy.", p.Name, t.From, t.To), p.ID)
	answer := "warm"
	if warm < 1 {
		answer = "civil"
	}
	return fmt.Sprintf("You deliver the letter of %s to the court of %s. The answer is %s, and you're paid %d coins.%s", t.From, t.To, answer, t.Pay, how)
}

// politicsLine: for the realm map.
func (r *Realm) politicsLine(s *Settlement, k *Kingdom) string {
	var l []string
	if g := r.governorOf(s); g != "" {
		l = append(l, g)
	}
	if s.Free {
		l = append(l, "a free town")
	} else if s.Charter {
		l = append(l, "chartered")
	}
	if s.Founder != "" {
		l = append(l, "founded by "+s.Founder)
	}
	if k != nil && s.Name == k.Capital {
		l = append(l, govNames[k.Gov]+"; "+landCustom[k.Gov])
	}
	return strings.Join(l, "; ")
}
