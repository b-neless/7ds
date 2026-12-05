package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Fish of the country's waters. Every reach of the Wend, every marsh,
// brook and fell tarn holds real stocks of each kind of fish that lives
// there: this year's fry, the growing young and the grown fish, with their
// mean age and how well fed they are. They spawn in their season on the
// grounds that suit them, the young grow and mature, they compete for the
// water's insects, weed, plankton and the bottom's food, the hunters among
// them eat the small fish and the fry, and they wander up and down the
// waterways towards less crowded water. Salmon and sturgeon grow up at sea
// and come up the rivers to spawn; eels grow up in fresh water and go down
// to the sea to spawn, and their elvers come back in spring. The sea is a
// pool of its own in the count, fed only by the fish that went down to it:
// nothing comes into the country that didn't leave it.
//
// A fish on a hook is one of these fish: catching it takes it out of the
// water it was in, and a reach fished hard holds fewer, younger fish until
// it recovers by spawning and by fish moving in from the next water.
// Nothing restocks a water but the fish themselves.

// WaterKind: what a region's water is like.
type WaterKind uint8

const (
	WDry    WaterKind = iota
	WRiver            // a river: current, gravel runs and deep pools
	WStream           // brooks of the woods and hills: cold, clear and quick
	WMarsh            // reedy still water, warm and weedy
	WTarn             // cold upland lakes
	WPeat             // acid bog pools: no fish live in them
)

var waterKindNames = [...]string{"dry land", "river", "brooks", "marsh water", "tarns", "peat pools"}

// fish food
const (
	FInsects = iota
	FBottom
	FPlankton
	FWeed
	FFish
	nFishFood
)

// how a fish's life runs
const (
	RunNone  = iota
	RunSea   // grows up at sea and comes up the rivers to spawn
	RunOcean // grows up in fresh water and goes down to the sea to spawn
)

// when it feeds
const (
	ActiveDay = iota
	ActiveDusk
	ActiveNight
)

// cold-water, cool-water or warm-water fish
const (
	TempCold = iota
	TempCool
	TempWarm
)

// FishDef: one kind of fish (or crayfish).
type FishDef struct {
	Key, Name, Plural string
	Item              ItemID
	Waters            [6]float64 // how well it lives in each kind of water
	Deep              float64    // how much of its time it keeps to deep water
	Temp, Active      int
	Diet              [nFishFood]float64
	AvgOz, MaxOz      float64
	Life, Mature      float64 // years
	Spawn             int     // the season it spawns in
	Run               int
	Density           float64 // grown fish to a tile of the water that suits it best
	Resil             float64 // young raised to adulthood in a lifetime, at best
	Prey              bool    // small enough to be eaten when grown
	Shoal             bool
	Gravel            bool // spawns on clean gravel: silt off felled banks spoils it
	Hardy             bool // weathers drought and foul water
	Hooked            bool // the growing fish take a bait too, not just the grown ones
	Bite              float64
	Baits             map[ItemID]float64 // how it takes each bait (INone: a bare or feathered hook)
	Lore              string
}

