package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The people in a town's streets (LIFE §22, §38). The realm counts a
// town's people rather than naming each of them, so the folk you pass are
// the town's people as it counts them: as many about as its size and the
// hour would put there (busy at midday, a few late walkers at night), of
// the peoples the world holds, going between the market, the well, the
// inn and their own doors. They aren't kept from one visit to the next.
// Stop one and ask, and they'll tell you what's true of their town: its
// news, what's dear at the market, the games, who governs, where things
// are.

// townFolkState: one of them, walking.
type townFolkState struct {
	r     *e.Rand
	wait  float64 // seconds to stand where they are
	asked int     // the day you last asked them something
	who   int     // the townsperson they are (world_folk.go), 0 if none
}

// folkBand: how busy the streets are at this hour (0 night, 1 evening,
// 2 day).
func (w *World) folkBand() int {
	h := w.Hour()
	switch {
	case h >= 7 && h < 19:
		return 2
	case h >= 5 && h < 22:
		return 1
	}
	return 0
}

// peopleTheTown: as many folk as are about, out in the streets.
func (w *World) peopleTheTown(m *Map, s *Settlement) {
	w.townFolk = nil
	w.folkMap = m
	w.folkBandNow = w.folkBand()
	n := map[string]int{"hamlet": 4, "village": 7, "town": 12, "city": 18, "camp": 5}[s.Kind]
	n = []int{max(1, n/6), max(2, n/2), n}[w.folkBandNow]
	if s.Plague > 0 {
		n = max(1, n/3) // the sick keep in, and the well keep away
	}
	r := e.NewRand(w.Seed ^ uint64(hash01(fmt.Sprintf("folk:%s:%d:%d", s.Name, w.dayIndex(), w.folkBandNow))*(1<<50)) ^ 0xf01c)
	spots := townStreetTiles(m)
	if len(spots) == 0 {
		return
	}
	// the town's own people, as many as are out at this hour: by day
	// children too; at night only the grown (WORLD BIRTH §17, §2)
	day := w.dayIndex()
	var pool []*Folk
	for _, f := range w.folkIdx().living(s.Name) {
		if f.Live {
			continue // living in the world as themselves (liveplace.go)
		}
		if w.folkBandNow == 2 || w.folkAge(f, day) >= adultAge(f.Race) {
			pool = append(pool, f)
		}
	}
	for i := 0; i < n && len(pool) > 0; i++ {
		k := r.Intn(len(pool))
		f := pool[k]
		pool[k] = pool[len(pool)-1]
		pool = pool[:len(pool)-1]
		l := w.folkLook(f, day)
		if w.folkBandNow == 0 || w.Weather.Rain > 0.3 {
			l.Cape, l.CapeC = true, []uint32{0x3a3a42, 0x4a3a2a, 0x2e3a4c}[r.Intn(3)]
		}
		sp := spots[r.Intn(len(spots))]
		x, y := tileCenter(sp.X, sp.Y)
		a := &Actor{ID: -1 - i, Kind: KNPC, Name: f.Name, Map: m, X: x, Y: y, Dir: r.Intn(4), Sheet: NewSheet(l), Anim: AnIdle}
		a.folk = &townFolkState{r: e.NewRand(uint64(r.Intn(1<<30)) + 1), wait: r.Float() * 6, who: f.ID}
		w.townFolk = append(w.townFolk, a)
	}
	if len(w.townFolk) > 0 {
		return
	}
	for i := 0; i < n; i++ { // a place whose people aren't kept (an older save)
		race := w.cond().newcomerRace(r)
		skins := RaceSkins(race)
		if len(skins) == 0 {
			race, skins = Human, RaceSkins(Human)
		}
		elder := r.Chance(0.15)
		l := Look{Race: race, Build: r.Intn(4), Height: r.Intn(3), Skin: skins[r.Intn(len(skins))], Hair: r.Intn(int(NumHair)),
			HairC: HairColors[r.Intn(len(HairColors))], Eye: EyeColors[r.Intn(len(EyeColors))], Top: []int{TopTunic, TopVest, TopDress, TopJerkin}[r.Intn(4)],
			C1: ClothColors[r.Intn(len(ClothColors))], C2: ClothColors[r.Intn(len(ClothColors))], Pants: 0x4a3a2e, Boots: 0x2e2220, Elder: elder}
		if elder {
			l.HairC = 0x9a9a9e
		}
		if w.folkBandNow == 0 || w.Weather.Rain > 0.3 {
			l.Cape, l.CapeC = true, []uint32{0x3a3a42, 0x4a3a2a, 0x2e3a4c}[r.Intn(3)]
		}
		sp := spots[r.Intn(len(spots))]
		x, y := tileCenter(sp.X, sp.Y)
		a := &Actor{ID: -1 - i, Kind: KNPC, Name: folkName(l), Map: m, X: x, Y: y, Dir: r.Intn(4), Sheet: NewSheet(l), Anim: AnIdle}
		a.folk = &townFolkState{r: e.NewRand(uint64(r.Intn(1<<30)) + 1), wait: r.Float() * 6}
		w.townFolk = append(w.townFolk, a)
	}
}

