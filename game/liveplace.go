package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Lives lived out in the realm (WORLD BIRTH §3, §5, §6, §17, §21, §27-29).
//
// The realm's people are kept as records (world_folk.go): named, aged, in
// households, married, at work, in a house, in rooms, or with no roof of
// their own. When a life is lived among them (you're born there), their
// place is made walkable and kept:
//
//   - the place is laid out from the facts the realm holds of it that day
//     (its size, wealth, market, custom: townwalk.go), and keeps those
//     facts, so it's laid out the same on every loading, with what's
//     changed in it since restored over it;
//   - the household you're born into steps out of the records into the
//     world as people: the same people, with the same names, ages,
//     parents and marriages, living as they were living: in their own
//     house, in the rooms they rent, or in the corner of the streets where
//     they keep their things if they have no roof at all. Nothing is given
//     them for your sake: what's in the house follows from how many they
//     are and their means, and their coin from their work;
//   - from then on they live there a day at a time like anyone: sleep,
//     eat what's in the house or what they buy at the market or the inn,
//     go out to their work (the fields beyond the gate, a workshop, the
//     inn's kitchen), come home with their pay, mind the children;
//   - the realm still counts them among the place's people, and they're
//     no longer lived by its records (they live themselves): their deaths,
//     marriages and births are the world's own.
//
// The rest of the place's people walk its streets as they do for a
// visitor (townfolk.go).

// LivePlace: a place out in the realm someone's life is lived in.
type LivePlace struct {
	Name   string
	Facts  *TownFacts // what it's laid out from, as it stood when first lived in
	Day    int        // the day it was first lived in
	Homes  []*LiveHome
	Rooms  []*LiveRoom  `json:",omitempty"` // the insides people go into (workplaces, the inn, the fields)
	Graves []*LiveGrave `json:",omitempty"` // its dead, where they lie (liveburial.go)
}

// LiveHome: a household's home in a live place.
type LiveHome struct {
	House   int    // the household (Folk.House)
	Lodging string // house, rooms, none
	Name    string `json:",omitempty"` // its building ("" without one)
	X, Y    int    // where it stands, or where they keep their things
	W, H    int    `json:",omitempty"`
	// what it holds, settled when it was first lived in: who sleeps where,
	// and how well off they were
	Couple  bool   `json:",omitempty"`
	Single  int    `json:",omitempty"` // single beds (or bedrolls)
	Small   int    `json:",omitempty"` // pallets for the children
	Cradle  bool   `json:",omitempty"`
	Means   int    `json:",omitempty"` // 0 poor, 1 getting by, 2 comfortable
	Family  string `json:",omitempty"` // their family name
	Food    int    `json:",omitempty"` // bread they set out on the road with (liveroad.go)
	Facade  bool   `json:",omitempty"` // a house of the street's own, theirs since you met them (liveneighbours.go)
	Servant int    `json:",omitempty"` // a servant living in, in a comfortable household (livewealth.go)
	Tutor   int    `json:",omitempty"` // a scholar of the place who teaches its children at home (livewealth.go)
	Palace  bool   `json:",omitempty"` // the crown's household: the palace (royals.go)
}

// LiveRoom: somewhere in a live place that people go into but nobody
// walks about in: the fields beyond the gate, a workshop, the inn. A
// small inside with a way in from the street (only its people use it).
type LiveRoom struct {
	Key    string
	Name   string
	DX, DY int // the street tile at its door
}

// liveID: a live place's map.
func liveID(name string) string { return "live:" + name }

func (lr *LiveRoom) mapID(place string) string { return "live:" + place + ":" + lr.Key }

// livePlace: the live place of this name, if there is one.
func (w *World) livePlace(name string) *LivePlace {
	for _, lp := range w.Live {
		if lp.Name == name {
			return lp
		}
	}
	return nil
}

// liveMap: a live place's streets.
func (w *World) liveMap(lp *LivePlace) *Map { return w.Maps[liveID(lp.Name)] }

// livePlaceOf: the live place a map belongs to (its streets or one of
// its insides).
func (w *World) livePlaceOf(m *Map) *LivePlace {
	if m == nil || m.Transient || m.Town == "" {
		return nil
	}
	return w.livePlace(m.Town)
}

// regionOf: the place out in the realm someone lives their life in ("" for
// the valley).
func regionOf(a *Actor) string {
	if a == nil || a.NPC == nil {
		return ""
	}
	return a.NPC.Region
}

// sameRegion: whether two people live in the same part of the world.
func sameRegion(a, b *Actor) bool { return regionOf(a) == regionOf(b) }

