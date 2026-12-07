package game

import (
	"fmt"
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// The country's animals on the map. The ecology (ecology.go, ecosim.go)
// keeps every wild animal as a record; the valley's nine parts are drawn
// on the map, so some of their animals are put on it as creatures you can
// meet. Each creature you see is one particular record: its coat comes from
// its genes, it turns up where it was last seen, and if it dies the record
// dies with it. A part of the valley shows a creature for every so many of
// its animals (the rest are about, out of sight), and none at all when it
// has none: when the last rabbit in the west of the valley is gone, no
// rabbit appears there until one moves in or is born there.

// ecoShowRule: how many of a region's animals one creature on the map
// stands for, and the most of a kind shown in one part of the valley.
type ecoShowRule struct {
	per float64
	cap int
}

// Every one of them, now (FIXES §61-70): the valley's numbers are kept to
// what its land and the animals' home ranges hold (valleyRoom), so each
// animal can be on the map as itself, where it lives, whether anyone's
// looking or not. (Before, there were ten times as many, and one rabbit on
// the map stood for twenty-five: the rest were somewhere out of sight, and
// the ones you saw slipped away and came out again as others.)
var ecoShowRules = map[string]ecoShowRule{
	"rabbit": {1, 999},
	"deer":   {1, 999},
	"boar":   {1, 999},
	"wolf":   {1, 6},
}

// actorRec: the ecology record a creature on the map is, if any.
func actorRec(a *Actor) int32 {
	switch {
	case a.Wild != nil:
		return a.Wild.Rec
	case a.Mon != nil:
		return a.Mon.Rec
	}
	return 0
}

// ecoRegionAt: the part of the valley a point on the valley map lies in
// (-1 for anywhere else).
func (w *World) ecoRegionAt(m *Map, x, y float64) int {
	ec := w.Eco
	if ec == nil || m != w.Over {
		return -1
	}
	tx, ty := int(x)/TS, int(y)/TS
	for i := 0; i < 9 && i < len(ec.Regions); i++ {
		r := ec.Regions[i]
		if tx >= r.X0 && tx < r.X1 && ty >= r.Y0 && ty < r.Y1 {
			return i
		}
	}
	return -1
}

// inSight: whether the player would see a creature appear or vanish here.
func (w *World) inSight(m *Map, x, y float64) bool {
	p := w.Player
	return p != nil && p.Map == m && dist(p.X, p.Y, x, y) < 13*TS
}

// ecoSync puts the valley's animals on the map and takes the departed
// off: creatures whose animal died, moved away or are more than the part
// of the valley now shows go when nobody's looking; others come out. Each
// creature's whereabouts go back into its record.
func (w *World) ecoSync() {
	ec := w.eco()
	if w.Over == nil {
		return
	}
	// animals that slipped away for good leave the list
	keep := w.Actors[:0]
	for _, a := range w.Actors {
		if a.Removed && a.CarriedBy == nil && a != w.Player && actorRec(a) != 0 {
			continue
		}
		keep = append(keep, a)
	}
	for i := len(keep); i < len(w.Actors); i++ {
		w.Actors[i] = nil
	}
	w.Actors = keep
	shown := map[int32]*Actor{}
	for _, a := range w.Actors {
		if a.Mon != nil && a.Mon.Raid && a.Mon.Rec != 0 && !a.Removed {
			shown[a.Mon.Rec] = a
		}
	}
	byRegion := map[[2]int][]*Actor{} // region, species
	for _, a := range w.Actors {
		rec := actorRec(a)
		if rec == 0 || a.Removed {
			continue
		}
		an := ec.Animal(rec)
		gone := an == nil || !an.alive()
		if a.Mon != nil && a.Mon.Raid {
			if gone && !w.inSight(a.Map, a.X, a.Y) {
				a.Removed = true
			}
			continue // raiders are out of their own country till dawn
		}
		if !gone && a.Map == w.Over {
			if a.Wild != nil && int(an.Region) != a.Wild.recRegion {
				if int(an.Region) < 9 {
					// moved to another part of the valley: it goes there on
					// its own feet, to settle (FIXES §65)
					if x, y, ok := w.ecoSpot(Species[an.Sp], int(an.Region), uint64(an.ID)); ok {
						a.Wild.HomeX, a.Wild.HomeY = x, y
						a.Wild.tx, a.Wild.ty = x, y
						a.Wild.recRegion = int(an.Region)
					}
				} else {
					gone = true // out of the valley altogether: it goes when nobody's looking
				}
			} else if a.Mon != nil && int(an.Region) != a.Mon.recRegion {
				gone = true // it has moved on to other country
			}
		}
		if gone {
			if !w.inSight(a.Map, a.X, a.Y) {
				a.Removed = true
			}
			continue
		}
		// where it is now goes back into its record
		if rg := w.ecoRegionAt(a.Map, a.X, a.Y); rg >= 0 {
			an.X, an.Y, an.Region = float32(a.X), float32(a.Y), uint8(rg)
			w.setRecRegion(a, rg)
		}
		shown[rec] = a
		k := [2]int{int(an.Region), int(an.Sp)}
		byRegion[k] = append(byRegion[k], a)
	}
	day := ec.Day
	c := ec.valleyLiving()
	for ri := 0; ri < 9 && ri < len(ec.Regions); ri++ {
		for si, sp := range Species {
			rule, ok := ecoShowRules[sp.Key]
			if !ok {
				continue
			}
			recs := c[ri][si]
			want := 0
			if n := len(recs); n > 0 {
				want = int(math.Min(float64(rule.cap), math.Ceil(float64(n)/rule.per)))
			}
			have := byRegion[[2]int{ri, si}]
			// fewer about than are showing: the extras slip away unseen
			for len(have) > want {
				a := have[len(have)-1]
				have = have[:len(have)-1]
				if !w.inSight(a.Map, a.X, a.Y) {
					a.Removed = true
				}
			}
			if len(have) >= want {
				continue
			}
			// more about than showing: some come out (each one a real
			// animal of this part, not shown yet)
			sort.Slice(recs, func(i, j int) bool {
				return ecoPick(recs[i].ID, day) < ecoPick(recs[j].ID, day)
			})
			for _, an := range recs {
				if len(have) >= want {
					break
				}
				if shown[an.ID] != nil {
					continue
				}
				if a := w.materialise(an, ri); a != nil {
					shown[an.ID] = a
					have = append(have, a)
				}
			}
		}
	}
}

// placeHomes: valley homes not yet on the map get a place (a home made
// before the village's gardens were laid out, say).
func (w *World) placeHomes() {
	for _, h := range w.Eco.Homes {
		if int(h.Region) < 9 && w.homeObjs[h.ID] == nil && (h.Empty == 0 || h.TX >= 0) {
			w.placeAnimalHome(h)
		}
	}
}

// ecoTick runs each game minute: the bestiary notices what you see and
// hear, and every ten minutes the map catches up with the animals.
func (w *World) ecoTick() {
	w.bestiarySight()
	w.ecoNightSounds()
	if int(w.Clock)%10 == 0 {
		w.smallNotice()
		w.ecoSync()
	}
}

// unshownRec: an animal of a species living in a part of the valley that
// isn't on the map already (nil if there's none).
func (w *World) unshownRec(key string, region int) *Animal {
	ec := w.Eco
	if ec == nil || region < 0 {
		return nil
	}
	si := spIdx(key)
	shown := map[int32]bool{}
	for _, a := range w.Actors {
		if rec := actorRec(a); rec != 0 && !a.Removed {
			shown[rec] = true
		}
	}
	var best *Animal
	var bk uint32
	for _, an := range ec.Animals {
		if an.alive() && int(an.Sp) == si && int(an.Region) == region && !shown[an.ID] && !ec.youngAtHome(an) {
			if k := ecoPick(an.ID, ec.Day); best == nil || k < bk {
				best, bk = an, k
			}
		}
	}
	return best
}

// ecoPick: a day's shuffle of who's out and about.
func ecoPick(id int32, day int) uint32 {
	h := uint32(id)*2654435761 ^ uint32(day)*40503
	h ^= h >> 15
	return h * 2246822519
}

func (w *World) setRecRegion(a *Actor, rg int) {
	if a.Wild != nil {
		a.Wild.recRegion = rg
	}
	if a.Mon != nil {
		a.Mon.recRegion = rg
	}
}

// valleyLiving: the living animals of each part of the valley, by species.
func (ec *Eco) valleyLiving() [9][][]*Animal {
	var out [9][][]*Animal
	for i := range out {
		out[i] = make([][]*Animal, len(Species))
	}
	for _, a := range ec.Animals {
		if a.alive() && a.Region < 9 && !ec.youngAtHome(a) {
			out[a.Region][a.Sp] = append(out[a.Region][a.Sp], a)
		}
	}
	return out
}

// youngAtHome: newborns stay in the den or the nest.
func (ec *Eco) youngAtHome(a *Animal) bool {
	return ec.Day-int(a.Born) < Species[a.Sp].Wean
}

// wildKindOf: the creature a species is met as.
func wildKindOf(si int) (WildKind, bool) {
	k := Species[si].Live
	return k, k >= 0
}

// materialise puts one animal on the map: where it was last seen if that's
// still in its part of the valley, otherwise near its home or somewhere
// its kind would be. Never under the player's nose.
func (w *World) materialise(an *Animal, region int) *Actor {
	sp := Species[an.Sp]
	m := w.Over
	x, y, ok := float64(an.X), float64(an.Y), false
	if an.X != 0 && w.ecoRegionAt(m, x, y) == region && m.Walkable(int(x)/TS, int(y)/TS) && !w.inSight(m, x, y) {
		ok = sp.Key != "wolf" || math.Hypot(x/TS-60, y/TS-45.5) >= 30 && !w.nearHouses(int(x)/TS, int(y)/TS, 12)
	}
	if !ok {
		if h := w.Eco.HomeOf(an.Home); h != nil && h.TX >= 0 {
			x, y, ok = w.nearTile(int(h.TX), int(h.TY), 3, region, uint64(an.ID))
		}
	}
	if !ok && sp.Key == "wolf" && an.Pack != 0 {
		if h := w.Eco.HomeOf(an.Pack); h != nil && h.TX >= 0 && !w.nearHouses(int(h.TX), int(h.TY), 12) {
			x, y, ok = w.nearTile(int(h.TX), int(h.TY), 4, region, uint64(an.ID))
		}
	}
	if !ok {
		x, y, ok = w.ecoSpot(sp, region, uint64(an.ID))
	}
	if !ok {
		return nil
	}
	var a *Actor
	if sp.Key == "wolf" {
		a = w.SpawnWolf(m, x, y, false, false, false)
		a.Mon.Rec = an.ID
		a.Mon.recRegion = region
		if h := w.Eco.HomeOf(an.Pack); h != nil && h.TX >= 0 && !w.nearHouses(int(h.TX), int(h.TY), 12) {
			a.Mon.HomeX, a.Mon.HomeY = tileCenter(int(h.TX), int(h.TY))
		}
		a.Mon.hungerT *= 0.5 + float64(an.Fed)
	} else {
		k, live := wildKindOf(int(an.Sp))
		if !live {
			return nil
		}
		a = w.SpawnWild(m, x, y, k)
		a.Wild.Rec = an.ID
		a.Wild.recRegion = region
		a.Wild.Wary = float64(an.Caution)
		if h := w.Eco.HomeOf(an.Home); h != nil && h.TX >= 0 {
			// its own burrow, den or form is home
			a.Wild.HomeX, a.Wild.HomeY = tileCenter(int(h.TX), int(h.TY))
		}
		w.recLook(a, an)
	}
	an.X, an.Y = float32(x), float32(y)
	return a
}

// recLook: an animal's build and condition show.
func (w *World) recLook(a *Actor, an *Animal) {
	sp := Species[an.Sp]
	age := an.ageYears(w.Eco.Day)
	scale := 0.85 + 0.3*float64(an.Genes.Size)
	if age < sp.Maturity {
		scale *= 0.65 + 0.35*age/sp.Maturity
		a.Name = "Young " + lower(sp.Name)
	}
	a.MaxHP *= scale
	a.HP = a.MaxHP
	if an.Hurt > 0.3 {
		a.HP *= 1 - float64(an.Hurt)*0.5
	}
}

// nearTile: a walkable grass tile within r of (tx, ty), in the region.
func (w *World) nearTile(tx, ty, r, region int, salt uint64) (float64, float64, bool) {
	m := w.Over
	rng := e.NewRand(uint64(tx*7919+ty*104729) + uint64(w.Eco.Day) + salt*0x9e3779b97f4a7c15)
	for tries := 0; tries < 30; tries++ {
		x, y := tx+rng.Intn(2*r+1)-r, ty+rng.Intn(2*r+1)-r
		if !m.In(x, y) || !m.Walkable(x, y) || m.BldAt(x, y) >= 0 || m.At(x, y) != TGrass {
			continue
		}
		cx, cy := tileCenter(x, y)
		if w.ecoRegionAt(m, cx, cy) != region || w.inSight(m, cx, cy) {
			continue
		}
		return cx, cy, true
	}
	return 0, 0, false
}

// ecoSpot: somewhere in a part of the valley its kind would be.
func (w *World) ecoSpot(sp *SpeciesDef, region int, salt uint64) (float64, float64, bool) {
	m := w.Over
	rg := w.Eco.Regions[region]
	rng := e.NewRand(salt*0x9e3779b97f4a7c15 + uint64(w.Eco.Day))
	minHome, trees := 14.0, 0
	switch sp.Key {
	case "deer":
		minHome, trees = 20, 3
	case "boar":
		minHome, trees = 24, 3
	case "wolf":
		minHome, trees = 30, 2 // wolves keep well away from the village
	}
	for tries := 0; tries < 200; tries++ {
		tx, ty := rg.X0+rng.Intn(rg.X1-rg.X0), rg.Y0+rng.Intn(rg.Y1-rg.Y0)
		if tx < 3 || ty < 3 || tx >= m.W-3 || ty >= m.H-3 || m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 {
			continue
		}
		if math.Hypot(float64(tx)-60, float64(ty)-45.5) < minHome {
			continue
		}
		x, y := tileCenter(tx, ty)
		if w.inSight(m, x, y) {
			continue
		}
		if trees > 0 && w.treesNear(tx, ty, 4) < trees {
			continue
		}
		if sp.Key == "wolf" && w.nearHouses(tx, ty, 12) {
			continue
		}
		return x, y, true
	}
	return 0, 0, false
}

// ecoGrid: the valley's standing trees and occupied tiles, worked out once
// a day (or when a home is made) rather than for every tile tried.
type ecoGrid struct {
	trees, taken []bool
	day          int
}

func (w *World) grid() *ecoGrid {
	g := w.ecoG
	if g == nil || g.day != w.dayIndex() || len(g.trees) != w.Over.W*w.Over.H {
		m := w.Over
		g = &ecoGrid{trees: make([]bool, m.W*m.H), taken: takenTiles(m, nil), day: w.dayIndex()}
		for _, o := range m.Objects {
			if o.Kind == OTree && !o.Hidden && m.In(o.TX, o.TY) {
				g.trees[o.TY*m.W+o.TX] = true
			}
		}
		w.ecoG = g
	}
	return g
}

func (w *World) treesNear(tx, ty, r int) int {
	m, g := w.Over, w.grid()
	n := 0
	for y := ty - r; y <= ty+r; y++ {
		for x := tx - r; x <= tx+r; x++ {
			if m.In(x, y) && g.trees[y*m.W+x] {
				n++
			}
		}
	}
	return n
}

// ecoDied: a creature on the map was killed; its animal is dead.
func (w *World) ecoDied(a, src *Actor) {
	rec := actorRec(a)
	if rec == 0 || w.Eco == nil {
		return
	}
	an := w.Eco.Animal(rec)
	if an == nil || !an.alive() {
		return
	}
	cause := "killed"
	switch {
	case src != nil && (src == w.Player || src.NPC != nil):
		cause = "hunted"
	case src != nil && src.Pet != nil:
		cause = "killed by a dog"
	case src != nil && src.Mon != nil && src.Kind == KWolf:
		cause = "killed by a wolf"
		// the kill feeds the pack
		if wr := w.Eco.Animal(src.Mon.Rec); wr != nil && wr.Pack != 0 {
			if h := w.Eco.HomeOf(wr.Pack); h != nil {
				h.Store += float32(Species[an.Sp].Meat * 0.8)
			}
		}
	}
	an.X, an.Y = float32(a.X), float32(a.Y)
	w.Eco.kill(an, w.Eco.Day, cause)
	if cause == "hunted" {
		w.Eco.warn(int(an.Sp), int(an.Region), 0.08)
	}
	if src != nil && src == w.Player {
		w.beastDiscover(Species[an.Sp].Key, "hunted")
	}
}

// ecoStartled: a creature ran from the player; it remembers.
func (w *World) ecoStartled(a *Actor) {
	if w.Eco == nil || a.Wild == nil {
		return
	}
	if an := w.Eco.Animal(a.Wild.Rec); an != nil {
		an.Caution = clamp32(an.Caution+0.02, 0, 1)
		a.Wild.Wary = float64(an.Caution)
	}
}

// warn: the animals of a part of the country grow warier of people after a
// kill among them.
func (ec *Eco) warn(si, region int, by float32) {
	for _, a := range ec.Animals {
		if a.alive() && int(a.Sp) == si && int(a.Region) == region {
			a.Caution = clamp32(a.Caution+by, 0, 1)
		}
	}
}

// --------------------------------------------------------------------------
// Homes on the map

// ecoHomeObj: the map object standing for a valley home.
func (w *World) placeAnimalHome(h *AnimalHome) {
	if w.Over == nil || int(h.Region) >= 9 {
		return
	}
	if h.TX < 0 {
		tx, ty, ok := w.homeSpot(h)
		if !ok {
			return // somewhere you won't find it
		}
		h.TX, h.TY = int16(tx), int16(ty)
	}
	if w.homeObjs == nil {
		w.homeObjs = map[int32]*Object{}
	}
	if w.homeObjs[h.ID] != nil {
		return
	}
	m := w.Over
	o := &Object{Kind: OAnimalHome, Map: m, TX: int(h.TX), TY: int(h.TY), Bld: -1, Var: int(h.Kind), Flat: true}
	o.X, o.Y = tileCenter(int(h.TX), int(h.TY))
	o.Name = capFirst(homeNames[h.Kind])
	o.Art = single(PaintAnimalHome(h.Kind), 11, 8)

	o.ID = -int(h.ID) // its own numbering: the world's IDs aren't disturbed
	if w.objByID == nil {
		w.objByID = map[int]*Object{}
	}
	w.objByID[o.ID] = o
	m.Objects = append(m.Objects, o)
	w.homeObjs[h.ID] = o
	if g := w.ecoG; g != nil {
		g.taken[o.TY*m.W+o.TX] = true
	}
}

func (w *World) unplaceAnimalHome(h *AnimalHome) {
	if o := w.homeObjs[h.ID]; o != nil {
		w.RemoveObject(o)
		delete(w.homeObjs, h.ID)
	}
}

// clearEcoMap takes every animal home and creature of the ecology off the
// map (before another ecology is loaded in).
func (w *World) clearEcoMap() {
	for id, o := range w.homeObjs {
		w.RemoveObject(o)
		delete(w.homeObjs, id)
	}
	for _, a := range w.Actors {
		if actorRec(a) != 0 {
			a.Removed = true
		}
	}
}

// homeSpot: where a home of this kind is made in its part of the valley.
func (w *World) homeSpot(h *AnimalHome) (int, int, bool) {
	m := w.Over
	rg := w.Eco.Regions[h.Region]
	rng := e.NewRand(uint64(h.ID)*2654435761 + w.Seed)
	for tries := 0; tries < 300; tries++ {
		tx, ty := rg.X0+rng.Intn(rg.X1-rg.X0), rg.Y0+rng.Intn(rg.Y1-rg.Y0)
		if tx < 2 || ty < 2 || tx >= m.W-2 || ty >= m.H-2 || m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 {
			continue
		}
		if w.grid().taken[ty*m.W+tx] || w.underEaves(tx, ty) {
			continue
		}
		fromSquare := math.Hypot(float64(tx)-60, float64(ty)-45.5)
		switch h.Kind {
		case HomeWarren:
			if fromSquare < 17 || w.treesNear(tx, ty, 3) == 0 && tries < 200 {
				continue // a bank under the hedges and trees, its grazing clear of the square
			}
		case HomeDen:
			if fromSquare < 26 || w.treesNear(tx, ty, 4) < 4 || w.nearHouses(tx, ty, 14) {
				continue // deep in the woods, well away from anyone's door
			}
		case HomeEarth:
			if fromSquare < 18 || w.treesNear(tx, ty, 3) == 0 {
				continue
			}
		case HomeWallow:
			if fromSquare < 24 || w.treesNear(tx, ty, 4) < 3 {
				continue
			}
		case HomeNest:
			if !w.byGarden(tx, ty) {
				continue
			}
		case HomeRiverNest:
			if !w.byWater(tx, ty) {
				continue
			}
		}
		return tx, ty, true
	}
	return 0, 0, false
}

// underEaves: a tile beside a building, where its walls and roof would
// hide anything on the ground.
func (w *World) underEaves(tx, ty int) bool {
	m := w.Over
	for dy := -3; dy <= 1; dy++ {
		for dx := -2; dx <= 2; dx++ {
			if m.In(tx+dx, ty+dy) && m.BldAt(tx+dx, ty+dy) >= 0 {
				return true
			}
		}
	}
	return false
}

// nearHouses: a building of the valley within r tiles.
func (w *World) nearHouses(tx, ty, r int) bool {
	for _, b := range w.Buildings {
		if b.Map == w.Over && tx >= b.X-r && tx < b.X+b.W+r && ty >= b.Y-r && ty < b.Y+b.H+r {
			return true
		}
	}
	return false
}

func (w *World) byWater(tx, ty int) bool {
	m := w.Over
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if t := m.At(tx+dx, ty+dy); t == TWater || t == TDeep {
				return true
			}
		}
	}
	return false
}

