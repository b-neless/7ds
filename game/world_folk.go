package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The realm's people as people (WORLD BIRTH §2, §8, §21; NO PREDETERMINED
// LIFE §81). Every settlement beyond the valley holds real individuals,
// kept from day to day: named, aged, of a people, in households, married,
// with parents, at work or not, living in a house, in rooms, in a camp or
// nowhere at all. They're kept compactly and lived cheaply, a day at a
// time, alongside the realm:
//
//   - each settlement's natural rise and fall (what its land can feed, its
//     plagues, its prosperity: realm.go) is carried out by its people: a
//     share as conceptions by real married women, born eight days later
//     wherever the mother then is; the rest as deaths, mostly of the old;
//   - plague, sacking and hard times take real people; families who move
//     between settlements, set out to found a new one, or come home when
//     a founding fails, are real households going with their children;
//   - a settlement's population is its people, counted.
//
// The valley's own people are its actors, as before. Nobody here is made up
// for the player: these are the people the player might be born to.

// Folk: one person out in the realm.
type Folk struct {
	ID      int    `json:"i"`
	Name    string `json:"n"`
	Fem     bool   `json:"f,omitempty"`
	Born    int    `json:"b"` // day index
	Race    Race   `json:"r,omitempty"`
	At      string `json:"a"`           // where they are now: a settlement, or a founding's camp
	House   int    `json:"o,omitempty"` // household
	Spouse  int    `json:"p,omitempty"`
	Parents [2]int `json:"q,omitempty"`
	Due     int    `json:"d,omitempty"` // the day a baby is due
	Work    string `json:"w,omitempty"`
	Lodging string `json:"l,omitempty"` // house, rooms, camp, none
	Died    int    `json:"x,omitempty"` // day index of death +1
	Cause   string `json:"c,omitempty"`
	BornAt  string `json:"z,omitempty"` // where they were born, when born in the world
	Live    bool   `json:"v,omitempty"` // living in the world as a person now (liveplace.go): not lived by the records
	Last    int    `json:"y,omitempty"` // the day she last gave birth (+1)
	// on the road between places (At is then the road): where they're
	// going, and the day they'll get there
	To  string `json:"t,omitempty"`
	Arr int    `json:"u,omitempty"`
	// out exploring (liveexplore.go): where they'll go home to, and the
	// lodging they had there; at a camp in the wild, Arr is the day they
	// break camp
	Ret  string `json:"h,omitempty"`
	Keep string `json:"k,omitempty"`
	// a childhood lived by the records, far from you (distant_childhood.go)
	Kid *FolkKid `json:"j,omitempty"`
}

// BirthRecord: a birth out in the realm, where it really happened.
type BirthRecord struct {
	Day      int    `json:"d"`
	Child    int    `json:"c"`
	Mother   int    `json:"m"`
	Place    string `json:"p"`
	Lodging  string `json:"l,omitempty"`
	Settled  bool   `json:"s,omitempty"` // in a settlement (not a camp)
	Kingdom  string `json:"k,omitempty"`
	Recorded bool   `json:"-"`
}

// folkIndex: everyone by ID, and by place. A place's list may hold people
// since dead or gone elsewhere (skipped as found, and swept out when they
// pile up), so a day costs what happens in it, not the whole world.
type folkIndex struct {
	byID map[int]*Folk
	at   map[string][]*Folk
	live map[string]int
	due  map[int][]*Folk
	// on the road: how many are on their way to each place, and who
	// arrives on each day
	incoming map[string]int
	arr      map[int][]*Folk
}

func (w *World) folkIdx() *folkIndex {
	if w.folkI != nil {
		return w.folkI
	}
	ix := &folkIndex{byID: map[int]*Folk{}, at: map[string][]*Folk{}, live: map[string]int{}, due: map[int][]*Folk{}, incoming: map[string]int{}, arr: map[int][]*Folk{}}
	for _, f := range w.Folk {
		ix.add(f)
	}
	w.folkI = ix
	return ix
}

func (ix *folkIndex) add(f *Folk) {
	ix.byID[f.ID] = f
	if f.Died == 0 {
		ix.at[f.At] = append(ix.at[f.At], f)
		ix.live[f.At]++
		if f.Due != 0 {
			ix.due[f.Due] = append(ix.due[f.Due], f)
		}
		if f.To != "" {
			ix.incoming[f.To]++
		}
		if f.Arr != 0 {
			// the day they get there; or, explorers at their camp and travelling
			// merchants in a market town, the day they go on (liveexplore.go,
			// livetraders.go)
			ix.arr[f.Arr] = append(ix.arr[f.Arr], f)
		}
	}
}

