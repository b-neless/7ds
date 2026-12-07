package game

import (
	"fmt"
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// The day-by-day life of the country's animals: food grows and is eaten,
// predators hunt when they are hungry, animals mate in their season and
// carry or sit, the young grow up and leave, and everything dies of
// something in the end. There are no floors and no top-ups: what keeps
// the populations going is births outrunning deaths where the living is
// good, and animals moving from where it isn't.

const (
	ecoBurnIn   = 4  // years the country runs before the story starts
	ecoKeepDead = 20 // days a dead animal with no living children is remembered
)

// outerLands: the wild country round the valley, in tile-equivalents of
// meadow, woodland and water.
var outerLands = []struct {
	Name                          string
	Meadow, Forest, Water, Garden float64
	Wet                           WaterKind
}{
	{"the North Woods", 700, 5200, 120, 0, WStream},
	{"the Deep Forest", 400, 7800, 160, 0, WStream},
	{"the Eastern Hills", 3800, 1400, 90, 40, WStream},
	{"the Southern Marsh", 1600, 600, 2600, 20, WMarsh},
	{"the Western Moor", 3300, 700, 220, 20, WPeat},
	{"Kingsbridge Downs", 4200, 600, 300, 500, WRiver},
	{"the Greywood", 900, 6400, 200, 0, WStream},
	{"the Pine Hills", 2200, 4200, 150, 0, WTarn},
	{"the High Fells", 3400, 900, 250, 0, WTarn},
	{"the Fenlands", 1500, 400, 2200, 30, WMarsh},
}

// ecoValleyCols/Rows: the valley in nine parts.
const ecoValleyCols, ecoValleyRows = 3, 3

var valleyPartNames = [9]string{"the north-west of the valley", "the north of the valley", "the north-east of the valley",
	"the west of the valley", "the middle of the valley", "the east of the valley",
	"the south-west of the valley", "the south of the valley", "the south-east of the valley"}

// buildRegions measures the valley and lays out the lands round it.
func buildRegions(m *Map, trees []*Object) []*EcoRegion {
	var rs []*EcoRegion
	cw, ch := m.W/ecoValleyCols, m.H/ecoValleyRows
	for row := 0; row < ecoValleyRows; row++ {
		for col := 0; col < ecoValleyCols; col++ {
			r := &EcoRegion{ID: len(rs), Name: valleyPartNames[row*3+col], Valley: true,
				X0: col * cw, Y0: row * ch, X1: (col + 1) * cw, Y1: (row + 1) * ch}
			if col == ecoValleyCols-1 {
				r.X1 = m.W
			}
			if row == ecoValleyRows-1 {
				r.Y1 = m.H
			}
			rs = append(rs, r)
		}
	}
	for _, r := range rs {
		r.measure(m, trees)
	}
	for _, o := range outerLands {
		rs = append(rs, &EcoRegion{ID: len(rs), Name: o.Name, Meadow: o.Meadow, Forest: o.Forest, Water: o.Water, Garden: o.Garden})
	}
	link := func(a, b int) {
		rs[a].Near = append(rs[a].Near, b)
		rs[b].Near = append(rs[b].Near, a)
	}
	// the valley's parts touch their neighbours
	for i := 0; i < 9; i++ {
		if i%3 < 2 {
			link(i, i+1)
		}
		if i < 6 {
			link(i, i+3)
		}
	}
	nw, df, eh, sm, wm, kd := 9, 10, 11, 12, 13, 14
	for _, i := range []int{0, 1, 2} {
		link(i, nw)
	}
	for _, i := range []int{2, 5, 8} {
		link(i, eh)
	}
	for _, i := range []int{6, 7, 8} {
		link(i, sm)
	}
	for _, i := range []int{0, 3, 6} {
		link(i, wm)
	}
	link(nw, df)
	link(eh, kd)
	link(nw, eh)
	link(eh, sm)
	link(sm, wm)
	link(wm, nw)
	link(df, eh)
	link(sm, kd)
	gw, ph, hf, fl := 15, 16, 17, 18
	link(gw, df)
	link(gw, ph)
	link(ph, wm)
	link(ph, nw)
	link(hf, eh)
	link(hf, kd)
	link(fl, sm)
	link(fl, kd)
	link(fl, wm)
	for _, r := range rs {
		r.Agg = make([]float64, len(Species))
		r.Sick = make([]int32, len(Species))
		r.Grass, r.Browse, r.Bugs, r.Pond = r.Meadow*grassPerTile, r.Forest*browsePerTile, r.bugsK(), r.Water*pondPerTile
	}
	return rs
}

// measure counts a valley region's meadow, woods, water and gardens.
func (r *EcoRegion) measure(m *Map, trees []*Object) {
	r.Meadow, r.Forest, r.Water, r.Garden, r.Cliff = 0, 0, 0, 0, 0
	for y := r.Y0; y < r.Y1; y++ {
		for x := r.X0; x < r.X1; x++ {
			switch t := m.At(x, y); {
			case t == TCliff:
				r.Cliff++
			case m.BldAt(x, y) >= 0:
				r.Garden += 1.5
			case t == TGrass:
				r.Meadow++
			case (t == TWater || t == TDeep || t == TIce) && !m.pond[y*m.W+x]:
				r.Water++ // a stew pond's water is its own
			}
		}
	}
	for _, o := range trees {
		if !o.Hidden && o.TX >= r.X0 && o.TX < r.X1 && o.TY >= r.Y0 && o.TY < r.Y1 {
			r.Forest += treeTiles * treeGrowth(o) // a sapling is hardly woodland yet
		}
	}
}

const (
	treeTiles     = 2.5 // a tree stands for this much woodland
	grassPerTile  = 0.22
	browsePerTile = 0.35
	pondPerTile   = 0.5
)

func (r *EcoRegion) bugsK() float64 { return r.Meadow*0.05 + r.Forest*0.06 + r.Garden*0.12 }

// seasonal growth: how fast each food comes back, and how much the
// country can hold, by season.
var (
	growRate = [4]float64{0.09, 0.06, 0.03, 0.004}
	growCap  = [4]float64{1, 1, 0.75, 0.35}
	bugRate  = [4]float64{0.12, 0.12, 0.06, 0}
	bugCap   = [4]float64{1, 1, 0.6, 0.05}
)

// grow: one day's growth of each food in a region, as the year allows.
func (r *EcoRegion) grow(s int, cl EcoClimate) {
	step := func(v, k, rate float64) float64 {
		if v < k {
			return v + rate*(k-v)
		}
		return v - 0.08*(v-k) // dying back as the season turns
	}
	cap, rate := growCap[s], growRate[s]
	browse := 1.0
	switch s {
	case 0:
		f := 0.5 + 0.5*cl.Summer // a dry spring is a poor one too
		cap, rate = cap*f, rate*f
	case 1:
		cap, rate = cap*cl.Summer, rate*cl.Summer
	case 2:
		if cl.Mast {
			browse = 1.35 // acorns and beech nuts on the woodland floor
		}
	case 3:
		cap /= math.Max(0.6, cl.Winter*cl.Winter) // snow lies over the grass
	}
	r.Grass = step(r.Grass, r.Meadow*grassPerTile*cap, rate)
	r.Browse = step(r.Browse, r.Forest*browsePerTile*cap*browse, rate*0.8)
	bc := bugCap[s]
	if s == 1 {
		bc *= 0.6 + 0.4*cl.Summer
	}
	r.Bugs = step(r.Bugs, r.bugsK()*bc, bugRate[s])
	if !r.Frozen {
		r.Pond = step(r.Pond, r.Water*pondPerTile*cap, rate)
	}
}

// freezes: whether a region's water is iced over on this day of winter.
// The valley and the northern woods freeze every winter; in a hard one the
// whole country does, and earlier.
func (ec *Eco) freezes(rg *EcoRegion, sd int) bool {
	w := ec.Clim.Winter
	switch {
	case w >= 1.4:
		return sd >= iceFromDay-3
	case rg.Valley || rg.Name == "the North Woods" || rg.Name == "the Deep Forest":
		return sd >= iceFromDay-1 && (w >= 0.8 || sd >= iceFromDay+2)
	}
	return false
}

// newClimate: the year to come. Mostly fair; now and then a drought, a
// hard winter or a mast.
func (ec *Eco) newClimate() EcoClimate {
	r := &ec.Rng
	c := EcoClimate{Summer: 1 + (r.Float()+r.Float()+r.Float()-1.5)*0.18, Winter: 1 + (r.Float()+r.Float()+r.Float()-1.5)*0.3}
	if r.Chance(0.08) {
		c.Summer = r.FRange(0.55, 0.72) // a drought
	}
	if r.Chance(0.08) {
		c.Winter = r.FRange(1.45, 1.85) // a hard winter
	}
	c.Summer = math.Max(0.5, math.Min(1.2, c.Summer))
	c.Winter = math.Max(0.6, math.Min(1.9, c.Winter))
	c.Mast = r.Chance(0.3) && !ec.Clim.Mast
	return c
}

// Words: the year in a phrase ("a drought summer", "a hard winter").
func (c EcoClimate) Words() []string {
	var out []string
	if c.Summer < 0.75 {
		out = append(out, "a drought summer")
	} else if c.Summer > 1.12 {
		out = append(out, "a lush summer")
	}
	if c.Winter > 1.4 {
		out = append(out, "a hard winter")
	} else if c.Winter < 0.75 {
		out = append(out, "a mild winter")
	}
	if c.Mast {
		out = append(out, "a mast autumn")
	}
	return out
}

// --------------------------------------------------------------------------
// Founding

// founding densities: animals per unit of suitable habitat
var foundDensity = map[string]float64{"rabbit": 0.05, "deer": 0.012, "boar": 0.006, "fox": 0.0016, "hedgehog": 0.008, "duck": 0.025}

// valleyRoom: in the valley's own map, how much closer than the country's
// figures each kind can live (FIXES §61-67). The country's figures (Crowd,
// foundDensity) were set as if each tile were a patch of country, so the
// valley map, about 95 by 70 paces, held 490 rabbits, 45 roe deer, 43 boar
// and 49 foxes. A tile is a pace (a grown person stands two tiles tall),
// so here each kind keeps the room its home range needs: a rabbit's burrow
// and grazing, a deer's patch of wood, a sounder's wallow and rooting, a
// fox's territory, a hedgehog's beat round the gardens (a handful in the
// whole valley, now that every one of them comes out at dusk). The lands
// beyond the valley are measured in their own terms and keep the country's
// figures.
var valleyRoom = map[string]float64{"rabbit": 0.17, "deer": 0.08, "boar": 0.15, "fox": 0.12, "hedgehog": 0.08, "duck": 0.67}

// crowdOf: the crowding figure for a kind in a region.
func crowdOf(sp *SpeciesDef, rg *EcoRegion) float64 {
	if f, ok := valleyRoom[sp.Key]; ok && rg.Valley {
		return sp.Crowd * f
	}
	return sp.Crowd
}

// newEco: the country as it is when the story begins.
func newEco(m *Map, trees []*Object, seed uint64, startDay int) *Eco {
	return newEcoBurn(m, trees, seed, startDay, ecoBurnIn)
}

func newEcoBurn(m *Map, trees []*Object, seed uint64, startDay, burn int) *Eco {
	ec := &Eco{Rng: *e.NewRand(seed*0x9e3779b97f4a7c15 + 77), Extinct: map[string]int{}, Gone: map[string]int{}}
	// the country's own count of days runs ahead of the world's, so that the
	// years before the story are still positive days (0 means "never" in an
	// animal's record: not carrying, never bred, never ill)
	ec.Epoch = (burn + 2) * DaysPerYear
	ec.Regions = buildRegions(m, trees)
	ec.index()
	startDay += ec.Epoch
	day0 := startDay - burn*DaysPerYear
	ec.Day = day0
	ec.stockWaters(seed)
	r := &ec.Rng
	for _, rg := range ec.Regions {
		for si, s := range Species {
			hab := rg.habitat(s)
			if s.Aggregate {
				rg.Agg[si] = rg.volesK() * r.FRange(0.4, 0.7)
				continue
			}
			if s.Key == "wolf" {
				continue // packs below
			}
			x := hab * foundDensity[s.Key] * r.FRange(0.7, 1.3)
			if f, ok := valleyRoom[s.Key]; ok && rg.Valley {
				x *= f
			}
			n := int(x)
			if r.Chance(x - float64(n)) {
				n++
			}
			for i := 0; i < n; i++ {
				ec.found(si, rg.ID, day0)
			}
		}
	}
	// wolf packs: as many as the woods and their game will hold
	ec.index()
	ec.takeCensus(&ec.cen)
	for _, rg := range ec.Regions {
		packs := ec.packRoom(rg)
		if rg.Valley || packs == 0 {
			continue
		}
		for p := 0; p < packs; p++ {
			ec.foundPack(rg.ID, day0, 4+r.Intn(4))
		}
	}
	ec.index()
	ec.allotBirds()
	ec.stockBirds(seed) // after the voles and the carrion: the hawks need them
	for ec.Day < startDay {
		ec.Step()
	}
	ec.Log = nil
	return ec
}

func (rg *EcoRegion) volesK() float64 { return rg.Meadow * 0.5 }

// randomGenes: a founder's traits.
func (ec *Eco) randomGenes() Genes {
	r := &ec.Rng
	g := func() float32 { return clamp32(float32(0.5+(r.Float()+r.Float()+r.Float()-1.5)*0.25), 0, 1) }
	gn := Genes{Size: g(), Speed: g(), Fertility: g(), Resist: g(), Coat: g(), Bold: g()}
	if r.Chance(0.002) {
		gn.Mark = uint8(1 + r.Intn(2))
	}
	return gn
}

// foundAge: a founder's age, as a settled population would have them.
func (ec *Eco) foundAge(s *SpeciesDef) float64 {
	m := math.Max(2.5/s.Lifespan, s.AdultMort)
	for {
		if a := -math.Log(1-ec.Rng.Float()) / m; a < s.Lifespan*0.75 {
			return a
		}
	}
}

// found: a founding animal.
func (ec *Eco) found(si, region, day int) *Animal {
	s := Species[si]
	age := ec.foundAge(s)
	if age < s.Maturity && ec.Rng.Chance(0.6) {
		age = s.Maturity + ec.Rng.Float()*s.Maturity
	}
	a := &Animal{ID: ec.newID(), Sp: uint8(si), Sex: uint8(ec.Rng.Intn(2)), Born: int32(day - int(age*DaysPerYear)),
		Region: uint8(region), Fed: 0.7, Genes: ec.randomGenes()}
	ec.Animals = append(ec.Animals, a)
	return a
}

// foundPack: a pack and its den.
func (ec *Eco) foundPack(region, day, n int) {
	wi := spIdx("wolf")
	h := ec.makeHome(HomeDen, wi, region)
	for i := 0; i < n; i++ {
		a := ec.found(wi, region, day)
		if i < 2 {
			a.Sex = uint8(i)
			a.Born = int32(day - DaysPerYear*(3+ec.Rng.Intn(3)))
		}
		a.Home, a.Pack = h.ID, h.ID
	}
}

// makeHome: a new den, warren or nest.
func (ec *Eco) makeHome(k HomeKind, sp, region int) *AnimalHome {
	h := &AnimalHome{ID: ec.newID(), Kind: k, Sp: uint8(sp), Region: uint8(region), TX: -1, TY: -1, Made: int32(ec.Day)}
	ec.Homes = append(ec.Homes, h)
	if ec.homeByID != nil {
		ec.homeByID[h.ID] = h
	}
	if ec.place != nil {
		ec.place(h)
	}
	return h
}

// --------------------------------------------------------------------------
// The day

// census: today's living animals by region and species.
type census struct {
	in [][][]*Animal // [region][species]
}

func (ec *Eco) takeCensus(c *census) {
	if c.in == nil {
		c.in = make([][][]*Animal, len(ec.Regions))
		for i := range c.in {
			c.in[i] = make([][]*Animal, len(Species))
		}
	}
	for i := range c.in {
		for j := range c.in[i] {
			c.in[i][j] = c.in[i][j][:0]
		}
	}
	for _, a := range ec.Animals {
		if a.alive() {
			c.in[a.Region][a.Sp] = append(c.in[a.Region][a.Sp], a)
		}
	}
}

// emod: a modulus that stays positive for the days before the story began.
func emod(a, b int) int {
	m := a % b
	if m < 0 {
		m += b
	}
	return m
}

// Step lives one day.
func (ec *Eco) Step() {
	ec.Day++
	day := ec.Day
	ec.allotBirds()
	s := ec.season(day)
	if ec.byID == nil {
		ec.index()
	}
	if ec.year == nil || emod(day, DaysPerYear) == 0 {
		ec.closeYear()
	}
	if ec.Clim.Summer == 0 {
		ec.Clim = EcoClimate{Summer: 1, Winter: 1}
	}
	for _, rg := range ec.Regions {
		rg.Carrion *= 0.9 // crows, foxes, rot
		rg.Pickings *= 0.7
		rg.Frozen = rg.Water > 0 && s == 3 && ec.freezes(rg, emod(day, DaysPerSeason))
		rg.grow(s, ec.Clim)
	}
	c := &ec.cen
	ec.takeCensus(c)
	ec.indexPacks()
	ec.feed(c, day, s)
	ec.voles(s)
	ec.hunt(c, day, s)
	ec.breed(c, day, s)
	ec.mortality(day, s)
	ec.takeCensus(c)
	ec.indexPacks()
	ec.moveAbout(c, day, s)
	ec.settle(c, day)
	ec.outbreaks(c, day)
	ec.fishDay(day, s)
	ec.birdsDay(day, s)
	ec.checkGone(c, day)
	ec.checkFishGone(day)
	if y := ec.year; y != nil {
		for _, rg := range ec.Regions {
			y.Browse += rg.Browse / DaysPerYear
			y.Bugs += rg.Bugs / DaysPerYear
			y.Pond += rg.Pond / DaysPerYear
			y.Carrion += rg.Carrion / DaysPerYear
			y.Grass += rg.Grass / DaysPerYear
		}
	}
	if emod(day, DaysPerSeason) == 5 {
		ec.prune(day)
	}
}

// eatShares: what share of each food a diet takes: grass, browse, bugs, pond.
func eatShares(d Diet) [4]float64 {
	switch d {
	case DietGrazer:
		return [4]float64{1, 0, 0, 0}
	case DietBrowser:
		return [4]float64{0.35, 0.65, 0, 0}
	case DietRooter:
		return [4]float64{0.35, 0.35, 0.3, 0}
	case DietInsects:
		return [4]float64{0, 0, 1, 0}
	case DietWaterfowl:
		return [4]float64{0.25, 0, 0, 0.75}
	}
	return [4]float64{}
}

// huntMiss: the weight of finding nothing on a hunt (against each prey's
// preference times how common it is)
const huntMiss = 0.3

const biteFrac = 0.3 // the most of the standing food the animals can get at in a day

// needOf: what an animal eats today.
func (ec *Eco) needOf(a *Animal, day int) float64 {
	s := Species[a.Sp]
	age := day - int(a.Born)
	if age < s.Wean {
		return 0 // milk, or fed by the parents
	}
	// big bodies and fast legs cost food; a thick coat is a burden in
	// summer and a saving in winter
	n := s.Need * (0.75 + 0.5*float64(a.Genes.Size)) * (0.9 + 0.2*float64(a.Genes.Speed))
	if float64(age) < s.Maturity*DaysPerYear {
		n *= 0.6
	}
	if a.Sex == 0 && a.LastBred > 0 && day-int(a.LastBred) < s.Wean {
		n *= 1.5 // nursing
	}
	if ec.season(day) == 3 {
		n *= (0.85 + 0.15*ec.Clim.Winter) * (1.15 - 0.3*float64(a.Genes.Coat)) // keeping warm
	} else {
		n *= 0.95 + 0.1*float64(a.Genes.Coat)
	}
	return n
}

// edible: which foods a diet can turn to when its usual ones run short.
func edible(d Diet) [4]bool {
	switch d {
	case DietGrazer:
		return [4]bool{true, false, false, false}
	case DietBrowser:
		return [4]bool{true, true, false, false}
	case DietRooter:
		return [4]bool{true, true, true, false}
	case DietInsects:
		return [4]bool{false, false, true, false}
	case DietWaterfowl:
		return [4]bool{true, false, false, true}
	}
	return [4]bool{}
}

// feed: the grazers, browsers, rooters, insect-eaters and ducks eat. Each
// kind goes first for the foods it likes; where one runs short it makes up
// what it can from the others it will eat.
func (ec *Eco) feed(c *census, day, s int) {
	vi := spIdx("vole")
	for ri, rg := range ec.Regions {
		need := make([]float64, len(Species))
		for si, sp := range Species {
			if sp.Diet == DietHunter || sp.Aggregate {
				continue
			}
			for _, a := range c.in[ri][si] {
				if sp.Hibernates && s == 3 {
					continue
				}
				need[si] += ec.needOf(a, day)
			}
		}
		need[vi] = rg.Agg[vi] * Species[vi].Need
		food := [4]*float64{&rg.Grass, &rg.Browse, &rg.Bugs, &rg.Pond}
		var avail, demand [4]float64
		for k := 0; k < 4; k++ {
			avail[k] = *food[k] * biteFrac
		}
		if rg.Frozen {
			avail[3] = 0
		}
		for si, sp := range Species {
			sh := eatShares(sp.Diet)
			for k := 0; k < 4; k++ {
				demand[k] += need[si] * sh[k]
			}
		}
		var q [4]float64
		var spare [4]float64
		for k := 0; k < 4; k++ {
			q[k] = 1
			if demand[k] > avail[k] {
				q[k] = avail[k] / demand[k]
			}
			spare[k] = math.Max(0, avail[k]-demand[k])
		}
		sat := make([]float64, len(Species))
		eaten := [4]float64{}
		for k := 0; k < 4; k++ {
			eaten[k] = math.Min(avail[k], demand[k])
		}
		// make up shortfalls from spare food the animal will also eat
		for si, sp := range Species {
			if need[si] <= 0 {
				sat[si] = 1
				continue
			}
			sh := eatShares(sp.Diet)
			got := 0.0
			for k := 0; k < 4; k++ {
				got += need[si] * sh[k] * q[k]
			}
			short := need[si] - got
			ed := edible(sp.Diet)
			for k := 0; k < 4 && short > 1e-9; k++ {
				if !ed[k] || spare[k] <= 0 {
					continue
				}
				take := math.Min(short, spare[k])
				spare[k] -= take
				eaten[k] += take
				got += take
				short -= take
			}
			sat[si] = got / need[si]
		}
		for k := 0; k < 4; k++ {
			*food[k] = math.Max(0, *food[k]-eaten[k])
		}
		rg.foodQ = q
		rg.volesFed = sat[vi]
		for si, sp := range Species {
			if sp.Diet == DietHunter || sp.Aggregate {
				continue
			}
			eaters := ec.scratch[:0]
			for _, a := range c.in[ri][si] {
				switch {
				case sp.Hibernates && s == 3:
					a.Fed = clamp32(a.Fed-float32(0.012*ec.Clim.Winter), 0, 1) // living on its fat
				case day-int(a.Born) < sp.Wean:
					if m := ec.Animal(a.Mother); m != nil && m.alive() {
						a.Fed = clamp32(a.Fed+0.12*(m.Fed-0.4), 0, 1)
					}
				default:
					eaters = append(eaters, a)
				}
			}
			ec.share(eaters, sat[si], day, s)
			ec.scratch = eaters[:0]
		}
	}
}

// share: food that falls short isn't shared out evenly. The strongest
// (grown, big, in good condition) eat their fill and the weakest go short,
// so a lean year thins a population, starving the young and the poor and
// driving them off to look elsewhere, rather than starving every animal at
// once.
func (ec *Eco) share(eaters []*Animal, sat float64, day, s int) {
	if len(eaters) == 0 {
		return
	}
	sp := Species[eaters[0].Sp]
	feed := func(a *Animal, own float64) {
		gain := 0.1 * (own - 0.85)
		if sp.Hibernates && s == 2 {
			gain += 0.01 // fattening for winter
		}
		a.Fed = clamp32(a.Fed+float32(gain), 0, 1)
	}
	if sat >= 0.999 {
		for _, a := range eaters {
			feed(a, sat)
		}
		return
	}
	rank := func(a *Animal) float64 {
		d := (0.6 + 0.4*float64(a.Genes.Size)) * (0.7 + 0.3*float64(a.Fed)) * (0.9 + 0.2*float64(a.Genes.Bold))
		if a.ageYears(day) < sp.Maturity {
			d *= 0.55
		}
		// who wins at the feeding ground shifts from week to week
		h := uint32(a.ID)*2654435761 ^ uint32(day/7)*40503
		return d + float64(h%1000)/1000*0.15
	}
	sort.Slice(eaters, func(i, j int) bool { return rank(eaters[i]) > rank(eaters[j]) })
	total := 0.0
	for _, a := range eaters {
		total += ec.needOf(a, day)
	}
	left := total * sat
	for _, a := range eaters {
		n := ec.needOf(a, day)
		got := math.Min(n, left)
		left -= got
		own := 0.25 // scraps
		if n > 0 {
			own = math.Max(own, got/n)
		}
		feed(a, own)
	}
}

// voles: the counted population breeds, starves and dies.
func (ec *Eco) voles(s int) {
	vi := spIdx("vole")
	for _, rg := range ec.Regions {
		n := rg.Agg[vi]
		if n <= 0 {
			continue
		}
		k := rg.volesK() * growCap[s]
		born := 0.0
		if Species[vi].Breed[s] && n >= 2 {
			born = n * 0.07 * rg.volesFed * math.Max(0, 1-n/math.Max(1, k))
		}
		die := n * (0.012 + 0.05*(1-rg.volesFed))
		if s == 3 {
			die += n * 0.01
		}
		n += born - die
		if n < 1 {
			n = 0 // the last of them
		}
		rg.Agg[vi] = n
		if ec.year != nil {
			ec.year.Births[vi] += int(born)
			ec.year.Starved[vi] += int(die)
		}
	}
}

// --------------------------------------------------------------------------
// Hunting

// hunter: a pack (or one animal hunting for itself and its young).
type hunter struct {
	members []*Animal
	young   []*Animal
	home    *AnimalHome
	region  int
	sp      *SpeciesDef
}

// hunters: wolves hunt as a pack and feed the pack's cubs; foxes and
// lone wolves hunt for themselves, a vixen for her cubs as well.
func (ec *Eco) hunters(c *census, day int) []*hunter {
	var out []*hunter
	byPack := map[int32]*hunter{}
	byMother := map[int32]*hunter{}
	for ri := range ec.Regions {
		for si, sp := range Species {
			if sp.Diet != DietHunter {
				continue
			}
			for _, a := range c.in[ri][si] {
				if day-int(a.Born) < sp.Wean {
					continue
				}
				if sp.OnlyAlphas && a.Pack != 0 {
					h := byPack[a.Pack]
					if h == nil {
						h = &hunter{home: ec.HomeOf(a.Pack), region: ri, sp: sp}
						if h.home != nil {
							h.region = int(h.home.Region)
						}
						byPack[a.Pack] = h
						out = append(out, h)
					}
					h.members = append(h.members, a)
					continue
				}
				h := &hunter{members: []*Animal{a}, region: ri, sp: sp}
				byMother[a.ID] = h
				out = append(out, h)
			}
		}
	}
	for ri := range ec.Regions {
		for si, sp := range Species {
			if sp.Diet != DietHunter {
				continue
			}
			for _, a := range c.in[ri][si] {
				if day-int(a.Born) >= sp.Wean {
					continue
				}
				h := byMother[a.Mother]
				if sp.OnlyAlphas && a.Pack != 0 {
					h = byPack[a.Pack]
				}
				if h != nil {
					h.young = append(h.young, a)
				}
			}
		}
	}
	return out
}

// huntWhere: where a hunter hunts today: mostly its own range, now and
// then a foray into the country next door.
func (ec *Eco) huntWhere(region, rng int) int {
	if rng > 0 && ec.Rng.Chance(0.25) {
		near := ec.Regions[region].Near
		return near[ec.Rng.Intn(len(near))]
	}
	return region
}

// vulnerability: how easy a prey animal is to catch.
func vulnerability(a *Animal, day int) float64 {
	s := Species[a.Sp]
	v := (1.25 - 0.5*s.Speed - 0.4*float64(a.Genes.Speed-0.5)) * (1.1 - 0.2*float64(a.Genes.Size)) * (0.9 + 0.2*float64(a.Genes.Bold))
	age := a.ageYears(day)
	if age < s.Maturity {
		v *= 1.8
	} else if s.Class == "Bird" && a.Due == 0 {
		v *= 0.3 // a grown bird not sitting on eggs just flies off
	}
	if age > s.Lifespan*0.75 {
		v *= 1.6
	}
	if a.Fed < 0.35 {
		v *= 1.7
	}
	if a.Sick > 0 {
		v *= 1.5
	}
	if a.Home != 0 && (s.Home == HomeWarren || s.Home == HomeEarth) {
		v *= 0.6 // a bolt-hole at hand
	}
	return v * (1 + float64(a.Hurt))
}

const huntHalf = 14 // prey in reach at which a hunt succeeds half as often as it could

// hunt: every hunter eats what it has, and hunts if it hasn't enough.
func (ec *Eco) hunt(c *census, day, s int) {
	r := &ec.Rng
	vi := spIdx("vole")
	for _, h := range ec.hunters(c, day) {
		if len(h.members) == 0 {
			continue
		}
		need := 0.0
		for _, a := range h.members {
			need += ec.needOf(a, day)
		}
		need += float64(len(h.young)) * h.sp.Need * 0.3 // the cubs at the den
		store := float64(h.members[0].stomach)
		if h.home != nil && h.sp.OnlyAlphas {
			store = float64(h.home.Store)
		}
		// scavenge first: a winter-killed deer feeds a pack for days
		rg := ec.Regions[h.region]
		if rg.Carrion > 0 && store < need*1.5 {
			take := math.Min(rg.Carrion, need*1.5-store)
			rg.Carrion -= take
			store += take
		}
		attempts := 1 + len(h.members)/3
		if h.sp.Key == "fox" {
			attempts = 3
		}
		for t := 0; t < attempts && store < need*1.5; t++ {
			where := ec.huntWhere(h.region, h.sp.Range)
			// what to go after: preference times how much of it is about
			type opt struct {
				key  string
				prey []*Animal
				w    float64
			}
			var opts []opt
			tot := 0.0
			for _, pref := range sortedPrefs(h.sp.Prey) {
				pi := spIdx(pref.key)
				if pi < 0 {
					continue
				}
				if Species[pi].Aggregate {
					n := ec.Regions[where].Agg[pi]
					wt := pref.w * n * n / (n*n + 150*150)
					opts = append(opts, opt{pref.key, nil, wt})
					tot += wt
					continue
				}
				prey := c.in[where][pi]
				live := 0
				for _, p := range prey {
					if p.alive() {
						live++
					}
				}
				// hunters learn to look for what's common and give up on
				// what's grown scarce: a scarce prey gets a breathing space
				l := float64(live)
				hh := float64(huntHalf)
				if e := Species[pi].Elusive; e > 0 {
					hh = e
				}
				wt := pref.w * l * l / (l*l + hh*hh)
				opts = append(opts, opt{pref.key, prey, wt})
				tot += wt
			}
			if tot <= 0 {
				break
			}
			// a hunter can come home with nothing: when its prey is scarce it
			// mostly finds none, and turns to whatever else it can eat
			// (prey grown rare gets a refuge instead of being hunted out)
			if r.Chance(huntMiss / (tot + huntMiss)) {
				continue
			}
			x := r.Float() * tot
			var o opt
			for _, op := range opts {
				x -= op.w
				if x <= 0 {
					o = op
					break
				}
			}
			if o.key == "" {
				o = opts[len(opts)-1]
			}
			if o.key == "vole" {
				rg := ec.Regions[where]
				want := (need*2 - store) / Species[vi].Meat
				caught := math.Min(want, rg.Agg[vi]*0.01) * r.FRange(0.4, 1)
				rg.Agg[vi] -= caught
				store += caught * Species[vi].Meat
				if ec.year != nil {
					ec.year.Killed[vi] += int(caught)
				}
				continue
			}
			if len(o.prey) == 0 {
				continue
			}
			p := o.prey[r.Intn(len(o.prey))]
			if !p.alive() {
				continue
			}
			live := 0
			for _, q := range o.prey {
				if q.alive() {
					live++
				}
			}
			chance := 0.3 * vulnerability(p, day) * float64(live) / float64(live+huntHalf)
			if h.sp.OnlyAlphas && len(h.members) >= 3 {
				chance *= 1.6 // a pack hunts far better than a pair
			}
			chance *= 0.8 + 0.4*float64(h.members[0].Genes.Size) // a big hunter brings down more
			if r.Chance(chance) {
				ec.kill(p, day, "killed by a "+lower(lastWord(h.sp.Name)))
				meat := Species[p.Sp].Meat
				if p.ageYears(day) < Species[p.Sp].Maturity {
					meat *= 0.5
				}
				store += meat
				if Species[p.Sp].Meat >= 10 {
					// what a pack leaves at a kill: the ravens' and crows' share
					ec.Regions[p.Region].Pickings += meat * 0.12
				}
			}
		}
		// a fox finds a duck's nest
		if h.sp.Key == "fox" && s == 0 {
			for _, nh := range ec.Homes {
				if nh.Kind == HomeRiverNest && nh.Eggs > 0 && int(nh.Region) == h.region && r.Chance(0.015) {
					store += float64(nh.Eggs) * 0.15
					ec.lostClutch(nh, "eaten by a fox")
					break
				}
			}
		}
		// short of meat: worms and beetles, and berries in late summer and autumn
		if h.sp.Forage > 0 && store < need {
			rg := ec.Regions[h.region]
			want := math.Min(need-store, need*h.sp.Forage)
			got := math.Min(want, rg.Bugs*biteFrac*0.3)
			rg.Bugs -= got
			if s == 1 || s == 2 {
				b := math.Min(want-got, rg.Browse*biteFrac*0.02)
				rg.Browse -= b
				got += b
			}
			store += got
		}
		// eat
		ate := math.Min(store, need)
		store -= ate
		q := 1.0
		if need > 0 {
			q = ate / need
		}
		for _, a := range h.members {
			a.Fed = clamp32(a.Fed+float32(0.06*(q-0.85)), 0, 1) // a big hunter can go days between kills
		}
		for _, y := range h.young {
			y.Fed = clamp32(y.Fed+float32(0.12*(q-0.7)), 0, 1)
		}
		store *= 0.94 // meat spoils, and crows and foxes steal from a kill
		if h.home != nil && h.sp.OnlyAlphas {
			h.home.Store = float32(store)
		} else {
			h.members[0].stomach = float32(store)
		}
	}
}

type prefW struct {
	key string
	w   float64
}

// sortedPrefs: a hunter's preferences in a fixed order.
func sortedPrefs(m map[string]float64) []prefW {
	var out []prefW
	for _, s := range Species {
		if w, ok := m[s.Key]; ok {
			out = append(out, prefW{s.Key, w})
		}
	}
	return out
}

func lastWord(s string) string {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == ' ' {
			return s[i+1:]
		}
	}
	return s
}

