package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The living valley. Every wild animal of the species below is a persistent
// individual: born to two parents on a day, with a sex, inherited traits,
// a home (a den, a warren, a nest, an earth, a wallow), a body condition
// that rises and falls with what it finds to eat, and a life that ends in
// old age, hunger, disease, a predator or a hunter. Nothing is ever topped
// up. Populations rise and fall through births, deaths and animals moving
// between places; a species that loses its last breeding animals is gone.
//
// The valley you walk in is one part of a wider country. The wild lands
// around it (woods, hills, marsh and moor) are simulated the same way,
// individual by individual, and animals move between them. That is what
// keeps a common animal common: the valley's wolves may die out, but young
// wolves leaving the packs of the North Woods may one day find their way
// in. Small, isolated populations have no such luck.
//
// Very numerous small creatures (field voles) are counted rather than
// named, but they are born, eaten and starve in the same model.

type Diet uint8

const (
	DietGrazer    Diet = iota // grass and herbs
	DietBrowser               // shoots, leaves and bark, and some grass
	DietRooter                // roots, mast, grubs: whatever there is
	DietHunter                // meat
	DietInsects               // worms, beetles and slugs
	DietWaterfowl             // pondweed, seeds and water insects
)

type HomeKind uint8

const (
	HomeNone      HomeKind = iota
	HomeDen                // a wolf den, dug under roots on a bank
	HomeWarren             // a rabbit warren
	HomeEarth              // a fox earth
	HomeWallow             // a boar's wallow and nest of bracken
	HomeNest               // a hedgehog's nest of leaves under a hedge
	HomeRiverNest          // a duck's nest in the reeds
)

var homeNames = [...]string{"", "wolf den", "rabbit warren", "fox earth", "boar wallow", "hedgehog nest", "duck's nest"}

// SpeciesDef: what a kind of animal is and how it lives.
type SpeciesDef struct {
	Key, Name, Plural, Class string
	Diet                     Diet
	Prey                     map[string]float64 // hunters: preference by prey key
	Meadow, Forest, Water    float64            // how well each habitat suits it (0..1)
	Gardens                  float64            // and the gardens round houses
	Home                     HomeKind
	Social                   string // colony, herd, pack, pair, sounder, solitary, flock
	GroupMax                 int    // the most a home holds
	Need                     float64
	Meat                     float64 // what a kill feeds
	Lifespan, Maturity       float64 // years
	Breed                    [4]bool // seasons it mates or lays
	Gestation                int     // days carried (or sat on, for eggs)
	Eggs                     bool
	Litter                   [2]int
	Wean                     int     // days the young depend on their parents
	Gap                      int     // fewest days from one birth to the next mating (under a year, for a once-a-year breeder)
	Conceive                 float64 // daily chance a ready female conceives
	AdultMort, JuvMort       float64 // background deaths a year
	Hibernates               bool
	Migrates                 bool    // leaves frozen water in winter
	OnlyAlphas               bool    // only the pack's leading pair breeds
	Range                    int     // how many regions out it hunts
	Forage                   float64 // a hunter's fallback: the share of its need it can find in worms, beetles and berries
	Disperse                 float64
	Speed                    float64 // how well it escapes (prey)
	Elusive                  float64 // prey in reach at which hunters find it half as often (0: huntHalf); scattered, wary prey is hard to find when few
	Crowd                    float64 // per habitat unit before crowding brings disease
	Aggregate                bool    // counted, not named
	Rare                     bool
	Live                     WildKind // the creature you can meet, or -1
	Desc                     string
}