// here: a list entry still living at that place.
func (f *Folk) here(place string) bool { return f.Died == 0 && f.At == place }

// pick: a random person living at a place (nil if none).
func (ix *folkIndex) pick(place string, rng *e.Rand) *Folk {
	l := ix.at[place]
	if ix.live[place] <= 0 || len(l) == 0 {
		return nil
	}
	if len(l) > 2*ix.live[place]+16 {
		keep := l[:0]
		for _, f := range l {
			if f.here(place) {
				keep = append(keep, f)
			}
		}
		ix.at[place] = keep
		l = keep
	}
	for t := 0; t < 64; t++ {
		if f := l[rng.Intn(len(l))]; f.here(place) {
			return f
		}
	}
	for _, f := range l {
		if f.here(place) {
			return f
		}
	}
	return nil
}

// living: everyone living at a place (a fresh slice).
func (ix *folkIndex) living(place string) []*Folk {
	var out []*Folk
	for _, f := range ix.at[place] {
		if f.here(place) {
			out = append(out, f)
		}
	}
	return out
}

func (w *World) folkDirty() { w.folkI = nil }

// folkToday: the absolute day the realm is living, whoever called it: the
// history's own day before the game, the world's day index after (in play
// realmDay is passed the calendar day; passing years, the index already).
func (w *World) folkToday(day int) int {
	if w.prehist {
		return day
	}
	return w.dayIndex()
}

// folkNow: the realm's day now, for a move made today: the day it last
// lived, or in play the world's own day if the realm hasn't lived it yet (a
// move on the first morning, before the realm's first day has run).
func (w *World) folkNow() int {
	if !w.prehist && w.dayIndex() > w.realmToday {
		return w.dayIndex()
	}
	return w.realmToday
}

// folkAge: their age in years.
func (w *World) folkAge(f *Folk, day int) float64 {
	return float64(day-f.Born) / DaysPerYear
}

// seedFolk: the realm's people, household by household, to each
// settlement's size (once, when the realm first runs).
func (w *World) seedFolk(day int) {
	r := w.Realm
	if r == nil || r.FolkSet {
		return
	}
	r.FolkSet = true
	rng := e.NewRand(w.Seed*53 + 17)
	for _, s := range r.Settlements {
		if s.Home || s.Abandoned {
			continue
		}
		n := 0
		for _, k := range r.Kingdoms {
			if k.Capital == s.Name && w.royalSeat(k) == s {
				n += w.seedRoyalHousehold(k, s, day) // the crown's family, of its people (royals.go)
			}
		}
		for n < s.Pop {
			n += w.seedHousehold(s, day, rng, s.Pop-n)
		}
	}
	w.folkDirty()
}

