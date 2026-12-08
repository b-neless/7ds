package game

import (
	"math"
	"sort"
)

// ---------------------------------------------------------------------------
// NPC identity and state

type Role int

const (
	RoleNone Role = iota
	RoleInnkeeper
	RoleCook
	RoleBard
	RoleSmith
	RoleHerbalist
	RoleChild
	RoleBaker
	RoleMerchant
	RolePriest
	RoleScholar
	RoleWarden
	RoleFarmer
	RoleFisher
	RoleElder
	RoleWoodcutter
	RoleTraveller
)

var RoleTitles = map[Role]string{
	RoleInnkeeper: "Innkeeper", RoleCook: "Cook", RoleBard: "Bard", RoleSmith: "Blacksmith", RoleHerbalist: "Herbalist",
	RoleChild: "Child", RoleBaker: "Baker", RoleMerchant: "Merchant", RolePriest: "Priest", RoleScholar: "Scholar",
	RoleWarden: "Warden", RoleFarmer: "Farmer", RoleFisher: "Fisher", RoleElder: "Elder", RoleWoodcutter: "Woodcutter",
	RoleTraveller: "Traveller",
}

type Traits struct {
	Social, Diligent, Brave, Temper, Curious, Pious, Generous, Cheer float64
}

type Need int

const (
	NHunger Need = iota
	NEnergy
	NSocial
	NFun
	NComfort
	NumNeeds
)

var NeedNames = []string{"Hunger", "Energy", "Social", "Fun", "Comfort"}

type Emotions struct {
	Happy, Anger, Fear, Sad, Stress, Suspicion, Confidence, Embarrass float64
}

type Rel struct {
	Aff     float64 // -100..100
	Trust   float64
	Respect float64
	Fam     float64 // familiarity 0..100
	Tag     string
	Attract float64 // romantic interest (adults only)
	Fear    float64
	Resent  float64
	Loyal   float64
	Family  bool
	Romance int    // 0 none, 1 crush, 2 courting, 3 engaged, 4 married, 5 former
	Kin     string // e.g. "parent", "child", "sibling", "spouse", "mentor"
	Owed    int    `json:",omitempty"` // favours of theirs you owe (threads_talk.go)
}

type MemKind int

const (
	MemMet MemKind = iota
	MemHelped
	MemGift
	MemInsult
	MemCompliment
	MemTheft
	MemAssault
	MemThreat
	MemRescued
	MemDuelLost
	MemDuelWon
	MemWolves
	MemFire
	MemQuestDone
	MemBrokenPromise
	MemApology
	MemTrade
	MemSpell
	MemArrested
	MemGrief
	MemMarried
	MemChild
	MemCourted
	MemImplanted
	MemWitnessed
	MemDanced
	MemGrewUp // something from a childhood lived far away (distant_childhood.go)
)

type Memory struct {
	Kind  MemKind
	Who   int
	Day   int
	Sev   float64
	Note  string
	Str   float64
	Event int
}

// Event is a piece of knowledge that spreads through witnesses and gossip.
type EvKind int

const (
	EvTheft EvKind = iota
	EvAssault
	EvWolves
	EvFire
	EvHeroic
	EvGift
	EvCaravan
	EvFestival
	EvArrest
	EvSpell
	EvVandal
	EvDuel
	EvQuest
	EvDeath
	EvBirth
	EvMarriage
	EvKidnap
	EvMurder
	EvDiscovery
	EvLegend
	EvRealm
	EvSick
	EvCourt
	EvPromotion
	EvChild // a child's milestone, told by a proud parent (infancy.go)
)

type Event struct {
	ID      int
	Kind    EvKind
	Who     int
	Victim  int
	Day     int
	Clock   float64
	Sal     float64
	Text    string
	Place   string
	Crime   bool
	Counted bool
}

