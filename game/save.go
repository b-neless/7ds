package game

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"
)

// Saves are versioned JSON written atomically (temp file + rename) with the
// previous save kept as a .bak for recovery. The world itself is rebuilt
// deterministically from its seed and then the saved state is applied, so
// every villager's position, needs, memories, relationships, knowledge and
// inventory survive a restart. Time does not pass while the game is closed.

const SaveVersion = 2

type SaveMeta struct {
	Name  string
	Day   int
	Time  string
	Place string
	Saved string
}

type ActorSave struct {
	Name     string
	ID       int
	Map      string
	X, Y     float64
	Dir      int
	HP       float64
	Coins    int
	Inv      map[ItemID]int
	Needs    [NumNeeds]float64
	Emo      Emotions
	Rel      map[int]*Rel
	Mem      []*Memory
	Knows    map[int]bool
	Src      map[int]*Hearsay `json:",omitempty"`
	Injured  bool
	Sleeping bool
	KO       bool
	KOT      float64
	Quest    string
	PatrolI  int
	GraveDay int
	// life record and identity (v2)
	Life       *NPCLife `json:",omitempty"`
	Look       *Look    `json:",omitempty"`
	Role       Role
	Title      string
	Home       string
	Work       string
	Dead       bool
	Restrained bool
	Speed      float64
	MaxHP      float64
	Faction    string
	Bio        string
	Pron       string
	Traits     Traits
	Fx         map[string]*magicFx `json:",omitempty"` // magic at work on them (threads.go)
	Forgot     []Memory            `json:",omitempty"` // memories veiled by magic
}

type PlayerSave struct {
	ID                  int
	Name                string
	PD                  *PlayerData
	Map                 string
	X, Y                float64
	HP                  float64
	St                  float64
	MP                  float64
	MaxHP, MaxSt, MaxMP float64
	Coins               int
	Inv                 map[ItemID]int
	Fx                  map[string]*magicFx `json:",omitempty"` // magic at work on you (threads.go)
	MoveCD              [3]float64          `json:",omitempty"`
	LawCD               [3]float64          `json:",omitempty"`
	Holding             int                 `json:",omitempty"` // the little one in your arms (cuddle.go), by ID
	Pillion             int                 `json:",omitempty"` // whoever rides behind you (ride_double.go), by ID
}

type ObjSave struct {
	ID      int
	Kind    ObjKind `json:",omitempty"`
	Map     string  `json:",omitempty"`
	TX, TY  int     `json:",omitempty"`
	Hidden  bool
	HP      float64
	Respawn float64
	Stage   int
	Growth  float64
	Lit     bool
	Items   map[ItemID]int
	Mine    bool
}

type BldSave struct {
	Name   string
	Map    string
	Stock  map[ItemID]int
	Back   map[ItemID]int `json:",omitempty"` // the store's back room
	Locked bool
	Till   int
	Owner  int     `json:",omitempty"` // actor ID (or the player's)
	Title  string  `json:",omitempty"`
	Ledger *Ledger `json:",omitempty"`
	Dirt   float64 `json:",omitempty"` // mud on the floor
	Wear   float64 `json:",omitempty"` // weathering (upkeep.go)
	Vacant int     `json:",omitempty"` // its keeper gone (work_change.go)
}

