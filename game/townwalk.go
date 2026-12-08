package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Walking about a town abroad (LIFE §22, §38, §39, §84, §193).
//
// When you've travelled to one of the realm's towns you can leave the inn
// yard and walk its streets. The streets are laid out from what the realm
// knows of the place, and nothing in them is made up for show:
//
//   - its size (a hamlet's one lane to a city's four streets and its
//     walls) and how well off it is;
//   - its market, if it has one, with a stall for each good it trades,
//     and the market's own prices;
//   - the inn, the notice board, the physician (herb-wife, herbalist,
//     infirmary or hospital, as the town keeps), the school of physicians
//     if there is one, the court of a capital or a governor's hall, the
//     guild halls of the guilds seated there, the coach yard, and the
//     houses of the realm's faiths that stand there;
//   - its sanitation, which is its custom: a hamlet's latrine pits behind
//     wattle screens, a village's privies behind the houses, a town's
//     drains and its bathhouse, a great city's conduits, fountains and
//     public latrines. Relieve yourself in the street and the town
//     answers by its custom: a shrug where there are only pits, a
//     scolding where there are privies, the watch's fine where the town
//     keeps drains;
//   - its fighting ground, by its kingdom's custom: a sparring ground, a
//     wooden ring, a tourney field with its lists and stands, a fighting
//     pit, a small arena, a royal tourney ground, or a great stone
//     colosseum you can walk: its gates, the cells where fighters wait,
//     the stalls on its concourse, the stairs up to the seating, the
//     royal box and the sand. A colosseum still going up is a half-built
//     ring of stone with the masons' yard beside it, or standing idle
//     where the work has stopped.
//
// The services there are the same ones the town's menu offers (the
// market, the inn, passage, the physician, the games), reached by going
// to them. The streets themselves aren't kept: they're laid out again
// from the town as it is each time you walk them, and leaving by the gate
// takes you back to the inn yard.

const townMapID = "town"

// walkingTown: whether you're out in a town's streets now.
func (w *World) walkingTown() bool {
	p := w.Player
	return p != nil && p.P != nil && p.P.Walking != "" && p.Map != nil && p.Map.ID == townMapID
}

// townHere: the settlement whose streets you're walking (passing through,
// or the place you live in out in the realm: liveplace.go).
func (w *World) townHere() *Settlement {
	if w.Realm == nil || w.Player == nil {
		return nil
	}
	if lp := w.livePlaceOf(w.Player.Map); lp != nil {
		return w.Realm.S(lp.Name)
	}
	if !w.walkingTown() {
		return nil
	}
	return w.Realm.S(w.Player.P.Walking)
}

// streetsMap: the streets whose people are out walking now: a town you're
// passing through, or the one you live in when you're there.
func (w *World) streetsMap() *Map {
	if m := w.Maps[townMapID]; m != nil {
		return m
	}
	if p := w.Player; p != nil {
		if lp := w.livePlaceOf(p.Map); lp != nil {
			return w.liveMap(lp)
		}
	}
	return nil
}

// WalkTown: out of the inn yard and into the streets.
func (w *World) WalkTown() string {
	p := w.Player
	if p == nil || p.P == nil || p.P.Away == "" || p.P.Journey != nil || p.P.Expedition != 0 || w.Realm == nil {
		return "You're not in a town."
	}
	s := w.Realm.S(p.P.Away)
	if s == nil || s.Home {
		return "You're not in a town."
	}
	if lp := w.livePlace(s.Name); lp != nil {
		// a place someone lives in is kept: back into its own streets
		m := w.liveMap(lp)
		if m == nil {
			m = w.raisePlace(lp)
		}
		p.P.Away, p.P.Walking = "", ""
		x, y := m.townSpawn[0], m.townSpawn[1]
		w.Teleport(p, m, x, y)
		p.Invisible = 0
		w.peopleTheTown(m, s)
		return w.townGreeting(s)
	}
	m := w.buildTown(s)
	x, y := m.townSpawn[0], m.townSpawn[1]
	if p.P.Walking == s.Name && p.P.WalkX > 0 {
		// back where you were (a loaded game)
		if tx, ty := int(p.P.WalkX/TS), int(p.P.WalkY/TS); m.Walkable(tx, ty) {
			x, y = p.P.WalkX, p.P.WalkY
		}
	}
	p.P.Walking = s.Name
	p.P.WalkX, p.P.WalkY = 0, 0
	w.Teleport(p, m, x, y)
	p.Invisible = 0
	w.peopleTheTown(m, s)
	return w.townGreeting(s)
}

// leaveStreets: back to the inn yard (the town's menu).
func (w *World) leaveStreets() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Walking == "" {
		return
	}
	p.P.Walking = ""
	if p.Map != nil && p.Map.ID == townMapID {
		x, y := tileCenter(OverW-1, 45)
		w.Teleport(p, w.Over, x, y)
		p.Invisible = 1e9
	}
	w.dropTownMap()
}

// dropTownMap: the streets aren't kept once you've left them.
func (w *World) dropTownMap() {
	m := w.Maps[townMapID]
	if m == nil {
		return
	}
	got := 0
	for _, o := range m.Objects {
		if o.Kind == OItem && !o.Hidden && w.Player != nil && itemOK(ItemID(o.Var)) {
			w.Player.Inv.Add(ItemID(o.Var), max(1, o.Stage)) // you don't leave your things in the road
			got++
		}
		delete(w.objByID, o.ID)
	}
	if got > 0 {
		w.Toast("You pick up what you'd put down before you go.", 0xe0d0b0)
	}
	m.Objects = nil
	if w.folkMap == m {
		w.folkMap = nil
	}
	delete(w.Maps, townMapID)
	for i, x := range w.MapList {
		if x == m {
			w.MapList = append(w.MapList[:i], w.MapList[i+1:]...)
			break
		}
	}
	w.droppedFac = append(w.droppedFac, m.Facades...)
	delete(scratch, m)
	w.townFolk = nil
}

// childAtService: a child of the place at one of its doors: what they
// see, and why it isn't for them yet.
func (w *World) childAtService(a *Actor, o *Object, s *Settlement) string {
	switch o.Town {
	case "market":
		return "The stalls, the shouting, the smell of the grain sacks. You've no business here on your own, and no coin for it."
	case "inn":
		return "Noise and warmth through the door, and the smell of ale. The innkeeper shoos you off: no children in the taproom."
	case "coach":
		return "Coaches and carts going out along the road. Nobody takes a child on their own."
	case "physician":
		return "Herbs hanging in the window. You'd be brought here if you were ill."
	}
	return "Grown folk's business, behind that door."
}

// townGreeting: what strikes you as you come out into the streets.
func (w *World) townGreeting(s *Settlement) string {
	k := w.Realm.K(s.Kingdom)
	var parts []string
	switch s.Kind {
	case "city":
		parts = append(parts, fmt.Sprintf("The streets of %s: walls, crowds, and four streets of houses.", s.Name))
	case "town":
		parts = append(parts, fmt.Sprintf("The streets of %s, behind its palisade.", s.Name))
	case "village":
		parts = append(parts, fmt.Sprintf("The lanes of %s.", s.Name))
	default:
		parts = append(parts, fmt.Sprintf("The lanes of the hamlet of %s.", s.Name))
	}
	parts = append(parts, townWorks[min(max(s.Works, 0), 3)])
	if l := arenaLine(s, k); l != "" && !s.Home {
		parts = append(parts, "Its fighting ground: "+l+".")
	}
	parts = append(parts, "The gate on the road you came in by takes you back to the inn yard.")
	return strings.Join(parts, " ")
}

var townWorks = []string{
	"Nobody here has privies: there are latrine pits at the edge of the houses, behind wattle screens.",
	"Every house has its privy out the back.",
	"The streets have drains, and there's a bathhouse; the watch fines anyone who fouls the streets.",
	"Water comes in by conduits to fountains, and there are public latrines; the watch fines anyone who fouls the streets.",
}

// ---------------------------------------------------------------------------
// Laying out the streets

// townRng: the same streets for the same town every time.
func (w *World) townRng(s *Settlement) *e.Rand {
	return e.NewRand(w.Seed ^ uint64(hash01("streets:"+s.Name)*(1<<52)) ^ 0x5eed)
}

