package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The life simulation runs once per game day for everyone, near or far, with
// or without the player: people age and have birthdays, adults court, marry
// and move in together, couples have children who inherit traits from both
// parents, children grow up and choose work, elders grey and eventually die,
// property passes to heirs, and newcomers settle when the village shrinks.
// It is abstract and cheap, so years can be simulated quickly (see the
// absent-player test).

// MagicProfile is everyone's innate magical make-up.
type MagicProfile struct {
	Potential float64 // 0..1: most people are low, a rare few are extraordinary
	Capacity  float64 // mana pool
	Control   float64 // 0..1
	Affinity  int     // -1 none, else an Affinity
	Rare      string  // a unique gift, if any
	// The Seven Threads (threads.go): a potential is not a power. Only an
	// awakened few have one, and use one, two or all three of its moves.
	Power int  `json:",omitempty"` // the personal power (a PowerDef ID), once awake
	Awake bool `json:",omitempty"`
	Stage int  `json:",omitempty"` // 1..3: how many of its moves are theirs
	Law   int  `json:",omitempty"` // a Legendary Law, only ever by the keeper's hand (threads_laws.go)
	// an awakened villager who saw you cast, and whether they've come to
	// talk about it (threads_talk.go)
	SawYourMagic bool `json:",omitempty"`
	SpokeOfMagic bool `json:",omitempty"`
	Recruited    bool `json:",omitempty"` // an order has made them its offer (threads_realm.go)
}

// Fate is a destiny set by SIN's fate editor. It nudges the simulation
// (an encounter, a marriage, a rise to power, a death) without removing the
// person's autonomy: they can still resist it when the day comes.
type Fate struct {
	Kind   string // "marry", "rival", "friend", "die", "ruler", "famous", "discover", "ambition"
	Target int
	Day    int // calendar day index when it comes due (0: whenever)
	Note   string
	Done   bool
}

var raceLifespan = [NumRaces]float64{Human: 78, Sylph: 150, Stoneborn: 320, Duskborn: 210, Lumen: 130, Wildkin: 70, Faelorn: 600, Cinderkin: 160, Wyrmblood: 260, Giant: 180, Hollowborn: 90}
var raceAdult = [NumRaces]float64{Human: 16, Sylph: 20, Stoneborn: 40, Duskborn: 25, Lumen: 18, Wildkin: 14, Faelorn: 50, Cinderkin: 20, Wyrmblood: 30, Giant: 24, Hollowborn: 16}

func lifespan(r Race) float64 { return raceLifespan[r] }
func adultAge(r Race) float64 { return raceAdult[r] }

// childGrowth: how grown a child's body is, by how far they are to grown.
func childGrowth(age, adult float64) int {
	switch f := age / math.Max(1, adult); {
	case f < 0.4:
		return 1
	case f < 0.75:
		return 2
	}
	return 3
}

// AgeOf returns a person's age in years.
func (w *World) AgeOf(a *Actor) float64 {
	if a.NPC != nil {
		return float64(w.dayIndex()-a.NPC.Born) / DaysPerYear
	}
	if a.P != nil {
		return a.P.Age
	}
	return 0
}

func raceOf(a *Actor) Race {
	if a.Sheet != nil {
		return a.Sheet.Look.Race
	}
	return Human
}

var rareGifts = []string{
	"Veilsight: sees the flow of hidden magic",
	"Stonevoice: can ask rock which way it would break",
	"Second Breath: wounds close unnaturally fast",
	"Farstep: a single blink across a room",
	"Echo-hand: can copy a spell seen once",
	"Embertongue: words that warm or burn",
	"Quietmind: unreadable to Insight",
}

func (w *World) rollMagic(r Race, parents ...*MagicProfile) MagicProfile {
	rng := w.Rng
	p := MagicProfile{Affinity: -1}
	// heavy-tailed potential: most people have little
	x := rng.Float()
	p.Potential = math.Pow(x, 3)
	if r == Sylph || r == Lumen {
		p.Potential = math.Min(1, p.Potential*1.4+0.05)
	}
	for _, pp := range parents {
		if pp != nil && rng.Chance(0.5) {
			p.Potential = math.Min(1, (p.Potential+pp.Potential)/2+rng.FRange(-0.08, 0.12))
			if pp.Affinity >= 0 && rng.Chance(0.55) {
				p.Affinity = pp.Affinity
			}
		}
	}
	if p.Affinity < 0 && rng.Chance(0.25+p.Potential) {
		p.Affinity = rng.Intn(int(NumClassicAff))
		if lean := raceAffinity[r]; len(lean) > 0 && rng.Chance(0.6) {
			p.Affinity = lean[rng.Intn(len(lean))]
		}
	}
	if r == Faelorn || r == Hollowborn {
		p.Potential = math.Min(1, p.Potential*1.3+0.05)
	}
	p.Potential = w.cond().strongerGift(p.Potential) // how common magic is here (worldcond.go)
	p.Capacity = 20 + p.Potential*180
	p.Control = math.Min(1, rng.Float()*0.5+p.Potential*0.5)
	if rng.Chance(0.02 + p.Potential*0.05) {
		p.Rare = rareGifts[rng.Intn(len(rareGifts))]
	}
	return p
}