// kill: an animal dies.
func (ec *Eco) kill(a *Animal, day int, cause string) {
	if !a.alive() {
		return
	}
	if cause == "" {
		cause = "died"
	}
	a.Died, a.Cause = int32(day), cause
	// a carcass left to the scavengers
	if sp := Species[a.Sp]; sp.Meat >= 10 && (len(cause) < 9 || cause[:9] != "killed by") && cause != "hunted" {
		m := sp.Meat * 0.6
		if a.ageYears(day) < sp.Maturity {
			m *= 0.4
		}
		ec.Regions[a.Region].Carrion += m
	}
	if y := ec.year; y != nil {
		switch {
		case len(cause) > 9 && cause[:9] == "killed by":
			y.Killed[a.Sp]++
		case cause == "starved", cause == "never woke from its winter sleep", cause == "orphaned":
			y.Starved[a.Sp]++
		case cause == "old age":
			y.Old[a.Sp]++
		case cause == "sickness":
			y.Ill[a.Sp]++
		case cause == "hunted":
			y.Hunted[a.Sp]++
		default:
			y.Other[a.Sp]++
		}
	}
	// a brooding duck's eggs go cold
	if h := ec.HomeOf(a.Home); h != nil && h.Eggs > 0 && h.Mother == a.ID {
		ec.lostClutch(h, "the eggs went cold")
	}
}

