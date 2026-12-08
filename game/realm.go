package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The realm beyond the valley. Thistledown is one village in Hearthmoor,
// one of several kingdoms on a generated continent. Every day, whether or
// not anyone is watching, rulers age and die, heirs quarrel, neighbours
// go to war and make peace, towns grow, plagues spread, guilds rise and
// fall and adventuring parties go out and come back (or don't).
//
// None of it is told to the player directly. News travels: a far-off event
// reaches Thistledown days later, by royal herald if it's grave, otherwise
// with the Kingsbridge caravan or a traveller at the Kettle. Until then the
// village simply doesn't know, and neither do you.
//
// The other regions exist in the simulation and on the realm map; they are
// not yet places you can walk to.

type Kingdom struct {
	Name       string
	Gov        string // kingdom, principality, theocracy, league, clanholds
	Ruler      string
	RulerAge   float64
	Heir       string
	KnownRuler string // who Thistledown believes rules (news lags)
	Capital    string
	Strength   float64 // armies, 0..100
	Wealth     float64 // 0..100
	Stability  float64 // 0..100
	Color      uint32
	Rel        map[string]float64
	Fallen     bool
	CX, CY     int
	Arena      string   `json:",omitempty"` // its custom for fighting as sport
	Laws       []string `json:",omitempty"` // its laws of late (realm_politics.go)
	GovSince   int      `json:",omitempty"`
	United     string   `json:",omitempty"` // joined to this crown, by consent
	Royal      int      `json:",omitempty"` // the crown's family's household in the records (royals.go)
}

type Settlement struct {
	Name          string
	Kingdom       string
	Kind          string // hamlet, village, town, city
	Pop           int
	Prosper       float64
	Biome         int
	X, Y          int
	Home          bool
	Plague        int // days of plague left
	Sacked        int // day it was last sacked
	Abandoned     bool
	Known         bool    // heard of in Thistledown
	Works         int     `json:",omitempty"` // sanitation: 0 pits, 1 privies, 2 drains and a bathhouse, 3 conduits and garderobes
	Arena         string  `json:",omitempty"` // its fighting ground
	ArenaWork     float64 `json:",omitempty"` // a colosseum going up (0..1)
	ArenaBegun    int     `json:",omitempty"`
	ArenaPaused   bool    `json:",omitempty"`
	Care          int     `json:",omitempty"` // 0 herb-wife, 1 herbalist, 2 infirmary, 3 hospital (medicine.go)
	Healers       int     `json:",omitempty"`
	MedSchool     bool    `json:",omitempty"`
	PlagueSeen    int     `json:",omitempty"` // the day the last sickness passed
	HadPlague     bool    `json:",omitempty"`
	Adapt         int     `json:",omitempty"` // what it has built against hazards (realm_env.go)
	Damage        float64 `json:",omitempty"` // still to rebuild
	Lesson        string  `json:",omitempty"` // the trouble it's rebuilding from
	Eroded        float64 `json:",omitempty"`
	Lost          int     `json:",omitempty"` // rows the sea has taken
	Slides        int     `json:",omitempty"`
	RoadsShut     int     `json:",omitempty"` // day its roads open again
	RoadsWhy      string  `json:",omitempty"`
	RiverMoved    int     `json:",omitempty"`
	SoilUse       float64 `json:",omitempty"` // how tired its fields are
	Left          bool    `json:",omitempty"` // abandoned, and since when
	LeftDay       int     `json:",omitempty"`
	Regrown       bool    `json:",omitempty"`
	Governor      string  `json:",omitempty"` // who governs it (realm_politics.go)
	Charter       bool    `json:",omitempty"` // elects its own mayor
	Free          bool    `json:",omitempty"` // governs itself, owing no crown
	Founder       string  `json:",omitempty"`
	FoundedDay    int     `json:",omitempty"`
	PlayerFounded bool    `json:",omitempty"`
	// the place you founded, governed by you as its elder (govern.go)
	Elder    string        `json:",omitempty"`
	Laws     []string      `json:",omitempty"`
	Dispute  *PlaceDispute `json:",omitempty"`
	DuesFrom int           `json:",omitempty"`
	Standing float64       `json:",omitempty"`
}

type War struct {
	Name    string
	A, B    string // B may be "rebels" for a civil war
	Cause   string
	Start   int
	End     int
	Score   float64 // positive favours A
	Battles int
	Dead    int
	Civil   bool
	Known   bool // word of it has reached Thistledown
}

type Guild struct {
	Name, Kind, Seat string
	Members          int
	Rep              float64
	Founded          int
	Gone             bool
}

type Party struct {
	Name    string
	Members []string
	Home    string
	Power   float64
	Fame    float64
	Job     string
	JobKind int
	Diff    float64
	Days    int
	Gone    bool
	Fate    string
}

type News struct {
	Day       int
	Arrive    int
	Text      string
	Sal       float64
	Where     string
	Delivered bool
	// effects applied in Thistledown when the news arrives
	RulerOf, NewRuler string
	War               string
	Relic             string
}

type Realm struct {
	FolkSet     bool               `json:",omitempty"` // its people made (world_folk.go)
	FolkOwed    map[string]float64 `json:",omitempty"` // births a place's rate called for that its couples haven't yet had
	FolkArrived int                `json:",omitempty"` // people who came from beyond the realm's roads to make up a count
	Births      []*BirthRecord     `json:",omitempty"` // births out in the realm, where they happened
	WorksSet    bool               `json:",omitempty"` // settlements' sanitation set (older saves: not yet)
	FerriesSet  bool               `json:",omitempty"` // the ferry crossings laid out (ferries.go)
	SendingsSet bool               `json:",omitempty"` // the mages' sendings between capitals
	W, H        int
	Biome       []uint8
	Kingdoms    []*Kingdom
	Settlements []*Settlement
	Wars        []*War
	Guilds      []*Guild
	Parties     []*Party
	News        []*News
	LastDay     int
	Seeded      bool              `json:",omitempty"` // the companies already famous when play began
	ArenasSet   bool              `json:",omitempty"`
	CareSet     bool              `json:",omitempty"`
	Econ        *Economy          `json:",omitempty"` // markets, merchants and trade runs
	Passages    []*Passage        `json:",omitempty"` // passages between places
	Routes      []*Route          `json:",omitempty"` // roads, and what's grown up along them
	Captives    []*ArenaCaptivity `json:",omitempty"`
	Pacts       []*Pact           `json:",omitempty"` // treaties, agreements and alliances (realm_politics.go)
	Foundings   []*Founding       `json:",omitempty"`
	Expeditions []*Expedition     `json:",omitempty"` // (expeditions.go)
	Camps       []*Camp           `json:",omitempty"`
	Sites       []*Site           `json:",omitempty"`
	Discoveries []*Discovery      `json:",omitempty"`
	Charted     []uint8           `json:",omitempty"` // what the valley has mapped
	NextExp     int               `json:",omitempty"`
	FaithHouses []*FaithHouse     `json:",omitempty"` // temples, monasteries, schools, almshouses (religion.go)
	Seas        []*SeaZone        `json:",omitempty"` // the seas' life (marine.go)
	FarLife     []*FarPop         `json:",omitempty"` // the far countries' small life (farlife.go)
	MarineGone  []string          `json:",omitempty"`
	owner       []int8            // derived: kingdom index per cell, -1 sea/none
}

// Continental biomes. The valley itself has its own, finer set.
const (
	RBSea uint8 = iota
	RBCoast
	RBPlains
	RBForest
	RBPine
	RBHills
	RBMountain
	RBSnow
	RBTundra
	RBDesert
	RBSavanna
	RBMarsh
	RBJungle
	RBAshland
	RBHollow
	RBLake
	NumRBiomes
)