// seedHousehold: one household; returns how many people.
func (w *World) seedHousehold(s *Settlement, day int, rng *e.Rand, room int) int {
	house := w.NewID()
	lodging := "house"
	switch v := rng.Float(); {
	case v > 0.3+s.Prosper/150:
		lodging = "rooms"
		if s.Kind == "city" && rng.Chance(0.12) {
			lodging = "none"
		}
	case s.Kind == "hamlet":
		lodging = "house"
	}
	work := folkWork(s, rng)
	if (s.Kind == "town" || s.Kind == "city") && hash01(fmt.Sprintf("adventurers:%d", house)) < 0.015 {
		work = "adventurer" // a few households in the towns live by exploring (liveexplore.go)
	} else if (s.Kind == "town" || s.Kind == "city") && hash01(fmt.Sprintf("traders:%d", house)) < 0.02 {
		work = "trader" // and a few by travelling between the markets (livetraders.go)
	} else if port(s) && hash01(fmt.Sprintf("sailors:%d", house)) < 0.03 {
		work = "sailor" // and on the coast a few by the sea trade, port to port (ships.go)
	}
	estate := ""
	if s.Kind == "city" && hash01(fmt.Sprintf("nobles:%d", house)) < 0.012 {
		if estate = w.nobleEstate(s, house); estate != "" {
			work, lodging = "noble", "house" // a great house, with its manor in the country (nobles.go)
		}
	}
	nomad := pastoral(s) && work == "herder" && hash01(fmt.Sprintf("nomads:%d", house)) < nomadShare(s) // (nomads.go)
	race := w.cond().newcomerRace(rng)                                                                  // a household of one people
	grown, span := adultAge(race), lifespan(race)
	// ages in this people's own years: a human's 20 is a Faelorn's 60-odd
	at := func(humanAge float64) float64 {
		if humanAge < 16 {
			return humanAge / 16 * grown
		}
		return grown + (humanAge-16)/(78-16)*(span-grown)
	}
	mk := func(humanAge float64, fem bool, sur string) *Folk {
		age := at(humanAge)
		f := &Folk{ID: w.NewID(), Fem: fem, Born: day - int(age*DaysPerYear), Race: race, At: s.Name, House: house, Lodging: lodging, Work: work}
		if tradesTravelling(work) {
			// in rooms for their days in this market, going on when they're up
			f.Lodging = "rooms"
			f.Arr = day + 1 + int(hash01(fmt.Sprintf("firststay:%d", house))*float64(traderStay(house, s.Name)))
		}
		if estate != "" {
			f.Keep, f.Ret, f.Lodging = "noble", estate, "house" // their other seat (nobles.go)
			f.Arr = nobleMoveDay(house, day)
		}
		if nomad {
			// with the herds at this half-year's grazing, the place their
			// market and theirs (nomads.go)
			f.At, f.Ret, f.Keep, f.Lodging = nomadCampOn(s.Name, day), s.Name, "nomad", "camp"
			f.Arr = nomadMoveDay(s.Name, day)
		}
		f.Name = w.cultureName(s.Kingdom, rng) + " " + sur // a name of their own kingdom's kind (culture.go)
		w.Folk = append(w.Folk, f)
		if w.folkI != nil {
			w.folkI.add(f)
		}
		return f
	}
	sur := surnames[rng.Intn(len(surnames))]
	switch v := rng.Float(); {
	case v < 0.6 && room >= 2: // a couple and their children
		a := mk(20+rng.FRange(0, 30), false, sur)
		b := mk(20+rng.FRange(0, 30), true, sur)
		a.Spouse, b.Spouse = b.ID, a.ID
		kids := min(room-2, rng.Intn(5))
		for i := 0; i < kids; i++ {
			mAge := w.folkAge(b, day)
			if mAge < grown+1 {
				break
			}
			c := mk(rng.FRange(0, 15.9), rng.Chance(0.5), sur)
			if w.folkAge(c, day) > mAge-grown {
				c.Born = b.Born + int(grown*DaysPerYear) // no older than their mother could have borne
			}
			c.Parents = [2]int{b.ID, a.ID}
			c.Work = ""
		}
		return 2 + kids
	case v < 0.75 && room >= 2: // an old couple
		a := mk(55+rng.FRange(0, 20), false, sur)
		b := mk(55+rng.FRange(0, 20), true, sur)
		a.Spouse, b.Spouse = b.ID, a.ID
		return 2
	default: // someone on their own
		mk(18+rng.FRange(0, 55), rng.Chance(0.5), sur)
		return 1
	}
}

// folkWork: what people do there.
func folkWork(s *Settlement, rng *e.Rand) string {
	switch s.Kind {
	case "hamlet", "village":
		return []string{"farmer", "farmer", "herder", "woodcutter", "fisher", "smith", "none"}[rng.Intn(7)]
	}
	return []string{"labourer", "craftsman", "merchant", "servant", "carter", "farmer", "scholar", "none"}[rng.Intn(8)]
}

