package game

import (
	"fmt"
	"math"
	"sort"
)

// Neighbours (WORLD BIRTH §17, §16, §2). Out in the realm the people of your
// place are the real people of its records, walking its streets. Those you
// come to know step out of the records as themselves, household and all:
// someone you stop and talk to, and, while you're small, the families of
// the children near your age, whom a child gets to know playing in the
// street. The house in the street that's theirs, until then only a house
// front, is a real house from then on, with their things in it, kept.

// meetHousehold: a household of a live place becomes real people, in the
// house in the street that's theirs (nil if they can't: not living here,
// already real, away, or nowhere for them).
func (w *World) meetHousehold(lp *LivePlace, house int) *LiveHome {
	for _, h := range lp.Homes {
		if h.House == house {
			return nil
		}
	}
	m := w.liveMap(lp)
	if m == nil || lp.Facts == nil || w.Realm.S(lp.Name) == nil {
		return nil
	}
	hh := w.folkHousehold(lp.Name, house)
	if len(hh) == 0 {
		return nil
	}
	for _, f := range hh {
		if f.Live || f.To != "" {
			return nil
		}
	}
	_, h := w.activate(lp.Name, house)
	return h
}

// addLiveHome: a household's home put into a live place as it stands (its
// streets already walked, its people about): in a town, the house front
// in the street that's theirs made a real house (or a corner of the street
// if they've no roof); at a camp, the next of its tents; on the road or at
// a camp in the wild, their pitch by the fire. Laid out again the same way
// whenever the place is.
func (w *World) addLiveHome(lp *LivePlace, m *Map, h *LiveHome) {
	switch kind := lp.Facts.S.Kind; {
	case w.Realm.S(lp.Name) != nil && kind != "road" && kind != "wild":
		if h.Lodging == "house" || h.Lodging == "rooms" {
			if fi := w.facadeFor(m, h.House); fi >= 0 {
				fb := m.Facades[fi]
				h.X, h.Y, h.W, h.H, h.Facade = fb.X, fb.Y, fb.W, fb.H, true
				if w.intoFacade(m, h) == nil {
					h.Lodging, h.Name, h.Facade = "none", "", false
				}
			} else {
				h.Lodging, h.Name = "none", "" // no house free for them: they live as they can
			}
		}
	case kind == "camp":
		// the next tent round the fire is theirs
		n := lp.Facts.Tents
		i := len(lp.Homes) - 1
		if i < n {
			tx, ty := campRing(m.W/2, m.H/2, i, n)
			for _, o := range m.Objects {
				if o.Kind == OTent && o.TX == tx && o.TY == ty {
					o.Name, o.Var = "The "+lastNameOf(h)+"s' tent", h.House
				}
			}
			h.X, h.Y = tx-1, ty+1
		}
	default:
		// by the fire, below the others
		sx, sy := int(m.townSpawn[0])/TS, int(m.townSpawn[1])/TS
		h.X, h.Y = sx-5, sy+1+len(lp.Homes)
	}
	w.furnishLiveHome(lp, m, h)
}

// facadeFor: which of the street's house fronts is a household's (one of
// the plain houses nobody real lives in yet; the same one for the same
// household).
func (w *World) facadeFor(m *Map, house int) int {
	best, bs := -1, 2.0
	for i, b := range m.Facades {
		if b.Kind != BHouse || b.Name != "A house" || b.W < 6 || b.H < 6 {
			continue
		}
		if sc := hash01(fmt.Sprintf("home:%d:%d:%d", house, b.X, b.Y)); sc < bs {
			best, bs = i, sc
		}
	}
	return best
}