func folkName(l Look) string {
	switch {
	case l.Elder:
		return "an old townsperson"
	case l.Top == TopDress:
		return "a townswoman"
	}
	return "a townsman"
}

// townStreetTiles: where people walk: the paved ground.
func townStreetTiles(m *Map) []pt {
	var out []pt
	for y := 1; y < m.H-1; y++ {
		for x := 1; x < m.W-1; x++ {
			t := m.At(x, y)
			if (t == TCobble || t == TDirt) && m.Walkable(x, y) && m.Height[y*m.W+x] == 0 {
				out = append(out, pt{x, y})
			}
		}
	}
	return out
}

// folkTick: the townsfolk go about their business.
func (w *World) folkTick(dt float64) {
	m := w.streetsMap()
	if m == nil {
		return
	}
	s := w.Realm.S(m.Town)
	if lp := w.livePlace(m.Town); s == nil && lp != nil {
		s = &lp.Facts.S // a founding's camp: its settlers about the clearing
	}
	if s != nil && (w.folkBand() != w.folkBandNow || w.folkMap != m) {
		w.peopleTheTown(m, s) // the hour's changed who's out (or you've come out into them)
	}
	var spots []pt
	for _, a := range w.townFolk {
		f := a.folk
		a.AnimT += dt
		if len(a.Path) == 0 {
			a.Moving = false
			if f.wait > 0 {
				f.wait -= dt
				continue
			}
			if spots == nil {
				spots = townStreetTiles(m)
			}
			if len(spots) == 0 {
				continue
			}
			g := spots[f.r.Intn(len(spots))]
			sx, sy := a.TileXY()
			a.Path = w.FindPath(a, m, sx, sy, g.X, g.Y, nil)
			f.wait = 2 + f.r.Float()*10
			continue
		}
		nx, ny := tileCenter(a.Path[0].X, a.Path[0].Y)
		dx, dy := nx-a.X, ny-a.Y
		d := math.Hypot(dx, dy)
		step := 52 * dt
		if d <= step {
			a.X, a.Y = nx, ny
			a.Path = a.Path[1:]
			a.stride += d
		} else {
			a.X += dx / d * step
			a.Y += dy / d * step
			a.stride += step
		}
		a.Moving = true
		if math.Abs(dx) > math.Abs(dy) {
			if dx > 0 {
				a.Dir = DirRight
			} else {
				a.Dir = DirLeft
			}
		} else if dy > 0 {
			a.Dir = DirDown
		} else {
			a.Dir = DirUp
		}
	}
}

// actorsFor: the people on a map (a town's are its own, with you).
func (w *World) actorsFor(m *Map) []*Actor {
	if m != nil && m.Transient {
		out := make([]*Actor, 0, len(w.townFolk)+1)
		if w.Player != nil && w.Player.Map == m {
			out = append(out, w.Player)
		}
		return append(out, w.townFolk...)
	}
	if m != nil && m == w.folkMap && len(w.townFolk) > 0 {
		// a live place: the people living there, and its other people out
		// in the streets
		out := make([]*Actor, 0, len(w.Actors)+len(w.townFolk))
		out = append(out, w.Actors...)
		return append(out, w.townFolk...)
	}
	return w.Actors
}

// nearestFolk: someone in the street close enough to ask.
func (w *World) nearestFolk(a *Actor) *Actor {
	var best *Actor
	bd := 1.6 * TS
	for _, f := range w.townFolk {
		if d := dist(a.X, a.Y, f.X, f.Y); d < bd {
			best, bd = f, d
		}
	}
	return best
}

