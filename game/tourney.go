package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Tournaments. Twice a year Thistledown holds a proper competition in the
// Warden Post yard: the Warden's Bouts with wooden swords at midsummer, and
// the Thaw Wrestling, bare-handed, in spring. They're announced a week
// ahead on the notice board, by the crier and by letter; you register with
// the organiser (or from the notice board) for a fee, and so do the
// villagers who fancy their chances, and a travelling fighter or two who
// come in for it and lodge at the Kettle.
//
// On the day the ring is marked out in sawdust and the organiser draws
// lots for a real bracket. Each match is called in turn: both fighters
// take the ring and fight until one yields, goes down, or the time runs
// out and it's given on points. A fighter who isn't there when called, or
// is sick or hurt, withdraws; one who breaks the rules (steel or magic in
// the ring, a blow after the yield) is disqualified. The purse is what was
// really put in: the entry fees and what the organiser gave from their own
// purse, with an object prize from a sponsor's shelves. Winners and losers
// take it in their own ways, the crowd is made of villagers who came for
// their own reasons, and the roll of champions in the yard remembers every
// year.

// tourneyDef is a recurring competition.
type tourneyDef struct {
	Key, Name string
	Kind      string // "bouts" (wooden swords) or "wrestling" (bare hands)
	Season    int
	Day       int // day of the season
	Hour      float64
	Fee       int
	Max       int
	MaxGold   int // most the organiser puts in from their own purse
	Rules     string
	Eligible  string
	Organiser string                                  // a name, falling back to a role
	orgRole   Role                                    // who stands in
	prize     func(w *World) (ItemID, int, *Building) // an object prize from a sponsor's stock
	What      string                                  // "the Bouts", for talk
	Judged    string                                  // a judged contest: "craft", "music" or "dance"
	Venue     string                                  // "ring", "square" or "kettle"
	Where     string                                  // the venue, in words
}

var tourneyDefs = []*tourneyDef{
	{Key: "bouts", Name: "the Warden's Bouts", What: "the Bouts", Kind: "bouts", Season: 1, Day: 8, Hour: 10, Fee: 5, Max: 8, MaxGold: 30, Venue: "ring", Where: "the Warden Post yard, in the ring",
		Rules:    "Wooden swords, lent at the ring. One against one, until one yields or goes down; if it runs long, it's given on points. No steel and no magic in the ring, and no blow after a yield, or you're out. Winners go through to the next round.",
		Eligible: "Anyone sixteen or older, villager or visitor, who isn't sick, hurt or under arrest.",
		orgRole:  RoleWarden,
		prize: func(w *World) (ItemID, int, *Building) {
			b := w.BuildingByKind(BForge)
			if b == nil {
				return INone, 0, nil
			}
			for _, id := range []ItemID{ISword, IDagger} {
				if b.Stock[id] > 0 {
					return id, 1, b
				}
			}
			return INone, 0, b
		}},
	{Key: "wrestling", Name: "the Thaw Wrestling", What: "the wrestling", Kind: "wrestling", Season: 0, Day: 7, Hour: 10, Fee: 3, Max: 8, MaxGold: 20, Venue: "ring", Where: "the Warden Post yard, in the ring",
		Rules:    "Bare hands only: no weapons, no magic. Put your opponent down or make them yield. A blow after the yield puts you out. Winners go through to the next round.",
		Eligible: "Anyone sixteen or older, villager or visitor, who isn't sick, hurt or under arrest.",
		orgRole:  RoleInnkeeper,
		prize: func(w *World) (ItemID, int, *Building) {
			b := w.BuildingByKind(BTavern)
			if b == nil {
				return INone, 0, nil
			}
			if n := b.Stock[IAle]; n > 0 {
				return IAle, min(4, n), b
			}
			return INone, 0, b
		}},
}

func tourneyDefOf(key string) *tourneyDef {
	for _, d := range tourneyDefs {
		if d.Key == key {
			return d
		}
	}
	return nil
}

const (
	tAnnounce  = 7 // days ahead
	tMatchMins = 25.0
	tCallWait  = 30.0
	tPause     = 6.0
)

// Tourney is one year's competition.
type Tourney struct {
	Key        string
	Year       int
	Day        int // dayIndex of the event
	Entrants   []int
	Out        []int    `json:",omitempty"` // withdrawn, disqualified or hurt out of it
	OutWhy     []string `json:",omitempty"`
	Matches    []*TMatch
	Fees       int
	Sponsor    string
	Gold       int // from the organiser's own purse
	Prize      ItemID
	PrizeN     int
	PrizeFrom  string
	State      int // 0 announced, 1 under way, 2 done, 3 called off
	Champion   int
	ChampName  string
	Runner     string
	Cur        int         // the match being fought (index+1; 0 none)
	CalledAt   float64     // when it was called
	FightAt    float64     // when it began (0: not yet)
	NextAt     float64     // not before this, the next call
	Visitors   []int       `json:",omitempty"` // travelling fighters who came for it
	Lent       bool        `json:",omitempty"` // a practice sword lent to you
	PrevWeap   ItemID      `json:",omitempty"`
	Guild      string      `json:",omitempty"` // a realm guild holding it this year (guild_tourneys.go)
	LentOff    bool        `json:",omitempty"` // a shield lent for the shove (shove.go)
	PrevOff    ItemID      `json:",omitempty"` // and what you had in your off hand
	Recruit    bool        `json:",omitempty"` // the champion has been offered a place
	Ev         int         `json:",omitempty"` // the news of the win, for who's heard
	Admin      bool        `json:",omitempty"` // set up or changed through SIN
	OrgID      int         `json:",omitempty"` // the organiser, when it's you
	Fee        int         `json:",omitempty"` // entry, if set when it was announced
	Own        bool        `json:",omitempty"` // a one-off someone organised, not the yearly one
	Bets       []*Wager    `json:",omitempty"` // the book (tourney_money.go)
	Hat        int         `json:",omitempty"` // what the hat's gathered, for the purse
	HatFrom    map[int]int `json:",omitempty"`
	HatRound   bool        `json:",omitempty"`
	Shots      int         `json:",omitempty"` // arrows loosed in the turn at the butts (tourney_archery.go)
	Pts        float64     `json:",omitempty"` // and what they've scored
	LentBow    bool        `json:",omitempty"`
	LentArrows int         `json:",omitempty"`
	Marshal    int         `json:",omitempty"` // engaged to keep the ring, for a wage (tourney_money.go)
	Council    int         `json:",omitempty"` // put into the purse from the village chest
}

// fee: what it costs to enter.
func (t *Tourney) fee() int {
	if t.Fee > 0 || t.Own {
		return t.Fee
	}
	return t.def().Fee
}

// TMatch is one bout in the bracket.
type TMatch struct {
	Round int
	A, B  int // 0: a bye
	Win   int
	How   string
	Done  bool
	Hits  [2]int
	Score float64 `json:",omitempty"` // a judged entry's marks (0..100)
	What  string  `json:",omitempty"` // what was shown
}

type tourneyRing struct {
	key   string
	ring  *Object
	posts []*Object
}

func (t *Tourney) def() *tourneyDef { return tourneyDefOf(t.Key) }

func init() {
	Items[IPracticeSword] = &ItemDef{Name: "Practice sword", Cat: CatWeapon, Price: 6, Desc: "A wooden sword for the training yard and the Bouts. It stings, but it won't cut.",
		Weapon: &Weapon{Dmg: 5, Reach: 28, Speed: 1.1, Knock: 80, Held: HWoodSword, Style: "Sword"}}
	finishItems(IPracticeSword)
	Recipes = append(Recipes, Recipe{IPracticeSword, 1, StHand, map[ItemID]int{IWood: 2}, 3})
	handTools[IPracticeSword] = []ItemID{IScraper, IDagger, IOldKnife}
	handCat[IPracticeSword] = "Primitive tools"
}

func (t *Tourney) entered(id int) bool { return hasInt(t.Entrants, id) }

func (t *Tourney) isOut(id int) bool { return hasInt(t.Out, id) }

func (t *Tourney) outWhy(id int) string {
	for i, x := range t.Out {
		if x == id && i < len(t.OutWhy) {
			return t.OutWhy[i]
		}
	}
	return ""
}

func (t *Tourney) setOut(id int, why string) {
	if t.isOut(id) {
		return
	}
	t.Out = append(t.Out, id)
	t.OutWhy = append(t.OutWhy, why)
}

func (t *Tourney) match() *TMatch {
	if t.Cur <= 0 || t.Cur > len(t.Matches) {
		return nil
	}
	return t.Matches[t.Cur-1]
}

// eventDay: the day of a competition in the calendar year of day.
func (d *tourneyDef) eventDay(day int) int {
	return (day/DaysPerYear)*DaysPerYear + d.Season*DaysPerSeason + d.Day - 1
}

// tourneyFor: the record of a competition on a day.
func (w *World) tourneyFor(key string, day int) *Tourney {
	for _, t := range w.Tourneys {
		if t.Key == key && t.Day == day {
			return t
		}
	}
	return nil
}

// tourneyToday: today's competition, if there is one.
func (w *World) tourneyToday() *Tourney {
	for _, t := range w.Tourneys {
		if t.Day == w.dayIndex() && t.State != 3 {
			return t
		}
	}
	return nil
}

// openTourneys: announced and still to come (or today's, before the draw).
func (w *World) openTourneys() []*Tourney {
	var out []*Tourney
	for _, t := range w.Tourneys {
		if t.State == 0 && t.Day >= w.dayIndex() {
			out = append(out, t)
		}
	}
	return out
}

// tourneyOn: under way right now, or the yard filling up for it.
func (w *World) tourneyOn() bool {
	t := w.tourneyToday()
	return t != nil && (t.State == 1 || t.State == 0 && w.Hour() >= t.def().Hour-1.5)
}

func (w *World) livingFree(a *Actor) bool {
	return a != nil && a.NPC != nil && !a.Removed && !a.NPC.Dead && !a.NPC.Jailed && a.NPC.Away == ""
}

// tourneyOrganiser: the Captain for the Bouts, Marta for the wrestling, or
// whoever stands in.
func (w *World) tourneyOrganiser(d *tourneyDef) *Actor {
	if d.Key == "duel" {
		if k := w.archiveKeeper(); w.livingFree(k) {
			return k // the Archive holds it, whoever keeps it now
		}
	}
	if d.Key == "bouts" {
		if c := w.taxCollector(); w.livingFree(c) {
			return c
		}
	}
	for _, a := range w.Actors {
		if w.livingFree(a) && a.NPC.Role == d.orgRole && a.Kind == KNPC {
			return a
		}
	}
	return w.festJudge()
}

// ---------------------------------------------------------------------------
// The calendar: announcing, registering, visitors coming and going

// tourneyDay runs each morning.
func (w *World) tourneyDay() {
	day := w.dayIndex()
	for _, d := range tourneyDefs {
		ev := d.eventDay(day)
		if ev < day {
			ev += DaysPerYear
		}
		if ev-day <= tAnnounce && w.tourneyFor(d.Key, ev) == nil {
			w.announceTourney(d, ev)
		}
	}
	w.patronsDay() // a villager of means putting on their own (patrons.go)
	for _, t := range w.Tourneys {
		switch {
		case t.State == 0 && t.Day > day:
			w.registerNPCs(t, t.Day-day)
		case t.State == 0 && t.Day == day:
			w.registerNPCs(t, 0)
			w.withdrawUnfit(t)
		}
		for _, id := range t.Visitors {
			a := w.actorByID(id)
			if a == nil || a.NPC == nil || a.NPC.Dead {
				continue
			}
			switch {
			case day == t.Day-1 && a.NPC.Away != "" && t.State == 0:
				w.fighterArrives(a)
			case day > t.Day && a.NPC.Away == "" && !a.Removed && !w.planned(a) && !(a.NPC.Injured && w.travellersCot(a) != nil):
				w.fighterLeaves(a)
			}
		}
	}
	w.ensureChampionsBoard()
	// keep the records, but not every bout of every year
	for _, t := range w.Tourneys {
		if t.State >= 2 && t.Day < day-DaysPerYear {
			t.Matches = nil
		}
	}
}

