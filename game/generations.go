package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Lives after a life. When you die the world keeps everything as it is:
// your grave, your house, your family, your trade, your journals, the
// things you made, the offices you held, the places you founded, and what
// people say about you. You go on as someone else who lives here: a grown
// child, a grandchild, your husband or wife, a brother or sister, an old
// friend, anyone in the valley, a child born into one of its households
// (the first years pass first), or a newcomer. Or you come back after the
// years have gone by: a generation, a century, three, or a thousand.
//
// Whoever you become has their own life: their own memories and friends
// and family, the skills of the trade they've followed and the years
// they've lived, and their own gift (or none). Nothing you learned comes
// with you, except what's been written down or taught, and what's left
// lying about the world for them to find.
//
// Your estate goes where an estate goes: to a husband or wife living, or
// the eldest child, with the house, the land, the savings, the animals,
// the belongings and the journals; with no one to have it, the village
// takes the house and the Archive the books.
//
// And people go on remembering you, for a while. Those who knew you speak
// of you as you were; after them, folk tell the story as it's come down,
// and stories change in the telling. Kept alive by family in the valley, a
// book in the Archive or a great name, the story lasts; otherwise in the
// end no one knows who lies under the worn stone in the chapel yard.

// Legacy: a life that's ended, as the world keeps it.
type Legacy struct {
	Name     string
	ID       int
	Cause    string
	Died     int // day index
	Age      int
	Home     string   `json:",omitempty"`
	Spouse   string   `json:",omitempty"`
	Children []string `json:",omitempty"`
	Trade    string   `json:",omitempty"`
	Made     []string `json:",omitempty"`
	Offices  []string `json:",omitempty"`
	Founded  []string `json:",omitempty"`
	Fame     float64  `json:",omitempty"`
	Deeds    int      `json:",omitempty"`
	Heir     string   `json:",omitempty"` // who had the estate
	State    int      `json:",omitempty"` // 0 remembered, 1 half-remembered, 2 forgotten
	Legend   string   `json:",omitempty"` // the story as it's told now
	GraveX   int      `json:",omitempty"`
	GraveY   int      `json:",omitempty"`
}

// recordLegacy: what a life leaves, written down the day it ends.
func (w *World) recordLegacy() *Legacy {
	p := w.Player
	pd := p.P
	lg := &Legacy{Name: p.Name, ID: p.ID, Cause: pd.DeathCause, Died: w.dayIndex(), Age: int(pd.Age), GraveX: pd.GraveTX, GraveY: pd.GraveTY}
	for _, b := range w.Buildings {
		if b.Owner == p {
			lg.Home = b.Name
			if b.Title != "" {
				lg.Home = b.Title
			}
			break
		}
	}
	if sp := w.actorByID(pd.Spouse); sp != nil {
		lg.Spouse = sp.Name
	}
	for _, id := range pd.Children {
		if c := w.actorByID(id); c != nil {
			lg.Children = append(lg.Children, c.Name)
		}
	}
	if pd.Rank > 0 && pd.Rank < len(RankNames) {
		lg.Trade = RankNames[pd.Rank] + " of the Wardens"
	}
	for _, c := range w.creations() {
		if c.au().By == p.ID {
			lg.Made = append(lg.Made, c.au().Name)
		}
	}
	if vp := w.Pol; vp != nil {
		if vp.Elder == p.ID {
			lg.Offices = append(lg.Offices, "elder of "+w.homeName())
		}
		if hasInt(vp.Council, p.ID) {
			lg.Offices = append(lg.Offices, "councillor of "+w.homeName())
		}
	}
	if w.Realm != nil {
		for _, s := range w.Realm.Settlements {
			if s.PlayerFounded && s.Founder == p.Name {
				lg.Founded = append(lg.Founded, s.Name)
			}
		}
	}
	for _, f := range pd.Fame {
		lg.Fame += f
	}
	lg.Deeds = len(pd.Deeds)
	w.Legacies = append(w.Legacies, lg)
	return lg
}

// lastLegacy: the life just ended.
func (w *World) lastLegacy() *Legacy {
	if len(w.Legacies) == 0 {
		return nil
	}
	return w.Legacies[len(w.Legacies)-1]
}

// estate: what passes on.
type estate struct {
	heir    *Actor
	bank    int
	journal []int
	stakes  []int
}

// estateHeir: a husband or wife living, else the eldest living child.
func (w *World) estateHeir(old *Actor) *Actor {
	if sp := w.actorByID(old.P.Spouse); sp != nil && sp.NPC != nil && !sp.NPC.Dead && !sp.Removed {
		return sp
	}
	var best *Actor
	for _, id := range old.P.Children {
		c := w.actorByID(id)
		if c == nil || c.NPC == nil || c.NPC.Dead || c.Removed {
			continue
		}
		if best == nil || c.NPC.Born < best.NPC.Born {
			best = c
		}
	}
	return best
}