type SaveData struct {
	Version                     int
	Meta                        SaveMeta
	Seed                        uint64
	Clock                       float64
	NextID                      int
	Weather                     Weather
	Player                      PlayerSave
	NPCs                        []ActorSave
	Objects                     []ObjSave
	Blds                        []BldSave
	Tiles                       map[string]string
	Events                      []*Event
	Quests                      []*Quest
	Crime                       CrimeState
	Notices                     []string
	Admin                       *AdminState
	RelicsFound                 []string
	RelicState                  []*Relic               `json:",omitempty"`
	Furniture                   []FurnitureSave        `json:",omitempty"`
	Care                        map[int]*InfantCare    `json:",omitempty"` // infancy.go
	CareXP                      map[int]float64        `json:",omitempty"`
	LyingIn                     map[int]int            `json:",omitempty"`
	Outing                      *Outing                `json:",omitempty"` // outing.go
	Threads                     *ThreadsState          `json:",omitempty"` // threads_npc.go
	Laws                        *LawState              `json:",omitempty"` // threads_laws.go
	Horses                      []HorseSave            `json:",omitempty"`
	Pets                        []PetSave              `json:",omitempty"`
	Cases                       []*Case                `json:",omitempty"`
	Boats                       []BoatSave             `json:",omitempty"`
	FouledWater                 []FouledSpot           `json:",omitempty"`
	Muck                        []MuckSave             `json:",omitempty"`
	Remains                     []RemainsSave          `json:",omitempty"`
	Dropped                     []DroppedSave          `json:",omitempty"`
	Loans                       []*Loan                `json:",omitempty"`
	ChapelKeep                  []*KeptGoods           `json:",omitempty"` // (auction.go)
	ArchiveKeeper, ArchiveVisit int                    `json:",omitempty"` // (archive_keep.go)
	ArchiveShut                 bool                   `json:",omitempty"`
	TravHurt                    int                    `json:",omitempty"`
	FaithSites                  []*FaithSite           `json:",omitempty"`
	SalvageUntil                int                    `json:",omitempty"`
	Auction                     *Auction               `json:",omitempty"`
	PoorBox                     int                    `json:",omitempty"`
	Journals                    []*Journal             `json:",omitempty"`
	Tourneys                    []*Tourney             `json:",omitempty"`
	Fighters                    []int                  `json:",omitempty"`
	Techniques                  []*Invented            `json:",omitempty"`
	Travellers                  []int                  `json:",omitempty"`
	OldMaps                     []*MapRecord           `json:",omitempty"`
	Censuses                    []*Census              `json:",omitempty"`
	Carts                       []CartSave             `json:",omitempty"`
	Plots                       []PlotSave             `json:",omitempty"`
	Ceremonies                  []*Ceremony            `json:",omitempty"`
	Works                       []*Work                `json:",omitempty"`
	BoilUntil                   int                    `json:",omitempty"`
	FluxCases                   []int                  `json:",omitempty"`
	Env                         *EnvState              `json:",omitempty"`
	Pol                         *VillagePolitics       `json:",omitempty"`
	Alms                        int                    `json:",omitempty"`
	DoleGiven                   int                    `json:",omitempty"`
	Myths                       []*Myth                `json:",omitempty"`
	Small                       *SmallLife             `json:",omitempty"`
	Hearings                    []*Hearing             `json:",omitempty"`
	Inventions                  []*Invention           `json:",omitempty"`
	Legacies                    []*Legacy              `json:",omitempty"`
	Lineage                     map[int]*LineRec       `json:",omitempty"`
	ChronLost                   map[int]int            `json:",omitempty"`
	Cond                        *WorldConditions       `json:",omitempty"`
	Demos                       []*Demo                `json:",omitempty"`
	Records                     map[int][]*Conviction  `json:",omitempty"`
	Debts                       []*Debt                `json:",omitempty"`
	Visit                       *Visit                 `json:",omitempty"`
	Meetings                    []*Meeting             `json:",omitempty"`
	Pigeons                     []*Pigeon              `json:",omitempty"`
	PigeonMail                  []*PigeonMsg           `json:",omitempty"`
	LoftGrain                   int                    `json:",omitempty"`
	Traps                       []TrapSave             `json:",omitempty"`
	Campfires                   []CampfireSave         `json:",omitempty"`
	Flock                       bool                   `json:",omitempty"` // saved since Gil kept sheep
	Flood                       int                    `json:",omitempty"` // the Wend in flood till this day (day+1)
	HayDay                      int                    `json:",omitempty"` // the hay meadow last mown (day+1)
	EcoZ                        []byte                 `json:",omitempty"` // the country's animals (gzipped JSON EcoSave)
	Herdbook                    []*HerdRec             `json:",omitempty"`
	Dwellings                   []*Dwelling            `json:",omitempty"`
	FishTally                   [][2]float64           `json:",omitempty"`
	FishClosed                  map[int]int            `json:",omitempty"`
	Ponds                       []*Pond                `json:",omitempty"`
	NextPondID                  int                    `json:",omitempty"`
	TubFish                     []*TubFish             `json:",omitempty"`
	Sunk                        []*SunkThing           `json:",omitempty"`
	SunkLaid                    bool                   `json:",omitempty"`
	AnglerLog                   map[int]map[string]int `json:",omitempty"`
	Captives                    []*Captive             `json:",omitempty"`
	Park                        *Park                  `json:",omitempty"`
	Hunts                       []*LooseHunt           `json:",omitempty"` // a loose dangerous animal's hunt (loosehunt.go)
	Martial                     map[int]*Practice      `json:",omitempty"`
	MastersSeed                 bool                   `json:",omitempty"`
	StyleLost                   map[string]float64     `json:",omitempty"`
	LostTech                    map[string]bool        `json:",omitempty"`
	Projects                    []*Project             `json:",omitempty"`
	BirdFood                    []*FoodPile            `json:",omitempty"`
	FeedSpots                   map[int]*FeedSpot      `json:",omitempty"`
	NextProject                 int                    `json:",omitempty"`
	Raised                      []*Raised              `json:",omitempty"`
	NextDwellID                 int                    `json:",omitempty"`
	NextLID                     int                    `json:",omitempty"`
	eco                         *EcoSave
	Happening                   *Happening `json:",omitempty"`
	Legend                      int        `json:",omitempty"` // 1 caught, 2 hung at the Kettle
	CartsSaved                  bool       `json:",omitempty"`
	BoatsSaved                  bool       `json:",omitempty"`
	PetsSaved                   bool       `json:",omitempty"`
	Ancestors                   []Ancestor `json:",omitempty"`
	Stars                       [][2]int   `json:",omitempty"`
	StartPop                    int        `json:",omitempty"`
	FestJudged                  int        `json:",omitempty"`
	DayOffset                   int
	History                     []*HistEntry
	Realm                       *Realm
	FolkZ                       []byte       `json:",omitempty"` // the realm's people, gzipped JSON (world_folk.go)
	Live                        []*LivePlace `json:",omitempty"` // places out in the realm lives are lived in (liveplace.go)
	BirdsZ                      []byte       `json:",omitempty"` // every bird of the valley, gzipped JSON (birdfolk.go)
	Books                       []*Book      `json:",omitempty"`
}