// Species: the valley's wild animals.
var Species = []*SpeciesDef{
	{Key: "rabbit", Name: "Rabbit", Plural: "rabbits", Class: "Mammal", Diet: DietGrazer, Meadow: 1, Forest: 0.25, Gardens: 0.3,
		Home: HomeWarren, Social: "colony", GroupMax: 30, Need: 0.05, Meat: 1.2, Lifespan: 7, Maturity: 0.45,
		Breed: [4]bool{true, true, false, false}, Gestation: 3, Litter: [2]int{3, 7}, Wean: 3, Gap: 6, Conceive: 0.35,
		AdultMort: 0.2, JuvMort: 0.4, Disperse: 0.15, Speed: 0.6, Crowd: 0.09, Live: WildRabbit,
		Desc: "Lives in warrens dug into the meadow edges and grazes at dawn and dusk. Breeds through spring and summer, litter after litter; foxes, wolves and hard winters keep their numbers in check."},
	{Key: "deer", Name: "Roe deer", Plural: "roe deer", Class: "Mammal", Diet: DietBrowser, Meadow: 0.5, Forest: 1,
		Social: "herd", Need: 0.45, Meat: 25, Lifespan: 14, Maturity: 1.2,
		Breed: [4]bool{false, true, false, false}, Gestation: 30, Litter: [2]int{1, 3}, Wean: 12, Gap: 25, Conceive: 0.3,
		AdultMort: 0.07, JuvMort: 0.2, Disperse: 0.3, Speed: 0.8, Elusive: 28, Crowd: 0.022, Live: WildDeer,
		Desc: "Browses young shoots and brambles along the woodland edges, wandering in small herds with no home but its range. The rut is in high summer; the fawns are born the next spring. Wolves are its great enemy."},
	{Key: "boar", Name: "Wild boar", Plural: "wild boar", Class: "Mammal", Diet: DietRooter, Meadow: 0.3, Forest: 1,
		Home: HomeWallow, Social: "sounder", GroupMax: 14, Need: 0.4, Meat: 20, Lifespan: 12, Maturity: 1.3,
		Breed: [4]bool{false, false, false, true}, Gestation: 13, Litter: [2]int{3, 7}, Wean: 8, Gap: 25, Conceive: 0.3,
		AdultMort: 0.08, JuvMort: 0.3, Disperse: 0.25, Speed: 0.45, Crowd: 0.012, Live: WildBoar,
		Desc: "Roots through the forest floor for anything it can eat. Sows and their young keep together in sounders round a wallow; the boars wander alone. Mates in winter, farrows in spring. Bad-tempered when cornered."},
	{Key: "wolf", Name: "Grey wolf", Plural: "grey wolves", Class: "Mammal", Diet: DietHunter,
		Prey:   map[string]float64{"deer": 1, "boar": 0.8, "rabbit": 0.3},
		Meadow: 0.4, Forest: 1, Home: HomeDen, Social: "pack", GroupMax: 12, Need: 1.4, Lifespan: 13, Maturity: 2,
		Breed: [4]bool{false, false, false, true}, Gestation: 7, Litter: [2]int{3, 6}, Wean: 12, Gap: 25, Conceive: 0.5,
		AdultMort: 0.08, JuvMort: 0.2, OnlyAlphas: true, Range: 1, Disperse: 0.75, Crowd: 0.009, Live: -1,
		Desc: "Hunts in packs over a great range of woods and hills, the pack's leading pair the only ones to breed. The cubs are born in a den in late winter, and the whole pack brings them food. Young wolves leave to find a mate and a range of their own."},
	{Key: "fox", Name: "Red fox", Plural: "red foxes", Class: "Mammal", Diet: DietHunter,
		Prey:   map[string]float64{"vole": 1.6, "rabbit": 1, "duck": 0.15},
		Meadow: 1, Forest: 0.7, Gardens: 0.3, Home: HomeEarth, Social: "pair", GroupMax: 9, Need: 0.32, Lifespan: 8, Maturity: 0.9,
		Breed: [4]bool{false, false, false, true}, Gestation: 6, Litter: [2]int{3, 6}, Wean: 8, Gap: 25, Conceive: 0.4,
		AdultMort: 0.15, JuvMort: 0.35, Disperse: 0.6, Crowd: 0.004, Forage: 0.7, Live: -1,
		Desc: "Hunts voles and rabbits on the meadows and raids the ducks' nests in spring; when they're scarce it gets by on earthworms, beetles and berries. A pair holds a stretch of country and raises its cubs in an earth dug into a bank."},
	{Key: "hedgehog", Name: "Hedgehog", Plural: "hedgehogs", Class: "Mammal", Diet: DietInsects, Meadow: 0.7, Forest: 0.5, Gardens: 1,
		Home: HomeNest, Social: "solitary", GroupMax: 6, Need: 0.06, Meat: 0.3, Lifespan: 7, Maturity: 0.9,
		Breed: [4]bool{true, true, false, false}, Gestation: 4, Litter: [2]int{3, 5}, Wean: 5, Gap: 40, Conceive: 0.25,
		AdultMort: 0.15, JuvMort: 0.35, Hibernates: true, Disperse: 0.3, Crowd: 0.016, Live: WildHedgehog,
		Desc: "Comes out at dusk to hunt worms, beetles and slugs through gardens and hedges, and rolls into a ball of spines when frightened. Fattens in autumn and sleeps through the winter in a nest of leaves; a thin one may not wake."},
	{Key: "duck", Name: "Mallard", Plural: "mallards", Class: "Bird", Diet: DietWaterfowl, Water: 1, Meadow: 0.15,
		Home: HomeRiverNest, Social: "flock", GroupMax: 1, Need: 0.07, Meat: 1.5, Lifespan: 10, Maturity: 0.9,
		Breed: [4]bool{true, false, false, false}, Gestation: 3, Eggs: true, Litter: [2]int{7, 11}, Wean: 6, Gap: 25, Conceive: 0.3,
		AdultMort: 0.18, JuvMort: 0.45, Migrates: true, Disperse: 0.15, Speed: 0.85, Crowd: 0.045, Live: WildDuck,
		Desc: "Dabbles for pondweed and water insects along the Wend. The duck lays her eggs in a nest in the reeds and sits on them alone; the ducklings follow her on the water. When the river freezes they leave for the open water of the marshes."},
	{Key: "vole", Name: "Field vole", Plural: "field voles", Class: "Mammal", Diet: DietGrazer, Meadow: 1, Forest: 0.1,
		Social: "colony", Need: 0.004, Meat: 0.05, Lifespan: 1.5, Maturity: 0.15,
		Breed: [4]bool{true, true, true, false}, Litter: [2]int{3, 6}, Aggregate: true, Live: -1,
		Desc: "Small, round and everywhere in the long grass, running in hidden runways. Far too many to count; foxes and owls live on them. Their numbers swing wildly from year to year."},
}