func (w *World) byGarden(tx, ty int) bool {
	for _, b := range w.Buildings {
		if b.Map == w.Over && b.Kind == BHouse && tx >= b.X-3 && tx <= b.X+b.W+2 && ty >= b.Y-1 && ty <= b.Y+b.H+3 {
			return true
		}
	}
	return false
}

// PaintAnimalHome: a hole in a bank, a den under roots, a nest.
func PaintAnimalHome(k HomeKind) *Img {
	m := e.NewImage(22, 14)
	earth, dark, hole := e.Hex(0x8a6a48), e.Hex(0x5a4430), e.Hex(0x1e1610)
	bone := e.Hex(0xe8e0d0)
	switch k {
	case HomeWarren:
		// a spoil heap of pale earth and two holes
		m.FillEllipse(1, 4, 20, 9, earth)
		m.FillEllipse(3, 5, 8, 6, hole)
		m.FillEllipse(13, 7, 6, 4, hole)
		m.Set(10, 11, dark)
		m.Set(17, 4, dark)
		m.Set(19, 11, e.Hex(0x4a3a2a)) // droppings
		m.Set(1, 10, e.Hex(0x4a3a2a))
	case HomeDen:
		m.FillEllipse(0, 3, 22, 11, dark)
		m.FillEllipse(5, 4, 12, 9, hole)
		m.Line(1, 3, 8, 0, e.Hex(0x4a3424)) // roots over the mouth
		m.Line(12, 0, 20, 3, e.Hex(0x4a3424))
		m.Line(16, 12, 20, 11, bone) // a gnawed bone
		m.Set(1, 12, bone)
	case HomeEarth:
		m.FillEllipse(1, 4, 20, 10, earth)
		m.FillEllipse(6, 5, 9, 7, hole)
		m.HLine(2, 19, 12, dark)
		m.Set(18, 8, e.Hex(0xc87a3a)) // a tuft of red fur
		m.Set(19, 8, e.Hex(0xc87a3a))
	case HomeNest:
		m.FillEllipse(1, 4, 20, 10, e.Hex(0x8a5a2a)) // a heap of dead leaves
		m.FillEllipse(5, 5, 12, 6, e.Hex(0x6a4420))
		for _, p := range [][2]int{{3, 6}, {15, 7}, {9, 4}, {18, 10}, {6, 11}} {
			m.Set(p[0], p[1], e.Hex(0xb07a30))
		}
	case HomeRiverNest:
		m.FillEllipse(3, 4, 16, 9, e.Hex(0xa89a6a)) // reeds and down
		m.FillEllipse(7, 6, 8, 5, e.Hex(0x6a5a3a))
		m.FillEllipse(9, 7, 4, 3, e.Hex(0xf0ecdc))
		m.VLine(1, 0, 9, e.Hex(0x6a8a3a))
		m.VLine(20, 1, 10, e.Hex(0x6a8a3a))
		m.VLine(3, 1, 6, e.Hex(0x7a9a4a))
	case HomeWallow:
		m.FillEllipse(0, 3, 22, 11, e.Hex(0x5a4a3a)) // churned mud
		m.FillEllipse(4, 5, 14, 7, e.Hex(0x3a3028))
		m.Set(8, 7, e.Hex(0x6a7a8a)) // a puddle's shine
		m.Set(9, 7, e.Hex(0x6a7a8a))
		m.Set(2, 4, e.Hex(0x7a6a5a)) // rooted-up turf
		m.Set(19, 12, e.Hex(0x7a6a5a))
	default:
		m.FillEllipse(4, 4, 14, 8, earth)
	}
	m.Outline(cOutline)
	return m
}