// townArenaH: rows the fighting ground needs below the streets.
func townArenaH(s *Settlement) int {
	switch {
	case s.Arena == "colosseum" || s.ArenaWork > 0:
		return 30
	case s.Arena == "sparring ground":
		return 12
	case s.Arena == "wooden fighting ring":
		return 14
	case s.Arena == "tourney field":
		return 18
	case s.Arena == "royal tourney ground":
		return 20
	case s.Arena == "small arena":
		return 22
	case strings.Contains(s.Arena, "pit"):
		return 16
	}
	return 0
}

// buildTown lays out a settlement's streets as a map (replacing any
// other town's).
func (w *World) buildTown(s *Settlement) *Map {
	w.dropTownMap()
	return w.layTown(w.townFacts(s), townMapID, true, nil)
}

// TownFacts: everything a town's streets are laid out from, as it stood
// on one day. A town walked in passing is laid out from today's; a town
// someone lives in keeps the facts it was first laid out from, so it's
// laid out the same on every loading (liveplace.go).
type TownFacts struct {
	S       Settlement
	Goods   []string   `json:",omitempty"` // what its market trades, sorted
	Faith   string     `json:",omitempty"` // its kingdom's faith
	Capital bool       `json:",omitempty"`
	KName   string     `json:",omitempty"`
	KColor  uint32     `json:",omitempty"`
	Guilds  []TownSeat `json:",omitempty"` // guilds seated there
	Houses  []TownSeat `json:",omitempty"` // houses of the faiths there
	// a founding's camp (livecamp.go): how far its work had got, and where
	// its settlers came from
	Stage int    `json:",omitempty"`
	From  string `json:",omitempty"`
	To    string `json:",omitempty"` // a road's far end (liveroad.go)
}

// TownSeat: a guild or a faith's house in a town (I: its index in the
// realm's list, which its sign names).
type TownSeat struct {
	I                 int
	Name, Kind, Faith string `json:",omitempty"`
}

// townFacts: a town as it stands today.
func (w *World) townFacts(s *Settlement) *TownFacts {
	f := &TownFacts{S: *s}
	f.S.Laws, f.S.Dispute = nil, nil
	k := w.Realm.K(s.Kingdom)
	if k != nil {
		f.KName, f.KColor, f.Capital = k.Name, k.Color, k.Capital == s.Name
	}
	f.Faith = w.faithOfKingdom(k)
	if mk := w.econ().Markets[s.Name]; mk != nil {
		for g := range mk.Stock {
			if goodItem[g] != INone {
				f.Goods = append(f.Goods, g)
			}
		}
		sort.Strings(f.Goods)
	}
	for i, gd := range w.Realm.Guilds {
		if gd.Seat == s.Name {
			f.Guilds = append(f.Guilds, TownSeat{I: i, Name: gd.Name})
		}
	}
	for i, h := range w.Realm.FaithHouses {
		if h.Where == s.Name && h.Closed == 0 {
			f.Houses = append(f.Houses, TownSeat{I: i, Kind: h.Kind, Faith: h.Faith})
		}
	}
	return f
}

// layTown: a town's streets from its facts, as a map of the given ID:
// passing through (transient, laid out again each visit) or lived in (kept),
// with the homes of anyone living there as real houses you can go into.
func (w *World) layTown(f *TownFacts, id string, transient bool, homes []*LiveHome) *Map {
	s := &f.S
	r := w.townRng(s)
	var k *Kingdom
	if f.KName != "" {
		k = &Kingdom{Name: f.KName, Color: f.KColor}
		if f.Capital {
			k.Capital = s.Name
		}
	}
	// a lane of houses behind the street the place fronts, at the least
	streets := map[string]int{"hamlet": 2, "village": 2, "town": 3, "city": 4}[s.Kind]
	if streets == 0 {
		streets = 2
	}
	W := map[string]int{"hamlet": 54, "village": 62, "town": 68, "city": 84}[s.Kind]
	if W == 0 {
		W = 54
	}
	if s.Kind == "hamlet" || s.Kind == "village" {
		// enough lanes for a house to each family, and the places it keeps
		per := (W - 6) / 8
		need := max(3, s.Pop/familySize) + 6
		streets = max(streets, min(5, (need+per-1)/per))
	}
	const bandH, firstStreet = 13, 12
	mainY := firstStreet + bandH*(streets-1)
	southH := 10
	arenaH := townArenaH(s)
	H := mainY + 3 + southH + arenaH + 2
	if arenaH > 0 {
		W = max(W, 50)
	}
	m := NewMap(id, s.Name, W, H, TGrass)
	m.Seed = uint32(r.Intn(1 << 30))
	m.Transient = transient
	m.Town = s.Name
	m.facAt = make([]int16, W*H)
	for i := range m.facAt {
		m.facAt[i] = -1
	}
	w.AddMap(m)
	tl := &townLay{w: w, m: m, s: s, k: k, r: r, mainY: mainY, f: f}
	paved := TDirt
	if s.Kind == "town" || s.Kind == "city" {
		paved = TCobble
	}
	tl.paved = paved
	// the streets, and lanes between them
	for i := 0; i < streets; i++ {
		sy := firstStreet + bandH*i
		m.Fill(1, sy, W-2, 3, paved)
		tl.streets = append(tl.streets, sy)
	}
	m.Fill(0, mainY, 1, 3, paved) // the road in
	for x := 14; x < W-8; x += 18 {
		tl.lanes = append(tl.lanes, x)
		m.Fill(x, firstStreet, 2, mainY-firstStreet, paved)
	}
	// the market square, cut into the houses north of the main street
	cx := W / 2
	if len(f.Goods) > 0 || s.Kind == "town" || s.Kind == "city" {
		tl.square = [4]int{cx - 7, mainY - 9, 14, 9}
		m.Fill(cx-7, mainY-9, 14, 9, paved)
		if paved == TDirt {
			m.Fill(cx-7, mainY-9, 14, 9, TCobble) // even a village squares its market with stones
		}
	}
	tl.walls()
	tl.square3(f.Goods)
	tl.homes(homes) // the homes of anyone living here (liveplace.go)
	tl.specials()
	tl.houses()
	tl.sanitation()
	tl.coachYard()
	tl.lamps()
	if arenaH > 0 {
		tl.arena(mainY+3+southH, arenaH)
	}
	tl.scenery(map[string]int{"hamlet": 14, "village": 12, "town": 8, "city": 4}[s.Kind], mainY+4, H-2)
	tl.scenery(4, 2, mainY)
	// the gate on the road in
	gx, gy := 1, mainY+1
	gate := w.put(m, OProp, gx, gy-1, 0, 0, single(PaintGate(true), 8, 23))
	gate.Name, gate.Town = "The road gate", "gate"
	m.townSpawn = [2]float64{float64(3*TS + TS/2), float64(gy*TS + TS/2)}
	BakeGround(m)
	return m
}

// townLay: the work of laying out one town.
type townLay struct {
	w       *World
	m       *Map
	s       *Settlement
	k       *Kingdom
	r       *e.Rand
	mainY   int
	paved   Tile
	streets []int
	lanes   []int
	square  [4]int
	plots   [][4]int // x, y, w, h of each building put up
	nHouses int
	f       *TownFacts
}

// free: whether a rectangle of tiles is open grass.
func (tl *townLay) free(x, y, bw, bh int) bool {
	m := tl.m
	for yy := y; yy < y+bh; yy++ {
		for xx := x; xx < x+bw; xx++ {
			if !m.In(xx, yy) || m.At(xx, yy) != TGrass || m.Block[yy*m.W+xx] > 0 {
				return false
			}
		}
	}
	return true
}

// clearOf: open ground, no object on it.
func (tl *townLay) clearOf(x, y int) bool {
	return tl.m.In(x, y) && tl.m.Walkable(x, y) && tl.w.objAtTile(tl.m, x, y) == nil && tl.m.facAt[y*tl.m.W+x] < 0
}