// folkNatural: a settlement's day of births and deaths, to its natural
// rate g (from realm.go): the birth share as conceptions by married women,
// the rest as deaths. Returns the living count after.
func (w *World) folkNatural(s *Settlement, g float64, day int, rng *e.Rand) int {
	ix := w.folkIdx()
	pop := float64(ix.live[s.Name])
	if pop == 0 {
		return 0
	}
	const birthBase = 0.035 / DaysPerYear // a year's births, a day at a time
	// births at the base rate plus any growth; deaths at the base rate plus
	// any decline: the two together come to the settlement's own rate
	b := birthBase + math.Max(0, g)
	d := birthBase + math.Max(0, -g)
	// conceptions
	// marriages: two unmarried grown people of the place, not close kin,
	// set up a household of their own
	wed := stochRound(0.016/DaysPerYear*pop, rng)
	for tries := 0; wed > 0 && tries < wed*30+10; tries++ {
		a := ix.pick(s.Name, rng)
		if a == nil || a.Live || !w.folkMarriageable(a, day) {
			continue
		}
		// someone for them: of their people, the other sex, free, not kin
		var b *Folk
		for k := 0; k < 300 && b == nil; k++ {
			c := ix.pick(s.Name, rng)
			if c != nil && c != a && !c.Live && c.Fem != a.Fem && c.Race == a.Race && w.folkMarriageable(c, day) && !folkKin(a, c) {
				b = c
			}
		}
		if b == nil {
			continue
		}
		a.Spouse, b.Spouse = b.ID, a.ID
		house := w.NewID()
		lodging := "house"
		if rng.Float() > 0.3+s.Prosper/150 || tradesTravelling(a.Work) || tradesTravelling(b.Work) {
			lodging = "rooms" // (a travelling merchant's household takes rooms where it stops: livetraders.go)
		}
		if royalWork(a.Work) || royalWork(b.Work) || a.Keep == "noble" || b.Keep == "noble" {
			lodging = "house" // (the crown's family keeps a house: royals.go; a great house its seats: nobles.go)
		}
		for _, x := range [][2]*Folk{{a, b}, {b, a}} {
			if x[0].Keep == "noble" && x[1].Keep != "noble" {
				x[1].Keep, x[1].Ret = "noble", x[0].Ret // married into a great house: its seats theirs
			}
		}
		for _, f := range []*Folk{a, b} {
			f.House, f.Lodging = house, lodging
		}
		if !a.Fem {
			b.Name = b.Name[:len(b.Name)-len(lastName(b.Name))] + lastName(a.Name)
		} else {
			a.Name = a.Name[:len(a.Name)-len(lastName(a.Name))] + lastName(b.Name)
		}
		if a.Work == "" {
			a.Work = folkWork(s, rng)
		}
		if b.Work == "" {
			b.Work = folkWork(s, rng)
		}
		wed--
	}
	// conceptions: married women of an age to, found by asking about
	// what the rate calls for, plus what earlier days called for and its
	// couples couldn't have then (a hard year's children come after it)
	r := w.Realm
	if r.FolkOwed == nil {
		r.FolkOwed = map[string]float64{}
	}
	owed := math.Min(r.FolkOwed[s.Name]*0.97+b*pop, b*pop*DaysPerSeason) // a season's at most, fading
	want := stochRound(owed, rng)
	got := 0
	defer func() { r.FolkOwed[s.Name] = math.Max(0, owed-float64(got)) }()
	for tries, most := 0, want*40+20; want > 0 && tries < most; tries++ {
		f := ix.pick(s.Name, rng)
		if f == nil {
			break
		}
		if !f.Fem || f.Spouse == 0 || f.Due != 0 || f.Live {
			continue
		}
		if !w.folkFertile(f, day) || f.Last != 0 && day-(f.Last-1) < folkBirthGap {
			continue // (a mother nursing a baby seldom conceives again before it's weaned)
		}
		f.Due = day + 8
		ix.due[f.Due] = append(ix.due[f.Due], f)
		want--
		got++
	}
	// deaths, mostly of the old
	for i, n := 0, stochRound(d*pop, rng); i < n; i++ {
		var best *Folk
		bw := -1.0
		for t := 0; t < 6; t++ {
			f := ix.pick(s.Name, rng)
			if f == nil {
				break
			}
			if f.Live || w.crowned(f) {
				continue // living themselves: their deaths are the world's (and a crown's are its story's: royals.go)
			}
			if wgt := w.folkAge(f, day)/lifespan(f.Race) + rng.Float()*0.3; wgt > bw {
				best, bw = f, wgt
			}
		}
		if best == nil {
			break
		}
		w.folkDies(best, day, "old age and the year's hardships")
	}
	return ix.live[s.Name]
}

// folkBirthsDue: babies born today, wherever their mothers are.
func (w *World) folkBirthsDue(day int) {
	ix := w.folkIdx()
	mothers := ix.due[day]
	delete(ix.due, day)
	for _, m := range mothers {
		if m.Died != 0 || m.Due != day || m.Live || m.ID == w.heldBirth {
			continue // (one living herself gives birth in the world; the one you'll be born to, when her time comes: birthreg.go)
		}
		m.Due = 0
		m.Last = day + 1
		var dad *Folk
		if m.Spouse != 0 {
			dad = ix.byID[m.Spouse]
		}
		sur := lastName(m.Name)
		if dad != nil {
			sur = lastName(dad.Name)
		}
		r := e.NewRand(uint64(m.ID)*131 + uint64(day))
		c := &Folk{ID: w.NewID(), Fem: r.Chance(0.5), Born: day, Race: m.Race, At: m.At, House: m.House, Lodging: m.Lodging, BornAt: m.At, To: m.To, Arr: m.Arr, Ret: m.Ret, Keep: m.Keep}
		c.Name = w.cultureName(w.folkKingdom(m), r) + " " + sur
		c.Parents = [2]int{m.ID, m.Spouse}
		if royalWork(m.Work) || dad != nil && royalWork(dad.Work) {
			c.Work = "royal" // of the crown's family (royals.go)
		}
		w.Folk = append(w.Folk, c)
		ix.add(c)
		rec := &BirthRecord{Day: day, Child: c.ID, Mother: m.ID, Place: m.At, Lodging: m.Lodging}
		if s := w.Realm.S(m.At); s != nil {
			rec.Settled, rec.Kingdom = true, s.Kingdom
		}
		w.Realm.Births = append(w.Realm.Births, rec)
		if len(w.Realm.Births) > 2000 {
			w.Realm.Births = w.Realm.Births[len(w.Realm.Births)-2000:]
		}
	}
}