func (ec *Eco) lostClutch(h *AnimalHome, why string) {
	h.Eggs = 0
	if m := ec.Animal(h.Mother); m != nil && m.alive() {
		m.Due = 0
		m.Home = 0
		m.LastBred = int32(ec.Day - Species[m.Sp].Gap + 3) // she'll nest again in a few days
	}
	h.Mother = 0
}

// --------------------------------------------------------------------------
// Breeding

// kin: whether two animals share a parent, or one is the other's.
func kin(a, b *Animal) bool {
	if a.Mother == b.ID || a.Father == b.ID || b.Mother == a.ID || b.Father == a.ID {
		return true
	}
	return a.Mother != 0 && (a.Mother == b.Mother || a.Father == b.Father && a.Father != 0)
}

// alphas: a pack's breeding pair: the eldest she-wolf, and the eldest male
// not her own kin (her son only if there's no one else).
func (ec *Eco) alphas(members []*Animal, day int) (f, m *Animal) {
	for _, a := range members {
		if a.ageYears(day) >= Species[a.Sp].Maturity && a.Sex == 0 && (f == nil || a.Born < f.Born) {
			f = a
		}
	}
	var kinM *Animal
	for _, a := range members {
		if a.ageYears(day) < Species[a.Sp].Maturity || a.Sex != 1 {
			continue
		}
		if f != nil && kin(f, a) {
			if kinM == nil || a.Born < kinM.Born {
				kinM = a
			}
			continue
		}
		if m == nil || a.Born < m.Born {
			m = a
		}
	}
	if m == nil {
		m = kinM
	}
	return
}