// announceTourney: the organiser puts the purse up and the word goes out.
func (w *World) announceTourney(d *tourneyDef, day int) {
	t := &Tourney{Key: d.Key, Year: StartYear + day/DaysPerYear, Day: day, Fee: d.Fee}
	w.Tourneys = append(w.Tourneys, t)
	org := w.tourneyOrganiser(d)
	if f := w.guildAnnounce(t, d); f != nil {
		org = f // a guild holds it this year, its factor running it (guild_tourneys.go)
		t.Sponsor = f.Name
	} else if org != nil {
		t.Sponsor = org.Name
		t.Gold = min(d.MaxGold, org.Coins/2)
		org.Coins -= t.Gold
	}
	if id, n, b := d.prize(w); id != INone && b != nil {
		b.Stock[id] -= n
		t.Prize, t.PrizeN = id, n
		t.PrizeFrom = b.Name
	}
	when := fmt.Sprintf("the %d%s of %s", d.Day, ordinal(d.Day), MonthNames[d.Season])
	notice := fmt.Sprintf("%s: %s at %s, %s from %s. %s %s%s",
		capFirst(d.Name), strings.ToUpper(d.Kind[:1])+d.Kind[1:], d.Where, when, clockWord(d.Hour), w.prizeLine(t), fmt.Sprintf("Entry %d pennies; register with %s or here.", t.fee(), firstNameOr(org, "the organiser")), t.guildLine())
	w.PostNotice(notice)
	// a travelling fighter writes to say they're coming
	if d.Judged == "" {
		if v := w.visitingFighter(t); v != nil {
			t.Visitors = append(t.Visitors, v.ID)
			t.Entrants = append(t.Entrants, v.ID)
			t.Fees += t.fee()
			if w.dayIndex() >= t.Day-1 {
				w.fighterArrives(v)
			}
		}
	}
	w.registerNPCs(t, day-w.dayIndex())
	w.inviteToTourney(t, org)
}

func clockWord(h float64) string {
	return fmt.Sprintf("%d o'clock", int(h))
}

// prizeLine: what's in the purse.
func (w *World) prizeLine(t *Tourney) string {
	s := fmt.Sprintf("Purse %d gold (the entry fees and %d from %s)", t.Gold+t.Fees+t.Hat, t.Gold, firstNameOr(w.tOrg(t), "the organiser"))
	if t.Gold == 0 {
		s = fmt.Sprintf("Purse %d gold (the entry fees)", t.Fees+t.Hat)
	}
	if t.Hat > 0 {
		s += fmt.Sprintf(", with %d from the hat", t.Hat)
	}
	if t.Council > 0 {
		s += fmt.Sprintf(" and %d from the council", t.Council)
	}
	if t.Council > 0 {
		s += fmt.Sprintf(" and %d from the council", t.Council)
	}
	if t.Prize != INone {
		s += fmt.Sprintf(", and %s from %s", countName(t.Prize, t.PrizeN), t.PrizeFrom)
	}
	return s + "."
}

// inviteToTourney: a letter for a fighter the organiser has heard of.
func (w *World) inviteToTourney(t *Tourney, org *Actor) {
	p := w.Player
	if p == nil || p.P == nil || org == nil || t.entered(p.ID) {
		return
	}
	d := t.def()
	why := ""
	for _, old := range w.Tourneys {
		if old.Champion == p.ID && old.Key == t.Key {
			why = "As last year's champion, you'd be expected to defend it."
		}
	}
	if why == "" {
		if m := org.NPC.RecallAbout(p.ID, MemDuelLost); m != nil || w.ValorOf(p) >= 60 || p.P.Rank > 0 {
			why = "I've seen what you can do. You'd give them a contest."
		}
	}
	if why == "" {
		return
	}
	w.sendLetter(Mail{From: org.Name, Sign: firstName(org.Name), Subject: capFirst(d.Name), Day: w.dayIndex(),
		Body: fmt.Sprintf("%s is on the %d%s of %s, from %s in the yard. %s Entry is %d pennies; come and see me to put your name down.", capFirst(d.Name), d.Day, ordinal(d.Day), MonthNames[d.Season], clockWord(d.Hour), why, t.fee())})
}

// eligible: "" if a can enter, else why not.
func (w *World) eligible(t *Tourney, a *Actor) string {
	if a.P != nil {
		if a.P.Dead {
			return "dead"
		}
		if boardTourney(t) {
			if w.AgeOf(a) > 0 && w.AgeOf(a) < 8 {
				return "You have to be eight to sit at the table."
			}
			return "" // a game at a table: any age, hurt or not
		}
		if w.AgeOf(a) > 0 && w.AgeOf(a) < 16 {
			return "You have to be sixteen to enter."
		}
		if duelTourney(t) && !w.gifted(a) {
			return "You'll need a gift for the weave to stand between the stones."
		}
		if t.def().Judged == "forms" && !w.hasForms(a) {
			return "You'll need a fighting style learnt well enough to show its forms."
		}
		switch t.def().Judged {
		case "music":
			if a.Inv.Count(ILute) == 0 && a.Inv.Count(IFlute) == 0 {
				return "You'll need an instrument: a lute, or a flute you've made."
			}
		case "dance":
			known := false
			for k := range w.dancesOf(a) {
				known = known || knows(w.dancesOf(a), k)
			}
			if !known {
				return "You don't know a dance well enough yet. Watch one danced, or ask to be taught."
			}
		}
		return ""
	}
	n := a.NPC
	if boardTourney(t) && n != nil && a.Kind == KNPC && !n.Dead && !(a.Removed && n.Away == "") {
		switch {
		case n.Age < 8:
			return "too young"
		case n.Jailed:
			return "under arrest"
		case n.Sick != nil && n.Sick.bedridden():
			return "unwell"
		}
		return "" // the hurt can still throw sticks
	}
	switch {
	case n == nil || a.Kind != KNPC || n.Dead || a.Removed && n.Away == "":
		return "gone"
	case isChild(a) || n.Age < 16:
		return "too young"
	case n.Jailed:
		return "under arrest"
	case n.Sick != nil && n.Sick.bedridden(), n.Injured:
		return "unwell"
	case duelTourney(t) && !w.gifted(a):
		return "no gift for the weave"
	case t.def().Judged == "forms" && !w.hasForms(a):
		return "no style to show"
	}
	return ""
}

// fightWill: how much someone wants a place in it.
func (w *World) fightWill(t *Tourney, a *Actor) float64 {
	if t.def().Judged != "" {
		return w.judgedWill(t, a)
	}
	if boardTourney(t) {
		return w.gameWill(a)
	}
	if duelTourney(t) {
		return w.duelWill(a)
	}
	n := a.NPC
	tr := n.Tr
	s := 0.15 + 0.45*tr.Brave + 0.15*tr.Temper + 0.1*tr.Social
	if n.Role == RoleWarden {
		s += 0.25
	}
	if n.Role == RoleSmith || n.Role == RoleWoodcutter || n.Role == RoleFarmer {
		s += 0.1
	}
	if t.Key == "staff" && (n.Role == RoleWoodcutter || n.Role == RoleFarmer) {
		s += 0.15 // a staff's an old friend to those who walk the fields
	}
	if shoveTourney(t) {
		s += 0.6 * (w.shoveStrength(a) - 0.6) // the strong fancy their chances
	}
	if tiltTourney(t) {
		if w.ownHorse(a) != nil {
			s += 0.25 // a horse of their own to ride
		}
		if n.Role == RoleFarmer {
			s += 0.1
		}
		if n.Role == RoleSmith || n.Role == RoleWoodcutter {
			s -= 0.1
		}
	}
	if st := w.activeStyle(a); st != nil {
		s += 0.25
	}
	if n.Age > 50 {
		s -= 0.4
	}
	if n.Age > 60 {
		s -= 0.6
	}
	for _, old := range w.Tourneys {
		if old.Key == t.Key && old.State == 2 && old.Year == t.Year-1 && old.entered(a.ID) {
			s += 0.25 // back for another go
		}
	}
	switch n.Role {
	case RoleInnkeeper, RoleCook, RolePriest, RoleElder, RoleHerbalist:
		s -= 0.5 // somebody has to mind things, and patch them up
	}
	return s
}

// registerNPCs: the villagers who want a place put their names down, a few
// at a time as the day approaches; daysLeft is how far off it is.
func (w *World) registerNPCs(t *Tourney, daysLeft int) {
	d := t.def()
	org := w.tOrg(t)
	want := d.Max - 1 // one place kept back for a late name
	if daysLeft <= 0 {
		want = d.Max
	}
	type cand struct {
		a *Actor
		s float64
	}
	var cs []cand
	for _, a := range w.Actors {
		if a == org || a.NPC == nil || a.NPC.Away != "" || a.Removed || t.entered(a.ID) || w.eligible(t, a) != "" || a.NPC.Companion || a.NPC.Role == RoleTraveller {
			continue
		}
		// (by name, so that who fancies their chances doesn't hang on the order
		// the world numbered everyone in)
		s := w.fightWill(t, a) + 0.3*hash01(fmt.Sprintf("%s%d:%s", t.Key, t.Year, a.Name))
		if s < 0.75 {
			continue
		}
		// a few each day, not all at once
		if daysLeft > 0 && hash01(fmt.Sprintf("reg%s%d:%s:%d", t.Key, t.Year, a.Name, daysLeft)) < 0.45 {
			continue
		}
		cs = append(cs, cand{a, s})
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].s > cs[j].s || cs[i].s == cs[j].s && cs[i].a.ID < cs[j].a.ID })
	wardens := 0
	for _, id := range t.Entrants {
		if a := w.actorByID(id); a != nil && a.NPC != nil && a.NPC.Role == RoleWarden {
			wardens++
		}
	}
	for _, c := range cs {
		if len(t.Entrants) >= want {
			break
		}
		if c.a.NPC.Role == RoleWarden {
			if wardens >= 2 {
				continue // the watch can't all be in the ring
			}
			wardens++
		}
		t.Entrants = append(t.Entrants, c.a.ID)
		t.Fees += t.fee()
		c.a.Coins = max(0, c.a.Coins-t.fee())
	}
}

// withdrawUnfit: on the morning, anyone who can't fight is out.
func (w *World) withdrawUnfit(t *Tourney) {
	for _, id := range t.Entrants {
		a := w.actorByID(id)
		if a == nil || t.isOut(id) || a == w.Player {
			continue
		}
		if why := w.eligible(t, a); why != "" {
			t.setOut(id, "withdrew ("+why+")")
		}
	}
}

// Register: the player puts their name down.
func (w *World) Register(t *Tourney) string {
	p := w.Player
	d := t.def()
	switch {
	case t.OrgID == p.ID:
		return "You're running it; you can't enter it as well."
	case t.State != 0:
		return "It's too late to enter now."
	case t.entered(p.ID) && !t.isOut(p.ID):
		return "Your name's already down."
	case t.entered(p.ID):
		return "You withdrew. You can't come back in now."
	}
	if why := w.eligible(t, p); why != "" {
		return why
	}
	live := 0
	for _, id := range t.Entrants {
		if !t.isOut(id) {
			live++
		}
	}
	if live >= d.Max {
		return fmt.Sprintf("Sorry, all %d places are taken this year.", d.Max)
	}
	if p.Coins < t.fee() {
		return fmt.Sprintf("Entry is %d pennies. Come back when you have them.", t.fee())
	}
	p.Coins -= t.fee()
	t.Fees += t.fee()
	t.Entrants = append(t.Entrants, p.ID)
	return fmt.Sprintf("Your name goes down for %s, %d pennies paid. Be in the yard by %s on the day.", d.Name, t.fee(), clockWord(d.Hour))
}

// Withdraw: the player takes their name off. The fee comes back if it's
// before the day.
func (w *World) WithdrawFrom(t *Tourney) string {
	p := w.Player
	if !t.entered(p.ID) || t.isOut(p.ID) {
		return "You're not entered."
	}
	if t.State >= 2 {
		return "It's over."
	}
	t.setOut(p.ID, "withdrew")
	if w.dayIndex() < t.Day {
		p.Coins += t.fee()
		t.Fees -= t.fee()
		for i, id := range t.Entrants {
			if id == p.ID {
				t.Entrants = append(t.Entrants[:i], t.Entrants[i+1:]...)
				break
			}
		}
		t.Out, t.OutWhy = t.Out[:len(t.Out)-1], t.OutWhy[:len(t.OutWhy)-1]
		return fmt.Sprintf("Your name comes off the list and your %d pennies come back.", t.fee())
	}
	if m := t.match(); m != nil && (m.A == p.ID || m.B == p.ID) && !m.Done {
		o := m.B
		if o == p.ID {
			o = m.A
		}
		w.finishMatch(t, m, o, p.ID, "withdrawal")
	}
	return "You withdraw. The fee stays in the purse."
}

