package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// ---------------------------------------------------------------------------
// Tiles

type Tile uint8

const (
	TGrass Tile = iota
	TDirt
	TCobble
	TSand
	TWater
	TDeep
	TFarm
	TFloorWood
	TFloorStone
	TWall
	TCliff
	TStairs
	TBridge
	TCave
	TRock
	TBurnt
	TIce
	TVoid
	TPlateau
	TDoorway
	NumTiles
)

var tileWalk = [NumTiles]bool{
	TGrass: true, TDirt: true, TCobble: true, TSand: true, TFarm: true, TFloorWood: true, TFloorStone: true,
	TStairs: true, TBridge: true, TCave: true, TBurnt: true, TIce: true, TPlateau: true, TDoorway: true,
}

func (t Tile) Walkable() bool { return tileWalk[t] }
func (t Tile) Natural() bool {
	return t == TGrass || t == TDirt || t == TSand || t == TWater || t == TDeep || t == TBurnt || t == TPlateau || t == TIce
}
func (t Tile) IsWater() bool { return t == TWater || t == TDeep }

// Map is one walkable area: the overworld, an upper floor, or a mine level.
type Map struct {
	ID, Name string
	W, H     int
	T        []Tile
	Bld      []int16
	Block    []uint8
	Indoor   bool
	Under    bool
	Ground   *Img
	Bloom    []uint8 // painted flower beds on grass, 1..5 = colour set; regenerated from the seed
	WaterPx  []bool
	Objects  []*Object
	Portals  []*Portal
	puds     []puddle        // where water gathers after rain (wetcold.go)
	pudAt    map[int32]int16 // tile -> puddle
	pond     map[int]bool    // tiles of stew ponds (ponds.go)
	// a town abroad, walked (townwalk.go): laid out afresh, never saved
	Transient bool
	Town      string
	Facades   []*Building // its buildings: outsides only, not the valley's
	facAt     []int16     // tile -> facade
	townSpawn [2]float64
	pudDone   bool
	Explored  []bool
	Seed      uint32
	dirty     [][4]int
	Height    []uint8
	ver       int        // bumped when a tile changes
	mires     [][][2]int // patches of sinking mud (hazards.go)
	// each building's floor (floors.go), by its index in Bld
	FloorStyle map[int16]uint8 `json:"-"`
	miresVer   int
	h3         []float32 // 3D: surface height of each tile
	h3ver      int
	// the vaults' rooms: where beasts den and what guards the deepest
	vaultRooms     int
	guardX, guardY float64
	denX, denY     float64
}

func NewMap(id, name string, w, h int, fill Tile) *Map {
	m := &Map{ID: id, Name: name, W: w, H: h, T: make([]Tile, w*h), Bld: make([]int16, w*h), Block: make([]uint8, w*h), Explored: make([]bool, w*h), Height: make([]uint8, w*h)}
	for i := range m.T {
		m.T[i] = fill
		m.Bld[i] = -1
	}
	return m
}

func (m *Map) In(x, y int) bool { return x >= 0 && y >= 0 && x < m.W && y < m.H }

func (m *Map) At(x, y int) Tile {
	if !m.In(x, y) {
		return TVoid
	}
	return m.T[y*m.W+x]
}

func (m *Map) Set(x, y int, t Tile) {
	if m.In(x, y) {
		if m.T[y*m.W+x] != t {
			m.ver++
		}
		m.T[y*m.W+x] = t
	}
}

func (m *Map) Fill(x, y, w, h int, t Tile) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			m.Set(xx, yy, t)
		}
	}
}

func (m *Map) BldAt(x, y int) int {
	if !m.In(x, y) {
		return -1
	}
	return int(m.Bld[y*m.W+x])
}

// Walkable reports whether a tile can be stood on (terrain and solid props).
func (m *Map) Walkable(x, y int) bool {
	if !m.In(x, y) {
		return false
	}
	i := y*m.W + x
	return m.T[i].Walkable() && m.Block[i] == 0
}

func (m *Map) MarkDirty(x, y, w, h int) { m.dirty = append(m.dirty, [4]int{x, y, w, h}) }

func (m *Map) PortalAt(tx, ty int) *Portal {
	for _, p := range m.Portals {
		if p.TX == tx && p.TY == ty {
			return p
		}
	}
	return nil
}

// Portal links a tile on one map to a tile on another (stairs, cave mouths).
type Portal struct {
	From     *Map
	TX, TY   int
	To       *Map
	ToX, ToY int
	Dir      int
	Name     string
	NPCOnly  bool // a way in only its own people use (a live place's workshops: liveplace.go)
}