// initLife fills in birthdays, family links, surnames and magic for the
// starting population.
func (w *World) initLife() {
	// people learn the great old stories (with the history's own dice, so
	// the rest of the world's randomness is untouched)
	lr := e.NewRand(w.Seed*17 + 3)
	for _, h := range w.pendingLore {
		w.spreadLoreRng(h, 0.15, lr)
	}
	w.pendingLore = nil
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil {
			continue
		}
		age := n.Age
		if age == 0 {
			age = 30
		}
		n.Born = -age*DaysPerYear - w.Rng.Intn(DaysPerYear)
		if i := strings.LastIndex(a.Name, " "); i > 0 && n.Surname == "" {
			n.Surname = a.Name[i+1:]
		}
		n.Magic = w.rollMagic(raceOf(a))
		if n.Ambition == "" {
			n.Ambition = pickAmbition(w, n.Role)
		}
	}
	for _, a := range w.Actors {
		if a.NPC == nil {
			continue
		}
		for id, r := range a.NPC.Rel {
			b := w.actorByID(id)
			if b == nil || b.NPC == nil {
				continue
			}
			switch r.Tag {
			case "spouse":
				r.Family, r.Romance, r.Kin = true, 4, "spouse"
				a.NPC.Spouse = id
			case "family":
				r.Family = true
				// the elder of a family pair is the parent
				if a.NPC.Age-b.NPC.Age >= 16 {
					r.Kin = "child"
					a.NPC.Children = appendUnique(a.NPC.Children, id)
					if b.NPC.Parents[0] == 0 {
						b.NPC.Parents[0] = a.ID
					} else if b.NPC.Parents[0] != a.ID {
						b.NPC.Parents[1] = a.ID
					}
				} else if b.NPC.Age-a.NPC.Age >= 16 {
					r.Kin = "parent"
				} else {
					r.Kin = "sibling"
				}
			case "crush":
				r.Romance, r.Attract = 1, 40
			case "mentor":
				r.Kin = "student"
			}
		}
	}
	w.settleThreads() // who has woken their gift, and the one Awakening (threads_npc.go)
}

func appendUnique(l []int, v int) []int {
	for _, x := range l {
		if x == v {
			return l
		}
	}
	return append(l, v)
}

var ambitions = map[Role][]string{
	RoleSmith:      {"forge a blade worthy of a legend", "pass the forge to Bea"},
	RoleWarden:     {"rise to Warden Captain", "rid the valley of the Hollowing"},
	RoleScholar:    {"find the lost library of Aurenne", "decipher the Hollow script"},
	RoleMerchant:   {"open a second shop in Kingsbridge", "become the richest merchant in the valley"},
	RoleBard:       {"write a song that outlives me", "play before a king"},
	RoleChild:      {"become a Warden", "see the sea", "learn real magic"},
	RoleFarmer:     {"buy the east field", "grow the biggest pumpkin at the fair"},
	RoleInnkeeper:  {"make the Kettle famous across the realm"},
	RoleBaker:      {"win the harvest fair", "outsell Oswin"},
	RolePriest:     {"rebuild the old shrine on the ridge"},
	RoleHerbalist:  {"cure the blight", "map every herb in the forest"},
	RoleFisher:     {"catch the old pike of the Wend"},
	RoleWoodcutter: {"build a house with my own hands"},
	RoleElder:      {"see my grandchildren settled"},
	RoleTraveller:  {"find somewhere to belong", "see every kingdom"},
}

func pickAmbition(w *World, r Role) string {
	l := ambitions[r]
	if len(l) == 0 {
		l = []string{"live a quiet, good life", "be remembered"}
	}
	return l[w.Rng.Intn(len(l))]
}