// Fishes: every kind in the country's waters.
var Fishes = []*FishDef{
	{Key: "trout", Name: "River trout", Plural: "trout", Item: IFish, Waters: [6]float64{0, 1, 1, 0.1, 0.5, 0},
		Deep: 0.3, Temp: TempCool, Active: ActiveDusk, Diet: [5]float64{0.75, 0.05, 0, 0, 0.2}, AvgOz: 10, MaxOz: 150,
		Life: 8, Mature: 3, Spawn: 2, Density: 1.2, Resil: 9, Gravel: true, Bite: 1,
		Baits: map[ItemID]float64{IWorm: 1, INone: 0.25},
		Lore:  "Spotted, quick and wary: lies in the current waiting for what it brings. Rises at dusk; colours up and comes on after rain. Spawns on clean gravel in the autumn."},
	{Key: "perch", Name: "Striped perch", Plural: "perch", Item: IPerch, Waters: [6]float64{0, 0.8, 0.2, 1, 0.6, 0},
		Deep: 0.4, Temp: TempCool, Active: ActiveDay, Diet: [5]float64{0.5, 0.1, 0, 0, 0.4}, AvgOz: 8, MaxOz: 60,
		Life: 10, Mature: 2, Spawn: 0, Density: 1.5, Resil: 12, Shoal: true, Bite: 1.3,
		Baits: map[ItemID]float64{IWorm: 1.2, INone: 0.35},
		Lore:  "Bold, striped and greedy, hunting in little packs by day. Bites all year, even through the ice. Lays ribbons of eggs over the weed in spring."},
	{Key: "eel", Name: "River eel", Plural: "eels", Item: IEel, Waters: [6]float64{0, 1, 0.6, 1, 0.4, 0},
		Deep: 0.6, Temp: TempWarm, Active: ActiveNight, Diet: [5]float64{0.3, 0.4, 0, 0, 0.3}, AvgOz: 16, MaxOz: 110,
		Life: 25, Mature: 10, Spawn: 3, Run: RunOcean, Density: 0.5, Resil: 6, Hardy: true, Bite: 1.1, Hooked: true,
		Baits: map[ItemID]float64{IWorm: 1.2, INone: 0.05},
		Lore:  "Hides in the mud by day and hunts by night. Lives many years in the river, then turns silver one autumn and goes down to the sea, never to come back; its young come up the river as glass-thin elvers in spring."},
	{Key: "salmon", Name: "Autumn salmon", Plural: "salmon", Item: ISalmon, Waters: [6]float64{0, 1, 0.7, 0, 0, 0},
		Deep: 0.5, Temp: TempCool, Active: ActiveDusk, Diet: [5]float64{0.8, 0, 0, 0, 0.2}, AvgOz: 140, MaxOz: 560,
		Life: 7, Mature: 3, Spawn: 2, Run: RunSea, Density: 1, Resil: 5, Gravel: true, Bite: 0.7,
		Baits: map[ItemID]float64{IWorm: 0.6, INone: 0.5},
		Lore:  "Grows fat at sea and comes up the Wend in Emberfall to spawn where it was born. It doesn't feed in the river but snaps at a bait from temper. Few live to run a second time."},
	{Key: "pike", Name: "Wend pike", Plural: "pike", Item: IPike, Waters: [6]float64{0, 0.8, 0.1, 1, 0.5, 0},
		Deep: 0.7, Temp: TempCool, Active: ActiveDay, Diet: [5]float64{0, 0, 0, 0, 1}, AvgOz: 100, MaxOz: 500,
		Life: 15, Mature: 3, Spawn: 0, Density: 0.12, Resil: 7, Bite: 1.2,
		Baits: map[ItemID]float64{IWorm: 0.25, INone: 0.4},
		Lore:  "The water wolf: lies still by the reeds and the deep holes and strikes at anything smaller that passes. Few in number, as hunters are. Spawns early in spring in the flooded margins."},
	{Key: "burbot", Name: "Burbot", Plural: "burbot", Item: IBurbot, Waters: [6]float64{0, 0.8, 0.1, 0.5, 0.6, 0},
		Deep: 0.9, Temp: TempCold, Active: ActiveNight, Diet: [5]float64{0.2, 0.3, 0, 0, 0.5}, AvgOz: 28, MaxOz: 160,
		Life: 12, Mature: 3, Spawn: 3, Density: 0.25, Resil: 8, Bite: 1,
		Baits: map[ItemID]float64{IWorm: 1, INone: 0.05},
		Lore:  "A whiskered fish of the deep cold water that feeds in the dark and the winter. Spawns under the ice in a writhing ball."},
	{Key: "roach", Name: "Silver roach", Plural: "roach", Item: IRoach, Waters: [6]float64{0, 0.9, 0.2, 1, 0.3, 0},
		Deep: 0.3, Temp: TempWarm, Active: ActiveDay, Diet: [5]float64{0.4, 0.1, 0.3, 0.2, 0}, AvgOz: 5, MaxOz: 32,
		Life: 10, Mature: 2, Spawn: 0, Density: 4, Resil: 14, Prey: true, Shoal: true, Bite: 1.2,
		Baits: map[ItemID]float64{IWorm: 0.8, INone: 0.02},
		Lore:  "Red-eyed and silver, in shoals along the slow water. Food for the pike and the perch, and for a patient angler. Spawns in a frenzy in the weed in spring."},
	{Key: "bream", Name: "Bronze bream", Plural: "bream", Item: IBream, Waters: [6]float64{0, 0.6, 0, 1, 0.2, 0},
		Deep: 0.7, Temp: TempWarm, Active: ActiveDusk, Diet: [5]float64{0.1, 0.7, 0.2, 0, 0}, AvgOz: 40, MaxOz: 220,
		Life: 14, Mature: 4, Spawn: 1, Density: 0.6, Resil: 9, Shoal: true, Bite: 0.9,
		Baits: map[ItemID]float64{IWorm: 1, INone: 0},
		Lore:  "Deep-bodied and slimy, rooting the bottom in big slow shoals that cloud the water where they feed. Comes on at dusk in summer."},
	{Key: "tench", Name: "Tench", Plural: "tench", Item: ITench, Waters: [6]float64{0, 0.3, 0, 1, 0, 0},
		Deep: 0.4, Temp: TempWarm, Active: ActiveDusk, Diet: [5]float64{0.3, 0.6, 0, 0.1, 0}, AvgOz: 36, MaxOz: 160,
		Life: 15, Mature: 3, Spawn: 1, Density: 0.4, Resil: 9, Hardy: true, Bite: 0.8,
		Baits: map[ItemID]float64{IWorm: 1.3, INone: 0},
		Lore:  "The doctor fish, olive-green and red-eyed, of weedy still water. Feeds at dawn and dusk in summer and sleeps in the mud through the winter. Weathers foul water other fish can't."},
	{Key: "carp", Name: "Fen carp", Plural: "carp", Item: ICarp, Waters: [6]float64{0, 0.1, 0, 1, 0, 0},
		Deep: 0.5, Temp: TempWarm, Active: ActiveDusk, Diet: [5]float64{0.2, 0.5, 0.1, 0.2, 0}, AvgOz: 80, MaxOz: 640,
		Life: 25, Mature: 4, Spawn: 1, Density: 0.15, Resil: 7, Hardy: true, Bite: 0.6,
		Baits: map[ItemID]float64{IWorm: 0.6, INone: 0},
		Lore:  "A big, cunning, long-lived fish of the warm fens. Spawns only in a warm summer; shy of a bait and of footsteps on the bank."},
	{Key: "chub", Name: "Chub", Plural: "chub", Item: IChub, Waters: [6]float64{0, 1, 0.5, 0.2, 0, 0},
		Deep: 0.3, Temp: TempCool, Active: ActiveDay, Diet: [5]float64{0.6, 0.1, 0, 0.1, 0.2}, AvgOz: 32, MaxOz: 130,
		Life: 15, Mature: 4, Spawn: 0, Density: 0.6, Resil: 9, Gravel: true, Shoal: true, Bite: 1,
		Baits: map[ItemID]float64{IWorm: 1, IBerries: 0.8, INone: 0.05},
		Lore:  "A thick-shouldered fish of the river's shady runs that eats nearly anything, even berries dropped from the bank. Wary: a shadow over the water and it's gone."},
	{Key: "gudgeon", Name: "Gudgeon", Plural: "gudgeon", Item: IGudgeon, Waters: [6]float64{0, 1, 0.6, 0.3, 0, 0},
		Deep: 0, Temp: TempCool, Active: ActiveDay, Diet: [5]float64{0.3, 0.7, 0, 0, 0}, AvgOz: 2, MaxOz: 6,
		Life: 5, Mature: 2, Spawn: 1, Density: 3, Resil: 12, Prey: true, Shoal: true, Gravel: true, Bite: 0.35,
		Baits: map[ItemID]float64{IWorm: 1.5, INone: 0},
		Lore:  "A little whiskered fish of the gravel shallows that takes any worm. Good fried in a dozen, and good bait for a pike."},
	{Key: "minnow", Name: "Minnows", Plural: "minnows", Item: IMinnow, Waters: [6]float64{0, 0.8, 1, 0.3, 0.6, 0},
		Deep: 0, Temp: TempCool, Active: ActiveDay, Diet: [5]float64{0.6, 0, 0.3, 0.1, 0}, AvgOz: 1, MaxOz: 3,
		Life: 3, Mature: 1, Spawn: 1, Density: 10, Resil: 16, Prey: true, Shoal: true, Gravel: true, Bite: 0.05,
		Baits: map[ItemID]float64{IWorm: 0.6, INone: 0},
		Lore:  "Tiny, quick fish in clouds over the shallows. Everything eats them: trout, perch, pike, kingfishers. The best live bait there is."},
	{Key: "grayling", Name: "Grayling", Plural: "grayling", Item: IGrayling, Waters: [6]float64{0, 1, 0.7, 0, 0.1, 0},
		Deep: 0.2, Temp: TempCold, Active: ActiveDay, Diet: [5]float64{0.9, 0.1, 0, 0, 0}, AvgOz: 14, MaxOz: 60,
		Life: 7, Mature: 3, Spawn: 0, Density: 0.8, Resil: 9, Gravel: true, Shoal: true, Bite: 1,
		Baits: map[ItemID]float64{IWorm: 0.8, INone: 0.3},
		Lore:  "The lady of the stream, with a sail of a fin and a smell of wild thyme. Needs clean, cold, quick water and feeds even in winter."},
	{Key: "sturgeon", Name: "Wend sturgeon", Plural: "sturgeon", Item: ISturgeon, Waters: [6]float64{0, 1, 0, 0, 0, 0},
		Deep: 1, Temp: TempCool, Active: ActiveDusk, Diet: [5]float64{0, 1, 0, 0, 0}, AvgOz: 900, MaxOz: 4800,
		Life: 60, Mature: 14, Spawn: 0, Run: RunSea, Density: 0.002, Resil: 2.2, Bite: 0.5,
		Baits: map[ItemID]float64{IWorm: 0.6, INone: 0},
		Lore:  "An armoured giant from the sea that comes up the big rivers in spring to spawn, every few years. Slow to grow and slow to breed: a few taken too many and they're gone for good."},
	{Key: "crayfish", Name: "Wend crayfish", Plural: "crayfish", Item: ICrayfish, Waters: [6]float64{0, 1, 1, 0.6, 0.5, 0},
		Deep: 0.2, Temp: TempWarm, Active: ActiveNight, Diet: [5]float64{0.3, 0.6, 0, 0.1, 0}, AvgOz: 2, MaxOz: 6,
		Life: 8, Mature: 2, Spawn: 1, Density: 4, Resil: 10, Prey: true, Hardy: true, Bite: 0.3,
		Baits: map[ItemID]float64{IWorm: 0.8, INone: 0},
		Lore:  "Little freshwater lobsters under the stones, out at night. The mother carries her eggs under her tail into summer. Taken in traps and by hand as much as on a line."},
	{Key: "char", Name: "Fell char", Plural: "char", Item: IChar, Waters: [6]float64{0, 0, 0, 0, 1, 0},
		Deep: 0.8, Temp: TempCold, Active: ActiveDusk, Diet: [5]float64{0.4, 0.1, 0.3, 0, 0.2}, AvgOz: 12, MaxOz: 64,
		Life: 15, Mature: 4, Spawn: 2, Density: 1.2, Resil: 7, Gravel: true, Shoal: true, Bite: 0.9,
		Baits: map[ItemID]float64{IWorm: 0.9, INone: 0.3},
		Lore:  "A red-bellied cousin of the trout, left behind in the cold fell tarns when the ice went. Each tarn's char are their own, and none come from anywhere else."},
	{Key: "glimmerdace", Name: "Glimmerdace", Plural: "glimmerdace", Item: IGlimmerdace, Waters: [6]float64{0, 1, 0.4, 0.3, 0, 0},
		Deep: 0.2, Temp: TempWarm, Active: ActiveNight, Diet: [5]float64{0.8, 0, 0.2, 0, 0}, AvgOz: 3, MaxOz: 10,
		Life: 5, Mature: 2, Spawn: 1, Density: 3, Resil: 12, Prey: true, Shoal: true, Gravel: true, Bite: 0.6,
		Baits: map[ItemID]float64{IWorm: 1, INone: 0.1},
		Lore:  "A slim little fish of the Wend whose flanks glow faintly green in the dark; on a summer night the shoals show as drifting lights in the shallows. Found in few rivers."},
	{Key: "bogjaw", Name: "Fen bogjaw", Plural: "bogjaws", Item: IBogjaw, Waters: [6]float64{0, 0, 0, 1, 0, 0},
		Deep: 0.6, Temp: TempWarm, Active: ActiveNight, Diet: [5]float64{0, 0.3, 0, 0, 0.7}, AvgOz: 160, MaxOz: 900,
		Life: 40, Mature: 9, Spawn: 1, Density: 0.05, Resil: 2.5, Hardy: true, Bite: 0.6,
		Baits: map[ItemID]float64{IWorm: 0.5, INone: 0},
		Lore:  "An old armoured hunter of the fens that gulps air at the surface and lies buried in the mud through a drought. Long-lived and slow to breed; the fen folk say the big ones are older than their villages."},
}

