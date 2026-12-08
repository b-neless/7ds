package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Journeys. The realm's other towns can be reached by paid passage: Corin
// Vale's caravan from Thistledown to Kingsbridge, and from there coaches and
// wagons along the roads, ships between the coastal towns and ferries over
// the lakes. Ask the operator where they go, when they leave, what it
// costs, how many seats are left and how long it takes, and book a seat:
// it's held for you, and the others on that departure are real people
// travelling for their own reasons.
//
// The journey takes the days it takes, and the world goes on meanwhile.
// Each day on the road you can talk with your fellow travellers, eat, read,
// watch the country go by, play at dice, fish where the road runs beside
// water, and sleep at whatever the road has: an inn, a campsite, a well and
// a lean-to. Roads that carry a lot of traffic grow these things over time.
// Weather, a broken wheel or a closed road can hold you up; most journeys
// arrive.
//
// In a town you can buy and sell at its market (at its prices, in its
// coin), take a bed and a meal at the inn, read its notices, find the
// people you've met who live there, and book passage on, or home.

// Passage: a regular passage between two places.
type Passage struct {
	ID             int
	Kind, Operator string
	From, To       string
	Every          int     // days between departures
	Phase          int     // which days
	Hour           float64 // when it leaves
	Seats, Price   int
	Days           int
}

// Booking: a seat held.
type Booking struct {
	Passage, Day int
	Paid         int
	Guardian     int  `json:",omitempty"` // the parent who's taking a child along (and paid)
	Family       bool `json:",omitempty"` // a family trip: the parent walks the child down to it (threads_search.go)
}

// Journey: on the road.
type Journey struct {
	Passage    int
	From, To   string
	Day        int // days travelled
	Days       int // days it should take
	Delay      int
	Passengers []int
	Stops      []string // the road's places, in order
	Log        []string
	Talked     map[int]bool `json:",omitempty"`
}

// Route: a road between two places, and what's grown up along it.
type Route struct {
	A, B    string
	Traffic float64
	Built   []string
}

var serviceKinds = map[string]string{"caravan": "caravan", "coach": "coach", "wagon": "carrier's wagon", "ship": "passenger ship", "ferry": "ferry", "sending": "mage's sending"}

// services: the realm's passages, laid out once from its roads and coasts.
func (w *World) services() []*Passage {
	r := w.Realm
	if r == nil {
		return nil
	}
	if len(r.Passages) > 0 {
		w.addFerries() // an older save's passages had none
		w.addSendings()
		w.addFoundersCarriers()
		return r.Passages
	}
	id := 0
	add := func(kind, op string, a, b *Settlement, every, phase int, hour float64, seats, price, days int) {
		id++
		r.Passages = append(r.Passages, &Passage{ID: id, Kind: kind, Operator: op, From: a.Name, To: b.Name, Every: every, Phase: phase, Hour: hour, Seats: seats, Price: price, Days: days})
	}
	home := r.Home()
	kb := r.S("Kingsbridge")
	if home != nil && kb != nil {
		// Corin's own round: in Thistledown every third day, away that night
		ph := ((w.DayOffset-1)%3 + 3) % 3
		add("caravan", "Corin Vale", home, kb, 3, ph, 21.5, 3, 8, 1)
		add("caravan", "Corin Vale", kb, home, 3, (ph+2)%3, 6, 3, 8, 1)
	}
	var towns []*Settlement
	for _, s := range r.Settlements {
		if !s.Home && !s.Abandoned && (s.Kind == "town" || s.Kind == "city") {
			towns = append(towns, s)
		}
	}
	for _, a := range towns {
		// coaches and wagons to the nearest few
		type nd struct {
			s *Settlement
			d float64
		}
		var near []nd
		for _, b := range towns {
			if b != a {
				near = append(near, nd{b, math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))})
			}
		}
		sort.Slice(near, func(i, j int) bool {
			return near[i].d < near[j].d || near[i].d == near[j].d && near[i].s.Name < near[j].s.Name
		})
		for i := 0; i < len(near) && i < 3; i++ {
			b := near[i].s
			days := r.roadDays(a, b)
			kind := "wagon"
			if a.Kind == "city" && b.Kind == "city" {
				kind = "coach"
			}
			sea := a.Biome == int(RBCoast) && b.Biome == int(RBCoast)
			if sea {
				kind = "ship"
				days = max(1, days*2/3)
			}
			op := givenNames[int(hash01("op:"+a.Name+b.Name)*float64(len(givenNames)))%len(givenNames)] + " " + surnames[int(hash01("ops:"+a.Name+b.Name)*float64(len(surnames)))%len(surnames)]
			price := 4 + days*5
			if kind == "coach" {
				price += days * 3
			}
			add(kind, op, a, b, 2+int(hash01("ev:"+a.Name+b.Name)*3), int(hash01("ph:"+a.Name+b.Name)*3), 7, 4+int(hash01("se:"+a.Name+b.Name)*6), price, days)
		}
	}
	w.addFerries()
	w.addSendings()
	w.addFoundersCarriers()
	return r.Passages
}