// folkHousehold: the living people of a household, at its place, by ID.
func (w *World) folkHousehold(place string, house int) []*Folk {
	var out []*Folk
	for _, f := range w.folkIdx().living(place) {
		if f.House == house {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// activate: a place made live around a household that lives there (the
// place laid out and kept, the household stepped out into the world as
// people). Returns the place and the household's home; nil if the place
// isn't a settlement the realm holds (a camp: not yet).
func (w *World) activate(place string, house int) (*LivePlace, *LiveHome) {
	s := w.Realm.S(place)
	fd := w.founding(place)
	road := s == nil && onTheRoad(place)
	wild := s == nil && wildCamp(place)
	if s == nil && !road && !wild && (fd == nil || fd.Fate != "") || s != nil && s.Home {
		return nil, nil
	}
	lp := w.livePlace(place)
	fresh := lp == nil
	if fresh {
		lp = &LivePlace{Name: place, Day: w.dayIndex()}
		switch {
		case s != nil:
			lp.Facts = w.townFacts(s)
		case road:
			hh := w.folkHousehold(place, house)
			if len(hh) == 0 {
				return nil, nil
			}
			lp.Facts = w.roadFacts(place, hh[0]) // on the road (liveroad.go)
		case wild:
			hh := w.folkHousehold(place, house)
			if len(hh) == 0 {
				return nil, nil
			}
			lp.Facts = w.wildFacts(place, hh[0]) // explorers' camp in the wild (liveexplore.go)
		default:
			lp.Facts = w.campFacts(fd) // a founding's camp (livecamp.go)
		}
	}
	for _, h := range lp.Homes {
		if h.House == house {
			return lp, h
		}
	}
	hh := w.folkHousehold(place, house)
	if len(hh) == 0 {
		return nil, nil
	}
	h := w.newLiveHome(lp, hh)
	lp.Homes = append(lp.Homes, h)
	if fresh {
		w.Live = append(w.Live, lp)
	}
	if m := w.liveMap(lp); m != nil {
		w.addLiveHome(lp, m, h) // into the place as it stands: never laid out again with people in it
	} else {
		w.raisePlace(lp)
	}
	w.promoteHousehold(lp, h, hh)
	w.householdAnimals(lp, h, hh) // (liveanimals.go)
	if fresh {
		w.placeStrays(lp)
		w.placeHerd(lp) // a nomad community's herd in its pen (nomads.go)
	}
	return lp, h
}

// newLiveHome: what a household's home holds, from who they are.
func (w *World) newLiveHome(lp *LivePlace, hh []*Folk) *LiveHome {
	day := w.dayIndex()
	h := &LiveHome{House: hh[0].House, Lodging: hh[0].Lodging}
	switch {
	case lp.Facts.S.Kind == "camp":
		h.Lodging = "camp" // their tent in the founding's camp
	case lp.Facts.S.Kind == "wild":
		h.Lodging = "camp" // their tent at the camp
		days := 1
		if hh[0].Arr > day {
			days = hh[0].Arr - day + 1
		}
		days += w.roadDays(lp.Name, hh[0].Ret)
		h.Food = 2 * len(hh) * days // what they brought out
	case lp.Facts.S.Kind == "road" || lp.Facts.S.Kind == "sea":
		h.Lodging = "road" // their cart and bedrolls by the road (or their bedding aboard: ships.go)
		days := 1
		if hh[0].Arr > day {
			days = hh[0].Arr - day + 1
		}
		h.Food = 2 * len(hh) * days // what they set out with
	case h.Lodging == "" || h.Lodging == "camp":
		h.Lodging = "none"
	}
	sur := lastName(hh[0].Name)
	wed := map[int]bool{}
	expecting, little := false, false
	for _, f := range hh {
		if f.Spouse != 0 && !wed[f.ID] {
			for _, g := range hh {
				if g.ID == f.Spouse {
					wed[f.ID], wed[g.ID] = true, true
					h.Couple = true
					if !f.Fem {
						sur = lastName(f.Name)
					}
				}
			}
		}
		if f.Due != 0 {
			expecting = true
		}
		if w.folkAge(f, day) < 1.5*adultAge(f.Race)/16 {
			little = true
		}
	}
	for _, f := range hh {
		switch age := w.folkAge(f, day); {
		case wed[f.ID]:
		case age < adultAge(f.Race)*0.15:
			// a little one sleeps in the cradle or with their mother
		case age < adultAge(f.Race):
			h.Small++
		default:
			h.Single++
		}
	}
	// their means, from their work and their place's wealth (the same
	// household is always as well off: hash of who they are)
	h.Means = householdMeans(&lp.Facts.S, hh, h.Lodging)
	if k := w.royalHousehold(hh); k != nil && h.Lodging == "house" {
		h.Palace, h.Means = true, 2 // the crown's household lives in the palace (royals.go)
	}
	// a family expecting, or with a baby, has readied a cradle if they
	// could: a wooden one made, or a rush basket
	h.Cradle = (expecting || little) && (h.Means > 0 || hash01(fmt.Sprintf("basket:%d", h.House)) < 0.6)
	if lp.Facts != nil && w.cultureOf(lp.Facts.S.Kingdom).CoSleep {
		h.Cradle = false // there a baby sleeps in with its mother (culture.go)
	}
	h.Family = sur
	noble := false
	for _, f := range hh {
		noble = noble || f.Keep == "noble"
	}
	switch {
	case h.Palace:
		h.Name = "The palace"
	case noble && h.Lodging == "house" && (lp.Facts.S.Kind == "village" || lp.Facts.S.Kind == "hamlet"):
		h.Name = "The " + sur + " manor" // (nobles.go)
	case noble && h.Lodging == "house":
		h.Name = "The " + sur + " townhouse"
	case h.Lodging == "house":
		h.Name = "The " + sur + " house"
	case h.Lodging == "rooms":
		h.Name = "The " + sur + "s' rooms"
	}
	if base := h.Name; base != "" && w.buildingNamed(h.Name) != nil {
		h.Name = base + ", " + lp.Name
		for i := 2; w.buildingNamed(h.Name) != nil; i++ {
			h.Name = fmt.Sprintf("%s (%d), %s", base, i, lp.Name) // two households of one name in a place
		}
	}
	return h
}

// householdMeans: how well off a household is, from their work and their
// place's wealth (the same household is always as well off: hash of who
// they are): 0 poor, 1 getting by, 2 comfortable.
func householdMeans(s *Settlement, hh []*Folk, lodging string) int {
	pay := 0.0
	for _, f := range hh {
		pay += tradeWage(f.Work)
	}
	v := pay/18*0.5 + s.Prosper/100*0.5 + (hash01(fmt.Sprintf("means:%d", hh[0].House))-0.5)*0.4
	switch {
	case lodging == "none" || lodging == "camp" || lodging == "road" || v < 0.45:
		return 0
	case v < 0.9:
		return 1
	}
	return 2
}

// raisePlace: a live place laid out from its record: its streets, its
// people's homes and their things, and the insides people go into. The
// same each time (on first living there and on every loading).
func (w *World) raisePlace(lp *LivePlace) *Map {
	if m := w.liveMap(lp); m != nil {
		return m
	}
	var m *Map
	switch lp.Facts.S.Kind {
	case "camp":
		m = w.layCamp(lp.Facts, liveID(lp.Name), lp.Homes)
	case "road", "wild":
		m = w.layRoad(lp.Facts, liveID(lp.Name), lp.Homes)
	case "sea":
		m = w.layShip(lp.Facts, liveID(lp.Name), lp.Homes) // aboard ship (ships.go)
	default:
		m = w.layTown(lp.Facts, liveID(lp.Name), false, lp.Homes)
		for _, h := range lp.Homes {
			if h.Facade && w.intoFacade(m, h) == nil {
				h.Lodging, h.Name, h.Facade = "none", "", false // (their street's changed past knowing)
			}
		}
	}
	for _, h := range lp.Homes {
		w.furnishLiveHome(lp, m, h)
	}
	for _, lr := range lp.Rooms {
		w.raiseRoom(lp, m, lr)
	}
	for _, g := range lp.Graves {
		w.layGrave(m, g)
	}
	BakeGround(m)
	return m
}

// dropLive: a live place's maps let go (to be laid out again).
func (w *World) dropLive(lp *LivePlace) {
	var gone []*Map
	for _, m := range w.MapList {
		if m.Town == lp.Name && !m.Transient {
			gone = append(gone, m)
		}
	}
	for _, m := range gone {
		for _, o := range m.Objects {
			delete(w.objByID, o.ID)
		}
		delete(w.Maps, m.ID)
		for i, x := range w.MapList {
			if x == m {
				w.MapList = append(w.MapList[:i], w.MapList[i+1:]...)
				break
			}
		}
		w.droppedFac = append(w.droppedFac, m.Facades...)
		delete(scratch, m)
	}
	if w.folkMap != nil && w.folkMap.Town == lp.Name && !w.folkMap.Transient {
		w.folkMap, w.townFolk = nil, nil
	}
}

// homes: the homes of anyone living in a live place, as real houses (laid
// out first, where they stood when first laid out).
func (tl *townLay) homes(hs []*LiveHome) {
	for _, h := range hs {
		if h.Lodging != "house" && h.Lodging != "rooms" || h.Facade {
			continue // (a neighbour's house is one of the street's own: liveneighbours.go)
		}
		bw, bh := 8, 7
		if h.Lodging == "rooms" {
			bw, bh = 7, 6
		} else if h.Palace {
			bw, bh = 13, 10 // the palace (royals.go)
		} else if h.Means == 2 && (tl.s.Kind == "town" || tl.s.Kind == "city" || strings.HasSuffix(h.Name, " manor")) {
			bw, bh = 10, 8 // a comfortable household's larger house (livewealth.go)
		}
		x, y, ok := tl.plot(bw, bh, false)
		if h.W > 0 {
			x, y, bw, bh, ok = h.X, h.Y, h.W, h.H, true
		}
		if !ok {
			h.Lodging, h.Name = "none", "" // no room in the streets: they live as they can
			continue
		}
		st := tl.style(BHouse, 0)
		st.Inner, st.InnerC = 4, 0xece2c8
		if h.Means == 0 {
			st.Inner, st.InnerC = 2, 0xd4cec2 // bare whitewash
		}
		st.Seed = uint32(h.House)
		tl.w.addBuilding(tl.m, h.Name, BHouse, x, y, bw, bh, []int{bw / 2}, []int{1, bw - 2}, nil, st)
		h.X, h.Y, h.W, h.H = x, y, bw, bh
		tl.plots = append(tl.plots, [4]int{x, y, bw, bh})
		tl.nHouses++
	}
}

// liveHomeBld: a live home's building (nil for a household with no roof).
func (w *World) liveHomeBld(h *LiveHome) *Building {
	if h == nil || h.Name == "" {
		return nil
	}
	return w.buildingNamed(h.Name)
}

// furnishLiveHome: a home's things, as they were when it was first lived
// in: beds for who sleeps there, a hearth, a little store of food by their
// means, a table, a chest; a cradle if they'd readied one. A household
// with no roof has bedrolls and a bundle where they keep their things.
func (w *World) furnishLiveHome(lp *LivePlace, m *Map, h *LiveHome) {
	b := w.liveHomeBld(h)
	if b == nil || b.Map != m {
		w.pitchThings(lp, m, h)
		return
	}
	blanket := []uint32{0x8a6a4a, 0x6a7a5a, 0x5a6a8a}[h.Means]
	x0, y0 := b.X+1, b.Y+2 // the back wall's row
	x1 := b.X + b.W - 2
	door := b.X + b.Doors[0]
	fy := b.Y + b.H - 2 // the row inside the door
	// the hearth and the food store at the back, to one side (each with
	// room to stand at it in front)
	st := w.put(m, OStove, x1, y0, 1, 1, single(PaintStove(0), 18, 46))
	st.Light, st.LightC, st.Steam = 45, 0xff8a30, true
	st.useBelow()
	w.container(m, OPantry, x1-1, y0, PaintBarrel(false), map[ItemID]int{w.stapleOf(lp): 1 + h.Means, ICabbage: h.Means})
	// beds from the other side along the back wall, then down the sides;
	// the way in, and the floor before the hearth, stay clear
	free := func(x, y int, wd int) bool {
		for xx := x; xx < x+wd; xx++ {
			for yy := y; yy <= y+1; yy++ {
				if xx > x1 || yy > fy || xx == door && yy >= fy-1 || w.objAtTile(m, xx, yy) != nil || !m.Walkable(xx, yy) {
					return false
				}
				if yy == y0+1 && xx >= x1-1 {
					return false // before the hearth and the store
				}
			}
		}
		return true
	}
	foot := func(x, y, wd int) [][2]int {
		var t [][2]int
		for xx := x; xx < x+wd; xx++ {
			t = append(t, [2]int{xx, y}, [2]int{xx, y + 1})
		}
		return t
	}
	place := func(wd int, mk func(x, y int)) bool {
		for y := y0; y <= fy-1; y++ {
			for x := x0; x+wd-1 <= x1; x++ {
				if free(x, y, wd) && (y == y0 || x == x0 || x+wd-1 == x1) && w.keepsWayClearOf(b, foot(x, y, wd)) {
					mk(x, y)
					return true
				}
			}
		}
		return false
	}
	// (where a bed won't go along the walls it goes where there's floor;
	// little ones two to a bed, as children shared)
	anywhere := func(wd int, mk func(x, y int)) {
		if place(wd, mk) {
			return
		}
		if tx, ty, ok := w.freeTileIn(b, nil); ok && !(tx == door && ty >= fy-1) {
			mk(tx, ty)
		}
	}
	if h.Couple {
		anywhere(2, func(x, y int) { w.bed(m, x, y, true, blanket) })
	}
	for i := 0; i < h.Single; i++ {
		anywhere(1, func(x, y int) { w.bed(m, x, y, false, blanket) })
	}
	small := h.Small
	for ; small >= 2 && h.Small > 2; small -= 2 {
		if !place(2, func(x, y int) { w.bed(m, x, y, true, 0x9a8a6a) }) {
			break
		}
	}
	for i := 0; i < small; i++ {
		anywhere(1, func(x, y int) { w.bed(m, x, y, false, 0x9a8a6a) })
	}
	// a table, and a chest if they're comfortable
	if h.Means > 0 {
		if tx, ty, ok := w.freeTileIn(b, st); ok && ty < fy {
			t := w.table(m, tx, ty, 1, true)
			if cx := tx - 1; cx > b.X && w.objAtTile(m, cx, ty) == nil && m.Walkable(cx, ty) && !(cx == door && ty >= fy-1) {
				w.chair(m, cx, ty, DirRight, t)
			}
		}
		if h.Means > 1 {
			if tx, ty, ok := w.freeTileIn(b, nil); ok && !(tx == door && ty >= fy-1) {
				w.container(m, OChest, tx, ty, PaintChest(), map[ItemID]int{ICloth: 1})
			}
		}
	}
	if lx := (x0 + door) / 2; lx > x0 && lx < door {
		w.wallLamp(m, lx, b.Y+1)
	}
	if h.Cradle {
		if tx, ty, ok := w.freeTileIn(b, nil); ok {
			c := w.cradleObject(m, tx, ty)
			if h.Means == 0 {
				c.Name = "Rush basket"
			}
		}
	}
}

// pitchThings: where a household with no roof keeps its things: a corner
// of the streets against a wall, out of the way, with a bedroll each and
// their bundle (and a basket for a baby, if they'd one).
func (w *World) pitchThings(lp *LivePlace, m *Map, h *LiveHome) {
	if h.X == 0 && h.Y == 0 {
		h.X, h.Y = w.findPitch(m, h.House)
	}
	n := h.Single + h.Small
	if h.Couple {
		n += 2
	}
	n = max(1, n)
	put := func(i int) (int, int) {
		return h.X + i, h.Y
	}
	for i := 0; i < n; i++ {
		x, y := put(i)
		if !m.In(x, y) {
			continue
		}
		o := w.put(m, OBedroll, x, y, 0, 0, bedrollArt())
		o.Name = "Bedroll"
		o.Var = h.House
		o.addSpot(0, -2, DirDown, SpSleep)
	}
	x, y := put(n)
	if m.In(x, y) {
		bd := w.container(m, OChest, x, y, PaintChest(), map[ItemID]int{IBread: max(1, h.Food)})
		bd.Name = "Their bundle"
		bd.Var = h.House
	}
	if h.Cradle {
		if x, y := put(n + 1); m.In(x, y) {
			c := w.cradleObject(m, x, y)
			c.Name = "Rush basket"
			c.Var = h.House
		}
	}
}

// findPitch: a run of street-edge tiles against a wall, out of the way.
func (w *World) findPitch(m *Map, house int) (int, int) {
	var cands [][2]int
	for y := 3; y < m.H-3; y++ {
		for x := 4; x < m.W-8; x++ {
			ok := true
			for i := 0; i < 6 && ok; i++ {
				t := m.At(x+i, y)
				ok = (t == TCobble || t == TDirt) && m.Walkable(x+i, y) && m.At(x+i, y-1) == TWall && w.objAtTile(m, x+i, y) == nil && m.PortalAt(x+i, y) == nil
			}
			if ok {
				cands = append(cands, [2]int{x, y})
			}
		}
	}
	if len(cands) == 0 {
		return 4, m.H / 2
	}
	c := cands[int(hash01(fmt.Sprintf("pitch:%d", house))*float64(len(cands)))%len(cands)]
	return c[0], c[1]
}

// pitchObjs: a roofless household's things.
func (w *World) pitchObjs(m *Map, house int, k ObjKind) []*Object {
	var out []*Object
	for _, o := range m.Objects {
		if o.Kind == k && o.Var == house && !o.Hidden {
			out = append(out, o)
		}
	}
	return out
}

// tradeWage: a day's pay for a trade (before the place's wealth).
func tradeWage(work string) float64 { return tradeWages[work] }

var tradeWages = map[string]float64{"farmer": 14, "herder": 12, "woodcutter": 14, "fisher": 14, "smith": 22, "labourer": 13,
	"craftsman": 18, "merchant": 24, "servant": 11, "carter": 16, "scholar": 20, "adventurer": 16, "trader": 22,
	"ruler": 80, "royal": 40, "sailor": 20, "noble": 45} // (the crown's people live on its revenues: royals.go)

// tradeRole: how a trade lives its day (its hours).
func tradeRole(work string) Role {
	switch work {
	case "farmer", "herder", "labourer":
		return RoleFarmer
	case "woodcutter", "adventurer":
		return RoleWoodcutter // (out beyond the walls all day)
	case "fisher":
		return RoleFisher
	case "smith", "craftsman", "carter":
		return RoleSmith
	case "merchant", "servant", "trader", "sailor":
		return RoleMerchant
	case "scholar", "ruler", "royal", "noble":
		return RoleScholar // (the day's hours of the court: royals.go)
	}
	return RoleFarmer
}

// promoteHousehold: a household out of the records and into the world:
// the same people, at home.
func (w *World) promoteHousehold(lp *LivePlace, h *LiveHome, hh []*Folk) {
	b := w.liveHomeBld(h)
	m := w.liveMap(lp)
	var made []*Actor
	for _, f := range hh {
		if a := w.actorByID(f.ID); a != nil {
			continue // already living
		}
		a := w.folkActor(f, lp, m, b, h)
		made = append(made, a)
	}
	// they know each other as a family does
	for _, a := range made {
		for _, o := range made {
			if a == o {
				continue
			}
			r := a.NPC.R(o.ID)
			r.Family, r.Fam = true, 90
			r.Aff = 55 + 30*hash01(fmt.Sprintf("fond:%d:%d", a.ID, o.ID))
			r.Trust = 60
			an, on := a.NPC, o.NPC
			switch {
			case an.Spouse == o.ID:
				r.Kin, r.Romance, r.Aff = "spouse", 4, 70+25*hash01(fmt.Sprintf("love:%d", min(a.ID, o.ID)))
			case an.Parents[0] == o.ID || an.Parents[1] == o.ID:
				r.Kin = "parent"
			case on.Parents[0] == a.ID || on.Parents[1] == a.ID:
				r.Kin = "child"
			case an.Parents[0] != 0 && (an.Parents[0] == on.Parents[0] || an.Parents[0] == on.Parents[1]):
				r.Kin = "sibling"
			}
		}
	}
	w.pitchBeds(lp, h)
	w.wealthDress(lp, h, made) // a comfortable household dressed finely (livewealth.go)
	w.takeServant(lp, h)       // and with a servant living in
}

// pitchBeds: a roofless household's bedrolls, one each (on making them and
// on every loading).
func (w *World) pitchBeds(lp *LivePlace, h *LiveHome) {
	if w.liveHomeBld(h) != nil {
		return
	}
	m := w.liveMap(lp)
	if m == nil {
		return
	}
	rolls := w.pitchObjs(m, h.House, OBedroll)
	i := 0
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || a.Removed || a.NPC.Region != lp.Name || a.NPC.House != h.House || a.NPC.Bed != nil {
			continue
		}
		if i < len(rolls) {
			a.NPC.Bed, a.NPC.BedSpot = rolls[i], 0
			i++
		}
	}
}

// folkActor: one person of the realm's records, in the world.
func (w *World) folkActor(f *Folk, lp *LivePlace, m *Map, home *Building, h *LiveHome) *Actor {
	day := w.dayIndex()
	l := w.folkLook(f, day)
	age := w.folkAge(f, day)
	role := tradeRole(f.Work)
	if age < adultAge(f.Race) {
		role = RoleChild
	} else if age/lifespan(f.Race) > 0.72 && (f.Work == "" || f.Work == "none") {
		role = RoleElder
	}
	a := &Actor{ID: f.ID, Name: f.Name, Kind: KNPC, Map: m, Speed: 54, Inv: NewInv(), Size: 5}
	if raceBig(l.Race) {
		a.Size, a.Big = 7, true
	}
	a.Sheet = NewSheet(l)
	a.MaxHP, a.HP = 60, 60
	if role == RoleChild {
		a.Speed, a.MaxHP, a.HP = 60, 30, 30
	}
	r := e.NewRand(uint64(f.ID)*2654435761 + 77)
	tr := Traits{}
	for _, p := range []*float64{&tr.Social, &tr.Diligent, &tr.Brave, &tr.Temper, &tr.Curious, &tr.Pious, &tr.Generous, &tr.Cheer} {
		*p = r.Float()
	}
	title := strings.Title(f.Work)
	switch {
	case role == RoleChild:
		title = RoleTitles[RoleChild]
	case f.Work == "" || f.Work == "none":
		title = "Out of work"
	case royalWork(f.Work):
		title = w.royalTitle(f, lp)
	case f.Keep == "noble" && w.folkAge(f, w.dayIndex()) >= adultAge(f.Race):
		title = nobleTitle(f) // (nobles.go)
	}
	pron := "he"
	if f.Fem {
		pron = "she"
	}
	n := &NPC{Role: role, Title: title, Pron: pron, Tr: tr, Rel: map[int]*Rel{}, Knows: map[int]bool{}, Told: map[int]map[int]bool{}, Greeted: map[int]float64{}}
	n.Born, n.Surname, n.Extra = f.Born, lastName(f.Name), true
	n.Age = int(age)
	n.Region, n.Occupation, n.House = lp.Name, f.Work, f.House
	n.Langs = w.folkLangs(f, lp) // their own tongue (languages_realm.go)
	n.Spouse, n.Parents = f.Spouse, f.Parents
	for _, c := range w.Folk {
		if c.Parents[0] == f.ID || c.Parents[1] == f.ID {
			n.Children = append(n.Children, c.ID)
		}
	}
	n.Likes = []ItemID{[]ItemID{IPie, IFlowers, IApple, IHoney, IAle, IBook}[r.Intn(6)]}
	n.Ambition = pickAmbition(w, role)
	n.Sched = schedFor(role, 0, false)
	for i := range n.Needs {
		n.Needs[i] = 60 + r.Float()*30
	}
	n.Magic = w.rollMagic(l.Race)
	if f.Due != 0 && f.Due > day {
		n.Expecting = float64(f.Due-day) * 1440
	}
	a.NPC = n
	w.liveChildhood(f, a) // a childhood lived by the records is theirs (distant_childhood.go)
	a.Coins = int(tradeWage(f.Work) * float64(1+h.Means) * (0.5 + r.Float()))
	if role == RoleChild {
		a.Coins = 0
	}
	w.Actors = append(w.Actors, a)
	if w.ByName[f.Name] == nil {
		w.ByName[f.Name] = a
	}
	if f.ID >= w.nextID {
		w.nextID = f.ID + 1
	}
	f.Live = true
	if home != nil {
		w.MoveHouse(a, home)
		x, y := w.insidePoint(home)
		a.Map, a.X, a.Y = home.Map, x, y
	} else if m != nil {
		a.Map = m
		a.X, a.Y = tileCenter(h.X, h.Y+1)
	}
	w.Unstick(a)
	return a
}

// liveDay: each day, the records keep up with the people living
// themselves: a death is the realm's death, a child born to them is one
// of the place's people, a marriage is kept.
func (w *World) liveDay() {
	if len(w.Live) == 0 {
		return
	}
	w.campStoreDay()     // the founding camps' common stores (livecamp.go)
	w.roadArrivals()     // households on the road whose days are up (liveroad.go)
	w.liveExploreDay()   // and explorers setting out (liveexplore.go)
	w.playmatesDay()     // and a child getting to know the street's children (liveneighbours.go)
	w.liveCourtshipDay() // and weddings (liveromance.go)
	w.regionFlocksDay()  // and households keeping their flocks to what their yards feed (liveanimals.go)
	w.liveTradersDay()   // and travelling merchants going on to the next market (livetraders.go)
	w.liveNoblesDay()    // and great houses going to their other seat (nobles.go)
	w.engageTutors()     // and comfortable households finding a tutor for their children (livewealth.go)
	ix := w.folkIdx()
	day := w.dayIndex()
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Region == "" {
			continue
		}
		f := ix.byID[a.ID]
		if f == nil {
			if n.Dead {
				continue
			}
			// born here since: one of the place's people
			f = &Folk{ID: a.ID, Name: a.Name, Fem: n.Pron == "she", Born: n.Born, Race: raceOf(a), At: n.Region, House: n.House,
				Parents: n.Parents, BornAt: n.Region, Live: true}
			if h := w.liveHomeOf(a); h != nil {
				f.Lodging = h.Lodging
			}
			w.Folk = append(w.Folk, f)
			ix.add(f)
			w.Realm.Births = append(w.Realm.Births, &BirthRecord{Day: n.Born, Child: f.ID, Mother: n.Parents[0], Place: n.Region, Lodging: f.Lodging, Settled: true, Kingdom: w.kingdomOf(n.Region)})
			continue
		}
		f.Spouse = n.Spouse
		if n.Dead && f.Died == 0 {
			w.folkDies(f, max(day, n.DeathDay), n.DeathCause)
		}
	}
	// their own place's sickness when it comes (the valley's fevers and
	// its caravans don't reach them; colds and the course of an illness
	// are disease.go's, place by place)
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Region == "" || n.Dead || a.Removed {
			continue
		}
		if st := w.Realm.S(n.Region); st != nil && st.Plague > 0 && w.Rng.Chance(0.03) {
			if w.Sicken(a, 2, st.Name) {
				w.ChronicleKind(HDisaster, 1, fmt.Sprintf("%s fell ill in the sickness at %s.", a.Name, st.Name), a.ID)
			}
		}
	}
	// you, too, are one of its people
	if p := w.Player; p != nil && p.P != nil && bornInWorld(p) {
		if lp := w.livePlaceOf(p.Map); lp != nil && ix.byID[p.ID] == nil {
			f := &Folk{ID: p.ID, Name: p.Name, Born: w.playerBornDay(), Race: p.P.Race, At: lp.Name, Parents: p.P.Parents, BornAt: lp.Name, Live: true}
			if mo := w.actorByID(p.P.Parents[0]); mo != nil && mo.NPC != nil {
				f.House = mo.NPC.House
			}
			w.Folk = append(w.Folk, f)
			ix.add(f)
		}
	}
}