// spIdx: the species index for a key, or -1.
func spIdx(key string) int {
	for i, s := range Species {
		if s.Key == key {
			return i
		}
	}
	return -1
}

// Genes: inherited traits, each 0..1.
type Genes struct {
	Size      float32 `json:"z"`
	Speed     float32 `json:"v"`
	Fertility float32 `json:"f"`
	Resist    float32 `json:"r"`
	Coat      float32 `json:"c"`
	Bold      float32 `json:"b"`
	Mark      uint8   `json:"m,omitempty"` // a rare marking: 0 none, 1 pale, 2 dark
}

// Animal: one wild creature, alive or recently dead. (Short names in
// saves: a country holds thousands of them.)
type Animal struct {
	ID       int32     `json:"i"`
	Sp       uint8     `json:"s"`
	Sex      uint8     `json:"x"` // 0 female, 1 male
	Born     int32     `json:"b"` // the day index
	Died     int32     `json:"d,omitempty"`
	Cause    string    `json:"c,omitempty"`
	Mother   int32     `json:"m,omitempty"`
	Father   int32     `json:"f,omitempty"`
	Region   uint8     `json:"r"`
	Home     int32     `json:"h,omitempty"`
	Fed      float32   `json:"e"`           // body condition 0..1
	Due      int32     `json:"u,omitempty"` // the day her young are born (0: not carrying)
	Sire     int32     `json:"q,omitempty"` // the father of what she carries
	LastBred int32     `json:"l,omitempty"`
	Genes    Genes     `json:"g"`
	Caution  float32   `json:"w,omitempty"` // learned fear of people
	Fam      []birdFam `json:"F,omitempty"` // the people it's grown used to (wildfear.go)
	Hurt     float32   `json:"t,omitempty"` // injury 0..1
	Sick     int32     `json:"k,omitempty"` // the day an illness passes (0: well)
	Pack     int32     `json:"p,omitempty"` // the home of the pack it belongs to (wolves)
	Name     string    `json:"n,omitempty"`
	X        float32   `json:"X,omitempty"` // last seen in the valley
	Y        float32   `json:"Y,omitempty"`
	stomach  float32   // a lone hunter's last kill
}