// settleEstate: the dead player's things go to their heir (the one named,
// or by custom), or to the village and the Archive.
func (w *World) settleEstate(old *Actor, heir *Actor) estate {
	es := estate{heir: heir}
	carryOn := heir != nil // you're going on as this heir: the shares stay on the road for you
	if heir == nil {
		heir = w.estateHeir(old)
		es.heir = heir
	}
	pd := old.P
	if heir == nil {
		for _, b := range w.Buildings {
			if b.Owner == old {
				b.Owner = nil // the village's now
				b.Title = ""
			}
		}
		w.heldJournals(old)
		w.journalsToArchive(old)
		shares := 0
		if ec := w.econ(); ec != nil {
			for _, id := range pd.Stakes {
				for _, run := range ec.Runs {
					if run.ID == id {
						shares += max(run.Return, run.Stake)
					}
				}
			}
		}
		pd.Stakes = nil
		if pd.Bank+old.Coins+shares > 0 {
			w.alms(pd.Bank + old.Coins + shares) // to the chapel's poor box
		}
		old.Coins, pd.Bank = 0, 0
		return es
	}
	if lg := w.lastLegacy(); lg != nil {
		lg.Heir = heir.Name
	}
	for _, b := range w.Buildings {
		if b.Owner == old {
			b.Owner = heir
		}
	}
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Owner == old {
				o.Owner = heir
			}
		}
	}
	for _, a := range w.Actors {
		if a.Horse != nil && a.Horse.Owner == old.ID {
			a.Horse.Owner = heir.ID
		}
		if a.Pet != nil && a.Pet.Owner == old.ID {
			a.Pet.Owner = heir.ID
		}
	}
	if w.Pol != nil {
		for _, pl := range w.Pol.Plots {
			if pl.Owner == old.ID {
				pl.Owner = heir.ID
			}
		}
	}
	w.heldJournals(old) // (the books first, while they're still in the pack)
	for _, id := range pd.Journals {
		if j := w.journalByID(id); j != nil {
			j.Holder = heir.ID
			es.journal = append(es.journal, id)
		}
	}
	pd.Journals = nil
	// shares in trade runs: the heir's now (paid out when they come back)
	es.stakes = pd.Stakes
	if ec := w.econ(); ec != nil {
		for _, id := range pd.Stakes {
			for _, run := range ec.Runs {
				switch {
				case run.ID != id:
				case run.Done:
					heir.Coins += run.Return // already back: paid to the heir
				case !carryOn:
					heir.Coins += run.Stake // bought out at what was put in
				}
			}
		}
	}
	pd.Stakes = nil
	for id, c := range old.Inv.Items {
		heir.Inv.Add(id, c)
	}
	old.Inv = NewInv()
	heir.Coins += old.Coins
	old.Coins = 0
	es.bank = pd.Bank
	pd.Bank = 0
	// offices don't pass: the moot chooses again
	if w.Pol != nil {
		if w.Pol.Elder == old.ID && len(w.Pol.Council) > 0 {
			w.Pol.Elder, w.Pol.Council = w.Pol.Council[0], w.Pol.Council[1:]
		}
		w.Pol.Council = removeInt(w.Pol.Council, old.ID)
		w.Pol.Standing = false
	}
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s's estate passed to %s.", old.Name, heir.Name), heir.ID)
	return es
}

// alms: money that goes to the chapel's poor box when there's no one to
// have it.
func (w *World) alms(n int) {
	w.Alms += n
}

// ---------------------------------------------------------------------------
// Whom you can become

type lifeChoice struct {
	Label string
	Who   []*Actor
	How   string
}

// livingOf: the living villagers among some IDs.
func (w *World) livingOf(ids []int) []*Actor {
	var out []*Actor
	for _, id := range ids {
		if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Away == "" && a.Kind == KNPC {
			out = append(out, a)
		}
	}
	return out
}

// playable: someone you could take up the life of (old enough to walk and
// talk; the youngest are born-and-raised by "be born" instead).
func (w *World) playable(a *Actor) bool {
	return a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Away == "" && a.Kind == KNPC &&
		a != w.Caravan && a != w.Pilgrim && w.AgeOf(a) >= 4 && a.Sheet != nil
}

