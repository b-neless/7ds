package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Families who explore (WORLD BIRTH §10, §7, §24). A few households in the
// towns live by exploring: now and then they set out for one of the places
// the histories speak of out in the wild (a ruin, a strange formation), on
// the road the days it takes, camp there some days, and come home along the
// road again. A child due meanwhile is born where they are: on the road, or
// at their camp in the wild, far from any town. Lived in, the camp is made
// a place like any other (their tent and fire, the country round it), and
// they go home when they break camp.

// wildCamp: whether a place is an explorers' camp in the wild.
func wildCamp(place string) bool { return strings.HasPrefix(place, "the camp at ") }

// siteOfCamp: the site an explorers' camp is at.
func (w *World) siteOfCamp(place string) *Site {
	if !wildCamp(place) || w.Realm == nil {
		return nil
	}
	if _, _, ok := grazingOf(place); ok {
		return w.pastureSite(place) // a nomads' grazing (nomads.go)
	}
	name := strings.TrimPrefix(place, "the camp at ")
	for _, s := range w.sites() {
		if s.Name == name {
			return s
		}
	}
	return nil
}

// folkExploreDay: households who live by exploring set out now and then for
// a site within reach of home; and a family at their camp with a child due
// any day may make for the nearest town, where there's help, if they can
// get there in time (and settle there: WORLD BIRTH §10).
func (w *World) folkExploreDay(day int) {
	ix := w.folkIdx()
	var atCamps []*Folk
	for _, st := range w.sites() {
		atCamps = append(atCamps, ix.living("the camp at "+st.Name)...)
	}
	for _, f := range atCamps {
		if f.Died != 0 || f.Live || !f.Fem || f.Due == 0 || f.Due-day > 2 || !wildCamp(f.At) || f.To != "" {
			continue
		}
		st := w.siteOfCamp(f.At)
		if st == nil || hash01(fmt.Sprintf("hurry:%d:%d", f.ID, f.Due)) > 0.5 {
			continue // (or they stay, and have the child at the camp)
		}
		town, bd := "", 1<<30
		for _, s := range w.Realm.Settlements {
			if d := abs(s.X-st.X) + abs(s.Y-st.Y); !s.Home && !s.Abandoned && d < bd {
				town, bd = s.Name, d
			}
		}
		if town == "" || town == f.Ret || w.roadDays(f.At, town) >= f.Due-day {
			continue // home's nearest anyway (they'll go when they break camp), or too far to get there in time
		}
		var hh []*Folk
		for _, g := range ix.living(f.At) {
			if g.House == f.House {
				g.Arr = 0
				hh = append(hh, g)
			}
		}
		w.folkMoveHousehold(hh, town)
	}
	if day%4 != 0 {
		return // (households are asked about setting out every fourth day, at four times the day's chance)
	}
	for _, s := range w.Realm.Settlements {
		if s.Home || s.Abandoned || s.Kind != "town" && s.Kind != "city" {
			continue
		}
		seen := map[int]bool{}
		var houses []int // (in a fixed order: the same world sends the same people)
		for _, f := range ix.at[s.Name] {
			if f.Work == "adventurer" && !seen[f.House] && f.here(s.Name) {
				seen[f.House] = true
				// (most days, most don't: asked first, before the household's looked at)
				if hash01(fmt.Sprintf("setout:%d:%d", f.House, day)) < 4.0/DaysPerYear {
					houses = append(houses, f.House)
				}
			}
		}
		sort.Ints(houses)
		for _, house := range houses {
			hh := w.folkHousehold(s.Name, house)
			if !w.setsOut(hh, day) {
				continue
			}
			if st := w.siteFor(s, house, day); st != nil {
				w.folkSetOut(hh, s.Name, st)
			}
		}
	}
}

// setsOut: whether a household who lives by exploring can set out, on a day
// it's minded to (about once a year): not with a child days old or anyone
// already away; with a child due before they'd be home, some put it off.
func (w *World) setsOut(hh []*Folk, day int) bool {
	if len(hh) == 0 {
		return false
	}
	lead, due := false, false
	for _, f := range hh {
		if f.To != "" || f.Ret != "" || f.Born > day-5 {
			return false
		}
		lead = lead || f.Work == "adventurer"
		due = due || f.Due != 0 && f.Due-day < 14
	}
	if due && hash01(fmt.Sprintf("putoff:%d:%d", hh[0].House, day)) < 0.5 {
		return false // a child due before they'd be home: some put it off, some go anyway
	}
	return lead
}

