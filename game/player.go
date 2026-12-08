package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

type Affinity int

const (
	AffEmber Affinity = iota
	AffFrost
	AffGale
	AffStone
	AffSpark
	AffRadiance
	AffUnthread // the seventh thread: magic that undoes, hides and folds (threads.go)
	NumAff
)

// NumClassicAff: the six threads a person's affinity is drawn from when the
// world is made (Unthread is rarer, and drawn on its own: life.go).
const NumClassicAff = AffUnthread

// The Seven Threads, by the names the realm uses for them.
var AffNames = [NumAff]string{"Flame", "Frost", "Wind", "Stone", "Lightning", "Radiance", "Unthread"}
var AffBlurb = [NumAff]string{
	"Fire: kindling, warmth, the forge; in a fight, bolts that set grass alight.",
	"Cold and ice: food kept, rivers bridged; in a fight, shards that slow.",
	"Air: smoke cleared, sails filled; in a fight, gusts that hurl people back.",
	"Earth and stone: digging, building, walls raised at will.",
	"Lightning: signals in the dark; in a fight, bolts that leap between foes.",
	"Light and life: lamps, healing, the sun's strength against corruption.",
	"The thread that undoes: magic unmade, things hidden, distance folded.",
}
var AffColor = [NumAff]uint32{0xff7a30, 0x8ad8ff, 0xc8f0d0, 0xc8a070, 0xb0a0ff, 0xfff0a0, 0x9a88b8}

var Backgrounds = []string{"Farmhand", "Squire", "Apprentice mage", "Street urchin", "Hunter"}
var BackgroundBlurb = []string{
	"Strong back, steady hands. +Vigor, a pouch of seeds.",
	"Trained at arms. Starts with a sword and better Resolve.",
	"Read too many books. +Arcana, an ashwood staff.",
	"Quick fingers and quicker feet. More coins, a dagger.",
	"Knows the woods. Starts with an axe and wolf-sense.",
}

var RankNames = []string{"Unranked", "Iron Warden", "Bronze Warden", "Silver Warden", "Gold Warden", "Mithril Warden", "Starsteel Warden"}
var RankValor = []float64{0, 60, 150, 400, 1000, 2500, 6000}