// facade puts up a building's outside: its walls, roof and door. The
// houses are people's homes and the doors stay shut to you; the places
// you can go into are reached at their door.
func (w *World) facade(m *Map, name string, kind BKind, x, y, bw, bh int, doors, windows []int, st BStyle) *Building {
	b := &Building{ID: -1, Name: name, Kind: kind, Map: m, X: x, Y: y, W: bw, H: bh, Doors: doors, Windows: windows, Style: st, facade: true, Fade: 1,
		Stock: map[ItemID]int{}, StockTarget: map[ItemID]int{}}
	b.DoorOpen = make([]float64, len(doors))
	for yy := y; yy < y+bh; yy++ {
		for xx := x; xx < x+bw; xx++ {
			m.Set(xx, yy, TWall)
			m.facAt[yy*m.W+xx] = int16(len(m.Facades))
		}
	}
	b.Ext = PaintExteriorDS(bw, bh, doors, windows, st, false)
	b.BackWall = PaintBackWallDS(bw-2, st, nil)
	b.BackNative = true
	m.Facades = append(m.Facades, b)
	return b
}

// townStyle: how a town builds, by its size, wealth and kingdom.
func (tl *townLay) style(kind BKind, sign int) BStyle {
	r := tl.r
	rich := tl.s.Prosper
	walls := []uint32{0xeadfc4, 0xf0e6cc, 0xe0d4b8, 0xd8ccb0, 0xf4ead8}
	roofs := []uint32{0xb4503c, 0x8a5a3a, 0x7a6a5a, 0x9a4a32, 0x6a5040}
	wall, roof := 0, 0
	switch {
	case tl.s.Kind == "city" && r.Chance(0.5), kind == BChapel, kind == BWarden && tl.s.Kind != "hamlet":
		wall, roof = 1, 2
		walls = []uint32{0xd8d2c4, 0xc8c2b4, 0xb8b0a0, 0xd0c8b4}
		roofs = []uint32{0x4a5670, 0x5a6274, 0x3c4658}
	case tl.s.Kind == "hamlet" || tl.s.Kind == "village" && r.Chance(0.6):
		roof = 1
		roofs = []uint32{0xc8a050, 0xb09050, 0xd0a85a, 0xc09a4a}
		if r.Chance(0.4) {
			wall = 2
			walls = []uint32{0xa87a4a, 0x9a6e48, 0x8a5a32}
		}
	case rich > 60 && r.Chance(0.3):
		wall = 3
		walls = []uint32{0xc0705a, 0xb0604a, 0xc88068}
	}
	st := BStyle{Wall: wall, WallC: walls[r.Intn(len(walls))], TrimC: 0x5a3a24, Roof: roof, RoofC: roofs[r.Intn(len(roofs))],
		Facade: 2, Chimney: r.Intn(4), Sign: sign, Seed: uint32(r.Intn(1 << 30)), InnerC: 0xe8dcc0}
	if r.Chance(0.5) {
		st.Shutters = []uint32{0xb83c3c, 0x3c6e5a, 0x3a6a9a, 0x6a9ac0, 0x4a7a3a, 0xc8a040}[r.Intn(6)]
	}
	st.Flowers = r.Chance(0.35)
	return st
}