// wantsBreeder: a pack with no breeder of this sex (or only a kinsman for
// its she-wolf) takes in a newcomer.
func (ec *Eco) wantsBreeder(pack []*Animal, sex uint8, day int) bool {
	f, m := ec.alphas(pack, day)
	if sex == 0 {
		return f == nil
	}
	return m == nil || f != nil && kin(f, m)
}

func (ec *Eco) breed(c *census, day, s int) {
	r := &ec.Rng
	for ri := range ec.Regions {
		for si, sp := range Species {
			if sp.Aggregate {
				continue
			}
			list := c.in[ri][si]
			// crowding: the more of them for the room, the fewer young
			// (stress, fights over burrows and territory, poorer milk)
			crowd := float64(len(list)) / math.Max(1, ec.Regions[ri].habitat(sp)*crowdOf(sp, ec.Regions[ri]))
			brake := math.Max(0, math.Min(1, 1.4-crowd))
			if sp.OnlyAlphas {
				// a pack's pair breeds whatever the crowd: the number of packs
				// is held by territory (settle), not by stress
				brake = 1
			}
			if sp.Breed[s] && brake > 0 {
				var males []*Animal
				for _, a := range list {
					if a.Sex == 1 && a.ageYears(day) >= sp.Maturity && a.alive() {
						males = append(males, a)
					}
				}
				for _, f := range list {
					if f.Sex != 0 || !f.alive() || f.Due != 0 || f.ageYears(day) < sp.Maturity || f.Fed < 0.42 {
						continue
					}
					if f.LastBred > 0 && day-int(f.LastBred) < sp.Gap {
						continue
					}
					var mate *Animal
					if sp.OnlyAlphas {
						if f.Pack == 0 {
							continue
						}
						var pack []*Animal
						for _, a := range list {
							if a.Pack == f.Pack {
								pack = append(pack, a)
							}
						}
						af, am := ec.alphas(pack, day)
						if af != f || am == nil {
							continue
						}
						mate = am
					} else {
						if len(males) == 0 {
							// none here: one from the country next door
							if !r.Chance(0.3) {
								continue
							}
							rg := ec.Regions[ri]
							n := rg.Near[r.Intn(len(rg.Near))]
							for _, m := range c.in[n][si] {
								if m.Sex == 1 && m.ageYears(day) >= sp.Maturity {
									males = append(males, m)
								}
							}
							if len(males) == 0 {
								continue
							}
						}
						for t := 0; t < 4; t++ {
							m := males[r.Intn(len(males))]
							if mate == nil || !kin(f, m) {
								mate = m
							}
							if !kin(f, mate) {
								break
							}
						}
					}
					// (a strong immune system is paid for in fewer young)
					p := sp.Conceive * (0.6 + 0.8*float64(f.Genes.Fertility)) * (1.1 - 0.2*float64(f.Genes.Resist)) * float64(f.Fed) * brake
					if !r.Chance(p) {
						continue
					}
					if sp.Eggs {
						ec.layEggs(f, mate, day)
					} else {
						f.Due, f.Sire = int32(day+sp.Gestation), mate.ID
					}
				}
			}
			// births
			for _, f := range list {
				if f.Sex == 0 && f.Due == int32(day) && !sp.Eggs && f.alive() {
					ec.giveBirth(f, ec.Animal(f.Sire), day)
				}
			}
		}
	}
	// eggs hatching
	for _, h := range ec.Homes {
		if h.Eggs > 0 && h.Hatch == int32(day) {
			m := ec.Animal(h.Mother)
			if m == nil || !m.alive() {
				ec.lostClutch(h, "the eggs went cold")
				continue
			}
			n := int(h.Eggs)
			if m.Fed < 0.3 {
				n = n * 2 / 3
			}
			ec.litter(m, ec.Animal(h.EggSire), n, day)
			h.Eggs, h.Mother = 0, 0
			m.Due, m.Home = 0, 0
		}
	}
}