// folkDies: a person dies.
func (w *World) folkDies(f *Folk, day int, cause string) {
	if f.Died != 0 {
		return
	}
	ix := w.folkIdx()
	f.Died, f.Cause, f.Due = day+1, cause, 0
	ix.live[f.At]--
	if f.To != "" {
		ix.incoming[f.To]--
	}
	if f.Spouse != 0 {
		if sp := ix.byID[f.Spouse]; sp != nil && sp.Spouse == f.ID {
			sp.Spouse = 0
		}
	}
}

// folkMove: n people go from one place to another, whole households first,
// children with their parents. An empty destination means beyond the
// realm's roads, and they're gone from its count.
func (w *World) folkMove(from, to string, n int) {
	ix := w.folkIdx()
	people := ix.living(from)
	if len(people) == 0 || n <= 0 {
		return
	}
	byHouse := map[int][]*Folk{}
	var houses []int
	livingHere := map[int]bool{}
	for _, f := range people {
		if f.Live {
			livingHere[f.House] = true // a household living itself goes by its own choice, not the records'
		}
	}
	for _, f := range people {
		if livingHere[f.House] {
			continue
		}
		if _, ok := byHouse[f.House]; !ok {
			houses = append(houses, f.House)
		}
		byHouse[f.House] = append(byHouse[f.House], f)
	}
	// which households go: any of them, not always the longest-settled
	// (a fixed shuffle by the day, so the same world moves the same people)
	day := w.realmToday
	sort.Slice(houses, func(i, j int) bool {
		return hash01(fmt.Sprintf("move:%d:%d", houses[i], day)) < hash01(fmt.Sprintf("move:%d:%d", houses[j], day))
	})
	moved := 0
	trip := 0
	if to != "" {
		trip = w.roadDays(from, to)
	}
	for _, h := range houses {
		if moved >= n {
			break
		}
		if w.putsOffMove(byHouse[h], trip, day) {
			continue // a child due on the way: they wait till it's come (WORLD BIRTH §8)
		}
		moved += w.folkMoveHousehold(byHouse[h], to)
	}
}

// putsOffMove: whether a household with a child due before they'd get
// there puts its move off (about half do; the others go anyway, and some
// of those children are born on the road), or one with a baby days old.
func (w *World) putsOffMove(hh []*Folk, trip, day int) bool {
	for _, f := range hh {
		if f.Born > day-3 {
			return true
		}
		if f.Due != 0 && f.Due-day <= trip+1 && hash01(fmt.Sprintf("putoffmove:%d:%d", f.ID, f.Due)) < 0.5 {
			return true
		}
	}
	return false
}

// moveCounts: a household that moved of its own accord (travelling
// merchants, a noble house between its seats) takes its number with it:
// the place it left counts them no longer, the place it's going counts them
// already (as it does those on the road there), so neither's count is made
// up by arrivals from nowhere or deaths of hard times.
func (w *World) moveCounts(from, to string, n int) {
	if s := w.Realm.S(from); s != nil {
		s.Pop = max(0, s.Pop-n)
	}
	if s := w.Realm.S(to); s != nil {
		s.Pop += n
	}
}

// folkMoveHousehold: a household goes to another place, all together
// (to "": beyond the realm's roads, and gone from its count).
func (w *World) folkMoveHousehold(fs []*Folk, to string) int {
	ix := w.folkIdx()
	moved := 0
	days := 0
	sea := to != "" && w.bySea(fs, to) // a ship's household goes port to port by sea (ships.go)
	if len(fs) > 0 && to != "" {
		days = w.roadDays(fs[0].At, to)
		if sea {
			days = w.seaDays(fs[0].At, to)
		}
	}
	road := ""
	if days > 0 {
		road = roadName(fs[0].At, to)
		if sea {
			road = seaName(fs[0].At, to)
		}
	}
	today := w.folkNow()
	for _, f := range fs {
		ix.live[f.At]--
		if to == "" {
			f.At = to
			f.Died, f.Cause = today+1, "left the realm's roads" // gone beyond: no longer counted
			moved++
			continue
		}
		if road != "" {
			// on the road there, the days it takes (WORLD BIRTH §4, §5, §26)
			f.At, f.To, f.Arr = road, to, today+days
			ix.at[road] = append(ix.at[road], f)
			ix.live[road]++
			ix.incoming[to]++
			ix.arr[f.Arr] = append(ix.arr[f.Arr], f)
			moved++
			continue
		}
		w.folkArrive(f, to)
		moved++
	}
	return moved
}