type NPC struct {
	taken       int                // a carried child's parents: 1 looking for them, 2 raised the alarm
	bodyAcc     float64            // minutes since thirst, grime and cold were last reckoned (npc_body.go)
	Langs       map[string]float64 `json:",omitempty"` // tongues known (nil: Common only, or by role)
	ctxWho      int                // who the player was just talking about (for "he", "she")
	ctxT        float64            // when
	Role        Role
	Title       string
	Age         int
	Pron        string
	Tr          Traits
	Likes       []ItemID
	Dislikes    []ItemID
	Home        *Building
	Work        *Building
	Bed         *Object
	BedSpot     int
	Sched       []Block
	Needs       [NumNeeds]float64
	Emo         Emotions
	Rel         map[int]*Rel
	Mem         []*Memory
	Forgot      []Memory `json:",omitempty"` // memories veiled by magic (threads_fx.go)
	magicT      float64  // until they next think about their power (threads_ai.go)
	magicUsed   float64  // when they last put it to an ordinary use
	magicWhy    string   // their last thought about it, for SIN
	Knows       map[int]bool
	Src         map[int]*Hearsay // where they heard it, and their version
	lastTold    int              // the last event they told the player about
	Told        map[int]map[int]bool
	Act         *Activity
	Stack       []*Activity
	think       float64
	yielded     float64 // gave up a fight with you, until this clock
	Tier        int
	Shift       int
	Patrol      []pt
	PatrolI     int
	Greeted     map[int]float64
	spaceT      float64 // when they asked the player to leave them be
	spacePush   int     // how often the player kept on at them since
	gestT       float64 // when they last made a gesture of their own
	bodyT       float64 // a sneeze, a hiccup or a growl, last
	humT        float64 // when they last hummed a tune
	avoidT      float64 // when they last moved out of smoke or a crush
	quarrelSaid bool    // today's quarrel has been aired
	lastIn      Intent  // what the player last asked them
	heardWords  int     // how long the player's last speech was
	talkDay     int     // the day (+1) of talkN
	talkN       int     // things the player has said to them today
	misT        float64 // when they last misunderstood the player
	lastInT     float64 // and when
	workAsk     int     // idle questions while they're at work
	workAskT    float64 // when the first of them came
	Tipsy       float64 `json:",omitempty"` // ale in them
	LookNoted   int     `json:",omitempty"` // the player's new look they've remarked on
	GestureT    float64 `json:",omitempty"` // when the player's gestures last moved them
	AttireNoted int     `json:",omitempty"` // the day they last remarked on your clothes (+1)
	SawBlood    int     `json:",omitempty"` // the day they last remarked on blood on you (+1)
	Approached  int     `json:",omitempty"` // the day they last came over to you (+1)
	Greeted1    int     `json:",omitempty"` // the day they last came to say hello (+1)

	// dressed for the weather (see dress.go); never saved
	dressed               bool
	plainSheet, foulSheet *Sheet
	ConvCool              float64
	Conv                  *Conv
	Injured               bool
	Quest                 *Quest
	ReportEv              *Event
	Faction               string
	Bio                   string
	LastDecision          string
	History               []string
	Busy                  float64
	Hometown              string
	ApproachCool          float64
	graveDay              int
	failLabel             string  // the plan that keeps failing,
	failSince             float64 // and since when
	relayT                float64
	DuelWith              *Actor
	NPCLife
}