// homeLook: what you can tell of a home by looking.
func (w *World) homeLook(o *Object) string {
	ec := w.Eco
	if ec == nil {
		return "A hole in the ground."
	}
	var h *AnimalHome
	for id, ho := range w.homeObjs {
		if ho == o {
			h = ec.HomeOf(id)
		}
	}
	if h == nil {
		return "Abandoned."
	}
	sp := Species[h.Sp]
	in := 0
	young := 0
	for _, a := range ec.Animals {
		if a.alive() && (a.Home == h.ID || a.Pack == h.ID) {
			in++
			if ec.youngAtHome(a) {
				young++
			}
		}
	}
	var s string
	switch {
	case h.Eggs > 0:
		s = fmt.Sprintf("A %s with %d eggs in it, still warm.", homeNames[h.Kind], h.Eggs)
	case in == 0 && h.Empty > 0:
		s = fmt.Sprintf("An old %s, empty since %s.", homeNames[h.Kind], w.agoDays(ec.Day-int(h.Empty)))
	case in == 0:
		s = fmt.Sprintf("A %s. Nothing stirs.", homeNames[h.Kind])
	case h.Kind == HomeDen:
		s = "Gnawed bones and a trodden run under the roots: a wolf den, and in use. Best not linger."
	default:
		s = fmt.Sprintf("A %s of %s. Fresh signs about it: it's lived in.", homeNames[h.Kind], sp.Plural)
	}
	if young > 0 && h.Kind != HomeDen {
		s += " You hear small things inside."
	}
	w.noteHomeFound(h)
	return s
}