// ---------------------------------------------------------------------------
// Buildings

type BKind int

const (
	BHouse BKind = iota
	BTavern
	BForge
	BBakery
	BStore
	BChapel
	BLibrary
	BWarden
	BFarmhouse
	BCabin
	BHerbalist
)

type Building struct {
	Dirt        float64 // mud tracked in on the floor (0..1); swept with a broom
	Wear        float64 // weathering (0 sound .. 1 falling apart); mended with timber (upkeep.go)
	Vacant      int     // day+1 its keeper died, left or went missing (work_change.go)
	mudScold    float64 // when someone last told the player to wipe their feet here
	ID          int
	Name        string
	Kind        BKind
	Map         *Map
	X, Y, W, H  int
	Doors       []int
	Windows     []int
	BackWindows []int
	Style       BStyle
	Ext         *ExteriorArt
	BackWall    *Img
	BackNative  bool
	raised      bool // put up during the story (construct.go)
	facade      bool // a building in a town abroad (townwalk.go)
	extHalf     *ExteriorArt
	extSnow     *ExteriorArt
	Owner       *Actor
	Title       string // a display name, e.g. once the player owns it
	Residents   []*Actor
	Locked      bool
	Public      bool
	Ledger      *Ledger // trades keep weekly books
	OpenFrom    float64
	OpenTo      float64
	Stock       map[ItemID]int
	StockTarget map[ItemID]int
	Back        map[ItemID]int // the back room: goods come in by trade, go out onto the shelves
	Till        int
	Fade        float64
	DoorOpen    []float64
	Shut        bool `json:"-"` // closed for good until someone keeps it (archive_keep.go)
	Upstairs    *Map
	LitT        float64
	HearthLit   bool
	Waiting     []*Actor
	lastBell    int
	picnicked   int // the Restday the household decided on a picnic (day+1)
	swept       int // the morning its step was cleared of snow (day+1)
	Orders      []*Order
}

// Order is a tavern patron waiting to be served at their seat.
type Order struct {
	Patron *Actor
	Item   ItemID
	T      float64
	Taken  *Actor
	Served bool
	Gone   bool
}

// Inside reports whether a tile is in the walkable interior (incl. doorways).
func (b *Building) Inside(tx, ty int) bool {
	if tx > b.X && tx < b.X+b.W-1 && ty >= b.Y+2 && ty < b.Y+b.H-1 {
		return true
	}
	if ty == b.Y+b.H-1 {
		for _, d := range b.Doors {
			if tx == b.X+d {
				return true
			}
		}
	}
	return false
}

func (b *Building) DoorTile(i int) (int, int) { return b.X + b.Doors[i], b.Y + b.H - 1 }

// Outside returns the tile just outside the main door.
func (b *Building) Outside() (int, int) { return b.X + b.Doors[0], b.Y + b.H }

func (b *Building) Center() (float64, float64) {
	return float64(b.X*TS) + float64(b.W*TS)/2, float64((b.Y+2)*TS) + float64((b.H-3)*TS)/2
}

func (b *Building) IsOpen(hour float64) bool {
	if b.IsClosedTrade() || b.Shut {
		return false
	}
	if !b.Public {
		return false
	}
	if b.OpenFrom < b.OpenTo {
		return hour >= b.OpenFrom && hour < b.OpenTo
	}
	return hour >= b.OpenFrom || hour < b.OpenTo
}

// ---------------------------------------------------------------------------
// Smart objects

type ObjKind int

const (
	OProp ObjKind = iota
	OTree
	OBush
	ORock
	OOre
	OStump
	OFlowers
	OGrass
	OFence
	OLamp
	OWell
	OStall
	OCrate
	OBarrel
	OSack
	OHay
	OBench
	OSign
	ONotice
	ODummy
	OCart
	OBanner
	OCrop
	OCampfire
	OGrave
	OCave
	OStairs
	ORail
	OBed
	OTable
	OChair
	OStool
	OCounter
	OKeg
	OHearth
	OStove
	OOven
	OFurnace
	OAnvil
	OQuench
	OBookshelf
	ODesk
	OAltar
	OPew
	OShelf
	OWardrobe
	OChest
	ORug
	OPlant
	OCandle
	ORack
	OBars
	OFishSpot
	OStage
	OWoodpile
	OKnead
	OBellRope
	OPantry
	OGarden
	ORockWall
	OFire
	ORuin
	OWorkbench
	OGlint
	ORubble
	ODig
	OForage
	OMailbox
	OShrine
	OSnare
	OHive
	OSnowman
	OTreasure
	OCrock
	OBrewBarrel
	OLostRing
	OCatTree
	OTrophy
	OCarcass
	OBedroll
	OScarecrow
	OCrow
	OStick
	OFishTrap
	OWashstand
	OBathtub
	OIceHole
	OWashLine
	OWorm
	OAnimalHome
	OShelter
	OPond
	OFishTub
	OGate
	OTrough
	OHutch
	OLiveTrap
	OParkSign
	OFeedBin
	OTrainingPost
	OSite
	ONestBox
	OBirdTable
	OHangingFeeder
	OBirdBath
	OLeanTo
	OPrivy
	OLoom
	OLoft
	OMews
	OFireRing
	OTent
	ORainCover
	ODryRack
	OReedMat
	OCairn
	OBundle
	OBarkBox
	OMuck
	ORemains
	OGroundSeat
	OItem
	OCradle // a baby's cradle (cradle.go)
	OBirdCage
	OAviary
	OWaterButt // a rain barrel (water_vessels.go)
	NumObjKinds
)