// NPCLife is the persistent life and legal record of a person.
type NPCLife struct {
	GiftedDay    int `json:",omitempty"` // the day they last pressed a gift on you (+1)
	Born         int // calendar day index of birth (negative: before the game)
	Dead         bool
	DeathCause   string
	DeathDay     int
	Jailed       bool
	JailUntil    float64
	Bounty       int
	Spouse       int
	Parents      [2]int
	Children     []int
	Guardian     int        `json:",omitempty"` // who took them in, with no parent left to raise them (family_care.go)
	MindedBy     int        `json:",omitempty"` // who's minding them while their parents are away (expedition_care.go)
	Settler      bool       `json:",omitempty"` // came to live here from beyond the valley (life.go migration), not a visitor
	Missing      *Missing   `json:",omitempty"` // lost, and nobody knows what became of them (missing.go)
	SourDays     int        `json:",omitempty"` // days the marriage has been sour (separation.go)
	PoorDays     int        `json:",omitempty"` // days under five coins (work_change.go)
	Held         *HeldChild `json:",omitempty"` // a child taken and held (taken.go)
	Holding      int        `json:",omitempty"` // the child they're holding
	Former       []int      `json:",omitempty"` // husbands and wives they parted from
	MindedFrom   int        `json:",omitempty"` // and the home they came from, by building ID (+1)
	Courting     int
	Expecting    float64 // game minutes until a baby arrives (0: none)
	Surname      string
	Ambition     string
	Fame         float64
	Frozen       bool // SIN: frozen in place
	Immortal     bool
	Fate         []*Fate
	Extra        bool   // not part of the original roster (born, arrived or created)
	Region       string `json:",omitempty"` // the place out in the realm they live in ("" the valley: liveplace.go)
	Occupation   string `json:",omitempty"` // their work there, as the realm's records have it
	House        int    `json:",omitempty"` // their household there
	Consulted    int    `json:",omitempty"` // the day a mother-to-be there went to the place's physician (+1)
	Magic        MagicProfile
	Sick         *Illness             `json:",omitempty"`
	Companion    bool                 `json:",omitempty"`
	ImmuneUntil  int                  `json:",omitempty"`
	Healed       int                  `json:",omitempty"` // patients seen (a healer grows with practice)
	LookedUp     map[int]bool         `json:",omitempty"` // illnesses they've read up on
	InjuredDays  int                  `json:",omitempty"` // days a wound has gone uncleaned
	MarshRelapse int                  `json:",omitempty"` // day the marsh fever comes back
	CoverFor     int                  `json:",omitempty"` // minding this shop (building ID+1) for a sick keeper
	CoverDay     int                  `json:",omitempty"`
	CoverSince   int                  `json:",omitempty"`
	Expedition   int                  `json:",omitempty"` // away with this expedition (expeditions.go)
	Escorting    bool                 `json:",omitempty"` // away taking the player (a child) on a journey (journeys.go)
	Faith        string               `json:",omitempty"` // (religion.go)
	FaithSet     bool                 `json:",omitempty"`
	Devotion     float64              `json:",omitempty"`
	Doubt        float64              `json:",omitempty"`
	Pilgrim      bool                 `json:",omitempty"` // away on pilgrimage
	Wage         int                  `json:",omitempty"` // paid work the elder found them (justice.go)
	Employer     int                  `json:",omitempty"`
	Worked       int                  `json:",omitempty"` // the last day they put in their hours
	Sentenced    bool                 `json:",omitempty"` // serving a court's sentence
	Away         string               `json:",omitempty"` // moved away: where to
	Goal         *Goal                `json:",omitempty"` // what they're working toward
	GiftDay      int                  `json:",omitempty"`
	BdayGift     int                  `json:",omitempty"` // day the player last gave a birthday present
	Bond         int                  `json:",omitempty"` // shared moments with the player so far
	BondDay      int                  `json:",omitempty"` // day of the last one
	PickedDay    int                  `json:",omitempty"` // day the player last tried their purse
	Master       int                  `json:",omitempty"` // an apprentice's master
	Trade        Role                 `json:",omitempty"` // the trade they're learning
	Craft        float64              `json:",omitempty"` // how far the apprenticeship has got (0..1)
	Lessons      float64              `json:",omitempty"` // hours of lessons, in tenths
	Low          float64              `json:",omitempty"` // a low mood that lasts days (0..1)
	LowWhy       string               `json:",omitempty"` // what brought it on
	Bright       float64              `json:",omitempty"` // a lasting good mood (0..1)
	BrightWhy    string               `json:",omitempty"`
	Uneasy       float64              `json:",omitempty"` // lasting unease after a fright (0..1)
	UneasyWhy    string               `json:",omitempty"`
	SatDay       int                  `json:",omitempty"` // the day the player last sat with them (+1)
	HugDay       int                  `json:",omitempty"` // the day the player last offered a hug (+1)
	HugNo        int                  `json:",omitempty"` // hugs declined running
	CatchDay     int                  `json:",omitempty"` // the day the player last played catch with them (+1)
	ShookDay     int                  `json:",omitempty"` // the day they last shook the player's hand (+1)
	HighDay      int                  `json:",omitempty"` // a high five (+1)
	HandDay      int                  `json:",omitempty"` // held hands (+1)
	KissDay      int                  `json:",omitempty"` // a kiss (+1)
	StretchDay   int                  `json:",omitempty"` // stretched on waking (+1)
	DancedDay    int                  `json:",omitempty"` // danced with the player (+1)
	Relief       float64              `json:",omitempty"` // their need of the privy (0..100)
	Thirst       float64              `json:",omitempty"` // 0 slaked .. 100 parched (npc_body.go)
	Grime        float64              `json:",omitempty"` // 0 clean .. 100 filthy
	Chill        float64              `json:",omitempty"` // 0 warm .. 100 frozen
	Wet          float64              `json:",omitempty"` // how wet their clothes are (0..1), as yours are
	CloakLent    bool                 `json:",omitempty"` // their cloak is lent to you (lending_more.go)
	WearsLent    ItemID               `json:",omitempty"` // wearing something you lent them
	Soiled       bool                 `json:",omitempty"` // after an accident: clothes to wash (npc_body.go)
	MendFor      int                  `json:",omitempty"` // a building they mean to mend (upkeep.go)
	Worn         map[EquipSlot]ItemID `json:",omitempty"` // what they wear, as things (npc_gear.go)
	Weapon       ItemID               `json:",omitempty"` // what they carry to fight with
	MealDay      int                  `json:",omitempty"` // shared a meal with the player (+1)
	ReadDay      int                  `json:",omitempty"` // read with the player (+1)
	KnowsFav     map[ItemID]bool      `json:",omitempty"` // foods they know the player loves
	KnowsHate    map[ItemID]bool      `json:",omitempty"` // foods they know the player can't stand (prefs.go)
	KnowsDislike map[string]bool      `json:",omitempty"` // pastimes they know the player doesn't care for
	KnowsAnimal  string               `json:",omitempty"` // the animal they know the player loves (prefs_more.go)
	Retired      string               `json:",omitempty"` // a travelling fighter's life after: farm, school or inn (fighter_lives.go)
	Teaches      string               `json:",omitempty"` // the style their school teaches
	KnowsSleep   map[string]bool      `json:",omitempty"` // how they know the player likes to sleep
	FavKind      string               `json:",omitempty"` // their favourite place
	FavX, FavY   float64              `json:",omitempty"`
	QuarrelDay   int                  `json:",omitempty"` // a small quarrel at home (+1)
	LastQuarrel  string               `json:",omitempty"`
	Diary        int                  `json:",omitempty"` // their own diary (a journal ID)
	TrainUntil   int                  `json:",omitempty"` // after a defeat: at the training yard until this day
	Wins         int                  `json:",omitempty"` // purses won at tournaments elsewhere
	Hopes        string               `json:",omitempty"` // what they hope their children become (once settled or changed)
	Leaning      string               `json:",omitempty"` // what a child's drawn to (set when they choose)
	Savings      int                  `json:",omitempty"` // put by for a child's start in life
	Dances       map[string]float64   `json:",omitempty"` // dances they know, and how well (0..1)
}