func fishIdx(key string) int {
	for i, f := range Fishes {
		if f.Key == key {
			return i
		}
	}
	return -1
}

// fishOfItem: which kind of fish an item is (-1 if none).
func fishOfItem(id ItemID) int {
	for i, f := range Fishes {
		if f.Item == id {
			return i
		}
	}
	return -1
}

// FishStock: one kind of fish in one water.
type FishStock struct {
	Fry   float64 `json:"f,omitempty"` // this year's young
	Young float64 `json:"y,omitempty"` // growing, not yet breeding
	Adult float64 `json:"a,omitempty"` // grown
	Age   float64 `json:"g,omitempty"` // mean age of the grown fish, years
	Cond  float64 `json:"c,omitempty"` // how well fed: 1 an ordinary fish of its kind
}

func (s FishStock) count() float64 { return s.Fry + s.Young + s.Adult }

// hookable: the fish of a stock big enough to take a bait.
func (s FishStock) hookable(f *FishDef) float64 {
	if f.Hooked {
		return s.Adult + s.Young
	}
	return s.Adult
}

// waterways: the regions whose waters fish can swim between. The Wend runs
// from the North Woods down through the valley into the Southern Marsh,
// the Fenlands and the Kingsbridge river, which meets the sea.
var waterways = [][2]int{{9, 0}, {0, 3}, {3, 6}, {6, 12}, {12, 18}, {18, 14}, {10, 9}, {15, 10}, {11, 12}}

const estuary = 14 // Kingsbridge Downs: the river mouth