// lifeDay advances everyone's life by one day.
func (w *World) lifeDay() {
	today := w.dayIndex()
	defer w.readyForBaby() // a cradle made for a baby on the way (cradle.go)
	defer w.toysInStore()  // a few toys on Oswin's shelf (family_time.go)
	defer w.outingPlan()   // a rest-day outing, perhaps (outing.go)
	defer w.babyLooksDay() // little ones drawn as the age they are (lifestage.go)
	var alive []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed {
			alive = append(alive, a)
		}
	}
	for _, a := range alive {
		n := a.NPC
		r := raceOf(a)
		age := float64(today-n.Born) / DaysPerYear
		n.Age = int(age)
		// birthdays
		if (today-n.Born)%DaysPerYear == 0 && today != n.Born {
			if w.Player != nil && a.Map == w.Player.Map && dist(a.X, a.Y, w.Player.X, w.Player.Y) < 10*TS {
				a.Say("It's my birthday today!", 4)
			}
		}
		// growing up: taller year by year, then grown
		if a.Sheet != nil && a.Sheet.Look.Child && age >= adultAge(r) {
			w.comeOfAge(a)
		} else if a.Sheet != nil && a.Sheet.Look.Child {
			if gr := childGrowth(age, adultAge(r)); gr != a.Sheet.Look.Grow {
				l := a.Sheet.Look
				l.Grow = gr
				a.Sheet = NewSheet(l)
			}
		}
		// greying
		if a.Sheet != nil && !a.Sheet.Look.Elder && age >= lifespan(r)*0.72 {
			l := a.Sheet.Look
			l.Elder = true
			l.HairC = 0xd8d8dc
			a.Sheet = NewSheet(l)
			if n.Role != RoleWarden && n.Role != RoleChild {
				a.Speed = math.Min(a.Speed, 44)
			}
		}
		// old age
		if !n.Immortal && !w.Admin.On(CheatNoAging) {
			ratio := age / lifespan(r)
			if ratio > 0.82 && w.Rng.Chance((ratio-0.82)*0.012) {
				w.KillActor(a, "old age", nil)
				w.addGrave(a)
				continue
			}
		}
		// fates come due
		w.fateDay(a)
	}
	if p := w.Player; p != nil && p.P != nil && !w.Admin.On(CheatNoAging) {
		if bornInWorld(p) {
			p.P.Age = w.ageYears(p) // from the calendar, never a counter of its own
			w.developDay()
			w.playerBirthday() // family_time.go
			w.searchDay()      // a family's search for the Awakening (threads_search.go)
			w.teenAmbition()
			w.lessonPurseDay()
			w.homeTiesDay()
		} else {
			p.P.Age += 1.0 / DaysPerYear
		}
		if pd := p.P; pd.Look.Child {
			if gr := childGrowth(pd.Age, adultAge(pd.Look.Race)); gr != pd.Look.Grow {
				pd.Look.Grow = gr
				p.Sheet = NewSheet(pd.Look)
			}
		}
		if w.playerAging() {
			w.PlayerJustDied = true
		}
	}
	// the valley's own: who courts whom, moves house, takes up work there
	// (the people of places out in the realm live their own: liveplace.go)
	all := alive
	alive = alive[:0:0]
	for _, a := range all {
		if a.NPC.Region == "" {
			alive = append(alive, a)
		}
	}
	defer w.liveDay()
	w.courtship(alive)
	w.homesChangeDay(alive)  // the dead off the roll, crowded families spreading out (family_care.go)
	w.familyMoveDay()        // and your own family's move, on its day (family_move.go)
	w.missingDay()           // the missing: given up for dead, or home at last (missing.go)
	w.marriagesDay(alive)    // a marriage gone sour for a year ends (separation.go)
	w.workDay(alive)         // workplaces taken up, trades changed for want (work_change.go)
	w.givingUpDay(alive)     // a mother at the end of her means gives up her baby (giving_up.go)
	w.takenDay(alive)        // a child taken by a desperate, hard person, and what comes of it (taken.go)
	w.fosterDay(alive)       // a child left with nobody is taken in
	w.eldersMoveInDay(alive) // and an old widowed parent goes to their children
	w.births(all, today)
	w.migration(alive)
	w.emigration(alive)
}

// comeOfAge turns a child into an adult who picks up work.
func (w *World) comeOfAge(a *Actor) {
	n := a.NPC
	l := a.Sheet.Look
	l.Child = false
	a.Sheet = NewSheet(l)
	a.MaxHP, a.HP = 60, 60
	a.Speed = 54
	// follow a parent's trade if there is one, otherwise farm or travel
	role := RoleFarmer
	for _, pid := range n.Parents {
		if p := w.actorByID(pid); p != nil && p.NPC != nil && p.NPC.Role != RoleChild && p.NPC.Role != RoleElder {
			role = p.NPC.Role
			if n.Work == nil {
				n.Work = p.NPC.Work
			}
			break
		}
	}
	if role == RoleWarden && w.Rng.Chance(0.5) {
		role = RoleFarmer
	}
	// a child set on something the village has a trade for may follow it,
	// if their parents give them the freedom to
	if lean := w.leaningOf(a); n.Master == 0 && len(hopeTrade[lean]) > 0 {
		free := 0.5
		for _, p := range w.livingParents(a) {
			free = math.Min(free, parentingOf(p.NPC).Freedom)
		}
		if hash01(fmt.Sprintf("lean-choose:%d", a.ID)) < free+0.2 {
			role = hopeTrade[lean][0]
		}
	}
	journeyman := false
	if n.Master != 0 {
		// an apprenticeship decides it
		role = n.Trade
		if m := w.actorByID(n.Master); m != nil && m.NPC != nil && m.NPC.Work != nil {
			n.Work = m.NPC.Work
		}
		journeyman = n.Craft >= 0.6
		n.Master = 0
	}
	n.Role = role
	n.Title = RoleTitles[role]
	if n.Region != "" {
		// out in the realm: a parent's trade, as the place has it (or what
		// work there is)
		occ := "labourer"
		for _, pid := range n.Parents {
			if p := w.actorByID(pid); p != nil && p.NPC != nil && p.NPC.Occupation != "" && p.NPC.Occupation != "none" {
				occ = p.NPC.Occupation
				break
			}
		}
		n.Occupation, n.Work = occ, nil
		n.Role, n.Title = tradeRole(occ), strings.Title(occ)
		if f := w.folkIdx().byID[a.ID]; f != nil {
			f.Work = occ
		}
		role = n.Role
	}
	if journeyman {
		n.Title = "Journeyman " + strings.ToLower(RoleTitles[role])
		n.Remember(w, MemQuestDone, 0, 0.9, "achieved: finished my apprenticeship")
	}
	n.Sched = schedFor(role, 0, false)
	n.Ambition = pickAmbition(w, role)
	w.comeOfAgeHopes(a)
	w.wakeAtComingOfAge(a) // a gift may wake as they grow up, more surely for lessons (threads_npc.go)
	w.ChronicleKind(HGeneral, 1, a.Name+" came of age and took up work as a "+strings.ToLower(RoleTitles[role])+".", a.ID)
}