// liveHomeOf: someone's home in a live place.
func (w *World) liveHomeOf(a *Actor) *LiveHome {
	if a == nil || a.NPC == nil {
		return nil
	}
	lp := w.livePlace(a.NPC.Region)
	if lp == nil {
		return nil
	}
	for _, h := range lp.Homes {
		if h.House == a.NPC.House {
			return h
		}
	}
	return nil
}

// kingdomOf: the kingdom a place is in.
func (w *World) kingdomOf(place string) string {
	if s := w.Realm.S(place); s != nil {
		return s.Kingdom
	}
	return ""
}

// playerBornDay: the day you were born.
func (w *World) playerBornDay() int {
	if p := w.Player; p != nil && p.P != nil {
		return int(math.Floor(p.P.BornAt / 1440))
	}
	return w.dayIndex()
}

// raiseLive: every live place laid out again (on loading, before what's in
// them and who lives there is restored).
func (w *World) raiseLive() {
	for _, lp := range w.Live {
		w.raisePlace(lp)
	}
}

// relinkLive: after loading, the people of live places back in their
// homes' bedrolls (houses' beds come back with the house).
func (w *World) relinkLive() {
	for _, lp := range w.Live {
		for _, h := range lp.Homes {
			w.pitchBeds(lp, h)
		}
	}
}