// the fish-eaters' daily ration, in pounds per pound of hunter
const fishRation = 0.012

var fishSeasonFood = [4]float64{1, 1.25, 0.9, 0.5}

// fishRules: per-kind numbers worked out once from the table.
type fishRule struct {
	a, kf float64 // spawning: young per female at best, and the most the grounds will raise
	spawn int     // the day of the season it spawns
}

var fishRules []fishRule

// fishFoodPerTile: what a tile of each kind of water feeds, by food.
var fishFoodPerTile [6][nFishFood]float64

// fishBiteK: how a water's fish turn into bites.
var fishBiteK float64

func init() {
	fishRules = make([]fishRule, len(Fishes))
	for i, f := range Fishes {
		M := 3 / f.Life
		fryYears := 0.75
		if f.Spawn >= 2 {
			fryYears = 0.35
		}
		surv := math.Exp(-(M+1.2)*fryYears) * math.Exp(-(M+0.4)*math.Max(0, f.Mature-1))
		if f.Run != RunNone {
			surv *= 0.5 // the sea's own toll
		}
		fishRules[i] = fishRule{a: f.Resil * M * 2 / surv, kf: 2.2 * f.Density * M / surv, spawn: 4}
		if f.Spawn == 2 {
			fishRules[i].spawn = 7
		}
	}
	// the water feeds what lives in it, a little over: food is the limit
	// only when the fish are crowded
	for k := WRiver; k <= WTarn; k++ {
		for _, f := range Fishes {
			b := f.Waters[k] * f.Density * f.AvgOz / 16
			if f.Run == RunSea {
				b = f.Waters[k] * f.Density * f.AvgOz * 0.25 / 16 // only the young feed in fresh water
			}
			for g := 0; g < FFish; g++ {
				fishFoodPerTile[k][g] += b * f.Diet[g] * 1.25
			}
		}
	}
	lam := 0.0
	for _, f := range Fishes {
		if f.Run == RunNone {
			lam += f.Waters[WRiver] * f.Density * f.Bite * f.Baits[IWorm] * (1 - 0.6*f.Deep)
		}
	}
	fishBiteK = 1.1 / lam
}

// --------------------------------------------------------------------------
// The waters, when the country is made

// waterKindOf: what kind of water a region has.
func (rg *EcoRegion) waterKindOf() WaterKind {
	if rg.Water <= 0 {
		return WDry
	}
	if rg.Valley {
		return WRiver
	}
	for _, o := range outerLands {
		if o.Name == rg.Name {
			return o.Wet
		}
	}
	return WStream
}

// seaReach: the waters a fish from the sea can swim up to.
func seaReach(n int) []bool {
	reach := make([]bool, n)
	if estuary >= n {
		return reach
	}
	reach[estuary] = true
	for changed := true; changed; {
		changed = false
		for _, l := range waterways {
			if l[0] >= n || l[1] >= n {
				continue
			}
			if reach[l[0]] != reach[l[1]] {
				reach[l[0]], reach[l[1]] = true, true
				changed = true
			}
		}
	}
	return reach
}

// stockWaters fills every water with the fish that live there, as they'd
// be after long years left alone. Tarns and other cut-off waters hold
// only the kinds that happened to reach them, which differs from world to
// world.
func (ec *Eco) stockWaters(seed uint64) {
	r := e.NewRand(seed*0x2545f4914f6cdd1d + 1031)
	ec.FishRng = *e.NewRand(seed*0x9e3779b97f4a7c15 + 4049)
	reach := seaReach(len(ec.Regions))
	linked := make([]bool, len(ec.Regions))
	for _, l := range waterways {
		if l[0] < len(linked) && l[1] < len(linked) {
			linked[l[0]], linked[l[1]] = true, true
		}
	}
	ec.Sea = make([]FishStock, len(Fishes))
	for _, rg := range ec.Regions {
		rg.Kind = rg.waterKindOf()
		rg.Wood0 = rg.Forest
		rg.Fish = make([]FishStock, len(Fishes))
		for fi, f := range Fishes {
			h := f.Waters[rg.Kind]
			if h <= 0 || rg.Water <= 0 {
				continue
			}
			if f.Run != RunNone && !reach[rg.ID] {
				continue
			}
			if !linked[rg.ID] && f.Run == RunNone && !r.Chance(0.35+0.5*h) {
				continue // never found its way into this tarn
			}
			n := rg.Water * h * f.Density * r.FRange(0.6, 1)
			st := FishStock{Adult: n, Young: n * 0.8, Age: f.Mature + 1, Cond: 1}
			if f.Run == RunSea {
				st.Adult = 0
				st.Young = n * 0.5
			}
			rg.Fish[fi] = st
		}
	}
	for fi, f := range Fishes {
		if f.Run == RunSea {
			ec.Sea[fi] = FishStock{Young: 300 * f.Density * 60, Adult: 120 * f.Density * 60, Age: f.Mature + 1, Cond: 1}
		}
		if f.Run == RunOcean {
			ec.Sea[fi] = FishStock{Cond: 1}
		}
	}
	// the waters' own long years before the story
	clim := ec.Clim
	ec.Clim = EcoClimate{Summer: 1, Winter: 1}
	for d := 0; d < 60*DaysPerYear; d++ {
		day := ec.Day - 60*DaysPerYear + d
		ec.fishDay(day, ec.season(day))
	}
	ec.Clim = clim
}

// --------------------------------------------------------------------------
// A day in the water

func (ec *Eco) fishDay(day, s int) {
	if len(ec.Sea) != len(Fishes) {
		return
	}
	ds := emod(day, DaysPerSeason)
	newYear := emod(day, DaysPerYear) == 0
	for _, rg := range ec.Regions {
		if len(rg.Fish) == len(Fishes) {
			ec.fishWater(rg, s, ds, newYear)
		}
	}
	ec.fishMove()
	ec.fishSea(s, ds)
}