var RBiomeNames = []string{"sea", "coast", "plains", "forest", "pine forest", "hills", "mountains", "snowfields", "tundra", "desert", "savanna", "marsh", "jungle", "ashlands", "Hollowed land", "lake"}
var rbColor = []uint32{0x3a6ab0, 0xd8cc94, 0x8cc060, 0x4a9a48, 0x3a7a5a, 0xa8a868, 0x8a8478, 0xeef2f6, 0xb8c4b0, 0xe6cc84, 0xc8bc68, 0x6a8a6a, 0x2e8a40, 0x6a5a5a, 0x7a4a9a, 0x5a8ad0}

var kingdomColors = []uint32{0xd04a3a, 0x3a6ad0, 0xd8a83a, 0x4aa86a, 0x9a4ad0, 0x3ab8b8, 0xd07ab0, 0x8a8a3a, 0x5a5ab8, 0xb86a3a}

func (r *Realm) at(x, y int) uint8 {
	if x < 0 || y < 0 || x >= r.W || y >= r.H {
		return RBSea
	}
	return r.Biome[y*r.W+x]
}

func (r *Realm) land(x, y int) bool {
	b := r.at(x, y)
	return b != RBSea && b != RBLake
}

func (r *Realm) K(name string) *Kingdom {
	for _, k := range r.Kingdoms {
		if k.Name == name {
			return k
		}
	}
	return nil
}

func (r *Realm) S(name string) *Settlement {
	for _, s := range r.Settlements {
		if strings.EqualFold(s.Name, name) {
			return s
		}
	}
	return nil
}

func (r *Realm) Home() *Settlement {
	for _, s := range r.Settlements {
		if s.Home {
			return s
		}
	}
	return nil
}

func (r *Realm) AtWar(a, b string) *War {
	for _, wr := range r.Wars {
		if wr.End == 0 && ((wr.A == a && wr.B == b) || (wr.A == b && wr.B == a)) {
			return wr
		}
	}
	return nil
}

func (r *Realm) InWar(k string) *War {
	for _, wr := range r.Wars {
		if wr.End == 0 && (wr.A == k || wr.B == k) {
			return wr
		}
	}
	return nil
}

// ownership: each land cell belongs to the nearest capital, weighted by
// strength; a kingdom's settlements also pull their surroundings.
func (r *Realm) computeOwners() {
	r.owner = make([]int8, r.W*r.H)
	for i := range r.owner {
		r.owner[i] = -1
	}
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			if !r.land(x, y) {
				continue
			}
			best, bd := -1, 1e9
			for _, s := range r.Settlements {
				if s.Abandoned {
					continue
				}
				ki := r.kidx(s.Kingdom)
				if ki < 0 || r.Kingdoms[ki].Fallen {
					continue
				}
				wgt := 1.0
				if s.Name == r.Kingdoms[ki].Capital {
					wgt = 0.75
				}
				d := math.Hypot(float64(x-s.X), float64(y-s.Y)) * wgt
				if d < bd {
					bd, best = d, ki
				}
			}
			if bd < 14 {
				r.owner[y*r.W+x] = int8(best)
			}
		}
	}
}

func (r *Realm) kidx(name string) int {
	for i, k := range r.Kingdoms {
		if k.Name == name {
			return i
		}
	}
	return -1
}

func (r *Realm) OwnerAt(x, y int) *Kingdom {
	if r.owner == nil {
		r.computeOwners()
	}
	if x < 0 || y < 0 || x >= r.W || y >= r.H {
		return nil
	}
	i := r.owner[y*r.W+x]
	if i < 0 {
		return nil
	}
	return r.Kingdoms[i]
}

// neighbours reports whether two kingdoms share a border.
func (r *Realm) neighbours(a, b *Kingdom) bool {
	if r.owner == nil {
		r.computeOwners()
	}
	ia, ib := int8(r.kidx(a.Name)), int8(r.kidx(b.Name))
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W-1; x++ {
			o1, o2 := r.owner[y*r.W+x], r.owner[y*r.W+x+1]
			if (o1 == ia && o2 == ib) || (o1 == ib && o2 == ia) {
				return true
			}
			if y < r.H-1 {
				o3 := r.owner[(y+1)*r.W+x]
				if (o1 == ia && o3 == ib) || (o1 == ib && o3 == ia) {
					return true
				}
			}
		}
	}
	return false
}