type PlayerData struct {
	Caught                                          map[ItemID]int     `json:",omitempty"` // fishing and foraging log
	Spoiled                                         map[ItemID]int     `json:",omitempty"` // went off since you last heard
	HomeFire                                        float64            `json:",omitempty"` // game minutes the stove at home will burn
	LanternDay                                      int                `json:",omitempty"` // the Longnight you lit your lantern (day+1)
	ServiceDay                                      int                `json:",omitempty"` // the Restday you last sat through the service (day+1)
	ServiceMins                                     int                `json:"-"`          // minutes in a pew at this service
	Cabinet                                         map[ItemID]bool    `json:",omitempty"` // specimens given to the Archive's cabinet
	ColdHomeDay                                     int                `json:",omitempty"` // told the house was cold (day+1)
	Wear                                            map[ItemID]float64 `json:",omitempty"` // how worn each tool and weapon is (0 new, 1 worn out)
	PlayedDay                                       int                `json:",omitempty"` // last evening you played the inn's stage
	Sneaking                                        bool               `json:",omitempty"`
	Race                                            Race
	Look                                            Look
	Background                                      int
	Aff                                             Affinity
	Arcana                                          float64
	Vigor                                           float64
	Resolve                                         float64
	Mastery                                         float64
	Weapon                                          ItemID
	Hotbar                                          [10]ItemID
	HotSel                                          int
	Needs                                           Needs
	Equip                                           [NumSlots]ItemID
	warnHunger, warnThirst, warnEnergy, warnHygiene bool
	warnCold                                        bool
	heatLoad                                        float64 // the sun on you this minute (heat.go)
	coolUntil                                       float64 // a dip or a splash keeps the heat off till then
	heatWarned                                      int     // the day (+1) you were last warned of the heat
	DerbyDay                                        int     // the derby you entered (day+1)
	DerbyBest                                       int     // your best fish of that derby, in ounces
	DerbyFish                                       ItemID  // and what it was
	DerbyWins                                       int
	LeapDay                                         int  // the Midsummer you last leapt the fire (day+1)
	LeptFire                                        bool // ever
	Rumours                                         []RumourNote
	Bestiary                                        map[string]*BeastNote `json:",omitempty"` // bestiary.go
	Angling                                         map[string]*FishNote  `json:",omitempty"` // fishing.go: the fish you've landed
	Live                                            []LiveFish            `json:",omitempty"` // fish in your keepnet, still alive
	Bait                                            ItemID                `json:",omitempty"` // what you fish with (bait.go)
	LessonDay                                       int                   `json:",omitempty"` // the day the fisher last taught you
	FishLessons                                     []string              `json:",omitempty"` // the kinds they've told you about
	Cage                                            *Cage                 `json:",omitempty"` // a box trap you carry with an animal in it
	Martial                                         *Practice             `json:",omitempty"` // your fighting styles (martial.go)
	BuildRecent                                     []ItemID              `json:",omitempty"` // build mode: what you put up lately
	BirdLog                                         map[string]*BirdNote  `json:",omitempty"` // birds you've seen (birdwatch.go)
	BuildFav                                        map[ItemID]bool       `json:",omitempty"` // build mode: favourites
	beastSeen                                       map[int32]bool
	Injury                                          Injuries
	Age                                             float64 // years
	Fame                                            map[string]float64
	Lore                                            map[string]bool
	Skills                                          map[string]float64
	Sick                                            *Illness               `json:",omitempty"`
	FluxAt                                          float64                `json:",omitempty"` // bad water you drank tells at this clock
	CanUsed                                         int                    `json:",omitempty"` // waterings gone from the can since it was last filled
	Relief                                          float64                `json:",omitempty"` // how much you need a privy (0..100)
	Bowel                                           float64                `json:",omitempty"` // the other need (0..100)
	Soiled                                          bool                   `json:",omitempty"` // clothes that want washing after an accident
	FromDead                                        map[int]map[ItemID]int `json:",omitempty"` // things taken from the dead, by whose they were
	Wet                                             float64                `json:",omitempty"` // how wet your clothes are (0..1)
	Tastes                                          map[ItemID]int         `json:",omitempty"` // foods you\'ve found you like (1) or dislike (-1)
	Journals                                        []int                  `json:",omitempty"` // the journals in your pack, by ID
	Honours                                         []string               `json:",omitempty"` // titles won
	Parents                                         [2]int                 `json:",omitempty"` // when you're someone's child
	Escort                                          int                    `json:",omitempty"` // the parent with you on a journey (journeys.go)
	Chore                                           string                 `json:",omitempty"` // today's chore, as a child
	ChoreDay, ChoreBy, ChoreN                       int                    `json:",omitempty"`
	ChoreDone                                       bool                   `json:",omitempty"`
	FedMorning, FedEvening, CurfewDay               int                    `json:",omitempty"`
	SchoolDay, TruantDay                            int                    `json:",omitempty"`
	Hobbies                                         map[string]float64     `json:",omitempty"` // what a child spends their time on
	Offer                                           *FamilyOffer           `json:",omitempty"` // a parent's offer to play, waiting on an answer (family_time.go)
	SchoolRunDay, LessonFriendsDay                  int                    `json:",omitempty"` // family_time.go
	Asked                                           []Permission           `json:",omitempty"` // what a child asked their parents, and the answers
	SignSeenBy                                      int                    `json:",omitempty"` // the parent who saw a sign of magic in the child (potential.go)
	LessonPurse                                     int                    `json:",omitempty"` // the parent putting coin aside for magic lessons
	LeftHome                                        int                    `json:",omitempty"` // the day (+1) a born life set up a home of its own
	LastMet                                         map[int]int            `json:",omitempty"` // when you last talked with someone (family_time.go)
	HelpMins                                        float64                `json:",omitempty"` // time helped at a parent's work today
	Savings                                         int                    `json:",omitempty"` // put by by your parents
	Ambition                                        string                 `json:",omitempty"` // what you want from life, once grown
	Stakes                                          []int                  `json:",omitempty"` // trade runs come back, to be paid out
	Booking                                         *Booking               `json:",omitempty"` // a seat held on a passage
	Journey                                         *Journey               `json:",omitempty"` // on the road
	Away                                            string                 `json:",omitempty"` // out of the valley: where
	Visited                                         map[string]int         `json:",omitempty"` // towns you've been to
	Walking                                         string                 `json:",omitempty"` // the town whose streets you're walking (townwalk.go)
	KitFrom                                         map[ItemID]int         `json:",omitempty"` // Wardens' issue taken off the dead (issued_kit.go)
	InterpLang                                      string                 `json:",omitempty"` // an interpreter hired abroad, for the day (languages_more.go)
	InterpDay                                       int                    `json:",omitempty"`
	Tilt                                            float64                `json:",omitempty"` // how well you ride at the lists (tilt.go)
	BornAt                                          float64                `json:",omitempty"` // the minute you were born, on the one calendar (0: a life taken up grown) (lifestage.go)
	Dev                                             *Development           `json:",omitempty"` // coming on: practice, words, faces (lifestage.go)
	MagicKnown                                      bool                   `json:",omitempty"` // whether you know your own gift (birth.go)
	Potential                                       float64                `json:",omitempty"` // the hidden depth of a born life's gift
	Power                                           int                    `json:",omitempty"` // your personal power (threads.go); 0: your thread's first
	Enchant                                         *Enchant               `json:",omitempty"` // an enchantment on what you carry
	ColdKept                                        int                    `json:",omitempty"` // food you carry kept cold until this day
	HomeCold                                        int                    `json:",omitempty"` // your house's stores kept cold until this day
	Awakener                                        bool                   `json:",omitempty"` // you hold the Awakening (threads_npc.go)
	KnownMagic                                      map[int]bool           `json:",omitempty"` // people you know have a power (threads_talk.go)
	Law                                             int                    `json:",omitempty"` // a Legendary Law the keeper gave you (threads_laws.go)
	MagicLog                                        []string               `json:",omitempty"` // your own story with magic (threads.go)
	Search                                          *AwakeningSearch       `json:",omitempty"` // a family's search for the Awakening (threads_search.go)
	DeepGift                                        bool                   `json:",omitempty"` // a gift too deep for lessons (threads_search.go)
	FamilyMove                                      *FamilyMove            `json:",omitempty"` // your family moving house (family_move.go)
	Guardian                                        int                    `json:",omitempty"` // who took you in with no parent left (family_care.go); Parents stay your birth parents
	Held                                            *HeldChild             `json:",omitempty"` // taken and kept from home (taken.go)
	Origin                                          string                 `json:",omitempty"` // why you were raised by others: the truth, not what you know (origins.go)
	OriginAnon                                      bool                   `json:",omitempty"` // left with nobody knowing whose
	KnowsOrigin                                     bool                   `json:",omitempty"` // whether you've been told
	Greeters                                        map[int]string         `json:",omitempty"` // who'll come to say goodbye, or hello
	Order                                           string                 `json:",omitempty"` // the kingdom whose order of magical knights you serve (threads_realm.go)
	OrderOffer                                      string                 `json:",omitempty"` // an order's standing offer
	GuildOffer                                      string                 `json:",omitempty"` // a guild's place, offered for a contest won (guild_tourneys.go)
	GuildOfferDay                                   int                    `json:",omitempty"`
	WalkX, WalkY                                    float64                `json:",omitempty"`
	Seen                                            map[string]bool        `json:",omitempty"` // country you've seen
	hicT, bodyT                                     float64
	hicSeen                                         bool
	warnBowel, warnBowel2                           bool
	burstT                                          float64            // minutes held at bursting point
	Langs                                           map[string]float64 `json:",omitempty"` // other tongues, how well (0..1)
	Truthsense                                      float64            `json:",omitempty"` // the gift, and how practised (0: none)
	Gift                                            int                `json:",omitempty"` // magical gift: 0 strong, 1 modest, 2 faint, 3 none
	Weave                                           int                `json:",omitempty"` // the weave of your own you cast with (inventions.go)
	Tipped                                          map[string]bool    `json:",omitempty"` // first-time tips shown (accessibility.go)
	Gifts                                           map[string]float64 `json:",omitempty"` // rare gifts (gifts.go)
	Hawk                                            *HawkData          `json:",omitempty"` // your hawk (falconry.go)
	GiftLessons                                     map[string]int     `json:",omitempty"`
	WakeLessons                                     int                `json:",omitempty"` // lessons towards waking a sleeping gift
	SpentT                                          float64            `json:",omitempty"` // seconds left of being spent
	TSKnown                                         bool               `json:",omitempty"` // you know who in the valley has it
	TSLessons, TSLessonDay                          int                `json:",omitempty"`
	warnRelief, warnRelief2                         bool
	Spouse                                          int
	Donated                                         int
	Marks                                           []MapMark
	EmoteQuick                                      []int              `json:",omitempty"` // gestures pinned to quick slots 1-4
	Dances                                          map[string]float64 `json:",omitempty"` // dances you know, and how well
	Guild                                           *Membership        `json:",omitempty"`
	Party                                           string             `json:",omitempty"`
	PartyMissed                                     int                `json:",omitempty"`
	Letters                                         []Letter           `json:",omitempty"`
	Post                                            []Mail             `json:",omitempty"` // letters that have come for you
	PostOnce                                        map[string]int     `json:",omitempty"` // what's been sent, and when
	Mourning, MournFor                              int                `json:",omitempty"` // a child's days of missing someone of the family, and whom (childgrief.go)
	Treasured                                       map[ItemID]string  `json:",omitempty"` // things given that mean something: who gave them, and when (keepsakes.go)
	Master, MasterSince                             int                `json:",omitempty"` // your apprenticeship: the master, and from when (apprentice_player.go)
	Trade                                           Role               `json:",omitempty"`
	ApprenticeMins                                  float64            `json:",omitempty"` // minutes at the master's side
	Journeyman                                      string             `json:",omitempty"` // the trade you came of age a journeyman of
	Drink, DrinkPeak                                float64            `json:",omitempty"` // mugs of ale in you, and the most tonight
	Hangover                                        float64            `json:",omitempty"` // game minutes of sore head left
	LookDay                                         int                `json:",omitempty"` // when you last changed your look (+1)
	LookWhat                                        string             `json:",omitempty"` // "hair" or "clothes"
	TaxDue, TaxArrears, TaxSeason                   int                `json:",omitempty"` // the hearth tax
	TaxLate, TaxBarred                              bool               `json:",omitempty"`
	PickedBld                                       int                `json:",omitempty"` // a door you picked tonight (building ID+1)
	PickedUntil                                     float64            `json:",omitempty"`
	ShrineDay                                       int                `json:",omitempty"` // last prayer at the wayside shrine (+1)
	Snap                                            *DaySnap           `json:",omitempty"` // how things stood this morning
	BalladDay                                       int                `json:",omitempty"` // last day you heard your own ballad (+1)
	Treasure                                        *TreasureHunt      `json:",omitempty"` // the treasure map you're following
	Outbox                                          []Outgoing         `json:",omitempty"` // letters you've sent, read tomorrow
	Services                                        []Service          `json:",omitempty"` // arrangements with villagers
	Stall                                           *PlayerStall       `json:",omitempty"` // the common stall on the square
	Bedroll                                         *BedrollSpot       `json:",omitempty"` // where your bedroll's unrolled
	SleptOut                                        int                `json:",omitempty"` // nights under the stars
	Scarecrows                                      []ScarecrowSpot    `json:",omitempty"` // scarecrows you've put up
	Meal                                            *MealBuff          `json:",omitempty"` // your last proper meal
	Blood                                           float64            `json:",omitempty"` // 0..1: how much of a fight you're wearing
	Shifts                                          map[int]int        `json:",omitempty"` // employer ID -> day you last worked for them (+1)
	ShiftsDone                                      int                `json:",omitempty"`
	CrowDay                                         int                `json:",omitempty"` // crows were at your crops this day (+1; negative once you've seen)
	FestEntered                                     int                `json:",omitempty"`
	FestWins                                        int                `json:",omitempty"`
	PowerCD, PowerT, Ward                           float64
	Start                                           int // how this life began (StartNames)
	Deeds                                           map[string]int
	Dead                                            bool
	DeathCause                                      string
	GraveTX, GraveTY                                int
	Bank                                            int
	Loan                                            int
	LoanDue                                         int
	RankExam                                        bool // sparring the Captain for promotion
	Companions                                      []int
	Prosthetic                                      bool
	Courting                                        int
	Children                                        []int
	LastTogether                                    int
	ImmuneUntil                                     int
	MarshRelapse                                    int             `json:",omitempty"`
	Patient                                         int             `json:",omitempty"` // the healer looking after you
	ArrivedDay                                      int             `json:",omitempty"` // when you came to the valley (politics.go)
	Envoy                                           *EnvoyTask      `json:",omitempty"` // a crown's letter you carry (realm_politics.go)
	Expedition                                      int             `json:",omitempty"` // with this expedition (expeditions.go)
	Faith                                           string          `json:",omitempty"` // (religion.go)
	Devotion                                        float64         `json:",omitempty"`
	PilgrimTo                                       map[string]bool `json:",omitempty"`
	SmallSeen                                       map[string]int  `json:",omitempty"` // the small life you've noticed (smallfauna.go)
	RawEaten                                        int             `json:",omitempty"`
	Exposure                                        float64
	ExposureKind                                    int
	RentDays                                        int
	Heard                                           map[int]bool
	Glow                                            float64
	GlowC                                           uint32
	FavAnimal                                       string          `json:",omitempty"` // the animal you've said you love (prefs_more.go)
	SleepWay                                        map[string]bool `json:",omitempty"` // how you've said you like to sleep
	Guest                                           *GuestStay      `json:",omitempty"` // stopping the night at a friend's
	Keepsakes                                       []string        `json:",omitempty"` // carvings friends made you, and who
	Invites                                         []*AbroadInvite `json:",omitempty"` // to fight at other towns' grounds (arena_abroad.go)
	KnownIn                                         map[string]bool `json:",omitempty"` // towns that know your face
	TravelPlan                                      *TravelPlan     `json:",omitempty"` // a departure agreed with someone (travel_plans.go)
	EarlyDone                                       bool            `json:",omitempty"` // a newborn's first years told (earlyyears.go)
	Birth                                           int             `json:",omitempty"` // the kind of household asked for (birthfamily.go)
	Adopted                                         bool            `json:",omitempty"` // taken in as a foundling
	Defaulted                                       bool            `json:",omitempty"` // let a plot bought on credit go back (landcredit.go)
	RiteDay                                         int             `json:",omitempty"` // the last gathering of your faith you kept (faith_valley.go)
	EarlyYears                                      []string        `json:",omitempty"`
	Insight                                         bool
	Suppress                                        bool
	Rank                                            int
	Kills                                           int
	Days                                            int
	Codex                                           map[string]bool
	TrainToday                                      float64
	PrayDay                                         int
	ReadBooks                                       map[int]bool
	ReadTitles                                      map[string]bool
	Deaths                                          int
	SleepTo                                         float64
	Fast                                            int
	FlowerOn                                        bool
	Title                                           string
	TempValor                                       float64
	TempT                                           float64
	Combo                                           int
	Recent                                          map[ActorKind]float64
}