// fishWater: one water's fish, for a day.
func (ec *Eco) fishWater(rg *EcoRegion, s, ds int, newYear bool) {
	T := rg.Water
	k := rg.Kind
	if T <= 0 || k == WDry || k == WPeat {
		for fi := range rg.Fish {
			st := &rg.Fish[fi]
			if st.count() > 0 {
				st.Fry, st.Young, st.Adult = st.Fry*0.7, st.Young*0.7, st.Adult*0.7 // stranded
				if st.count() < 0.5 {
					rg.Fish[fi] = FishStock{}
				}
			}
		}
		return
	}
	// the food in the water, and who wants it
	var want [nFishFood]float64
	bio := make([]float64, len(Fishes))
	for fi, f := range Fishes {
		st := &rg.Fish[fi]
		if st.Cond == 0 {
			st.Cond = 1
		}
		b := st.Young*f.AvgOz*0.3/16 + st.Fry*f.AvgOz*0.03/16
		if f.Run != RunSea {
			b += st.Adult * f.AvgOz * st.Cond / 16 // grown salmon and sturgeon fast in the river
		}
		bio[fi] = b
		for g := range want {
			want[g] += b * f.Diet[g]
		}
	}
	grow := fishSeasonFood[s]
	if s == 1 && (k == WMarsh || k == WStream) {
		grow *= 0.6 + 0.4*math.Min(1, ec.Clim.Summer)
	}
	var fed [nFishFood]float64
	wantAll := 0.0
	for g := 0; g < FFish; g++ {
		wantAll += want[g]
	}
	rg.fed = 0
	for g := 0; g < FFish; g++ {
		food := T * fishFoodPerTile[k][g] * grow
		if rg.Feed > 0 && wantAll > 0 {
			// food thrown in: the fish take what they need of it
			give := rg.Feed * want[g] / wantAll
			rg.fed += math.Min(give, math.Max(0, want[g]-food))
			food += give
		}
		fed[g] = 1.5
		if want[g] > 0 {
			fed[g] = math.Min(1.5, food/want[g])
		}
	}
	// the hunters and the hunted
	prey := make([][3]float64, len(Fishes))
	avail := 0.0
	for fi, f := range Fishes {
		st := &rg.Fish[fi]
		prey[fi][0] = st.Fry * f.AvgOz * 0.03 / 16
		prey[fi][1] = st.Young * f.AvgOz * 0.3 / 16 * 0.35
		if f.Prey {
			prey[fi][2] = st.Adult * f.AvgOz * st.Cond / 16 * 0.25
		}
		avail += prey[fi][0] + prey[fi][1] + prey[fi][2]
	}
	hunt := want[FFish] * fishRation
	fed[FFish] = 1.5
	if hunt > 0 {
		eaten := hunt * avail / (avail + 3*hunt)
		fed[FFish] = math.Min(1.5, eaten/hunt*1.2)
		if avail > 0 {
			for fi, f := range Fishes {
				st := &rg.Fish[fi]
				for stage, b := range prey[fi] {
					if b <= 0 {
						continue
					}
					lost := eaten * b / avail
					switch stage {
					case 0:
						st.Fry = math.Max(0, st.Fry-lost/(f.AvgOz*0.03/16))
					case 1:
						st.Young = math.Max(0, st.Young-lost/(f.AvgOz*0.3/16))
					case 2:
						st.Adult = math.Max(0, st.Adult-lost/(f.AvgOz*st.Cond/16))
					}
				}
			}
		}
	}
	wood := 1.0
	if rg.Valley && rg.Wood0 > 0 {
		wood = 0.45 + 0.55*math.Min(1, rg.Forest/rg.Wood0) // silt off felled banks
	}
	for fi, f := range Fishes {
		st := &rg.Fish[fi]
		if st.count() <= 0 {
			continue
		}
		h := f.Waters[k]
		food := 0.0
		for g := range fed {
			food += f.Diet[g] * fed[g]
		}
		st.Cond += (clampF(0.5+0.5*food, 0.6, 1.35) - st.Cond) * 0.03
		M := 3 / f.Life / DaysPerYear
		m := M + 0.03*math.Max(0, 0.8-st.Cond) + (1-h)*0.01
		if s == 1 && ec.Clim.Summer < 0.75 && (k == WStream || k == WMarsh) && !f.Hardy {
			m += 0.004 * (0.75 - ec.Clim.Summer) / 0.2 // low, warm water
		}
		if s == 3 && ec.Clim.Winter > 1.4 && (k == WMarsh || k == WTarn) && f.Temp == TempWarm && !f.Hardy {
			m += 0.003 * (ec.Clim.Winter - 1.4) / 0.3 // frozen to the bottom
		}
		st.Adult -= st.Adult * m
		st.Young -= st.Young * (m + 0.4/DaysPerYear)
		st.Fry -= st.Fry * (m + 1.2/DaysPerYear)
		// the young grow up
		if f.Run != RunSea && f.Mature > 1 && st.Young > 0 {
			up := st.Young / ((f.Mature - 1) * DaysPerYear)
			st.Young -= up
			st.mature(up, f.Mature)
		}
		st.Age += 1.0 / DaysPerYear
		// spawning
		if s == f.Spawn && ds == fishRules[fi].spawn && f.Run != RunOcean && st.Adult >= 2 { // it takes a pair
			ok := h
			if f.Gravel {
				ok *= wood
			}
			ru := fishRules[fi]
			kf := T * h * ru.kf
			x := ru.a * st.Adult * 0.5 * ok
			// how the year treats the eggs and fry, whatever the spawning
			// grounds could have raised: autumn and winter spawners' redds
			// are scoured by a hard winter's floods; the spring and summer
			// spawners do best in a warm summer
			year := clampF(0.3+0.7*ec.Clim.Summer, 0.3, 1.3)
			if f.Spawn >= 2 {
				year = clampF(1.7-0.7*ec.Clim.Winter, 0.25, 1.3)
			}
			if f.Key == "carp" {
				year *= clampF(ec.Clim.Summer, 0.3, 1.2) // only a warm summer brings them off
			}
			st.Fry += x / (1 + x/math.Max(1e-9, kf)) * year
			if f.Run == RunSea {
				// the spent fish drop back to the sea; most don't live to
				kelts := 0.12
				if f.Key == "sturgeon" {
					kelts = 0.9
				}
				ec.toSea(fi, st, st.Adult*kelts)
				st.Adult = 0
			}
		}
		if newYear {
			if f.Mature <= 1 {
				st.mature(st.Fry, 1)
			} else {
				st.Young += st.Fry
			}
			st.Fry = 0
		}
		if st.count() < 0.5 {
			*st = FishStock{} // the last of them in this water
		}
	}
}