// livingPlace: where someone lives, by name: the valley's village, or the
// place out in the realm.
func (w *World) livingPlace(a *Actor) string {
	if r := regionOf(a); r != "" {
		return r
	}
	return w.homeName()
}

// whereLabel: what you'd call where you are (WORLD BIRTH §19): a little
// child doesn't know the name of their town or valley yet; it's "home"
// until they're old enough to have taken it in (about three).
func (w *World) whereLabel(p *Actor) string {
	name := p.Map.Name
	if !bornInWorld(p) || w.ageYears(p) >= 3*growScale(p) {
		return name
	}
	if w.livePlaceOf(p.Map) != nil || p.Map == w.Over || w.BuildingAt(p.Map, p.X, p.Y) != nil {
		return "Home"
	}
	return "Somewhere"
}

// titleSceneSecs: how long the title shows each of its places.
const titleSceneSecs = 24

// titleViews: the title's background places: the title world's valley,
// and the streets of a city and a village of its realm, laid out as any
// town is (WORLD BIRTH §12). None is where anyone's life begins: the
// title's world is only scenery.
func titleViews(w *World) []*Map {
	views := []*Map{}
	if w.Realm == nil {
		return []*Map{w.Over}
	}
	for _, kind := range []string{"city", "village"} {
		for _, s := range w.Realm.Settlements {
			if s.Kind == kind && !s.Home && !s.Abandoned {
				m := w.layTown(w.townFacts(s), "title:"+s.Name, true, nil)
				BakeGround(m)
				views = append(views, m)
				break
			}
		}
	}
	return append(views, w.Over)
}