// lifeChoices: the ways to go on, as the world stands.
func (w *World) lifeChoices() []lifeChoice {
	p := w.Player
	pd := p.P
	var out []lifeChoice
	seen := map[int]bool{}
	add := func(label, how string, l []*Actor) {
		var keep []*Actor
		for _, a := range l {
			if w.playable(a) && !seen[a.ID] {
				seen[a.ID] = true
				keep = append(keep, a)
			}
		}
		if len(keep) > 0 {
			sort.SliceStable(keep, func(i, j int) bool { return keep[i].NPC.Born < keep[j].NPC.Born })
			out = append(out, lifeChoice{label, keep, how})
		}
	}
	children := w.livingOf(pd.Children)
	add("Your children", "child", children)
	var desc []*Actor
	frontier := append([]int(nil), pd.Children...)
	for depth := 0; depth < 6 && len(frontier) > 0; depth++ {
		var next []int
		for _, id := range frontier {
			if c := w.actorByID(id); c != nil && c.NPC != nil {
				for _, g := range c.NPC.Children {
					next = append(next, g)
					if a := w.actorByID(g); a != nil {
						desc = append(desc, a)
					}
				}
			}
		}
		frontier = next
	}
	add("Your descendants", "descendant", desc)
	var fam []*Actor
	if sp := w.actorByID(pd.Spouse); sp != nil {
		fam = append(fam, sp)
	}
	fam = append(fam, w.livingOf(pd.Parents[:])...)
	for _, a := range w.Actors {
		if a.NPC == nil {
			continue
		}
		if r := a.NPC.Rel[p.ID]; r != nil && r.Family {
			fam = append(fam, a)
		}
		// brothers and sisters, by their parents
		for _, par := range pd.Parents {
			if par != 0 && (a.NPC.Parents[0] == par || a.NPC.Parents[1] == par) {
				fam = append(fam, a)
			}
		}
	}
	add("Your family", "family", fam)
	var friends []*Actor
	for _, a := range w.Actors {
		if a.NPC == nil {
			continue
		}
		if r := a.NPC.Rel[p.ID]; r != nil && (a.NPC.Companion || r.Aff >= 55 && r.Fam >= 40) {
			friends = append(friends, a)
		}
	}
	add("Your companions and close friends", "friend", friends)
	var anyone []*Actor
	for _, a := range w.Actors {
		anyone = append(anyone, a)
	}
	add("Anyone in the valley", "inhabitant", anyone)
	return out
}

// skillsOfLife: what someone knows from the trade they've followed and
// the years they've lived (none of yours comes with you).
func (w *World) skillsOfLife(a *Actor) map[string]float64 {
	n := a.NPC
	age := w.AgeOf(a)
	adult := adultAge(raceOf(a))
	years := math.Max(0, math.Min(1, (age-adult+4)/16))
	sk := map[string]float64{}
	set := func(k string, v float64) { sk[k] = math.Max(sk[k], v) }
	if age >= adult-4 {
		set("cooking", 12)
		set("farming", 6)
	}
	trade := map[Role]map[string]float64{
		RoleFarmer: {"farming": 45, "cooking": 18, "woodcraft": 10}, RoleFisher: {"fishing": 50, "cooking": 18},
		RoleWoodcutter: {"woodcraft": 45, "climbing": 15}, RoleSmith: {"smithing": 50, "smelting": 35},
		RoleCook: {"cooking": 50}, RoleInnkeeper: {"cooking": 35, "leadership": 12}, RoleBaker: {"cooking": 45},
		RoleHerbalist: {"healing": 50, "foraging": 25}, RoleScholar: {"lore": 40}, RolePriest: {"healing": 15, "lore": 20},
		RoleMerchant: {"leadership": 15}, RoleBard: {"music": 45}, RoleWarden: {"leadership": 15, "athletics": 25},
		RoleElder: {"leadership": 35, "lore": 15}, RoleTraveller: {"athletics": 20},
	}[n.Role]
	for k, v := range trade {
		set(k, v*years)
	}
	return sk
}

// giftOf: a person's own gift, from their nature.
func giftOf(m MagicProfile) int {
	switch {
	case m.Affinity < 0 || m.Potential < 0.15:
		return 3
	case m.Potential >= 0.7:
		return 0
	case m.Potential >= 0.4:
		return 1
	}
	return 2
}