// ---------------------------------------------------------------------------
// Travelling fighters

var fighterTitles = []string{"Prizefighter", "Knight-errant", "Sword-for-hire", "Wrestler", "Master-at-arms"}

// visitingFighter: someone from elsewhere who comes for it: last year's
// visitor if they're coming back, or a new face.
func (w *World) visitingFighter(t *Tourney) *Actor {
	if w.Realm == nil {
		return nil
	}
	r := e.NewRand(w.Seed ^ uint64(t.Day*977+len(t.Key)))
	for _, id := range w.Fighters {
		a := w.actorByID(id)
		if a == nil || a.NPC == nil || a.NPC.Dead || a.NPC.Away == "" || w.AgeOf(a) > 52 {
			continue
		}
		if a.NPC.Retired != "" {
			continue // they've another life now
		}
		if r.Chance(0.6) {
			return a
		}
	}
	if len(w.Fighters) >= 4 || !r.Chance(0.7) {
		return nil
	}
	var towns []*Settlement
	for _, s := range w.Realm.Settlements {
		if !s.Home && !s.Abandoned && (s.Kind == "town" || s.Kind == "city") {
			towns = append(towns, s)
		}
	}
	if len(towns) == 0 {
		return nil
	}
	from := towns[r.Intn(len(towns))]
	race := Human
	skins := RaceSkins(race)
	l := Look{Race: race, Build: 2 + r.Intn(2), Height: 1 + r.Intn(2), Skin: skins[r.Intn(len(skins))], Hair: r.Intn(int(NumHair)),
		HairC: HairColors[r.Intn(len(HairColors))], Eye: EyeColors[r.Intn(len(EyeColors))], Top: []int{TopJerkin, TopVest, TopTunic}[r.Intn(3)],
		C1: ClothColors[r.Intn(len(ClothColors))], C2: ClothColors[r.Intn(len(ClothColors))], Pants: 0x3a3028, Boots: 0x2a2020}
	sur := surnames[r.Intn(len(surnames))]
	name := w.freeName(func() string { return givenNames[r.Intn(len(givenNames))] + " " + sur })
	age := 22 + r.Intn(16)
	// their own dice, so the world's go on as they were
	main := w.Rng
	w.Rng = r
	a := w.SpawnPerson(PersonSpec{Name: name, Look: l, Role: RoleTraveller, Born: w.dayIndex() - age*DaysPerYear, Surname: sur, Map: w.Over, X: 0, Y: 0})
	w.Rng = main
	n := a.NPC
	n.Title = fighterTitles[r.Intn(len(fighterTitles))]
	n.Tr.Brave = 0.6 + 0.4*r.Float()
	n.Sched = []Block{{0, 24, ActLeisure}}
	a.MaxHP = float64(90 + r.Intn(40))
	a.HP = a.MaxHP
	a.Valor = 90 + float64(r.Intn(120))
	a.Coins = 20 + r.Intn(30)
	why := []string{"fights wherever there's a purse", "is saving for a farm of their own", "wants a name that'll be remembered", "learned in a knightly household and left it", "was a caravan guard until the road got dull"}[r.Intn(5)]
	n.Bio = fmt.Sprintf("A %s from %s who %s.", strings.ToLower(n.Title), from.Name, why)
	n.Ambition = "win a great tournament"
	// they don't know anyone here yet
	for _, b := range w.Actors {
		if b.NPC != nil && b != a {
			delete(n.Rel, b.ID)
			delete(b.NPC.Rel, a.ID)
		}
	}
	n.Away, a.Removed = from.Name, true
	w.Fighters = append(w.Fighters, a.ID)
	return a
}

// fighterArrives: up the east road the day before, to lodge at the Kettle.
func (w *World) fighterArrives(a *Actor) {
	n := a.NPC
	n.Away, a.Removed = "", false
	a.Map = w.Over
	a.X, a.Y = tileCenter(OverW-2, 45)
	a.HP = a.MaxHP
	for i := range n.Needs {
		n.Needs[i] = 70
	}
	n.Act = nil
	w.SetActivity(a, nil)
	w.PostNotice(fmt.Sprintf("Day %d: %s, a %s from %s, has come for %s and is lodging at the Gilded Kettle.", w.Day(), a.Name, strings.ToLower(n.Title), w.homeTown(a), w.nextTourneyName()))
}

func (w *World) homeTown(a *Actor) string {
	if i := strings.Index(a.NPC.Bio, " from "); i >= 0 {
		rest := a.NPC.Bio[i+6:]
		if j := strings.Index(rest, " who "); j >= 0 {
			return rest[:j]
		}
	}
	return "away"
}

func (w *World) nextTourneyName() string {
	for _, t := range w.Tourneys {
		if t.State <= 1 && t.Day >= w.dayIndex() {
			return t.def().Name
		}
	}
	return "the tournament"
}

// fighterLeaves: home again, with their winnings or without.
func (w *World) fighterLeaves(a *Actor) {
	n := a.NPC
	if n.Act != nil && n.Act.Label == "on the road" {
		return
	}
	home := w.homeTown(a)
	x, y := tileCenter(OverW-1, 45)
	act := newAct(ActTravel, "on the road", goTo(w.Over, x, y), fxS(func(w *World, a *Actor) bool {
		a.NPC.Away, a.Removed = home, true
		return true
	}))
	act.Interruptible = false
	n.Act = act
	w.SetActivity(a, act)
}

// ---------------------------------------------------------------------------
// The day

// ringCentre: the middle of the ring, in the Warden Post yard.
func ringCentre() (float64, float64) { return tileCenter(88, 46) }

// tOrg: who's running it.
func (w *World) tOrg(t *Tourney) *Actor {
	if t.OrgID != 0 {
		return w.actorByID(t.OrgID)
	}
	return w.ByName[t.Sponsor]
}

func (w *World) ringSpot(side int) (float64, float64) {
	cx, cy := ringCentre()
	return cx + float64(side*2-1)*1.6*TS, cy
}

func ringArt() *Art {
	m := e.NewImage(112, 66)
	m.FillEllipse(0, 0, 112, 66, e.Hex(0xc8a868))
	m.FillEllipse(6, 4, 100, 58, e.Hex(0xd8bc80))
	for i := 0; i < 90; i++ {
		x, y := (i*37)%104+4, (i*53)%58+4
		m.Set(x, y, e.Hex(0xb89858))
	}
	return single(m, 56, 33)
}

func stakeArt() *Art {
	m := e.NewImage(6, 22)
	m.FillRect(2, 2, 3, 20, e.Hex(0x7a5232))
	m.FillRect(1, 2, 5, 3, e.Hex(0xb83c3c))
	m.Outline(cOutline)
	return single(m, 3, 21)
}

func (w *World) ringUp(t *Tourney) {
	if w.tring != nil && w.tring.key == t.Key {
		return
	}
	w.ringDown()
	if t.def().Venue != "ring" {
		w.tableUp(t)
		return
	}
	r := &tourneyRing{key: t.Key}
	o := w.put(w.Over, OProp, 88, 45, 0, 0, ringArt())
	o.Flat = true
	o.Name = "The ring"
	r.ring = o
	for _, c := range [][2]int{{85, 44}, {91, 44}, {85, 48}, {91, 48}} {
		if w.objAtTile(w.Over, c[0], c[1]) != nil {
			continue
		}
		s := w.put(w.Over, OProp, c[0], c[1], 0, 0, stakeArt())
		s.Name = "Ring stake"
		r.posts = append(r.posts, s)
	}
	w.tring = r
}

func (w *World) ringDown() {
	if w.tring == nil {
		return
	}
	if w.tring.ring != nil {
		w.RemoveObject(w.tring.ring)
	}
	for _, s := range w.tring.posts {
		w.RemoveObject(s)
	}
	w.tring = nil
}

// tourneyTick runs each game minute.
func (w *World) tourneyTick() {
	t := w.tourneyToday()
	h := w.Hour()
	if t == nil {
		if w.tring != nil {
			w.ringDown()
		}
		w.raceStringHome()
		return
	}
	d := t.def()
	switch t.State {
	case 0:
		if h >= d.Hour-0.5 {
			if w.tring == nil {
				w.keepOrganiser(t)
			}
			w.ringUp(t)
		}
		if h >= d.Hour {
			if t.OrgID != 0 && t.OrgID == w.Player.ID && !w.openedByYou(t) {
				return
			}
			w.drawBracket(t)
		}
	case 1:
		w.ringUp(t)
		if org := w.tOrg(t); org != nil && (org.Sleeping || org.NPC != nil && org.NPC.Act == nil) {
			w.keepOrganiser(t) // dozed off, or wandered: back to it
		}
		w.passTheHat(t)
		w.runMatches(t)
	case 2:
		if h >= d.Hour+8 {
			w.ringDown()
		}
	}
}

// keepOrganiser: the organiser is up and at their post for their own
// contest (even one who'd dozed off, or a visitor sleeping off the road).
func (w *World) keepOrganiser(t *Tourney) {
	org := w.tOrg(t)
	if !w.livingFree(org) || org.Cb.Spar != nil {
		return
	}
	if org.Sleeping || org.Seat != nil {
		w.StandUp(org)
		org.Sleeping = false
	}
	if act := w.planTourney(org); act != nil {
		w.SetActivity(org, act)
	}
}

// liveEntrants: those still in it, in registration order.
func (t *Tourney) liveEntrants() []int {
	var out []int
	for _, id := range t.Entrants {
		if !t.isOut(id) {
			out = append(out, id)
		}
	}
	return out
}

// drawBracket: lots are drawn and the first round is set.
func (w *World) drawBracket(t *Tourney) {
	w.withdrawUnfit(t)
	p := w.Player
	if t.entered(p.ID) && !t.isOut(p.ID) && w.eligible(t, p) != "" {
		t.setOut(p.ID, "withdrew")
	}
	in := t.liveEntrants()
	org := w.tOrg(t)
	if len(in) < 2 {
		w.callOff(t, "Not enough fighters came forward.")
		return
	}
	w.engageMarshal(t) // and the council's coin for the purse (tourney_money.go)
	w.councilPurse(t)
	sort.Slice(in, func(i, j int) bool {
		return hash01(fmt.Sprintf("lot%d:%d", t.Day, in[i])) < hash01(fmt.Sprintf("lot%d:%d", t.Day, in[j]))
	})
	if d := t.def(); d.Judged != "" {
		for _, id := range in {
			t.Matches = append(t.Matches, &TMatch{Round: 1, A: id})
		}
		t.State = 1
		t.NextAt = w.Clock + 2
		if org != nil && meleeTourney(t) {
			org.Say(fmt.Sprintf("Lots are drawn! %d for %s: I'll call the sides at the ring.", len(in), d.Name), 5)
		} else if org != nil {
			org.Say(fmt.Sprintf("Lots are drawn! %d entries for %s. Each in turn, please, and I'll give my marks.", len(in), d.Name), 5)
		}
		for _, id := range in {
			if a := w.actorByID(id); a != nil && a.NPC != nil && !a.Sleeping {
				if act := w.planTourney(a); act != nil {
					w.SetActivity(a, act)
				}
			}
		}
		return
	}
	size := 2
	for size < len(in) {
		size *= 2
	}
	slots := make([]int, size)
	// byes are spread so no two byes meet
	k := 0
	byes := size - len(in)
	for i := 0; i < size/2; i++ {
		slots[2*i] = in[k]
		k++
		if byes > 0 {
			byes--
			continue
		}
		slots[2*i+1] = in[k]
		k++
	}
	for i := 0; i < size; i += 2 {
		m := &TMatch{Round: 1, A: slots[i], B: slots[i+1]}
		if m.B == 0 {
			m.Win, m.How, m.Done = m.A, "bye", true
		}
		t.Matches = append(t.Matches, m)
	}
	t.State = 1
	t.NextAt = w.Clock + 2
	// the organiser and the fighters are fetched to the yard
	if org != nil && org.NPC != nil && org.Cb.Spar == nil {
		if act := w.planTourney(org); act != nil {
			w.SetActivity(org, act)
		}
	}
	for _, id := range in {
		if a := w.actorByID(id); a != nil && a.NPC != nil && !a.Sleeping && a.Cb.Spar == nil {
			if act := w.planTourney(a); act != nil {
				w.SetActivity(a, act)
			}
		}
	}
	if org != nil {
		org.Say(fmt.Sprintf("Lots are drawn! %d fighters for %s. First to yield or go down loses. Clean fights, all of you!", len(in), t.def().Name), 5)
	}
	if t.entered(p.ID) && !t.isOut(p.ID) {
		w.Toast(fmt.Sprintf("%s has begun. Stay near the ring until you're called.", capFirst(t.def().Name)), 0xffe060)
	}
}