// layEggs: a duck makes a nest and sits.
func (ec *Eco) layEggs(f, m *Animal, day int) {
	sp := Species[f.Sp]
	h := ec.makeHome(sp.Home, int(f.Sp), int(f.Region))
	h.Eggs = int16(sp.Litter[0] + ec.Rng.Intn(sp.Litter[1]-sp.Litter[0]+1))
	h.Laid, h.Hatch, h.Mother, h.EggSire = int32(day), int32(day+sp.Gestation), f.ID, m.ID
	f.Home, f.Due, f.LastBred = h.ID, h.Hatch, int32(day)
}

// giveBirth: the young are born.
func (ec *Eco) giveBirth(f, m *Animal, day int) {
	sp := Species[f.Sp]
	n := sp.Litter[0] + ec.Rng.Intn(sp.Litter[1]-sp.Litter[0]+1)
	k := (0.55 + 0.45*float64(f.Fed)) * (0.75 + 0.5*float64(f.Genes.Fertility))
	if m != nil && kin(f, m) {
		k *= 0.6 // inbred: fewer, weaker young
	}
	n = int(math.Max(1, math.Round(float64(n)*k)))
	ec.litter(f, m, n, day)
	f.Due, f.Sire, f.LastBred = 0, 0, int32(day)
}