// TakeUpLife: you are someone in the valley now, with their life: their
// home and bed, their purse and things, their family and friends, their
// trade's skills and their own gift. Everything anyone remembers about
// them is about you.
func (w *World) TakeUpLife(v *Actor, how string) string {
	old := w.Player
	op := old.P
	n := v.NPC
	pd := NewPlayerData()
	pd.Race = raceOf(v)
	pd.Look = v.Sheet.Look
	pd.Age = w.AgeOf(v)
	pd.Look.Child = pd.Age < adultAge(pd.Race)
	pd.Background = op.Background
	pd.Aff = Affinity(max(0, n.Magic.Affinity))
	pd.Gift = giftOf(n.Magic)
	pd.Arcana = 10 + n.Magic.Potential*30
	pd.Vigor = 8 + math.Min(8, pd.Age/3)
	pd.Resolve = 8 + math.Min(6, pd.Age/4)
	pd.Skills = w.skillsOfLife(v)
	pd.Spouse = n.Spouse
	pd.Children = append([]int(nil), n.Children...)
	pd.Parents = n.Parents
	pd.Fame = map[string]float64{w.homeName(): n.Fame}
	pd.Codex = map[string]bool{}
	for _, o := range w.Actors {
		if o.NPC != nil && o != v {
			if r := v.NPC.Rel[o.ID]; r != nil && r.Fam > 10 {
				pd.Codex["npc:"+o.Name] = true // people you know, you know
			}
		}
	}
	for _, j := range w.Journals {
		if j.Holder == v.ID {
			pd.Journals = append(pd.Journals, j.ID)
		}
	}
	if how == "heir" || how == "child" {
		pd.Codex["heir"] = true
	}
	// you take their place, and their ID, so everything about them is you
	for _, b := range w.Buildings {
		if b.Owner == v {
			b.Owner = old
		}
	}
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Owner == v {
				o.Owner = old
			}
		}
	}
	if n.Home != nil {
		for i, r := range n.Home.Residents {
			if r == v {
				n.Home.Residents = append(n.Home.Residents[:i], n.Home.Residents[i+1:]...)
				break
			}
		}
	}
	if n.Bed != nil {
		n.Bed.Owner = old
	}
	if sp := w.actorByID(n.Spouse); sp != nil && sp.NPC != nil {
		sp.NPC.Spouse = v.ID
	}
	for i, a := range w.Actors {
		if a == v {
			w.Actors = append(w.Actors[:i], w.Actors[i+1:]...)
			break
		}
	}
	delete(w.ByName, v.Name)
	old.ID, old.Name = v.ID, v.Name
	old.P = pd
	old.Coins = v.Coins
	old.Inv = v.Inv
	old.Map, old.X, old.Y = v.Map, v.X, v.Y
	old.Riding, old.Seat, old.Sleeping = nil, nil, false
	old.HP, old.KO = old.MaxHP, false
	old.Sheet = NewSheet(pd.Look)
	old.Big = raceBig(pd.Race)
	w.ByName[old.Name] = old
	w.RefreshLook(old)
	pd.RentDays = 0
	w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s's life went on, as their own.", old.Name), old.ID)
	what := strings.ToLower(RoleTitles[n.Role])
	if pd.Look.Child {
		what = "a child"
	} else if what == "" {
		what = "one of the valley's folk"
	}
	return fmt.Sprintf("You are %s now: %s of %s, %d years old. This is their life, their family and their own memories; what you knew before isn't theirs.", old.Name, what, w.homeName(), int(pd.Age))
}

// ContinueAs: a grown child takes up the family's life, and the estate.
func (w *World) ContinueAs(heir *Actor) {
	es := w.settleEstate(w.Player, heir)
	w.rememberAncestor()
	msg := w.TakeUpLife(heir, "heir")
	w.Player.P.Bank = es.bank
	if ec := w.econ(); ec != nil {
		for _, id := range es.stakes {
			for _, run := range ec.Runs {
				if run.ID == id && !run.Done {
					w.Player.P.Stakes = append(w.Player.P.Stakes, id) // the family's share still on the road
				}
			}
		}
	}
	w.Toast(msg, 0xffe0a0)
}

// BecomeSomeone: any other life, after the estate's settled by custom.
func (w *World) BecomeSomeone(v *Actor, how string) string {
	if !w.estateSettled {
		w.settleEstate(w.Player, nil)
		w.rememberAncestor()
	}
	w.estateSettled = false
	return w.TakeUpLife(v, how)
}

// BeBorn: a child born now into one of the valley's households; the first
// years of their life pass (the world goes on through them) and you take
// up that life when they're old enough to remember it.
func (w *World) BeBorn() (string, *Actor) {
	if !w.estateSettled {
		w.settleEstate(w.Player, nil)
		w.rememberAncestor()
	}
	w.estateSettled = false
	hs := w.households()
	var mother, father *Actor
	for _, h := range hs {
		a, b := h.a, h.b
		if w.AgeOf(a)/lifespan(raceOf(a)) < 0.5 && w.AgeOf(b)/lifespan(raceOf(b)) < 0.5 {
			mother, father = a, b
			break
		}
	}
	if mother == nil && len(hs) > 0 {
		mother, father = hs[0].a, hs[0].b
	}
	if mother == nil {
		return "", nil
	}
	baby := w.Birth(mother, father)
	if baby == nil {
		return "", nil
	}
	id := baby.ID
	w.PassYears(4)
	kid := w.actorByID(id)
	if kid == nil || !w.playable(kid) {
		return "", nil
	}
	msg := w.TakeUpLife(kid, "born")
	return "Four years have passed since you were born. " + msg, kid
}

// ---------------------------------------------------------------------------
// The years going by