// callOff: not this year. Fees and the purse go back.
func (w *World) callOff(t *Tourney, why string) {
	t.State = 3
	d := t.def()
	w.refundBets(t)
	w.refundHat(t)
	if t.Council > 0 && w.Pol != nil {
		w.Pol.Chest += t.Council // back to the chest
		t.Council = 0
	}
	for _, id := range t.Entrants {
		if a := w.actorByID(id); a != nil {
			a.Coins += t.fee()
		}
	}
	t.Fees = 0
	if org := w.tOrg(t); org != nil {
		org.Coins += t.Gold
		org.Say(why+" No "+d.What+" this year. Your pennies back, everyone.", 4)
	}
	t.Gold = 0
	if t.Prize != INone {
		for _, b := range w.Buildings {
			if b.Name == t.PrizeFrom && b.Stock != nil {
				b.Stock[t.Prize] += t.PrizeN
			}
		}
		t.Prize = INone
	}
	w.PostNotice(fmt.Sprintf("Day %d: %s called off. %s", w.Day(), capFirst(d.Name), why))
	w.endTilt(t) // anyone at the lists down from the saddle (tilt.go)
	if t.Lent && w.Player.P != nil {
		w.returnPracticeSword(t) // and anything lent goes back
	}
	w.ringDown()
}

// runMatches: call, fight, decide, next.
func (w *World) runMatches(t *Tourney) {
	if raceTourney(t) {
		w.runRace(t) // all at once, round the course (horserace.go)
		return
	}
	if vigilTourney(t) {
		w.runVigil(t) // all at once, out on the common (vigil.go)
		return
	}
	if meleeTourney(t) {
		w.runMelee(t) // all at once, two sides in the ring (melee.go)
		return
	}
	if t.def().Judged != "" {
		w.runJudged(t)
		return
	}
	m := t.match()
	if m == nil {
		if w.Clock < t.NextAt {
			return
		}
		next := -1
		for i, x := range t.Matches {
			if !x.Done {
				next = i
				break
			}
		}
		if next < 0 {
			w.nextRound(t)
			return
		}
		t.Cur = next + 1
		w.callMatch(t, t.Matches[next])
		return
	}
	if boardTourney(t) {
		w.runBoardMatch(t, m)
		return
	}
	if tiltTourney(t) {
		w.runTiltMatch(t, m) // at the lists (tilt.go)
		return
	}
	if shoveTourney(t) {
		w.runShoveMatch(t, m) // in the chalk circle (shove.go)
		return
	}
	if duelTourney(t) {
		w.runDuelMatch(t, m)
		return
	}
	a, b := w.actorByID(m.A), w.actorByID(m.B)
	if t.FightAt == 0 {
		// waiting for both to take the ring
		for i, x := range []*Actor{a, b} {
			o := []*Actor{b, a}[i]
			if x == nil || w.eligible(t, x) != "" || x.KO {
				w.finishMatch(t, m, o.ID, x.ID, "walkover")
				return
			}
		}
		ready := true
		for side, x := range []*Actor{a, b} {
			sx, sy := w.ringSpot(side)
			if x.Map != w.Over || dist(x.X, x.Y, sx, sy) > 2*TS {
				ready = false
			}
		}
		if ready {
			w.startBout(t, m)
			return
		}
		// anyone who's wandered off from the call is sent again
		for side, x := range []*Actor{a, b} {
			if x.NPC != nil && (x.NPC.Act == nil || x.NPC.Act.Label != "taking the ring") {
				w.toRing(t, x, side)
			}
		}
		if w.Clock-t.CalledAt > tCallWait {
			// whoever's not there forfeits
			for side, x := range []*Actor{a, b} {
				sx, sy := w.ringSpot(side)
				if x.Map != w.Over || dist(x.X, x.Y, sx, sy) > 2*TS {
					o := []*Actor{b, a}[side]
					t.setOut(x.ID, "didn't answer the call")
					w.finishMatch(t, m, o.ID, x.ID, "walkover")
					return
				}
			}
		}
		return
	}
	// a bout broken off (a reload) is fought again from the call
	if a.Cb.Spar != b || b.Cb.Spar != a {
		t.FightAt, t.CalledAt = 0, w.Clock
		w.callMatch(t, m)
		return
	}
	// stepping out of the ring forfeits it
	cx, cy := ringCentre()
	for i, x := range []*Actor{a, b} {
		if x.Map != w.Over || dist(x.X, x.Y, cx, cy) > 7*TS {
			o := []*Actor{b, a}[i]
			t.setOut(x.ID, "left the ring")
			w.finishMatch(t, m, o.ID, x.ID, "forfeit")
			return
		}
	}
	if w.Clock-t.FightAt > tMatchMins {
		// time: given on points
		fa, fb := a.HP/a.MaxHP, b.HP/b.MaxHP
		if fa >= fb {
			w.finishMatch(t, m, a.ID, b.ID, "on points")
		} else {
			w.finishMatch(t, m, b.ID, a.ID, "on points")
		}
	}
}

// nextRound: the winners pair off, or there's a champion.
func (w *World) nextRound(t *Tourney) {
	round := 0
	for _, m := range t.Matches {
		round = max(round, m.Round)
	}
	var wins []int
	for _, m := range t.Matches {
		if m.Round == round && m.Win != 0 {
			wins = append(wins, m.Win)
		}
	}
	// a winner who's withdrawn hurt since doesn't go through
	var still []int
	for _, id := range wins {
		if !t.isOut(id) {
			still = append(still, id)
		}
	}
	switch {
	case len(still) == 0:
		w.callOff(t, "Nobody was left standing.")
		return
	case len(still) == 1:
		w.crownChampion(t, still[0])
		return
	}
	for i := 0; i < len(still); i += 2 {
		m := &TMatch{Round: round + 1, A: still[i]}
		if i+1 < len(still) {
			m.B = still[i+1]
		} else {
			m.Win, m.How, m.Done = m.A, "bye", true
		}
		t.Matches = append(t.Matches, m)
	}
}

func roundName(t *Tourney, m *TMatch) string {
	n := 0
	for _, x := range t.Matches {
		if x.Round == m.Round {
			n++
		}
	}
	switch n {
	case 1:
		return "the final"
	case 2:
		return "the semi-final"
	}
	return fmt.Sprintf("round %d", m.Round)
}

// callMatch: the organiser calls the next pair to the ring.
func (w *World) callMatch(t *Tourney, m *TMatch) {
	t.CalledAt, t.FightAt = w.Clock, 0
	a, b := w.actorByID(m.A), w.actorByID(m.B)
	org := w.tOrg(t)
	if a == nil || b == nil {
		return
	}
	if org != nil {
		place := "To the ring!"
		if boardTourney(t) {
			place = "To the table!"
		}
		if duelTourney(t) {
			place = "To the stones!"
		}
		if tiltTourney(t) {
			place = "To the lists!"
		}
		org.Say(fmt.Sprintf("Next, %s: %s against %s! %s", roundName(t, m), firstName(a.Name), firstName(b.Name), place), 4)
	}
	for i, x := range t.Matches {
		if x == m {
			w.villagersBet(t, i)
		}
	}
	p := w.Player
	for side, x := range []*Actor{a, b} {
		if tiltTourney(t) {
			if x == p {
				w.Toast(fmt.Sprintf("You're called to the lists for %s against %s. Mount at the %s end, on the %s side of the barrier.", roundName(t, m), firstName([]*Actor{b, a}[side].Name), []string{"west", "east"}[side], []string{"north", "south"}[side]), 0xffe060)
			} else if x.NPC != nil {
				w.toLists(t, x, side)
			}
			continue
		}
		if duelTourney(t) {
			if x == p {
				w.Toast(fmt.Sprintf("You're called to the ward stones in the square for %s against %s. Stand at the %s stone.", roundName(t, m), firstName([]*Actor{b, a}[side].Name), []string{"west", "east"}[side]), 0xffe060)
			} else if x.NPC != nil {
				w.toDuel(t, x, side)
			}
			continue
		}
		if boardTourney(t) {
			if x == p {
				w.Toast(fmt.Sprintf("You're called to the Wendrun table at the Kettle for %s against %s.", roundName(t, m), firstName([]*Actor{b, a}[side].Name)), 0xffe060)
			} else if x.NPC != nil {
				w.toTable(t, x)
			}
			continue
		}
		if x == p {
			w.Toast(fmt.Sprintf("You're called to the ring for %s against %s. Stand on the %s side.", roundName(t, m), firstName([]*Actor{b, a}[side].Name), []string{"west", "east"}[side]), 0xffe060)
			continue
		}
		if x.NPC != nil {
			w.toRing(t, x, side)
		}
	}
}

// toRing: an NPC fighter answers the call.
func (w *World) toRing(t *Tourney, x *Actor, side int) {
	if x.Seat != nil || x.Sleeping {
		w.StandUp(x)
		x.Sleeping = false // a night-watch fighter is woken for their bout
	}
	sx, sy := w.ringSpot(side)
	cx, cy := ringCentre()
	act := newAct(ActFestival, "taking the ring", runTo(w.Over, sx, sy), &Step{Kind: SFace, X: cx, Y: cy}, use(AnIdle, boutHeld(t), 60, nil))
	act.Interruptible = false
	act.Until = w.Clock + 60
	x.NPC.Act = act
	w.SetActivity(x, act)
}

func boutHeld(t *Tourney) Held {
	if t != nil && t.Key == "wrestling" {
		return HFists
	}
	if t != nil && t.Key == "staff" {
		return HStaff
	}
	if t != nil && t.Key == "shove" {
		return HNone // hands behind the shield
	}
	return HWoodSword
}

// startBout: both in the ring. Fight!
func (w *World) startBout(t *Tourney, m *TMatch) {
	a, b := w.actorByID(m.A), w.actorByID(m.B)
	t.FightAt = w.Clock
	p := w.Player
	for _, x := range []*Actor{a, b} {
		x.HP = math.Max(x.HP, x.MaxHP*0.8) // a breather and a drink of water between bouts
	}
	a.Cb.Spar, b.Cb.Spar = b, a
	if x := []*Actor{a, b}; x[0] == p || x[1] == p {
		if t.Key == "bouts" && p.P.Weapon != IPracticeSword {
			if !t.Lent {
				t.Lent, t.PrevWeap = true, p.P.Weapon
				if p.Inv.Count(IPracticeSword) == 0 {
					p.Inv.Add(IPracticeSword, 1)
				}
			}
			p.P.Weapon = IPracticeSword
			w.Toast("You're handed a wooden practice sword.", 0xe0d0a0)
		}
		if t.Key == "staff" && p.P.Weapon != IQuarterstaff {
			if !t.Lent {
				t.Lent, t.PrevWeap = true, p.P.Weapon
				if p.Inv.Count(IQuarterstaff) == 0 {
					p.Inv.Add(IQuarterstaff, 1)
				}
			}
			p.P.Weapon = IQuarterstaff
			w.Toast("You're handed a quarterstaff.", 0xe0d0a0)
		}
		if t.Key == "wrestling" && p.P.Weapon != INone {
			if !t.Lent {
				t.Lent, t.PrevWeap = true, p.P.Weapon
			}
			p.P.Weapon = INone
			w.Toast("Weapons down: bare hands only.", 0xe0d0a0)
		}
		w.RefreshLook(p)
		w.Toast("Fight! Yield from the Actions menu if you must.", 0xffd060)
	}
	for i, x := range []*Actor{a, b} {
		if x.NPC != nil {
			w.SetActivity(x, w.planBout(t, x, []*Actor{b, a}[i]))
		}
	}
	if org := w.tOrg(t); org != nil {
		org.Say(pickAmb(w, "Fight!", "Begin!", "Go!"), 2)
	}
}