func (w *World) service(id int) *Passage {
	for _, s := range w.services() {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// nextDeparture: the day (index) a service next leaves on, not before now.
func (w *World) nextDeparture(s *Passage) int {
	d := w.dayIndex()
	if w.Hour() >= s.Hour {
		d++
	}
	for (d-s.Phase)%s.Every != 0 {
		d++
	}
	return d
}

// othersAboard: how many seats other travellers have taken on a departure.
func (w *World) othersAboard(s *Passage, day int) int {
	return int(hash01(fmt.Sprintf("aboard:%d:%d", s.ID, day)) * float64(s.Seats))
}

func (w *World) seatsLeft(s *Passage, day int) int {
	n := s.Seats - w.othersAboard(s, day)
	if b := w.Player.P.Booking; b != nil && b.Passage == s.ID && b.Day == day {
		n--
	}
	return max(0, n)
}

// servicesFrom: what leaves from a place.
func (w *World) servicesFrom(place string) []*Passage {
	var out []*Passage
	for _, s := range w.services() {
		if s.From == place {
			out = append(out, s)
		}
	}
	return out
}

// BookPassage: a seat on the next departure, paid for and held.
func (w *World) BookPassage(s *Passage) string {
	p := w.Player
	pd := p.P
	if pd.Booking != nil {
		return "You've a seat booked already."
	}
	day := w.nextDeparture(s)
	if w.seatsLeft(s, day) <= 0 {
		return "Full on the next one, I'm afraid. Try the one after."
	}
	guardian := (*Actor)(nil)
	if w.isMinor(p) && pd.Age < 14 {
		if pd.Escort != 0 {
			guardian = w.actorByID(pd.Escort) // already with you, away from home
		} else {
			g, why := w.willingGuardian(p, 2*s.Price)
			if g == nil {
				return why
			}
			guardian = g
		}
	}
	for _, end := range []*Settlement{w.Realm.S(s.From), w.Realm.S(s.To)} {
		if roadsShut(end, w.Day()+day-w.dayIndex()) {
			return fmt.Sprintf("Nothing's going that way: the road at %s is shut (%s). Ask again in a few days.", end.Name, end.RoadsWhy)
		}
	}
	price := s.Price
	if guardian != nil {
		// two seats, and the parent pays for both
		if w.seatsLeft(s, day) < 2 {
			return "There's only the one seat left, and you can't go alone."
		}
		if guardian.Coins < 2*price {
			return fmt.Sprintf("%s says it's too dear just now: %d for the two seats.", firstName(guardian.Name), 2*price)
		}
		guardian.Coins -= 2 * price
		if op := w.ByName[s.Operator]; op != nil {
			op.Coins += 2 * price
		}
		pd.Booking = &Booking{Passage: s.ID, Day: day, Paid: 2 * price, Guardian: guardian.ID}
		return fmt.Sprintf("%s will take you: two seats on the %s to %s, leaving %s at %s.", firstName(guardian.Name), serviceKinds[s.Kind], s.To, w.whenDay(day), clockWord(s.Hour))
	}
	if p.Coins < price {
		return fmt.Sprintf("It's %d for the seat. Come back when you have it.", price)
	}
	p.Coins -= price
	if op := w.ByName[s.Operator]; op != nil {
		op.Coins += price
	}
	pd.Booking = &Booking{Passage: s.ID, Day: day, Paid: price}
	if s.Kind == "sending" {
		return fmt.Sprintf("Magister %s will send you to %s %s at %s. Come rested: it takes it out of you.", surname(s.Operator), s.To, w.whenDay(day), clockWord(s.Hour))
	}
	if s.Kind == "ferry" {
		return fmt.Sprintf("Your seat's held: the ferry over to %s, leaving the landing %s at %s. The crossing takes an hour or two.", s.To, w.whenDay(day), clockWord(s.Hour))
	}
	return fmt.Sprintf("Your seat's held: the %s to %s, leaving %s at %s. About %d day%s on the road.", serviceKinds[s.Kind], s.To, w.whenDay(day), clockWord(s.Hour), s.Days, map[bool]string{true: "s", false: ""}[s.Days > 1])
}

func (w *World) whenDay(day int) string {
	switch day - w.dayIndex() {
	case 0:
		return "today"
	case 1:
		return "tomorrow"
	}
	return fmt.Sprintf("%s the %d%s", WeekDays[(w.WeekDay()+day-w.dayIndex())%7], day%DaysPerSeason+1, ordinal(day%DaysPerSeason+1))
}

// serviceLines: what the operator tells you.
func (w *World) serviceLines(s *Passage) string {
	day := w.nextDeparture(s)
	return fmt.Sprintf("%s to %s: leaves %s at %s; %d coins; %d of %d seats left; about %d day%s.", capFirst(serviceKinds[s.Kind]), s.To, w.whenDay(day), clockWord(s.Hour), s.Price, w.seatsLeft(s, day), s.Seats, s.Days, map[bool]string{true: "s", false: ""}[s.Days > 1])
}

// departureTick: each minute, a booked seat leaves (with you, if you're
// there).
func (g *Game) departureTick() {
	w := g.W
	p := w.Player
	pd := p.P
	if pd.Walking != "" && !w.walkingTown() && pd.Journey == nil && pd.Away == pd.Walking {
		w.Toast(w.WalkTown(), 0xe0d0b0) // back in the streets (after a load)
	} else if pd.Walking == "road" && !w.walkingTown() && pd.Journey != nil {
		w.Toast(w.WalkRoadside(), 0xe0d0b0) // back at the stop (after a load)
	}
	w.townTick()
	if (pd.Away != "" || pd.Journey != nil) && g.UI.top() == nil && !w.walkingTown() {
		g.UI.open(&JourneyMenu{}) // (after a load, say)
	}
	b := pd.Booking
	if b == nil || pd.Journey != nil {
		return
	}
	s := w.service(b.Passage)
	if s == nil {
		pd.Booking = nil
		return
	}
	if w.dayIndex() < b.Day || w.dayIndex() == b.Day && w.Hour() < s.Hour {
		return
	}
	pd.Booking = nil
	if pd.Away == "" && s.From != w.Realm.Home().Name || pd.Away != "" && pd.Away != s.From {
		return
	}
	var guardian *Actor
	if b.Guardian != 0 && pd.Escort == 0 {
		guardian = w.actorByID(b.Guardian)
		if guardian == nil || guardian.NPC == nil || guardian.NPC.Dead || guardian.Removed || guardian.NPC.Sick.bedridden() {
			if guardian != nil {
				guardian.Coins += b.Paid
			}
			w.Toast("Your parent can't come after all, and you can't go alone. The fares are returned.", 0xffc080)
			return
		}
	}
	refund := func() {
		if guardian != nil {
			guardian.Coins += b.Paid
		} else {
			p.Coins += b.Paid
		}
	}
	for _, end := range []*Settlement{w.Realm.S(s.From), w.Realm.S(s.To)} {
		if roadsShut(end, w.Day()) {
			refund()
			w.Toast(fmt.Sprintf("The %s isn't running: the road at %s is shut (%s). Your fare is returned.", serviceKinds[s.Kind], end.Name, end.RoadsWhy), 0xffc080)
			return
		}
	}
	if pd.Away == "" && b.Family && guardian != nil {
		// the parent walks the child down to the road
		ex, ey := tileCenter(OverW-6, 45)
		w.Teleport(p, w.Over, ex, ey)
		w.Toast(fmt.Sprintf("%s takes your hand and walks you down to the east road.", firstName(guardian.Name)), 0xf0e0c0)
	}
	if pd.Away == "" {
		// at home: you have to be at the east road, or near Corin
		ex, ey := tileCenter(OverW-6, 45)
		near := p.Map == w.Over && dist(p.X, p.Y, ex, ey) < 12*TS
		if c := w.Caravan; c != nil && !c.Removed && c.Map == p.Map && dist(c.X, c.Y, p.X, p.Y) < 6*TS {
			near = true
		}
		if !near {
			w.Toast("The caravan's gone without you. The fare's not refunded.", 0xffc080)
			return
		}
	}
	w.beginJourney(s)
	if guardian != nil {
		// they come along: out of the valley with you until you're home
		guardian.NPC.Escorting = true
		guardian.NPC.Act, guardian.Path = nil, nil
		guardian.Removed = true
		pd.Escort = guardian.ID
		pd.Journey.Passengers = append([]int{guardian.ID}, pd.Journey.Passengers...)
		pd.Journey.Log = append(pd.Journey.Log, firstName(guardian.Name)+" is with you.")
	}
	if !g.UI.TopIs("journey") {
		g.UI.open(&JourneyMenu{})
	}
}

// beginJourney: off you go.
func (w *World) beginJourney(s *Passage) {
	p := w.Player
	pd := p.P
	j := &Journey{Passage: s.ID, From: s.From, To: s.To, Days: s.Days, Talked: map[int]bool{}}
	// the others aboard: real people, going about their own business
	for i := 0; i < w.othersAboard(s, w.dayIndex()) && i < 3; i++ {
		if a := w.travellerFor(s, i); a != nil {
			j.Passengers = append(j.Passengers, a.ID)
		}
	}
	rt := w.route(s.From, s.To)
	rt.Traffic += 1
	j.Stops = append([]string(nil), rt.Built...)
	w.joinPlanned(j) // whoever planned the road with you
	pd.Journey = j
	pd.Away = "the road to " + s.To
	w.parkPlayer()
	j.Log = append(j.Log, fmt.Sprintf("You set out from %s by %s.", s.From, serviceKinds[s.Kind]))
}

// parkPlayer: out of the valley; nobody here can see or touch you.
func (w *World) parkPlayer() {
	p := w.Player
	if p.P.Walking != "" {
		w.leaveStreets() // out of the streets first
	}
	if p.Riding != nil {
		w.Dismount(p)
	}
	x, y := tileCenter(OverW-1, 45)
	w.Teleport(p, w.Over, x, y)
	p.Invisible = 1e9
}

// homeAgain: back in Thistledown, by the east road.
func (w *World) homeAgain() {
	p := w.Player
	p.P.Away = ""
	p.Invisible = 0
	x, y := tileCenter(OverW-6, 45)
	w.Teleport(p, w.Over, x, y)
	if g := w.actorByID(p.P.Escort); g != nil && g.NPC != nil {
		// home together
		g.NPC.Escorting = false
		g.Removed = false
		w.Teleport(g, w.Over, x+TS, y)
	}
	p.P.Escort = 0
}

// willingGuardian: a parent who'd take a young child on a journey, and
// pay for both; or why not.
func (w *World) willingGuardian(p *Actor, cost int) (*Actor, string) {
	var best *Actor
	for _, id := range p.P.Parents {
		a := w.actorByID(id)
		if a == nil || a.NPC == nil || a.NPC.Dead || a.Removed || a.NPC.Jailed || a.NPC.Sick.bedridden() {
			continue
		}
		if best == nil || a.Coins > best.Coins {
			best = a
		}
	}
	if best == nil {
		return nil, "Not without your mum or dad, young one."
	}
	if best.Coins < cost {
		return nil, fmt.Sprintf("%s says it's too dear just now: %d for the two seats.", firstName(best.Name), cost)
	}
	return best, ""
}

// travellerFor: someone on this departure. Known travellers from these
// towns come back; new ones are made once and live on.
func (w *World) travellerFor(s *Passage, i int) *Actor {
	for _, id := range w.Travellers {
		a := w.actorByID(id)
		if a == nil || a.NPC == nil || a.NPC.Dead {
			continue
		}
		if (a.NPC.Away == s.From || a.NPC.Away == s.To) && hash01(fmt.Sprintf("tr:%d:%d:%d", a.ID, w.dayIndex(), i)) < 0.35 {
			return a
		}
	}
	if len(w.Travellers) > 40 {
		return nil
	}
	r := e.NewRand(w.Seed ^ uint64(w.dayIndex()*131+s.ID*17+i))
	home := s.To
	if r.Chance(0.5) {
		home = s.From
	}
	if home == "Thistledown" {
		home = s.To
	}
	race := Human
	skins := RaceSkins(race)
	l := Look{Race: race, Build: r.Intn(4), Height: r.Intn(3), Skin: skins[r.Intn(len(skins))], Hair: r.Intn(int(NumHair)),
		HairC: HairColors[r.Intn(len(HairColors))], Eye: EyeColors[r.Intn(len(EyeColors))], Top: []int{TopTunic, TopCoat, TopDress, TopRobe}[r.Intn(4)],
		C1: ClothColors[r.Intn(len(ClothColors))], C2: ClothColors[r.Intn(len(ClothColors))], Pants: 0x3a3028, Boots: 0x2a2020}
	sur := surnames[r.Intn(len(surnames))]
	name := w.freeName(func() string { return givenNames[r.Intn(len(givenNames))] + " " + sur })
	main := w.Rng
	w.Rng = r
	a := w.SpawnPerson(PersonSpec{Name: name, Look: l, Role: RoleTraveller, Born: w.dayIndex() - (20+r.Intn(40))*DaysPerYear, Surname: sur, Map: w.Over})
	w.Rng = main
	n := a.NPC
	trade := []string{"a cloth merchant", "a pilgrim to the shrine at Kingsbridge", "a scribe looking for work", "a horse dealer", "a mason between jobs", "a widow going to her daughter's", "a tinker", "a student going home from the city"}[r.Intn(8)]
	n.Title = "Traveller"
	n.Bio = fmt.Sprintf("%s from %s.", capFirst(trade), home)
	for _, b := range w.Actors {
		if b.NPC != nil && b != a {
			delete(n.Rel, b.ID)
			delete(b.NPC.Rel, a.ID)
		}
	}
	n.Away, a.Removed = home, true
	w.Travellers = append(w.Travellers, a.ID)
	return a
}

// route: the road between two places (one record either way).
func (w *World) route(a, b string) *Route {
	r := w.Realm
	if a > b {
		a, b = b, a
	}
	for _, rt := range r.Routes {
		if rt.A == a && rt.B == b {
			return rt
		}
	}
	rt := &Route{A: a, B: b}
	r.Routes = append(r.Routes, rt)
	return rt
}

// roadsideDay: busy roads grow what travellers need, in order.
var roadside = []struct {
	at   float64
	name string
}{{4, "a campsite by a spring"}, {7, "a rest shelter"}, {10, "a well with a trough"}, {18, "a guide post at the crossroads"}, {30, "a roadside inn"}, {45, "stables at the inn"}, {65, "a roadside market"}}

func (w *World) roadsideDay(day int) {
	r := w.Realm
	if r == nil || r.Econ == nil {
		return
	}
	// trade runs travel the roads too
	for _, run := range r.Econ.Runs {
		if run.Depart == day-1 {
			w.route(run.From, run.To).Traffic += 0.5
		}
	}
	for _, rt := range r.Routes {
		for _, x := range roadside {
			if rt.Traffic >= x.at && !hasStr(rt.Built, x.name) {
				rt.Built = append(rt.Built, x.name)
				w.realmNews(day, r.S(rt.A), 0.1, HGeneral, fmt.Sprintf("There's %s now on the road between %s and %s.", x.name, rt.A, rt.B))
			}
		}
	}
}

// ---------------------------------------------------------------------------
// On the road

// JourneyMenu: a day on the road, or a town when you've arrived.
type JourneyMenu struct {
	l    list
	acts []func(g *Game) bool
	msg  string
	page int // 0 the day, 1 market, 2 passage, 3 people
	buy  bool
	// place: opened at a place in the town's streets, showing only what's
	// done there (townwalk.go); "" for the whole town from the inn yard
	place string
}

func (m *JourneyMenu) Name() string { return "journey" }

func (m *JourneyMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	pd := p.P
	if pd.Journey == nil && pd.Away == "" {
		return true
	}
	if g.skipTo > 0 {
		return false
	}
	m.l.items = m.l.items[:0]
	m.acts = m.acts[:0]
	add := func(s string, f func(g *Game) bool) {
		m.l.items = append(m.l.items, s)
		m.acts = append(m.acts, f)
	}
	if j := pd.Journey; j != nil {
		w.journeyOptions(g, j, add, m)
	} else if pd.Expedition != 0 {
		w.expeditionOptions(g, add, m)
	} else {
		w.townOptions(g, add, m)
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 150, 150, 340, 13, 12
	c := m.l.update(g)
	if c >= 0 && c < len(m.acts) {
		return m.acts[c](g)
	}
	return false
}

// journeyOptions: what you can do with the day.
func (w *World) journeyOptions(g *Game, j *Journey, add func(string, func(*Game) bool), m *JourneyMenu) {
	p := w.Player
	for _, id := range j.Passengers {
		a := w.actorByID(id)
		if a == nil || j.Talked[id] {
			continue
		}
		add("Talk with "+a.Name, func(g *Game) bool {
			j.Talked[id] = true
			m.msg = w.passengerTalk(a)
			r := a.NPC.R(p.ID)
			r.Fam = math.Min(100, r.Fam+20)
			r.Aff = math.Min(100, r.Aff+6)
			return false
		})
	}
	if best := bestFood(p); best != INone {
		add("Eat something from your pack", func(g *Game) bool {
			g.UseItem(best)
			m.msg = "You eat as the road goes by."
			return false
		})
	}
	if p.Inv.Count(IBook) > 0 {
		add("Read for a while", func(g *Game) bool {
			w.Grow(p, "arcana", 0.3, 0)
			m.msg = "You read until the light goes or the road gets too rough."
			return false
		})
	}
	if stop := w.roadsideStop(j); stop != "" && w.serviceKind(j) != "ship" && w.serviceKind(j) != "sending" {
		label := "Get down and stretch your legs at the stop"
		if w.serviceKind(j) == "ferry" {
			label = "Get down and wait at the landing"
		}
		add(label, func(g *Game) bool {
			msg := w.WalkRoadside()
			if w.walkingTown() {
				w.Toast(msg, 0xe0d0b0)
				return true
			}
			m.msg = msg
			return false
		})
	}
	add("Watch the country go by", func(g *Game) bool {
		m.msg = w.sceneryLine(j)
		return false
	})
	if len(j.Passengers) > 0 && p.Coins >= 2 {
		a := w.actorByID(j.Passengers[0])
		if a != nil {
			add("Play at dice with "+firstName(a.Name), func(g *Game) bool {
				g.UI.open(&DiceMenu{Opp: a})
				return false
			})
		}
	}
	if tackleOf(p).Item != INone && w.roadByWater(j) {
		add("Fish at the river while the horses rest", func(g *Game) bool {
			id := []ItemID{IPerch, IRoach, IChub}[int(hash01(fmt.Sprintf("rf:%d:%d", w.dayIndex(), j.Day))*3)%3]
			if hash01(fmt.Sprintf("rfx:%d:%d", w.dayIndex(), j.Day)) < 0.6 {
				p.Inv.Add(id, 1)
				logCatch(p, id, 1)
				m.msg = "You land a " + strings.ToLower(Items[id].Name) + " before they call you back aboard."
			} else {
				m.msg = "Nothing biting, but the water's pleasant."
			}
			return false
		})
	}
	add("Travel on", func(g *Game) bool {
		m.msg = g.travelDay(j)
		return false
	})
}

func bestFood(p *Actor) ItemID {
	best, bv := INone, 0.0
	for id, c := range p.Inv.Items {
		if it := Items[id]; c > 0 && it != nil && it.Cat == CatFood && (it.Food > bv || it.Food == bv && bv > 0 && id < best) && !strings.HasPrefix(it.Name, "Raw") {
			best, bv = id, it.Food // ties to the lower number: the map's order never decides
		}
	}
	return best
}

// roadByWater: the road passes rivers or a lake, or it's a ship.
func (w *World) roadByWater(j *Journey) bool {
	s := w.service(j.Passage)
	if s != nil && (s.Kind == "ship" || s.Kind == "ferry") {
		return true
	}
	return hash01(fmt.Sprintf("water:%s:%s:%d", j.From, j.To, j.Day)) < 0.5
}

// sceneryLine: what you see, by the country you're passing through.
func (w *World) sceneryLine(j *Journey) string {
	r := w.Realm
	to := r.S(j.To)
	from := r.S(j.From)
	if to == nil || from == nil {
		return "Fields and woods, and the road going on."
	}
	f := float64(j.Day+1) / float64(j.Days+1)
	x := int(float64(from.X) + f*float64(to.X-from.X))
	y := int(float64(from.Y) + f*float64(to.Y-from.Y))
	b := r.at(x, y)
	line := map[uint8]string{
		RBPlains: "Open fields to the sky, larks going up, a windmill turning far off.", RBForest: "Deep woods close over the road; the light comes green and late.",
		RBPine: "Dark pines and the smell of resin; a woodcutter's smoke somewhere.", RBHills: "The road climbs and dips over the hills; sheep stare.",
		RBMountain: "Mountains stand over everything, snow on their shoulders.", RBCoast: "The sea on one side, grey and endless, gulls crying.",
		RBMarsh: "Reeds and still water and the cry of a bittern.", RBDesert: "Dry country, white with dust, the sun hard on the cover.",
		RBSavanna: "Long yellow grass and lone trees, herds far off.", RBSnow: "Snowfields, blinding white; the drivers wrap their faces.",
		RBTundra: "Bare cold country under a huge sky.", RBJungle: "Green so thick the road's a tunnel, loud with birds.",
		RBLake: "A great lake beside the road, boats out on it.", RBAshland: "Grey ash country; nothing grows but thorn.",
	}[b]
	if line == "" {
		line = "The road goes on through the country."
	}
	if p := w.Player; p.P.Seen == nil {
		p.P.Seen = map[string]bool{}
	}
	w.Player.P.Seen[RBiomeNames[b]] = true
	return line
}

// passengerTalk: a fellow traveller's story.
func (w *World) passengerTalk(a *Actor) string {
	n := a.NPC
	s := fmt.Sprintf("%s: \"I'm %s, %s", firstName(a.Name), a.Name, strings.ToLower(strings.TrimSuffix(n.Bio, ".")))
	if n.Away != "" {
		s += fmt.Sprintf(". Home's %s", n.Away)
	}
	s += ".\""
	// a bit of news from the road
	for i := len(w.Realm.News) - 1; i >= 0 && i > len(w.Realm.News)-8; i-- {
		nw := w.Realm.News[i]
		if nw.Day <= w.Day() && nw.Sal >= 0.2 {
			s += " \"Did you hear? " + nw.Text + "\""
			break
		}
	}
	return s
}

// travelDay: a day on the road: the world goes on, maybe a hold-up, then a
// night at whatever the road has.
func (g *Game) travelDay(j *Journey) string {
	w := g.W
	s := w.service(j.Passage)
	if s != nil && s.Kind == "ferry" {
		return g.crossDay(j)
	}
	if s != nil && s.Kind == "sending" {
		return g.sendDay(j)
	}
	var parts []string
	// hold-ups
	h := hash01(fmt.Sprintf("delay:%d:%d:%d", j.Passage, w.dayIndex(), j.Day))
	shut := w.Realm.S(j.To)
	if !roadsShut(shut, w.Day()) {
		shut = w.Realm.S(j.From)
	}
	switch {
	case roadsShut(shut, w.Day()):
		j.Delay++
		parts = append(parts, fmt.Sprintf("The road at %s is shut (%s); the drivers wait while it's cleared.", shut.Name, shut.RoadsWhy))
	case w.Season() == 3 && h < 0.15:
		j.Delay++
		parts = append(parts, "Snow on the road holds you up a day.")
	case h < 0.08 && s != nil && s.Kind == "ship":
		j.Delay++
		parts = append(parts, "A gale keeps the ship in harbour a day.")
	case h < 0.2 && s != nil && s.Kind == "ship" && w.Weather != nil && w.Weather.Wind < 0.25:
		// becalmed, unless someone aboard can call a wind (threads_ai.go)
		if who, mv := w.windAboard(j); who != nil {
			parts = append(parts, fmt.Sprintf("The wind dies; %s calls it back with %s, and the sails fill.", who.Name, mv))
		} else {
			j.Delay++
			parts = append(parts, "Becalmed: the sails hang slack all day.")
		}
	case h < 0.08:
		j.Delay++
		parts = append(parts, "A wheel breaks; the day goes in mending it.")
	case h < 0.1 && w.Realm.InWar(w.Realm.S(j.To).Kingdom) != nil:
		j.Delay++
		parts = append(parts, "Soldiers have closed the road; you go round, a day out of your way.")
	}
	end := math.Floor(w.Clock/1440)*1440 + 1440 + 7*60 // next morning
	stop := "a camp by the road"
	if len(j.Stops) > 0 {
		stop = j.Stops[(j.Day+len(j.Stops)-1)%len(j.Stops)]
	}
	j.Day++
	p := w.Player
	// a night at the stop: an inn costs, a camp doesn't
	if strings.Contains(stop, "inn") && p.Coins >= 4 {
		p.Coins -= 4
		p.P.Needs.Hunger = math.Min(100, p.P.Needs.Hunger+40)
		parts = append(parts, "You sleep at "+stop+" (4 coins, with supper).")
	} else {
		parts = append(parts, "You sleep at "+stop+".")
	}
	p.P.Needs.Thirst = 100
	g.PassTimeAway(end)
	if j.Day >= j.Days+j.Delay {
		parts = append(parts, w.arrive(j))
	}
	j.Log = append(j.Log, strings.Join(parts, " "))
	return strings.Join(parts, " ")
}

// PassTimeAway: the world runs on while you're away (nothing to interrupt).
func (g *Game) PassTimeAway(to float64) {
	g.skipInterruptible = false
	g.SkipTime(to, "On the road...", func() {
		g.W.Player.P.Needs.Energy = 100
	})
}

// arrive: there.
func (w *World) arrive(j *Journey) string {
	p := w.Player
	p.P.Journey = nil
	for _, id := range j.Passengers {
		if a := w.actorByID(id); a != nil && a.NPC != nil && a.NPC.R(p.ID).Fam > 0 {
			a.NPC.Remember(w, MemMet, p.ID, 0.3, "travelled together to "+j.To)
		}
		if a := w.actorByID(id); a != nil && a.NPC != nil && isFighter(w, a) {
			a.NPC.Away = j.To // a fighter who came along is in town now
		}
	}
	if j.To == w.Realm.Home().Name {
		if s := p.P.Search; s != nil && s.State == "travelling" {
			s.State = "asking" // home, to ask again (threads_search.go)
		}
		w.homeAgain()
		w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s came home to Thistledown from %s.", p.Name, j.From), p.ID)
		return "Home: the smell of Thistledown's chimneys, and the east road under your feet."
	}
	p.P.Away = j.To
	w.carryAway(p, j.To) // what you know travels with you (inventions.go)
	if p.P.Visited == nil {
		p.P.Visited = map[string]int{}
	}
	first := w.firstSightOf(p, j.To) // (before it's counted: isolation.go)
	p.P.Visited[j.To]++
	if s := w.Realm.S(j.To); s != nil {
		s.Known = true
	}
	if first != "" {
		defer w.Message("A first sight", first)
	}
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s travelled to %s.", p.Name, j.To), p.ID)
	if w.isMinor(p) {
		w.rememberChildhood(p, p.P.Escort, "came to "+j.To+" on the road") // a child's memory of travel
	}
	msg := "You've arrived in " + j.To + "." + w.recognised(j.To)
	if l := w.searchArrived(j.To); l != "" {
		msg += " " + l // the family's search (threads_search.go)
	}
	return msg
}

// ---------------------------------------------------------------------------
// In a town

// goodItem: the item that stands for a trade good at a market.
var goodItem = map[string]ItemID{"grain": IWheat, "timber": IWood, "ore": IIronOre, "fish": IFish, "cloth": ICloth, "tools": IIronmongery, "salt": ISalt, "furs": IPelt, "wine": IWine, "spice": ISpice}

func (w *World) townOptions(g *Game, add func(string, func(*Game) bool), m *JourneyMenu) {
	p := w.Player
	town := p.P.Away
	ec := w.econ()
	mk := ec.Markets[town]
	s := w.Realm.S(town)
	k := w.Realm.K(s.Kingdom)
	rate := 1.0
	if k != nil && ec.Rate[k.Name] > 0 {
		rate = ec.Rate[k.Name]
	}
	switch m.page {
	case 1: // the market
		if mk == nil {
			m.page = 0
			return
		}
		for _, gd := range tradeGoods {
			gd := gd
			id := goodItem[gd]
			if Items[id] == nil {
				continue
			}
			price := max(1, int(math.Round(mk.Price[gd]/rate*w.tradeTongue(s)))) // a stranger without the tongue pays more
			if m.buy {
				if mk.Stock[gd] < 1 {
					continue
				}
				add(fmt.Sprintf("Buy %s: %d (you have %d coins)", strings.ToLower(Items[id].Name), price, p.Coins), func(g *Game) bool {
					if p.Coins < price {
						m.msg = "You can't afford it."
						return false
					}
					p.Coins -= price
					mk.Stock[gd]--
					p.Inv.Add(id, 1)
					m.msg = "Bought " + strings.ToLower(Items[id].Name) + "."
					return false
				})
			} else if p.Inv.Count(id) > 0 {
				sell := max(1, int(math.Round(mk.Price[gd]/rate*0.8/w.tradeTongue(s))))
				add(fmt.Sprintf("Sell %s: %d (you have %d)", strings.ToLower(Items[id].Name), sell, p.Inv.Count(id)), func(g *Game) bool {
					p.Inv.Take(id, 1)
					p.Coins += sell
					mk.Stock[gd]++
					m.msg = "Sold " + strings.ToLower(Items[id].Name) + "."
					return false
				})
			}
		}
		add(map[bool]string{true: "Switch to selling", false: "Switch to buying"}[m.buy], func(g *Game) bool { m.buy = !m.buy; return false })
		add(m.backLabel(), m.back)
		return
	case 2: // passage
		for _, sv := range w.servicesFrom(town) {
			sv := sv
			add(w.serviceLines(sv), func(g *Game) bool {
				m.msg = w.BookPassage(sv)
				return false
			})
		}
		if p.P.Booking != nil {
			add("Wait for your departure", func(g *Game) bool {
				b := p.P.Booking
				sv := w.service(b.Passage)
				g.PassTimeAway(float64(b.Day)*1440 - float64(w.DayOffset)*1440 + sv.Hour*60)
				m.msg = "You wait at the inn for the morning's departure."
				m.page = 0
				return false
			})
		}
		add(m.backLabel(), m.back)
		return
	case 3: // people you know here
		for _, id := range w.Travellers {
			a := w.actorByID(id)
			if a == nil || a.NPC == nil || a.NPC.Dead || a.NPC.Away != town || a.NPC.R(p.ID).Fam <= 0 {
				continue
			}
			add("Call on "+a.Name, func(g *Game) bool {
				a.NPC.R(p.ID).Aff = math.Min(100, a.NPC.R(p.ID).Aff+5)
				m.msg = fmt.Sprintf("%s is glad to see you, and sits you down with something to drink. \"You came! How was the road?\"", firstName(a.Name))
				if l := w.metAbroadLine(a); l != "" {
					m.msg += " " + l
				}
				return false
			})
		}
		add(m.backLabel(), m.back)
		return
	}
	// at a place in the streets, only what's done there
	all := add
	add = func(s string, f func(g *Game) bool) {}
	at := func(place string) func(string, func(g *Game) bool) {
		if m.place == "" || m.place == place {
			return all
		}
		return add
	}
	if m.place == "" && !w.walkingTown() {
		all("Walk about the streets of "+town, func(g *Game) bool {
			msg := w.WalkTown()
			if w.walkingTown() {
				w.Toast(msg, 0xe0d0b0)
				return true
			}
			m.msg = msg
			return false
		})
	}
	if mk != nil {
		at("market")("The market", func(g *Game) bool { m.page, m.buy = 1, true; return false })
	}
	at("inn")("The inn: a bed and supper (5 coins)", func(g *Game) bool {
		if p.Coins < 5 {
			m.msg = "You can't afford a bed. You sleep in the stable loft."
		} else {
			p.Coins -= 5
			p.P.Needs.Hunger = math.Min(100, p.P.Needs.Hunger+50)
			m.msg = "A bed, a bowl of stew, and the noise of a strange town under the window."
		}
		end := math.Floor(w.Clock/1440)*1440 + 1440 + 7*60
		g.PassTimeAway(end)
		return false
	})
	w.retiredOptions(g, town, at("inn"), m) // old fighters who settled here (fighter_lives.go)
	if l := w.tongueLine(s); l != "" && !w.interpreting(w.tongueOf(s.Kingdom)) {
		at("inn")("Hire an interpreter for the day (3 coins). "+l, func(g *Game) bool { m.msg = w.HireInterpreter(s); return false })
	}
	for _, iv := range p.P.Invites {
		if iv.Town != town || iv.Done || iv.Day < w.dayIndex() {
			continue
		}
		iv := iv
		label := fmt.Sprintf("The %s at the %s (%s, purse %d)", iv.Kind, strings.TrimPrefix(iv.Ground, "the "), w.whenDay(iv.Day), iv.Purse)
		if iv.Day == w.dayIndex() {
			label = fmt.Sprintf("Fight in the %s at the %s (purse %d)", iv.Kind, strings.TrimPrefix(iv.Ground, "the "), iv.Purse)
		}
		at("arena")(label, func(g *Game) bool {
			m.msg = w.FightAbroad(iv)
			return false
		})
	}
	at("notices")("Read the town's notices", func(g *Game) bool {
		var ls []string
		for i := len(w.Realm.News) - 1; i >= 0 && len(ls) < 3; i-- {
			if nw := w.Realm.News[i]; nw.Where == town && nw.Day <= w.Day() {
				ls = append(ls, nw.Text)
			}
		}
		if len(ls) == 0 {
			m.msg = "Notices about lost goats, a fiddler for hire, and the price of a bath."
		} else {
			m.msg = strings.Join(ls, " ")
		}
		return false
	})
	w.realmMagicOptions(g, town, at("court"), m) // orders and academies (threads_realm.go)
	at("inn")("Ask after anyone who can wake a sleeping gift", func(g *Game) bool {
		m.msg = w.askAfterAwakening(town, p) // the Awakening holder, if they're here (threads_search.go)
		return false
	})
	at("physician")(fmt.Sprintf("See a physician at the %s", careNames[min(max(s.Care, 0), 3)]), func(g *Game) bool {
		m.msg = w.TownPhysician(s)
		return false
	})
	for _, f := range faithDefs {
		if h := w.holyCity(f.Key); h != nil && h.Name == town {
			f := f
			at("temple")("Make the pilgrimage of "+f.Name, func(g *Game) bool {
				m.msg = w.Pilgrimage(s)
				g.PassTimeAway(w.Clock + 1440)
				return false
			})
		}
	}
	w.governOptions(g, s, at("court"), m) // the place you founded (govern.go)
	// founding a place of your own, from here
	if f := w.playerFounding(); f != nil && f.From == town {
		at("court")(fmt.Sprintf("Your founding at %s: %s (%d families, %d coins put in)", f.Name, f.stageName(), f.Settlers, int(f.Funds)), func(g *Game) bool {
			m.msg = fmt.Sprintf("%s: the settlers are %s. Next comes %s.", f.Name, f.stageName(), foundingStages[min(f.Stage+1, len(foundingStages)-1)])
			return false
		})
		at("court")("Put 20 coins into tools and timber", func(g *Game) bool { m.msg = w.FundFounding(f, 20); return false })
		at("court")("Find a family to settle there (10 coins)", func(g *Game) bool { m.msg = w.RecruitSettlers(f); return false })
		at("court")("Spend a week on the land with the settlers", func(g *Game) bool { m.msg = w.WorkAtFounding(g, f); return false })
	} else if w.playerFounding() == nil && !s.Home {
		cost, why := w.landTerms(s)
		label := fmt.Sprintf("Take up land nearby to found a place (%d coins: %s)", cost, landCustom[map[bool]string{true: k.Gov, false: "kingdom"}[k != nil]])
		if why != "" {
			label = "Ask about land to found a place"
		}
		at("court")(label, func(g *Game) bool { m.msg = w.BeginFounding(s); return false })
	}
	// the crown's letters
	if t := w.Player.P.Envoy; t != nil && !t.Done && t.Court == town {
		at("court")("Deliver the letter from the court of "+t.From, func(g *Game) bool { m.msg = w.DeliverLetter(); return false })
	} else if k != nil && k.Capital == town && (t == nil || t.Done) {
		at("court")("Offer to carry the crown's letters as an envoy", func(g *Game) bool { m.msg = w.OfferAsEnvoy(s); return false })
	}
	if s.MedSchool {
		at("school")("A week at the school of physicians (20 coins)", func(g *Game) bool {
			m.msg = w.StudyMedicine(g, s)
			return false
		})
	}
	at("inn")("People you know here", func(g *Game) bool { m.page = 3; return false })
	at("coach")("Book passage on, or home", func(g *Game) bool { m.page = 2; return false })
	if m.place != "" {
		all("Back to the street", func(g *Game) bool { return true })
	}
}

func (m *JourneyMenu) backLabel() string {
	if m.place != "" && m.page != 3 {
		return "Back to the street"
	}
	return "Back"
}

// back: from a page of the menu to the day's choices, or, opened at a
// place in the streets, back out to the street.
func (m *JourneyMenu) back(g *Game) bool {
	if m.place != "" && m.page != 3 {
		return true
	}
	m.page = 0
	return false
}

// openTownPlace: the town's menu, at a place in its streets.
func (g *Game) openTownPlace(place string) {
	m := &JourneyMenu{place: place}
	switch place {
	case "market":
		m.page, m.buy = 1, true
	case "coach":
		m.page = 2
	}
	g.UI.open(m)
}

func (m *JourneyMenu) Draw(g *Game, fb *Img) {
	w := g.W
	p := w.Player
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0xc0100c08)
	panel(fb, 130, 30, 380, 310)
	if j := p.P.Journey; j != nil {
		header(fb, 146, 38, fmt.Sprintf("On the road to %s", j.To))
		fb.Text(146, 54, fmt.Sprintf("Day %d of about %d. %s, %s.", j.Day+1, j.Days+j.Delay, WeekDays[w.WeekDay()], w.TimeString()), uiInk2, 1)
		names := []string{}
		for _, id := range j.Passengers {
			if a := w.actorByID(id); a != nil {
				names = append(names, a.Name)
			}
		}
		if len(names) > 0 {
			fb.Text(146, 66, "Travelling with: "+strings.Join(names, ", "), uiInk2, 1)
		}
	} else if x := w.playerExpedition(); p.P.Expedition != 0 && x != nil {
		h, l := w.expeditionHeader(x)
		header(fb, 146, 38, h)
		for i, ll := range e.Wrap(l, 350) {
			if i < 2 {
				fb.Text(146, 54+i*10, ll, uiInk2, 1)
			}
		}
	} else {
		header(fb, 146, 38, p.P.Away)
		s := w.Realm.S(p.P.Away)
		if s != nil {
			fb.Text(146, 54, fmt.Sprintf("A %s of %s. %s, %s. You have %d coins.", s.Kind, s.Kingdom, WeekDays[w.WeekDay()], w.TimeString(), p.Coins), uiInk2, 1)
			if l := w.tradeLine(s); l != "" {
				fb.Text(146, 66, l, uiInk2, 1)
			}
		}
	}
	y := 82
	for _, l := range e.Wrap(m.msg, 350) {
		if y > 140 {
			break
		}
		fb.Text(146, y, l, uiInk, 1)
		y += 10
	}
	m.l.draw(fb, uiInk)
}

func init() {
	Items[ISalt] = &ItemDef{Name: "Salt", Cat: CatMaterial, Price: 4, Desc: "A bag of coarse salt from the pans on the coast. For curing and cooking; worth carrying inland."}
	Items[ISpice] = &ItemDef{Name: "Spice", Cat: CatMaterial, Price: 14, Desc: "A twist of dark southern spice, worth its weight in silver this far north."}
	Items[IIronmongery] = &ItemDef{Name: "Ironmongery", Cat: CatMaterial, Price: 9, Desc: "A bundle of nails, hinges, hasps and blades from a town smithy."}
	finishItems(ISalt, ISpice, IIronmongery)
}

func paintTradeIcon(m *Img, id ItemID) bool {
	switch id {
	case ISalt:
		m.FillEllipse(3, 5, 10, 10, e.Hex(0x9a7a52))
		m.FillEllipse(5, 3, 6, 4, e.Hex(0xf0f0ea))
	case ISpice:
		m.FillEllipse(4, 6, 8, 8, e.Hex(0x7a3a1a))
		m.FillRect(7, 3, 2, 4, e.Hex(0xc8a050))
		m.Set(6, 9, e.Hex(0xb05a2a))
	case IIronmongery:
		m.Line(3, 12, 12, 3, e.Hex(0x8a93a0))
		m.Line(4, 4, 11, 11, e.Hex(0x6a7078))
		m.FillRect(5, 12, 6, 2, e.Hex(0x5a3a22))
	default:
		return false
	}
	return true
}