// generateRealm builds the continent from the history's random stream.
func (h *histGen) generateRealm(hearthRuler string) *Realm {
	rng := h.r
	sc := h.w.cond().realmScale() // the realm's size as asked for (worldcond.go)
	r := &Realm{W: int(math.Round(80 * sc)), H: int(math.Round(48 * sc))}
	X := func(v int) int { return int(math.Round(float64(v) * sc)) }
	n := r.W * r.H
	height := make([]float64, n)
	moist := make([]float64, n)
	blob := func(f []float64, cnt int, amp, rad float64) {
		for i := 0; i < cnt; i++ {
			cx, cy := rng.FRange(4, float64(r.W-4)), rng.FRange(4, float64(r.H-4))
			a := amp * rng.FRange(0.5, 1)
			rr := rad * rng.FRange(0.5, 1.4)
			for y := 0; y < r.H; y++ {
				for x := 0; x < r.W; x++ {
					d := math.Hypot(float64(x)-cx, (float64(y)-cy)*1.3)
					f[y*r.W+x] += a * math.Exp(-d*d/(rr*rr))
				}
			}
		}
	}
	area := sc * sc
	blob(height, int(26*area), 1, 13)
	blob(height, int(10*area), -0.6, 7)
	blob(moist, int(18*area), 1, 12)
	// the sea rings the continent
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			ex := math.Min(float64(x), float64(r.W-1-x)) / 10
			ey := math.Min(float64(y), float64(r.H-1-y)) / 7
			edge := math.Min(1, math.Min(ex, ey))
			height[y*r.W+x] *= edge
		}
	}
	// normalise
	mx := 0.0
	for _, v := range height {
		mx = math.Max(mx, v)
	}
	r.Biome = make([]uint8, n)
	for y := 0; y < r.H; y++ {
		lat := float64(y) / float64(r.H) // 0 north (cold) .. 1 south (hot)
		for x := 0; x < r.W; x++ {
			i := y*r.W + x
			hgt := height[i] / mx
			m := moist[i]
			var b uint8
			switch {
			case hgt < 0.22:
				b = RBSea
			case hgt < 0.27:
				b = RBCoast
			case hgt > 0.82:
				if lat < 0.45 {
					b = RBSnow
				} else {
					b = RBMountain
				}
			case hgt > 0.68:
				b = RBHills
				if lat < 0.2 {
					b = RBSnow
				}
			case lat < 0.16:
				b = RBTundra
			case lat < 0.32:
				b = RBPine
				if m < 0.6 {
					b = RBPlains
				}
			case lat > 0.8:
				b = RBDesert
				if m > 1.1 {
					b = RBJungle
				} else if m > 0.7 {
					b = RBSavanna
				}
			default:
				switch {
				case m > 1.3:
					b = RBMarsh
				case m > 0.75:
					b = RBForest
				default:
					b = RBPlains
				}
			}
			r.Biome[i] = b
		}
	}
	// a few lakes, an ashland where the Dominion burned, and the Hollowing
	for i := 0; i < 4; i++ {
		x, y := rng.Intn(r.W), rng.Intn(r.H)
		if r.land(x, y) {
			r.Biome[y*r.W+x] = RBLake
			if r.land(x+1, y) {
				r.Biome[y*r.W+x+1] = RBLake
			}
		}
	}
	paint := func(b uint8, cx, cy, rad int) {
		for y := cy - rad; y <= cy+rad; y++ {
			for x := cx - rad; x <= cx+rad; x++ {
				if r.land(x, y) && (x-cx)*(x-cx)+(y-cy)*(y-cy) <= rad*rad && rng.Chance(0.8) {
					r.Biome[y*r.W+x] = b
				}
			}
		}
	}
	paint(RBAshland, X(20)+rng.Intn(X(40)), X(14)+rng.Intn(X(20)), 4)
	paint(RBHollow, X(52)+rng.Intn(X(14)), X(8)+rng.Intn(X(10)), 3)

	// kingdoms: Hearthmoor near the middle, others around it
	landCell := func(cx, cy, spread int) (int, int) {
		for t := 0; t < 400; t++ {
			x := cx + rng.Intn(spread*2+1) - spread
			y := cy + rng.Intn(spread*2+1) - spread
			if r.land(x, y) && r.at(x, y) != RBMountain && r.at(x, y) != RBSnow {
				return x, y
			}
		}
		for y := 0; y < r.H; y++ {
			for x := 0; x < r.W; x++ {
				if r.land(x, y) {
					return x, y
				}
			}
		}
		return cx, cy
	}
	govs := []string{"principality", "theocracy", "merchant league", "clanholds", "kingdom"}
	centres := [][2]int{{40, 26}, {18, 14}, {62, 14}, {16, 36}, {64, 36}, {40, 8}, {40, 42}}
	nk := 5
	if h.w.cond().Size == 2 {
		nk = 7 // a vast realm has room for more
	}
	for i := range centres {
		centres[i] = [2]int{X(centres[i][0]), X(centres[i][1])}
	}
	for i := 0; i < nk; i++ {
		k := &Kingdom{Rel: map[string]float64{}, Color: kingdomColors[i]}
		if i == 0 {
			k.Name, k.Gov, k.Ruler, k.Capital = "Hearthmoor", "kingdom", hearthRuler, "Kingsbridge"
		} else {
			k.Name = h.name(2)
			k.Gov = govs[(i-1+rng.Intn(2))%len(govs)]
			k.Ruler = h.name(1) + " " + h.pick("the Elder", "the Young", "Goldhand", "the Pious", "of the Marches", "Redbeard", "the Patient", "Halfmoon")
			k.Capital = h.name(2)
		}
		k.KnownRuler = k.Ruler
		k.RulerAge = rng.FRange(28, 66)
		k.Heir = h.name(1) + " " + h.pick("the Younger", "of "+k.Capital, "Brightblade", "the Quiet")
		k.Strength = rng.FRange(35, 75)
		k.Wealth = rng.FRange(35, 75)
		k.Stability = rng.FRange(45, 80)
		k.CX, k.CY = landCell(centres[i][0], centres[i][1], 6)
		r.Kingdoms = append(r.Kingdoms, k)
		r.Settlements = append(r.Settlements, &Settlement{Name: k.Capital, Kingdom: k.Name, Kind: "city", Pop: 3000 + rng.Intn(6000), Prosper: k.Wealth, X: k.CX, Y: k.CY, Biome: int(r.at(k.CX, k.CY)), Known: i == 0})
	}
	for _, a := range r.Kingdoms {
		for _, b := range r.Kingdoms {
			if a != b {
				if v, ok := b.Rel[a.Name]; ok {
					a.Rel[b.Name] = v
				} else {
					a.Rel[b.Name] = rng.FRange(-45, 40)
				}
			}
		}
	}
	// towns and villages
	used := func(x, y int) bool {
		for _, s := range r.Settlements {
			if abs(s.X-x)+abs(s.Y-y) < 4 {
				return true
			}
		}
		return false
	}
	for _, k := range r.Kingdoms {
		cnt := 4 + rng.Intn(4)
		for i := 0; i < cnt; i++ {
			for t := 0; t < 60; t++ {
				x, y := landCell(k.CX, k.CY, X(11))
				if used(x, y) {
					continue
				}
				kind, pop := "village", 80+rng.Intn(300)
				if rng.Chance(0.35) {
					kind, pop = "town", 600+rng.Intn(1800)
				} else if rng.Chance(0.3) {
					kind, pop = "hamlet", 15+rng.Intn(60)
				}
				r.Settlements = append(r.Settlements, &Settlement{Name: h.name(2), Kingdom: k.Name, Kind: kind, Pop: pop, Prosper: k.Wealth + rng.FRange(-15, 15), X: x, Y: y, Biome: int(r.at(x, y))})
				break
			}
		}
	}
	// Thistledown, a short way from Kingsbridge
	hk := r.Kingdoms[0]
	for t := 0; t < 200; t++ {
		x, y := landCell(hk.CX+4, hk.CY-3, 3)
		if !used(x, y) || t > 150 {
			r.Settlements = append(r.Settlements, &Settlement{Name: "Thistledown", Kingdom: "Hearthmoor", Kind: "village", Pop: 60, Prosper: 55, X: x, Y: y, Home: true, Known: true, Biome: int(r.at(x, y))})
			break
		}
	}
	// guilds in the bigger places
	kinds := []string{"merchants", "mages", "masons", "healers", "thieves", "adventurers"}
	for _, s := range r.Settlements {
		if s.Kind == "city" || (s.Kind == "town" && rng.Chance(0.3)) {
			kd := kinds[rng.Intn(len(kinds))]
			r.Guilds = append(r.Guilds, &Guild{Name: guildName(h, kd), Kind: kd, Seat: s.Name, Members: 10 + rng.Intn(80), Rep: rng.FRange(20, 70), Founded: StartYear - rng.Intn(200)})
		}
	}
	r.computeOwners()
	for _, s := range r.Settlements {
		if s.Kingdom == "Hearthmoor" && (s.Kind == "city" || s.Kind == "town") {
			s.Known = true
		}
	}
	for _, k := range r.Kingdoms {
		if s := r.S(k.Capital); s != nil {
			s.Known = true
		}
	}
	return r
}

func guildName(h *histGen, kind string) string {
	switch kind {
	case "merchants":
		return "the " + h.pick("Gilded", "Silver Road", "Copper Scale", "Honest Measure") + " Company"
	case "mages":
		return "the " + h.pick("Circle", "Collegium", "Lantern Society", "Order") + " of " + h.name(1)
	case "masons":
		return "the Brotherhood of the " + h.pick("Plumb Line", "Keystone", "Square")
	case "healers":
		return "the " + h.pick("Sisters", "Hands", "Order") + " of the " + h.pick("Willow", "Dawn Thread", "Clean Water")
	case "thieves":
		return "the " + h.pick("Quiet Hands", "Lampless", "Night Market", "Unseen")
	}
	return "the " + h.pick("Silver", "Iron", "Last", "Wandering", "Ash") + " " + h.pick("Lanterns", "Company", "Wolves", "Oath")
}

// realmRand gives each day its own reproducible dice.
func (w *World) realmRand(day int) *e.Rand {
	return e.NewRand(w.Seed*7919 + uint64(day)*104729 + 17)
}

// distance in days of travel from Thistledown
func (r *Realm) travelDays(s *Settlement) int {
	h := r.Home()
	if h == nil || s == nil {
		return 3
	}
	return max(1, int(math.Hypot(float64(s.X-h.X), float64(s.Y-h.Y))/5))
}

func (w *World) realmNews(day int, where *Settlement, sal float64, k HistKind, text string) *News {
	r := w.Realm
	if text != "" {
		text = strings.ToUpper(text[:1]) + text[1:]
	}
	h := w.ChronicleKind(k, int(math.Min(4, 1+sal*3)), text)
	h.Remote = true
	h.Place = ""
	nw := &News{Day: day, Text: text, Sal: sal}
	if where != nil {
		nw.Where = where.Name
		h.Place = where.Name
		nw.Arrive = day + r.travelDays(where)
	} else {
		nw.Arrive = day + 3
	}
	r.News = append(r.News, nw)
	if len(r.News) > 400 {
		r.News = r.News[len(r.News)-300:]
	}
	return nw
}

// realmDay advances the continent by one day.
func (w *World) realmDay() {
	r := w.Realm
	if r == nil {
		return
	}
	day := w.Day()
	if day <= r.LastDay {
		return
	}
	r.LastDay = day
	w.realmDayAt(day)
}