// PassYears: the world goes on without you for a while: people grow up,
// marry, have children, grow old and die, newcomers settle, the realm has
// its wars and its peace, knowledge is passed on or lost, and the story of
// whoever you were changes in the telling.
func (w *World) PassYears(years int) {
	if years <= 0 {
		return
	}
	for y := 0; y < years; y++ {
		w.passYear()
	}
	w.yearsPassed()
}

// passYear: one year of it (the screen shows them going by).
func (w *World) passYear() {
	for _, a := range w.Actors {
		if a.NPC != nil {
			a.NPC.Act, a.Path = nil, nil
		}
	}
	for d := 0; d < DaysPerYear; d++ {
		w.DayOffset++
		today := w.dayIndex()
		w.villageLifeDay()
		w.lifeDay()
		w.lessonsUnseen()  // the children's mornings at lessons (family_care.go)
		w.ceremoniesHeld() // weddings and funerals happen on their day, unseen
		w.remainsDay()     // the dead are laid to rest and their things go to their kin
		if w.Realm != nil {
			w.realmDayAt(today)
		}
		w.inventionsDay()
		w.techniquesDay()
		w.justiceDay()
		if today%DaysPerYear == 0 {
			w.yearGoesBy()
		}
	}
	if w.Eco != nil {
		w.ecoDay() // the country's animals live their year too
	}
}

// yearsPassed: the world as you find it.
func (w *World) yearsPassed() {
	if w.Realm != nil {
		for _, nw := range w.Realm.News {
			nw.Delivered = true
		}
	}
	w.pruneLongDead()
	// everyone is where they'd be: at home
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && a.NPC.Home != nil {
			x, y := a.NPC.Home.Center()
			w.Teleport(a, a.NPC.Home.Map, x, y)
		}
	}
}

// yearGoesBy: the things that happen once a year while you're gone.
func (w *World) yearGoesBy() {
	if w.Pol != nil {
		w.holdMoot()
	}
	w.legendsDrift()
	w.cityStates()
	w.thinChronicle()
	w.journalsToRuins() // lost journals turn up by the old tower (journals_lost.go)
}

// legendsDrift: how each past life is remembered, a year further on.
func (w *World) legendsDrift() {
	for _, lg := range w.Legacies {
		years := float64(w.dayIndex()-lg.Died) / DaysPerYear
		keep := 0.0
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed && w.descendedFrom(a, lg) {
				keep++
			}
		}
		for _, j := range w.Journals {
			if j.Holder == -1 && j.Author == lg.Name && j.Wear < 1 {
				keep += 2 // the Archive has their own words
			}
		}
		keep += lg.Fame / 30
		r := hash01(fmt.Sprintf("legend:%s:%d", lg.Name, w.Year()))
		switch lg.State {
		case 0:
			if r < 0.006*(1+years/40)/(1+keep*0.5) {
				lg.State = 1
				lg.Legend = w.tellLegend(lg)
			}
		case 1:
			if r < 0.004*(years/80)/(1+keep) {
				lg.State = 2
				lg.Legend = ""
				w.weatherGrave(lg)
			}
		}
	}
}

// descendedFrom: someone of their blood still in the valley.
func (w *World) descendedFrom(a *Actor, lg *Legacy) bool {
	seen := 0
	for cur := a; cur != nil && cur.NPC != nil && seen < 12; seen++ {
		if cur.NPC.Parents[0] == lg.ID || cur.NPC.Parents[1] == lg.ID {
			return true
		}
		next := w.actorByID(cur.NPC.Parents[0])
		if next == nil {
			next = w.actorByID(cur.NPC.Parents[1])
		}
		cur = next
	}
	return false
}

// tellLegend: the story as it's come to be told, changed in the telling.
func (w *World) tellLegend(lg *Legacy) string {
	h := func(k string) int { return int(hash01(fmt.Sprintf("tell:%s:%s", lg.Name, k)) * 1000) }
	first := firstName(lg.Name)
	names := []string{first, "Old " + first, first + " of the hill", "a " + []string{"woman", "man", "Warden", "farmer"}[h("w")%4] + " called " + first}
	who := names[h("n")%len(names)]
	var deed string
	switch {
	case len(lg.Founded) > 0:
		deed = "who founded " + lg.Founded[0] + []string{" with their own two hands", " in a single summer", ", and was its first king, some say"}[h("f")%3]
	case len(lg.Made) > 0:
		deed = "who first made " + lg.Made[0] + []string{", though others claim it", ", or so the story goes", ", long before anyone else"}[h("m")%3]
	case len(lg.Offices) > 0:
		deed = "who was " + lg.Offices[0] + []string{" for forty years", ", the best there ever was", " in the hard times"}[h("o")%3]
	case lg.Trade != "":
		deed = "who rode with the Wardens and drove the wolves from the whole valley"
	default:
		deed = []string{"who lived by the river long ago", "who built a house with a red door", "who was kind to strangers"}[h("d")%3]
	}
	return who + ", " + deed
}