// planBout: square up, strike, guard, strike.
func (w *World) planBout(t *Tourney, a, foe *Actor) *Activity {
	held := boutHeld(t)
	reach := 30.0
	if held == HFists {
		reach = 24
	}
	if held == HStaff {
		reach = 38
	}
	act := newAct(ActRespond, "fighting in "+t.def().What)
	act.Target = foe
	act.Interruptible = false
	act.Loop = func(w *World, a *Actor) []*Step {
		if a.Cb.Spar != foe {
			return nil
		}
		return []*Step{{Kind: SFollow, Who: foe, Dur: tMatchMins + 10, Fx: func(w *World, a *Actor) bool {
			if dist(a.X, a.Y, foe.X, foe.Y) < reach+6 {
				w.boutStrike(t, a, foe)
			}
			return true
		}}, use(AnBlock, held, 0.4+0.6*w.amb().Float(), nil)}
	}
	act.Until = w.Clock + tMatchMins + 10
	return act
}

// boutPower: how hard someone hits, by their valour.
func (w *World) boutPower(a *Actor) float64 {
	return math.Max(0.6, math.Min(4, math.Sqrt(w.ValorOf(a))/6))
}

// boutStrike: an NPC's blow in the ring.
func (w *World) boutStrike(t *Tourney, a, foe *Actor) {
	if a.AnimLock > 0 || a.Cb.Spar != foe {
		return
	}
	held := boutHeld(t)
	a.FaceToward(foe.X, foe.Y)
	a.PlayAnim(AnAttack, held, 0.3)
	a.AnimLock = 0.35
	dx, dy := foe.X-a.X, foe.Y-a.Y
	l := math.Hypot(dx, dy) + 0.01
	if !w.amb().Chance(0.65) {
		return // missed, or turned aside
	}
	dmg := (2 + 2.5*w.boutPower(a)) * w.npcStyleStrike(a)
	if held == HFists {
		dmg *= 0.85
	}
	if m := t.match(); m != nil {
		if m.A == a.ID {
			m.Hits[0]++
		} else {
			m.Hits[1]++
		}
	}
	if foe == w.Player {
		w.Damage(a, foe, dmg, dx/l, dy/l, 100, false)
		return
	}
	w.boutHit(a, foe, dmg, dx/l, dy/l)
}

// boutHit: a blow landing on an NPC in the ring, without the to-do of a
// real fight (no crime, no screen shake, no blood).
func (w *World) boutHit(src, t *Actor, dmg, dx, dy float64) {
	if d, done := w.npcDefend(src, t, dmg, dx, dy); done {
		return
	} else {
		dmg = d
	}
	t.HP -= dmg
	t.HurtT = 0.15
	t.Cb.KBX, t.Cb.KBY = dx*90, dy*90
	if p := w.Player; p != nil && p.Map == t.Map && dist(p.X, p.Y, t.X, t.Y) < 20*TS {
		w.Emit(t.Map, PDust, t.X, t.Y-10, 6, 4, 0xd8c8a0)
		w.Sound("hit", t)
	}
	if t.HP <= 0 {
		t.HP = 1
		w.endSpar(src, t)
		return
	}
	if w.yields(t, src) {
		w.endSpar(src, t)
	}
}

// yields: does someone think it's worth going on? The brave and the
// hot-headed hold out longer; anyone well behind gives it up.
func (w *World) yields(t, src *Actor) bool {
	if t.NPC == nil || t.MaxHP <= 0 || src == nil {
		return false
	}
	f := t.HP / t.MaxHP
	of := src.HP / math.Max(1, src.MaxHP)
	th := 0.2 + 0.2*(1-t.NPC.Tr.Brave) - 0.08*t.NPC.Tr.Temper
	return f < 0.1 || f < th && f < of-0.1
}

// inBout: fighting in today's competition.
func (w *World) inBout(a *Actor) bool {
	t := w.tourneyToday()
	if t == nil || t.State != 1 || a.Cb.Spar == nil {
		return false
	}
	m := t.match()
	return m != nil && t.FightAt > 0 && (m.A == a.ID || m.B == a.ID)
}

// boutRules: the player's strike in the ring, checked. A real weapon, or
// a weapon at all in the wrestling, puts you out.
func (w *World) boutRules(a *Actor) bool {
	if a != w.Player || !w.inBout(a) {
		return true
	}
	t := w.tourneyToday()
	switch {
	case t.Key == "bouts" && a.P.Weapon != IPracticeSword:
		w.boutFoul(t, a, "struck with a real weapon")
		return false
	case t.Key == "staff" && a.P.Weapon != IQuarterstaff:
		w.boutFoul(t, a, "struck with something other than the staff")
		return false
	case t.Key == "wrestling" && a.P.Weapon != INone:
		w.boutFoul(t, a, "took a weapon into the wrestling")
		return false
	case t.Key == "shove":
		w.shoveFoul(a) // no striking in the shove (shove.go)
		return false
	}
	return true
}

// boutFoul: disqualified.
func (w *World) boutFoul(t *Tourney, a *Actor, why string) {
	m := t.match()
	if m == nil || m.Done {
		return
	}
	o := m.A
	if o == a.ID {
		o = m.B
	}
	t.setOut(a.ID, "disqualified: "+why)
	if org := w.tOrg(t); org != nil {
		org.Say(fmt.Sprintf("Stop! %s %s. Disqualified!", firstName(a.Name), why), 4)
	}
	w.finishMatch(t, m, o, a.ID, "disqualified")
}

// boutOver: the hook from the end of a spar. Returns false if this wasn't a
// tournament bout.
func (w *World) boutOver(winner, loser *Actor) bool {
	if w.meleeOver(winner, loser) {
		return true // out of the mêlée (melee.go)
	}
	t := w.tourneyToday()
	if t == nil || t.State != 1 {
		return false
	}
	m := t.match()
	if m == nil || m.Done || !(m.A == winner.ID && m.B == loser.ID || m.B == winner.ID && m.A == loser.ID) {
		return false
	}
	how := "yielded"
	if loser.HP <= 1 {
		how = "went down"
	}
	// a hot head may land one more after the yield
	if how == "yielded" && winner.NPC != nil && w.amb().Chance(0.1*winner.NPC.Tr.Temper) {
		w.boutHit(winner, loser, 3, 0, 0)
		winner.Say("Take that!", 2)
		w.boutFoul(t, winner, "struck after the yield")
		return true
	}
	w.finishMatch(t, m, winner.ID, loser.ID, how)
	return true
}

// finishMatch: the result, and everyone's reaction to it.
func (w *World) finishMatch(t *Tourney, m *TMatch, win, lose int, how string) {
	m.Win, m.How, m.Done = win, how, true
	w.settleBets(t, m, how)
	t.Cur, t.FightAt = 0, 0
	t.NextAt = w.Clock + tPause
	wa, la := w.actorByID(win), w.actorByID(lose)
	for _, x := range []*Actor{wa, la} {
		if x == nil {
			continue
		}
		x.Cb.Spar = nil
		if x.NPC != nil && x.NPC.Act != nil && (x.NPC.Act.Kind == ActRespond || x.NPC.Act.Label == "taking the ring") {
			x.NPC.Act.Done = true
			w.SetActivity(x, nil)
		}
	}
	if wa == nil || la == nil {
		return
	}
	if how == "bye" {
		return
	}
	org := w.tOrg(t)
	if org != nil {
		switch how {
		case "walkover", "withdrawal", "forfeit":
			org.Say(fmt.Sprintf("%s goes through. %s %s.", firstName(wa.Name), firstName(la.Name), map[string]string{"walkover": "didn't come to the ring", "withdrawal": "has withdrawn", "forfeit": "left the ring"}[how]), 4)
		case "disqualified":
		case "on points":
			org.Say(fmt.Sprintf("Time! On points... %s!", firstName(wa.Name)), 4)
		default:
			org.Say(fmt.Sprintf("%s %s! %s goes through!", firstName(la.Name), how, firstName(wa.Name)), 4)
		}
	}
	if how != "walkover" && how != "withdrawal" && how != "forfeit" && !boardTourney(t) {
		w.boutAftermath(t, wa, la, how)
	}
	if how != "disqualified" {
		t.setOut(lose, "lost "+roundName(t, m))
	}
	w.crowdReacts(t, wa, la, how)
}

// boutAftermath: hurts, handshakes and what the two think of each other.
func (w *World) boutAftermath(t *Tourney, wa, la *Actor, how string) {
	p := w.Player
	// a hard fall can mean a real hurt
	if how == "went down" && la.NPC != nil && hash01(fmt.Sprintf("hurt%d:%d:%d", t.Day, la.ID, wa.ID)) < 0.25 {
		la.NPC.Injured = true
		la.Say("Ah... my shoulder.", 3)
	}
	if wa.NPC != nil && wa.HP < wa.MaxHP*0.2 && hash01(fmt.Sprintf("hurtw%d:%d", t.Day, wa.ID)) < 0.35 {
		wa.NPC.Injured = true
		final := true
		for _, id := range t.liveEntrants() {
			if id != wa.ID && id != la.ID {
				final = false
			}
		}
		if final {
			// the last bout: they've won it all the same
			wa.Say("I've won it! Though something's gone in my knee.", 4)
		} else {
			t.setOut(wa.ID, "withdrew hurt")
			wa.Say("I've won it, and I can't go on. Something's gone in my knee.", 4)
		}
	}
	// what each makes of the other
	if wa.NPC != nil {
		r := wa.NPC.R(la.ID)
		r.Respect = math.Min(100, r.Respect+6)
		r.Fam = math.Min(100, r.Fam+8)
		if la == p {
			wa.NPC.Remember(w, MemDuelWon, p.ID, 0.4, "beat me in "+t.def().What)
		}
	}
	if la.NPC != nil {
		r := la.NPC.R(wa.ID)
		r.Fam = math.Min(100, r.Fam+8)
		if la.NPC.Tr.Temper > 0.7 && la.NPC.Tr.Cheer < 0.4 {
			r.Tag = "rival"
			r.Resent = math.Min(100, r.Resent+8)
			la.Say(pickAmb(w, "Next year. Next year, you're mine.", "Luck. Pure luck.", "Hmph."), 3)
		} else {
			r.Respect = math.Min(100, r.Respect+10)
			la.Say(pickAmb(w, "Well fought. You earned that.", "Good bout! Go and win it.", "Ha! You had me. Fair and square."), 3)
		}
		if la.NPC.Tr.Brave > 0.5 || la.NPC.Tr.Diligent > 0.6 {
			la.NPC.TrainUntil = w.dayIndex() + 8 // they'll be at the dummies
		}
		if la.NPC.Low < 0.3 {
			la.NPC.Low, la.NPC.LowWhy = 0.3, "lost in "+t.def().What
		}
		if wa == p {
			la.NPC.Remember(w, MemDuelLost, p.ID, 0.6, "beat me in "+t.def().What)
			la.NPC.R(p.ID).Respect = math.Min(100, la.NPC.R(p.ID).Respect+12)
			w.Grow(p, "vigor", 1.2, w.ValorOf(la))
			w.Grow(p, "resolve", 0.8, w.ValorOf(la))
		}
	}
	if la == p {
		w.Grow(p, "resolve", 0.5, w.ValorOf(wa))
	}
}