// realmDayAt: one day of the realm (in play, or before it).
func (w *World) realmDayAt(day int) {
	r := w.Realm
	if !r.Seeded {
		r.Seeded = true
		w.seedParties(day)
	}
	rng := w.realmRand(day)
	w.realmToday = day
	idx := w.folkToday(day)
	w.seedFolk(idx)      // its people, once (world_folk.go)
	w.folkBirthsDue(idx) // babies born today, wherever their mothers are
	w.folkRoadsDay(idx)  // and those on the road who get where they were going
	if r.FolkSet {
		w.folkChildhoodsDay(idx) // and the children's childhoods, a week at a time (distant_childhood.go)
		w.folkExploreDay(idx)    // and explorers setting out (liveexplore.go)
	}
	if r.FolkSet {
		w.folkCampsDay(idx, w.realmRand(day*31+11))  // and conceptions in the founding camps
		w.folkNomadsDay(idx, w.realmRand(day*37+13)) // and the nomads' lives at their grazing (nomads.go)
		w.seedRoyals(idx)                            // and a new crown's family, if there's one (royals.go)
	}
	defer w.folkReconcile(idx, w.realmRand(day*13+9)) // counts made people at the day's end
	if (idx%DaysPerYear+DaysPerYear)%DaysPerYear == 0 {
		defer w.folkPrune(idx) // yearly
	}
	yearDays := float64(DaysPerYear)
	w.arenaDay(day, w.realmRand(day*7+3))
	w.econDay(day, w.realmRand(day*11+5))
	w.roadsideDay(day)
	w.politicsRealmDay(day)
	w.governDay(day) // the place you founded, if you govern it (govern.go)
	w.threadsRealmDay(day)

	// rulers age, and die
	for _, k := range r.Kingdoms {
		if k.Fallen {
			continue
		}
		k.RulerAge += 1 / yearDays
		yearly := 0.01 + math.Max(0, k.RulerAge-50)*0.006
		if r.InWar(k.Name) != nil {
			yearly += 0.03
		}
		if rng.Chance(yearly / yearDays) {
			w.succession(k, rng, day, pickCause(rng, k.RulerAge))
		}
		// drift
		k.Stability += (60-k.Stability)*0.01 + rng.FRange(-0.6, 0.6)
		k.Stability = e_clamp(k.Stability, 0, 100)
		avg, cnt := 0.0, 0
		for _, s := range r.Settlements {
			if s.Kingdom == k.Name && !s.Abandoned && !s.Free {
				avg += s.Prosper
				cnt++
			}
		}
		if cnt == 0 {
			k.Fallen = true
			w.realmNews(day, nil, 1, HDisaster, fmt.Sprintf("%s is no more: every town has fallen or been lost.", k.Name))
			continue
		}
		avg /= float64(cnt)
		k.Wealth += (avg - k.Wealth) * 0.05
		if r.InWar(k.Name) == nil {
			k.Wealth += (55 - k.Wealth) * 0.004 // peace mends: fields replanted, roads open, trade back
		}
		cap := 30 + k.Wealth*0.6
		if r.InWar(k.Name) == nil {
			k.Strength += (cap - k.Strength) * 0.01
		}
		// the other kingdoms in a fixed order: a map's own order changes from
		// run to run, and each draw must land on the same neighbour every time
		for _, o := range r.Kingdoms {
			if v, ok := k.Rel[o.Name]; ok {
				k.Rel[o.Name] = e_clamp(v*0.998+rng.FRange(-1.2, 1.0), -100, 100)
			}
		}
	}
	// border incidents and treaties between neighbours
	for i, a := range r.Kingdoms {
		for _, b := range r.Kingdoms[i+1:] {
			if a.Fallen || b.Fallen || r.AtWar(a.Name, b.Name) != nil || !r.neighbours(a, b) {
				continue
			}
			switch {
			case rng.Chance(0.012 * w.cond().strifeFactor()):
				d := rng.FRange(8, 25)
				a.Rel[b.Name] -= d
				b.Rel[a.Name] -= d
				what := pickR(rng, []string{
					"Raiders from %[1]s burned farms across the %[2]s border.",
					"An envoy of %[2]s was turned away from the gates of %[3]s.",
					"%[1]s and %[2]s quarrel over tolls on the river road.",
					"Soldiers of %[1]s and %[2]s came to blows at a border ford.",
				})
				if rng.Chance(0.5) {
					w.realmNews(day, r.S(a.Capital), 0.35, HGeneral, fmt.Sprintf(what, a.Name, b.Name, a.Capital))
				}
			case rng.Chance(0.006):
				d := rng.FRange(8, 20)
				a.Rel[b.Name] += d
				b.Rel[a.Name] += d
				if rng.Chance(0.5) && !r.hasPact("trade", a.Name, b.Name, day) {
					w.signPact("trade", a, b, day, 0, rng) // tolls lifted at their border
				}
			}
		}
	}
	// wars begin
	for _, a := range r.Kingdoms {
		for _, b := range r.Kingdoms {
			if a == b || a.Fallen || b.Fallen || r.InWar(a.Name) != nil || r.InWar(b.Name) != nil {
				continue
			}
			if a.Rel[b.Name] < -50 && a.Strength > (b.Strength+r.allyStrength(b, day))*0.7 && !r.hasPact("treaty", a.Name, b.Name, day) && rng.Chance(0.03*w.cond().strifeFactor()) && r.neighbours(a, b) {
				cause := pickR(rng, []string{"a disputed border ford", "a murdered envoy", "an insult at a royal wedding", "the silver roads", "raids on border farms", "a broken marriage pact", "the Hollowing refugees"})
				wr := &War{Name: fmt.Sprintf("the War of %s", cause[strings.LastIndex(cause, " ")+1:]), A: a.Name, B: b.Name, Cause: cause, Start: day}
				wr.Name = "the " + strings.Title(strings.TrimPrefix(cause, "a ")) + " War"
				wr.Name = strings.Replace(wr.Name, "The An ", "The ", 1)
				r.Wars = append(r.Wars, wr)
				w.realmNews(day, r.S(a.Capital), 0.9, HWar, fmt.Sprintf("%s declared war on %s over %s.", a.Name, b.Name, cause)).War = wr.Name
			}
		}
	}
	// battles, sieges and peace
	for _, wr := range r.Wars {
		if wr.End != 0 {
			continue
		}
		a, b := r.K(wr.A), r.K(wr.B)
		if a == nil || (b == nil && !wr.Civil) {
			wr.End = day
			continue
		}
		bStr := 0.0
		if wr.Civil {
			bStr = 30 + (60-a.Stability)*0.5
		} else {
			bStr = b.Strength
		}
		if rng.Chance(0.18) {
			pa := a.Strength * rng.FRange(0.5, 1.5)
			pb := bStr * rng.FRange(0.5, 1.5)
			dead := 50 + rng.Intn(900)
			wr.Battles++
			wr.Dead += dead
			field := r.borderSettlement(a, b, rng)
			place := "the border"
			if field != nil {
				place = field.Name
			}
			if pa > pb {
				wr.Score += 1 + (pa-pb)/30
				if b != nil {
					b.Strength = math.Max(0, b.Strength-rng.FRange(2, 7))
				}
				a.Strength = math.Max(0, a.Strength-rng.FRange(0.5, 3))
			} else {
				wr.Score -= 1 + (pb-pa)/30
				a.Strength = math.Max(0, a.Strength-rng.FRange(2, 7))
				if b != nil {
					b.Strength = math.Max(0, b.Strength-rng.FRange(0.5, 3))
				}
			}
			winner := wr.A
			if pb >= pa {
				winner = wr.B
			}
			if wr.Civil && winner == wr.B {
				winner = "the rebels"
			}
			if rng.Chance(0.35) || wr.Battles == 1 {
				w.realmNews(day, field, 0.55, HWar, fmt.Sprintf("Battle near %s in %s: %s carried the field. About %d fell.", place, wr.Name, winner, dead))
			}
			if field != nil && !field.Free && rng.Chance(0.25) {
				field.Prosper = math.Max(0, field.Prosper-20)
				field.Pop = field.Pop * 85 / 100
				field.Sacked = day
				w.realmNews(day, field, 0.65, HWar, fmt.Sprintf("%s was sacked and burned in %s.", field.Name, wr.Name))
			}
		}
		for _, s := range r.Settlements {
			if s.Kingdom == wr.A || s.Kingdom == wr.B {
				s.Prosper = math.Max(0, s.Prosper-0.15)
			}
		}
		// peace
		long := day-wr.Start > 30
		if math.Abs(wr.Score) > 9 || (long && rng.Chance(0.04)) || a.Strength < 12 || (b != nil && b.Strength < 12) {
			w.endWar(wr, day, rng)
		}
	}
	// towns: prosperity, growth, plague, abandonment
	home := r.Home()
	for si, s := range r.Settlements {
		if s.Abandoned && !s.Home {
			w.realmEnvDay(day, si, s) // forest coming back over the fields
		}
		if s.Abandoned || s.Home {
			continue
		}
		k := r.K(s.Kingdom)
		target := 50.0
		if k != nil {
			target = k.Wealth
			if r.InWar(k.Name) == nil {
				target = (k.Wealth + 55) / 2 // a town at peace gets back on its feet
			}
		}
		s.Prosper = e_clamp(s.Prosper+(target-s.Prosper)*0.02+rng.FRange(-0.8, 0.8), 0, 100)
		s.worksDay(day, si)
		w.careDay(day, si, s)
		w.realmEnvDay(day, si, s)
		growth := (s.Prosper - 40) / 40 * 0.0006
		if s.Plague > 0 {
			s.Plague--
			if s.Care >= 2 && s.Plague > 1 && e.Rnd01(day, si, 996) < 0.25*float64(s.Care-1) {
				s.Plague-- // the infirmary or the hospital shortens it
			}
			growth -= 0.008 * careEase(s)
			if s.Plague == 0 {
				s.PlagueSeen, s.HadPlague = day, true
				w.realmNews(day, s, 0.4, HDisaster, fmt.Sprintf("The sickness in %s has passed.", s.Name))
			}
			// it spreads along the roads
			for _, o := range r.Settlements {
				if o != s && !o.Abandoned && o.Plague == 0 && !o.Home && math.Hypot(float64(o.X-s.X), float64(o.Y-s.Y)) < 9 && rng.Chance(0.012*worksRisk(o)*careEase(o)) {
					o.Plague = 8 + rng.Intn(14)
					w.realmNews(day, o, 0.7, HDisaster, fmt.Sprintf("The sickness spread from %s to %s.", s.Name, o.Name))
				}
			}
		} else {
			risk := 0.0004
			if s.Kind == "city" {
				risk = 0.0012
			}
			if w.Season() == 1 {
				risk *= 1.5
			}
			if rng.Chance(risk * worksRisk(s) * w.cond().disasterFactor()) {
				s.Plague = 10 + rng.Intn(20)
				w.realmNews(day, s, 0.75, HDisaster, fmt.Sprintf("A wasting fever broke out in %s.", s.Name))
			}
		}
		old := s.Pop
		growth = landPressure(float64(s.Pop), w.landCapacity(s), growth) // what its country can feed (realm_land.go)
		next := max(0, int(math.Round(float64(s.Pop)*(1+growth)+rng.FRange(-0.4, 0.6))))
		if r.FolkSet && !s.Home {
			// its people live the day: marriages, conceptions, births and
			// deaths at the place's own rate, by their own chances (so the
			// realm's go on as they were); what's left over is squared at
			// the day's end (world_folk.go)
			w.folkNatural(s, growth, w.folkToday(day), w.realmRand(day*29+7+si*131))
		}
		s.Pop = next
		switch {
		case s.Kind == "hamlet" && s.Pop > 120:
			s.Kind = "village"
		case s.Kind == "village" && s.Pop > 650 && old <= 650:
			s.Kind = "town"
			w.realmNews(day, s, 0.35, HFounding, fmt.Sprintf("%s has grown into a market town.", s.Name))
		case s.Kind == "town" && s.Pop > 3500 && old <= 3500:
			s.Kind = "city"
			w.realmNews(day, s, 0.5, HFounding, fmt.Sprintf("%s has become a city, with walls of its own.", s.Name))
		case s.Pop < 12:
			s.Abandoned = true
			s.Left, s.LeftDay = true, day
			w.realmNews(day, s, 0.45, HDisaster, fmt.Sprintf("The last families left %s. It stands empty.", s.Name))
			r.computeOwners()
		}
	}
	_ = home
	// (new places are founded in stages: see foundingsDay in realm_politics.go)
	w.guildDay(day, rng)
	w.partyDay(day, rng)
	w.deliverNews(day, false)
}