// weatherGrave: the stone wears till the name's gone.
func (w *World) weatherGrave(lg *Legacy) {
	if lg.GraveX == 0 && lg.GraveY == 0 {
		return
	}
	if o := w.objAtTile(w.Over, lg.GraveX, lg.GraveY); o != nil && o.Kind == OGrave {
		o.Name = "A weathered stone"
	}
	for i := range w.Ancestors {
		if w.Ancestors[i].Name == lg.Name {
			w.Ancestors[i].Worn = true
		}
	}
}

// cityStates: a town grown great far from its king may become a kingdom
// of its own (a place you founded among them).
func (w *World) cityStates() {
	r := w.Realm
	if r == nil {
		return
	}
	for _, s := range r.Settlements {
		if s.Abandoned || s.Home || s.Pop < 1500 || r.K(s.Kingdom) == nil || r.K(s.Kingdom).Capital == s.Name {
			continue
		}
		k := r.K(s.Kingdom)
		cp := r.S(k.Capital)
		if cp == nil || math.Hypot(float64(s.X-cp.X), float64(s.Y-cp.Y)) < 18 {
			continue
		}
		odds := 0.02
		if s.Free || s.PlayerFounded {
			odds = 0.06
		}
		if hash01(fmt.Sprintf("citystate:%s:%d", s.Name, w.Year())) > odds {
			continue
		}
		nk := &Kingdom{Name: s.Name, Gov: "free city", Ruler: "the council of " + s.Name, RulerAge: 40, Capital: s.Name,
			Strength: k.Strength * 0.25, Wealth: k.Wealth * 0.3, Stability: 60, Rel: map[string]float64{k.Name: 10}, CX: s.X, CY: s.Y, GovSince: w.dayIndex()}
		nk.Color = kingdomColors[len(r.Kingdoms)%len(kingdomColors)]
		nk.KnownRuler = nk.Ruler
		nk.Heir = "the council of " + s.Name
		for _, o := range r.Kingdoms {
			nk.Rel[o.Name] = o.Rel[k.Name] * 0.5
			if o.Rel == nil {
				o.Rel = map[string]float64{}
			}
			o.Rel[nk.Name] = nk.Rel[o.Name]
		}
		k.Strength *= 0.85
		r.Kingdoms = append(r.Kingdoms, nk)
		s.Kingdom, s.Free = nk.Name, true
		r.computeOwners()
		w.ChronicleKind(HRuler, 3, fmt.Sprintf("%s threw off %s and became a kingdom of its own.", s.Name, k.Name))
		return
	}
}

// pruneLongDead: people dead long enough that only the chronicle and the
// graves remember them leave the list of the living's acquaintances.
func (w *World) pruneLongDead() {
	gone := map[int]bool{}
	var keep []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Dead && a != w.Player && w.dayIndex()-a.NPC.Born > int((lifespan(raceOf(a))+60)*DaysPerYear) {
			gone[a.ID] = true
			continue
		}
		keep = append(keep, a)
	}
	if len(gone) == 0 {
		return
	}
	// the parish keeps their names and their family, if nothing else
	if w.Lineage == nil {
		w.Lineage = map[int]*LineRec{}
	}
	for _, a := range w.Actors {
		if gone[a.ID] {
			n := a.NPC
			w.Lineage[a.ID] = &LineRec{Name: a.Name, Parents: n.Parents, Children: append([]int(nil), n.Children...), Spouse: n.Spouse, Born: n.Born, Died: n.DeathDay, Role: RoleTitles[n.Role]}
		}
	}
	w.Actors = keep
	for _, a := range w.Actors {
		if a.NPC != nil {
			for id := range a.NPC.Rel {
				if gone[id] {
					delete(a.NPC.Rel, id)
				}
			}
		}
	}
	for name, a := range w.ByName {
		if gone[a.ID] {
			delete(w.ByName, name)
		}
	}
}

// ReturnLater: the years pass, and you come back as someone new.
func (w *World) ReturnLater(years int) string {
	w.settleEstate(w.Player, nil)
	w.rememberAncestor()
	w.estateSettled = true
	lg := w.lastLegacy()
	w.PassYears(years)
	if lg == nil {
		return ""
	}
	return w.lateNews(lg, years)
}

// beginReturn and returnStep: the same, a year a step, so the screen can
// show the years going by.
func (w *World) beginReturn() {
	w.settleEstate(w.Player, nil)
	w.rememberAncestor()
	w.estateSettled = true
}