func (w *World) unmarriedAdult(a *Actor) bool {
	n := a.NPC
	return n != nil && !n.Dead && n.Spouse == 0 && !n.Jailed && a.Sheet != nil && !a.Sheet.Look.Child && w.AgeOf(a) >= adultAge(raceOf(a))
}

func related(a, b *Actor) bool {
	if r := a.NPC.Rel[b.ID]; r != nil && r.Family {
		return true
	}
	for _, p := range a.NPC.Parents {
		if p != 0 && (p == b.NPC.Parents[0] || p == b.NPC.Parents[1] || p == b.ID) {
			return true
		}
	}
	for _, p := range b.NPC.Parents {
		if p == a.ID {
			return true
		}
	}
	return false
}

// courtship: interest grows between compatible single adults who like each
// other; courting couples become engaged and then marry.
func (w *World) courtship(alive []*Actor) {
	for _, a := range alive {
		if !w.unmarriedAdult(a) {
			continue
		}
		n := a.NPC
		if w.Player != nil && n.Courting == w.Player.ID {
			continue // walking out with the player
		}
		if n.Courting != 0 {
			b := w.actorByID(n.Courting)
			if b == nil || b.NPC == nil || b.NPC.Dead || b.NPC.Spouse != 0 {
				n.Courting = 0
				continue
			}
			ra, rb := n.R(b.ID), b.NPC.R(a.ID)
			ra.Aff = math.Min(100, ra.Aff+1.5)
			rb.Aff = math.Min(100, rb.Aff+1.5)
			ra.Attract = math.Min(100, ra.Attract+2)
			rb.Attract = math.Min(100, rb.Attract+2)
			if ra.Romance == 2 && ra.Aff > 62 && rb.Aff > 55 && w.Rng.Chance(0.12) {
				ra.Romance, rb.Romance = 3, 3
				w.ChronicleKind(HMarriage, 1, a.Name+" and "+b.Name+" are engaged.", a.ID, b.ID)
			} else if ra.Romance == 3 && w.Rng.Chance(0.2) && a.ID < b.ID {
				w.Marry(a, b)
			} else if ra.Aff < 10 || rb.Aff < 10 {
				// it didn't work out
				n.Courting, b.NPC.Courting = 0, 0
				ra.Romance, rb.Romance = 5, 5
				ra.Resent += 15
			}
			continue
		}
		if !w.Rng.Chance(0.06) {
			continue
		}
		// look for someone they like who likes them back
		var best *Actor
		bs := 0.0
		for _, b := range alive {
			if b == a || !w.unmarriedAdult(b) || b.NPC.Courting != 0 || related(a, b) {
				continue
			}
			ra, rb := n.Rel[b.ID], b.NPC.Rel[a.ID]
			if ra == nil || rb == nil || ra.Romance == 5 {
				continue
			}
			s := ra.Aff + rb.Aff + ra.Attract + rb.Attract
			// age gap matters, scaled by lifespan
			gap := math.Abs(w.AgeOf(a)-w.AgeOf(b)) / lifespan(raceOf(a)) * 100
			s -= gap * 3
			if s > bs && ra.Aff > 30 && rb.Aff > 25 {
				best, bs = b, s
			}
		}
		if best != nil {
			n.Courting, best.NPC.Courting = best.ID, a.ID
			n.R(best.ID).Romance, best.NPC.R(a.ID).Romance = 2, 2
			n.Remember(w, MemCourted, best.ID, 0.6, "started courting "+firstName(best.Name))
			best.NPC.Remember(w, MemCourted, a.ID, 0.6, "started courting "+firstName(a.Name))
			w.Say("%s and %s started courting", a.Name, best.Name)
		}
	}
}

// Marry weds two adults: they share a home and a surname.
func (w *World) Marry(a, b *Actor) {
	na, nb := a.NPC, b.NPC
	na.Spouse, nb.Spouse = b.ID, a.ID
	na.Courting, nb.Courting = 0, 0
	for _, p := range [][2]*Actor{{a, b}, {b, a}} {
		r := p[0].NPC.R(p[1].ID)
		r.Romance, r.Family, r.Kin, r.Tag = 4, true, "spouse", "spouse"
		r.Aff = math.Min(100, r.Aff+15)
		p[0].NPC.Remember(w, MemMarried, p[1].ID, 1, "married "+firstName(p[1].Name))
	}
	// the one without a home of their own moves in
	mover, host := b, a
	if na.Home == nil || (nb.Home != nil && nb.Home.Owner == b) {
		mover, host = a, b
	}
	if host.NPC.Home != nil && mover.NPC.Home != host.NPC.Home {
		w.MoveHouse(mover, host.NPC.Home)
	}
	if nb.Surname != "" && na.Surname != "" && w.Rng.Chance(0.5) {
		mover.NPC.Surname = host.NPC.Surname
	}
	ev := w.NewEvent(EvMarriage, a, b, "the chapel", 0.4, false)
	for _, o := range w.Actors {
		if o.NPC != nil && (o.NPC.Rel[a.ID] != nil && o.NPC.Rel[a.ID].Aff > 40 || o.NPC.Rel[b.ID] != nil && o.NPC.Rel[b.ID].Aff > 40) {
			o.NPC.Knows[ev.ID] = true
		}
	}
	w.ChronicleKind(HMarriage, 2, a.Name+" and "+b.Name+" were married at the Chapel of the Dawn.", a.ID, b.ID)
	w.scheduleWedding(a, b)
	w.Say("%s and %s married", a.Name, b.Name)
}