// Block is part of a daily schedule.
type Block struct {
	From, To float64
	Kind     ActKind
}

// ---------------------------------------------------------------------------
// Activities

type ActKind int

const (
	ActIdle ActKind = iota
	ActSleep
	ActMorning
	ActEat
	ActWork
	ActLeisure
	ActSocial
	ActListen
	ActTavern
	ActRelax
	ActPray
	ActRead
	ActStroll
	ActShop
	ActGoHome
	ActShelter
	ActFlee
	ActPatrol
	ActInvestigate
	ActPursue
	ActReport
	ActHeal
	ActPlay
	ActFestival
	ActGrave
	ActDeliver
	ActRespond
	ActDouse
	ActTalkPlayer
	ActApproach
	ActLunch
	ActConfront
	ActTravel
	ActWander
	ActCompanion
	ActLesson
	ActApprentice
	ActCeremony
	ActVisit
	ActBrawl
	NumActs
)

var ActNames = [NumActs]string{
	"idling", "sleeping", "starting the day", "eating", "working", "taking time off", "chatting", "listening",
	"at the tavern", "relaxing", "praying", "reading", "taking a stroll", "shopping", "heading home", "sheltering",
	"fleeing", "on patrol", "investigating", "giving chase", "reporting a crime", "seeking a healer", "playing",
	"at the festival", "visiting a grave", "making a delivery", "fighting", "fighting a fire", "talking with you",
	"looking for you", "having lunch", "confronting someone", "travelling", "wandering", "travelling with you",
	"at lessons", "learning a trade", "at a ceremony", "visiting a friend", "in a brawl",
}