// (the cause of death says it: an animal can die on day 0, or before the
// story starts, on a negative day)
func (a *Animal) alive() bool { return a.Cause == "" }

// ageYears at a given day.
func (a *Animal) ageYears(day int) float64 { return float64(day-int(a.Born)) / DaysPerYear }

// AnimalHome: a den, a warren, a nest: a real place.
type AnimalHome struct {
	ID      int32
	Kind    HomeKind
	Sp      uint8
	Region  uint8
	TX, TY  int16 // in the valley; -1 out in the wild lands
	Made    int32
	Empty   int32   // the day it was last found empty (0: in use)
	Store   float32 // meat cached for the young (dens)
	Eggs    int16   // a clutch: how many
	Laid    int32   // when, and when they hatch
	Hatch   int32
	Mother  int32
	EggSire int32
}

// EcoRegion: one stretch of country, its food and its creatures.
type EcoRegion struct {
	ID                            int
	Name                          string
	Valley                        bool
	X0, Y0, X1, Y1                int // tile bounds in the valley
	Meadow, Forest, Water, Garden float64
	birdAllot                     []float64 // the pairs of each kind this part of the valley holds, of the valley's whole (birds.go)
	Grass, Browse, Bugs, Pond     float64   // standing food
	Agg                           []float64
	Near                          []int
	Frozen                        bool
	Sick                          []int32 // per species: an outbreak lasting till this day
	foodQ                         [4]float64
	volesFed                      float64
	Carrion                       float64 // meat lying dead out here
	Pickings                      float64 // what the hunters left at their kills (the birds' share)
	Kind                          WaterKind
	Fish                          []FishStock // what lives in its water
	Wood0                         float64     // the woods along its banks at the start
	Feed                          float64     // food thrown in for the fish (a stew pond)
	fed                           float64     // how much of it they ate today
	Birds                         []BirdStock // the birds of this land (birds.go)
	Seeds, Flies, Mice            float64     // the birds' own food: seed and berries, insects in the air and leaves, and mice
	Cliff                         float64     // crags, in tiles
}

// EcoClimate: what kind of year it is. Some summers are droughts, some
// winters are hard; some autumns the oaks and beeches drop a mast of nuts.
type EcoClimate struct {
	Summer float64 // growth in spring and summer, 1 a fair year (0.55 a drought)
	Winter float64 // the winter's bite, 1 an ordinary one (1.5+ a hard winter)
	Mast   bool    // a mast autumn
}

// EcoYear: how a year went, species by species.
type EcoYear struct {
	Year                         int
	Pop, Valley                  []int
	Births, Starved, Killed, Old []int
	Ill, Hunted, Other           []int
	FishPop, FishValley          []int   `json:",omitempty"` // fish big enough to catch, at the year's end
	FishCaught                   []int   `json:",omitempty"` // taken on lines, in traps and nets
	BirdPop, BirdValley          []int   `json:",omitempty"` // birds, here and away, at the year's end
	Grass                        float64 // the year's mean standing food, all regions
	Browse, Bugs, Pond, Carrion  float64 `json:",omitempty"`
	Clim                         EcoClimate
}