// AskFolk: what they'll tell you, all of it true of their town.
func (w *World) AskFolk(a, f *Actor) string {
	s := w.townHere()
	if s == nil || f.folk == nil {
		return ""
	}
	f.Path = nil
	f.Moving = false
	f.folk.wait = 4
	f.FaceToward(a.X, a.Y)
	day := w.dayIndex() + 1
	if f.folk.asked == day {
		return fmt.Sprintf("%s has told you all they know, and goes on their way.", capFirst(f.Name))
	}
	f.folk.asked = day
	k := w.Realm.K(s.Kingdom)
	says := []string{"\"" + w.cultureOf(s.Kingdom).Greet + "\""} // as they greet a stranger there
	if fk := w.folkIdx().byID[f.folk.who]; f.folk.who != 0 && fk != nil {
		says = append(says, w.folkIntro(fk))
	}
	// the news, as it's reached them
	for i := len(w.Realm.News) - 1; i >= 0 && len(says) < 1; i-- {
		if nw := w.Realm.News[i]; nw.Where == s.Name && nw.Day <= w.Day() && w.Day()-nw.Day < 2*DaysPerYear/4 {
			says = append(says, "\"Have you heard? "+nw.Text+"\"")
		}
	}
	// the market
	if mk := w.econ().Markets[s.Name]; mk != nil {
		dear, most := "", 0
		for g, d := range mk.Dear {
			if d > most || d == most && g < dear {
				dear, most = g, d
			}
		}
		if dear != "" {
			says = append(says, fmt.Sprintf("\"%s's dear this month; nobody can get enough of it.\"", strings.Title(dear)))
		}
	}
	// who governs
	switch {
	case s.Free:
		says = append(says, "\"We govern ourselves here, and answer to no crown.\"")
	case s.Charter:
		says = append(says, "\"We elect our own mayor, by the charter.\"")
	case s.Governor != "":
		says = append(says, fmt.Sprintf("\"%s governs us for the crown.\"", s.Governor))
	case k != nil && k.Capital == s.Name:
		says = append(says, fmt.Sprintf("\"The court's here: %s holds it.\"", k.Ruler))
	}
	// the games
	if l := arenaLine(s, k); l != "" {
		switch {
		case k != nil && k.Arena == ArenaCruel:
			says = append(says, "\"Don't go asking about the pits. It's not talked of here.\"")
		case k != nil && k.Arena == ArenaForbidden:
			says = append(says, "\"Fighting for sport? Not here: it's forbidden.\"")
		default:
			says = append(says, "\"Our ground's "+l+". You'll find it past the houses, to the south.\"")
		}
	}
	if s.Plague > 0 {
		says = append(says, "\"There's sickness in the town. Keep your distance.\"")
	}
	if len(says) == 0 {
		says = append(says, "\"The inn's along the main street, by the road in. Everything else is round the square.\"")
	}
	pick := says[int(hash01(fmt.Sprintf("ask:%s:%d:%d", s.Name, f.ID, day))*float64(len(says)))%len(says)]
	return capFirst(f.Name) + ": " + pick
}

// folkLook: how a townsperson looks, the same every time: from who they
// are (their people, sex and age), not drawn afresh each visit.
func (w *World) folkLook(f *Folk, day int) Look {
	r := e.NewRand(uint64(f.ID)*7919 + 3)
	race := f.Race
	skins := RaceSkins(race)
	if len(skins) == 0 {
		race, skins = Human, RaceSkins(Human)
	}
	age := w.folkAge(f, day)
	top := []int{TopTunic, TopVest, TopJerkin}[r.Intn(3)]
	if f.Fem {
		top = TopDress
	}
	l := Look{Race: race, Build: r.Intn(4), Height: r.Intn(3), Skin: skins[r.Intn(len(skins))], Hair: r.Intn(int(NumHair)),
		HairC: HairColors[r.Intn(len(HairColors))], Eye: EyeColors[r.Intn(len(EyeColors))], Top: top,
		C1: ClothColors[r.Intn(len(ClothColors))], C2: ClothColors[r.Intn(len(ClothColors))], Pants: 0x4a3a2e, Boots: 0x2e2220}
	switch {
	case age < adultAge(race):
		l.Child = true
		l.Grow = 1 + int(3*age/adultAge(race))
		if l.Grow > 3 {
			l.Grow = 3
		}
	case age/lifespan(race) > 0.68:
		l.Elder, l.HairC = true, 0x9a9a9e
	}
	return w.cultureOf(w.folkKingdom(f)).dressFor(l, r) // dressed in their kingdom's way (culture.go)
}

// folkKingdom: the kingdom someone of the records lives in (or is going
// to, or founding a place for).
func (w *World) folkKingdom(f *Folk) string {
	for _, place := range []string{f.At, f.To, f.Ret} {
		if s := w.Realm.S(place); s != nil {
			return s.Kingdom
		}
		if fd := w.founding(place); fd != nil {
			return fd.Kingdom
		}
	}
	return ""
}

// folkIntro: who a townsperson is, in their own words, true of the record.
func (w *World) folkIntro(f *Folk) string {
	day := w.dayIndex()
	if w.folkAge(f, day) < adultAge(f.Race) {
		return fmt.Sprintf("\"I'm %s.\" A child, out on some errand of their own.", firstName(f.Name))
	}
	work := f.Work
	switch work {
	case "", "none":
		work = "out of work just now"
	default:
		work = "a " + work
	}
	home := map[string]string{"house": "we've a house", "rooms": "we take rooms", "camp": "we're camped", "none": "we've no roof of our own"}[f.Lodging]
	if home == "" {
		home = "we live"
	}
	kids, wed := 0, f.Spouse != 0
	for _, o := range w.folkIdx().living(f.At) {
		if o.House == f.House && o != f && w.folkAge(o, day) < adultAge(o.Race) {
			kids++
		}
	}
	family := "on my own"
	switch {
	case wed && kids > 0:
		family = fmt.Sprintf("with my %s and %d children", map[bool]string{true: "husband", false: "wife"}[f.Fem], kids)
	case wed:
		family = "with my " + map[bool]string{true: "husband", false: "wife"}[f.Fem]
	case kids > 0:
		family = fmt.Sprintf("with my %d children", kids)
	}
	return fmt.Sprintf("\"I'm %s, %s; %s here, %s.\"", f.Name, work, home, family)
}