type StepKind int

const (
	SGo StepKind = iota
	SGoObj
	SUse
	SWait
	SSay
	SFx
	SWaitKeeper
	SFace
	SFollow
)

type Step struct {
	Kind  StepKind
	Obj   *Object
	SpotK SpotKind
	Spot  int
	Map   *Map
	X, Y  float64
	Anim  Anim
	Held  Held
	Dur   float64 // game minutes
	Fx    func(w *World, a *Actor) bool
	Tick  func(w *World, a *Actor, dm float64)
	Text  string
	Run   bool
	B     *Building
	Item  ItemID
	Who   *Actor
	Lost  func(w *World, a *Actor) // a follow whose quarry left B: what's done instead
	begun bool
}

type Activity struct {
	Kind          ActKind
	Steps         []*Step
	I             int
	T             float64
	Start         float64
	Until         float64
	Prio          float64
	Interruptible bool
	Loop          func(w *World, a *Actor) []*Step
	Label         string
	Target        *Actor
	Done          bool
	Failed        bool
	Bld           *Building
}

func (act *Activity) Cur() *Step {
	if act.I < len(act.Steps) {
		return act.Steps[act.I]
	}
	return nil
}

// ---------------------------------------------------------------------------
// Relationships & memories

func (n *NPC) R(id int) *Rel {
	r := n.Rel[id]
	if r == nil {
		r = &Rel{}
		n.Rel[id] = r
	}
	return r
}

func (n *NPC) Remember(w *World, k MemKind, who int, sev float64, note string) *Memory {
	// refresh a recent identical memory instead of duplicating
	for _, m := range n.Mem {
		if m.Kind == k && m.Who == who && w.Day()-m.Day <= 1 && k != MemGift {
			m.Str = math.Min(1, m.Str+0.3)
			m.Sev = math.Max(m.Sev, sev)
			return m
		}
	}
	m := &Memory{Kind: k, Who: who, Day: w.Day(), Sev: sev, Note: note, Str: 1}
	n.Mem = append(n.Mem, m)
	n.moodFromMemory(k, who, sev, note)
	if len(n.Mem) > 40 {
		sort.Slice(n.Mem, func(i, j int) bool { return n.Mem[i].Str*n.Mem[i].Sev > n.Mem[j].Str*n.Mem[j].Sev })
		n.Mem = n.Mem[:32]
	}
	return m
}