func pickCause(rng *e.Rand, age float64) string {
	if age > 62 {
		return pickR(rng, []string{"in their sleep", "of old age", "after a long illness"})
	}
	return pickR(rng, []string{"of a fever", "in a hunting accident", "by poison, some whisper", "of a fall from a horse", "in battle", "after a short illness"})
}

// succession: the heir takes the throne, unless the realm tears itself apart.
func (w *World) succession(k *Kingdom, rng *e.Rand, day int, cause string) {
	r := w.Realm
	old := k.Ruler
	disputed := rng.Chance(0.12 + math.Max(0, 50-k.Stability)/100)
	k.Ruler = k.Heir
	k.RulerAge = rng.FRange(14, 46)
	h := &histGen{w: w, r: rng}
	k.Heir = h.name(1) + " " + h.pick("the Younger", "of "+k.Capital, "the Second", "Brightblade", "the Quiet")
	if heir, age, ok := w.royalSucceed(k, old, day, cause); ok {
		// the crown's family in the records: the heir's own age, and the
		// next heir from among them (royals.go)
		k.RulerAge = age
		if heir != "" {
			k.Heir = heir
		}
	}
	k.Stability = math.Max(0, k.Stability-10)
	text := fmt.Sprintf("%s of %s died %s. %s now rules.", old, k.Name, cause, k.Ruler)
	if k.Gov == "theocracy" {
		text = fmt.Sprintf("%s, high priest of %s, died %s. The conclave chose %s.", old, k.Name, cause, k.Ruler)
	} else if k.Gov == "merchant league" {
		text = fmt.Sprintf("%s, first speaker of %s, died %s. The league elected %s.", old, k.Name, cause, k.Ruler)
	} else if k.Gov == "council" {
		text = fmt.Sprintf("%s, first councillor of %s, died %s. The council chose %s.", old, k.Name, cause, k.Ruler)
	} else if k.Gov == "clanholds" {
		text = fmt.Sprintf("%s, high chief of %s, died %s. The chiefs in council raised %s.", old, k.Name, cause, k.Ruler)
	}
	nw := w.realmNews(day, r.S(k.Capital), 0.95, HRuler, text)
	nw.RulerOf, nw.NewRuler = k.Name, k.Ruler
	// a crown sometimes divides between heirs, in peace
	towns := 0
	for _, s := range r.Settlements {
		if s.Kingdom == k.Name && !s.Abandoned {
			towns++
		}
	}
	if towns >= 6 && len(r.Kingdoms) < 9 && !disputed && r.InWar(k.Name) == nil && hash01(fmt.Sprintf("divide:%s:%d", k.Name, day)) < 0.12 {
		w.partition(k, day, w.realmRand(day*19+1))
	}
	if k.RulerAge < 21 && (k.Gov == "kingdom" || k.Gov == "principality") {
		k.Gov, k.GovSince = "council", day // a regency (realm_politics.go)
		w.realmNews(day, r.S(k.Capital), 0.6, HRuler, fmt.Sprintf("%s is too young to rule alone: a council of regency governs %s until %s comes of age.", k.Ruler, k.Name, firstName(k.Ruler)))
	}
	if disputed && r.InWar(k.Name) == nil {
		k.Stability = math.Max(0, k.Stability-25)
		pretender := h.person()
		wr := &War{Name: "the War of " + k.Name + " Succession", A: k.Name, B: pretender, Cause: "a disputed crown", Start: day, Civil: true}
		r.Wars = append(r.Wars, wr)
		w.realmNews(day, r.S(k.Capital), 0.9, HWar, fmt.Sprintf("%s claims the throne of %s. Civil war has begun.", pretender, k.Name)).War = wr.Name
	}
}