// MoveHouse changes where someone lives (and sleeps).
func (w *World) MoveHouse(a *Actor, home *Building) {
	n := a.NPC
	if n.Home != nil {
		for i, r := range n.Home.Residents {
			if r == a {
				n.Home.Residents = append(n.Home.Residents[:i], n.Home.Residents[i+1:]...)
				break
			}
		}
	}
	n.Home = home
	home.Residents = append(home.Residents, a)
	// find a free bed spot in the new home
	n.Bed = nil
	for _, o := range home.Map.Objects {
		if o.Kind != OBed || o.Bld != home.ID || o.Name != "" {
			continue
		}
		for i := range o.Spots {
			taken := false
			for _, r := range home.Residents {
				if r != a && r.NPC != nil && r.NPC.Bed == o && r.NPC.BedSpot == i {
					taken = true
				}
			}
			if !taken {
				n.Bed, n.BedSpot = o, i
				return
			}
		}
	}
	// no spare bed: share the spouse's
	if n.Spouse != 0 {
		if s := w.actorByID(n.Spouse); s != nil && s.NPC != nil && s.NPC.Bed != nil {
			n.Bed, n.BedSpot = s.NPC.Bed, s.NPC.BedSpot
		}
	}
}

// births: married couples sometimes have children.
func (w *World) births(alive []*Actor, today int) {
	for _, a := range alive {
		n := a.NPC
		if n.Expecting > 0 {
			n.Expecting -= 1440
			if n.Expecting <= 0 {
				n.Expecting = 0
				w.Birth(a, w.actorByID(n.Spouse))
			}
			continue
		}
		if n.Spouse == 0 || a.ID > n.Spouse {
			continue
		}
		b := w.actorByID(n.Spouse)
		if b == nil || b.NPC == nil || b.NPC.Dead {
			continue
		}
		// the one of them who can carry a child does (birth.go); a couple
		// where neither can has children some other way
		bearer := a
		switch {
		case w.canBear(a):
		case w.canBear(b):
			bearer = b
		default:
			continue
		}
		fa, fb := w.AgeOf(a)/lifespan(raceOf(a)), w.AgeOf(b)/lifespan(raceOf(b))
		if fa > 0.55 || fb > 0.55 || len(n.Children) >= 4 {
			continue
		}
		if w.Rng.Chance(0.009) {
			bearer.NPC.Expecting = 8 * 1440
			if hash01(fmt.Sprintf("pgsick:%d:%d", bearer.ID, w.dayIndex())) < 0.5 {
				w.Sicken(bearer, IllPregnancy, "carrying a child")
			}
		}
	}
}

var givenNames = []string{"Ash", "Briar", "Corin", "Dell", "Eda", "Fen", "Garran", "Hollis", "Ivo", "Jessa", "Kit", "Lio", "Maren", "Nell", "Odo", "Perrin", "Quill", "Rosalind", "Sorrel", "Tamsin", "Ulric", "Vesna", "Wren", "Yara", "Zeb", "Alder", "Bryn", "Cass", "Dov", "Elowen", "Fitch", "Greer", "Hale", "Isolde", "Joss", "Kestrel", "Linnet", "Mott", "Nim", "Oriel", "Pell", "Rook", "Sable", "Teague", "Una", "Vale", "Willa"}
var surnames = []string{"Ashdown", "Brook", "Carver", "Dunmere", "Elling", "Fallow", "Greaves", "Hearth", "Ivory", "Juniper", "Kettering", "Larch", "Marsh", "Nettle", "Oakes", "Pryor", "Quarry", "Rowe", "Sedge", "Thorne", "Underhill", "Vance", "Wick", "Yarrow"}