// plot finds room on a street for a building of a width and height,
// facing the street (its door on the street's edge). Fronts on the main
// street go first if asked.
func (tl *townLay) plot(bw, bh int, mainFirst bool) (int, int, bool) {
	order := append([]int(nil), tl.streets...)
	if mainFirst {
		// the main street, then the rest from the bottom up
		for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
			order[i], order[j] = order[j], order[i]
		}
	} else {
		for i := len(order) - 1; i > 0; i-- {
			j := tl.r.Intn(i + 1)
			order[i], order[j] = order[j], order[i]
		}
	}
	for _, sy := range order {
		y := sy - bh
		if y < 2 {
			continue
		}
		// from the gate end along, leaving room either side
		for x := 3; x+bw < tl.m.W-2; x++ {
			if tl.free(x-1, y, bw+2, bh) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// put a place you can go to, with its sign at the door.
func (tl *townLay) place(name string, kind BKind, bw, bh int, sign int, tag string, mainFirst bool) *Building {
	x, y, ok := tl.plot(bw, bh, mainFirst)
	if !ok {
		return nil
	}
	door := bw / 2
	st := tl.style(kind, sign)
	if kind == BChapel {
		st.Tower = true
		st.Facade = 3
	}
	if kind == BTavern {
		st.Facade, st.Lanterns = 3, true
	}
	b := tl.w.facade(tl.m, name, kind, x, y, bw, bh, []int{door}, []int{1, bw - 2}, st)
	if tag != "" {
		sg := tl.w.put(tl.m, OProp, x+door, y+bh, 0, 0, single(PaintSign(), 12, 30))
		sg.Name, sg.Town = name, tag
	}
	tl.plots = append(tl.plots, [4]int{x, y, bw, bh})
	return b
}

// walls: a city's stone walls, a town's palisade; villages lie open.
func (tl *townLay) walls() {
	m := tl.m
	switch tl.s.Kind {
	case "city":
		for x := 0; x < m.W; x++ {
			m.Set(x, 0, TRock)
			m.Set(x, m.H-1, TRock)
		}
		for y := 0; y < m.H; y++ {
			if y < tl.mainY || y > tl.mainY+2 {
				m.Set(0, y, TRock)
			}
			m.Set(m.W-1, y, TRock)
		}
	case "town":
		for x := 1; x < m.W-1; x += 1 {
			tl.w.put(m, OFence, x, 1, 1, 1, single(PaintPalisade(), 16, 25)).Name = "Palisade"
		}
		for y := 2; y < m.H-1; y++ {
			if y >= tl.mainY-1 && y <= tl.mainY+3 {
				continue
			}
			tl.w.put(m, OFence, 0, y, 1, 1, single(PaintPalisade(), 16, 25)).Name = "Palisade"
			tl.w.put(m, OFence, m.W-1, y, 1, 1, single(PaintPalisade(), 16, 25)).Name = "Palisade"
		}
	}
}

// square3: the market square: a stall for each good, the well or the
// fountain, and the notice board.
func (tl *townLay) square3(goods []string) {
	w, m := tl.w, tl.m
	sq := tl.square
	if sq[2] == 0 {
		// no square: the notice board stands by the road in
		nb := w.put(m, OProp, 4, tl.mainY-1, 1, 1, single(PaintNoticeBoard(), 23, 48))
		nb.Name, nb.Town = "Notice board", "notices"
		tl.well(6, tl.mainY+4)
		return
	}
	x0, y0 := sq[0], sq[1]
	if len(goods) > 0 {
		cols := []uint32{0xb83c3c, 0x3c6eb8, 0xd0a040, 0x4a8a4a, 0x8a4ab8, 0xc86a30}
		for i, g := range goods {
			if i >= 6 {
				break
			}
			sx := x0 + 1 + i*2
			o := w.put(m, OProp, sx, y0+1, 2, 1, &Art{Frames: []*Img{PaintStall(cols[i%len(cols)], i%4, 0), PaintStall(cols[i%len(cols)], i%4, 1)}, OX: 38, OY: 64})
			o.Name, o.Town, o.AnimRate = strings.Title(g)+" stall", "market", 0.7
		}
	}
	if tl.s.Works >= 3 {
		f := w.put(m, OProp, x0+6, y0+5, 2, 1, single(PaintCistern(), 26, 44))
		f.Name, f.Town = "Fountain", "fountain"
	} else {
		tl.well(x0+6, y0+5)
	}
	nb := w.put(m, OProp, x0, y0+7, 1, 1, single(PaintNoticeBoard(), 23, 48))
	nb.Name, nb.Town = "Notice board", "notices"
	for _, p := range [][2]int{{x0 + 2, y0 + 6}, {x0 + 10, y0 + 6}} {
		bn := w.put(m, OBench, p[0], p[1], 2, 1, single(PaintBench(true), 25, 26))
		bn.addSpot(-12, -2, DirDown, SpSit).addSpot(12, -2, DirDown, SpSit)
	}
}

func (tl *townLay) well(x, y int) {
	o := tl.w.put(tl.m, OProp, x, y, 2, 1, single(PaintWell(), 26, 60))
	o.Name, o.Town = "Well", "well"
}

// specials: the places the town keeps, by what the realm knows of it.
func (tl *townLay) specials() {
	w, s, k := tl.w, tl.s, tl.k
	inn := tl.place(tl.innName(), BTavern, 10, 8, SignMug, "inn", true)
	_ = inn
	tl.place(fmt.Sprintf("The %s", careNames[min(max(s.Care, 0), 3)]), BHerbalist, 7, 6, SignHerb, "physician", true)
	faith := tl.f.Faith
	if f := faithDef(faith); f != nil && s.Kind != "hamlet" {
		name := "Chapel of " + strings.TrimPrefix(f.Name, "the ")
		if s.Kind == "city" {
			name = "Temple of " + strings.TrimPrefix(f.Name, "the ")
		}
		tl.place(name, BChapel, 9, 9, 0, "temple", true)
	} else if f != nil {
		sh := w.put(tl.m, OProp, 8, tl.mainY+4, 1, 1, single(PaintShrine(), 12, 40))
		sh.Name, sh.Town = "Wayside shrine", "temple"
	}
	if k != nil && k.Capital == s.Name {
		if c := tl.place("The court of "+k.Name, BWarden, 12, 9, SignShield, "court", true); c != nil && s.Works >= 3 {
			// its garderobe, built out from the wall over the conduit
			gx, gy := c.X+c.W, c.Y+c.H-4
			if tl.free(gx, gy, 3, 4) {
				st := tl.style(BWarden, 0)
				st.Wall, st.WallC, st.Roof = 1, c.Style.WallC, 2
				w.facade(tl.m, "The court's garderobe", BWarden, gx, gy, 3, 4, []int{1}, nil, st)
				sg := w.put(tl.m, OProp, gx+1, gy+4, 0, 0, single(PaintSign(), 12, 30))
				sg.Name, sg.Town = "The court's garderobe", "latrine"
			}
		}
	} else if s.Elder != "" || s.PlayerFounded {
		tl.place("The elders' hall", BWarden, 8, 6, SignShield, "court", true)
	} else if s.Governor != "" || s.Charter || s.Free {
		hall := "The governor's hall"
		if s.Charter || s.Free {
			hall = "The town hall"
		}
		tl.place(hall, BWarden, 9, 7, SignShield, "court", true)
	}
	if s.MedSchool {
		tl.place("School of physicians", BLibrary, 9, 7, SignBook, "school", false)
	}
	for _, gd := range tl.f.Guilds {
		tl.place(gd.Name+" hall", BStore, 8, 7, SignCoin, fmt.Sprintf("guild:%d", gd.I), false)
	}
	for _, h := range tl.f.Houses {
		f := faithDef(h.Faith)
		if f == nil {
			continue
		}
		kind := BChapel
		bw, bh := 8, 8
		if h.Kind == "almshouse" || h.Kind == "school" {
			kind, bw, bh = BLibrary, 8, 7
		}
		tl.place(fmt.Sprintf("%s of %s", strings.Title(h.Kind), strings.TrimPrefix(f.Name, "the ")), kind, bw, bh, 0, fmt.Sprintf("faith:%d", h.I), false)
	}
	if s.Works >= 2 {
		b := tl.place("Bathhouse", BChapel, 9, 7, 0, "bath", true)
		if b != nil {
			b.Style.Tower = false
		}
	}
	if s.Works >= 3 {
		tl.place("Public latrines", BWarden, 6, 6, 0, "latrine", false)
	}
}

// innName: the town's inn, the same name every visit.
func (tl *townLay) innName() string {
	a := []string{"Lamb", "Wheatsheaf", "Bell", "Plough", "Swan", "Crossed Keys", "Green Man", "Drover", "Lantern", "Harp"}
	b := []string{"Inn", "Arms", "House", "Rest"}
	h := hash01("inn:" + tl.s.Name)
	return "The " + a[int(h*float64(len(a)))%len(a)] + " " + b[int(hash01("inn2:"+tl.s.Name)*float64(len(b)))%len(b)]
}

// houses: a house for each of a hamlet's or village's families (a town's
// and a city's as many as the streets hold), as the plots allow.
func (tl *townLay) houses() {
	want := map[string]int{"hamlet": 6, "village": 12, "town": 20, "city": 30}[tl.s.Kind]
	if tl.s.Kind == "hamlet" || tl.s.Kind == "village" || want == 0 {
		want = max(3, tl.s.Pop/familySize)
	}
	for i := 0; i < want; i++ {
		bw, bh := 6+tl.r.Intn(3), 6+tl.r.Intn(2)
		x, y, ok := tl.plot(bw, bh, false)
		if !ok {
			break
		}
		st := tl.style(BHouse, 0)
		tl.w.facade(tl.m, "A house", BHouse, x, y, bw, bh, []int{bw / 2}, []int{1, bw - 2}, st)
		tl.plots = append(tl.plots, [4]int{x, y, bw, bh})
		tl.nHouses++
	}
}

// sanitation: the town's custom, on the ground.
func (tl *townLay) sanitation() {
	w, m, s := tl.w, tl.m, tl.s
	switch {
	case s.Works <= 0:
		// latrine pits at the edge of the houses, screened
		n := 0
		for _, sy := range tl.streets {
			for _, x := range []int{2, m.W - 5} {
				y := sy - 1
				if n >= 3 || !tl.clearOf(x, y) || !tl.clearOf(x+1, y) {
					continue
				}
				scr := w.put(m, OProp, x, y-1, 0, 0, single(PaintHurdle(), 16, 25))
				scr.Name = "Wattle screen"
				p := w.put(m, OProp, x, y, 0, 0, single(PaintDigSite(), 9, 10))
				p.Name, p.Town, p.Flat = "Latrine pit", "pit", true
				n++
			}
		}
		if n == 0 {
			// at the far end of the place, away from the road in
			scr := w.put(m, OProp, m.W-5, tl.mainY+4, 0, 0, single(PaintHurdle(), 16, 25))
			scr.Name = "Wattle screen"
			p := w.put(m, OProp, m.W-5, tl.mainY+5, 0, 0, single(PaintDigSite(), 9, 10))
			p.Name, p.Town, p.Flat = "Latrine pit", "pit", true
		}
	default:
		// a privy behind each house (and the inn's)
		for i, pl := range tl.plots {
			x, y := pl[0]+pl[2]-2, pl[1]-2
			if i%2 == 1 || !tl.clearOf(x, y) {
				continue
			}
			o := w.put(m, OProp, x, y, 1, 1, single(PaintPrivy(), 17, 59))
			o.Name, o.Town = "Privy", "privy"
		}
		if s.Works >= 2 {
			// drains along the main street
			for x := 4; x < m.W-3; x += 6 {
				if tl.clearOf(x, tl.mainY+2) {
					d := w.put(m, OProp, x, tl.mainY+2, 0, 0, single(paintDrainGrate(), 6, 4))
					d.Name, d.Flat = "Drain", true
				}
			}
		}
	}
}

// coachYard: where the coaches and caravans stand, by the road in.
func (tl *townLay) coachYard() {
	w, m := tl.w, tl.m
	y := tl.mainY + 4
	m.Fill(2, y, 8, 5, TDirt)
	c := w.put(m, OProp, 4, y+1, 2, 1, single(PaintCart(), 34, 44))
	c.Name = "Coach"
	sg := w.put(m, OProp, 3, y, 0, 0, single(PaintSign(), 12, 30))
	sg.Name, sg.Town = "The coach yard", "coach"
	tr := w.put(m, OProp, 7, y+2, 1, 1, single(PaintTrough(true, false), 13, 13))
	tr.Name = "Horse trough"
}

// lamps along the streets of a town or a city.
func (tl *townLay) lamps() {
	if tl.s.Kind != "town" && tl.s.Kind != "city" {
		return
	}
	for _, sy := range tl.streets {
		for x := 6; x < tl.m.W-4; x += 9 {
			if tl.clearOf(x, sy+3) {
				o := tl.w.put(tl.m, OLamp, x, sy+3, 0, 0, &Art{Frames: []*Img{PaintLampPost(false), PaintLampPost(true)}, OX: 8, OY: 54})
				o.Light, o.LightC = 110, 0xffd080
			}
		}
	}
}

// ---------------------------------------------------------------------------
// The fighting ground

func (tl *townLay) arena(top, h int) {
	w, m, s := tl.w, tl.m, tl.s
	cx := m.W / 2
	// a lane down from the main street
	m.Fill(cx-1, tl.mainY+3, 3, top-tl.mainY-3+1, tl.paved)
	name := s.Arena
	if s.ArenaWork > 0 {
		name = "colosseum works"
	}
	sign := func(x, y int) {
		sg := w.put(m, OProp, x, y, 0, 0, single(PaintSign(), 12, 30))
		sg.Name, sg.Town = strings.Title(name), "arena"
		if s.ArenaWork > 0 {
			sg.Town = "works"
		}
	}
	bench := func(x, y int, facing int) {
		if !tl.clearOf(x, y) || !tl.clearOf(x+1, y) {
			return
		}
		bn := w.put(m, OBench, x, y, 2, 1, single(PaintBench(facing == DirDown), 25, 26))
		bn.addSpot(-12, -2, facing, SpSit).addSpot(12, -2, facing, SpSit)
		bn.Name = "Bench in the stands"
	}
	fence := func(x, y int) {
		if tl.clearOf(x, y) {
			w.put(m, OFence, x, y, 1, 1, single(PaintFenceH(), 16, 25))
		}
	}
	switch {
	case s.Arena == "colosseum" || s.ArenaWork > 0:
		tl.colosseum(cx, top+h/2, h)
		return
	case s.Arena == "sparring ground":
		x0, y0 := cx-6, top+1
		m.Fill(x0, y0, 12, 8, TDirt)
		for _, p := range [][2]int{{x0, y0}, {x0 + 11, y0}, {x0, y0 + 7}, {x0 + 11, y0 + 7}} {
			w.put(m, OProp, p[0], p[1], 0, 0, single(PaintStake(), 3, 14)).Name = "Corner stake"
		}
		w.put(m, OTrainingPost, x0+2, y0+1, 1, 1, single(PaintTrainingPost(), 8, 33)).Name = "Training post"
		w.put(m, OProp, x0+9, y0+1, 1, 1, single(PaintWeaponRack(), 21, 45)).Name = "Rack of wooden swords"
		bench(x0+3, y0+9, DirUp)
		bench(x0+7, y0+9, DirUp)
		sign(cx, y0-1)
	case s.Arena == "wooden fighting ring":
		cy := top + 6
		for a := 0; a < 32; a++ {
			t := float64(a) / 32 * 2 * math.Pi
			x, y := cx+int(math.Round(5.5*math.Cos(t))), cy+int(math.Round(4.5*math.Sin(t)))
			if a == 24 {
				continue // the way in, from the north
			}
			fence(x, y)
		}
		for yy := cy - 3; yy <= cy+3; yy++ {
			for xx := cx - 4; xx <= cx+4; xx++ {
				if m.At(xx, yy) == TGrass {
					m.Set(xx, yy, TSand)
				}
			}
		}
		bench(cx-3, cy+6, DirUp)
		bench(cx+2, cy+6, DirUp)
		sign(cx+1, cy-6)
	case s.Arena == "tourney field" || s.Arena == "royal tourney ground":
		x0, y0 := cx-12, top+4
		m.Fill(x0, y0, 24, 9, TDirt)
		for x := x0 + 4; x < x0+20; x++ {
			fence(x, y0+4) // the tilt barrier down the lists
		}
		for x := x0 + 1; x < x0+23; x += 3 {
			bench(x, y0-2, DirDown) // the stands along the north
		}
		for _, x := range []int{x0 + 1, x0 + 21} {
			t := w.put(m, OProp, x, y0+7, 2, 1, single(paintTent(), 30, 46))
			t.Name = "Pavilion"
		}
		col := uint32(0xb83c3c)
		if tl.k != nil {
			col = tl.k.Color
		}
		for _, x := range []int{x0 + 3, x0 + 20} {
			w.put(m, OBanner, x, y0-1, 0, 0, &Art{Frames: []*Img{PaintBanner(col, 0), PaintBanner(col, 1), PaintBanner(col, 2), PaintBanner(col, 3)}, OX: 5, OY: 66}).AnimRate = 5
		}
		if s.Arena == "royal tourney ground" {
			rb := w.put(m, OProp, cx, y0-3, 2, 1, single(paintTent(), 30, 46))
			rb.Name, rb.Town = "The royal stand", "royalbox"
		}
		sign(cx+2, top)
	case strings.Contains(s.Arena, "pit"):
		tl.pit(cx, top+h/2-1)
		sign(cx+3, top)
	case s.Arena == "small arena":
		cy := top + h/2
		for yy := cy - 4; yy <= cy+4; yy++ {
			for xx := cx - 7; xx <= cx+7; xx++ {
				dx, dy := float64(xx-cx)/7.5, float64(yy-cy)/4.5
				if dx*dx+dy*dy <= 1 {
					m.Set(xx, yy, TSand)
				}
			}
		}
		for a := 0; a < 40; a++ {
			t := float64(a) / 40 * 2 * math.Pi
			x, y := cx+int(math.Round(8.5*math.Cos(t))), cy+int(math.Round(5.5*math.Sin(t)))
			if a == 30 || a == 10 {
				continue // gates north and south
			}
			fence(x, y)
		}
		for x := cx - 9; x <= cx+8; x += 3 {
			bench(x, cy-8, DirDown)
			bench(x, cy+8, DirUp)
		}
		sign(cx+2, top)
	}
}

// pit: a fighting pit: a stone walk round it, raised and walled, and the
// floor below, reached only by the fighters' door under the hall.
func (tl *townLay) pit(cx, cy int) {
	w, m := tl.w, tl.m
	x0, y0, pw, ph := cx-7, cy-5, 15, 12
	for y := y0; y < y0+ph; y++ {
		for x := x0; x < x0+pw; x++ {
			i := y*m.W + x
			edge := x == x0 || x == x0+pw-1 || y == y0 || y == y0+ph-1
			inner := x >= x0+3 && x <= x0+pw-4 && y >= y0+3 && y <= y0+ph-4
			floor := x >= x0+4 && x <= x0+pw-5 && y >= y0+4 && y <= y0+ph-5
			switch {
			case floor:
				m.Set(x, y, TDirt)
				m.Height[i] = 0
			case edge || inner:
				m.Set(x, y, TRock)
				m.Height[i] = 0
			default:
				m.Set(x, y, TFloorStone) // the walk round it
				m.Height[i] = 1
			}
		}
	}
	// steps up onto the walk from the north
	for _, x := range []int{cx, cx + 1} {
		m.Set(x, y0, TStairs)
		m.Set(x, y0-1, TStairs)
	}
	door := w.put(m, OBars, cx, y0+ph-4, 1, 1, single(PaintBars(false), 16, 54))
	door.Name, door.Town = "The fighters' door", "cells"
}

// colosseum: the great stone ring, walkable from its gates to the sand,
// or the part of it the masons have raised so far.
func (tl *townLay) colosseum(cx, cy, h int) {
	w, m, s := tl.w, tl.m, tl.s
	rx, ry := 15.0, float64(h)/2-1.5
	building := s.Arena != "colosseum"
	done := 1.0
	if building {
		done = s.ArenaWork
	}
	ring := func(x, y int) (float64, float64) {
		dx, dy := float64(x-cx)/rx, float64(y-cy)/ry
		return math.Sqrt(dx*dx + dy*dy), math.Atan2(dy, dx)
	}
	gateRow := func(y int) bool { return y >= cy-1 && y <= cy+1 }
	for y := cy - int(ry) - 1; y <= cy+int(ry)+1; y++ {
		for x := cx - int(rx) - 1; x <= cx+int(rx)+1; x++ {
			if !m.In(x, y) {
				continue
			}
			rr, ang := ring(x, y)
			if rr > 1.0 {
				continue
			}
			// how far round the masons have got, from the west gate
			frac := (ang + math.Pi) / (2 * math.Pi)
			if building {
				switch {
				case rr >= 0.9 && frac <= done && !gateRow(y):
					m.Set(x, y, TRock)
				default:
					m.Set(x, y, TDirt)
				}
				continue
			}
			i := y*m.W + x
			switch {
			case gateRow(y) && (x < cx-int(rx*0.4) || x > cx+int(rx*0.4)):
				m.Set(x, y, TCobble) // the fighters' gates, east and west
			case rr >= 0.92:
				m.Set(x, y, TRock) // the outer wall
			case rr >= 0.8:
				m.Set(x, y, TCobble) // the concourse
			case rr >= 0.72:
				m.Set(x, y, TRock) // the stands' outer face, a parapet along the top
			case rr >= 0.5:
				m.Set(x, y, TFloorStone) // the seating
				m.Height[i] = 1
			case rr >= 0.42:
				m.Set(x, y, TRock) // the podium wall round the sand
			default:
				m.Set(x, y, TSand)
			}
		}
	}
	if building {
		tl.masonsYard(cx, cy, rx, ry)
		return
	}
	// the gate passages cut through the stands: a low wall either side
	for x := cx - int(rx); x <= cx+int(rx); x++ {
		for _, y := range []int{cy - 2, cy + 2} {
			if m.At(x, y) == TFloorStone {
				m.Set(x, y, TRock)
				m.Height[y*m.W+x] = 0
			}
		}
	}
	// stairs up from the concourse into the stands, north and south
	for _, sx := range []int{cx - 6, cx + 5} {
		for _, dir := range []int{-1, 1} {
			// walk out from the centre to find the stands' outer face
			for y := cy; m.In(sx, y) && y > 0 && y < m.H-1; y += dir {
				if m.At(sx, y) == TRock && m.At(sx, y-dir) == TFloorStone {
					for _, xx := range []int{sx, sx + 1} {
						yy := y
						for m.At(xx, yy) == TRock {
							m.Set(xx, yy, TStairs)
							yy += dir
						}
					}
					break
				}
			}
		}
	}
	// the entrances through the outer wall, north and south
	for _, dir := range []int{-1, 1} {
		for y := cy + dir*int(ry*0.8); m.In(cx, y) && y > 0 && y < m.H-1; y += dir {
			if m.At(cx, y) == TRock || m.At(cx+1, y) == TRock {
				m.Set(cx, y, TCobble)
				m.Set(cx+1, y, TCobble)
			} else if m.At(cx, y) == TGrass {
				break
			}
		}
	}
	// benches round the seating, the royal box on the north side
	for y := cy - int(ry); y <= cy+int(ry); y++ {
		for x := cx - int(rx); x <= cx+int(rx); x += 3 {
			rr, _ := ring(x, y)
			if rr < 0.56 || rr > 0.68 || m.At(x, y) != TFloorStone || m.At(x+1, y) != TFloorStone || gateRow(y) {
				continue
			}
			if y < cy && x >= cx-1 && x <= cx+1 {
				continue // the royal box
			}
			face := DirDown
			if y > cy {
				face = DirUp
			}
			if tl.clearOf(x, y) && tl.clearOf(x+1, y) && tl.clearOf(x, y+1) && tl.clearOf(x, y-1) {
				bn := w.put(m, OBench, x, y, 2, 1, single(PaintBench(face == DirDown), 25, 26))
				bn.addSpot(-12, -2, face, SpSit).addSpot(12, -2, face, SpSit)
				bn.Name = "Seat in the stands"
			}
		}
	}
	for y := cy - int(ry); y < cy; y++ {
		if rr, _ := ring(cx, y); rr >= 0.56 && rr <= 0.7 && m.At(cx, y) == TFloorStone {
			rb := w.put(m, OProp, cx, y, 2, 1, single(paintTent(), 30, 46))
			rb.Name, rb.Town = "The royal box", "royalbox"
			break
		}
	}
	// the cells along the west gate, where fighters wait their turn
	wx := cx - int(rx*0.85)
	for _, y := range []int{cy - 2, cy + 2} {
		if m.In(wx, y) {
			m.Set(wx, y, TCobble)
			bar := w.put(m, OBars, wx, y, 1, 1, single(PaintBars(false), 16, 54))
			bar.Name, bar.Town = "Cell door", "cells"
		}
	}
	// stalls round the concourse, and the keeper's board at the west gate
	n := 0
	for a := 0; a < 24 && n < 4; a++ {
		t := float64(a) / 24 * 2 * math.Pi
		x, y := cx+int(math.Round(rx*0.86*math.Cos(t))), cy+int(math.Round(ry*0.86*math.Sin(t)))
		if gateRow(y) || y == cy-2 || y == cy+2 {
			continue
		}
		if m.At(x, y) == TCobble && m.At(x+1, y) == TCobble && tl.clearOf(x, y) && tl.clearOf(x+1, y) && a%5 == 0 {
			st := w.put(m, OProp, x, y, 2, 1, &Art{Frames: []*Img{PaintStall(0xc86a30, n%4, 0), PaintStall(0xc86a30, n%4, 1)}, OX: 38, OY: 64})
			st.Name, st.Town, st.AnimRate = "Food stall", "market", 0.7
			n++
		}
	}
	tk := w.put(m, OProp, cx-int(rx)-2, cy+2, 0, 0, single(PaintSign(), 12, 30))
	tk.Name, tk.Town = "Ticket office", "tickets"
	// the path from the streets round to the west gate
	m.Fill(cx-int(rx)-3, cy-int(ry)-2, 2, int(ry)+3, tl.paved)
	m.Fill(cx-int(rx)-3, cy-1, 3, 3, tl.paved)
	m.Fill(cx-int(rx)-3, cy-int(ry)-2, int(rx)+4, 2, tl.paved)
	tl.arenaYard(2, cx-int(rx)-4, cy-int(ry)+4)
}

// arenaYard: the colosseum's own buildings by its west gate: the arena
// master's office, the surgeon, the armoury, and the training yard.
func (tl *townLay) arenaYard(x0, x1, laneY int) {
	w, m := tl.w, tl.m
	m.Fill(x0, laneY, x1-x0+2, 2, tl.paved)
	x := x0
	for _, b := range []struct {
		name, tag string
		kind      BKind
		bw, bh    int
		sign      int
	}{
		{"The arena master's office", "arena", BWarden, 7, 6, SignShield},
		{"The arena's surgeon", "surgeon", BHerbalist, 6, 5, SignHerb},
		{"The armoury", "armoury", BStore, 6, 5, 0},
	} {
		if x+b.bw > x1 || laneY-b.bh < 1 || !tl.free(x, laneY-b.bh, b.bw, b.bh) {
			continue
		}
		st := tl.style(b.kind, b.sign)
		st.Wall, st.WallC, st.Roof, st.RoofC = 1, 0xc8c2b4, 2, 0x4a5670
		w.facade(m, b.name, b.kind, x, laneY-b.bh, b.bw, b.bh, []int{b.bw / 2}, []int{1, b.bw - 2}, st)
		sg := w.put(m, OProp, x+b.bw/2, laneY, 0, 0, single(PaintSign(), 12, 30))
		sg.Name, sg.Town = b.name, b.tag
		x += b.bw + 1
	}
	// the training yard below the lane: posts for practice, a rack of
	// blunted blades
	ty := laneY + 3
	if x1-x0 >= 9 {
		for xx := x0; xx < x0+9; xx++ {
			for yy := ty; yy < ty+5; yy++ {
				if m.At(xx, yy) == TGrass {
					m.Set(xx, yy, TDirt)
				}
			}
		}
		for _, px := range []int{x0 + 2, x0 + 5} {
			if tl.clearOf(px, ty+1) {
				tp := w.put(m, OTrainingPost, px, ty+1, 1, 1, single(PaintTrainingPost(), 8, 33))
				tp.Name = "Training post"
			}
		}
		if tl.clearOf(x0+7, ty+1) {
			w.put(m, OProp, x0+7, ty+1, 1, 1, single(PaintWeaponRack(), 21, 45)).Name = "Rack of blunted blades"
		}
	}
}

// masonsYard: the works beside a colosseum still going up.
func (tl *townLay) masonsYard(cx, cy int, rx, ry float64) {
	w, m, s := tl.w, tl.m, tl.s
	x0, y0 := cx-int(rx)-1, cy-int(ry)-1
	for i := 0; i < 5; i++ {
		x, y := x0+2+i*2, y0-1
		if tl.clearOf(x, y) {
			w.put(m, OProp, x, y, 1, 1, single(PaintRubble(), 9, 13)).Name = "Dressed stone"
		}
	}
	if !s.ArenaPaused {
		lt := w.put(m, OProp, x0+12, y0-1, 2, 1, single(PaintLeanTo(), 32, 48))
		lt.Name = "Masons' lodge"
	}
	sg := w.put(m, OProp, cx, y0-1, 0, 0, single(PaintSiteBoard(), 8, 27))
	sg.Name, sg.Town = "The colosseum works", "works"
}

// scenery: trees and bushes on open grass, away from the ways (they're
// part of the view, not for felling or picking: nothing here is kept).
func (tl *townLay) scenery(n int, y0, y1 int) {
	w, m, r := tl.w, tl.m, tl.r
	for i, tries := 0, 0; i < n && tries < n*30; tries++ {
		x, y := 1+r.Intn(m.W-2), y0+r.Intn(max(1, y1-y0))
		ok := true
		for dy := -1; dy <= 1 && ok; dy++ {
			for dx := -1; dx <= 1 && ok; dx++ {
				ok = m.At(x+dx, y+dy) == TGrass && tl.clearOf(x+dx, y+dy)
			}
		}
		if !ok {
			continue
		}
		if r.Chance(0.6) {
			o := w.put(m, OProp, x, y, 1, 1, TreeArt(r.Intn(3), uint32(r.Intn(1<<20))))
			o.Name = "Tree"
		} else {
			o := w.put(m, OProp, x, y, 0, 0, single(PaintBush(uint32(r.Intn(1<<20)), false), 17, 25))
			o.Name = "Bush"
		}
		i++
	}
}

// paintDrainGrate: an iron grate over a street drain.
func paintDrainGrate() *Img {
	img := e.NewImage(12, 8)
	dark, iron := e.Hex(0x2a2a2e), e.Hex(0x6a6a72)
	img.FillRect(0, 0, 12, 8, iron)
	for x := 1; x < 12; x += 2 {
		img.FillRect(x, 1, 1, 6, dark)
	}
	return img
}

// ---------------------------------------------------------------------------
// Being there

// townTick: the town's lamps at dusk.
func (w *World) townTick() {
	m := w.streetsMap()
	if m == nil {
		return
	}
	on := w.lampsWant()
	for _, o := range m.Objects {
		if o.Kind == OLamp {
			o.Lit = on
		}
	}
	w.folkTick(1.0 / 60)
}

// townAction: what you can do at a place in town.
func (w *World) townAction(a *Actor, o *Object) string {
	if strings.HasPrefix(o.Town, "road:") {
		return w.roadAction(a, o) // a stop on the road (roadside_walk.go)
	}
	s := w.townHere()
	if s == nil || a != w.Player {
		return ""
	}
	p := a.P
	need := p.Relief >= 15 || p.Bowel >= 15
	switch {
	case o.Town == "gate" && w.livePlaceOf(a.Map) != nil:
		return "The road out of town"
	case o.Town == "gate":
		return "Back to the inn yard"
	case o.Town == "market":
		if w.econ().Markets[s.Name] == nil {
			return ""
		}
		return "Trade at the market"
	case o.Town == "inn":
		return "Go into " + o.Name
	case o.Town == "notices":
		return "Read the town's notices"
	case o.Town == "physician":
		return "See the physician"
	case o.Town == "temple":
		return "Pray in the " + strings.ToLower(strings.SplitN(o.Name, " ", 2)[0])
	case o.Town == "court":
		return "Go to " + strings.ToLower(o.Name[:1]) + o.Name[1:]
	case o.Town == "school":
		return "The school of physicians"
	case o.Town == "coach":
		return "The coach yard: passage on, or home"
	case o.Town == "arena":
		return "The " + strings.ToLower(o.Name) + ": ask about the games"
	case o.Town == "works":
		return "Read the board at the works"
	case o.Town == "royalbox":
		return "Look at the royal box"
	case o.Town == "cells":
		return "Look through the bars"
	case o.Town == "tickets":
		return "The ticket office"
	case o.Town == "surgeon":
		return "See the arena's surgeon"
	case o.Town == "armoury":
		return "Look into the armoury"
	case o.Town == "well", o.Town == "fountain":
		return "Drink and wash at the " + strings.ToLower(o.Name)
	case o.Town == "bath":
		return fmt.Sprintf("Bathe at the bathhouse (%d coins)", bathFee)
	case o.Town == "privy":
		if need {
			return "Use the privy"
		}
		return ""
	case o.Town == "pit":
		if need {
			return "Use the latrine pit"
		}
		return ""
	case o.Town == "latrine":
		if need {
			return "Use the public latrines"
		}
		return ""
	case strings.HasPrefix(o.Town, "guild:"):
		return "Read the board at " + o.Name
	case strings.HasPrefix(o.Town, "faith:"):
		return "Go into the " + strings.ToLower(o.Name)
	}
	return ""
}

const bathFee = 2

// takeTime: something done in town that takes a while (the game passes
// the time once the action's done).
func (w *World) takeTime(min float64) { w.wantSkip += min }

// UseTown: doing it. A result starting "town:" opens the town's menu at
// that place.
func (w *World) UseTown(a *Actor, o *Object) string {
	if strings.HasPrefix(o.Town, "road:") {
		return w.UseRoad(a, o)
	}
	s := w.townHere()
	if s == nil {
		return ""
	}
	p := a.P
	live := w.livePlaceOf(a.Map) != nil
	switch {
	case o.Town == "gate" && live:
		if w.isMinor(a) {
			return "The road out of town. Your family wouldn't have you go off along it on your own."
		}
		p.Away = s.Name // out to the inn yard, as anyone setting off is
		w.parkPlayer()
		return ""
	case o.Town == "gate":
		w.leaveStreets()
		return ""
	case live && w.isMinor(a) && (o.Town == "market" || o.Town == "inn" || o.Town == "coach" || o.Town == "court" || o.Town == "school" || o.Town == "physician"):
		return w.childAtService(a, o, s)
	case live && (o.Town == "market" || o.Town == "inn" || o.Town == "notices" || o.Town == "physician" || o.Town == "court" || o.Town == "school" || o.Town == "coach" || o.Town == "arena"):
		p.Away = s.Name // the town's services, as its menu has them; back to the streets from there
		w.parkPlayer()
		return "town:" + o.Town
	case o.Town == "market", o.Town == "inn", o.Town == "notices", o.Town == "physician", o.Town == "court", o.Town == "school", o.Town == "coach", o.Town == "arena":
		return "town:" + o.Town
	case o.Town == "temple":
		for _, f := range faithDefs {
			if h := w.holyCity(f.Key); h != nil && h.Name == s.Name {
				return "town:temple" // the pilgrimage
			}
		}
		return w.PrayAtShrine(a)
	case o.Town == "works":
		return w.worksBoard(s)
	case o.Town == "royalbox":
		k := w.Realm.K(s.Kingdom)
		who := "the crown"
		if k != nil && k.Ruler != "" {
			who = k.Ruler
		}
		return fmt.Sprintf("Cushioned seats under a canopy in the colours of %s, kept for %s and the court. An usher stands at its steps; it isn't for the likes of you.", s.Kingdom, who)
	case o.Town == "cells":
		return w.cellsLine(s)
	case o.Town == "tickets":
		return w.ticketOffice(s)
	case o.Town == "surgeon":
		return w.ArenaSurgeon(a)
	case o.Town == "armoury":
		return "Racks of blunted blades and wooden swords, shields, padded jackets and helms for the games, all under the armourer's eye. He's mending a strap and doesn't look up."
	case o.Town == "well", o.Town == "fountain":
		p.Needs.Thirst = 100
		a.St = a.MaxSt
		p.Needs.Hygiene = math.Min(100, p.Needs.Hygiene+40)
		if msg := w.FillFlasks(a, true); msg != "" {
			w.Toast(msg, 0xa0d0ff)
		}
		p.washBlood(0.6)
		w.Emit(a.Map, PSplash, o.X, o.Y-30, 10, 6, 0xa0d0ff)
		if live {
			w.choreDone("water") // the day's water, for home
			return "You drink, and draw water for home."
		}
		return "You drink, and splash the road off your face."
	case o.Town == "bath":
		if a.Coins < bathFee {
			return fmt.Sprintf("The bath-keeper wants %d coins. You haven't got them.", bathFee)
		}
		a.Coins -= bathFee
		p.Needs.Hygiene = 100
		p.cleanClothes()
		p.washBlood(1)
		p.Needs.Warmth = math.Min(100, p.Needs.Warmth+30)
		msg := "Hot water, a scrub with a brush and soft soap, and a steam until you can't remember the road. Your clothes are washed while you soak."
		if p.Relief >= 15 || p.Bowel >= 15 {
			p.relievedAll()
			msg += " The bathhouse has its latrine too."
		}
		w.takeTime(60)
		return msg
	case o.Town == "privy", o.Town == "pit", o.Town == "latrine":
		if p.Relief < 15 && p.Bowel < 15 {
			return "You don't need to just now."
		}
		p.relievedAll()
		p.Needs.Hygiene = math.Max(0, p.Needs.Hygiene-3)
		switch o.Town {
		case "pit":
			return "You use the latrine pit behind its screen, as everyone here does, and kick some earth over."
		case "latrine":
			if strings.Contains(o.Name, "garderobe") {
				return "The court's garderobe: a stone seat in a little tower built out from the wall, the drop to the conduit below. The guard at its door lets townsfolk use it on market days."
			}
			return "The public latrines: a long stone bench over running water from the conduit, and a sponge on a stick. Nobody minds the company here."
		}
		return "You use the privy."
	case strings.HasPrefix(o.Town, "guild:"):
		var i int
		fmt.Sscanf(o.Town, "guild:%d", &i)
		if i < 0 || i >= len(w.Realm.Guilds) {
			return ""
		}
		gd := w.Realm.Guilds[i]
		rep := "well thought of"
		if gd.Rep < 40 {
			rep = "not well thought of just now"
		}
		return fmt.Sprintf("The %s: %d members, %s. The board lists who's apprenticed to whom, and the prices the guild holds to.", gd.Name, gd.Members, rep)
	case strings.HasPrefix(o.Town, "faith:"):
		var i int
		fmt.Sscanf(o.Town, "faith:%d", &i)
		if i < 0 || i >= len(w.Realm.FaithHouses) {
			return ""
		}
		if h := w.Realm.FaithHouses[i]; live && h.Kind == "school" && w.isMinor(a) {
			return "#lessons" // the town's school: a child of the place sits lessons there
		}
		return w.VisitFaithHouse(a, w.Realm.FaithHouses[i])
	}
	return ""
}

// VisitFaithHouse: a house of one of the realm's faiths; an almshouse
// takes a coin for the poor, and the coin is really theirs.
func (w *World) VisitFaithHouse(a *Actor, h *FaithHouse) string {
	f := faithDef(h.Faith)
	if f == nil {
		return ""
	}
	year := StartYear + floorDiv(h.Founded, DaysPerYear)
	line := fmt.Sprintf("The %s of %s, founded in the year %d: %d brothers and sisters keep it.", h.Kind, f.Name, year, h.Members)
	switch h.Kind {
	case "almshouse":
		if a.Coins > 0 {
			a.Coins--
			h.Funds++
			w.Grow(a, "resolve", 0.2, 0)
			return line + " You put a coin in the box for the poor."
		}
		return line + " You've nothing to put in the box for the poor."
	case "temple", "monastery":
		w.PrayAtShrine(a)
		return line + " You stay a while; they're " + f.Observance + "."
	}
	return line + " Through the window, a lesson in letters and sums."
}

// worksBoard: how the colosseum's coming on.
func (w *World) worksBoard(s *Settlement) string {
	k := w.Realm.K(s.Kingdom)
	if s.Arena == "colosseum" {
		return "The works are finished."
	}
	year := StartYear + floorDiv(s.ArenaBegun, DaysPerYear)
	who := "the crown"
	if k != nil {
		who = k.Ruler
	}
	line := fmt.Sprintf("The great colosseum of %s, begun in the year %d by %s, paid for from the treasury: %d%% raised.", s.Name, year, who, int(s.ArenaWork*100))
	if s.ArenaPaused {
		why := "the treasury is empty"
		if k != nil && w.Realm.InWar(k.Name) != nil {
			why = "the masons have gone to the war"
		}
		return line + " Work has stopped: " + why + ". The stones lie where they were left."
	}
	return line + " Masons are cutting stone in the yard; they reckon a few more years."
}

// ticketOffice: when the games were last held here, by the realm's own
// record of them.
func (w *World) ticketOffice(s *Settlement) string {
	for i := len(w.Realm.News) - 1; i >= 0; i-- {
		nw := w.Realm.News[i]
		if nw.Where == s.Name && nw.Day <= w.Day() && (strings.Contains(nw.Text, "tourney") || strings.Contains(nw.Text, "tournament") || strings.Contains(nw.Text, "games") || strings.Contains(nw.Text, "colosseum")) {
			return "The shutter's down between games. A bill pasted to it: \"" + nw.Text + "\""
		}
	}
	return "The shutter's down: no games are called here at present. Seats are free to walk among until they are."
}

const surgeonFee = 3

// ArenaSurgeon: the colosseum's surgeon, used to worse than you.
func (w *World) ArenaSurgeon(a *Actor) string {
	if a.HP >= a.MaxHP && a.P.Injury.Bleed <= 0 {
		return "The surgeon looks you over: \"Not a scratch. Come back after a bout.\""
	}
	if a.Coins < surgeonFee {
		return fmt.Sprintf("The surgeon wants %d coins for the stitching and the salve.", surgeonFee)
	}
	a.Coins -= surgeonFee
	a.HP = a.MaxHP
	a.P.Injury.Bleed = 0
	return "The surgeon stitches and salves you without a word, used to worse. You're sound again."
}

// cellsLine: what's behind the bars (never shown, only told).
func (w *World) cellsLine(s *Settlement) string {
	for _, c := range w.Realm.Captives {
		if c.Where == s.Name && c.State == 0 {
			return "The guards won't let you near. Word is the cells hold captives from the war, made to fight; there's nothing you can do from here but tell someone who can."
		}
	}
	return "Small stone rooms off the gate passage, with a bench and a bucket each, where fighters wait for their bout. Empty today."
}

// townNuisance: fouling the streets, and what the town does about it.
func (w *World) townNuisance(a *Actor, s *Settlement) string {
	h := w.Hour()
	busy := 0.85
	if h < 6 || h > 21 {
		busy = 0.25
	}
	if s.Kind == "hamlet" || s.Kind == "village" {
		busy *= 0.6
	}
	if hash01(fmt.Sprintf("seen:%s:%d:%d", s.Name, w.dayIndex(), int(w.Clock))) >= busy {
		return fmt.Sprintf("You relieve yourself in the street of %s. Nobody saw. You hope.", s.Name)
	}
	switch {
	case s.Works <= 0:
		return "You relieve yourself at the side of the lane. A woman going by tuts: the pits are just over there, behind the screens."
	case s.Works == 1:
		return "You relieve yourself in the street, and a householder shouts at you from a window: what are privies for? People stare."
	}
	fine := 2 + s.Works
	if a.Coins >= fine {
		a.Coins -= fine
		return fmt.Sprintf("You relieve yourself in the street, and the watch is on you in a moment: this town keeps drains, and fouling its streets is %d coins. You pay.", fine)
	}
	w.takeTime(60)
	return "You relieve yourself in the street, and the watch catches you. You can't pay the fine, so they give you a bucket and an hour sluicing the gutter."
}

// bldsFor: the buildings standing on a map (a town's are its own).
func (w *World) bldsFor(m *Map) []*Building {
	if m != nil && m.Transient {
		return m.Facades
	}
	if m != nil && len(m.Facades) > 0 {
		// a live place: its town's buildings, and the homes lived in
		out := make([]*Building, 0, len(m.Facades)+4)
		out = append(out, m.Facades...)
		for _, b := range w.Buildings {
			if b.Map == m {
				out = append(out, b)
			}
		}
		return out
	}
	return w.Buildings
}

// townSpawnY: the main street's row (for a test's camera).
func (m *Map) townSpawnY() int { return int(m.townSpawn[1] / TS) }

// townMarketRow: the top row of the market square (for a camera).
func (w *World) townMarketRow(m *Map) int {
	for _, o := range m.Objects {
		if o.Town == "market" {
			return o.TY - 1
		}
	}
	return m.townSpawnY() - 9
}