func NewPlayerData() *PlayerData {
	return &PlayerData{Heard: map[int]bool{}, Codex: map[string]bool{}, ReadBooks: map[int]bool{}, Recent: map[ActorKind]float64{}, Needs: fullNeeds()}
}

// Valor is the player's overall combat potential: Arcana + Vigor + Resolve,
// plus equipment and temporary effects. It measures potential, it does not
// decide fights.
func (w *World) PlayerValor(a *Actor) (base, equip, temp float64) {
	p := a.P
	base = p.Arcana + p.Vigor + p.Resolve
	if p.Weapon != INone {
		equip = Items[p.Weapon].Weapon.Dmg * 1.5
	}
	for _, id := range p.Equip {
		if id != INone && Items[id] != nil {
			equip += Items[id].Armour * 1.2
			if id >= IRelicEmber && id <= IRelicLoom {
				equip += 120
			}
		}
	}
	if p.TempT > 0 {
		temp = p.TempValor
	}
	return
}

func (w *World) ValorOf(a *Actor) float64 {
	if a.P != nil {
		b, e, t := w.PlayerValor(a)
		if a.P.Suppress {
			return (b + e + t) * 0.25
		}
		return b + e + t
	}
	if a.Valor > 0 {
		return a.Valor
	}
	if a.NPC != nil {
		switch {
		case a.Name == "Captain Rhea Stonehart":
			return 820
		case a.NPC.Role == RoleWarden:
			return 140 + float64(a.ID%5)*25
		case a.Name == "Mira Venn":
			return 95 // she suppresses most of it
		case a.NPC.Role == RoleSmith || a.NPC.Role == RoleWoodcutter:
			return 48
		case a.NPC.Role == RoleChild:
			return 4
		}
		return 14 + float64(a.ID%7)*2
	}
	return 20
}

// realValor ignores suppression (used for Insight accuracy).
func (w *World) realValor(a *Actor) float64 {
	if a.Name == "Mira Venn" {
		return 640
	}
	return w.ValorOf(a)
}