// litter: n young come into the world.
func (ec *Eco) litter(f, m *Animal, n, day int) {
	for i := 0; i < n; i++ {
		y := &Animal{ID: ec.newID(), Sp: f.Sp, Sex: uint8(ec.Rng.Intn(2)), Born: int32(day), Mother: f.ID,
			Region: f.Region, Home: f.Home, Pack: f.Pack, Fed: 0.6, Caution: f.Caution * 0.5} // the young learn their mother's fear
		y.Genes = ec.inherit(f, m)
		if m != nil {
			y.Father = m.ID
			if kin(f, m) {
				y.Hurt = 0.2 // born weak
			}
		}
		if Species[f.Sp].Eggs {
			y.Home = 0
		}
		ec.Animals = append(ec.Animals, y)
		ec.byID[y.ID] = y
	}
	if ec.year != nil {
		ec.year.Births[f.Sp] += n
	}
}

// inherit: each trait from somewhere between the parents, now and then
// with something new.
func (ec *Eco) inherit(f, m *Animal) Genes {
	r := &ec.Rng
	if m == nil {
		m = f
	}
	mix := func(a, b float32) float32 {
		t := float32(r.Float())
		v := a*t + b*(1-t) + float32(r.FRange(-0.06, 0.06))
		return clamp32(v, 0, 1)
	}
	g := Genes{Size: mix(f.Genes.Size, m.Genes.Size), Speed: mix(f.Genes.Speed, m.Genes.Speed),
		Fertility: mix(f.Genes.Fertility, m.Genes.Fertility), Resist: mix(f.Genes.Resist, m.Genes.Resist),
		Coat: mix(f.Genes.Coat, m.Genes.Coat), Bold: mix(f.Genes.Bold, m.Genes.Bold)}
	switch {
	case f.Genes.Mark != 0 && m.Genes.Mark == f.Genes.Mark && r.Chance(0.5):
		g.Mark = f.Genes.Mark
	case (f.Genes.Mark != 0 || m.Genes.Mark != 0) && r.Chance(0.12):
		g.Mark = f.Genes.Mark | m.Genes.Mark
	case r.Chance(0.0015):
		g.Mark = uint8(1 + r.Intn(2)) // a rare new marking
	}
	return g
}

// --------------------------------------------------------------------------
// Death

func (ec *Eco) mortality(day, s int) {
	r := &ec.Rng
	for _, a := range ec.Animals {
		if !a.alive() {
			continue
		}
		sp := Species[a.Sp]
		ageD := day - int(a.Born)
		age := float64(ageD) / DaysPerYear
		// the very young need their mother (a pack looks after its own)
		if ageD < sp.Wean {
			m := ec.Animal(a.Mother)
			if (m == nil || !m.alive()) && !(sp.OnlyAlphas && ec.packAdults(a.Pack) > 0) {
				if r.Chance(0.3) {
					ec.kill(a, day, "orphaned")
				}
				continue
			}
		}
		yr := sp.AdultMort
		if age < sp.Maturity {
			yr = sp.JuvMort
		}
		// what every trait costs: breeding hard wears a body out sooner, and
		// the bold take more risks
		yr *= (0.92 + 0.16*float64(a.Genes.Fertility)) * (0.92 + 0.16*float64(a.Genes.Bold))
		if age > sp.Lifespan*0.7 {
			yr += 0.8 * (age - sp.Lifespan*0.7) / (sp.Lifespan * 0.3)
		}
		if a.Hurt > 0 {
			yr += float64(a.Hurt) * 0.5
			a.Hurt = clamp32(a.Hurt-0.01, 0, 1)
		}
		if age >= sp.Lifespan*1.1 || r.Chance(dailyRisk(yr)) {
			if age > sp.Lifespan*0.7 {
				ec.kill(a, day, "old age")
			} else {
				ec.kill(a, day, "misadventure")
			}
			continue
		}
		switch {
		case a.Fed < 0.06:
			cause := "starved"
			if sp.Hibernates && s == 3 {
				cause = "never woke from its winter sleep"
			}
			if r.Chance(0.25) {
				ec.kill(a, day, cause)
				continue
			}
		case a.Fed < 0.18:
			if r.Chance(0.03) {
				ec.kill(a, day, "starved")
				continue
			}
		}
		if rg := ec.Regions[a.Region]; rg.Sick[a.Sp] > int32(day) {
			if r.Chance(0.035 * (1 - 0.8*float64(a.Genes.Resist))) {
				ec.kill(a, day, "sickness")
				continue
			}
			a.Sick = rg.Sick[a.Sp]
		} else if a.Sick != 0 && a.Sick <= int32(day) {
			a.Sick = 0
		}
	}
}

// indexPacks: who's in which pack today.
func (ec *Eco) indexPacks() {
	if ec.packs == nil {
		ec.packs = map[int32][]*Animal{}
	}
	for k := range ec.packs {
		delete(ec.packs, k)
	}
	for _, a := range ec.Animals {
		if a.Pack != 0 && a.alive() {
			ec.packs[a.Pack] = append(ec.packs[a.Pack], a)
		}
	}
}

// dailyRisk: a yearly chance of death as a daily one (looked up, it's
// asked millions of times).
func dailyRisk(yr float64) float64 {
	if yr >= 0.99 {
		yr = 0.99
	}
	i := int(yr * 1000)
	if riskTable[i] == 0 {
		riskTable[i] = 1 - math.Pow(1-float64(i)/1000, 1.0/DaysPerYear)
	}
	return riskTable[i]
}