var objNames = map[ObjKind]string{
	OForage: "Forage", OMailbox: "Post box", OShrine: "Wayside shrine", OSnare: "Snare", OHive: "Beehive", OSnowman: "Snowman", OTreasure: "Turned earth", OCrock: "Preserving crock", OBrewBarrel: "Brewing barrel", OLostRing: "Something glinting", OCatTree: "A cat up a tree", OTrophy: "Trophy", OCarcass: "Carcass", OBedroll: "Bedroll", OScarecrow: "Scarecrow", OCrow: "Crow", OStick: "Stick", OFishTrap: "Fish trap", OWashstand: "Washstand", OBathtub: "Bathtub", OIceHole: "Ice hole", OWashLine: "Washing line", OWorm: "Earthworm", OAnimalHome: "Burrow", OShelter: "Shelter", OPond: "Stew pond", OFishTub: "Fish tub", OGate: "Gate", OTrough: "Trough", OHutch: "Hutch", OLiveTrap: "Box trap", OParkSign: "Park sign", OFeedBin: "Feed bin", OTrainingPost: "Training post", OSite: "Building site", ONestBox: "Nest box", OBirdTable: "Bird table", OHangingFeeder: "Seed feeder", OBirdBath: "Bird bath", OLeanTo: "Lean-to", OPrivy: "Privy", OLoom: "Loom", OLoft: "Pigeon loft", OMews: "Hawk mews", OFireRing: "Fire ring", OTent: "Tent", ORainCover: "Rain shelter", ODryRack: "Drying rack", OReedMat: "Reed mat", OCairn: "Trail marker", OBundle: "Bundle", OBarkBox: "Bark box", OMuck: "Muck heap", ORemains: "Body", OItem: "Something put down",
	OTree: "Tree", OBush: "Bush", ORock: "Boulder", OOre: "Ore vein", OStump: "Stump", OWell: "Well", OStall: "Market stall",
	OCrate: "Crate", OBarrel: "Barrel", OBench: "Bench", OSign: "Signpost", ONotice: "Notice board", ODummy: "Training dummy",
	OBed: "Bed", OBars: "Cell bars", OTable: "Table", OChair: "Chair", OStool: "Stool", OCounter: "Counter", OKeg: "Keg", OHearth: "Hearth",
	OStove: "Stove", OOven: "Oven", OFurnace: "Furnace", OAnvil: "Anvil", OQuench: "Quench barrel", OBookshelf: "Bookshelf",
	ODesk: "Desk", OAltar: "Altar", OPew: "Pew", OShelf: "Shelf", OWardrobe: "Wardrobe", OChest: "Chest", OPantry: "Pantry",
	OCave: "Mine entrance", OStairs: "Stairs", OCrop: "Crop", OWoodpile: "Woodpile", OKnead: "Kneading table",
	OCampfire: "Campfire", OFishSpot: "Fishing spot", OBellRope: "Bell rope", OGarden: "Herb bed", OWorkbench: "Workbench", OGlint: "Glint", ORubble: "Rubble", ODig: "Dig site",
}

type SpotKind int

const (
	SpSit SpotKind = iota
	SpSleep
	SpUse
	SpCustomer
	SpKeeper
)

// Spot is a reservable interaction position on a smart object.
type Spot struct {
	DX, DY   float64
	Dir      int
	Kind     SpotKind
	Res      *Actor
	ResUntil float64
}