// Grow trains a stat with diminishing returns against weak opposition.
func (w *World) Grow(a *Actor, stat string, amt float64, targetValor float64) {
	p := a.P
	if p == nil {
		return
	}
	amt *= growthFactor(p.Race, stat)
	v := w.ValorOf(a)
	if targetValor > 0 {
		ratio := targetValor / math.Max(v, 1)
		switch {
		case ratio < 0.15:
			amt *= 0.05
		case ratio < 0.4:
			amt *= 0.35
		case ratio > 1.5:
			amt *= 1.8
		}
	}
	if p.Race == Human {
		amt *= 1.1
	}
	if k := w.guildPerk("mages"); k > 0 && (stat == "arcana" || stat == "mastery") {
		amt *= 1 + 0.25*k
	}
	switch stat {
	case "arcana":
		p.Arcana += amt
	case "vigor":
		if p.Gift == giftNone {
			amt *= 1.25 // hardier without it
		}
		p.Vigor += amt
	case "resolve":
		p.Resolve += amt
	case "mastery":
		amt *= giftGrowth(p.Gift)
		before := masteryLevel(p.Mastery)
		p.Mastery += amt
		if after := masteryLevel(p.Mastery); after > before {
			w.Toast(fmt.Sprintf("%s mastery rose to level %d! %s", AffNames[p.Aff], after, w.masteryUnlockFor(a, after)), AffColor[p.Aff])
			w.magicLog(a, fmt.Sprintf("Mastery of the %s reached level %d.", AffNames[p.Aff], after))
			w.Sound("levelup", a)
			w.Emit(a.Map, PStar, a.X, a.Y-16, 10, 24, AffColor[p.Aff])
		}
	}
	nv := w.ValorOf(a)
	for p.Rank < len(RankValor)-1 && nv >= RankValor[p.Rank+1] && p.Rank >= 1 && p.Rank < 2 {
		break
	}
	_ = nv
}

func masteryLevel(m float64) int {
	switch {
	case m >= 80:
		return 3
	case m >= 25:
		return 2
	}
	return 1
}

func masteryUnlock(a Affinity, lvl int) string {
	if lvl == 2 {
		return keyText("Unlocked: " + spellName(a, true) + " ({Move3}).")
	}
	return spellName(a, false) + " is empowered."
}

// NewPlayer creates the player's actor from character creation choices.
func (w *World) NewPlayer(name string, pd *PlayerData) *Actor {
	if pd.Truthsense == 0 && truthsenseInnate(w.Seed, name) {
		pd.Truthsense = 0.15 // born with it: one in fifty
	}
	if k := birthGift(w.Seed, name); k != "" && pd.Gifts[k] == 0 {
		if pd.Gifts == nil {
			pd.Gifts = map[string]float64{}
		}
		pd.Gifts[k] = 0.2 // born with a rare gift: one in forty
	}
	a := &Actor{ID: w.NewID(), Name: name, Kind: KPlayer, Map: w.Over, Speed: 72, Inv: NewInv(), Size: 5, P: pd}
	l := pd.Look
	l.Race = pd.Race
	a.Sheet = NewSheet(l)
	if pd.Age == 0 {
		pd.Age = 18 // every hero starts as a young adult
	}
	pd.ArrivedDay = w.dayIndex()
	pd.Arcana, pd.Vigor, pd.Resolve = 14, 16, 12
	a.MaxHP, a.MaxSt, a.MaxMP = 100, 100, 60
	switch pd.Race {
	case Sylph:
		a.Speed *= 1.12
		pd.Arcana += 4
		a.MaxMP += 15
	case Stoneborn:
		a.Speed *= 0.92
		a.MaxHP += 60
		pd.Vigor += 8
		a.Size = 7
		a.Big = true
	case Duskborn:
		pd.Arcana += 3
		pd.Resolve += 3
	case Lumen:
		pd.Resolve += 5
		a.MaxMP += 10
	case Human:
		pd.Vigor += 2
		pd.Arcana += 2
		pd.Resolve += 2
	default:
		racialStats(a, pd)
	}
	a.Coins = 40
	switch pd.Background {
	case 0:
		pd.Vigor += 5
		a.Inv.Add(ISeeds, 6)
		pd.Weapon = IAxe
	case 1:
		pd.Resolve += 5
		pd.Weapon = ISword
	case 2:
		pd.Arcana += 6
		pd.Weapon = IStaff
		a.MaxMP += 15
	case 3:
		a.Coins = 90
		pd.Weapon = IDagger
	case 4:
		pd.Weapon = IAxe
		a.Inv.Add(IPelt, 1)
	}
	if pd.Weapon != INone {
		a.Inv.Add(pd.Weapon, 1)
	}
	a.Inv.Add(IBread, 2)
	a.Inv.Add(IApple, 2)
	a.Inv.Add(ILetter, 1)
	a.Inv.Add(IPotion, 1)
	pd.Hotbar = [10]ItemID{IBread, IPotion, IApple}
	pd.RentDays = 3
	if pd.Gift == giftNone {
		a.MaxSt += 15 // more wind, without the gift
		a.MaxMP = 10
		pd.Vigor += 3
	}
	a.HP, a.St, a.MP = a.MaxHP, a.MaxSt, a.MaxMP
	w.RefreshLook(a)
	// wake up in the guest room upstairs at the Gilded Kettle
	up := w.Maps["kettle_up"]
	for _, o := range up.Objects {
		if o.Kind == OBed && o.TX == 11 {
			o.Owner = a
			x, y := o.SpotPos(0)
			a.Map = up
			a.X, a.Y = x, y+40
		}
	}
	a.Dir = DirDown
	w.Player = a
	w.Actors = append(w.Actors, a)
	w.revealAround(a)
	return a
}

// ---------------------------------------------------------------------------

func (w *World) canEnterPlayer(a *Actor, m *Map, tx, ty int) bool {
	if a.P != nil && a.P.Race == Sylph && m.At(tx, ty).IsWater() && m.Block[ty*m.W+tx] == 0 {
		return true
	}
	return false
}

// Interactable is what the player would interact with right now.
type Interactable struct {
	Label string
	Obj   *Object
	Act   *Actor
	Door  *Building // a locked door
	Ice   bool      // a sheet of ice to cut a fishing hole in
	Bank  bool      // open water to cast into from the bank
	Tree  bool      // you're up a tree: climb down
	Mire  bool      // you're stuck in the mud
	Drink bool      // the water's edge: drink, fill flasks, fill the can
	Aside bool      // out in the wilds: step behind the trees
	X, Y  float64
}