// siteFor: where an exploring household from a place goes this time: one of
// the sites within reach (the nearer the likelier).
func (w *World) siteFor(s *Settlement, house, day int) *Site {
	var best *Site
	bs := 1e9
	for _, st := range w.sites() {
		d := float64(abs(st.X-s.X) + abs(st.Y-s.Y))
		if d > 25 {
			continue
		}
		if sc := d + hash01(fmt.Sprintf("site:%d:%d:%s", house, day, st.Name))*12; sc < bs {
			best, bs = st, sc
		}
	}
	return best
}

// folkSetOut: a household sets out from home for its camp at a site.
func (w *World) folkSetOut(hh []*Folk, home string, st *Site) {
	for _, f := range hh {
		f.Ret = home
	}
	w.folkMoveHousehold(hh, "the camp at "+st.Name)
}

// liveExploreDay: a household living as itself who lives by exploring sets
// out as the others do: their house in the town kept for them, their days
// on the road and at the camp lived, and home again. If you're one of them
// and still a child you go with them; grown, you stay.
func (w *World) liveExploreDay() {
	day := w.dayIndex()
	p := w.Player
	for _, lp := range append([]*LivePlace(nil), w.Live...) {
		s := w.Realm.S(lp.Name)
		if s == nil || s.Kind != "town" && s.Kind != "city" {
			continue
		}
		for _, h := range append([]*LiveHome(nil), lp.Homes...) {
			hh := w.folkHousehold(lp.Name, h.House)
			if hash01(fmt.Sprintf("setout:%d:%d", h.House, day)) >= 1.0/DaysPerYear || !w.setsOut(hh, day) {
				continue
			}
			mine := false
			for _, f := range hh {
				mine = mine || p != nil && f.ID == p.ID
			}
			if mine && (w.stageOf(p) >= StageAdult || w.livePlaceOf(p.Map) != lp) {
				continue
			}
			if st := w.siteFor(s, h.House, day); st != nil {
				w.liveSetOut(lp, h, st)
			}
		}
	}
}

// liveSetOut: a household living as itself sets out from its town for its
// camp at a site: on the road (or there, if it's close), you with them if
// you're theirs and with them.
func (w *World) liveSetOut(lp *LivePlace, h *LiveHome, st *Site) {
	hh := w.folkHousehold(lp.Name, h.House)
	if len(hh) == 0 {
		return
	}
	w.folkSetOut(hh, lp.Name, st)
	w.relocateLive(lp, h, hh[0].At)
}

// folkBreakCamp: explorers whose days at their camp are up set off home
// (anyone born at the camp with them).
func (w *World) folkBreakCamp(f *Folk, day int) {
	if f.Ret == "" {
		return
	}
	if f.Keep == "nomad" {
		w.nomadMoveOn(f, day) // nomads go on to their other grazing (nomads.go)
		return
	}
	if f.Keep == "noble" {
		w.nobleMoveOn(f, day) // a great house to its other seat (nobles.go)
		return
	}
	var hh []*Folk
	for _, g := range w.folkIdx().living(f.At) {
		if g.House == f.House {
			hh = append(hh, g)
		}
	}
	home := f.Ret
	if s := w.Realm.S(home); s == nil || s.Abandoned {
		// home's gone while they were away: the nearest place still lived in
		home = ""
		if st := w.siteOfCamp(f.At); st != nil {
			bd := 1 << 30
			for _, s := range w.Realm.Settlements {
				if d := abs(s.X-st.X) + abs(s.Y-st.Y); !s.Home && !s.Abandoned && d < bd {
					home, bd = s.Name, d
				}
			}
		}
	}
	for _, g := range hh {
		g.Arr = 0 // (one move for the household)
		g.Ret = home
		if g.Keep == "" {
			g.Keep = f.Keep
		}
	}
	w.folkMoveHousehold(hh, home)
}