// Birth brings a child into the world, with traits from both parents.
func (w *World) Birth(mother, father *Actor) *Actor {
	if mother == nil || mother.NPC == nil {
		return nil
	}
	ml := mother.Sheet.Look
	fl := ml
	var fm *MagicProfile
	if father != nil && father.Sheet != nil {
		fl = father.Sheet.Look
		if father.NPC != nil {
			fm = &father.NPC.Magic
		} else if father.P != nil {
			fl = father.P.Look
			pm := w.playerMagic(father)
			fm = &pm
		}
	}
	pick := func(a, b uint32) uint32 {
		if w.Rng.Chance(0.5) {
			return a
		}
		return b
	}
	race := ml.Race
	if fl.Race != ml.Race && w.Rng.Chance(0.5) {
		race = fl.Race
	}
	l := Look{Race: race, Child: true, Build: w.Rng.Intn(3), Height: 1,
		Skin: pick(ml.Skin, fl.Skin), HairC: pick(ml.HairC, fl.HairC), Eye: pick(ml.Eye, fl.Eye),
		Hair: []int{HairShort, HairMessy, HairBob, HairPony, HairCurly}[w.Rng.Intn(5)],
		Top:  TopTunic, C1: ClothColors[w.Rng.Intn(len(ClothColors))], C2: 0x8a5a36, Pants: 0x5a4a3a, Boots: 0x3a2a22}
	if race == Sylph && w.Rng.Chance(0.5) {
		l.Top = TopDress
	}
	sur := mother.NPC.Surname
	if father != nil && father.NPC != nil && father.NPC.Surname != "" && w.Rng.Chance(0.5) {
		sur = father.NPC.Surname
	} else if father != nil && father.P != nil && w.playerSurname() != "" && w.Rng.Chance(0.5) {
		sur = w.playerSurname()
	}
	if sur == "" {
		sur = surnames[w.Rng.Intn(len(surnames))]
	}
	name := w.freeName(func() string { return givenNames[w.Rng.Intn(len(givenNames))] + " " + sur })
	if r := mother.NPC.Region; r != "" {
		k := ""
		if lp := w.livePlace(r); lp != nil {
			k = lp.Facts.S.Kingdom
		}
		name = w.freeName(func() string { return w.cultureName(k, w.Rng) + " " + sur }) // their kingdom's kind of name
	}
	spec := PersonSpec{Name: name, Look: l, Role: RoleChild, Home: mother.NPC.Home, Born: w.dayIndex(), Surname: sur, Region: mother.NPC.Region}
	if spec.Home == nil {
		spec.Map, spec.X, spec.Y = mother.Map, mother.X, mother.Y+8 // no roof: born where she is
	}
	c := w.SpawnPerson(spec)
	if c != nil && c.NPC != nil && spec.Region != "" {
		c.NPC.Langs = w.regionLangs(w.kingdomOf(spec.Region), "", c.ID) // they'll speak their place's tongue (languages_realm.go)
		if t := w.mainTongue(mother); c.NPC.Langs[t] < 1 {
			c.NPC.Langs[t] = 1 // and their mother's
		}
	}
	cn := c.NPC
	cn.House = mother.NPC.House
	cn.Parents[0] = mother.ID
	if father != nil {
		cn.Parents[1] = father.ID
		if father.NPC != nil {
			father.NPC.Children = append(father.NPC.Children, c.ID)
		} else if father.P != nil {
			father.P.Children = append(father.P.Children, c.ID)
			w.Toast(firstName(name)+" is born. Welcome to the world, little one.", 0xffe0f0)
		}
	}
	mother.NPC.Children = append(mother.NPC.Children, c.ID)
	cn.Magic = w.rollMagic(race, &mother.NPC.Magic, fm)
	for _, p := range []*Actor{mother, father} {
		if p == nil {
			continue
		}
		if p.NPC == nil {
			rc := cn.R(p.ID)
			rc.Family, rc.Kin, rc.Aff, rc.Fam, rc.Trust = true, "parent", 80, 100, 90
			continue
		}
		r := p.NPC.R(c.ID)
		r.Family, r.Kin, r.Aff, r.Fam, r.Trust = true, "child", 90, 100, 90
		rc := cn.R(p.ID)
		rc.Family, rc.Kin, rc.Aff, rc.Fam, rc.Trust = true, "parent", 80, 100, 90
		p.NPC.Remember(w, MemChild, c.ID, 1, "welcomed "+firstName(name))
	}
	w.ChronicleKind(HBirth, 2, fmt.Sprintf("%s was born to %s%s.", name, mother.Name, andName(father)), c.ID, mother.ID)
	w.Say("%s was born", name)
	w.scheduleNaming(c, mother, father)
	return c
}

func andName(a *Actor) string {
	if a == nil {
		return ""
	}
	return " and " + a.Name
}

// migration: when the village is smaller than it was, travellers settle.
func (w *World) migration(alive []*Actor) {
	if w.startPop == 0 {
		w.startPop = len(alive)
	}
	chance := 0.05
	if w.Density > 1 {
		chance = 0.15
	}
	if len(alive) >= w.popTarget() || !w.Rng.Chance(chance) {
		return
	}
	// find a home with room: an ownerless or empty house
	var home *Building
	for _, b := range w.Buildings {
		if (b.Kind == BHouse || b.Kind == BCabin || b.Kind == BFarmhouse) && len(b.Residents) == 0 && !b.Locked && b.Owner == nil {
			home = b
			break
		}
	}
	if home == nil {
		home = w.buildingNamed("The Gilded Kettle")
	}
	r := w.Rng
	race := w.cond().newcomerRace(r) // by the world's peoples (worldcond.go)
	skins := RaceSkins(race)
	l := Look{Race: race, Build: r.Intn(4), Height: r.Intn(3), Skin: skins[r.Intn(len(skins))], Hair: r.Intn(int(NumHair)),
		HairC: HairColors[r.Intn(len(HairColors))], Eye: EyeColors[r.Intn(len(EyeColors))], Top: []int{TopTunic, TopVest, TopCoat, TopJerkin, TopDress}[r.Intn(5)],
		C1: ClothColors[r.Intn(len(ClothColors))], C2: ClothColors[r.Intn(len(ClothColors))], Pants: 0x4a3a2e, Boots: 0x2e2220}
	sur := surnames[r.Intn(len(surnames))]
	name := givenNames[r.Intn(len(givenNames))] + " " + sur
	role := []Role{RoleFarmer, RoleFisher, RoleWoodcutter, RoleTraveller, RoleMerchant}[r.Intn(5)]
	age := 20 + r.Intn(25)
	a := w.SpawnPerson(PersonSpec{Name: name, Look: l, Role: role, Home: home, Born: w.dayIndex() - age*DaysPerYear, Surname: sur})
	a.NPC.Settler = true // here to stay: a room at the inn until a house comes free (family_care.go)
	if home.Owner == nil && home.Kind != BTavern {
		home.Owner = a
	}
	w.ChronicleKind(HGeneral, 1, name+", a "+strings.ToLower(RoleTitles[role])+" from beyond the valley, settled in Thistledown.", a.ID)
}