func (w *World) FindInteract(a *Actor) *Interactable {
	if a.InTree != 0 {
		return &Interactable{Label: "Climb down", Tree: true, X: a.X, Y: a.Y}
	}
	if a.Sink >= 0.3 {
		lbl := "Call for help"
		if a.Inv.Count(IRope) > 0 && w.ropeAnchor(a) != nil {
			lbl = "Haul yourself out on your rope"
		}
		return &Interactable{Label: lbl, Mire: true, X: a.X, Y: a.Y}
	}
	if a.Pushing != nil {
		return &Interactable{Label: "Let go of the cart", Act: a.Pushing, X: a.Pushing.X, Y: a.Pushing.Y}
	}
	if a.InBoat != nil {
		if _, _, ok := w.landAhead(a); ok {
			return &Interactable{Label: "Go ashore", Act: a.InBoat, X: a.X, Y: a.Y}
		}
		return &Interactable{Label: "Fish from the boat", Act: a.InBoat, X: a.X, Y: a.Y}
	}
	fx, fy := dirVec(a.Dir)
	px, py := a.X+fx*16, a.Y+fy*12-4
	var best *Interactable
	bd := 40.0
	for _, b := range w.townFolk {
		// someone in a town's street (townfolk.go)
		if b.Map == a.Map {
			if d := dist(px, py, b.X, b.Y-6); d < bd {
				bd = d
				best = &Interactable{Label: "Ask " + b.Name + " about the town", Act: b, X: b.X, Y: b.Y}
			}
		}
	}
	for _, b := range w.Actors {
		if b.Cart != nil && b.Map == a.Map && !b.Removed {
			if d := dist(px, py, b.X, b.Y-6); d < bd {
				bd = d
				best = &Interactable{Label: "Use the handcart", Act: b, X: b.X, Y: b.Y}
			}
			continue
		}
		if b.Boat != nil && b.Map == a.Map && !b.Removed {
			if d := boatDist(b, px, py) + 10; d < bd {
				bd = d
				best = &Interactable{Label: "Board the rowboat", Act: b, X: b.X, Y: b.Y}
			}
			continue
		}
		if b.Pet != nil && b.Map == a.Map && !b.Removed {
			if d := dist(px, py, b.X, b.Y-4); d < bd {
				bd = d
				best = &Interactable{Label: w.petInteractLabel(b), Act: b, X: b.X, Y: b.Y}
			}
			continue
		}
		if b.Horse != nil && b.Map == a.Map && !b.Removed && a.Riding != b {
			if d := dist(px, py, b.X, b.Y-6); d < bd {
				bd = d
				lbl := "Pet the horse"
				if b.Horse.Owner == a.ID {
					lbl = "Ride " + b.Name
				}
				best = &Interactable{Label: lbl, Act: b, X: b.X, Y: b.Y}
			}
			continue
		}
		if b == a || b.Map != a.Map || b.Removed || b.NPC == nil {
			continue
		}
		d := dist(px, py, b.X, b.Y-6)
		if w.pickpocketTarget(a, b) && dist(a.X, a.Y, b.X, b.Y) < bd {
			bd = dist(a.X, a.Y, b.X, b.Y)
			best = &Interactable{Label: fmt.Sprintf("Pickpocket %s (%d%%)", firstName(b.Name), int(w.pickChance(a, b)*100)), Act: b, X: b.X, Y: b.Y}
			continue
		}
		if d < bd {
			bd = d
			lbl := "Talk to " + firstName(b.Name)
			if b.Sleeping {
				lbl = firstName(b.Name) + " is asleep"
			}
			if b.KO {
				lbl = firstName(b.Name) + " is unconscious"
			}
			best = &Interactable{Label: lbl, Act: b, X: b.X, Y: b.Y}
		}
	}
	for _, o := range a.Map.Objects {
		if o.Hidden {
			continue
		}
		lbl := w.objectAction(a, o)
		if lbl == "" {
			continue
		}
		ox, oy := o.X, o.Y-10
		if o.Kind == OBed {
			oy = o.Y - 30
		}
		d := dist(px, py, ox, oy)
		if o.TW > 1 {
			d -= float64(o.TW-1) * 12
		}
		if o.Kind == OTree && (lbl == "Look up into the tree" || lbl == "Climb the tree") {
			d += 16 // a nest overhead gives way to whatever's at your feet
		}
		if d < bd {
			bd = d
			best = &Interactable{Label: lbl, Obj: o, X: o.X, Y: o.Y}
		}
	}
	if b := w.lockedDoorAhead(a); b != nil && (best == nil || bd > 12) {
		lbl := "The door is locked"
		if n := a.Inv.Count(ILockpick); n > 0 {
			lbl = fmt.Sprintf("Pick the lock (%d)", n)
		}
		best = &Interactable{Label: lbl, Door: b, X: a.X, Y: a.Y}
	}
	if best == nil && iceTool(a) {
		if tx, ty, ok := w.iceAhead(a); ok {
			x, y := tileCenter(tx, ty)
			best = &Interactable{Label: "Cut a fishing hole", Ice: true, X: x, Y: y}
		}
	}
	if best == nil && a.P != nil {
		if tx, ty, ok := w.waterAhead(a); ok && (a.P.Needs.Thirst < 70 || a.Inv.Count(IEmptyFlask) > 0 || a.P.CanUsed > 0) {
			x, y := tileCenter(tx, ty)
			best = &Interactable{Label: w.waterLabel(a), Drink: true, X: x, Y: y}
		}
	}
	if best == nil && a.P != nil && (a.P.Relief >= reliefSoon || a.P.Bowel >= bowelSoon) && a.Map == w.Over && w.Survival > 0 {
		if tx, ty := a.TileXY(); treesNear(w, a.Map, tx, ty, 2) > 0 {
			best = &Interactable{Label: "Step behind the trees", Aside: true, X: a.X, Y: a.Y}
		}
	}
	if best == nil && a.Map == w.Over && !a.Map.At(a.TileXY()).IsWater() {
		if tx, ty, ok := w.fishTileAhead(a); ok && w.iceHoleAhead(a) == nil {
			x, y := tileCenter(tx, ty)
			best = &Interactable{Label: "Fish here", Bank: true, X: x, Y: y}
		}
	}
	return best
}