// wildFacts: an explorers' camp in the wild, as a place: the country at the
// site, and the home they'll go back to.
func (w *World) wildFacts(camp string, f *Folk) *TownFacts {
	st := w.siteOfCamp(camp)
	k := ""
	if s := w.Realm.S(f.Ret); s != nil {
		k = s.Kingdom
	}
	tf := &TownFacts{S: Settlement{Name: camp, Kind: "wild", Kingdom: k}, From: f.Ret, To: f.Ret}
	if st != nil {
		tf.S.X, tf.S.Y = st.X, st.Y
		tf.S.Biome = int(w.Realm.at(st.X, st.Y))
	}
	if kk := w.Realm.K(k); kk != nil {
		tf.KName, tf.KColor = kk.Name, kk.Color
	}
	return tf
}

// explorersAway: how many of each place's people are out exploring (on the
// road there, at their camp, or not yet on the road home), counted as its
// people still.
func (w *World) explorersAway() map[string]int {
	out := map[string]int{}
	ix := w.folkIdx()
	for place := range ix.at {
		if !onTheRoad(place) && !wildCamp(place) {
			continue // (explorers away are on the roads or at their camps)
		}
		for _, f := range ix.living(place) {
			if f.Died == 0 && f.Ret != "" && f.At != f.Ret && (f.To == "" || wildCamp(f.To)) {
				out[f.Ret]++ // (on the road home, or to another town, they're counted there)
			}
		}
	}
	return out
}

// siteSetPiece: what explorers camp by, across the top of their camp's
// country: the lake's shore, the ash-cone's black slopes, the peaks' cliffs,
// the old watchtower's burnt ring, or the Hollowed land's still stones.
func (w *World) siteSetPiece(m *Map, st *Site, r *e.Rand) {
	if st == nil || st.Kind == "pasture" {
		return // (a nomads' grazing has its pen and tents: nomads.go)
	}
	W := m.W
	rock := func(x, y int, name string) {
		if !m.In(x, y) || w.objAtTile(m, x, y) != nil || !m.Walkable(x, y) {
			return
		}
		o := w.put(m, ORock, x, y, 1, 1, single(PaintRock(uint32(x*3+y*7), 0, false), 16, 25))
		o.Name = name
	}
	switch {
	case strings.Contains(st.Name, "lake"):
		for x := 0; x < W; x++ {
			edge := 6 + int(math.Round(math.Sin(float64(x)/5)*1.3))
			m.Fill(x, 0, 1, edge-1, TDeep)
			m.Fill(x, edge-1, 1, 2, TWater)
			m.Fill(x, edge+1, 1, 1, TSand)
		}
	case strings.Contains(st.Name, "ash"):
		for x := 0; x < W; x++ {
			top := 5 + int(math.Round(math.Sin(float64(x)/6)*1.5))
			m.Fill(x, 0, 1, top, TBurnt)
			if r.Chance(0.25) {
				rock(x, top-1-r.Intn(3), "Black glass")
			}
		}
	case strings.Contains(st.Name, "peaks"):
		for x := 0; x < W; x++ {
			top := 3 + int(math.Round(math.Sin(float64(x)/4)*1.2))
			m.Fill(x, 0, 1, top, TCliff)
			m.Fill(x, top, 1, 2, TIce)
			if r.Chance(0.3) {
				rock(x, top+2, "Fallen stone")
			}
		}
	case st.Kind == "ruin":
		cx := W/2 + 8
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			rock(cx+int(math.Round(math.Cos(a)*4)), 5+int(math.Round(math.Sin(a)*3)), "Burnt stone")
		}
		o := w.put(m, ORuin, cx-1, 4, 3, 1, nativeArt(24, 50, PaintRuinTower()))
		o.Name = capFirst(st.Name)
	default:
		// stones that stand oddly still, and the ground bare round them
		cx := W/2 + 6
		m.Fill(cx-4, 2, 9, 6, TBurnt)
		for i := 0; i < 5; i++ {
			rock(cx-3+i*2, 3+i%2*2, "A stone, very still")
		}
	}
	mk := w.put(m, OProp, W/2+3, 9, 1, 1, cairnArt())
	mk.Name = capFirst(st.Name)
}