type Object struct {
	ID         int
	Kind       ObjKind
	Map        *Map
	X, Y       float64
	TX, TY     int
	TW, TH     int
	Art        *Art
	Over       *Img // drawn over occupants (bed blanket, chair back)
	OverY      int
	Flat       bool
	Bld        int
	Placed     bool    // the player's furniture
	Infirmary  bool    // a sick bed the village raised
	Recovering bool    // a friend is bringing these remains' things home (remains_recover.go)
	Found      bool    // remains someone has come on (remains_lost.go)
	Flotsam    bool    // stranded by the flood (flood_salvage.go)
	Town       string  // a place in a town abroad: what it's for (townwalk.go)
	Weeds      float64 // round a crop you sowed (weeds.go)
	Missing    bool    // mourned as lost
	Covered    bool    // under the leaves
	hay        bool    // a tuft of the hay meadow: its state comes from the date
	dwell      int     // part of a dwelling out in the country (rebuilt from its record)
	site       int     // a building site's board (construct.go)
	raised     bool    // part of a building put up during the story (rebuilt on load)
	Planted    bool    // a crop someone sowed (not part of Gil's field)
	Fed        bool    // a crop with compost dug in round it
	Foul       bool    // a brewing barrel with the lees still in it
	Kit        ItemID  // what it packs back into
	PlacedDir  int
	Owner      *Actor
	Spots      []*Spot
	Lit        bool
	HP         float64
	MaxHP      float64
	Growth     float64
	Stage      int
	Var        int
	Items      map[ItemID]int
	Light      float64
	LightC     uint32
	Hidden     bool
	Respawn    float64
	Table      *Object
	Anim       float64
	AnimRate   float64
	HitT       float64
	Name       string
	Portal     *Portal
	Life       float64
	SortDY     float64
	Steam      bool
	bedKind    int8 // a bed of a set kind, plus one (0: by its household; beds.go)
	// its redrawn picture, kept a moment (furniture.go)
	furnA    *Art
	furnUp   float64
	furnTick int
	furnNone bool
}

func (o *Object) Label() string {
	if o.Name != "" {
		return o.Name
	}
	if n, ok := objNames[o.Kind]; ok {
		return n
	}
	return "Object"
}

func (o *Object) Solid() bool { return o.TW > 0 && !o.Hidden }

// FreeSpot returns the first unreserved spot of a kind, or -1.
func (o *Object) FreeSpot(k SpotKind, who *Actor) int {
	for i, s := range o.Spots {
		if s.Kind == k && (s.Res == nil || s.Res == who) {
			return i
		}
	}
	return -1
}

func (o *Object) SpotPos(i int) (float64, float64) {
	s := o.Spots[i]
	return o.X + s.DX, o.Y + s.DY
}

func (o *Object) Release(a *Actor) {
	for _, s := range o.Spots {
		if s.Res == a {
			s.Res = nil
		}
	}
}

// ---------------------------------------------------------------------------
// World