func (w *World) objectAction(a *Actor, o *Object) string {
	if o.Town != "" {
		return w.townAction(a, o)
	}
	if w.seatedOn(a, o) {
		return "Wait a while"
	}
	if l, ok := w.campAction(a, o); ok {
		return l
	}
	if o.Kind == OProp && o.Name == "Village woodshed" {
		return "Take firewood from the woodshed"
	}
	switch o.Kind {
	case OChair, OStool, OBench, OPew:
		if o.FreeSpot(SpSit, a) >= 0 {
			return "Sit"
		}
	case OBed:
		if o.Owner == a || w.mayUseBed(a, o) {
			return "Sleep"
		}
		if o.Name == "Healing cot" {
			return "Rest on the cot"
		}
		return ""
	case OPantry, OCrate, OChest:
		return "Search " + o.Label()
	case OWell:
		return "Drink and wash at the well"
	case ONotice:
		return "Read the notice board"
	case OWardrobe:
		if w.ownsWardrobe(a, o) {
			return "Change your clothes"
		}
	case OShrine:
		return "Pray at the shrine"
	case OTreasure:
		if t := a.P.Treasure; t != nil && t.TX == o.TX && t.TY == o.TY {
			return "Dig here"
		}
	case OCrock, OBrewBarrel:
		return w.vesselAction(a, o)
	case OLostRing:
		return "Pick up the glinting thing"
	case OTrophy:
		return "Admire the trophy"
	case OCarcass:
		return "Pick over the carcass"
	case OAnimalHome:
		return "Look at the " + lower(o.Name)
	case OShelter:
		return "Look at the " + lower(o.Name)
	case OWoodpile:
		return "Pick grubs from the bark"
	case OFishTub:
		return "Look in the fish tub"
	case OLiveTrap:
		if o.Owner == a {
			if o.Stage != 0 {
				return "Take up the box trap (it's shut)"
			}
			return "Take up the box trap"
		}
	case OGate:
		if o.Stage == 0 {
			return "Open the gate"
		}
		return "Shut the gate"
	case OParkSign:
		if o.Owner == a {
			return "See to your park"
		}
	case OFeedBin:
		return "Open the feed bin"
	case OSite:
		return "The building site"
	case OTrainingPost, ODummy:
		if s := w.activeStyle(a); s != nil {
			return "Practise your " + s.Name + " forms"
		}
		return "Hit the training post"
	case OTrough:
		return "Tend the trough"
	case OHutch:
		return "Look over the pen"
	case OFence:
		if o.Placed && o.Owner == a {
			if o.MaxHP > 0 && o.HP < o.MaxHP*0.6 {
				return "Mend the " + lower(o.Name)
			}
			return "Look over the fence"
		}
	case OPond:
		if p := w.pondOf(o); p != nil {
			if p.Built == 0 {
				return fmt.Sprintf("Dig the pond (%d/%d)", p.Spits, pondDigSpits)
			}
			return "Tend your stew pond"
		}
	case OBedroll:
		if o.Var == guestBedVar {
			return "Your bed for the night"
		}
		if o.Owner == a {
			return "Your bedroll"
		}
	case OScarecrow:
		if o.Owner == a {
			return "Take down the scarecrow"
		}
	case OCatTree:
		return "Coax the cat down"
	case OSnare:
		if o.Owner == a {
			if o.Stage > 0 {
				return "Take the rabbit from the snare"
			}
			return "Check the snare"
		}
	case OFishTrap:
		if o.Owner == a {
			if o.Stage > 0 {
				return "Empty the fish trap"
			}
			return "Lift the fish trap"
		}
	case OWashstand:
		if o.Owner == a {
			return "Wash at the basin"
		}
	case OBathtub:
		if o.Owner == a {
			return "Take a hot bath"
		}
	case OHive:
		if o.Owner == a {
			if o.Stage >= 3 {
				return "Take the honey"
			}
			return "Look in on the bees"
		}
	case OMailbox:
		if n := len(w.postWaiting()); n > 0 {
			return fmt.Sprintf("Check the post (%d)", n)
		}
		return "Check the post"
	case ORuin:
		return "Examine the ruins"
	case OAnvil, OFurnace, OOven, OStove, OWorkbench, OLoom:
		if st, ok := stationOf(o.Kind); ok {
			return "Work at the " + StationNames[st]
		}
	case OAltar:
		if w.altarRelicReady() {
			return "Search beneath the altar"
		}
		return "Pray"
	case OBookshelf:
		return "Browse books"
	case OSign:
		return "Read sign"
	case OGrave:
		if o.Name != "" {
			if a.Inv.Count(IFlowers) > 0 {
				return "Leave flowers on the grave"
			}
			return "Read: " + o.Name
		}
		return w.relicObjectAction(a, o)
	case OGlint, ORubble:
		return w.relicObjectAction(a, o)
	case ODig:
		if o.Stage > 0 {
			return ""
		}
		if wb := baseItem(a.P.Weapon); wb == IPickaxe || wb == IAxe || wb == IStonePick || hasDigger(a) {
			return "Dig here"
		}
		return "Examine the disturbed earth"
	case OCrop:
		if o.Owner == a {
			return w.cropAction(a, o)
		}
		if o.Stage >= 3 {
			return "Harvest"
		}
	case OFishSpot:
		if _, _, hole, frozen := w.fishSpotIce(o); frozen {
			if hole != nil {
				return "Fish through the ice"
			}
			return "The river's frozen"
		}
		return "Fish"
	case OTree:
		if isAppleTree(o) && w.applesOn() && !w.picked(o) && treeGrown(o, 0.8) {
			return "Pick apples"
		}
		if _, ok := climbable(o); ok && a.Riding == nil {
			return "Climb the tree"
		}
		if w.Eco != nil && len(w.Eco.NestsIn(o.ID)) > 0 {
			return "Look up into the tree"
		}
	case ONestBox:
		return "Look in the nest box"
	case OBirdCage, OAviary:
		return w.cageAction(a, o) // (birdcage.go)
	case OWaterButt:
		return w.buttAction(a, o) // (water_vessels.go)
	case OBirdTable:
		return "Put seed on the bird table"
	case OHangingFeeder:
		return "Fill the seed feeder"
	case OBirdBath:
		return "Fill the bird bath"
	case OIceHole:
		return "Fish through the ice"
	case OWorm:
		return "Pick up the worm"
	case OForage:
		return "Gather " + lower(o.Name)
	case OStage:
		return w.stageAction(a, o)
	case OBellRope:
		return "Ring the bell"
	case OCampfire:
		if o.Name == "Longnight bonfire" && w.longnightEvening() && a.P != nil && a.P.LanternDay != w.today1() {
			return "Light a sky lantern"
		}
		if o.Name == "Midsummer fire" && w.midsummerEvening() {
			return "Leap the fire"
		}
		return "By the fire"
	case OPrivy:
		return "Use the privy"
	case OLoft:
		return "The pigeon post"
	case ODesk:
		if o.Placed && o.Owner == a {
			return "Write a letter"
		}
	case OKeg:
		return "Pour a drink"
	case OGarden:
		return "Pick herbs"
	case OBush:
		if o.Var == 0 {
			return ""
		}
	case OCave, OStairs:
		return ""
	case OBars:
		return ""
	case OStall:
		if o.Name == commonStall || w.ownStall(o) {
			return w.commonStallLabel()
		}
		return w.stallAction(a, o)
	}
	return ""
}