// folkArrive: someone gets to where they were going.
func (w *World) folkArrive(f *Folk, to string) {
	ix := w.folkIdx()
	if f.To != "" {
		ix.live[f.At]--
		ix.incoming[f.To]--
	}
	f.At, f.To, f.Arr = to, "", 0
	ix.at[to] = append(ix.at[to], f)
	ix.live[to]++
	switch {
	case wildCamp(to):
		// explorers at their camp in the wild, for the days they'll stay
		if f.Keep == "" {
			f.Keep = f.Lodging
		}
		f.Lodging = "camp"
		f.Arr = w.folkNow() + 3 + int(hash01(fmt.Sprintf("stay:%d:%s", f.House, to))*6)
		if place, _, ok := grazingOf(to); ok && f.Keep == "nomad" {
			f.Arr = nomadMoveDay(place, w.folkNow()) // nomads: the half-year there (nomads.go)
		}
		ix.arr[f.Arr] = append(ix.arr[f.Arr], f)
	case f.Keep == "noble":
		w.nobleArrive(f) // a noble house at one of its seats (nobles.go)
	case w.Realm.S(to) == nil:
		f.Lodging = "camp" // a founding's camp
	case f.Ret != "" && to == f.Ret:
		if f.Keep != "" {
			f.Lodging = f.Keep // home from exploring, to the roof they had
		}
		f.Keep, f.Ret = "", ""
	case tradesTravelling(f.Work) || f.Ret == "" && f.Keep == "" && w.traderHouse(f):
		// travelling merchants: rooms for their days in a market town
		f.Lodging = "rooms"
		f.Arr = w.folkNow() + traderStay(f.House, to)
		ix.arr[f.Arr] = append(ix.arr[f.Arr], f)
	case f.Ret != "":
		// explorers come to a town that isn't home (for help with a birth):
		// they settle there, in rooms if they had a roof at home
		f.Lodging = "none"
		if f.Keep == "house" || f.Keep == "rooms" {
			f.Lodging = "rooms"
		}
		f.Keep, f.Ret = "", ""
	case f.Lodging == "camp":
		f.Lodging = "house"
	}
}

// roadName: the road between two places, as somewhere people are.
func roadName(from, to string) string { return "the road from " + from + " to " + to }

// onTheRoad: whether a place name is a road between places.
func onTheRoad(place string) bool {
	return len(place) > 14 && place[:14] == "the road from " || onTheSea(place) // (or at sea between ports: ships.go)
}

// roadDays: how many days it takes a household on foot and cart between
// two places of the realm (0 if either can't be found: then they're there
// at once, as before).
func (w *World) roadDays(from, to string) int {
	fx, fy, ok1 := w.realmPos(from)
	tx, ty, ok2 := w.realmPos(to)
	if !ok1 || !ok2 {
		return 0
	}
	return max(1, (abs(fx-tx)+abs(fy-ty))/5)
}

// realmPos: where a settlement or founding camp is on the realm's map.
func (w *World) realmPos(place string) (int, int, bool) {
	if s := w.Realm.S(place); s != nil {
		return s.X, s.Y, true
	}
	if site := w.siteOfCamp(place); site != nil {
		return site.X, site.Y, true
	}
	if fd := w.founding(place); fd != nil {
		return fd.X, fd.Y, true
	}
	return 0, 0, false
}

// folkRoadsDay: those on the road who get there today, arrive (a household
// living as itself on the road arrives as people: liveroad.go).
func (w *World) folkRoadsDay(day int) {
	ix := w.folkIdx()
	list := ix.arr[day]
	delete(ix.arr, day)
	for _, f := range list {
		if f.Died != 0 || f.Arr != day || f.To == "" && f.Ret == "" && !tradesTravelling(f.Work) {
			continue
		}
		if f.Live {
			continue // (liveroad.go moves them, household and all)
		}
		if f.To == "" && tradesTravelling(f.Work) && f.Ret == "" {
			w.traderMoveOn(f, day) // travelling merchants go on to the next market (livetraders.go)
			continue
		}
		if f.To == "" {
			w.folkBreakCamp(f, day) // explorers set off home (liveexplore.go)
			continue
		}
		w.folkArrive(f, f.To)
	}
}