// PersonSpec describes a person to create.
type PersonSpec struct {
	Name    string
	Look    Look
	Role    Role
	Home    *Building
	Work    *Building
	Born    int
	Surname string
	Faction string
	Map     *Map
	X, Y    float64
	Region  string // a place out in the realm they're of ("" the valley)
}

// SpawnPerson creates a fully simulated, persistent person.
func (w *World) SpawnPerson(s PersonSpec) *Actor {
	a := &Actor{ID: w.NewID(), Name: s.Name, Kind: KNPC, Map: w.Over, Speed: 54, Inv: NewInv(), Coins: 10 + w.Rng.Intn(30), Size: 5}
	if raceBig(s.Look.Race) {
		a.Size, a.Big = 7, true
	}
	a.Sheet = NewSheet(s.Look)
	a.MaxHP, a.HP = 60, 60
	if s.Role == RoleChild {
		a.Speed, a.MaxHP, a.HP = 60, 30, 30
	}
	tr := Traits{}
	for _, f := range []*float64{&tr.Social, &tr.Diligent, &tr.Brave, &tr.Temper, &tr.Curious, &tr.Pious, &tr.Generous, &tr.Cheer} {
		*f = w.Rng.Float()
	}
	n := &NPC{Role: s.Role, Title: RoleTitles[s.Role], Pron: []string{"he", "she", "they"}[w.Rng.Intn(3)], Tr: tr,
		Rel: map[int]*Rel{}, Knows: map[int]bool{}, Told: map[int]map[int]bool{}, Greeted: map[int]float64{},
		Bio: "", Faction: s.Faction}
	n.Born, n.Surname, n.Extra = s.Born, s.Surname, true
	n.Age = (w.dayIndex() - s.Born) / DaysPerYear
	n.Likes = []ItemID{[]ItemID{IPie, IFlowers, IApple, IHoney, IAle, IBook}[w.Rng.Intn(6)]}
	n.Ambition = pickAmbition(w, s.Role)
	a.NPC = n
	n.Work = s.Work
	n.Sched = schedFor(s.Role, 0, false)
	for i := range n.Needs {
		n.Needs[i] = 70
	}
	if n.Magic.Affinity == 0 && n.Magic.Potential == 0 {
		n.Magic = w.rollMagic(s.Look.Race)
	}
	w.Actors = append(w.Actors, a)
	w.ByName[s.Name] = a
	if s.Home != nil {
		w.MoveHouse(a, s.Home)
		x, y := s.Home.Center()
		a.Map = s.Home.Map
		a.X, a.Y = x, y
		w.Unstick(a)
	}
	if s.Map != nil {
		a.Map, a.X, a.Y = s.Map, s.X, s.Y
		w.Unstick(a)
	}
	n.Region = s.Region
	// everyone in the village has at least heard of each other (and in a
	// place out in the realm, everyone living there)
	for _, b := range w.Actors {
		if b.NPC != nil && b != a && b.NPC.Region == s.Region {
			r := n.R(b.ID)
			r.Fam, r.Aff = 15, 5
			r2 := b.NPC.R(a.ID)
			r2.Fam, r2.Aff = 15, 5
		}
	}
	return a
}

// addGrave marks a death with a headstone in the chapel yard.
func (w *World) addGrave(a *Actor) {
	if regionOf(a) != "" {
		w.buryAbroad(a) // buried where they lived, out in the realm (liveburial.go)
		return
	}
	m := w.Over
	for i := 0; i < 40; i++ {
		x, y := 76+i%6, 7+i/6
		if m.Walkable(x, y) && m.BldAt(x, y) < 0 && m.At(x, y) == TPlateau {
			g := w.put(m, OGrave, x, y, 1, 1, graveArt(uint32(a.ID)))
			g.Name = a.Name
			return
		}
	}
}