// lateNews: what's become of a life's traces after the years.
func (w *World) lateNews(lg *Legacy, years int) string {
	var l []string
	l = append(l, fmt.Sprintf("%d years have passed since %s died.", years, lg.Name))
	if lg.Home != "" {
		if b := w.buildingNamed(lg.Home); b != nil {
			switch {
			case b.Owner != nil:
				l = append(l, fmt.Sprintf("%s still stands; %s lives there now.", lg.Home, b.Owner.Name))
			case len(b.Residents) > 0:
				l = append(l, fmt.Sprintf("%s still stands, with %s in it.", lg.Home, b.Residents[0].Name))
			default:
				l = append(l, lg.Home+" still stands, empty.")
			}
		}
	}
	if w.Realm != nil {
		for _, name := range lg.Founded {
			if s := w.Realm.S(name); s != nil {
				switch {
				case s.Abandoned:
					l = append(l, name+" is abandoned now.")
				case w.Realm.K(name) != nil:
					l = append(l, name+", which "+firstName(lg.Name)+" founded, is a kingdom now.")
				default:
					l = append(l, fmt.Sprintf("%s is a %s of %d souls.", name, s.Kind, s.Pop))
				}
			}
		}
	}
	switch lg.State {
	case 0:
		l = append(l, "People still speak of "+firstName(lg.Name)+".")
	case 1:
		l = append(l, "The story's still told, after a fashion: "+lg.Legend+".")
	default:
		l = append(l, "No one remembers "+firstName(lg.Name)+" now.")
	}
	return strings.Join(l, " ")
}

// legacyWords: what someone in the valley says of a past life.
func (w *World) legacyWords(npc *Actor, lg *Legacy) string {
	n := npc.NPC
	if r := n.Rel[lg.ID]; r != nil && r.Fam > 10 {
		// they knew them
		switch {
		case r.Aff > 40:
			return fmt.Sprintf("\"%s? I knew them well. I still miss them.\"", firstName(lg.Name))
		case r.Aff < -20:
			return fmt.Sprintf("\"%s. We didn't get on. Still, I wouldn't have wished them gone.\"", firstName(lg.Name))
		}
		return fmt.Sprintf("\"I remember %s. %s.\"", firstName(lg.Name), w.legacyFact(lg))
	}
	switch lg.State {
	case 0:
		return fmt.Sprintf("\"Before my time, but folk still talk of %s. %s.\"", firstName(lg.Name), w.legacyFact(lg))
	case 1:
		return "\"There's an old story: " + lg.Legend + ". Whether any of it's true...\""
	}
	return "\"" + firstName(lg.Name) + "? Never heard the name.\""
}

func (w *World) legacyFact(lg *Legacy) string {
	switch {
	case len(lg.Founded) > 0:
		return "Founded " + lg.Founded[0] + ", out in the wild country"
	case len(lg.Made) > 0:
		return "First made " + lg.Made[0]
	case len(lg.Offices) > 0:
		return "Was " + lg.Offices[0]
	case lg.Home != "":
		return "Lived at " + lg.Home
	}
	return capFirst(deathPhrase(lg.Cause))
}

// villageLifeDay: while years go by unseen, the valley's ordinary days are
// kept in summary. The minute-by-minute life (chats at work, at the well,
// over the fence, in the Kettle) is what makes acquaintances friends and
// friends sweethearts; without it no one would court and no children would
// come. Each grown-up meets a few of the people they'd really run into that
// day: workmates and housemates most, neighbours, then anyone in the
// village. A meeting goes as a chat would: familiarity grows; liking grows
// between those who get on and sours between those who don't.
func (w *World) villageLifeDay() {
	var grown []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && !a.NPC.Jailed && a.NPC.Away == "" && a.NPC.Region == "" && a.Sheet != nil && !a.Sheet.Look.Child {
			grown = append(grown, a)
		}
	}
	if len(grown) < 2 {
		return
	}
	for _, a := range grown {
		n := a.NPC
		meets := 1
		if n.Tr.Social > 0.6 {
			meets = 2
		}
		for k := 0; k < meets; k++ {
			b := w.daysMeeting(a, grown)
			if b == nil {
				continue
			}
			w.summaryChat(a, b)
		}
	}
}

// daysMeeting: who someone runs into today.
func (w *World) daysMeeting(a *Actor, grown []*Actor) *Actor {
	n := a.NPC
	var pool []*Actor
	var wt []float64
	total := 0.0
	for _, b := range grown {
		if b == a {
			continue
		}
		m := b.NPC
		x := 1.0
		switch {
		case n.Work != nil && m.Work == n.Work, n.Home != nil && m.Home == n.Home:
			x = 6
		case n.Home != nil && m.Home != nil && n.Home.Map == m.Home.Map:
			ax, ay := n.Home.Center()
			bx, by := m.Home.Center()
			if dist(ax, ay, bx, by) < 20*TS {
				x = 3
			}
		}
		if r := n.Rel[b.ID]; r != nil && r.Aff > 40 {
			x *= 1.5 // friends seek each other out
		}
		pool = append(pool, b)
		wt = append(wt, x)
		total += x
	}
	v := w.Rng.Float() * total
	for i, b := range pool {
		v -= wt[i]
		if v <= 0 {
			return b
		}
	}
	return nil
}