// buildSave captures the whole world as save data.
func (g *Game) buildSave() (*SaveData, error) {
	w := g.W
	if w == nil || w.Player == nil || w.Player.P == nil || g.State != StPlay {
		return nil, errors.New("nothing to save")
	}
	p := w.Player
	sd := &SaveData{Version: SaveVersion, Seed: w.Seed, Clock: w.Clock, StartPop: w.startPop, FestJudged: w.FestJudged, NextID: w.nextID, Weather: *w.Weather, Tiles: map[string]string{},
		Events: w.Events, Quests: w.Quests, Crime: *w.Crime, Notices: w.Notices, DayOffset: w.DayOffset, History: w.History, Admin: w.Admin, Realm: w.Realm, Books: w.WrittenBooks}
	sd.Live = w.Live
	if len(w.Folk) > 0 {
		z, err := packFolk(w.Folk)
		if err != nil {
			return nil, err
		}
		sd.FolkZ = z
	}
	sd.BirdsZ = packBirds(w.Birdfolk)
	sd.Crime.Arrest = nil
	place := p.Map.Name
	if b := w.BuildingAt(p.Map, p.X, p.Y); b != nil {
		place = b.Name
	}
	sd.Meta = SaveMeta{Name: p.Name, Day: w.Day(), Time: w.TimeString(), Place: place, Saved: time.Now().Format("2006-01-02 15:04")}
	sd.Player = PlayerSave{ID: p.ID, Name: p.Name, PD: p.P, Map: p.Map.ID, X: p.X, Y: p.Y, HP: p.HP, St: p.St, MP: p.MP, MaxHP: p.MaxHP, MaxSt: p.MaxSt, MaxMP: p.MaxMP, Coins: p.Coins, Inv: p.Inv.Items, Fx: p.Fx, MoveCD: p.Cb.MoveCD, LawCD: p.Cb.LawCD}
	if c := p.CarryingActor; c != nil && carryingLittle(p) && c.Pet == nil && c.Wild == nil {
		sd.Player.Holding = c.ID // a child in your arms (a pet or a wild thing is put down by the save, as before)
	}
	if t := p.Pillion; t != nil && p.Riding != nil {
		sd.Player.Pillion = t.ID
	}
	if w.walkingTown() {
		// out in a town's streets: kept as being in the town, with where you
		// stood; the streets are laid out again on loading
		p.P.WalkX, p.P.WalkY = p.X, p.Y
		sd.Player.Map = w.Over.ID
		sd.Player.X, sd.Player.Y = tileCenter(OverW-1, 45)
	}
	for _, a := range w.Actors {
		if a.NPC == nil || a.Kind != KNPC || a == w.Caravan || a == w.Grinder || a == w.Pilgrim || (a.Removed && !a.NPC.Dead && a.NPC.Away == "" && !onTrip(a) && a.NPC.Expedition == 0) {
			continue
		}
		n := a.NPC
		as := ActorSave{Name: a.Name, ID: a.ID, Map: a.Map.ID, X: a.X, Y: a.Y, Dir: a.Dir, HP: a.HP, Coins: a.Coins, Inv: a.Inv.Items,
			Needs: n.Needs, Emo: n.Emo, Rel: n.Rel, Mem: n.Mem, Knows: n.Knows, Src: n.Src, Injured: n.Injured, Sleeping: a.Sleeping, KO: a.KO, KOT: a.KOT, PatrolI: n.PatrolI, GraveDay: n.graveDay,
			Fx: a.Fx, Forgot: n.Forgot}
		life := n.NPCLife
		as.Life = &life
		if a.Sheet != nil {
			l := plainLook(a)
			as.Look = &l
		}
		as.Role, as.Title, as.Dead, as.Restrained, as.Speed, as.MaxHP = n.Role, n.Title, n.Dead, a.Restrained, a.Speed, a.MaxHP
		as.Faction, as.Bio, as.Pron, as.Traits = n.Faction, n.Bio, n.Pron, n.Tr
		if n.Home != nil {
			as.Home = n.Home.Name
		}
		if n.Work != nil {
			as.Work = n.Work.Name
		}
		if n.Quest != nil {
			as.Quest = n.Quest.ID
		}
		sd.NPCs = append(sd.NPCs, as)
	}
	for _, m := range w.MapList {
		if m.Transient {
			continue // a town's streets, laid out again when walked
		}
		b := make([]byte, len(m.T))
		for i, t := range m.T {
			b[i] = byte(t)
		}
		sd.Tiles[m.ID] = base64.StdEncoding.EncodeToString(b)
		for _, o := range m.Objects {
			if o.Kind == ORockWall || o.Placed || o.hay || o.Kind == OAnimalHome || o.dwell != 0 {
				continue // rock walls are temporary; your furniture is saved apart
			}
			if o.Hidden || o.Kind == OCrop || o.Items != nil || o.HP != o.MaxHP || o.Owner == p {
				sd.Objects = append(sd.Objects, ObjSave{ID: o.ID, Kind: o.Kind, Map: m.ID, TX: o.TX, TY: o.TY, Hidden: o.Hidden, HP: o.HP, Respawn: o.Respawn, Stage: o.Stage, Growth: o.Growth, Lit: o.Lit, Items: o.Items, Mine: o.Owner == p})
			}
		}
	}
	for _, b := range w.Buildings {
		owner := 0
		if b.Owner != nil {
			owner = b.Owner.ID
		}
		sd.Blds = append(sd.Blds, BldSave{Name: b.Name, Map: b.Map.ID, Stock: b.Stock, Back: b.Back, Locked: b.Locked, Till: b.Till, Owner: owner, Title: b.Title, Ledger: b.Ledger, Dirt: b.Dirt, Wear: b.Wear, Vacant: b.Vacant})
	}
	sd.Stars = w.FallenStars
	sd.Ancestors = w.Ancestors
	sd.Horses = w.saveHorses()
	sd.Pets, sd.PetsSaved = w.savePets(), true
	sd.Cases = w.Cases
	sd.Boats, sd.BoatsSaved = w.saveBoats(), true
	sd.FouledWater = w.fouledWater
	sd.Remains = w.saveRemains()
	sd.Dropped = w.saveDropped()
	sd.Loans = w.Loans
	sd.ChapelKeep, sd.Auction, sd.PoorBox = w.ChapelKeep, w.Auction, w.PoorBox
	sd.ArchiveKeeper, sd.ArchiveVisit, sd.ArchiveShut = w.ArchiveKeeper, w.ArchiveVisit, w.ArchiveShut
	sd.TravHurt, sd.FaithSites, sd.SalvageUntil = w.TravHurt, w.FaithSites, w.SalvageUntil
	sd.Journals = w.Journals
	sd.Tourneys, sd.Fighters = w.Tourneys, w.Fighters
	sd.Techniques = w.Techniques
	sd.Travellers = w.Travellers
	sd.OldMaps, sd.Censuses = w.Maps2, w.Censuses
	for c, v := range w.Muck {
		sd.Muck = append(sd.Muck, MuckSave{X: c[0], Y: c[1], N: v})
	}
	// in a fixed order, so the same world always saves the same file
	sort.Slice(sd.Muck, func(i, j int) bool {
		a, b := sd.Muck[i], sd.Muck[j]
		return a.Y < b.Y || a.Y == b.Y && a.X < b.X
	})
	sd.Carts, sd.CartsSaved = w.saveCarts(), true
	sd.Plots = w.savePlots()
	sd.Ceremonies = w.Ceremonies
	sd.Works = w.Works
	sd.BoilUntil, sd.FluxCases = w.BoilUntil, w.FluxCases
	sd.Env, sd.Pol = w.Env, w.Pol
	sd.Alms, sd.DoleGiven, sd.Myths = w.Alms, w.DoleGiven, w.Myths
	sd.Small = w.Small
	sd.Hearings, sd.Records, sd.Debts = w.Hearings, w.Records, w.Debts
	sd.Inventions, sd.Demos = w.Inventions, w.Demos
	sd.Legacies = w.Legacies
	sd.Lineage, sd.ChronLost = w.Lineage, w.ChronicleLost
	cd := w.Cond
	sd.Cond = &cd
	sd.Visit = w.Visit
	sd.Meetings = w.Meetings
	sd.Pigeons, sd.PigeonMail, sd.LoftGrain = w.Pigeons, w.PigeonMail, w.LoftGrain
	sd.Traps = w.saveTraps()
	sd.Campfires = w.saveCampfires()
	sd.Flock = true
	sd.Flood = w.FloodUntil
	sd.HayDay = w.HayDay
	sd.Herdbook, sd.NextLID = w.Herdbook, w.NextLID
	sd.Dwellings, sd.NextDwellID = w.Dwellings, w.NextDwellID
	sd.FishTally, sd.FishClosed = w.FishTally, w.FishClosed
	sd.Ponds, sd.NextPondID = w.Ponds, w.NextPondID
	sd.TubFish = w.TubFish
	sd.Sunk, sd.SunkLaid, sd.AnglerLog = w.Sunk, w.SunkLaid, w.AnglerLog
	sd.Captives = w.Captives
	sd.Park = w.Park
	sd.Hunts = w.Hunts
	sd.Martial, sd.MastersSeed, sd.StyleLost, sd.LostTech = w.Martial, w.MastersSeeded, w.StyleLost, w.LostTech
	sd.Projects, sd.NextProject, sd.Raised = w.Projects, w.NextProject, w.Raised
	sd.BirdFood, sd.FeedSpots = w.BirdFood, w.FeedSpots
	if w.Eco != nil {
		z, err := packEco(w.Eco.save())
		if err != nil {
			return nil, err
		}
		sd.EcoZ = z
	}
	sd.Happening = w.Happening
	if w.LegendCaught {
		sd.Legend = 1
		if w.LegendHung {
			sd.Legend = 2
		}
	}
	sd.Furniture = w.saveFurniture()
	sd.Care, sd.CareXP, sd.LyingIn = w.Care, w.CareXP, w.LyingIn
	sd.Outing = w.Outing
	sd.Threads = w.Threads
	sd.Laws = w.LawState
	sd.RelicState = w.Relics
	for _, rl := range w.Relics {
		if rl.Found {
			sd.RelicsFound = append(sd.RelicsFound, rl.Name)
		}
	}
	return sd, nil
}