// fateDay resolves destinies set with SIN. People can resist: a fate only
// happens if the person is alive and free when it comes due, and a bad
// relationship can still derail a destined marriage.
func (w *World) fateDay(a *Actor) {
	n := a.NPC
	today := w.dayIndex()
	for _, f := range n.Fate {
		if f.Done || (f.Day != 0 && today < f.Day) {
			continue
		}
		t := w.actorByID(f.Target)
		switch f.Kind {
		case "die":
			if !n.Immortal {
				f.Done = true
				w.KillActor(a, firstNonEmpty(f.Note, "a fate long foretold"), nil)
				w.addGrave(a)
				return
			}
		case "marry":
			if t != nil && t.NPC != nil && !t.NPC.Dead && n.Spouse == 0 && t.NPC.Spouse == 0 {
				r := n.R(t.ID)
				if r.Aff > -20 || w.Rng.Chance(0.3) {
					f.Done = true
					w.Marry(a, t)
				}
			}
		case "friend", "rival":
			if t != nil && t.NPC != nil {
				d := 30.0
				if f.Kind == "rival" {
					d = -30
				}
				n.R(t.ID).Aff += d
				t.NPC.R(a.ID).Aff += d
				f.Done = true
			}
		case "famous":
			n.Fame += 50
			f.Done = true
			w.ChronicleKind(HGeneral, 3, a.Name+"'s name began to be spoken far beyond the valley.", a.ID)
		case "ruler":
			n.Title = "Reeve of Thistledown"
			n.Fame += 30
			f.Done = true
			w.ChronicleKind(HRuler, 3, a.Name+" was chosen Reeve of Thistledown.", a.ID)
		case "discover":
			f.Done = true
			n.Fame += 20
			w.ChronicleKind(HDiscovery, 3, a.Name+" discovered "+firstNonEmpty(f.Note, "something long lost")+".", a.ID)
		case "ambition":
			n.Ambition = f.Note
			f.Done = true
		}
	}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// recreatePerson rebuilds someone who was not in the original roster
// (born, arrived or created) from their saved record, keeping their ID.
func (w *World) recreatePerson(as ActorSave) *Actor {
	l := Look{}
	if as.Look != nil {
		l = *as.Look
	}
	a := &Actor{ID: as.ID, Name: as.Name, Kind: KNPC, Map: w.Over, Speed: 54, Inv: NewInv(), Size: 5}
	if raceBig(l.Race) {
		a.Size, a.Big = 7, true
	}
	a.Sheet = NewSheet(l)
	n := &NPC{Role: as.Role, Title: as.Title, Rel: map[int]*Rel{}, Knows: map[int]bool{}, Told: map[int]map[int]bool{}, Greeted: map[int]float64{}}
	a.NPC = n
	n.Sched = schedFor(as.Role, 0, false)
	w.Actors = append(w.Actors, a)
	w.ByName[as.Name] = a
	if as.ID >= w.nextID {
		w.nextID = as.ID + 1
	}
	return a
}

// restorePerson applies the identity and life parts of a saved record.
func (w *World) restorePerson(a *Actor, as ActorSave) {
	n := a.NPC
	if as.Life != nil {
		n.NPCLife = *as.Life
	}
	a.Name = as.Name
	w.ByName[as.Name] = a
	if as.Look != nil && (a.Sheet == nil || a.Sheet.Look != *as.Look) {
		a.Sheet = NewSheet(*as.Look)
	}
	if as.Role != 0 || as.Title != "" {
		if n.Role != as.Role {
			n.Role = as.Role
			n.Sched = schedFor(as.Role, n.Shift, false)
		}
		n.Title = as.Title
	}
	if as.Speed > 0 {
		a.Speed = as.Speed
	}
	if as.MaxHP > 0 {
		a.MaxHP = as.MaxHP
	}
	if as.Faction != "" {
		n.Faction = as.Faction
	}
	if as.Bio != "" {
		n.Bio = as.Bio
	}
	if as.Pron != "" {
		n.Pron = as.Pron
	}
	if as.Traits != (Traits{}) {
		n.Tr = as.Traits
	}
	a.Restrained = as.Restrained
	if as.Home != "" && (n.Home == nil || n.Home.Name != as.Home) {
		if b := w.buildingNamed(as.Home); b != nil {
			w.MoveHouse(a, b)
		}
	}
	if as.Work != "" {
		n.Work = w.buildingNamed(as.Work)
	}
	if g := n.Goal; g != nil && g.Kind == GoalTravel && !g.Done && g.TripBack > 0 && !n.Dead {
		a.Removed = true // still on the road
	}
	if n.Expedition != 0 && !n.Dead {
		a.Removed = true // away with an expedition
	}
	if n.Escorting && !n.Dead {
		a.Removed = true // on a journey with the player
	}
	if n.Away != "" && !n.Dead {
		a.Removed = true
		if n.Home != nil {
			for i, r := range n.Home.Residents {
				if r == a {
					n.Home.Residents = append(n.Home.Residents[:i], n.Home.Residents[i+1:]...)
					break
				}
			}
		}
	}
	if as.Dead || n.Dead {
		n.Dead = true
		a.Removed = true
		if n.DeathCause == "old age" || n.DeathDay != 0 {
			w.addGrave(a)
		}
		if n.Home != nil {
			for i, r := range n.Home.Residents {
				if r == a {
					n.Home.Residents = append(n.Home.Residents[:i], n.Home.Residents[i+1:]...)
					break
				}
			}
		}
	}
}

// freeName: a name no one living or remembered in the valley has. A family
// that has used every given name in the book over the centuries names the
// next after a forebear, numbered as the old houses do ("Fen Ashdown the
// Second"). Never loops forever, however long the family's line.
func (w *World) freeName(pick func() string) string {
	name := pick()
	for i := 0; i < 80 && w.ByName[name] != nil; i++ {
		name = pick()
	}
	if w.ByName[name] == nil {
		return name
	}
	base := name
	for k := 2; ; k++ {
		name = base + " the " + ordinalWord(k)
		if w.ByName[name] == nil {
			return name
		}
	}
}

func ordinalWord(k int) string {
	words := []string{"", "", "Second", "Third", "Fourth", "Fifth", "Sixth", "Seventh", "Eighth", "Ninth", "Tenth", "Eleventh", "Twelfth"}
	if k < len(words) {
		return words[k]
	}
	return fmt.Sprintf("%dth", k)
}