// UseObject performs the player's interaction with an object.
func (w *World) UseObject(a *Actor, o *Object) (msg string) {
	p := a.P
	if o.Town != "" {
		return w.UseTown(a, o) // a place in a town abroad (townwalk.go)
	}
	if o.Kind == OGlint || o.Kind == ORubble || (o.Kind == OGrave && o.Name == "") {
		if m, ok := w.useRelicObject(a, o); ok {
			return m
		}
	}
	if o.Kind == ODig {
		return w.dig(a, o)
	}
	if o.Kind == OProp && o.Name == "Village woodshed" {
		return w.TakeFirewood(a)
	}
	if w.seatedOn(a, o) {
		return "wait"
	}
	if o.Kind == OStall && (o.Name == commonStall || w.ownStall(o)) {
		return "stall"
	}
	if o.Kind == OStall {
		if m, ok := w.buyAtStall(a, o); ok {
			return m
		}
	}
	if o.Kind == OAltar && w.altarRelicReady() {
		return w.altarRelic(a)
	}
	if !w.seatedOn(a, o) {
		if msg, ok := w.campUse(a, o); ok {
			return msg
		}
	}
	switch o.Kind {
	case OChair, OStool, OBench, OPew:
		if i := o.FreeSpot(SpSit, a); i >= 0 {
			w.SitOn(a, o, i)
		}
	case OBed:
		if o.Owner == a || o.Name == "Healing cot" || w.mayUseBed(a, o) {
			return "sleep"
		}
	case OPantry, OCrate, OChest, OFeedBin:
		return "container"
	case OWell:
		a.St = a.MaxSt
		p.Needs.Thirst = 100
		if a == w.Player {
			w.choreDone("water")
		}
		if msg := w.FillFlasks(a, true); msg != "" {
			w.Toast(msg, 0xa0d0ff)
		}
		if p.CanUsed > 0 && w.wellsLow(o) {
			w.Toast("The well's low: by the elder's word it's for drinking. Fill the can at the river.", 0xffc080)
		} else if p.CanUsed > 0 {
			p.CanUsed = 0
			w.Toast("You fill the watering can.", 0xa0d0ff)
		}
		p.Needs.Hygiene = math.Min(100, p.Needs.Hygiene+45)
		if p.cleanClothes() {
			w.Toast("You scrub your clothes through at the trough. Clean again.", 0xa0d0ff)
		}
		p.washBlood(0.6)
		w.Emit(a.Map, PSplash, o.X, o.Y-30, 10, 6, 0xa0d0ff)
		if w.hot() {
			w.coolOff(a)
			return "You drink deep and duck your head under the bucket. Cool at last."
		}
		return "You drink deep and splash your face. Thirst quenched, stamina restored."
	case ONotice:
		return "notices"
	case OMailbox:
		return "post"
	case OShrine:
		return w.PrayAtShrine(a)
	case OTreasure:
		return w.DigTreasure(a, o)
	case OCrock, OBrewBarrel:
		return w.UseVessel(a, o)
	case OLostRing:
		return w.PickUpRing(a, o)
	case OCarcass:
		return w.PickCarcass(a, o)
	case OAnimalHome:
		return w.homeLook(o)
	case OShelter:
		return w.dwellLook(o)
	case OBedroll:
		if o.Var == guestBedVar && a.P.Guest != nil {
			return "sleep"
		}
		if o.Owner == a && ItemID(o.Var) == ILeafBed && (o.Stage > 0 || (a.P.Bedroll != nil && a.P.Bedroll.Used)) {
			w.RemoveObject(o)
			a.P.Bedroll = nil
			return "The leaves are crushed flat. You scatter them; heap up fresh ones for another night."
		}
		if o.Owner == a {
			return "sleep"
		}
	case OScarecrow:
		if o.Owner == a {
			return w.TakeDownScarecrow(a, o)
		}
	case OTrophy:
		return o.Name + "."
	case OCatTree:
		return w.RescueCat(a, o)
	case OSnare, OHive:
		if o.Owner == a {
			return w.UseTrap(a, o)
		}
	case OFishTrap:
		if o.Owner == a {
			return w.CheckFishTrap(a, o)
		}
	case OWashstand:
		if o.Owner == a {
			return w.WashUp(a)
		}
	case OBathtub:
		if o.Owner == a {
			return "homebath"
		}
	case OWardrobe:
		if w.ownsWardrobe(a, o) {
			return "wardrobe"
		}
	case ORuin:
		p.Codex["place:Ruined watchtower"] = true
		return w.ruinLore(a)
	case OAnvil, OFurnace, OOven, OStove, OWorkbench, OLoom:
		for _, s := range o.Spots {
			if s.Res != nil && s.Res != a && s.Res.NPC != nil && s.Res.Map == a.Map && dist(s.Res.X, s.Res.Y, o.X+s.DX, o.Y+s.DY) < 24 {
				return s.Res.Name + " is working there right now."
			}
		}
		return "craft"
	case OAltar:
		a.PlayAnim(AnPray, HNone, 2)
		if p.PrayDay != w.Day() {
			p.PrayDay = w.Day()
			w.Grow(a, "resolve", 0.8, 0)
			w.Emit(a.Map, PMagic, a.X, a.Y-20, 10, 14, 0xfff0a0)
			return "A quiet warmth settles in your chest. (+Resolve)"
		}
		return "You pray quietly."
	case OBookshelf:
		b := w.BuildingAt(o.Map, o.X, o.Y-8)
		if b != nil && b.Kind != BLibrary && b.Kind != BTavern {
			if !b.IsOpen(w.Hour()) {
				w.CrimeEvent(a, CrimeTrespass, o, nil)
			}
		}
		return "library"
	case OSign:
		return o.Label()
	case OGrave:
		if a.Inv.Count(IFlowers) > 0 && o.Name != "" {
			a.Inv.Take(IFlowers, 1)
			p.FlowerOn = true
			w.questEvent("grave", o.Name)
			if nan := w.ByName["Nanette Fairweather"]; nan != nil {
				nan.NPC.Remember(w, MemGift, a.ID, 0.8, "left flowers on Harl's grave")
				nan.NPC.R(a.ID).Aff += 15
				ev := w.NewEvent(EvGift, a, nan, "chapel hill", 0.5, false)
				nan.NPC.Knows[ev.ID] = true
			}
			return "You lay the wildflowers on the grave."
		}
		return "Here lies Harl Fairweather. Fisherman, husband, friend."
	case OCrop:
		if o.Owner == a && o.Stage >= 3 {
			// your own crop: lift it, and the square is free to sow again
			tired := w.soilAt(o) < 0.45
			msg := w.harvestCrop(a, o.Var, tired)
			if tired {
				msg += " A thin crop: the ground's tired."
			}
			w.workSoil(o)
			if s := w.soilWords(o); s != "" && !tired {
				msg += " " + s
			}
			w.RemoveObject(o)
			w.Sound("pickup", a)
			return msg
		}
		if o.Owner == a && o.Weeds >= 0.4 {
			return w.Weed(a, o) // (weeds.go)
		}
		if o.Owner == a {
			return w.WaterCrop(a, o)
		}
		if o.Stage >= 3 {
			o.Stage, o.Growth = 0, 0
			o.Art = cropArt(o.Var, 0)
			id := ICarrot
			if o.Var == 0 {
				id = IWheat
			} else if w.Rng.Chance(0.5) {
				id = ICabbage
			}
			a.Inv.Add(id, 2)
			w.CrimeEvent(a, CrimeTheft, o, w.ByName["Gil Barrow"])
			w.markStolen(id, 2)
			return "You harvest " + Items[id].Name + " (2). These are Gil's crops..."
		}
	case OFishSpot:
		if _, _, hole, frozen := w.fishSpotIce(o); frozen && hole == nil {
			return "The water's frozen over here. Out on the ice, an axe or a pick will cut you a fishing hole."
		}
		return "fish"
	case OIceHole:
		return "icefish"
	case OWorm:
		return w.PickWorm(a, o)
	case OWoodpile:
		return w.PickGrubs(a, o)
	case OFishTub:
		return "tub"
	case OLiveTrap:
		if o.Owner == a {
			return w.TakeUpTrap(a, o)
		}
	case OGate:
		return w.ToggleGate(a, o)
	case OTrainingPost:
		return "practise"
	case ODummy:
		if w.activeStyle(a) != nil {
			return "practise"
		}
	case OSite:
		return "site"
	case OParkSign:
		if o.Owner == a && w.Park != nil {
			return "park"
		}
	case OTrough:
		return "trough"
	case OHutch:
		return strings.Join(w.penReport(o.Map, o.TX, o.TY), " ")
	case OFence:
		if o.Placed && o.Owner == a {
			if o.MaxHP > 0 && o.HP < o.MaxHP*0.6 {
				return w.MendFence(a, o)
			}
			return strings.Join(w.penReport(o.Map, o.TX+(o.TX-int(a.X)/TS), o.TY+(o.TY-int(a.Y)/TS)), " ")
		}
	case OPond:
		if p := w.pondOf(o); p != nil {
			if p.Built == 0 {
				return w.DigPond(a, p)
			}
			return "pond"
		}
	case OTree:
		if isAppleTree(o) && w.applesOn() && !w.picked(o) && treeGrown(o, 0.8) {
			return w.PickApples(a, o)
		}
		if _, ok := climbable(o); ok && a.Riding == nil {
			return w.ClimbTree(a, o)
		}
		if l := w.nestLook(o.ID, o.TX, o.TY); len(l) > 0 {
			return strings.Join(l, " ")
		}
		return w.PickApples(a, o)
	case ONestBox:
		return w.lookInBox(o)
	case OBirdCage, OAviary:
		return w.useCage(a, o)
	case OWaterButt:
		return w.useButt(a, o)
	case OBirdTable, OHangingFeeder:
		return w.FillFeeder(a, o)
	case OBirdBath:
		return w.FillBirdBath(a, o)
	case OForage:
		return w.PickForage(a, o)
	case OStage:
		switch w.stageAction(a, o) {
		case "Play the lute", "Play the flute", "Play for the judge":
			return "perform"
		}
		return "You've played tonight. Give the regulars a rest; come back tomorrow."
	case OBellRope:
		w.Sound("bell", nil)
		w.Broadcast(&Stimulus{Kind: StBell, Global: true})
		for _, x := range w.Actors {
			if x.NPC != nil && x.Map == a.Map && dist(x.X, x.Y, a.X, a.Y) < 8*TS && x.NPC.Role == RolePriest {
				x.Say("That bell is for the noon hour, not for fun!", 3)
				x.NPC.R(a.ID).Aff -= 3
			}
		}
		return "BONG! The whole village hears it."
	case OCampfire:
		if o.Name == "Midsummer fire" {
			if msg := w.LeapFire(a, o); msg != "" {
				return msg
			}
		}
		if msg := w.LightLantern(a); msg != "" {
			return msg
		}
		return "campfire"
	case OPrivy:
		return w.UsePrivy(a, o)
	case OLoft:
		return "pigeon"
	case ODesk:
		if o.Placed && o.Owner == a {
			return "write"
		}
	case OKeg:
		b := w.BuildingAt(o.Map, o.X, o.Y-8)
		if b != nil && w.brewsOwnAle(b) {
			if b.Stock[IAle] <= 0 {
				return "Nothing's running from the tap. " + kegLine(o)
			}
			b.Stock[IAle]--
		}
		a.Inv.Add(IAle, 1)
		if b != nil && b.Owner != nil {
			w.CrimeEvent(a, CrimeTheft, o, b.Owner)
			w.markStolen(IAle, 1)
		}
		return "You pour yourself a mug of ale... without paying."
	case OGarden:
		a.Inv.Add(IHerb, 1)
		w.CrimeEvent(a, CrimeTheft, o, w.ByName["Elsie Ironvale"])
		w.markStolen(IHerb, 1)
		return "You pick a sprig of silverleaf from Elsie's garden."
	}
	return ""
}