func (r *Realm) borderSettlement(a, b *Kingdom, rng *e.Rand) *Settlement {
	var best *Settlement
	bd := 1e9
	if b == nil {
		// civil war: any town of a
		var pool []*Settlement
		for _, s := range r.Settlements {
			if s.Kingdom == a.Name && !s.Abandoned && !s.Home {
				pool = append(pool, s)
			}
		}
		if len(pool) == 0 {
			return nil
		}
		return pool[rng.Intn(len(pool))]
	}
	for _, s := range r.Settlements {
		if s.Abandoned || s.Home || (s.Kingdom != a.Name && s.Kingdom != b.Name) {
			continue
		}
		other := b
		if s.Kingdom == b.Name {
			other = a
		}
		d := math.Hypot(float64(s.X-other.CX), float64(s.Y-other.CY)) + rng.FRange(0, 6)
		if d < bd {
			bd, best = d, s
		}
	}
	return best
}

func (w *World) endWar(wr *War, day int, rng *e.Rand) {
	r := w.Realm
	wr.End = day
	a, b := r.K(wr.A), r.K(wr.B)
	if wr.Civil {
		if wr.Score >= 0 {
			w.realmNews(day, r.S(a.Capital), 0.8, HWar, fmt.Sprintf("%s is over. %s kept the throne; the pretender %s was %s.", strings.Title(wr.Name), a.Ruler, wr.B, pickR(rng, []string{"executed", "exiled", "never found"})))
		} else {
			old := a.Ruler
			a.Ruler, a.RulerAge = wr.B, rng.FRange(25, 55)
			nw := w.realmNews(day, r.S(a.Capital), 0.95, HRuler, fmt.Sprintf("%s is over. %s took the crown of %s; %s %s.", strings.Title(wr.Name), wr.B, a.Name, old, pickR(rng, []string{"fled into exile", "was killed", "was imprisoned"})))
			nw.RulerOf, nw.NewRuler = a.Name, a.Ruler
		}
		a.Stability = math.Min(100, a.Stability+15)
		return
	}
	winner, loser := a, b
	if wr.Score < 0 {
		winner, loser = b, a
	}
	text := fmt.Sprintf("Peace between %s and %s ended %s after %d battles and some %d dead.", wr.A, wr.B, wr.Name, wr.Battles, wr.Dead)
	if math.Abs(wr.Score) > 4 && winner != nil && loser != nil {
		// the loser cedes the town nearest the victor
		var ceded *Settlement
		bd := 1e9
		for _, s := range r.Settlements {
			if s.Kingdom == loser.Name && s.Name != loser.Capital && !s.Abandoned && !s.Home && !s.Free {
				d := math.Hypot(float64(s.X-winner.CX), float64(s.Y-winner.CY))
				if d < bd {
					bd, ceded = d, s
				}
			}
		}
		if ceded != nil {
			ceded.Kingdom = winner.Name
			r.computeOwners()
			text += fmt.Sprintf(" %s won, and %s now flies %s's banner.", winner.Name, ceded.Name, winner.Name)
		}
	} else {
		text += " Neither side gained much."
	}
	if a != nil && b != nil {
		a.Rel[b.Name], b.Rel[a.Name] = -20, -20
	}
	w.realmNews(day, nil, 0.85, HWar, text)
	if a != nil && b != nil && !a.Fallen && !b.Fallen {
		w.signPact("treaty", a, b, day, day+5*DaysPerYear, w.realmRand(day*17+3)) // the peace, sealed for five years
	}
}

func (w *World) guildDay(day int, rng *e.Rand) {
	r := w.Realm
	for _, g := range r.Guilds {
		if g.Gone {
			continue
		}
		g.Members = max(0, g.Members+rng.Intn(3)-1)
		g.Rep = e_clamp(g.Rep+rng.FRange(-0.5, 0.5), 0, 100)
		if g.Members < 3 && rng.Chance(0.05) {
			g.Gone = true
			w.realmNews(day, r.S(g.Seat), 0.3, HBusiness, fmt.Sprintf("%s in %s has dissolved.", strings.Title(g.Name[:1])+g.Name[1:], g.Seat))
		}
	}
	if rng.Chance(0.004) {
		var towns []*Settlement
		for _, s := range r.Settlements {
			if (s.Kind == "town" || s.Kind == "city") && !s.Abandoned && s.Prosper > 45 {
				towns = append(towns, s)
			}
		}
		if len(towns) > 0 {
			s := towns[rng.Intn(len(towns))]
			h := &histGen{w: w, r: rng}
			kd := pickR(rng, []string{"merchants", "mages", "masons", "healers", "thieves", "adventurers"})
			g := &Guild{Name: guildName(h, kd), Kind: kd, Seat: s.Name, Members: 4 + rng.Intn(10), Rep: 30, Founded: w.realmYear(day)}
			r.Guilds = append(r.Guilds, g)
			what := map[string]string{"merchants": "a merchant company", "mages": "a society of mages", "masons": "a masons' guild", "healers": "an order of healers", "thieves": "a thieves' guild, they say", "adventurers": "an adventurers' guild"}[kd]
			w.realmNews(day, s, 0.35, HBusiness, fmt.Sprintf("%s was founded in %s: %s.", strings.Title(g.Name[:1])+g.Name[1:], s.Name, what))
		}
	}
}

var partyJobs = []string{
	"clear the barrows of %s",
	"hunt the Hollow beast that haunts %s",
	"escort a silver caravan to %s",
	"explore the drowned ruins near %s",
	"break the bandit hold above %s",
	"map the old Dominion road past %s",
}

var partyLoot = [][]string{
	{"with a wagon of grave silver", "with an old king's sword", "pale and unwilling to talk about it"},
	{"with the beast's head on a pole", "with a hide nobody can identify", "the beast dead and the hamlet saved"},
	{"with the silver delivered and their purses full", "having beaten off two ambushes on the way", "the caravan safe"},
	{"with a map of something deeper", "with Dominion coins still black from the Burning", "with stories nobody believes"},
	{"with the bandit chief in chains", "with the stolen tithes returned", "the hold burned behind them"},
	{"with a new map of the road", "with word of ruins no one knew were there", "all alive, which is the real wonder"},
}