var riskTable [1000]float64

// packAdults: grown wolves still alive in a pack.
func (ec *Eco) packAdults(pack int32) int {
	if pack == 0 {
		return 0
	}
	n := 0
	for _, a := range ec.packs[pack] {
		if a.alive() && a.ageYears(ec.Day) >= 0.5 {
			n++
		}
	}
	return n
}

// outbreaks: crowding brings sickness.
func (ec *Eco) outbreaks(c *census, day int) {
	r := &ec.Rng
	for ri, rg := range ec.Regions {
		for si, sp := range Species {
			if sp.Aggregate || sp.Crowd <= 0 || rg.Sick[si] > int32(day) {
				continue
			}
			n := float64(len(c.in[ri][si]))
			room := math.Max(1, rg.habitat(sp)*crowdOf(sp, rg))
			if over := n/room - 1; over > 0 && r.Chance(0.02*over) {
				rg.Sick[si] = int32(day + 8 + r.Intn(10))
				if rg.Valley {
					ec.note(fmt.Sprintf("Day %d: sickness among the %s in %s.", ec.dayNo(day), sp.Plural, rg.Name))
				}
			}
		}
	}
}

// --------------------------------------------------------------------------
// Moving

func (ec *Eco) moveAbout(c *census, day, s int) {
	r := &ec.Rng
	for _, a := range ec.Animals {
		if !a.alive() {
			continue
		}
		sp := Species[a.Sp]
		rg := ec.Regions[a.Region]
		ageD := day - int(a.Born)
		if ageD < sp.Wean || a.Due != 0 && sp.Eggs {
			continue // too small to go anywhere, or sitting on eggs
		}
		mature := int(sp.Maturity * DaysPerYear)
		switch {
		case ageD == mature && r.Chance(sp.Disperse) && !(sp.OnlyAlphas && ec.packAdults(a.Pack) < 4):
			// grown: off to find a place of its own, where there's room for
			// one more (a land full to its home ranges turns it away)
			if to := rg.Near[r.Intn(len(rg.Near))]; ec.roomFor(c, sp, int(a.Sp), to) {
				ec.leave(a, to)
			}
		case sp.Migrates && rg.Frozen:
			// the water's frozen: make for open water
			ec.leave(a, ec.towardOpenWater(rg))
		case sp.Migrates && s == 0 && !rg.Valley && rg.Water > 1000 && r.Chance(0.05):
			// spring: back up the rivers
			if n := rg.Near[r.Intn(len(rg.Near))]; ec.Regions[n].Water > 0 {
				ec.leave(a, n)
			}
		case a.Fed < 0.3 && r.Chance(0.12) && !(sp.Hibernates && s == 3):
			// hungry: somewhere with more to eat
			if best := ec.betterFed(sp, rg); best >= 0 && ec.roomFor(c, sp, int(a.Sp), best) {
				ec.leave(a, best)
			}
		case sp.Key == "wolf" && a.Pack == 0 && ageD > mature && r.Chance(0.15):
			ec.leave(a, rg.Near[r.Intn(len(rg.Near))]) // a lone wolf, roaming
		case sp.OnlyAlphas && a.Pack != 0 && ageD > int(DaysPerYear) && ec.mayLeavePack(a, day):
			ec.leave(a, rg.Near[r.Intn(len(rg.Near))]) // a big or hungry pack sheds its young adults
		}
	}
}

// roomFor: whether a land has a home range free for one more of a kind.
// The valley's map is held to its kinds' home ranges (valleyRoom); the
// lands beyond take whoever comes, as before.
func (ec *Eco) roomFor(c *census, sp *SpeciesDef, si, to int) bool {
	nr := ec.Regions[to]
	if sp.OnlyAlphas || sp.Crowd <= 0 || !nr.Valley {
		return true
	}
	return float64(len(c.in[to][si])) < nr.habitat(sp)*crowdOf(sp, nr)
}

// mayLeavePack: a young wolf, not one of the breeding pair, leaves a pack
// that has grown too big, or isn't finding enough to eat.
func (ec *Eco) mayLeavePack(a *Animal, day int) bool {
	ms := ec.packMembers(a.Pack)
	f, m := ec.alphas(ms, day)
	if a == f || a == m {
		return false
	}
	fed := 0.0
	for _, x := range ms {
		fed += float64(x.Fed)
	}
	fed /= float64(max(1, len(ms)))
	p := 0.0
	if len(ms) > 8 {
		p += 0.01 * float64(len(ms)-8)
	}
	if fed < 0.5 {
		p += 0.04
	}
	return ec.Rng.Chance(p)
}

// packMembers: the living wolves of a pack.
func (ec *Eco) packMembers(pack int32) []*Animal {
	var out []*Animal
	for _, a := range ec.packs[pack] {
		if a.alive() {
			out = append(out, a)
		}
	}
	return out
}

// leave: an animal moves to another region, leaving its home behind.
func (ec *Eco) leave(a *Animal, to int) {
	if to < 0 || to == int(a.Region) {
		return
	}
	a.Region = uint8(to)
	a.Home, a.Pack = 0, 0
	a.X, a.Y = 0, 0
}

// towardOpenWater: the neighbour on the way to unfrozen water.
func (ec *Eco) towardOpenWater(rg *EcoRegion) int {
	best, bw := -1, -1.0
	for _, n := range rg.Near {
		nr := ec.Regions[n]
		w := nr.Water
		if nr.Frozen {
			w *= 0.1
		}
		if w > bw {
			best, bw = n, w
		}
	}
	return best
}

// betterFed: a neighbouring region where this kind would eat better.
func (ec *Eco) betterFed(sp *SpeciesDef, rg *EcoRegion) int {
	sh := eatShares(sp.Diet)
	score := func(x *EcoRegion) float64 {
		if sp.Diet == DietHunter {
			return x.habitat(sp)
		}
		return sh[0]*x.foodQ[0] + sh[1]*x.foodQ[1] + sh[2]*x.foodQ[2] + sh[3]*x.foodQ[3]
	}
	best, bs := -1, score(rg)+0.05
	for _, n := range rg.Near {
		if v := score(ec.Regions[n]); v > bs && ec.Regions[n].habitat(sp) > 0 {
			best, bs = n, v
		}
	}
	return best
}

// settle: homeless animals find or dig a home; lone wolves pair up and
// found a pack; empty homes fall in.
func (ec *Eco) settle(c *census, day int) {
	r := &ec.Rng
	occupants := map[int32]int{}
	for _, a := range ec.Animals {
		if a.alive() && a.Home != 0 {
			occupants[a.Home]++
		}
	}
	for ri, rg := range ec.Regions {
		for si, sp := range Species {
			if sp.Home == HomeNone || sp.Home == HomeRiverNest || sp.Aggregate {
				continue
			}
			for _, a := range c.in[ri][si] {
				if a.Home != 0 || day-int(a.Born) < sp.Wean || int(a.Region) != ri || !a.alive() {
					continue // (or it moved on today: it settles where it's going tomorrow)
				}
				if sp.Key == "wolf" {
					ec.lonerWolf(a, c.in[ri][si], rg, day)
					continue
				}
				if rg.habitat(sp) < 30 {
					continue // nowhere here to make a home
				}
				// a home of its kind here with room
				for _, h := range ec.Homes {
					if h.Kind == sp.Home && int(h.Region) == ri && occupants[h.ID] < sp.GroupMax && h.Empty == 0 {
						if sp.Social == "solitary" && occupants[h.ID] > 0 && a.ageYears(day) >= sp.Maturity {
							continue
						}
						a.Home = h.ID
						occupants[h.ID]++
						break
					}
				}
				if a.Home == 0 && r.Chance(0.3) {
					h := ec.makeHome(sp.Home, si, ri)
					a.Home = h.ID
					occupants[h.ID]++
				}
			}
		}
	}
	// empty homes fall in after a year
	keep := ec.Homes[:0]
	for _, h := range ec.Homes {
		if occupants[h.ID] > 0 || h.Eggs > 0 {
			h.Empty = 0
		} else if h.Empty == 0 {
			h.Empty = int32(day)
		}
		if h.Empty != 0 && day-int(h.Empty) > DaysPerYear || h.Kind == HomeRiverNest && h.Eggs == 0 && day-int(h.Laid) > 20 {
			delete(ec.homeByID, h.ID)
			if ec.unplace != nil {
				ec.unplace(h)
			}
			continue
		}
		keep = append(keep, h)
	}
	ec.Homes = keep
}