func (g *Game) Save(slot int) error {
	sd, err := g.buildSave()
	if err != nil {
		return err
	}
	data, err := json.Marshal(sd)
	if err != nil {
		return err
	}
	path := g.SavePath(slot)
	if old, err := os.ReadFile(path); err == nil {
		_ = atomicWrite(path+".bak", old)
	}
	if err := atomicWrite(path, data); err != nil {
		return err
	}
	g.Slot = slot
	return nil
}

func readSave(path string) (*SaveData, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sd := &SaveData{}
	if err := json.Unmarshal(b, sd); err != nil {
		return nil, fmt.Errorf("corrupt save: %w", err)
	}
	if sd.Version > SaveVersion {
		return nil, fmt.Errorf("save is from a newer version (%d)", sd.Version)
	}
	if _, err := sd.ecoData(); err != nil {
		return nil, fmt.Errorf("corrupt save: %w", err)
	}
	if len(sd.FolkZ) > 0 {
		if _, err := unpackFolk(sd.FolkZ); err != nil {
			return nil, fmt.Errorf("corrupt save: %w", err)
		}
	}
	if len(sd.BirdsZ) > 0 {
		if err := (&World{}).checkBirds(sd.BirdsZ); err != nil {
			return nil, fmt.Errorf("corrupt save: %w", err)
		}
	}
	return sd, nil
}