func (w *World) partyDay(day int, rng *e.Rand) {
	r := w.Realm
	active := 0
	for _, p := range r.Parties {
		if p.Gone {
			continue
		}
		active++
		p.Days--
		if p.Days > 0 {
			continue
		}
		home := r.S(p.Home)
		chance := p.Power / (p.Power + p.Diff)
		if rng.Chance(chance) {
			gain := p.Diff * rng.FRange(0.5, 1)
			p.Fame += gain
			p.Power += rng.FRange(1, 4)
			loot := pickR(rng, partyLoot[p.JobKind%len(partyLoot)])
			w.realmNews(day, home, math.Min(0.8, 0.3+p.Fame/200), HDiscovery, fmt.Sprintf("%s returned to %s %s, having set out to %s.", p.Name, p.Home, loot, p.Job))
			w.partyFindsRelic(p, day, rng)
		} else {
			// you weren't with them, so you weren't among the dead
			others := w.othersIn(p)
			if len(others) == 0 {
				p.Gone = true
				p.Fate = "disbanded"
				continue
			}
			lost := 1 + rng.Intn(len(others))
			if lost >= len(others) {
				p.Gone = true
				p.Fate = "lost with all hands"
				who := fmt.Sprintf("All %d are presumed dead.", len(others))
				if len(others) == 1 {
					who = others[0] + ", the last of them, is presumed dead."
				}
				w.realmNews(day, home, 0.6, HDeath, fmt.Sprintf("%s never came back from trying to %s. %s", p.Name, p.Job, who))
				continue
			}
			dead := others[:lost]
			keep := p.Members[:0]
			for _, m := range p.Members {
				gone := false
				for _, d := range dead {
					gone = gone || d == m
				}
				if !gone {
					keep = append(keep, m)
				}
			}
			p.Members = keep
			p.Power *= 0.7
			w.realmNews(day, home, 0.5, HDeath, fmt.Sprintf("%s came back from trying to %s without %s.", p.Name, p.Job, joinAnd(dead)))
		}
		mine := w.Player != nil && w.Player.P != nil && w.Player.P.Party == p.Name
		if mine {
			w.Player.P.PartyMissed++
		}
		// rest, then another job, or retire rich
		if p.Fame > 160 && rng.Chance(0.3) {
			p.Gone = true
			p.Fate = "retired famous"
			w.realmNews(day, home, 0.4, HGeneral, fmt.Sprintf("%s have hung up their swords. Their names will be sung in %s for years.", p.Name, p.Home))
			continue
		}
		w.giveJob(p, rng)
		p.Days += 2 + rng.Intn(5)
		if mine {
			w.letterNote(p.Name, fmt.Sprintf("We ride to %s within the week. Ride with us from the notice board.", p.Job), 0xa0e0ff)
		}
	}
	if active < 6 && rng.Chance(0.02) {
		var towns []*Settlement
		for _, s := range r.Settlements {
			if (s.Kind == "town" || s.Kind == "city") && !s.Abandoned {
				towns = append(towns, s)
			}
		}
		if len(towns) == 0 {
			return
		}
		s := towns[rng.Intn(len(towns))]
		h := &histGen{w: w, r: rng}
		p := &Party{Name: "the " + h.pick("Silver", "Iron", "Last", "Wandering", "Ash", "Red", "Lantern", "Thorn") + " " + h.pick("Lanterns", "Company", "Wolves", "Oath", "Blades", "Crows", "Hounds"), Home: s.Name, Power: rng.FRange(15, 45)}
		for i := 0; i < 3+rng.Intn(3); i++ {
			p.Members = append(p.Members, h.name(1))
		}
		w.giveJob(p, rng)
		r.Parties = append(r.Parties, p)
		w.realmNews(day, s, 0.3, HGeneral, fmt.Sprintf("A new adventuring party, %s, set out from %s to %s.", p.Name, s.Name, p.Job))
	}
}

func (w *World) giveJob(p *Party, rng *e.Rand) {
	r := w.Realm
	var pool []*Settlement
	for _, s := range r.Settlements {
		if !s.Abandoned && !s.Home {
			pool = append(pool, s)
		}
	}
	place := "the hills"
	if len(pool) > 0 {
		place = pool[rng.Intn(len(pool))].Name
	}
	p.JobKind = rng.Intn(len(partyJobs))
	p.Job = fmt.Sprintf(partyJobs[p.JobKind], place)
	p.Diff = rng.FRange(10, 70)
	p.Days = 4 + rng.Intn(20)
}

// deliverNews brings far-off news to Thistledown: grave news by herald (the
// notice board), the rest with the caravan or travellers at the Kettle.
// byCaravan is set when the caravan has just arrived.
func (w *World) deliverNews(day int, byCaravan bool) {
	r := w.Realm
	if r == nil {
		return
	}
	for _, nw := range r.News {
		if nw.Delivered || nw.Arrive > day {
			continue
		}
		herald := nw.Sal >= 0.85
		slow := day-nw.Arrive >= 6 // a traveller brings it in the end
		if !herald && !byCaravan && !slow {
			continue
		}
		nw.Delivered = true
		for i := len(w.History) - 1; i >= 0; i-- {
			if h := w.History[i]; h.Remote && h.Text == nw.Text {
				h.Known = true
				break
			}
		}
		if s := r.S(nw.Where); s != nil {
			s.Known = true
		}
		if nw.Relic != "" {
			for _, rl := range w.Relics {
				if rl.Name == nw.Relic {
					rl.ForSale = true
				}
			}
		}
		if nw.War != "" {
			for _, wr := range r.Wars {
				if wr.Name == nw.War {
					wr.Known = true
				}
			}
		}
		if nw.RulerOf != "" {
			if k := r.K(nw.RulerOf); k != nil {
				k.KnownRuler = nw.NewRuler
				if k.Name == "Hearthmoor" {
					w.Ruler = nw.NewRuler
				}
			}
		}
		ev := w.NewEvent(EvRealm, nil, nil, nw.Where, nw.Sal, false)
		ev.Text = nw.Text
		ev.Day = day
		// who hears it first
		hearers := []string{"Marta Hollis", "Oswin Pell"}
		if herald {
			w.PostNotice("By royal herald: " + nw.Text)
			hearers = append(hearers, "Captain Rhea Stonehart", "Brother Aldo", "Mira Venn", "Nanette Fairweather")
		}
		if byCaravan && w.Caravan != nil {
			w.Caravan.NPC.Knows[ev.ID] = true
		}
		for _, n := range hearers {
			if a := w.ByName[n]; a != nil && a.NPC != nil {
				a.NPC.Knows[ev.ID] = true
				if a.NPC.Src == nil {
					a.NPC.Src = map[int]*Hearsay{}
				}
				a.NPC.Src[ev.ID] = &Hearsay{How: 2}
			}
		}
	}
}

// caravanBlocked: the Kingsbridge caravan doesn't come when Hearthmoor is at
// war (sometimes) or Kingsbridge has the sickness.
func (w *World) caravanBlocked(day int) string {
	r := w.Realm
	if r == nil {
		return ""
	}
	if s := r.S("Kingsbridge"); s != nil && s.Plague > 0 {
		return "sickness in Kingsbridge"
	}
	if wr := r.InWar("Hearthmoor"); wr != nil && w.realmRand(day*3+1).Chance(0.45) {
		return "the war"
	}
	return ""
}

// PriceFactor is how distant events move prices in Thistledown's shops.
func (w *World) realmPriceFactor(id ItemID) float64 {
	r := w.Realm
	if r == nil {
		return 1
	}
	f := w.valleyPrice(id)
	it := Items[id]
	if r.InWar("Hearthmoor") != nil {
		if it.Weapon != nil || it.Slot != SlotNone || id == IIronIngot || id == IIronOre {
			f *= 1.25
		}
		if it.Food > 0 {
			f *= 1.1
		}
	}
	if s := r.S("Kingsbridge"); s != nil && s.Plague > 0 {
		if id == IPotion || id == IHerb || id == IBandage {
			f *= 1.4
		}
	}
	return f
}

// Renown: the most famous adventurers the realm talks about, the player
// among them once their name has spread.
type Renowned struct {
	Name string
	Fame float64
	Note string
}

func (w *World) Rankings() []Renowned {
	var out []Renowned
	if w.Realm != nil {
		for _, p := range w.Realm.Parties {
			if p.Fame > 0 {
				note := "of " + p.Home
				if p.Gone {
					note += ", " + p.Fate
				}
				out = append(out, Renowned{strings.Title(p.Name[:1]) + p.Name[1:], p.Fame, note})
			}
		}
	}
	if p := w.Player; p != nil && p.P != nil {
		f := 0.0
		for _, v := range p.P.Fame {
			f += v
		}
		if f > 0 {
			out = append(out, Renowned{p.Name, f, "of Thistledown (you)"})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Fame > out[j].Fame })
	return out
}