// crownChampion: the last one standing.
func (w *World) crownChampion(t *Tourney, id int) {
	d := t.def()
	t.State = 2
	t.Champion = id
	c := w.actorByID(id)
	if c == nil {
		return
	}
	t.ChampName = c.Name
	// the runner-up: who lost the final
	for _, m := range t.Matches {
		if m.Win == id && m.How != "bye" && t.def().Judged == "" {
			lose := m.A
			if lose == id {
				lose = m.B
			}
			if a := w.actorByID(lose); a != nil {
				t.Runner = a.Name
			}
		}
	}
	purse := t.Gold + t.Fees + t.Hat + t.Council
	t.Gold, t.Fees, t.Hat, t.Council = 0, 0, 0, 0
	w.payMarshal(t)
	runnerShare := 0
	if r := w.ByName[t.Runner]; r != nil && purse >= 6 {
		runnerShare = purse / 4
		r.Coins += runnerShare
	}
	c.Coins += purse - runnerShare
	if t.Prize != INone {
		c.Inv.Add(t.Prize, t.PrizeN)
	}
	title := fmt.Sprintf("Champion of %s, %d", d.Name, t.Year)
	org := w.tOrg(t)
	andPrize := ""
	if t.Prize != INone {
		andPrize = " and " + countName(t.Prize, t.PrizeN)
	}
	if org != nil {
		org.Say(fmt.Sprintf("Your champion: %s! The purse is yours, %d gold%s.", c.Name, purse-runnerShare, andPrize), 5)
	}
	text := fmt.Sprintf("%s won %s of %d.", c.Name, d.Name, t.Year)
	if t.Runner != "" {
		text = fmt.Sprintf("%s won %s of %d, beating %s in the final.", c.Name, d.Name, t.Year, t.Runner)
	}
	ev := w.festNews(c, text)
	t.Ev = ev.ID
	// everyone at the ring saw it
	_, cx, cy, _ := w.venue(t)
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == w.Over && dist(a.X, a.Y, cx, cy) < 12*TS {
			a.NPC.Knows[ev.ID] = true
		}
	}
	w.PostNotice(fmt.Sprintf("Day %d: %s", w.Day(), text))
	p := w.Player
	if c == p {
		p.P.Honours = append(p.P.Honours, title)
		w.AddFame(8)
		w.Toast(fmt.Sprintf("You've won %s! %d gold%s.", t.def().Name, purse-runnerShare, andPrize), 0xffe060)
		if hash01(fmt.Sprintf("fameinv%d", t.Day)) < 0.5 {
			w.inviteAbroad() // your name travels
		}
		if d.Key == "bouts" && p.P.Rank == 0 && org != nil {
			t.Recruit = true
			w.sendLetter(Mail{From: org.Name, Sign: firstName(org.Name), Subject: "A place in the Wardens", Day: w.dayIndex() + 1,
				Body: "I watched you in the ring. The Wardens could use someone who fights like that and keeps to the rules while they do it. If you want a place, come and see me at the Post."})
		}
	} else if c.NPC != nil {
		c.NPC.Fame += 5
		c.NPC.Bright, c.NPC.BrightWhy = math.Max(c.NPC.Bright, 0.7), fmt.Sprintf("I won %s! I still can't believe it.", d.What)
		c.Say(pickAmb(w, "I did it! I actually did it!", "Thank you, all of you!", "Ha! Next year, come and take it off me."), 4)
	}
	// the visitors and the regulars get a little famous
	if c.NPC != nil && c.NPC.Role == RoleTraveller {
		w.ChronicleKind(HGeneral, 2, fmt.Sprintf("%s, a %s from %s, came to Thistledown and won %s.", c.Name, strings.ToLower(c.NPC.Title), w.homeTown(c), d.Name), c.ID)
	}
	if t.Lent && p.P != nil {
		w.returnPracticeSword(t)
	}
	if t.Guild != "" {
		w.guildOffer(t, c) // the guild that held it offers its champion a place (guild_tourneys.go)
	}
}

// returnPracticeSword: the lent sword goes back, your own weapon comes out.
func (w *World) returnPracticeSword(t *Tourney) {
	p := w.Player
	if !t.Lent {
		return
	}
	t.Lent = false
	if t.Key == "bouts" && p.Inv.Count(IPracticeSword) > 0 {
		p.Inv.Take(IPracticeSword, 1)
	}
	if t.Key == "staff" && p.Inv.Count(IQuarterstaff) > 0 {
		p.Inv.Take(IQuarterstaff, 1)
	}
	if t.Key == "tilt" && p.Inv.Count(ITiltLance) > 0 {
		p.Inv.Take(ITiltLance, 1) // the Wardens' lance goes back (tilt.go)
	}
	if t.LentOff {
		t.LentOff = false // the forge's shield goes back (shove.go)
		if p.Inv.Count(IWoodShield) > 0 {
			p.Inv.Take(IWoodShield, 1)
		}
		p.P.Equip[SlotOff] = INone
		if t.PrevOff != INone && p.Inv.Count(t.PrevOff) > 0 {
			p.P.Equip[SlotOff] = t.PrevOff
		}
	}
	if t.PrevWeap != INone && p.Inv.Count(t.PrevWeap) > 0 {
		p.P.Weapon = t.PrevWeap
	} else if p.Inv.Count(p.P.Weapon) == 0 {
		p.P.Weapon = INone
	}
	w.RefreshLook(p)
}

// ---------------------------------------------------------------------------
// The crowd

// tourneyWatchWhy: why someone would come and watch (or "" for not).
func (w *World) tourneyWatchWhy(t *Tourney, a *Actor) string {
	n := a.NPC
	for _, id := range t.Entrants {
		if id == a.ID {
			return "fighting"
		}
		r := n.Rel[id]
		if r == nil {
			continue
		}
		if r.Family || n.Spouse == id || n.Parents[0] == id || n.Parents[1] == id || hasInt(n.Children, id) {
			return "family"
		}
		if r.Kin == "mentor" || r.Kin == "student" {
			return "teacher"
		}
		if r.Aff > 40 {
			return "friend"
		}
	}
	switch {
	case n.Role == RoleInnkeeper && t.def().Judged == "" && a != w.tOrg(t):
		return "book" // keeping the book at the ringside
	case n.Role == RoleElder:
		return "ruler"
	case isChild(a) && n.Tr.Brave+n.Tr.Curious > 0.7:
		return "child"
	case n.Tr.Pious > 0.7 && n.Tr.Brave < 0.3:
		return "disapproves"
	}
	if hash01(fmt.Sprintf("watch%d:%d", t.Day, a.ID)) < 0.15+0.35*n.Tr.Brave+0.2*n.Tr.Social {
		return "sport"
	}
	return ""
}

// spectatorSpots: tiles around the ring, nearest first.
func (w *World) spectatorSpots(t *Tourney) []pt {
	key := t.def().Venue
	if out, ok := w.tspots[key]; ok {
		return out
	}
	m, vx, vy, b := w.venue(t)
	cx, cy := int(vx)/TS, int(vy)/TS
	lo, hi := 3.2, 5.2
	if b != nil {
		lo, hi = 1.5, 6.5 // indoors, as close as the room allows
	}
	var out []pt
	for y := cy - 7; y <= cy+7; y++ {
		for x := cx - 9; x <= cx+9; x++ {
			dx, dy := float64(x-cx)/1.4, float64(y-cy)
			d := math.Hypot(dx, dy)
			if d < lo || d > hi || !m.Walkable(x, y) || w.objAtTile(m, x, y) != nil {
				continue
			}
			if bi := m.BldAt(x, y); b == nil && bi >= 0 || b != nil && bi != b.ID {
				continue
			}
			if key == "butts" && y >= 45 && y <= 47 && x >= 82 && x <= 94 {
				continue // the lane from the line to the butt is kept clear
			}
			if key == "lists" && y >= tiltRowN-1 && y <= tiltRowS+1 && x >= tiltWest-2 && x <= tiltEast+2 {
				continue // and the lists, where the horses run
			}
			out = append(out, pt{x, y})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		di := math.Hypot(float64(out[i].X-cx)/1.4, float64(out[i].Y-cy))
		dj := math.Hypot(float64(out[j].X-cx)/1.4, float64(out[j].Y-cy))
		return di < dj || di == dj && (out[i].Y < out[j].Y || out[i].Y == out[j].Y && out[i].X < out[j].X)
	})
	if w.tspots == nil {
		w.tspots = map[string][]pt{}
	}
	w.tspots[key] = out
	return out
}

// planTourney: on the day, the organiser runs it, the fighters wait their
// turn, and anyone with a reason comes to watch.
func (w *World) planTourney(a *Actor) *Activity {
	t := w.tourneyToday()
	if t == nil || !w.tourneyOn() || a.Sleeping {
		return nil
	}
	n := a.NPC
	vm, cx, cy, _ := w.venue(t)
	until := w.Clock + 40
	if t.Marshal == a.ID && t.State == 1 {
		return w.planMarshal(t, a)
	}
	if t.Marshal == a.ID && t.State == 1 {
		return w.planMarshal(t, a)
	}
	if a == w.tOrg(t) {
		x, y := w.judgeSpot(t)
		act := newAct(ActWork, "running "+t.def().What, goTo(vm, x, y), &Step{Kind: SFace, X: cx, Y: cy}, use(AnIdle, HNone, 40, nil))
		act.Interruptible = false
		act.Until = until
		return act
	}
	if a.Cb.Spar != nil || n.Injured {
		return nil
	}
	if n.Role == RoleBaker && !t.entered(a.ID) {
		if act := w.planPieBasket(t, a); act != nil {
			return act
		}
	}
	why := w.tourneyWatchWhy(t, a)
	if why == "" || why == "fighting" && t.isOut(a.ID) && w.amb().Chance(0.4) {
		return nil
	}
	if why == "sport" && n.BlockAt(w.Hour()) == ActWork && !w.IsRestDay() {
		return nil
	}
	if why == "disapproves" && t.def().Judged == "" {
		x, y := tileCenter(86, 52)
		return newAct(ActStroll, "passing the yard", goTo(w.Over, x, y), &Step{Kind: SFace, X: cx, Y: cy}, fxS(func(w *World, a *Actor) bool {
			a.Say(pickAmb(w, "Grown people hitting each other for coins. I don't hold with it.", "It's not right, fighting for sport.", "Somebody will get hurt, you mark my words."), 3.5)
			return true
		}), waitS(2))
	}
	if why == "disapproves" {
		why = "sport" // there's no harm in a contest of skill
	}
	spots := w.spectatorSpots(t)
	if len(spots) == 0 {
		return nil
	}
	taken := map[pt]bool{}
	for _, b := range w.Actors {
		if b != a && b.NPC != nil && b.NPC.Act != nil && (strings.HasPrefix(b.NPC.Act.Label, "watching ") || strings.HasPrefix(b.NPC.Act.Label, "waiting ") || strings.HasPrefix(b.NPC.Act.Label, "selling ")) {
			tx, ty := b.TileXY()
			taken[pt{tx, ty}] = true
		}
	}
	var s pt
	found := false
	for i, sp := range spots {
		k := (i + a.ID) % len(spots)
		if why == "fighting" || why == "family" {
			k = i // the best places for the fighters and their families
		}
		if !taken[spots[k]] {
			s, found = spots[k], true
			break
		}
		_ = sp
	}
	if !found {
		return nil
	}
	x, y := tileCenter(s.X, s.Y)
	label := "watching " + t.def().What
	if why == "fighting" && !t.isOut(a.ID) {
		label = "waiting to fight"
		if t.def().Judged != "" {
			label = "waiting for their turn"
		}
	}
	act := newAct(ActFestival, label, goTo(vm, x, y), &Step{Kind: SFace, X: cx, Y: cy},
		useTick(AnIdle, HNone, 40, func(w *World, a *Actor, dm float64) {
			w.spectatorTalk(t, a, why, dm)
		}, nil))
	act.Until = until
	return act
}

// spectatorTalk: a word now and then while a bout is on.
func (w *World) spectatorTalk(t *Tourney, a *Actor, why string, dm float64) {
	if t.def().Judged != "" {
		w.judgedTalk(t, a, why, dm)
		return
	}
	m := t.match()
	if m == nil || t.FightAt == 0 || a.BubbleT > 0 || !w.amb().Chance(dm*0.05) {
		return
	}
	fa, fb := w.actorByID(m.A), w.actorByID(m.B)
	if fa == nil || fb == nil {
		return
	}
	n := a.NPC
	side := fa
	if r := n.Rel[fb.ID]; r != nil && (n.Rel[fa.ID] == nil || r.Aff > n.Rel[fa.ID].Aff) {
		side = fb
	}
	switch why {
	case "family":
		a.Say(pickAmb(w, "Come on, "+firstName(side.Name)+"! Keep your guard up!", "Careful, love!", "Oh, I can't watch. Is "+n.prn()+" all right?"), 2.5)
	case "teacher":
		a.Say(pickAmb(w, "Feet, "+firstName(side.Name)+"! Mind your feet!", "That's it. Just like we practised.", "Too eager. Wait for the opening."), 2.5)
	case "friend":
		a.Say(pickAmb(w, "Go on, "+firstName(side.Name)+"!", "You've got this, "+firstName(side.Name)+"!"), 2.5)
	case "child":
		a.Say(pickAmb(w, "Whoa! Did you see that?", "Hit 'em! Hit 'em!", "When I'm big I'll do that."), 2.5)
	case "ruler":
		a.Say(pickAmb(w, "Hm. Good form, that one.", "The valley's got some fighters, I'll say that."), 2.5)
	case "book":
		a.Say(pickAmb(w, "Book's closed on this one. Next bout, get your pennies in early.", "Ooh, that's going to cost me.", "Steady on. I've money riding on the long odds."), 2.5)
	default:
		a.Say(pickAmb(w, "My money's on "+firstName(side.Name)+".", "Ooh! That'll leave a mark.", "Go on!", "Wooden swords, but they still sting."), 2.5)
	}
}