// mature: young fish join the grown ones.
func (st *FishStock) mature(n, age float64) {
	if n <= 0 {
		return
	}
	st.Age = (st.Age*st.Adult + age*n) / (st.Adult + n)
	st.Adult += n
}

// toSea: fish going down to the sea.
func (ec *Eco) toSea(fi int, st *FishStock, n float64) {
	if n <= 0 {
		return
	}
	sea := &ec.Sea[fi]
	sea.mature(n, st.Age)
}

// fishMove: fish wander along the waterways towards less crowded water.
func (ec *Eco) fishMove() {
	for _, l := range waterways {
		if l[0] >= len(ec.Regions) || l[1] >= len(ec.Regions) {
			continue
		}
		a, b := ec.Regions[l[0]], ec.Regions[l[1]]
		if a.Water <= 0 || b.Water <= 0 || len(a.Fish) != len(Fishes) || len(b.Fish) != len(Fishes) {
			continue
		}
		for fi, f := range Fishes {
			ha, hb := f.Waters[a.Kind], f.Waters[b.Kind]
			if ha <= 0 || hb <= 0 || f.Run == RunSea {
				continue
			}
			sa, sb := &a.Fish[fi], &b.Fish[fi]
			ka, kb := a.Water*ha*f.Density, b.Water*hb*f.Density
			ra, rb := (sa.Adult+sa.Young)/ka, (sb.Adult+sb.Young)/kb
			from, to, rf, rt := sa, sb, ra, rb
			if rb > ra {
				from, to, rf, rt = sb, sa, rb, ra
			}
			if rf <= 0 || rf-rt < 0.02 {
				continue
			}
			// whole fish swim across, a few a day at most from a crowded
			// water to an empty one
			p := 0.006 * (rf - rt) / rf
			na, ny := ec.wholeFish(from.Adult*p), ec.wholeFish(from.Young*p*1.3)
			if f.Run == RunOcean {
				na = 0 // silver eels head for the sea, not upstream
			}
			na, ny = math.Min(na, from.Adult), math.Min(ny, from.Young)
			from.Adult -= na
			from.Young -= ny
			if to.Adult+na > 0 {
				to.Cond = (to.Cond*to.Adult + from.Cond*na) / (to.Adult + na)
			}
			to.mature(na, from.Age)
			to.Young += ny
			if to.Cond == 0 {
				to.Cond = 1
			}
		}
	}
}

// fishSea: the sea's share of the salmon, sturgeon and eels, and their
// comings and goings.
func (ec *Eco) fishSea(s, ds int) {
	reach := seaReach(len(ec.Regions))
	for fi, f := range Fishes {
		if f.Run == RunNone {
			continue
		}
		sea := &ec.Sea[fi]
		switch f.Run {
		case RunSea:
			sea.Young -= sea.Young * ((3/f.Life + 0.3) / DaysPerYear)
			sea.Adult -= sea.Adult * (3 / f.Life / DaysPerYear)
			if sea.Young > 0 {
				up := sea.Young / (math.Max(1, f.Mature-1.5) * DaysPerYear)
				sea.Young -= up
				sea.mature(up, f.Mature)
			}
			sea.Age += 1.0 / DaysPerYear
			// the young go down to the sea in spring
			if s == 0 && ds == 2 {
				share := 0.5
				if f.Key == "sturgeon" {
					share = 1
				}
				for _, rg := range ec.Regions {
					if len(rg.Fish) != len(Fishes) {
						continue
					}
					st := &rg.Fish[fi]
					n := st.Young * share
					st.Young -= n
					sea.Young += n * 0.75
				}
			}
			// and come back up to spawn: salmon in autumn, sturgeon in spring
			runS, runD, frac := 2, ds >= 1 && ds <= 5, 0.22
			if f.Key == "sturgeon" {
				runS, runD, frac = 0, ds == 1, 0.33 // a third of them each year
			}
			if s == runS && runD && sea.Adult > 0 {
				ec.fishRun(fi, frac*sea.Adult, reach)
			}
			// spent sturgeon go back down after the spawning
			if f.Key == "sturgeon" && s == 1 && ds == 0 {
				for _, rg := range ec.Regions {
					if len(rg.Fish) == len(Fishes) && rg.Fish[fi].Adult > 0 {
						ec.toSea(fi, &rg.Fish[fi], rg.Fish[fi].Adult)
						rg.Fish[fi].Adult = 0
					}
				}
			}
		case RunOcean:
			sea.Fry -= sea.Fry * (1.0 / DaysPerYear)
			// silver eels slip down to the sea on autumn nights
			if s == 2 && ds >= 2 && ds <= 8 {
				for _, rg := range ec.Regions {
					if len(rg.Fish) != len(Fishes) || rg.Fish[fi].Adult <= 0 {
						continue
					}
					st := &rg.Fish[fi]
					n := st.Adult * 0.15
					st.Adult -= n
					ec.toSea(fi, st, n)
				}
			}
			// and spawn far out at sea, and die there
			if s == 3 && ds == 0 && sea.Adult >= 2 {
				ru := fishRules[fi]
				x := ru.a * sea.Adult * 0.5
				kf := ec.totalHabitat(fi, reach) * ru.kf
				sea.Fry += x / (1 + x/math.Max(1e-9, kf))
				sea.Adult = 0
			}
			// the elvers come in on the spring tides
			if s == 0 && ds == 2 && sea.Fry > 0 {
				n := sea.Fry * 0.7
				sea.Fry = 0
				tot := ec.totalHabitat(fi, reach)
				for _, rg := range ec.Regions {
					if !reach[rg.ID] || len(rg.Fish) != len(Fishes) || tot <= 0 {
						continue
					}
					hab := rg.Water * f.Waters[rg.Kind]
					if hab <= 0 {
						continue
					}
					x := n * hab / tot
					k := hab * f.Density * 2
					rg.Fish[fi].Young += x / (1 + x/k)
					if rg.Fish[fi].Cond == 0 {
						rg.Fish[fi].Cond = 1
					}
				}
			}
		}
	}
}

// totalHabitat: tiles of water that suit a fish, among the waters reached.
func (ec *Eco) totalHabitat(fi int, reach []bool) float64 {
	t := 0.0
	for _, rg := range ec.Regions {
		if reach[rg.ID] {
			t += rg.Water * Fishes[fi].Waters[rg.Kind]
		}
	}
	return t
}