// AddFame raises the player's renown where it happened and, more faintly,
// across the kingdom as the story travels.
func (w *World) AddFame(amount float64) {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	if p.P.Fame == nil {
		p.P.Fame = map[string]float64{}
	}
	if k := w.guildPerk("adventurers"); k > 0 && amount > 0 {
		amount *= 1 + 0.2*k
	}
	p.P.Fame[w.Over.Name] += amount
	p.P.Fame["Hearthmoor"] += amount * 0.3
}

func pickR(r *e.Rand, l []string) string { return l[r.Intn(len(l))] }

// drawRealmMap draws the continent as Thistledown knows it: borders,
// the places folk have heard of, wars word has reached, and the renowned.
func (w *World) drawRealmMap(g *Game, fb *Img) {
	r := w.Realm
	if r.owner == nil {
		r.computeOwners()
	}
	cs := max(3, min(5, (ScreenW-60)/r.W, (ScreenH-70)/r.H)) // the whole realm on the page, however big
	x0, y0 := 26, 34
	panel(fb, x0-8, y0-8, r.W*cs+16, r.H*cs+30)
	w.chartKnown()
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			c := e.Hex(rbColor[r.at(x, y)])
			if k := r.OwnerAt(x, y); k != nil {
				c = e.Mix(c, e.Hex(k.Color), 0.22)
			}
			if !r.charted(x, y) {
				c = e.Shade(c, 0.45) // nobody here has been there (expeditions.go)
			}
			fb.FillRect(x0+x*cs, y0+y*cs, cs, cs, c)
		}
	}
	for _, c := range r.Camps {
		cx, cy := x0+c.X*cs+cs/2, y0+c.Y*cs+cs/2
		fb.Line(cx-2, cy+2, cx, cy-2, e.Hex(0xe0c080))
		fb.Line(cx, cy-2, cx+2, cy+2, e.Hex(0xe0c080))
		fb.Line(cx-2, cy+2, cx+2, cy+2, e.Hex(0xe0c080))
	}
	// borders
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			o := r.owner[y*r.W+x]
			if o < 0 {
				continue
			}
			col := e.Shade(e.Hex(r.Kingdoms[o].Color), 0.7)
			if x+1 < r.W && r.owner[y*r.W+x+1] != o {
				fb.FillRect(x0+x*cs+cs-1, y0+y*cs, 1, cs, col)
			}
			if y+1 < r.H && r.owner[(y+1)*r.W+x] != o {
				fb.FillRect(x0+x*cs, y0+y*cs+cs-1, cs, 1, col)
			}
		}
	}
	// wars Thistledown knows about: crossed blades between the capitals
	for _, wr := range r.Wars {
		if wr.End != 0 || !wr.Known {
			continue
		}
		a, b := r.K(wr.A), r.K(wr.B)
		var mx, my int
		if b != nil {
			mx, my = x0+(a.CX+b.CX)*cs/2, y0+(a.CY+b.CY)*cs/2
		} else if a != nil {
			mx, my = x0+a.CX*cs, y0+a.CY*cs-8
		}
		red := e.Hex(0xd02020)
		fb.Line(mx-4, my-4, mx+4, my+4, red)
		fb.Line(mx-4, my+4, mx+4, my-4, red)
		fb.Line(mx-3, my-4, mx+5, my+4, red)
		fb.Line(mx-3, my+4, mx+5, my-4, red)
	}
	var hover *Settlement
	home := w.playerHome()
	for _, s := range r.Settlements {
		if !w.playerKnowsPlace(s) {
			continue
		}
		sx, sy := x0+s.X*cs+cs/2, y0+s.Y*cs+cs/2
		sz := map[string]int{"hamlet": 1, "village": 2, "town": 3, "city": 4}[s.Kind]
		fb.FillRect(sx-sz/2-1, sy-sz/2-1, sz+2, sz+2, uiDark)
		col := cWhite
		if s.Name == home {
			col = e.Hex(0xff3030)
			if int(g.Time*3)%2 == 0 {
				col = e.Hex(0xffe060)
			}
		}
		fb.FillRect(sx-sz/2, sy-sz/2, sz, sz, col)
		if s.Kind == "city" || s.Name == home {
			fb.TextShadow(sx-e.TextWidth(s.Name)/2, sy+4, s.Name, cWhite, uiDark, 1)
		}
		if mouseIn(g, sx-5, sy-5, 10, 10) {
			hover = s
		}
	}
	if lp := w.familyPlace(w.Player); lp != nil && (lp.Facts.S.Kind == "camp" || lp.Facts.S.Kind == "wild" || lp.Facts.S.Kind == "road" || lp.Facts.S.Kind == "sea") && w.playerKnowsAnything() {
		// a founding's camp, an explorers' camp or the road: on no map but yours
		sx, sy := x0+lp.Facts.S.X*cs+cs/2, y0+lp.Facts.S.Y*cs+cs/2
		fb.FillRect(sx-2, sy-2, 4, 4, e.Hex(0xff3030))
		fb.TextShadow(sx-e.TextWidth(lp.Name)/2, sy+4, lp.Name, cWhite, uiDark, 1)
	}
	fb.Text(x0, y0+r.H*cs+6, w.realmMapNote(), uiInk2, 1)
	// side panel
	px := x0 + r.W*cs + 18
	panel(fb, px, 26, ScreenW-px-10, ScreenH-36)
	y := 34
	header(fb, px+8, y-4, "Kingdoms")
	y += 16
	for _, k := range r.Kingdoms {
		if k.Fallen || !w.playerKnowsKingdom(k) {
			continue
		}
		fb.FillRect(px+8, y+1, 6, 6, e.Hex(k.Color))
		fb.Text(px+18, y, k.Name, uiInk, 1)
		y += 10
		ruler := k.KnownRuler
		if len(ruler) > 24 {
			ruler = ruler[:23] + "."
		}
		fb.Text(px+18, y, ruler, uiInk2, 1)
		y += 10
		if wr := r.InWar(k.Name); wr != nil && wr.Known {
			fb.Text(px+18, y, "at war", e.Hex(0xb02020), 1)
			y += 10
		}
		y += 2
	}
	y += 4
	header(fb, px+8, y-4, "Renowned")
	y += 16
	for i, rn := range w.Rankings() {
		if i >= 5 || y > ScreenH-30 {
			break
		}
		name := rn.Name
		if len(name) > 22 {
			name = name[:21] + "."
		}
		fb.Text(px+8, y, fmt.Sprintf("%d. %s", i+1, name), uiInk, 1)
		y += 10
	}
	if hover != nil {
		k := r.K(hover.Kingdom)
		lines := []string{hover.Name, fmt.Sprintf("a %s of %s", hover.Kind, hover.Kingdom), RBiomeNames[hover.Biome], worksLine(hover), careLine(hover)}
		if l := envLine(hover, w.Day()); l != "" {
			lines = append(lines, l)
		}
		if l := r.politicsLine(hover, k); l != "" {
			lines = append(lines, l)
		}
		lines = append(lines, w.faithLine(hover))
		if l := arenaLine(hover, k); l != "" {
			lines = append(lines, l)
		}
		if l := w.tradeLine(hover); l != "" {
			lines = append(lines, l)
		}
		if k != nil && hover.Name == k.Capital {
			lines[1] = "capital of " + k.Name
		}
		if hover.Name == home {
			lines[1] = "home"
		}
		mx, my := g.In.MouseX+10, g.In.MouseY+6
		wd := 0
		for _, l := range lines {
			wd = max(wd, e.TextWidth(l))
		}
		fb.FillRect(mx, my, wd+8, len(lines)*10+6, uiDark)
		for i, l := range lines {
			fb.Text(mx+4, my+3+i*10, l, cWhite, 1)
		}
	}
}