// playerHome: the settlement you'd call home (your family's place out in
// the realm, or the valley's village).
func (w *World) playerHome() string {
	if lp := w.familyPlace(w.Player); lp != nil {
		return lp.Name
	}
	return w.homeName()
}

// knowAge: how old you are for what you'd know of the world, by your own
// people's growing (someone who wasn't born in the world knows it as a
// grown-up would).
func (w *World) knowAge() float64 {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) {
		return 99
	}
	return w.ageYears(p) / growScale(p)
}

// playerKnowsAnything: old enough to know where home is.
func (w *World) playerKnowsAnything() bool { return w.knowAge() >= 3 }

// playerKnowsPlace: whether you know of a place (WORLD BIRTH §19): one
// you've been to; home, once you're old enough to have taken it in; and,
// as you grow, what your own place knows of the world: the valley's news
// for the valley's children, and for a child out in the realm the places
// near home, their own kingdom's towns and the realm's great cities.
func (w *World) playerKnowsPlace(s *Settlement) bool {
	p := w.Player
	if p == nil || p.P == nil || s == nil || s.Abandoned {
		return false
	}
	if p.P.Visited[s.Name] > 0 {
		return true
	}
	age := w.knowAge()
	if s.Name == w.playerHome() {
		return age >= 3
	}
	if age < 6 {
		return false
	}
	lp := w.familyPlace(p)
	if lp == nil {
		return s.Known && (age >= 9 || s.Kind == "city")
	}
	hs := &lp.Facts.S
	if w.isolatedPlace(lp.Name) {
		// an isolated place knows its own country well and little beyond:
		// the far towns and the great cities are only names until seen
		// (isolation.go)
		return abs(s.X-hs.X)+abs(s.Y-hs.Y) <= 12
	}
	near := abs(s.X-hs.X)+abs(s.Y-hs.Y) <= 8
	if near {
		return true
	}
	return age >= 9 && (s.Kingdom == hs.Kingdom && (s.Kind == "town" || s.Kind == "city") || s.Kind == "city")
}