func (w *World) markStolen(id ItemID, n int) {
	if w.Crime.Stolen == nil {
		w.Crime.Stolen = map[ItemID]int{}
	}
	w.Crime.Stolen[id] += n
}

// TakeFrom moves an item from a container to the player; theft if not theirs.
func (w *World) TakeFrom(a *Actor, o *Object, id ItemID) {
	if o.Items[id] <= 0 {
		return
	}
	if o.Kind == ORemains {
		w.tookFromDead(a, o, id)
		if id == IJournal {
			w.tookDiary(a, o)
		}
	}
	if id == IJournal && o.Name == lostSatchel {
		w.foundJournal(a, o) // (journals_lost.go)
	}
	if id == IGoldCoin {
		a.Coins += o.Items[id] // the whole purse
		delete(o.Items, id)
		if !w.ownsContainer(a, o) {
			w.CrimeEvent(a, CrimeTheft, o, nil)
		}
		w.Sound("coin", a)
		return
	}
	o.Items[id]--
	a.Inv.Add(id, 1)
	if !w.ownsContainer(a, o) {
		w.markStolen(id, 1)
		w.CrimeEvent(a, CrimeTheft, o, nil)
	}
	w.Sound("pickup", a)
}

func (w *World) PutInto(a *Actor, o *Object, id ItemID) {
	if !a.Inv.Take(id, 1) {
		return
	}
	if o.Items == nil {
		o.Items = map[ItemID]int{}
	}
	o.Items[id]++
	w.Sound("pickup", a)
}

func (w *World) ownsContainer(a *Actor, o *Object) bool {
	if o.Owner == a {
		return true
	}
	if o.Kind == ORemains {
		return w.kinOf(w.deadOf(o), a)
	}
	if o.Map.Indoor && o.Kind == OChest && o.TX == 9 {
		return false
	}
	if o.Name == lostSatchel {
		return true // found in the ruins: whoever finds it
	}
	// the chest in the player's rented room
	if o.Map.ID == "kettle_up" && o.Kind == OChest && o.TX >= 9 {
		return true
	}
	if o.Map.ID == "kettle_up" && o.Kind == OWardrobe {
		return true
	}
	return false
}

// updatePlayerStats regenerates resources and applies racial traits.
func (w *World) updatePlayerStats(a *Actor, dt float64) {
	p := a.P
	if a.Swimming {
		drain := 9.0
		if p.Equip[SlotBody] == IPlateArmour || p.Equip[SlotBody] == IChainShirt {
			drain = 16 // metal drags you down
		}
		if p.Race == Wyrmblood || p.Race == Wildkin {
			drain *= 0.7
		}
		if f := a.fx("breath"); f != nil {
			drain *= 1 - math.Min(1, f.Mag) // breath held long
		}
		if a.hasFx("waterform") || a.hasFx("gills") { // water breathed
			drain = 0
		}
		a.St = math.Max(0, a.St-dt*drain)
		if a.St <= 0 && w.Survival > 0 && !w.Admin.On(CheatGod) {
			a.HP -= dt * 7
			if !a.drownWarned {
				a.drownWarned = true
				w.Toast("You're out of breath and going under! Get to the bank!", 0xff8080)
			}
		}
	} else {
		a.drownWarned = false
		wind := 1.0
		if p.Hangover > 0 {
			wind = 0.6
		}
		if !a.Moving || a.Cb.Block {
			wind *= 1 + 0.5*w.techHold(a, "stoneroot", "breath") // Deep Breath: standing your ground
		}
		a.St = math.Min(a.MaxSt, a.St+dt*22*wind*w.mealStamina(a))
	}
	regen := 1.4
	if p.Race == Sylph {
		regen = 2.2
	}
	if a.hasFx("hollowsick") {
		regen = 0 // the Law of Purity's affliction
	}
	a.MP = math.Min(a.MaxMP, a.MP+dt*regen)
	hpRegen := 0.25
	if p.Race == Lumen {
		hpRegen = 0.8
	}
	if p.Race == Duskborn && w.IsNight() {
		hpRegen = 2
	}
	if p.hasGift("secondbreath") {
		hpRegen *= 3
	}
	if a.Cb.SinceHit > 6 {
		a.HP = math.Min(a.MaxHP, a.HP+dt*hpRegen)
	}
	a.Cb.SinceHit += dt
	if p.TempT > 0 {
		p.TempT -= dt
	}
	p.Glow = math.Max(0, p.Glow-dt*1.5)
	if p.Race == Lumen && w.IsNight() {
		p.Glow = math.Max(p.Glow, 0.25)
		p.GlowC = 0xfff0c0
	}
	for k := range p.Recent {
		p.Recent[k] *= math.Pow(0.5, dt/60)
	}
	if w.Tick%30 == 0 {
		w.revealAround(a)
		w.discover(a)
	}
}

func (w *World) discover(a *Actor) {
	b := w.BuildingAt(a.Map, a.X, a.Y)
	if b != nil && !a.P.Codex["place:"+b.Name] {
		a.P.Codex["place:"+b.Name] = true
		w.Toast("Discovered: "+b.Display(), 0xe0d0a0)
	}
	if a.Map.Under {
		key := "place:" + a.Map.ID
		if a.Map.ID == "mine" {
			key = "place:mine"
		}
		if !a.P.Codex[key] {
			a.P.Codex[key] = true
			w.Toast("Discovered: "+a.Map.Name, 0xe0d0a0)
		}
	}
	for _, x := range w.Actors {
		if x.NPC != nil && x.Map == a.Map && dist(x.X, x.Y, a.X, a.Y) < 3*TS && !a.P.Codex["npc:"+x.Name] && x.Kind == KNPC {
			a.P.Codex["npc:"+x.Name] = true
		}
	}
}

func (a *Actor) StatLine() string {
	return fmt.Sprintf("HP %d/%d", int(a.HP), int(a.MaxHP))
}

var _ = e.Hex