type World struct {
	Seed               uint64
	Maps               map[string]*Map
	MapList            []*Map
	Buildings          []*Building
	bugHaunt           *bugHaunts      // where the insects live (see insects.go)
	LiveBirds          []*LiveBird     // the birds near you, watched moment by moment (birdlife.go)
	Disputes           int             `json:"-"` // territorial squabbles seen (birdterritory.go)
	Hunts              []*LooseHunt    // hunts for dangerous animals loose from pens (loosehunt.go)
	kidsIx             map[int][]*Folk // the realm's people by parent, for a day (distant_childhood.go)
	kidsIxDay, kidsIxN int
	disputeT           float64
	Birdfolk           []*LiveBird // every bird of the valley (birdfolk.go)
	owlBird            *LiveBird   // the owl within earshot (nightsounds.go)
	regionWet          map[int][][2]int
	birdsMade          bool
	birdSyncDay        int
	birdSeq            int32
	lbSiteCache        map[[2]int]*lbSites
	lbSiteT            float64
	sky                []float32 // the valley's roofs and crowns, for birds to fly over (birdfolk.go)
	burrows            *Map      // below ground, where an animal down its burrow is (wildfear.go)
	skyT               float64
	lbFoodsC           []lbFoodSpot
	BirdFood           []*FoodPile // food put out for the birds (birdfeed.go)
	FeedSpots          map[int]*FeedSpot
	feederFound        map[int]float64
	feederPecks        map[int]float64
	nanCrumbs          int
	newBirdNotes       []string
	scents             []scentSrc
	scentAt            int
	smelt              map[scentKind]float64
	smeltAny           float64
	mireWarned         float64
	lbT                float64
	lbFlock            int
	lbClock            float64
	lbRng              *e.Rand
	lbPX, lbPY         float64
	Actors             []*Actor
	Player             *Actor
	Clock              float64
	treeSum            *treeSums // tree counts while the morning's finds are placed
	pendingSign        *Object   // a sign just put up, waiting to be lettered
	lastDance          float64   // when someone last started a dance
	BodyPace           int       // how often bodily needs come up (BodyPaceNames)
	fouledWater        []FouledSpot
	Muck               map[[2]int]float64 // droppings built up on patches of ground
	Loans              []*Loan            // things lent and borrowed
	Journals           []*Journal         // every written book, wherever it is
	Tourneys           []*Tourney         // the competitions, this year's and every year's
	Fighters           []int              // travelling fighters who come for them
	tring              *tourneyRing
	ChapelKeep         []*KeptGoods // the kinless dead's things, kept (auction.go)
	droppedFac         []*Building  // a town's buildings, let go (the renderer forgets them)
	townFolk           []*Actor     // the people in a town's streets (townfolk.go)
	folkBandNow        int
	wantSkip           float64     // minutes an action in town takes
	duel               *duelState  // the Weaving Duel's duel in progress (tourney_duel.go)
	race               *raceState  // the Harvest Gallop being run (horserace.go)
	vigil              *vigilState // the Midwinter Vigil being kept (vigil.go)
	tilt               *tiltState  // a match at the Midsummer Tilt (tilt.go)
	melee              *meleeState // the Bloomtide Mêlée being fought (melee.go)
	shove              *shoveState // a shove at the Shield Shove (shove.go)
	ArchiveKeeper      int         // who keeps the Archive after Mira (archive_keep.go)
	ArchiveVisit       int
	ArchiveShut        bool
	TravHurt           int          // travellers hurt or ill in the valley (travrest.go)
	FaithSites         []*FaithSite // the other faiths' houses in the valley (faith_valley.go)
	SalvageUntil       int          // the days after a flood (flood_salvage.go)
	farCells           map[uint8]float64
	farCellsDay        int
	Auction            *Auction
	PoorBox            int
	Arrows             []*Arrow     // in flight
	Techniques         []*Invented  // techniques people made
	Travellers         []int        // people met on the road, who live elsewhere
	Maps2              []*MapRecord // the realm's maps, by year
	Censuses           []*Census    // the valley counted, by year
	prehist            bool
	prehistDay         int
	prehistStart       int
	Care               map[int]*InfantCare // every little one's needs and carers (infancy.go)
	CareXP             map[int]float64     // how practised each carer is
	LyingIn            map[int]int         // mothers resting after a birth, until the day
	Outing             *Outing             // a family outing under way today (outing.go)
	Threads            *ThreadsState       // the Seven Threads' world record (threads_npc.go)
	LawState           *LawState           // the Legendary Laws' marks, grants and judgements (threads_laws.go)
	lawDepth           int
	magicSkyT          float64 // game minutes the sky stays as magic made it (threads_fx.go)
	fxDepth            int     // inside a magical reversal (threads.go)
	youngNoteT         int     // the last refusal of a young body (lifestage.go)
	youngNoteMsg       string
	heard              map[int]string // the last line each person said near a baby (infant_play.go)
	tspots             map[string][]pt
	DayOffset          int // calendar day the game started on
	History            []*HistEntry
	Realm              *Realm
	Folk               []*Folk          // the realm's people beyond the valley (world_folk.go)
	Live               []*LivePlace     // places out in the realm lives are lived in (liveplace.go)
	heldBirth          int              // the realm mother whose child is to be you, while the world waits (birthreg.go)
	labourTest         string           // a test's controlled choice of where labour comes ("" in play: birth_away.go)
	pastureSites       map[string]*Site // the nomads' grazing, where it is (worked out: nomads.go)
	birthMidwife       *Actor           // the woman of the place who came to a birth out in the realm (shown in its streets' people)
	folkMap            *Map             // the map whose streets townFolk walk
	folkI              *folkIndex       // their index (not saved)
	WrittenBooks       []*Book
	Admin              *AdminState
	Survival           int // survival difficulty index (see SurvivalNames)
	startPop           int
	Density            float64 // population setting: how full the valley tends to be
	Race               *Footrace
	FestJudged         int // the day this year's contest was decided
	festObjs           []*Object
	Possessed          *Actor // SIN possession: the NPC under the player's control
	Relics             []*Relic
	Ruler              string
	pendingLore        []*HistEntry
	lastSeason         int
	Weather            *Weather
	Rng                *e.Rand
	ambRng             *e.Rand // ambient systems (animals, boats, carts, cases, lessons) roll their own dice
	nextID             int
	Events             []*Event
	Cases              []*Case
	Allotment          [4]int // the village allotment: x, y, w, h
	HayField           [4]int // the hay meadow by the farm: x, y, w, h
	HayDay             int    // the day (day+1) the meadow was last mown
	hayTufts           []*Object
	haycocks           []*Object
	mowers             []*Actor // today's mowing crew
	mowDay             int
	mowCalled          map[*Actor]bool
	Ceremonies         []*Ceremony
	Works              []*Work          // the village's projects (see works.go)
	BoilUntil          int              // the village boils its water until this day (medicine.go)
	FluxCases          []int            // days villagers came down with the flux, this season
	Env                *EnvState        // the land's slow changes (environment.go)
	Pol                *VillagePolitics // the moot, the council, plots and quarrels (politics.go)
	Alms               int              // the chapel's alms box (religion.go)
	DoleGiven          int
	Myths              []*Myth
	Small              *SmallLife       // the country's small creatures (smallfauna.go)
	Hearings           []*Hearing       // the court's business (justice.go)
	Inventions         []*Invention     // people's own inventions (inventions.go)
	Legacies           []*Legacy        // the lives you've lived (generations.go)
	Lineage            map[int]*LineRec // the long dead, as the parish remembers them (generations.go)
	ChronicleLost      map[int]int      // lesser entries worn out of the record, by century (generations.go)
	Cond               WorldConditions
	estateSettled      bool
	nextInv            int
	Demos              []*Demo
	nextHearing        int
	Records            map[int][]*Conviction
	Debts              []*Debt
	realmToday         int    // the realm day being run
	Visit              *Visit // a friend's call on the player this evening
	Meetings           []*Meeting
	Pilgrim            *Actor           // a foreign pilgrim spending the day here
	Pigeons            []*Pigeon        // the pigeon post's birds (pigeons.go)
	PigeonMail         []*PigeonMsg     // letters with couriers on the roads
	LoftGrain          int              // days of grain in the loft's bin
	said               map[int]Veracity // how each person's last statement stands (truthsense.go)
	speechAct          string           // what the last line spoken aloud asked of the game (#give, #shop)
	Snowballs          []*Snowball
	Brawl              *Brawl      // a fight at the Kettle, if one's going
	Happening          *Happening  // today's small trouble
	Prints             []Footprint // trails in the snow and mud (see footprints.go)
	groundWet          float64     // 0..1: how muddy the paths are after rain
	shallows           []int32     // where the Wend runs shallow, as the world was made (winterice.go)
	deeps              []int32     // and where it runs deep
	plain              []int32     // the low meadow the Wend floods (floods.go)
	FloodUntil         int         // the day (day+1) a flood starts to go down; 0 none
	floodDay           int
	floodRain          int         // minutes of heavy rain today
	appleTrees         []*Object   // for the spring blossom and the autumn apples
	applePicked        map[int]int // tree ID: the day it was picked (day+1)
	approachCool       int         // game minutes before anyone else comes over
	thunderIn          float64     // seconds until the thunder of a distant flash
	trees              map[*Map][]*Object
	lampEve            int                   // the evening the lamplighter last went out (day+1)
	lampMorn           int                   // the morning they last went round to douse
	crierDay           int                   // the morning the news was last cried (day+1)
	taleDay            int                   // the evening a tale was last told by the Kettle fire (day+1)
	serviceBellDay     int                   // the Restday the bell was rung for service (day+1)
	picnics            map[*Building]*Object // blankets out on the meadow
	banks              []paddleBank          // the banks of the shallows, for paddling
	derby              *derbyState           // the Wend Derby, on its day
	Eco                *Eco                  // the country's animals (ecoworld.go)
	Herdbook           []*HerdRec            // every farm animal's line (husbandry.go)
	Dwellings          []*Dwelling           // homes made out in the country (habitation.go)
	FishTally          [][2]float64          // the village fishers' casts and catches by reach, lately (fishing.go)
	FishClosed         map[int]int           // reaches the fishers have closed, till this day
	grubbed            map[*Object]int       // woodpiles picked over for grubs, and when
	dugAt              map[int]int           // ground dug for worms, and when
	Ponds              []*Pond               // stew ponds dug (ponds.go)
	TubFish            []*TubFish            // fish kept in tubs at home (fishtub.go)
	Sunk               []*SunkThing          // things lying on the riverbed (riverlife.go)
	SunkLaid           bool
	AnglerLog          map[int]map[string]int // fish each villager has landed, by kind
	Captives           []*Captive             // wild animals in keeping (captivity.go)
	Park               *Park                  // your animal park (zoo.go)
	Martial            map[int]*Practice      // villagers' fighting styles (martial.go)
	MastersSeeded      bool
	StyleLost          map[string]float64 // the most anyone living knows of each style
	LostTech           map[string]bool    // techniques nobody living knows, "style:tech"
	Projects           []*Project         // building sites (construct.go)
	NextProject        int
	Raised             []*Raised // buildings put up during the story, in order
	NextPondID         int
	NextDwellID        int
	NextLID            int
	homeObjs           map[int32]*Object // the valley's dens, warrens and nests on the map
	ecoG               *ecoGrid
	galeDay            int     // the last day (day+1) a gale blew
	lastWatch          float64 // the clock when the watch last called the hour
	Grinder            *Actor  // the knife-grinder, on his day
	grindstone         *Object
	grindServed        map[*Actor]bool
	LegendCaught       bool // the Old King of the Wend has been landed
	LegendHung         bool // and hangs over the Kettle's bar
	Crime              *CrimeState
	Quests             []*Quest
	Parts              []*Particle
	Projs              []*Projectile
	Fires              []*FireCell
	Floaters           []*Floater
	Log                []string
	Sfx                func(name string, x, y float64, m *Map, vol float32)
	Shake              float64
	Hitstop            int
	Flash              float64
	objByID            map[int]*Object
	ByName             map[string]*Actor
	Over               *Map // overworld
	Notices            []string
	DayLen             float64 // real seconds per game day
	Tick               int
	Festival           bool
	Caravan            *Actor
	CaravanDay         int // day the caravan last came
	CaptionsOn         bool
	PlayerJustDied     bool
	RareEvent          *Rare
	FallenStars        [][2]int
	pendingMsgs        [][2]string
	Ancestors          []Ancestor
	Captions           []Caption
	Messages           []Toast
	toastN             int // toasts ever shown, for the input log (controls.go)
	Spawns             float64
	wolfT              float64
	thaw               []thawCell
	alarmRunner        *Actor
	NoSpread           bool
	evtT               float64
}