func (w *World) agoDays(d int) string {
	switch {
	case d <= 1:
		return "yesterday"
	case d < DaysPerSeason:
		return fmt.Sprintf("%d days ago", d)
	case d < DaysPerYear:
		return "last season"
	}
	return "long ago"
}

// noteHomeFound: finding a home tells you about its makers (the bestiary).
func (w *World) noteHomeFound(h *AnimalHome) {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	if n := w.beastNote(Species[h.Sp].Key); n != nil {
		for _, id := range n.HomeIDs {
			if id == h.ID {
				return // this one you've found before
			}
		}
	}
	n := w.beastDiscover(Species[h.Sp].Key, "home")
	if n != nil {
		n.HomeIDs = append(n.HomeIDs, h.ID)
	}
}

// --------------------------------------------------------------------------
// Raids

// touchesValley: an outer land that borders the valley.
func (ec *Eco) touchesValley(region int) bool {
	for _, n := range ec.Regions[region].Near {
		if n < 9 {
			return true
		}
	}
	return false
}

// packRaid: a hungry pack in or next to the valley sends its grown wolves
// down on the farm by night. A well-fed pack, or none near, means no raid.
// Returns whether one began.
func (w *World) packRaid() bool {
	ec := w.Eco
	if ec == nil || w.Over == nil {
		return false
	}
	wolf := spIdx("wolf")
	type pack struct {
		den    int32
		region int
		adults []*Animal
		fed    float64
	}
	packs := map[int32]*pack{}
	var dens []int32
	for _, a := range ec.Animals {
		if !a.alive() || int(a.Sp) != wolf || a.Pack == 0 || a.ageYears(ec.Day) < 1 {
			continue
		}
		if a.Region >= 9 && !ec.touchesValley(int(a.Region)) {
			continue
		}
		p := packs[a.Pack]
		if p == nil {
			p = &pack{den: a.Pack, region: int(a.Region)}
			packs[a.Pack] = p
			dens = append(dens, a.Pack)
		}
		p.adults = append(p.adults, a)
		p.fed += float64(a.Fed)
	}
	sort.Slice(dens, func(i, j int) bool { return dens[i] < dens[j] })
	hungry := 0.55
	if w.Season() == 3 {
		hungry = 0.7 // winter: the farm's beasts are easier than deer in snow
	}
	var best *pack
	bestFed := hungry
	for _, d := range dens {
		p := packs[d]
		if f := p.fed / float64(len(p.adults)); f < bestFed {
			best, bestFed = p, f
		}
	}
	if best == nil {
		return false
	}
	x, y := w.raidEntry(best.region)
	fx, fy := tileCenter(39, 64)
	n := 0
	for _, an := range best.adults {
		if n >= 3 {
			break
		}
		var wf *Actor
		for _, a := range w.Actors {
			if a.Mon != nil && a.Mon.Rec == an.ID && !a.Removed {
				wf = a // already about: it leads the raid
			}
		}
		if wf == nil {
			wf = w.SpawnWolf(w.Over, x+w.Rng.FRange(-40, 40), y+w.Rng.FRange(-20, 20), false, false, true)
			wf.Mon.Rec = an.ID
		}
		wf.Mon.Raid = true
		wf.Mon.raidHome = best.region
		wf.Mon.HomeX, wf.Mon.HomeY = fx, fy
		n++
	}
	return n > 0
}