// fishRun: fish come in from the sea and spread up the rivers to their
// spawning grounds.
func (ec *Eco) fishRun(fi int, n float64, reach []bool) {
	f := Fishes[fi]
	sea := &ec.Sea[fi]
	tot := ec.totalHabitat(fi, reach)
	if tot <= 0 || n <= 0 {
		return
	}
	sea.Adult -= n
	for _, rg := range ec.Regions {
		if !reach[rg.ID] || len(rg.Fish) != len(Fishes) {
			continue
		}
		hab := rg.Water * f.Waters[rg.Kind]
		if hab <= 0 {
			continue
		}
		st := &rg.Fish[fi]
		st.mature(n*hab/tot, sea.Age)
		st.Cond = 1.2 // sea-fed and fat
	}
}

// fishCount: a kind's fish big enough to catch, everywhere (the sea
// included) and in the valley's reaches. The fry and small young aren't
// counted: their numbers swing through every year.
func (ec *Eco) fishCount(fi int) (all, valley int) {
	f := Fishes[fi]
	t, v := 0.0, 0.0
	for _, rg := range ec.Regions {
		if len(rg.Fish) != len(Fishes) {
			continue
		}
		n := rg.Fish[fi].hookable(f)
		t += n
		if rg.Valley {
			v += n
		}
	}
	if len(ec.Sea) == len(Fishes) {
		t += ec.Sea[fi].hookable(f)
	}
	return int(t), int(v)
}

// fishAlive: any of a kind left anywhere, eggs and fry included.
func (ec *Eco) fishAlive(fi int) bool {
	for _, rg := range ec.Regions {
		if len(rg.Fish) == len(Fishes) && rg.Fish[fi].count() >= 0.5 {
			return true
		}
	}
	return len(ec.Sea) == len(Fishes) && ec.Sea[fi].count() >= 0.5
}

// checkFishGone notes a kind lost from the valley's waters, or from the world.
func (ec *Eco) checkFishGone(day int) {
	if len(ec.Sea) != len(Fishes) {
		return
	}
	for fi, f := range Fishes {
		key := "fish:" + f.Key
		if !ec.fishAlive(fi) {
			if _, ok := ec.Extinct[key]; !ok {
				ec.Extinct[key] = day
				ec.note(fmt.Sprintf("Day %d: the last %s %s gone. There are none in any water now.", ec.dayNo(day), f.Plural, isAre(f.Plural)))
			}
			continue
		}
		if !ec.fishValleyKind(fi) {
			continue
		}
		v := 0.0
		for _, rg := range ec.Regions {
			if rg.Valley && len(rg.Fish) == len(Fishes) {
				v += rg.Fish[fi].count()
			}
		}
		_, gone := ec.Gone[key]
		switch {
		case v < 0.5 && !gone:
			ec.Gone[key] = day
			ec.note(fmt.Sprintf("Day %d: there are no %s left in the valley's water.", ec.dayNo(day), f.Plural))
		case v >= 0.5 && gone:
			delete(ec.Gone, key)
			ec.note(fmt.Sprintf("Day %d: %s are back in the Wend.", ec.dayNo(day), capFirst(f.Plural)))
		}
	}
}

func isAre(plural string) string {
	if strings.HasSuffix(plural, "s") {
		return "are"
	}
	return "is"
}

// fishValleyKind: a kind that lives in the Wend all year (not the sea-run
// fish, which are in the valley only on their runs).
func (ec *Eco) fishValleyKind(fi int) bool {
	f := Fishes[fi]
	return f.Run != RunSea && f.Waters[WRiver] >= 0.3
}

func clampF(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }

// wholeFish: a flow of fish as whole fish: 0.3 of a fish is one fish
// three days in ten.
func (ec *Eco) wholeFish(x float64) float64 {
	if x <= 0 {
		return 0
	}
	n := math.Floor(x)
	if ec.FishRng.Chance(x - n) {
		n++
	}
	return n
}

// --------------------------------------------------------------------------
// Fishing: a fish on the hook is one out of the water

// FishCast: where and how a line goes in.
type FishCast struct {
	Region       int
	Pond         *Pond // a stew pond, not the river
	Deep, Ice    bool
	Hour, Season int
	Light        int // LightDawn, LightDay, LightDusk, LightNight
	Rain, Bright bool
	Bait         ItemID // INone: no bait
}

const (
	LightDawn = iota
	LightDay
	LightDusk
	LightNight
)

// lightAt: dawn, day, dusk or night, from the hour and the sun.
func lightAt(h, rise, set float64) int {
	switch {
	case h >= rise-1 && h < rise+1.5:
		return LightDawn
	case h >= set-1.5 && h < set+1:
		return LightDusk
	case h < rise-1 || h >= set+1:
		return LightNight
	}
	return LightDay
}

// fishActivity: how keen a kind is to feed, by the light and the season.
func fishActivity(f *FishDef, light, season int) float64 {
	a := 1.0
	dusk := light == LightDawn || light == LightDusk
	night := light == LightNight
	switch f.Active {
	case ActiveDay:
		if night {
			a = 0.15
		} else if dusk {
			a = 0.8
		}
	case ActiveDusk:
		switch {
		case dusk:
			a = 1.6
		case night:
			a = 0.3
		default:
			a = 0.6
		}
	case ActiveNight:
		switch {
		case night:
			a = 1.8
		case dusk:
			a = 0.9
		default:
			a = 0.12
		}
	}
	seasons := [3][4]float64{
		{1, 0.4, 1, 1.5},     // cold-water fish: sluggish in the summer heat, keen in winter
		{1, 1, 1.1, 0.5},     // cool
		{0.8, 1.4, 0.9, 0.1}, // warm-water fish: hardly feed in winter
	}
	return a * seasons[f.Temp][season]
}