// packRoom: how many packs a stretch of country can hold: by the room to
// range in, and by the game there is to live on (wolves don't settle where
// there's nothing to hunt).
func (ec *Eco) packRoom(rg *EcoRegion) int {
	land := int((rg.Forest + 0.3*rg.Meadow) / 2500)
	game := 0.0
	if ec.cen.in != nil {
		for _, k := range []string{"deer", "boar"} {
			si := spIdx(k)
			game += float64(len(ec.cen.in[rg.ID][si])) * Species[si].Meat
		}
	}
	return min(land, int(game/1800))
}

// lonerWolf: a wolf with no pack finds a mate and a range, or keeps going.
func (ec *Eco) lonerWolf(a *Animal, here []*Animal, rg *EcoRegion, day int) {
	sp := Species[a.Sp]
	if a.ageYears(day) < sp.Maturity*0.9 || int((rg.Forest+0.3*rg.Meadow)/2500) == 0 {
		return
	}
	// is there room for another pack here? If not, a pack short of a
	// breeder of its sex takes it in; a small one may anyway
	dens := 0
	for _, h := range ec.Homes {
		if h.Kind == HomeDen && int(h.Region) == int(rg.ID) && h.Empty == 0 {
			dens++
		}
	}
	room := dens < ec.packRoom(rg)
	for _, h := range ec.Homes {
		if h.Kind == HomeDen && int(h.Region) == int(rg.ID) && h.Empty == 0 {
			pack := ec.packs[h.ID]
			need := ec.wantsBreeder(pack, a.Sex, day)
			if need && ec.Rng.Chance(0.5) || len(pack) < 3 && ec.Rng.Chance(0.1) {
				a.Home, a.Pack = h.ID, h.ID
				return
			}
			if !room {
				return
			}
		}
	}
	for _, b := range here {
		if room && b != a && b.Pack == 0 && b.Sex != a.Sex && b.ageYears(day) >= sp.Maturity*0.9 && !kin(a, b) {
			h := ec.makeHome(HomeDen, int(a.Sp), rg.ID)
			a.Home, a.Pack, b.Home, b.Pack = h.ID, h.ID, h.ID, h.ID
			if rg.Valley {
				ec.note(fmt.Sprintf("Day %d: a pair of wolves has made a den in %s.", ec.dayNo(day), rg.Name))
			}
			return
		}
	}
	// no one here: a pack next door short of a breeder calls it, or it
	// follows the howling of a lone wolf of the other sex
	if ec.Rng.Chance(0.3) {
		for _, n := range rg.Near {
			for _, h := range ec.Homes {
				if h.Kind == HomeDen && int(h.Region) == n && h.Empty == 0 && ec.wantsBreeder(ec.packs[h.ID], a.Sex, day) {
					ec.leave(a, n)
					return
				}
			}
		}
	}
	if ec.Rng.Chance(0.3) {
		for _, n := range rg.Near {
			for _, b := range ec.cen.in[n][a.Sp] {
				if b.alive() && b.Pack == 0 && b.Sex != a.Sex && b.ageYears(day) >= sp.Maturity*0.9 {
					ec.leave(a, n)
					return
				}
			}
		}
	}
}

// --------------------------------------------------------------------------
// Keeping count

func (ec *Eco) newYearRec(year int) *EcoYear {
	n := len(Species)
	nf := len(Fishes)
	return &EcoYear{Year: year, Pop: make([]int, n), Valley: make([]int, n), Births: make([]int, n), Starved: make([]int, n),
		Killed: make([]int, n), Old: make([]int, n), Ill: make([]int, n), Hunted: make([]int, n), Other: make([]int, n),
		FishPop: make([]int, nf), FishValley: make([]int, nf), FishCaught: make([]int, nf),
		BirdPop: make([]int, len(Birds)), BirdValley: make([]int, len(Birds))}
}

// closeYear: the year's tally goes in the record.
func (ec *Eco) closeYear() {
	if y := ec.year; y != nil {
		for si := range Species {
			y.Pop[si] = ec.Living(si, false)
			y.Valley[si] = ec.Living(si, true)
		}
		if len(y.FishPop) == len(Fishes) {
			for fi := range Fishes {
				y.FishPop[fi], y.FishValley[fi] = ec.fishCount(fi)
			}
		}
		if len(y.BirdPop) == len(Birds) {
			for bi := range Birds {
				y.BirdPop[bi], y.BirdValley[bi] = ec.birdYearCount(bi)
			}
		}
		ec.History = append(ec.History, y)
		if len(ec.History) > 400 {
			ec.History = ec.History[len(ec.History)-400:]
		}
	}
	ec.Clim = ec.newClimate()
	ec.year = ec.newYearRec(int(math.Floor(float64(ec.Day) / DaysPerYear)))
	ec.year.Clim = ec.Clim
}

// checkGone notes a species gone from the valley, or from the world.
func (ec *Eco) checkGone(c *census, day int) {
	for si, sp := range Species {
		total, valley := 0, 0
		if sp.Aggregate {
			for _, rg := range ec.Regions {
				if rg.Agg[si] >= 1 {
					total++
					if rg.Valley {
						valley++
					}
				}
			}
		} else {
			for ri, rg := range ec.Regions {
				n := len(c.in[ri][si])
				total += n
				if rg.Valley {
					valley += n
				}
			}
			for _, h := range ec.Homes {
				if int(h.Sp) == si && h.Eggs > 0 {
					total++
				}
			}
		}
		if total == 0 && ec.keptCount(si) > 0 {
			// none in the wild, but alive in someone's keeping: not lost yet
			if _, ok := ec.Gone["wild:"+sp.Key]; !ok {
				ec.Gone["wild:"+sp.Key] = day
				ec.note(fmt.Sprintf("Day %d: there are no %s left in the wild. The last of them live in captivity.", ec.dayNo(day), sp.Plural))
			}
		} else if total == 0 {
			if _, ok := ec.Extinct[sp.Key]; !ok {
				ec.Extinct[sp.Key] = day
				ec.note(fmt.Sprintf("Day %d: the last of the %s has died. There are none anywhere now.", ec.dayNo(day), sp.Plural))
			}
		} else if _, ok := ec.Gone["wild:"+sp.Key]; ok {
			delete(ec.Gone, "wild:"+sp.Key)
			ec.note(fmt.Sprintf("Day %d: %s live in the wild again.", ec.dayNo(day), capFirst(sp.Plural)))
		}
		_, gone := ec.Gone[sp.Key]
		switch {
		case valley == 0 && !gone && !sp.Migrates && !sp.Hibernates:
			ec.Gone[sp.Key] = day
			ec.note(fmt.Sprintf("Day %d: there are no %s left in the valley.", ec.dayNo(day), sp.Plural))
		case valley > 0 && gone:
			delete(ec.Gone, sp.Key)
			ec.note(fmt.Sprintf("Day %d: %s have come back to the valley.", ec.dayNo(day), capFirst(sp.Plural)))
		}
	}
}

// prune forgets the long dead, unless they're a living animal's parent.
// (Fear of people fades too, if nothing renews it.)
func (ec *Eco) prune(day int) {
	for _, a := range ec.Animals {
		if a.Caution > 0 {
			a.Caution *= 0.85
			if a.Caution < 0.01 {
				a.Caution = 0
			}
		}
	}
	parent := map[int32]bool{}
	for _, a := range ec.Animals {
		if a.alive() {
			parent[a.Mother], parent[a.Father] = true, true
		}
	}
	for _, a := range ec.Kept {
		parent[a.Mother], parent[a.Father] = true, true
	}
	keep := ec.Animals[:0]
	for _, a := range ec.Animals {
		if a.alive() || day-int(a.Died) < ecoKeepDead || parent[a.ID] || a.Name != "" {
			keep = append(keep, a)
		} else {
			delete(ec.byID, a.ID)
		}
	}
	for i := len(keep); i < len(ec.Animals); i++ {
		ec.Animals[i] = nil
	}
	ec.Animals = keep
}