func (n *NPC) prn() string {
	switch n.Pron {
	case "she", "they":
		return n.Pron
	}
	return "he"
}

// crowdReacts: everyone watching takes the result their own way.
func (w *World) crowdReacts(t *Tourney, wa, la *Actor, how string) {
	_, cx, cy, _ := w.venue(t)
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a == wa || a == la || a.Map != w.Over || a.Sleeping || dist(a.X, a.Y, cx, cy) > 9*TS {
			continue
		}
		why := w.tourneyWatchWhy(t, a)
		rw, rl := n.Rel[wa.ID], n.Rel[la.ID]
		kinW := rw != nil && (rw.Family || n.Parents[0] == wa.ID || n.Parents[1] == wa.ID || hasInt(n.Children, wa.ID) || n.Spouse == wa.ID)
		kinL := rl != nil && (rl.Family || n.Parents[0] == la.ID || n.Parents[1] == la.ID || hasInt(n.Children, la.ID) || n.Spouse == la.ID)
		line := ""
		switch {
		case how == "disqualified":
			line = pickAmb(w, "Boo! Shame!", "That's not how it's done!", "Out! Quite right!")
		case kinW:
			line = pickAmb(w, "That's my "+kinWord(n, wa)+"!", "Yes! YES! Well done, "+firstName(wa.Name)+"!")
		case kinL && how == "went down":
			line = "Are you hurt? " + firstName(la.Name) + ", are you hurt?"
			n.Uneasy = math.Max(n.Uneasy, 0.3)
			n.UneasyWhy = firstName(la.Name) + " took a fall in the ring"
		case kinL:
			line = pickAmb(w, "You did well, "+firstName(la.Name)+". Truly.", "There's always next year, love.")
		case why == "teacher":
			if rw != nil && (rw.Kin == "student") {
				line = "Good. Clean technique. We'll keep at it."
			} else {
				line = "Dropped the guard on the third exchange. We'll work on that."
			}
		case why == "ruler" && t.Champion == 0 && how == "went down":
			line = "That " + firstName(wa.Name) + " could serve the valley one day."
		case why == "child":
			line = pickAmb(w, "I'm going to be a fighter!", "Did you see? Did you SEE?")
			if n.Ambition == "" || hash01(fmt.Sprintf("insp%d:%d", t.Day, a.ID)) < 0.3 {
				n.Ambition = "fight in " + t.def().What + " one day"
			}
		case how == "went down" && n.Tr.Brave < 0.3:
			line = "Oh! That was a hard fall..."
			if hash01(fmt.Sprintf("leave%d:%d:%d", t.Day, a.ID, la.ID)) < 0.4 && n.Act != nil && strings.HasPrefix(n.Act.Label, "watching ") {
				n.Act.Done = true // seen enough
			}
		case rw != nil && rw.Aff > 30:
			line = pickAmb(w, "Well fought, "+firstName(wa.Name)+"!", "Bravo!")
		case rl != nil && rl.Resent > 30:
			line = "Ha! Serves " + firstName(la.Name) + " right."
		default:
			if w.amb().Chance(0.5) {
				line = pickAmb(w, "Well fought!", "Bravo!", "*claps*", "Good bout, both of you!")
			}
		}
		if line != "" && w.amb().Chance(0.8) {
			a.Say(line, 3)
			if strings.Contains(line, "claps") || strings.HasPrefix(line, "Bravo") || strings.HasPrefix(line, "Well fought") {
				a.PlayAnim(AnClap, HNone, 1)
			}
		}
	}
}

func kinWord(n *NPC, a *Actor) string {
	if hasInt(n.Children, a.ID) {
		return map[string]string{"she": "girl", "he": "boy"}[a.NPC.prnOr()] + ""
	}
	if n.Spouse == a.ID {
		return map[string]string{"she": "wife", "he": "husband"}[a.NPC.prnOr()]
	}
	return "family"
}

func (n *NPC) prnOr() string {
	if n == nil {
		return "they"
	}
	return n.Pron
}

// ---------------------------------------------------------------------------
// Before the day: practising together, supper together

// tourneyAhead: the competition someone's entered, coming up within days.
func (w *World) tourneyAhead(a *Actor, days int) *Tourney {
	for _, t := range w.Tourneys {
		if t.State == 0 && t.Day > w.dayIndex() && t.Day-w.dayIndex() <= days && t.entered(a.ID) && !t.isOut(a.ID) {
			return t
		}
	}
	return nil
}

// planTourneyPractice: an entrant at the yard, at the dummies or with
// another entrant who's there.
func (w *World) planTourneyPractice(a *Actor) *Activity {
	t := w.tourneyAhead(a, 3)
	if t == nil && (a.NPC.TrainUntil == 0 || w.dayIndex() > a.NPC.TrainUntil) {
		return nil
	}
	held := HWoodSword
	if t != nil && t.Key == "wrestling" {
		held = HFists
	}
	// a partner already practising?
	for _, b := range w.Actors {
		if b == a || b.NPC == nil || b.NPC.Act == nil || b.NPC.Act.Label != "practising at the yard" || b.Map != w.Over {
			continue
		}
		if t != nil && !t.entered(b.ID) {
			continue
		}
		return w.planPracticePair(a, b, held, t)
	}
	var dummy *Object
	for _, o := range w.Over.Objects {
		if o.Kind == ODummy && !o.Hidden && (dummy == nil || hash01(fmt.Sprintf("dm%d:%d", a.ID, o.TX)) > hash01(fmt.Sprintf("dm%d:%d", a.ID, dummy.TX))) {
			dummy = o
		}
	}
	if dummy == nil {
		return nil
	}
	act := newAct(ActLeisure, "practising at the yard", goObj(dummy, SpUse), useTick(AnAttack, held, 50, func(w *World, a *Actor, dm float64) {
		if w.amb().Chance(dm * 0.3) {
			a.PlayAnim(AnAttack, held, 0.3)
		}
	}, func(w *World, a *Actor) bool {
		if st := w.activeStyle(a); st != nil {
			w.practise(a, st.Key, 0.15)
		}
		return true
	}))
	act.Until = w.Clock + 60
	return act
}

// planPracticePair: two entrants working at it together: blows pulled,
// tips swapped, a friendship (or a rivalry) started.
func (w *World) planPracticePair(a, b *Actor, held Held, t *Tourney) *Activity {
	act := newAct(ActLeisure, "practising with "+firstName(b.Name), &Step{Kind: SFollow, Who: b, Dur: 20},
		useTick(AnBlock, held, 40, func(w *World, a *Actor, dm float64) {
			a.FaceToward(b.X, b.Y)
			if w.amb().Chance(dm * 0.25) {
				a.PlayAnim(AnAttack, held, 0.3)
			}
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.03) {
				a.Say(pickAmb(w, "Again. Slower this time.", "Watch my shoulder, not the sword.", "You drop your guard after you strike. See?", "Good! That's the one."), 2.5)
			}
		}, func(w *World, a *Actor) bool {
			r := a.NPC.R(b.ID)
			r.Fam = math.Min(100, r.Fam+6)
			r.Respect = math.Min(100, r.Respect+3)
			r.Aff = math.Min(100, r.Aff+2)
			// a technique passes between them
			if sa, sb := w.activeStyle(a), w.activeStyle(b); sb != nil {
				w.practise(a, sb.Key, 0.1)
			} else if sa != nil {
				w.practise(a, sa.Key, 0.1)
			}
			return true
		}))
	act.Until = w.Clock + 45
	return act
}

// tourneyEveSupper: the night before, the fighters eat together at the
// Kettle and size each other up.
func (w *World) tourneyEveSupper(a *Actor) *Activity {
	t := w.tourneyAhead(a, 1)
	h := w.Hour()
	if t == nil || h < 17 || h > 21 {
		return nil
	}
	act := w.planTavern(a, true)
	if act != nil {
		act.Label = "supper with the other fighters"
	}
	return act
}

// tourneyTalk: an entrant on the competition and the opposition.
func (w *World) tourneyTalk(npc *Actor) string {
	t := w.tourneyAhead(npc, tAnnounce)
	if t == nil {
		if tt := w.tourneyToday(); tt != nil && tt.entered(npc.ID) {
			t = tt
		}
	}
	if t == nil {
		return ""
	}
	if t.def().Judged != "" {
		_, what := w.npcEntry(t, npc)
		s := fmt.Sprintf("I'm entering %s, with %s. Wish me luck!", t.def().Name, what)
		if t.entered(w.Player.ID) && !t.isOut(w.Player.ID) {
			s += " You're in it too? Then may the best one win."
		}
		return s
	}
	var best *Actor
	bv := 0.0
	for _, id := range t.liveEntrants() {
		b := w.actorByID(id)
		if b == nil || b == npc || b == w.Player {
			continue
		}
		if v := w.ValorOf(b); v > bv {
			best, bv = b, v
		}
	}
	s := fmt.Sprintf("I'm in %s.", t.def().What)
	if best != nil {
		switch {
		case best.NPC != nil && best.NPC.Role == RoleTraveller:
			s += fmt.Sprintf(" There's a %s come from %s for it, %s.", strings.ToLower(best.NPC.Title), w.homeTown(best), firstName(best.Name))
			if best.NPC.Wins > 0 {
				s += fmt.Sprintf(" They say %s's won %d purses at grounds all over the realm.", best.NPC.prn(), best.NPC.Wins)
			} else {
				s += " Nobody knows much about them yet."
			}
		case npc.NPC.R(best.ID).Tag == "rival":
			s += fmt.Sprintf(" And if I meet %s, I'm not losing twice.", firstName(best.Name))
		default:
			s += fmt.Sprintf(" %s's the one to beat, I reckon. Strong, and quick with it.", firstName(best.Name))
		}
	}
	if t.entered(w.Player.ID) && !t.isOut(w.Player.ID) {
		s += " And you're entered! Maybe I'll see you in the ring."
	}
	return s
}

// ---------------------------------------------------------------------------
// The roll of champions

func championsBoardArt() *Art {
	m := e.NewImage(26, 34)
	m.FillRect(11, 18, 4, 16, e.Hex(0x6a4428))
	m.FillRect(1, 1, 24, 19, e.Hex(0x8a5a32))
	m.FillRect(3, 3, 20, 15, e.Hex(0xc8a060))
	for y := 5; y < 17; y += 3 {
		m.HLine(5, 20, y, e.Hex(0x6a4a22))
	}
	m.FillCircle(13, 2, 2, e.Hex(0xe0c050))
	m.Outline(cOutline)
	return single(m, 13, 33)
}

// ensureChampionsBoard: the board in the yard (old saves get one too).
func (w *World) ensureChampionsBoard() {
	m := w.Over
	if m == nil {
		return
	}
	for _, o := range m.Objects {
		if o.Kind == OProp && o.Name == "Roll of champions" {
			return
		}
	}
	for _, c := range [][2]int{{94, 45}, {95, 46}, {94, 47}, {82, 46}} {
		if m.Walkable(c[0], c[1]) && m.BldAt(c[0], c[1]) < 0 && w.objAtTile(m, c[0], c[1]) == nil {
			o := w.put(m, OProp, c[0], c[1], 1, 1, championsBoardArt())
			o.Name = "Roll of champions"
			o.addSpot(0, 18, DirUp, SpUse)
			w.tspots = nil // the board takes a tile
			return
		}
	}
}

// championRows: every year's champions, newest first.
func (w *World) championRows() []string {
	var out []string
	for i := len(w.Tourneys) - 1; i >= 0; i-- {
		t := w.Tourneys[i]
		d := t.def()
		switch t.State {
		case 2:
			s := fmt.Sprintf("%d  %s: %s", t.Year, capFirst(d.Name), t.ChampName)
			if t.Runner != "" {
				s += " (beat " + t.Runner + ")"
			}
			if t.Admin {
				s += " [SIN test]"
			}
			out = append(out, s)
		case 3:
			out = append(out, fmt.Sprintf("%d  %s: not held", t.Year, capFirst(d.Name)))
		}
	}
	return out
}