// summaryChat: a day's chat between two villagers, in summary.
func (w *World) summaryChat(a, b *Actor) {
	ra, rb := a.NPC.R(b.ID), b.NPC.R(a.ID)
	ra.Fam = math.Min(100, ra.Fam+1)
	rb.Fam = math.Min(100, rb.Fam+1)
	ta, tb := a.NPC.Tr, b.NPC.Tr
	// tempers clash; cheer and generosity smooth things; like minds get on
	get := 0.5 - 0.6*math.Max(ta.Temper, tb.Temper) + 0.25*(ta.Cheer+tb.Cheer) + 0.15*(ta.Generous+tb.Generous) - 0.3*math.Abs(ta.Pious-tb.Pious) - 0.2*math.Abs(ta.Curious-tb.Curious)
	if ra.Tag == "rival" || ra.Resent > 20 {
		get -= 0.6
	}
	d := 0.5
	if get < 0 || w.Rng.Chance(0.15) {
		d = -0.5 // a sharp word
	}
	ra.Aff = math.Max(-100, math.Min(100, ra.Aff+d))
	rb.Aff = math.Max(-100, math.Min(100, rb.Aff+d))
	// between unattached grown-ups who get on, a spark can grow
	if d > 0 && w.unmarriedAdult(a) && w.unmarriedAdult(b) && !related(a, b) && ra.Aff > 20 && w.Rng.Chance(0.1) {
		ra.Attract = math.Min(100, ra.Attract+2)
		rb.Attract = math.Min(100, rb.Attract+2)
	}
}

// LineRec: someone long dead, as the parish register keeps them once
// they've passed out of living memory: enough to trace a family line.
type LineRec struct {
	Name     string
	Parents  [2]int `json:",omitempty"`
	Children []int  `json:",omitempty"`
	Spouse   int    `json:",omitempty"`
	Born     int
	Died     int
	Role     string `json:",omitempty"`
}

// personRec: anyone, living, dead or long dead, as far as the records go.
func (w *World) personRec(id int) (name string, parents [2]int, children []int, ok bool) {
	if a := w.actorByID(id); a != nil && a.NPC != nil {
		return a.Name, a.NPC.Parents, a.NPC.Children, true
	}
	if p := w.Player; p != nil && p.ID == id && p.P != nil && bornInWorld(p) {
		// a life born in the world: its parents, and any children since
		var kids []int
		for _, a := range w.Actors {
			if a.NPC != nil && (a.NPC.Parents[0] == id || a.NPC.Parents[1] == id) {
				kids = append(kids, a.ID)
			}
		}
		return p.Name, p.P.Parents, kids, true
	}
	if r := w.Lineage[id]; r != nil {
		return r.Name, r.Parents, r.Children, true
	}
	return "", [2]int{}, nil, false
}

// thinChronicle: the chronicle's lesser entries wear out of the record
// after a century, as the Archive's books do. Births, marriages and
// deaths are the parish register and stay; so do discoveries, anything of
// weight (importance two and up) and anything about the lives you've lived.
// Far-off towns' everyday troubles (a fever, a flood, a wrecked harbour, a
// new mayor) are remembered only where they happened: a century on, the
// valley's record keeps the realm's wars, crowns and foundings, not every
// sickness in a town it never saw. What's lost is counted by century, so
// the record says how much is gone.
func (w *World) thinChronicle() {
	year := w.Year()
	mine := map[int]bool{}
	for _, lg := range w.Legacies {
		mine[lg.ID] = true
	}
	if w.Player != nil {
		mine[w.Player.ID] = true
	}
	keep := w.History[:0]
	for _, h := range w.History {
		old := year-h.Year > 100 && !h.Ancient
		lesser := h.Importance <= 1 && h.Kind != HBirth && h.Kind != HDeath && h.Kind != HMarriage && h.Kind != HDiscovery ||
			h.Remote && h.Importance <= 3 && (h.Kind == HDisaster || h.Kind == HGeneral || h.Kind == HBusiness)
		about := false
		for _, id := range h.Who {
			about = about || mine[id]
		}
		if old && lesser && !about {
			if w.ChronicleLost == nil {
				w.ChronicleLost = map[int]int{}
			}
			w.ChronicleLost[floorDiv(h.Year, 100)]++
			continue
		}
		keep = append(keep, h)
	}
	for i := len(keep); i < len(w.History); i++ {
		w.History[i] = nil
	}
	w.History = keep
}