type Toast struct {
	Text string
	T    float64
	Col  uint32
}

func (w *World) NewID() int { w.nextID++; return w.nextID }

func (w *World) Hour() float64   { return math.Mod(w.Clock, 1440) / 60 }
func (w *World) Day() int        { return int(w.Clock/1440) + 1 }
func (w *World) Minute() float64 { return w.Clock }

func (w *World) TimeString() string {
	h := w.Hour()
	hh := int(h)
	mm := int((h - float64(hh)) * 60)
	return fmt.Sprintf("%02d:%02d", hh, mm/10*10)
}

var WeekDays = []string{"Moonday", "Tideday", "Wyndsday", "Thornsday", "Fireday", "Starday", "Restday"}

func (w *World) WeekDay() int    { return (w.Day() - 1) % 7 }
func (w *World) IsRestDay() bool { return w.WeekDay() == 6 }

// sunTimes: sunrise and sunset for the time of year. The seasons start at
// the solstices and equinoxes: the days lengthen through spring to the
// longest at the start of summer (sun up at a quarter past four, down at
// a quarter past nine), shorten through summer and autumn to the shortest
// at the start of winter (up at a quarter to eight, down at a quarter to
// six), and at the start of spring and autumn the day runs six till half
// past seven.
func (w *World) sunTimes() (rise, set float64) {
	yd := float64(w.dayIndex()%DaysPerYear) + w.Hour()/24
	l := 13.5 + 3.5*math.Cos(2*math.Pi*(yd-DaysPerSeason)/DaysPerYear)
	return 12.75 - l/2, 12.75 + l/2
}