func (g *Game) Load(slot int) error {
	path := g.SavePath(slot)
	sd, err := readSave(path)
	if err != nil {
		// recovery: fall back to the backup copy
		bak, err2 := readSave(path + ".bak")
		if err2 != nil {
			return err
		}
		sd = bak
	}
	if err := g.loadSave(sd); err != nil {
		return err
	}
	g.Slot = slot
	return nil
}

// loadSave rebuilds the world from save data.
func (g *Game) loadSave(sd *SaveData) error {
	if sd.Cond != nil {
		pendingConditions = *sd.Cond // the same kind of world, made again from its seed
	}
	w := GenerateWorld(sd.Seed)
	w.SpawnRoster()
	w.DayLen = g.Set.DayLen * 60
	pd := sd.Player.PD
	if pd == nil {
		return errors.New("save has no player")
	}
	fresh := *pd
	w.NewPlayer(sd.Player.Name, &fresh)
	p := w.Player
	// people's inventions first: their items, recipes and plans are real
	// before anything that holds or refers to them is restored
	w.Inventions, w.Demos = sd.Inventions, sd.Demos
	w.applyInventions()
	w.Legacies = sd.Legacies
	w.Lineage, w.ChronicleLost = sd.Lineage, sd.ChronLost
	// places out in the realm someone lives in, laid out again as they
	// were first laid out (their own things and changes restored over them
	// below, like the valley's), with fresh numbers for what's in them
	if sd.NextID > w.nextID {
		w.nextID = sd.NextID
	}
	w.Live = sd.Live
	w.raiseLive()
	// restore tiles before baking
	for id, s := range sd.Tiles {
		m := w.Maps[id]
		b, err := base64.StdEncoding.DecodeString(s)
		if m == nil || err != nil || len(b) != len(m.T) {
			continue
		}
		for i := range b {
			m.T[i] = Tile(b[i])
		}
		m.ver++
	}
	// the buildings put up during the story stand again, in the order they
	// went up, before anyone's ownership is restored
	w.Raised = sd.Raised
	w.restoreRaised()
	w.Clock = sd.Clock
	w.DayOffset = sd.DayOffset
	if sd.StartPop > 0 {
		w.startPop = sd.StartPop
	}
	w.FestJudged = sd.FestJudged
	for _, n := range sd.RelicsFound {
		for _, rl := range w.Relics {
			if rl.Name == n {
				rl.Found = true
			}
		}
	}
	for _, st := range sd.RelicState {
		for _, rl := range w.Relics {
			if rl.Name == st.Name {
				rl.Party, rl.ForSale, rl.Shards = st.Party, st.ForSale, st.Shards
			}
		}
	}
	if sd.Admin != nil {
		w.Admin = sd.Admin
		for _, ci := range w.Admin.Custom {
			w.addCustomItem(ci)
		}
	}
	w.WrittenBooks = sd.Books
	w.Folk, w.folkI = nil, nil
	if len(sd.FolkZ) > 0 {
		f, err := unpackFolk(sd.FolkZ)
		if err != nil {
			return fmt.Errorf("corrupt save: %w", err) // never a quietly empty world
		}
		w.Folk = f
	}
	if sd.Realm != nil {
		w.Realm = sd.Realm
		if w.Realm != nil {
			w.Realm.initWorks()
		}
		if k := w.Realm.K("Hearthmoor"); k != nil && k.KnownRuler != "" {
			w.Ruler = k.KnownRuler
		}
	}
	if sd.History != nil {
		w.History = sd.History
	}
	w.applySeason(true)
	for _, m := range w.MapList {
		BakeGround(m)
	}
	if sd.NextID > w.nextID {
		w.nextID = sd.NextID
	}
	wt := sd.Weather
	*w.Weather = wt
	w.Events = sd.Events
	w.Quests = sd.Quests
	w.Notices = sd.Notices
	cs := sd.Crime
	*w.Crime = cs
	if w.Crime.Stolen == nil {
		w.Crime.Stolen = map[ItemID]int{}
	}
	// player
	p.P = pd
	if pd.Age == 0 {
		pd.Age = 18 // saves from before ages were kept
	}
	if pd.Needs.Warmth == 0 && !pd.Dead {
		pd.Needs.Warmth = 100 // saves from before warmth was kept
	}
	if pd.Heard == nil {
		pd.Heard = map[int]bool{}
	}
	if pd.Codex == nil {
		pd.Codex = map[string]bool{}
	}
	if pd.ReadBooks == nil {
		pd.ReadBooks = map[int]bool{}
	}
	if pd.Recent == nil {
		pd.Recent = map[ActorKind]float64{}
	}
	ps := sd.Player
	if m := w.Maps[ps.Map]; m != nil {
		p.Map = m
	}
	p.X, p.Y, p.HP, p.St, p.MP, p.Coins = ps.X, ps.Y, ps.HP, ps.St, ps.MP, ps.Coins
	p.Fx, p.Cb.MoveCD, p.Cb.LawCD = ps.Fx, ps.MoveCD, ps.LawCD
	if ps.MaxHP > 0 {
		p.MaxHP, p.MaxSt, p.MaxMP = ps.MaxHP, ps.MaxSt, ps.MaxMP
	}
	p.Inv.Items = ps.Inv
	if p.Inv.Items == nil {
		p.Inv.Items = map[ItemID]int{}
	}
	w.RefreshLook(p)
	// objects
	for _, os := range sd.Objects {
		o := w.Obj(os.ID)
		if os.Map != "" && o != nil && o.Kind == os.Kind && o.Map.ID == os.Map && (o.TX != os.TX || o.TY != os.TY) && carriable(o) {
			// a prop that was carried somewhere else
			o.TX, o.TY = os.TX, os.TY
			o.X = float64(os.TX*TS) + TS/2
			o.Y = float64((os.TY + 1) * TS)
			o.Bld = o.Map.BldAt(os.TX, os.TY)
		} else if os.Map != "" && (o == nil || o.Kind != os.Kind || o.TX != os.TX || o.TY != os.TY || o.Map.ID != os.Map) {
			// the world was generated a little differently: find it by place
			o = nil
			if m := w.Maps[os.Map]; m != nil {
				for _, c := range m.Objects {
					if c.Kind == os.Kind && c.TX == os.TX && c.TY == os.TY {
						o = c
						break
					}
				}
			}
		}
		if o == nil {
			continue
		}
		o.HP, o.Respawn, o.Lit, o.Items = os.HP, os.Respawn, os.Lit, os.Items
		if o.Kind == OGrave || o.Kind == ODig || o.Kind == OKeg {
			o.Stage = os.Stage
		}
		if o.Kind == OCrop {
			o.Stage, o.Growth = os.Stage, os.Growth
			o.Art = cropArt(o.Var, o.Stage)
		}
		if os.Mine {
			o.Owner = p
		}
		if os.Hidden {
			w.HideObject(o)
		} else {
			w.ShowObject(o)
		}
	}
	pendingOwners := map[*Building]int{}
	for _, bs := range sd.Blds {
		for _, b := range w.Buildings {
			if b.Name == bs.Name && b.Map.ID == bs.Map {
				if bs.Stock != nil {
					b.Stock = bs.Stock
				}
				if bs.Back != nil {
					b.Back = bs.Back
				} else if b.Kind == BStore {
					b.Back = copyStock(b.StockTarget) // an older save: what was in the back room
				}
				b.Locked, b.Till = bs.Locked, bs.Till
				b.Dirt = bs.Dirt
				b.Wear = bs.Wear
				b.Vacant = bs.Vacant
				if bs.Ledger != nil {
					b.Ledger = bs.Ledger
				}
				if bs.Title != "" {
					b.Title = bs.Title
				}
				if bs.Owner != 0 {
					pendingOwners[b] = bs.Owner
				}
			}
		}
	}
	// villagers
	quests := map[string]*Quest{}
	for _, q := range w.Quests {
		quests[q.ID] = q
	}
	// Match saved people to the regenerated world by name first (IDs can
	// shift when a newer version generates the world slightly differently),
	// then give everyone back their saved ID so every reference agrees.
	freshByID := map[int]*Actor{}
	for _, a := range w.Actors {
		freshByID[a.ID] = a
	}
	matched := map[*Actor]bool{}
	savedIDs := map[int]bool{}
	for _, as := range sd.NPCs {
		savedIDs[as.ID] = true
	}
	for _, as := range sd.NPCs {
		a := w.ByName[as.Name]
		if a == nil || a.NPC == nil || matched[a] || a == p {
			a = freshByID[as.ID]
			if a != nil && (a.NPC == nil || matched[a] || a == p) {
				a = nil
			}
		}
		if a != nil {
			matched[a] = true
			a.ID = as.ID
		}
		if a == nil && as.Life != nil && as.Life.Extra {
			a = w.recreatePerson(as)
		}
		if a == nil {
			continue
		}
		n := a.NPC
		w.restorePerson(a, as)
		if a.Seat != nil {
			w.StandUp(a)
		}
		if m := w.Maps[as.Map]; m != nil {
			a.Map = m
		}
		a.X, a.Y, a.Dir, a.HP, a.Coins = as.X, as.Y, as.Dir, as.HP, as.Coins
		if as.Inv != nil {
			a.Inv.Items = as.Inv
		}
		n.Needs, n.Emo = as.Needs, as.Emo
		if as.Rel != nil {
			n.Rel = as.Rel
		}
		n.Mem = as.Mem
		a.Fx, n.Forgot = as.Fx, as.Forgot
		if as.Knows != nil {
			n.Knows = as.Knows
		}
		n.Src = as.Src
		n.Injured, a.KO, a.KOT, n.PatrolI, n.graveDay = as.Injured, as.KO, as.KOT, as.PatrolI, as.GraveDay
		n.Quest = quests[as.Quest]
		n.Act = nil
		if as.Sleeping && n.Bed != nil && n.Bed.Map == a.Map {
			w.SitOn(a, n.Bed, n.BedSpot)
		} else {
			w.Unstick(a)
		}
	}
	w.relinkLive() // a roofless household back to its bedrolls (liveplace.go)
	// the player keeps their saved identity too
	pid := sd.Player.ID
	if pid == 0 {
		pid = inferPlayerID(sd)
	}
	if pid != 0 {
		p.ID = pid
		savedIDs[pid] = true
	}
	// houses belong to whoever owned them (heirs, buyers), now IDs agree
	for b, id := range pendingOwners {
		if id == p.ID {
			b.Owner = p
		} else if a := w.actorByID(id); a != nil {
			b.Owner = a
		}
	}
	w.loadFurniture(sd.Furniture, p)
	w.Care, w.CareXP, w.LyingIn = sd.Care, sd.CareXP, sd.LyingIn
	w.Outing = sd.Outing // the parent picks it up again where it was
	w.Threads = sd.Threads
	w.LawState = sd.Laws
	w.settleThreads() // an older save: the Seven Threads settled now, once
	w.loadHorses(sd.Horses)
	if c := w.actorByID(sd.Player.Holding); c != nil && sd.Player.Holding != 0 && c.NPC != nil && c.CarriedBy == nil && !c.Removed && w.littleOne(c) {
		// still in your arms, in the saddle or out of it
		p.CarryingActor, c.CarriedBy, c.Cuddled = c, p, true
		c.NPC.Act = nil
		c.X, c.Y, c.Map = p.X, p.Y-1, p.Map
	}
	if t := w.actorByID(sd.Player.Pillion); t != nil && sd.Player.Pillion != 0 && p.Riding != nil && t.NPC != nil && !t.Removed && t.Behind == nil {
		p.Pillion, t.Behind = t, p // still up behind you
		t.NPC.Act = nil
		w.pillionTick(0)
	}
	if sd.PetsSaved {
		w.loadPets(sd.Pets)
		if !sd.Flock {
			w.placeFarmSheep(w.Over) // a save from before the sheep
		}
	}
	w.Cases = sd.Cases
	if sd.BoatsSaved {
		w.loadBoats(sd.Boats)
		w.fouledWater = sd.FouledWater
		w.loadRemains(sd.Remains)
		w.loadDropped(sd.Dropped)
		w.Loans = sd.Loans
		w.ChapelKeep, w.Auction, w.PoorBox = sd.ChapelKeep, sd.Auction, sd.PoorBox
		w.ArchiveKeeper, w.ArchiveVisit, w.ArchiveShut = sd.ArchiveKeeper, sd.ArchiveVisit, sd.ArchiveShut
		w.TravHurt, w.FaithSites, w.SalvageUntil = sd.TravHurt, sd.FaithSites, sd.SalvageUntil
		w.restoreFaithSites()
		w.restoreArchiveShut()
		w.Journals = sd.Journals
		w.Tourneys, w.Fighters = sd.Tourneys, sd.Fighters
		w.Techniques = sd.Techniques
		w.Travellers = sd.Travellers
		w.Maps2, w.Censuses = sd.OldMaps, sd.Censuses
		w.Muck = map[[2]int]float64{}
		for _, ms := range sd.Muck {
			w.Muck[[2]int{ms.X, ms.Y}] = ms.N
		}
		w.syncMuckHeaps()
	}
	if sd.CartsSaved {
		w.loadCarts(sd.Carts)
	}
	w.loadPlots(sd.Plots, p)
	w.restoreScarecrows()
	w.ensureMailbox()
	w.FloodUntil = sd.Flood
	w.HayDay = sd.HayDay
	if sd.Herdbook != nil {
		w.Herdbook, w.NextLID = sd.Herdbook, sd.NextLID
	}
	w.Dwellings, w.NextDwellID = sd.Dwellings, sd.NextDwellID
	w.FishTally, w.FishClosed = sd.FishTally, sd.FishClosed
	w.Ponds, w.NextPondID = sd.Ponds, sd.NextPondID
	w.TubFish = sd.TubFish
	w.Sunk, w.SunkLaid, w.AnglerLog = sd.Sunk, sd.SunkLaid, sd.AnglerLog
	w.sinkFinds() // a save from before the riverbed was counted
	w.Captives = sd.Captives
	w.Park = sd.Park
	w.Hunts = sd.Hunts
	w.Martial, w.MastersSeeded, w.StyleLost, w.LostTech = sd.Martial, sd.MastersSeed, sd.StyleLost, sd.LostTech
	w.Projects, w.NextProject = sd.Projects, sd.NextProject
	w.BirdFood, w.FeedSpots = sd.BirdFood, sd.FeedSpots
	w.restoreProjects()
	w.seedMasters() // a save from before the fighting styles
	w.restorePonds()
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OFishTub {
				w.refreshTub(o)
			}
		}
	}
	w.restoreDwellings()
	w.seedKegs(w.BuildingByKind(BTavern), false) // an older save: the back room's ale goes into a cask
	w.placePrivies()                             // (made with the world; an older one had none)
	w.spawnHawk()                                // your hawk, from her record
	es, err := sd.ecoData()
	if err != nil {
		return err
	}
	w.loadEco(es)
	if err := w.unpackBirds(sd.BirdsZ); err != nil {
		return fmt.Errorf("corrupt save: %w", err) // never a quietly birdless valley
	}
	w.restoreCaptives() // the kept animals back in their pens
	w.Ceremonies = sd.Ceremonies
	w.Works = sd.Works
	w.BoilUntil, w.FluxCases = sd.BoilUntil, sd.FluxCases
	w.Env, w.Pol = sd.Env, sd.Pol
	w.Alms, w.DoleGiven, w.Myths = sd.Alms, sd.DoleGiven, sd.Myths
	w.Small = sd.Small
	w.Hearings, w.Records, w.Debts = sd.Hearings, sd.Records, sd.Debts
	for _, h := range w.Hearings {
		w.nextHearing = max(w.nextHearing, h.ID)
	}
	w.Visit = sd.Visit
	w.Meetings = sd.Meetings
	w.Pigeons, w.PigeonMail, w.LoftGrain = sd.Pigeons, sd.PigeonMail, sd.LoftGrain
	w.initPigeons()  // an older save: the loft's first birds
	w.realmTongues() // an older save: the realm's people their own tongues
	w.placeLoft()
	w.loadTraps(sd.Traps, p)
	w.loadCampfires(sd.Campfires)
	if t := p.P.Treasure; t != nil {
		w.placeTreasure(t.TX, t.TY)
	}
	w.restoreHappening(sd.Happening)
	w.restoreBedroll()
	w.restoreGuestBed()
	w.LegendCaught, w.LegendHung = sd.Legend >= 1, sd.Legend >= 2
	if w.LegendHung {
		w.hangLegend()
	}
	w.rebuildWorks()
	w.rebuildWild()
	w.rebuildStakes()
	w.rebuildSmall()
	w.Ancestors = sd.Ancestors
	w.restoreAncestorGraves()
	w.FallenStars = sd.Stars
	for _, st := range w.FallenStars {
		w.placeStar(st[0], st[1])
	}
	// anyone in the fresh world who wasn't in the save, and now clashes
	for _, a := range w.Actors {
		if a != p && !matched[a] && savedIDs[a.ID] && !(a.NPC != nil && a.NPC.Extra) {
			a.ID = w.NewID()
		}
	}
	g.attach(w)
	g.State = StPlay
	g.UI.reset()
	g.fade = 1
	w.Toast("Loaded: "+sd.Meta.Name+", day "+itoa(sd.Meta.Day)+" "+sd.Meta.Time, 0xa0ffa0)
	return nil
}