// biteWeights: how likely each kind is to take this bait here, now.
func (ec *Eco) biteWeights(c FishCast) ([]float64, float64) {
	ws := make([]float64, len(Fishes))
	rg := ec.waterOf(c)
	if rg == nil || len(rg.Fish) != len(Fishes) || rg.Water <= 0 {
		return ws, 0
	}
	tot := 0.0
	for fi, f := range Fishes {
		n := rg.Fish[fi].hookable(f)
		if n < 1 {
			continue
		}
		bait, ok := f.Baits[c.Bait]
		if !ok {
			bait = f.Baits[INone] * 0.5
		}
		if bait <= 0 {
			continue
		}
		depth := 1 - 0.6*f.Deep
		switch {
		case c.Deep:
			depth = 0.4 + f.Deep
		case c.Ice:
			depth = 0.6 + 0.4*f.Deep // in winter the fish gather under the ice
		}
		act := fishActivity(f, c.Light, c.Season)
		if c.Ice {
			if f.Temp == TempWarm {
				continue
			}
			act *= 0.8
		}
		if c.Rain && f.Diet[FFish] < 0.9 {
			act *= 1.25 // the rain washes food in and colours the water
		}
		if c.Bright && f.Temp != TempCold && (f.Key == "trout" || f.Key == "chub" || f.Key == "carp" || f.Key == "tench" || f.Key == "grayling") {
			act *= 0.6 // a bright still day and the shy fish keep down
		}
		w := n / rg.Water * f.Bite * bait * depth * act
		ws[fi] = w
		tot += w
	}
	return ws, tot
}

// BiteChance: the chance of a bite on a cast, from what's in the water.
func (ec *Eco) BiteChance(c FishCast) float64 {
	_, tot := ec.biteWeights(c)
	return 1 - math.Exp(-tot*fishBiteK)
}

// HookFish: which fish takes the bait (-1 if none would).
func (ec *Eco) HookFish(c FishCast, r *e.Rand) int {
	ws, tot := ec.biteWeights(c)
	if tot <= 0 {
		return -1
	}
	x := r.Float() * tot
	for fi, w := range ws {
		if x < w {
			return fi
		}
		x -= w
	}
	for fi := len(ws) - 1; fi >= 0; fi-- {
		if ws[fi] > 0 {
			return fi
		}
	}
	return -1
}

// waterOf: the water a cast goes into.
func (ec *Eco) waterOf(c FishCast) *EcoRegion {
	if c.Pond != nil {
		return c.Pond.water()
	}
	if c.Region < 0 || c.Region >= len(ec.Regions) {
		return nil
	}
	return ec.Regions[c.Region]
}

// takeCast: one fish of a kind out of the water a cast went into.
func (ec *Eco) takeCast(c FishCast, fi int) int {
	if c.Pond != nil {
		return ec.takeFrom(c.Pond.water(), fi, 1, false)
	}
	return ec.TakeFish(c.Region, fi, 1)
}

// TakeFish: n grown fish of a kind out of a water. Returns how many there were.
func (ec *Eco) TakeFish(ri, fi, n int) int {
	if ri < 0 || ri >= len(ec.Regions) {
		return 0
	}
	return ec.takeFrom(ec.Regions[ri], fi, n, true)
}

func (ec *Eco) takeFrom(rg *EcoRegion, fi, n int, wild bool) int {
	if len(rg.Fish) != len(Fishes) {
		return 0
	}
	st := &rg.Fish[fi]
	got := min(n, int(st.hookable(Fishes[fi])))
	if got <= 0 {
		return 0
	}
	adult := math.Min(float64(got), st.Adult)
	st.Adult -= adult
	st.Young -= float64(got) - adult
	if wild && ec.year != nil && len(ec.year.FishCaught) == len(Fishes) {
		ec.year.FishCaught[fi] += got
	}
	if st.count() < 0.5 {
		*st = FishStock{}
	}
	return got
}

// ReturnFish: a fish let go alive goes back to its water.
func (ec *Eco) ReturnFish(ri, fi int, ageYears float64) {
	if ri < 0 || ri >= len(ec.Regions) || len(ec.Regions[ri].Fish) != len(Fishes) {
		return
	}
	st := &ec.Regions[ri].Fish[fi]
	if st.Cond == 0 {
		st.Cond = 1
	}
	st.mature(1, ageYears)
	if ec.year != nil && len(ec.year.FishCaught) == len(Fishes) {
		ec.year.FishCaught[fi]--
	}
}

// FishSize: a caught fish's age and weight in ounces. Fish grow with age
// and feeding: a water fished hard holds younger, smaller fish, and one
// with few fish and plenty of food grows them big.
func (ec *Eco) FishSize(ri, fi int, r *e.Rand) (age float64, oz int) {
	if ri >= 0 && ri < len(ec.Regions) {
		return ec.fishSizeIn(ec.Regions[ri], fi, r)
	}
	return ec.fishSizeIn(nil, fi, r)
}

// sizeOf: the size of a fish from the water a cast went into.
func (ec *Eco) sizeOf(c FishCast, fi int, r *e.Rand) (float64, int) {
	return ec.fishSizeIn(ec.waterOf(c), fi, r)
}

func (ec *Eco) fishSizeIn(rg *EcoRegion, fi int, r *e.Rand) (age float64, oz int) {
	f := Fishes[fi]
	st := FishStock{Age: f.Mature + 1, Cond: 1}
	if rg != nil && len(rg.Fish) == len(Fishes) {
		st = rg.Fish[fi]
	}
	mean := math.Max(0.3, st.Age-f.Mature)
	age = f.Mature + mean*-math.Log(math.Max(1e-6, 1-r.Float()))
	ref := f.Mature + f.Life/3
	k := 2.0 / f.Life
	g := math.Pow((1-math.Exp(-k*age))/(1-math.Exp(-k*ref)), 3)
	w := f.AvgOz * math.Max(0.6, st.Cond) * g * math.Exp((r.Float()-0.5)*0.3)
	w = math.Max(f.AvgOz*0.25, math.Min(f.MaxOz, w))
	return age, int(math.Round(math.Max(1, w)))
}

// FishWaterLine: what's in a water, for the SIN console.
func (ec *Eco) FishWaterLine(ri int) string {
	rg := ec.Regions[ri]
	if len(rg.Fish) != len(Fishes) || rg.Water <= 0 {
		return ""
	}
	var parts []string
	for fi, f := range Fishes {
		st := rg.Fish[fi]
		if st.count() < 0.5 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %d/%d", f.Key, int(st.Adult), int(st.Young)))
	}
	if len(parts) == 0 {
		parts = []string{"no fish"}
	}
	return fmt.Sprintf("%s (%s, %d tiles): %s", rg.Name, waterKindNames[rg.Kind], int(rg.Water), strings.Join(parts, ", "))
}