// solarHour: the hour as the light sees it, the clock stretched so that
// sunrise falls at six and sunset at half past seven, as on the equinox
// the colour of the sky through the day was drawn for.
func (w *World) solarHour() float64 {
	h := w.Hour()
	rise, set := w.sunTimes()
	const noon = 12.75
	switch {
	case h < rise:
		return h * 6 / rise
	case h < noon:
		return 6 + (h-rise)*(noon-6)/(noon-rise)
	case h < set:
		return noon + (h-noon)*(19.5-noon)/(set-noon)
	}
	return 19.5 + (h-set)*(24-19.5)/(24-set)
}

// frost: how white the grass is this morning (0..1). Clear, still late
// autumn and winter nights leave a hoarfrost that the sun burns off in
// the first couple of hours.
func (w *World) frost() float64 {
	s, sd := w.Season(), w.SeasonDay()
	if !(s == 3 || s == 2 && sd >= 6 || s == 0 && sd <= 2) || w.Weather.Cloud > 0.5 || w.Weather.Raining() {
		return 0
	}
	h := w.Hour()
	rise, _ := w.sunTimes()
	switch {
	case h > rise+2.5:
		return 0 // burned off (and not yet formed again tonight)
	case h < rise:
		return 1
	}
	return (rise + 2.5 - h) / 2.5
}