// raidEntry: where raiders come into the valley from their own country.
func (w *World) raidEntry(region int) (float64, float64) {
	m := w.Over
	if region < 9 {
		if h := w.Eco.HomeOf(w.packDen(region)); h != nil && h.TX >= 0 {
			return tileCenter(int(h.TX), int(h.TY))
		}
		rg := w.Eco.Regions[region]
		return tileCenter((rg.X0+rg.X1)/2, (rg.Y0+rg.Y1)/2)
	}
	switch w.Eco.Regions[region].Name {
	case "the North Woods":
		return tileCenter(30, 3)
	case "the Eastern Hills":
		return tileCenter(m.W-4, 60)
	case "the Southern Marsh":
		return tileCenter(38, m.H-4)
	}
	return tileCenter(3, 70) // the Western Moor
}

// packDen: a pack den in a region, if any.
func (w *World) packDen(region int) int32 {
	for _, h := range w.Eco.Homes {
		if h.Kind == HomeDen && int(h.Region) == region {
			return h.ID
		}
	}
	return 0
}

// raidersHome: at dawn the raiders that lived go back to their own
// country.
func (w *World) raiderHome(a *Actor) {
	if w.Eco == nil || a.Mon == nil || a.Mon.Rec == 0 {
		return
	}
	if an := w.Eco.Animal(a.Mon.Rec); an != nil && an.alive() {
		an.Region = uint8(a.Mon.raidHome)
	}
}