// RecallAbout returns the strongest memory of someone, optionally by kind.
func (n *NPC) RecallAbout(who int, kinds ...MemKind) *Memory {
	var best *Memory
	for _, m := range n.Mem {
		if m.Who != who {
			continue
		}
		if len(kinds) > 0 {
			ok := false
			for _, k := range kinds {
				if m.Kind == k {
					ok = true
				}
			}
			if !ok {
				continue
			}
		}
		if best == nil || m.Str*m.Sev > best.Str*best.Sev {
			best = m
		}
	}
	return best
}

// decayMemories runs once per game day.
func (n *NPC) decayMemories() {
	k := 0
	for _, m := range n.Mem {
		rate := 0.25 - m.Sev*0.2
		if rate < 0.03 {
			rate = 0.03
		}
		m.Str -= rate
		if m.Str > 0.05 || m.Kind == MemMet {
			if m.Str < 0.05 {
				m.Str = 0.05
			}
			n.Mem[k] = m
			k++
		}
	}
	n.Mem = n.Mem[:k]
}

// Mood returns a short description and a portrait mood index.
func (n *NPC) Mood() (string, int) {
	e := n.Emo
	switch {
	case e.Fear > 0.55:
		return "frightened", 4
	case e.Anger > 0.55:
		return "angry", 2
	case e.Sad > 0.5:
		return "downcast", 3
	case n.Needs[NEnergy] < 20:
		return "exhausted", 3
	case n.Needs[NHunger] < 20:
		return "hungry", 3
	case e.Happy > 0.6:
		return "cheerful", 1
	case e.Stress > 0.5:
		return "stressed", 3
	}
	return "content", 0
}

// ---------------------------------------------------------------------------
// Schedules