// Eco: the whole living country.
type Eco struct {
	Day        int
	Epoch      int         // the country day on the world's day 0
	Clim       EcoClimate  // this year's weather, as the animals feel it
	Sea        []FishStock // the sea-run fish while they're at sea
	FishRng    e.Rand      // the fish's own chances (kept apart from the land animals')
	Kept       []*Animal   // animals taken into people's keeping (captivity.go)
	BirdRng    e.Rand      // the birds' own chances
	Nests      []*Nest     // the valley's nests (nests.go)
	NextNest   int32
	birdPrerun bool
	nestSites  func(region, kind int) []nestSite
	isBox      func(obj int) bool
	Rng        e.Rand
	Regions    []*EcoRegion
	Animals    []*Animal
	Homes      []*AnimalHome
	NextID     int32
	History    []*EcoYear
	Extinct    map[string]int // species key: the day the last one died
	Gone       map[string]int // gone from the valley (may come back)
	Log        []string       // notable happenings, newest last
	year       *EcoYear
	byID       map[int32]*Animal
	homeByID   map[int32]*AnimalHome
	place      func(*AnimalHome) // gives a valley home a spot on the map
	unplace    func(*AnimalHome)
	packs      map[int32][]*Animal // today's packs
	cen        census
	scratch    []*Animal
}

func (ec *Eco) index() {
	ec.byID = make(map[int32]*Animal, len(ec.Animals)+len(ec.Kept))
	for _, a := range ec.Animals {
		ec.byID[a.ID] = a
	}
	for _, a := range ec.Kept {
		ec.byID[a.ID] = a
	}
	ec.homeByID = make(map[int32]*AnimalHome, len(ec.Homes))
	for _, h := range ec.Homes {
		ec.homeByID[h.ID] = h
	}
}

// Animal: look one up.
func (ec *Eco) Animal(id int32) *Animal {
	if id == 0 {
		return nil
	}
	return ec.byID[id]
}

// HomeOf: an animal's home.
func (ec *Eco) HomeOf(id int32) *AnimalHome {
	if id == 0 {
		return nil
	}
	return ec.homeByID[id]
}

func (ec *Eco) newID() int32 {
	ec.NextID++
	return ec.NextID
}

func (ec *Eco) season(day int) int { return emod(int(math.Floor(float64(day)/DaysPerSeason)), 4) }

// dayNo: a country day as the world numbers it (from 1).
func (ec *Eco) dayNo(day int) int { return day - ec.Epoch + 1 }

func (ec *Eco) note(s string) {
	ec.Log = append(ec.Log, s)
	if len(ec.Log) > 80 {
		ec.Log = ec.Log[len(ec.Log)-80:]
	}
}

// habitat: how much suitable country a region offers a species.
func (r *EcoRegion) habitat(s *SpeciesDef) float64 {
	return r.Meadow*s.Meadow + r.Forest*s.Forest + r.Water*s.Water + r.Garden*s.Gardens
}

// Living counts the living animals of a species (in the valley only if asked).
func (ec *Eco) Living(sp int, valleyOnly bool) int {
	s := Species[sp]
	if s.Aggregate {
		n := 0.0
		for _, r := range ec.Regions {
			if !valleyOnly || r.Valley {
				n += r.Agg[sp]
			}
		}
		return int(n)
	}
	n := 0
	for _, a := range ec.Animals {
		if a.alive() && int(a.Sp) == sp && (!valleyOnly || ec.Regions[a.Region].Valley) {
			n++
		}
	}
	return n
}

// clamp32 keeps a float32 within bounds.
func clamp32(v, lo, hi float32) float32 {
	return float32(math.Max(float64(lo), math.Min(float64(hi), float64(v))))
}