func (g *Game) slotInfo(slot int) string {
	sd, err := readSave(g.SavePath(slot))
	if err != nil {
		if _, e2 := os.Stat(g.SavePath(slot)); e2 == nil {
			return "(damaged — will try backup)"
		}
		return "(empty)"
	}
	m := sd.Meta
	return fmt.Sprintf("%s · Day %d %s · %s · %s", m.Name, m.Day, m.Time, m.Place, m.Saved)
}

func (g *Game) latestSlot() int {
	best, bt := -1, time.Time{}
	for i := 0; i < 3; i++ {
		st, err := os.Stat(g.SavePath(i))
		if err == nil && st.ModTime().After(bt) {
			best, bt = i, st.ModTime()
		}
	}
	return best
}

// inferPlayerID finds the player's ID in a save made before it was stored:
// the ID most villagers hold a relationship with that isn't a villager.
func inferPlayerID(sd *SaveData) int {
	people := map[int]bool{}
	for _, as := range sd.NPCs {
		people[as.ID] = true
	}
	count := map[int]int{}
	for _, as := range sd.NPCs {
		for id := range as.Rel {
			if !people[id] {
				count[id]++
			}
		}
	}
	best, bc := 0, 0
	for id, c := range count {
		if c > bc || (c == bc && id < best) {
			best, bc = id, c
		}
	}
	return best
}