// ChampionsMenu: reading the roll in the yard.
type ChampionsMenu struct{ scroll int }

func (m *ChampionsMenu) Name() string { return "champions" }

func (m *ChampionsMenu) Update(g *Game) bool {
	in := g.In
	rows := g.W.championRows()
	if in.Pressed(e.ADown) && m.scroll < len(rows)-1 {
		m.scroll++
	}
	if in.Pressed(e.AUp) && m.scroll > 0 {
		m.scroll--
	}
	if in.Pressed(e.ACancel) || in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) || in.MouseClicked(0) {
		in.Consume(e.ACancel)
		in.Consume(e.AConfirm)
		in.Consume(e.AInteract)
		in.ConsumeMouse(0)
		return true
	}
	return false
}

func (m *ChampionsMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 130, 50, 380, 250)
	header(fb, 146, 58, "Roll of champions")
	rows := g.W.championRows()
	y := 84
	if len(rows) == 0 {
		fb.Text(146, y, "No names yet. The first will be carved after this year's competitions.", uiInk2, 1)
	}
	for i := m.scroll; i < len(rows) && y < 280; i++ {
		fb.Text(146, y, rows[i], uiInk, 1)
		y += 13
	}
	fb.Text(146, 286, "Up/Down to read on. Any key to step back.", uiInk2, 1)
}

// ---------------------------------------------------------------------------
// Registration: from the organiser or the notice board

type TourneyMenu struct {
	l   list
	sel int
	msg string
}

func (m *TourneyMenu) Name() string { return "tourney" }

func (m *TourneyMenu) tourneys(w *World) []*Tourney {
	var out []*Tourney
	for _, t := range w.Tourneys {
		if t.State <= 1 && t.Day >= w.dayIndex() {
			out = append(out, t)
		}
	}
	return out
}

func (m *TourneyMenu) Update(g *Game) bool {
	w := g.W
	ts := m.tourneys(w)
	if len(ts) == 0 {
		m.l.items = append(m.l.items[:0], "Organise your own", "Close")
		m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 150, 252, 200, 14, 4
		switch m.l.update(g) {
		case 0:
			g.UI.close(m)
			g.UI.open(&OrganiseMenu{})
		case 1, -2:
			return true
		}
		return false
	}
	if m.sel >= len(ts) {
		m.sel = 0
	}
	t := ts[m.sel]
	p := w.Player
	m.l.items = m.l.items[:0]
	in := t.entered(p.ID) && !t.isOut(p.ID)
	if in {
		m.l.items = append(m.l.items, "Withdraw")
	} else {
		m.l.items = append(m.l.items, fmt.Sprintf("Register (%d pennies)", t.fee()))
	}
	if len(ts) > 1 {
		m.l.items = append(m.l.items, "The other competition")
	}
	book := fightTourney(t) && t.State == 1
	if book {
		m.l.items = append(m.l.items, "The book and the hat")
	}
	m.l.items = append(m.l.items, "Organise your own")
	m.l.items = append(m.l.items, "Close")
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 150, 252, 200, 14, 4
	c := m.l.update(g)
	switch {
	case c == -2 || c == len(m.l.items)-1:
		return true
	case c == len(m.l.items)-2:
		g.UI.close(m)
		g.UI.open(&OrganiseMenu{})
		return false
	case c == 0 && t.OrgID == p.ID:
		m.msg = "You're running this one."
	case c == 0 && in:
		m.msg = w.WithdrawFrom(t)
	case c == 0:
		m.msg = w.Register(t)
	case c == 1 && len(ts) > 1:
		m.sel = (m.sel + 1) % len(ts)
		m.msg = ""
	case book && c == len(m.l.items)-3:
		g.UI.open(&WagerMenu{t: t})
	}
	return false
}

// tourneyInfo: what the notice says, and where things stand.
func (w *World) tourneyInfo(t *Tourney) []string {
	d := t.def()
	p := w.Player
	when := fmt.Sprintf("%d %s %d, from %s", d.Day, MonthNames[d.Season], t.Year, clockWord(d.Hour))
	if days := t.Day - w.dayIndex(); days == 0 {
		when += " (today)"
	} else if days == 1 {
		when += " (tomorrow)"
	} else {
		when += fmt.Sprintf(" (in %d days)", days)
	}
	org := "the organiser"
	if a := w.tOrg(t); a != nil {
		org = a.Name
	}
	status := fmt.Sprintf("%d of %d places taken.", len(t.liveEntrants()), d.Max)
	switch {
	case t.entered(p.ID) && !t.isOut(p.ID):
		status += " You're entered."
	case t.entered(p.ID):
		status += " You withdrew."
	}
	if t.State == 1 {
		status = "Under way."
		if t.entered(p.ID) && !t.isOut(p.ID) {
			status += " You're still in it."
		}
	}
	return append([]string{
		"When: " + when,
		"Where: " + d.Where,
		"Organiser: " + org,
		"Eligibility: " + d.Eligible,
		fmt.Sprintf("Entry: %d pennies", t.fee()),
		"Rules: " + d.Rules,
		"Prize: " + w.prizeLine(t),
		"Status: " + status + map[bool]string{true: " (set up through SIN)", false: ""}[t.Admin],
	}, w.moneyLines(t)...)
}

func (m *TourneyMenu) Draw(g *Game, fb *Img) {
	w := g.W
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 130, 30, 380, 300)
	ts := m.tourneys(w)
	if len(ts) == 0 {
		header(fb, 146, 38, "Competitions")
		fb.Text(146, 64, "Nothing announced just now. You could put one on yourself.", uiInk2, 1)
		m.l.draw(fb, uiInk)
		return
	}
	t := ts[m.sel%len(ts)]
	header(fb, 146, 38, capFirst(t.def().Name))
	y := 62
	for _, l := range w.tourneyInfo(t) {
		for _, ll := range e.Wrap(l, 350) {
			fb.Text(146, y, ll, uiInk, 1)
			y += 10
		}
		y += 2
	}
	if names := w.entrantNames(t); names != "" {
		for _, ll := range e.Wrap("Entered: "+names, 350) {
			fb.Text(146, y, ll, uiInk2, 1)
			y += 10
		}
	}
	m.l.draw(fb, uiInk)
	if m.msg != "" {
		for i, ll := range e.Wrap(m.msg, 350) {
			fb.Text(146, 310+i*10, ll, uiSel, 1)
		}
	}
}

func (w *World) entrantNames(t *Tourney) string {
	var s []string
	for _, id := range t.liveEntrants() {
		if a := w.actorByID(id); a != nil {
			if a == w.Player {
				s = append(s, "you")
			} else {
				s = append(s, a.Name)
			}
		}
	}
	return strings.Join(s, ", ")
}

// bracketLines: the slate by the ring.
func (w *World) bracketLines(t *Tourney) []string {
	var out []string
	name := func(id int) string {
		if id == 0 {
			return "(bye)"
		}
		if a := w.actorByID(id); a != nil {
			if a == w.Player {
				return "You"
			}
			return a.Name
		}
		return "?"
	}
	if t.def().Judged != "" {
		return w.judgedLines(t, name)
	}
	for i, m := range t.Matches {
		s := fmt.Sprintf("%s: %s v %s", capFirst(roundName(t, m)), name(m.A), name(m.B))
		switch {
		case m.Done && m.How == "bye":
			s = fmt.Sprintf("%s: %s (bye)", capFirst(roundName(t, m)), name(m.A))
		case m.Done:
			s += fmt.Sprintf(" - %s (%s)", name(m.Win), m.How)
		case t.Cur == i+1:
			s += " - fighting now"
		}
		out = append(out, s)
	}
	for i, id := range t.Out {
		if strings.HasPrefix(t.OutWhy[i], "withdrew") || strings.HasPrefix(t.OutWhy[i], "disq") || strings.HasPrefix(t.OutWhy[i], "didn't") {
			out = append(out, fmt.Sprintf("%s %s", name(id), t.OutWhy[i]))
		}
	}
	return out
}

func tourneyIndex(w *World, t *Tourney) int {
	i := 0
	for _, x := range w.Tourneys {
		if x.State <= 1 && x.Day >= w.dayIndex() {
			if x == t {
				return i
			}
			i++
		}
	}
	return 0
}

// tourneyAheadName: what an entrant would call it.
func (w *World) tourneyAheadName(a *Actor) string {
	if t := w.tourneyAhead(a, tAnnounce); t != nil {
		return t.def().What
	}
	if t := w.tourneyToday(); t != nil {
		return t.def().What
	}
	return "the competition"
}

// recruitOffer: the Captain's offer to a champion of the Bouts, until it's
// taken up.
func (w *World) recruitOffer(npc *Actor) bool {
	p := w.Player
	if p.P.Rank != 0 || npc != w.taxCollector() {
		return false
	}
	for _, t := range w.Tourneys {
		if t.Recruit && t.Champion == p.ID {
			return true
		}
	}
	return false
}

// YieldBout: the player gives it up.
func (w *World) YieldBout(p *Actor) string {
	o := p.Cb.Spar
	if o == nil {
		return "You're not in a bout."
	}
	w.endSpar(o, p)
	return "You lower your guard and yield."
}

// planPieBasket: the baker brings a basket of pies to the yard, and the
// crowd buys them.
func (w *World) planPieBasket(t *Tourney, a *Actor) *Activity {
	bak := w.BuildingByKind(BBakery)
	if bak == nil || bak.Stock[IPie] <= 0 {
		return nil
	}
	vm, cx, cy, vb := w.venue(t)
	if vb != nil {
		return nil // not indoors: the Kettle has its own kitchen
	}
	x, y := cx+5*TS, cy+4*TS
	if t.def().Venue == "ring" {
		x, y = tileCenter(93, 50)
	}
	act := newAct(ActWork, "selling pies at "+t.def().What, goTo(vm, x, y), &Step{Kind: SFace, X: cx, Y: cy},
		useTick(AnIdle, HBasket, 40, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.02) {
				a.Say(pickAmb(w, "Pies! Hot pies! Three pennies!", "Something to keep your strength up!", "Pies for the crowd!"), 2.5)
			}
			if !w.amb().Chance(dm*0.04) || bak.Stock[IPie] <= 0 {
				return
			}
			// someone nearby and peckish buys one
			for _, b := range w.Actors {
				n := b.NPC
				if n == nil || b == a || b.Map != a.Map || b.Coins < 3 || n.Needs[NHunger] > 70 || dist(b.X, b.Y, a.X, a.Y) > 7*TS || n.Act == nil || !strings.HasPrefix(n.Act.Label, "watching ") {
					continue
				}
				b.Coins -= 3
				a.Coins += 3
				bak.Stock[IPie]--
				n.Needs[NHunger] = math.Min(100, n.Needs[NHunger]+35)
				b.Say(pickAmb(w, "A pie, please, Hettie!", "One of those, thanks.", "Mm. Still warm."), 2)
				return
			}
		}, nil))
	act.Until = w.Clock + 40
	return act
}

// sellingPies: the baker's basket at the yard, for the player.
func (w *World) sellingPies(npc *Actor) bool {
	return npc.NPC != nil && npc.NPC.Act != nil && strings.HasPrefix(npc.NPC.Act.Label, "selling pies")
}

// BuyPie: three pennies, from the basket.
func (w *World) BuyPie(npc *Actor) string {
	p := w.Player
	bak := w.BuildingByKind(BBakery)
	if bak == nil || bak.Stock[IPie] <= 0 {
		return "That was the last of them, I'm afraid!"
	}
	if p.Coins < 3 {
		return "Three pennies, love. Come back when you've got them."
	}
	p.Coins -= 3
	npc.Coins += 3
	bak.Stock[IPie]--
	p.Inv.Add(IPie, 1)
	return "There you go. Still warm. Enjoy the fighting!"
}

// reigningChampion: the competition someone won within the year, if any.
func (w *World) reigningChampion(a *Actor) *Tourney {
	for i := len(w.Tourneys) - 1; i >= 0; i-- {
		t := w.Tourneys[i]
		if t.State == 2 && t.Champion == a.ID && t.Ev != 0 && w.dayIndex()-t.Day < DaysPerYear {
			return t
		}
	}
	return nil
}