// intoFacade: the house front at a home's place made a real house, its
// outside as it was (laid out again the same way each time the place is).
func (w *World) intoFacade(m *Map, h *LiveHome) *Building {
	fi := -1
	for i, b := range m.Facades {
		if b.X == h.X && b.Y == h.Y && b.W == h.W && b.H == h.H {
			fi = i
		}
	}
	if fi < 0 {
		return nil
	}
	fb := m.Facades[fi]
	m.Facades = append(m.Facades[:fi], m.Facades[fi+1:]...)
	for i := range m.facAt {
		m.facAt[i] = -1
	}
	for i, b := range m.Facades {
		for yy := b.Y; yy < b.Y+b.H; yy++ {
			for xx := b.X; xx < b.X+b.W; xx++ {
				m.facAt[yy*m.W+xx] = int16(i)
			}
		}
	}
	st := fb.Style
	st.Inner, st.InnerC = 4, 0xece2c8
	if h.Means == 0 {
		st.Inner, st.InnerC = 2, 0xd4cec2 // bare whitewash
	}
	st.Seed = uint32(h.House)
	return w.addBuilding(m, h.Name, BHouse, fb.X, fb.Y, fb.W, fb.H, fb.Doors, fb.Windows, nil, st)
}

// meetFolk: you stop and talk to someone in the street of a place you
// live in, and they and theirs are real people to you from then on (they
// stand where the passer-by stood).
func (w *World) meetFolk(walker *Actor) *Actor {
	if walker == nil || walker.folk == nil || walker.folk.who == 0 {
		return nil
	}
	lp := w.livePlaceOf(walker.Map)
	f := w.folkIdx().byID[walker.folk.who]
	if lp == nil || f == nil || f.At != lp.Name || f.Died != 0 {
		return nil
	}
	if w.meetHousehold(lp, f.House) == nil {
		return nil
	}
	a := w.actorByID(f.ID)
	if a == nil {
		return nil
	}
	w.StandUp(a)
	a.Sleeping = false
	a.NPC.Act, a.Path = nil, nil
	w.Teleport(a, walker.Map, walker.X, walker.Y)
	a.FaceToward(w.Player.X, w.Player.Y)
	for i, x := range w.townFolk {
		if x == walker {
			w.townFolk = append(w.townFolk[:i], w.townFolk[i+1:]...)
			break
		}
	}
	return a
}

// playmatesDay: a child living out in the realm gets to know the children
// of their own street near their age, and so their families: a household
// a day, until there are a couple to play with.
func (w *World) playmatesDay() {
	p := w.Player
	if p == nil || !bornInWorld(p) || p.Removed {
		return
	}
	st := w.stageOf(p)
	if st < StageToddler || st >= StageAdult {
		return
	}
	lp := w.familyPlace(p)
	if lp == nil || w.Realm.S(lp.Name) == nil || w.livePlaceOf(p.Map) != lp {
		return
	}
	day := w.dayIndex()
	me := w.ageYears(p) / growScale(p)
	near := func(f *Folk) bool {
		return math.Abs(w.folkAge(f, day)/(adultAge(f.Race)/16)-me) <= 2.5 && w.folkAge(f, day) < adultAge(f.Race)
	}
	mine := 0
	if ph := w.folkIdx().byID[p.ID]; ph != nil {
		mine = ph.House
	} else if mo := w.actorByID(p.P.Parents[0]); mo != nil && mo.NPC != nil {
		mine = mo.NPC.House // (your own record isn't kept till your first day's end)
	}
	friends := 0
	for _, h := range lp.Homes {
		if h.House == mine {
			continue
		}
		for _, f := range w.folkHousehold(lp.Name, h.House) {
			if near(f) {
				friends++
				break
			}
		}
	}
	if friends >= 2 {
		return
	}
	var kids []*Folk
	for _, f := range w.folkIdx().living(lp.Name) {
		if !f.Live && f.To == "" && f.House != mine && near(f) && (f.Lodging == "house" || f.Lodging == "rooms") {
			kids = append(kids, f)
		}
	}
	sort.Slice(kids, func(i, j int) bool {
		di := math.Abs(w.folkAge(kids[i], day)/(adultAge(kids[i].Race)/16) - me)
		dj := math.Abs(w.folkAge(kids[j], day)/(adultAge(kids[j].Race)/16) - me)
		if di != dj {
			return di < dj
		}
		return kids[i].ID < kids[j].ID
	})
	for _, f := range kids {
		if h := w.meetHousehold(lp, f.House); h != nil {
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s got to know the %s children in the street.", p.Name, h.Family), p.ID)
			return
		}
	}
}