// Daylight returns 0 (night) .. 1 (full day): two hours of dawn round
// sunrise, two of dusk round sunset.
func (w *World) Daylight() float64 {
	h := w.Hour()
	rise, set := w.sunTimes()
	switch {
	case h < rise-1:
		return 0
	case h < rise+1:
		return (h - (rise - 1)) / 2
	case h < set-1:
		return 1
	case h < set+1:
		return 1 - (h-(set-1))/2
	}
	return 0
}

func (w *World) IsNight() bool { return w.Daylight() < 0.35 }

func (w *World) Say(format string, a ...any) {
	s := fmt.Sprintf(format, a...)
	w.Log = append(w.Log, fmt.Sprintf("[D%d %s] %s", w.Day(), w.TimeString(), s))
	if len(w.Log) > 4000 {
		w.Log = w.Log[1000:]
	}
}

func (w *World) Toast(s string, col uint32) {
	w.toastN++
	s = keyText(s) // hints name the keys as they're bound now (controls.go)
	w.Messages = append(w.Messages, Toast{Text: s, T: 4, Col: col})
	if len(w.Messages) > 5 {
		w.Messages = w.Messages[1:]
	}
}

func (w *World) AddMap(m *Map) {
	if w.Maps == nil {
		w.Maps = map[string]*Map{}
	}
	w.Maps[m.ID] = m
	w.MapList = append(w.MapList, m)
}

func (w *World) AddObject(o *Object) *Object {
	o.ID = w.NewID()
	if w.objByID == nil {
		w.objByID = map[int]*Object{}
	}
	w.objByID[o.ID] = o
	o.Map.Objects = append(o.Map.Objects, o)
	if o.Solid() {
		w.setBlock(o, 1)
	}
	return o
}

func (w *World) setBlock(o *Object, d int) {
	m := o.Map
	for y := o.TY; y < o.TY+o.TH; y++ {
		for x := o.TX; x < o.TX+o.TW; x++ {
			if m.In(x, y) {
				i := y*m.W + x
				if d > 0 {
					m.Block[i]++
				} else if m.Block[i] > 0 {
					m.Block[i]--
				}
			}
		}
	}
}

// HideObject removes an object from play (felled trees, mined ore).
func (w *World) HideObject(o *Object) {
	if o.Hidden {
		return
	}
	if o.Solid() {
		w.setBlock(o, -1)
	}
	o.Hidden = true
}

func (w *World) ShowObject(o *Object) {
	if !o.Hidden {
		return
	}
	o.Hidden = false
	if o.Solid() {
		w.setBlock(o, 1)
	}
}

func (w *World) RemoveObject(o *Object) {
	w.HideObject(o)
	m := o.Map
	for i, x := range m.Objects {
		if x == o {
			m.Objects = append(m.Objects[:i], m.Objects[i+1:]...)
			break
		}
	}
	delete(w.objByID, o.ID)
}

func (w *World) Obj(id int) *Object { return w.objByID[id] }

// ObjectsIn returns objects of a kind inside a building.
func (w *World) ObjectsIn(b *Building, k ObjKind) []*Object {
	var out []*Object
	for _, o := range b.Map.Objects {
		if o.Kind == k && o.Bld == b.ID && !o.Hidden {
			out = append(out, o)
		}
	}
	return out
}

func (w *World) ObjectsOf(m *Map, k ObjKind) []*Object {
	var out []*Object
	for _, o := range m.Objects {
		if o.Kind == k && !o.Hidden {
			out = append(out, o)
		}
	}
	return out
}

func (w *World) BuildingByKind(k BKind) *Building {
	for _, b := range w.Buildings {
		if b.Kind == k {
			return b
		}
	}
	return nil
}

func (w *World) BuildingAt(m *Map, px, py float64) *Building {
	tx, ty := int(px)/TS, int(py)/TS
	bi := m.BldAt(tx, ty)
	if bi < 0 || bi >= len(w.Buildings) {
		return nil
	}
	b := w.Buildings[bi]
	if b.Map != m || !b.Inside(tx, ty) {
		return nil
	}
	return b
}

func dist(ax, ay, bx, by float64) float64 { return math.Hypot(ax-bx, ay-by) }

func tileCenter(tx, ty int) (float64, float64) {
	return float64(tx*TS + TS/2), float64(ty*TS + TS/2 + 6)
}