// playerKnowsKingdom: a kingdom you've heard of: your own once you're old
// enough, the rest as you grow.
func (w *World) playerKnowsKingdom(k *Kingdom) bool {
	age := w.knowAge()
	if lp := w.familyPlace(w.Player); lp != nil && w.isolatedPlace(lp.Name) && age >= 6 {
		// an isolated place: its own kingdom, and those you've been in
		if lp.Facts.S.Kingdom == k.Name {
			return true
		}
		for name, n := range w.Player.P.Visited {
			if s := w.Realm.S(name); n > 0 && s != nil && s.Kingdom == k.Name {
				return true
			}
		}
		return false
	}
	if age >= 9 {
		return true
	}
	if age < 6 {
		return false
	}
	if s := w.Realm.S(w.playerHome()); s != nil {
		return s.Kingdom == k.Name
	}
	if lp := w.familyPlace(w.Player); lp != nil {
		return lp.Facts.S.Kingdom == k.Name
	}
	return false
}

// realmMapNote: what the realm map shows, and whose knowledge it is.
func (w *World) realmMapNote() string {
	switch age := w.knowAge(); {
	case age < 3:
		return "You don't yet know anything of the world beyond the faces around you."
	case age < 6:
		return "You know home, and the places you've been. The rest of the world is just stories."
	}
	if w.familyPlace(w.Player) != nil {
		return "Only the places you've been, and those your own place speaks of, are shown."
	}
	return "Only places and news that have reached Thistledown are shown."
}

// schoolFor: whether a child has lessons to go to, and who keeps them: the
// valley's (Mira, at the Archive), or out in the realm a school of one of
// the faiths in their own town (most places have none: their children
// learn at home and at work).
func (w *World) schoolFor(p *Actor) (bool, string) {
	lp := w.familyPlace(p)
	if lp == nil {
		return true, "Mira"
	}
	if t := w.tutorFor(p); t != nil {
		return true, firstName(t.Name) // a tutor at home (livewealth.go)
	}
	for _, h := range lp.Facts.Houses {
		if h.Kind == "school" {
			if f := faithDef(h.Faith); f != nil {
				return true, "the brothers of " + strings.TrimPrefix(f.Name, "the ")
			}
			return true, "the schoolmaster"
		}
	}
	return false, "nobody"
}