func schedFor(r Role, shift int, early bool) []Block {
	switch r {
	case RoleInnkeeper:
		return []Block{{0, 1.2, ActWork}, {1.2, 8, ActSleep}, {8, 9, ActMorning}, {9, 14, ActWork}, {14, 15, ActLunch}, {15, 24, ActWork}}
	case RoleCook:
		return []Block{{0, 7.5, ActSleep}, {7.5, 8.5, ActMorning}, {8.5, 13, ActWork}, {13, 14, ActLunch}, {14, 21.5, ActWork}, {21.5, 23.5, ActLeisure}, {23.5, 24, ActSleep}}
	case RoleBard:
		return []Block{{0, 1, ActLeisure}, {1, 10, ActSleep}, {10, 11, ActMorning}, {11, 14.5, ActLeisure}, {14.5, 17, ActWork}, {17, 19, ActLeisure}, {19, 24, ActWork}}
	case RoleSmith:
		return []Block{{0, 6, ActSleep}, {6, 7, ActMorning}, {7, 12, ActWork}, {12, 13, ActLunch}, {13, 18, ActWork}, {18, 22, ActLeisure}, {22, 24, ActSleep}}
	case RoleBaker:
		return []Block{{0, 4.5, ActSleep}, {4.5, 5, ActMorning}, {5, 11, ActWork}, {11, 12, ActLunch}, {12, 15, ActWork}, {15, 20, ActLeisure}, {20, 24, ActSleep}}
	case RoleMerchant:
		return []Block{{0, 7, ActSleep}, {7, 8, ActMorning}, {8, 12.5, ActWork}, {12.5, 13.5, ActLunch}, {13.5, 18, ActWork}, {18, 22.5, ActLeisure}, {22.5, 24, ActSleep}}
	case RolePriest:
		return []Block{{0, 5, ActSleep}, {5, 6, ActMorning}, {6, 12, ActWork}, {12, 13, ActLunch}, {13, 18, ActWork}, {18, 21, ActLeisure}, {21, 24, ActSleep}}
	case RoleScholar:
		return []Block{{0, 1, ActLeisure}, {1, 8.5, ActSleep}, {8.5, 9.5, ActMorning}, {9.5, 13, ActWork}, {13, 14, ActLunch}, {14, 19, ActWork}, {19, 24, ActLeisure}}
	case RoleWarden:
		if shift == 1 {
			return []Block{{0, 7, ActWork}, {7, 10, ActLeisure}, {10, 17, ActSleep}, {17, 18, ActMorning}, {18, 24, ActWork}}
		}
		return []Block{{0, 6, ActSleep}, {6, 7, ActMorning}, {7, 12, ActWork}, {12, 13, ActLunch}, {13, 19, ActWork}, {19, 22.5, ActLeisure}, {22.5, 24, ActSleep}}
	case RoleFarmer:
		return []Block{{0, 5, ActSleep}, {5, 6, ActMorning}, {6, 11, ActWork}, {11, 12, ActLunch}, {12, 17, ActWork}, {17, 21, ActLeisure}, {21, 24, ActSleep}}
	case RoleFisher:
		return []Block{{0, 5, ActSleep}, {5, 5.5, ActMorning}, {5.5, 12, ActWork}, {12, 13, ActLunch}, {13, 16, ActWork}, {16, 21, ActLeisure}, {21, 24, ActSleep}}
	case RoleHerbalist:
		return []Block{{0, 6.5, ActSleep}, {6.5, 7.5, ActMorning}, {7.5, 12, ActWork}, {12, 13, ActLunch}, {13, 16, ActWork}, {16, 21.5, ActLeisure}, {21.5, 24, ActSleep}}
	case RoleWoodcutter:
		return []Block{{0, 6, ActSleep}, {6, 7, ActMorning}, {7, 12, ActWork}, {12, 13, ActLunch}, {13, 17, ActWork}, {17, 22, ActLeisure}, {22, 24, ActSleep}}
	case RoleElder:
		return []Block{{0, 7, ActSleep}, {7, 8, ActMorning}, {8, 12, ActLeisure}, {12, 13, ActLunch}, {13, 18.5, ActLeisure}, {18.5, 20.5, ActGoHome}, {20.5, 24, ActSleep}}
	case RoleChild:
		return []Block{{0, 7.5, ActSleep}, {7.5, 8.5, ActMorning}, {8.5, 12, ActPlay}, {12, 13, ActLunch}, {13, 18, ActPlay}, {18, 20, ActGoHome}, {20, 24, ActSleep}}
	}
	return []Block{{0, 7, ActSleep}, {7, 8, ActMorning}, {8, 21, ActLeisure}, {21, 24, ActSleep}}
}

// BlockAt returns the schedule block covering an hour.
func (n *NPC) BlockAt(h float64) ActKind {
	for _, b := range n.Sched {
		if h >= b.From && h < b.To {
			return b.Kind
		}
	}
	return ActLeisure
}

// BlockEnd returns the clock time at which the current block ends.
func (n *NPC) BlockEnd(w *World) float64 {
	h := w.Hour()
	dayStart := w.Clock - h*60
	for _, b := range n.Sched {
		if h >= b.From && h < b.To {
			end := dayStart + b.To*60
			// merge with following blocks of the same kind (e.g. sleep across midnight)
			if b.To >= 24 && len(n.Sched) > 0 && n.Sched[0].Kind == b.Kind {
				end = dayStart + 24*60 + n.Sched[0].To*60
			}
			return end
		}
	}
	return w.Clock + 60
}

// NextWake returns the clock time when the sleep block ends.
func (n *NPC) NextWake(w *World) float64 {
	h := w.Hour()
	dayStart := w.Clock - h*60
	for d := 0; d < 2; d++ {
		for _, b := range n.Sched {
			if b.Kind == ActSleep {
				t := dayStart + float64(d)*1440 + b.To*60
				if t > w.Clock && b.To < 24 {
					return t
				}
			}
		}
	}
	return w.Clock + 8*60
}