// folkReconcile: at the day's end, a settlement's count is its people.
// Changes the realm made to a count without saying who (a plague's dead, a
// sack's, a law drawing settlers) are made real: deaths of real people, or
// arrivals from beyond the realm's roads.
func (w *World) folkReconcile(day int, rng *e.Rand) {
	r := w.Realm
	ix := w.folkIdx()
	away := w.explorersAway()
	for _, s := range r.Settlements {
		if s.Home {
			continue
		}
		diff := s.Pop - ix.live[s.Name] - ix.incoming[s.Name] - away[s.Name] // (those on the road there, and its explorers away, are its people already)
		switch {
		case diff < 0:
			cause := "hard times"
			switch {
			case s.Plague > 0:
				cause = "the sickness"
			case s.Sacked == day:
				cause = "the sack of " + s.Name
			case s.Lesson != "":
				cause = s.Lesson
			}
			for i, tries := 0, 0; i < -diff && tries < -diff*20+20; tries++ {
				f := ix.pick(s.Name, rng)
				if f == nil {
					break
				}
				if f.Live || w.crowned(f) {
					continue // living themselves (liveplace.go); a ruler or heir (royals.go)
				}
				w.folkDies(f, day, cause)
				i++
			}
		case diff > 0 && !s.Abandoned:
			from := len(w.Folk)
			for n := 0; n < diff; {
				n += w.seedHousehold(s, day, rng, diff-n)
			}
			for _, f := range w.Folk[from:] {
				if f.At != s.Name && f.Ret == s.Name {
					away[s.Name]++ // (newcomers who live with the herds: nomads.go)
				}
			}
			r.FolkArrived += diff
		}
		s.Pop = ix.live[s.Name] + ix.incoming[s.Name] + away[s.Name]
	}
}

// folkPrune: the dead leave the records, unless they're the mother or
// father of someone living (whose parentage needs them: NO PREDETERMINED
// LIFE §21) or died within the last ten years (their births stay recorded).
func (w *World) folkPrune(day int) {
	need := map[int]bool{}
	for _, f := range w.Folk {
		if f.Died == 0 {
			need[f.Parents[0]], need[f.Parents[1]] = true, true
		}
	}
	keep := w.Folk[:0]
	for _, f := range w.Folk {
		if f.Died == 0 || need[f.ID] || day-(f.Died-1) < 10*DaysPerYear {
			keep = append(keep, f)
		}
	}
	w.Folk = keep
	w.folkDirty() // once a year: rebuilt on next use
}

func stochRound(x float64, rng *e.Rand) int {
	n := int(x)
	if rng.Float() < x-float64(n) {
		n++
	}
	return n
}

func lastName(full string) string {
	for i := len(full) - 1; i >= 0; i-- {
		if full[i] == ' ' {
			return full[i+1:]
		}
	}
	return full
}

// worldCensus (WORLD BIRTH §13, §23): the world's people as SIN sees them.
func (w *World) worldCensus() string {
	r := w.Realm
	if r == nil {
		return "No realm."
	}
	day := w.dayIndex()
	w.seedFolk(day)
	byK := map[string]int{}
	expecting, camps, kids, roads, wild := 0, 0, 0, 0, 0
	lodging := map[string]int{}
	onRoad, exploring, camped := map[int]bool{}, map[int]bool{}, map[int]bool{}
	for _, f := range w.Folk {
		if f.Died != 0 {
			continue
		}
		switch s := r.S(f.At); {
		case s != nil:
			byK[s.Kingdom]++
		case wildCamp(f.At):
			wild++
			camped[f.House] = true
		case f.To != "":
			roads++
			onRoad[f.House] = true
		default:
			camps++
		}
		if f.Ret != "" && f.Keep != "nomad" && f.Keep != "noble" {
			exploring[f.House] = true
		}
		lodging[f.Lodging]++
		if f.Due != 0 {
			expecting++
		}
		if w.folkAge(f, day) < 16 {
			kids++
		}
	}
	valley := 0
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Region == "" {
			valley++ // (those living in places out in the realm are counted there)
		}
	}
	total := valley
	var ks []string
	for k, n := range byK {
		ks = append(ks, k)
		total += n
	}
	sort.Strings(ks)
	out := fmt.Sprintf("The world's people: %d living (%d in the valley, %d in founding camps, %d on the road between places, %d camped out in the wild), %d children, %d expecting.\n", total+camps+roads+wild, valley, camps, roads, wild, kids, expecting)
	out += fmt.Sprintf("Travelling now: %d households on the road, %d households camped in the wild; %d households away exploring in all.\n", len(onRoad), len(camped), len(exploring))
	out += fmt.Sprintf("Nomads: %d households living with their herds between their summer and winter grazing (nomads.go).\n", w.nomadHouseholds())
	for _, k := range ks {
		out += fmt.Sprintf("  %s: %d\n", k, byK[k])
	}
	out += fmt.Sprintf("Living in a house %d, in rooms %d, in camps %d, with no roof of their own %d.\n", lodging["house"], lodging["rooms"], lodging["camp"], lodging["none"])
	// the largest places, and how families are spread
	ix := w.folkIdx()
	var big []*Settlement
	for _, s := range r.Settlements {
		if !s.Home && !s.Abandoned {
			big = append(big, s)
		}
	}
	sort.Slice(big, func(i, j int) bool {
		return ix.live[big[i].Name] > ix.live[big[j].Name] || ix.live[big[i].Name] == ix.live[big[j].Name] && big[i].Name < big[j].Name
	})
	var parts []string
	for i, s := range big {
		if i >= 10 {
			break
		}
		parts = append(parts, fmt.Sprintf("%s %d", s.Name, ix.live[s.Name]))
	}
	out += "Largest places: " + strings.Join(parts, ", ") + ".\n"
	size := map[int]int{}
	for _, f := range w.Folk {
		if f.Died == 0 {
			size[f.House]++
		}
	}
	dist := [4]int{}
	for _, n := range size {
		dist[min(3, max(0, n-1))]++
	}
	out += fmt.Sprintf("Households: %d alone, %d of two, %d of three, %d of four or more.\n", dist[0], dist[1], dist[2], dist[3])
	out += w.landsCensus() // counted from the map (geography.go)
	bs, bc, br, bw := 0, 0, 0, 0
	for _, b := range r.Births {
		switch {
		case b.Settled:
			bs++
		case onTheRoad(b.Place):
			br++
		case wildCamp(b.Place):
			bw++
		default:
			bc++
		}
	}
	out += fmt.Sprintf("Births on record: %d in settlements, %d in founding camps, %d on the road, %d at camps in the wild.", bs, bc, br, bw)
	return out
}

// folkLeave: a family leaves a settlement for the nearest other that's
// thriving, or the realm's roads.
func (w *World) folkLeave(s *Settlement, n int) {
	if to := w.nearestThriving(s); to != nil {
		to.Pop += n
		w.folkMove(s.Name, to.Name, n)
		return
	}
	w.folkMove(s.Name, "", n)
}

// folkSettled: a founding's camp becomes a place with roofs.
func (w *World) folkSettled(place string) {
	for _, f := range w.folkIdx().living(place) {
		if f.Lodging == "camp" {
			f.Lodging = "house"
		}
	}
}

// folkMarriageable: grown, unmarried, not too old, by their own people's
// years.
func (w *World) folkMarriageable(f *Folk, day int) bool {
	a := w.folkAge(f, day)
	return f.Spouse == 0 && a >= adultAge(f.Race)+2 && a/lifespan(f.Race) <= 0.64
}

// folkFertile: of an age to bear a child, by the valley's own rule (life.go).
func (w *World) folkFertile(f *Folk, day int) bool {
	a := w.folkAge(f, day)
	return a >= adultAge(f.Race)+1 && a/lifespan(f.Race) <= 0.55
}

// folkKin: brother and sister, or parent and child.
func folkKin(a, b *Folk) bool {
	for _, p := range a.Parents {
		if p != 0 && (p == b.Parents[0] || p == b.Parents[1] || p == b.ID) {
			return true
		}
	}
	return b.Parents[0] == a.ID || b.Parents[1] == a.ID
}

// folkBirthGap: days after a birth before a mother of the records conceives
// again (a year and a half, as nursing mothers mostly did).
const folkBirthGap = DaysPerYear * 3 / 2

// folkCampsDay: the families out in a founding's camp have children too,
// at the realm's own base rate (WORLD BIRTH §4, §7): married women of an
// age to, among the settlers.
func (w *World) folkCampsDay(day int, rng *e.Rand) {
	if w.Realm == nil {
		return
	}
	ix := w.folkIdx()
	const birthBase = 0.035 / DaysPerYear
	for _, fd := range w.Realm.Foundings {
		if fd.Fate != "" {
			continue
		}
		people := ix.living(fd.Name)
		if len(people) == 0 {
			continue
		}
		want := stochRound(birthBase*float64(len(people)), rng)
		for tries := 0; want > 0 && tries < 40; tries++ {
			f := people[rng.Intn(len(people))]
			if !f.Fem || f.Spouse == 0 || f.Due != 0 || f.Live || !w.folkFertile(f, day) || f.Last != 0 && day-(f.Last-1) < folkBirthGap {
				continue
			}
			f.Due = day + 8
			ix.due[f.Due] = append(ix.due[f.Due], f)
			want--
		}
	}
}
