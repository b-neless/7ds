package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Thistledown's own government: the moot. Each spring the households meet
// in the square at six bells and choose an elder and two councillors; the
// council then names the captain of the watch from among the wardens. Any
// grown resident who has lived here a year (or was born here) can put
// their name forward, the player too: each household head votes by who
// they like and respect, and who has served before.
//
// The elder sits in judgement on the village's quarrels (a hedge, a strip
// of the common field, an old apple tree), sells and leases the surveyed
// building plots at the village's edge, and with the council gives or
// refuses leave to build a house on the common. The moot can also make or
// unmake bylaws, and the ones it has are real:
//
//   - "leave": a house on the common needs the council's leave;
//   - "tithe": every household gives towards the village works each week;
//   - "boil": the water's boiled for a year (after the flux it's automatic).
//
// If you hold office, the village's business comes to you: quarrels to
// hear, the next work to choose, bylaws to put to the next moot.

type Dispute struct {
	ID       int
	A, B     int
	What     string
	Day      int
	Deadline int
	Settled  bool   `json:",omitempty"`
	For      int    `json:",omitempty"` // whose favour (0: split)
	By       int    `json:",omitempty"` // who judged
	Plot     string `json:",omitempty"` // a boundary quarrel over your plot (land_more.go)
}

type Plot struct {
	Name       string
	X, Y, W, H int
	Price      int
	Rent       int
	Owner      int  `json:",omitempty"` // the player's ID while theirs
	Leased     bool `json:",omitempty"`
	RentDue    int  `json:",omitempty"` // day the next season's rent falls due
	Owes       int  `json:",omitempty"` // still owed on a plot bought on credit (landcredit.go)
	Install    int  `json:",omitempty"` // what's due each season
	PayDue     int  `json:",omitempty"` // when the next payment falls due
	Paid       int  `json:",omitempty"` // what's been paid on it so far
	Tenant     int  `json:",omitempty"` // a villager renting it from you (land_more.go)
	TRent      int  `json:",omitempty"`
	TDue       int  `json:",omitempty"`
}

type VillagePolitics struct {
	Gov        string
	Elder      int
	Council    []int
	Captain    int
	Moots      int
	Standing   bool            `json:",omitempty"` // the player's name is down for the next moot
	Laws       map[string]bool `json:",omitempty"`
	Proposed   []string        `json:",omitempty"`
	WorkFirst  string          `json:",omitempty"`
	Disputes   []*Dispute      `json:",omitempty"`
	NextID     int             `json:",omitempty"`
	Leave      map[int]bool    `json:",omitempty"`
	Chest      int             `json:",omitempty"` // the village's own coin: plot sales, rents, payments (landcredit.go)
	Plots      []*Plot         `json:",omitempty"`
	Tally      []string        `json:",omitempty"` // the last moot's count
	Attended   int             `json:",omitempty"` // the day the player was at the moot
	LastMoot   int             `json:",omitempty"`
	MootPosted int             `json:",omitempty"`
}

var bylawNames = map[string]string{
	"leave": "A house on the common needs the council's leave",
	"tithe": "Every household gives towards the village works each week",
	"boil":  "Water from the river and the wells is boiled before drinking",
}

const mootHour = 18

// pol: the village's politics, set up on first use from who's here.
func (w *World) pol() *VillagePolitics {
	if w.Pol != nil {
		return w.Pol
	}
	vp := &VillagePolitics{Gov: "moot", Laws: map[string]bool{"leave": true}, Leave: map[int]bool{}}
	w.Pol = vp
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleElder && !a.NPC.Dead && !a.Removed {
			vp.Elder = a.ID
			break
		}
	}
	for _, c := range w.mootCandidates(false) {
		if len(vp.Council) < 2 && c.ID != vp.Elder {
			vp.Council = append(vp.Council, c.ID)
		}
	}
	vp.Captain = w.bestWarden()
	w.surveyPlots()
	return vp
}

// standing: how well the village thinks of someone, 0..100ish.
func (w *World) standing(c *Actor) float64 {
	sum, n := 0.0, 0
	for _, a := range w.Actors {
		if a.NPC == nil || a == c || a.NPC.Dead || a.Removed || a.Kind != KNPC || isChild(a) {
			continue
		}
		r := a.NPC.Rel[c.ID]
		if r == nil {
			continue
		}
		sum += r.Aff*0.6 + r.Respect*0.4
		n++
	}
	if n == 0 {
		return 0
	}
	v := sum / float64(n)
	if c.NPC != nil {
		v += math.Min(15, w.AgeOf(c)/5) // the years count for something
	}
	return v
}

// mootCandidates: grown villagers of good standing, best first.
func (w *World) mootCandidates(withPlayer bool) []*Actor {
	var l []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || a.Kind != KNPC || n.Away != "" || isChild(a) || n.Role == RoleChild || n.Companion ||
			n.Role == RolePriest || n.Jailed || w.AgeOf(a) > 88 || n.Sick.bedridden() || len(w.recordOf(a.ID)) > 0 {
			continue // (a charge unspent keeps you off the ballot)
		}
		l = append(l, a)
	}
	sort.SliceStable(l, func(i, j int) bool {
		si, sj := w.standing(l[i]), w.standing(l[j])
		return si > sj || si == sj && l[i].ID < l[j].ID
	})
	if len(l) > 4 {
		l = l[:4]
	}
	vp := w.Pol
	if vp != nil {
		for _, id := range append([]int{vp.Elder}, vp.Council...) {
			if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Away == "" && !containsActor(l, a) {
				l = append(l, a) // those serving stand again
			}
		}
	}
	if withPlayer && vp != nil && vp.Standing && w.Player != nil {
		l = append(l, w.Player)
	}
	return l
}

func (w *World) bestWarden() int {
	best, bv := 0, -1e9
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && !a.NPC.Dead && !a.Removed {
			if v := w.standing(a); v > bv {
				best, bv = a.ID, v
			}
		}
	}
	return best
}

// holds: what office someone holds, if any.
func (w *World) holds(id int) string {
	vp := w.pol()
	switch {
	case id == vp.Elder:
		return "elder"
	case hasInt(vp.Council, id):
		return "councillor"
	case id == vp.Captain:
		return "captain of the watch"
	}
	return ""
}

// playerInOffice: elder or councillor.
func (w *World) playerInOffice() bool {
	h := w.holds(w.Player.ID)
	return h == "elder" || h == "councillor"
}

// ---------------------------------------------------------------------------
// The moot

// mootDayOf: the moot falls on the fourth day of spring.
func (w *World) mootToday() bool { return w.Season() == 0 && w.SeasonDay() == 4 }

func (w *World) mootLive() bool {
	h := w.Hour()
	return w.mootToday() && h >= mootHour && h < mootHour+1
}

// mayStand: whether the player can put their name forward, and why not.
func (w *World) mayStand() string {
	p := w.Player
	pd := p.P
	switch {
	case w.isMinor(p):
		return "You're too young to stand at the moot."
	case w.dayIndex()-pd.ArrivedDay < DaysPerYear && pd.Parents == [2]int{}:
		return "You've to have lived here a year before the moot will hear your name."
	case !w.householder(p):
		return "The moot is for households: you need a home in the village (your own, your family's, a room at the inn, or a plot)."
	case w.pol().Standing:
		return "Your name's already down for the moot."
	case len(w.recordOf(p.ID)) > 0:
		return "Not with a charge on your record that isn't spent yet."
	}
	return ""
}

// householder: the player has a home in the village: owned, a spouse's or
// parents', a room at the inn, or a plot of their own.
func (w *World) householder(p *Actor) bool {
	for _, b := range w.Buildings {
		if b.Owner == p || w.homeOfSpouse(p) == b {
			return true
		}
	}
	if p.P != nil && (p.P.RentDays > 0 || p.P.Parents != [2]int{}) {
		return true
	}
	for _, pl := range w.pol().Plots {
		if pl.Owner == p.ID {
			return true
		}
	}
	return false
}

// StandForMoot: put your name forward.
func (w *World) StandForMoot() string {
	if why := w.mayStand(); why != "" {
		return why
	}
	w.pol().Standing = true
	return "Your name goes up beside the others for the spring moot. Be in the square at six bells on the fourth day of spring."
}

// householdHeads: one voice for each household: its eldest grown member.
func (w *World) householdHeads() []*Actor {
	heads := map[*Building]*Actor{}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || a.Kind != KNPC || n.Home == nil || isChild(a) || n.Role == RoleChild || n.Away != "" {
			continue
		}
		if h := heads[n.Home]; h == nil || w.AgeOf(a) > w.AgeOf(h) || w.AgeOf(a) == w.AgeOf(h) && a.ID < h.ID {
			heads[n.Home] = a
		}
	}
	var l []*Actor
	for _, a := range heads {
		l = append(l, a)
	}
	sort.Slice(l, func(i, j int) bool { return l[i].ID < l[j].ID })
	return l
}

// voteFor: how much a voter favours a candidate.
func (w *World) voteFor(v, c *Actor, office string) float64 {
	vp := w.pol()
	score := 0.0
	if r := v.NPC.Rel[c.ID]; r != nil {
		score += r.Aff*0.6 + r.Respect*0.5
	}
	score += w.standing(c) * 0.4
	if v == c {
		score += 25 // most will vote for themselves, if standing
	}
	if office == "elder" && c.ID == vp.Elder || office == "council" && hasInt(vp.Council, c.ID) {
		score += 8 // the known hand
	}
	if c == w.Player {
		fame := 0.0
		if w.Player.P.Fame != nil {
			fame = w.Player.P.Fame[w.Over.Name]
		}
		score += math.Min(15, fame*0.5)
		if vp.Attended == w.dayIndex() {
			score += 5 // you spoke for yourself at the moot
		}
	}
	return score + 6*hash01(fmt.Sprintf("vote:%d:%d:%d:%s", v.ID, c.ID, w.Year(), office))
}

// holdMoot: count the voices, and settle the year's business.
func (w *World) holdMoot() {
	vp := w.pol()
	if vp.LastMoot == w.dayIndex() {
		return
	}
	vp.LastMoot = w.dayIndex()
	vp.Moots++
	heads := w.householdHeads()
	cands := w.mootCandidates(true)
	if len(cands) == 0 || len(heads) == 0 {
		return
	}
	count := func(office string, pool []*Actor) map[int]int {
		votes := map[int]int{}
		for _, v := range heads {
			best, bv := 0, -1e9
			for _, c := range pool {
				if s := w.voteFor(v, c, office); s > bv {
					best, bv = c.ID, s
				}
			}
			votes[best]++
		}
		return votes
	}
	order := func(votes map[int]int, pool []*Actor) []*Actor {
		l := append([]*Actor(nil), pool...)
		sort.SliceStable(l, func(i, j int) bool {
			return votes[l[i].ID] > votes[l[j].ID] || votes[l[i].ID] == votes[l[j].ID] && w.standing(l[i]) > w.standing(l[j])
		})
		return l
	}
	ev := count("elder", cands)
	el := order(ev, cands)
	elder := el[0]
	var rest []*Actor
	for _, c := range cands {
		if c != elder {
			rest = append(rest, c)
		}
	}
	// two council seats: each household names its choice twice over
	cv := count("council", rest)
	cl := order(cv, rest)
	if len(cl) > 0 {
		second := []*Actor{}
		for _, c := range cl[1:] {
			second = append(second, c)
		}
		for id, n := range count("council", second) {
			cv[id] += n
		}
		cl = order(cv, rest)
	}
	oldElder := vp.Elder
	vp.Elder = elder.ID
	vp.Council = nil
	for _, c := range cl {
		if len(vp.Council) < 2 {
			vp.Council = append(vp.Council, c.ID)
		}
	}
	vp.Tally = nil
	for _, c := range el {
		vp.Tally = append(vp.Tally, fmt.Sprintf("%s: %d for elder, %d for the council", c.Name, ev[c.ID], cv[c.ID]))
	}
	vp.Standing = false
	vp.Captain = w.bestWarden()
	names := []string{}
	for _, id := range vp.Council {
		if a := w.actorByID(id); a != nil {
			names = append(names, a.Name)
		}
	}
	text := fmt.Sprintf("The spring moot chose %s as elder", elder.Name)
	if oldElder == elder.ID {
		text = fmt.Sprintf("The spring moot kept %s as elder", elder.Name)
	}
	if len(names) > 0 {
		text += ", with " + strings.Join(names, " and ") + " on the council"
	}
	text += "."
	w.PostNotice(fmt.Sprintf("Day %d: %s", w.Day(), text))
	w.ChronicleKind(HGeneral, 2, text, elder.ID)
	if elder == w.Player {
		w.Toast("The moot has chosen you as Thistledown's elder!", 0xffe080)
		w.AddFame(3)
	} else if hasInt(vp.Council, w.Player.ID) {
		w.Toast("The moot has put you on the council.", 0xffe080)
		w.AddFame(1)
	}
	// bylaws put to the moot
	for _, law := range vp.Proposed {
		yes := 0
		for _, v := range heads {
			if w.favoursBylaw(v, law) {
				yes++
			}
		}
		pass := yes*2 > len(heads)
		now := !vp.Laws[law]
		if pass {
			if vp.Laws == nil {
				vp.Laws = map[string]bool{}
			}
			vp.Laws[law] = now
			if law == "boil" && now {
				w.BoilUntil = w.dayIndex() + DaysPerYear
			}
			verb := "made"
			if !now {
				verb = "lifted"
			}
			w.PostNotice(fmt.Sprintf("Day %d: The moot %s a bylaw (%d of %d households for): %s.", w.Day(), verb, yes, len(heads), strings.ToLower(bylawNames[law])))
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("Thistledown's moot %s the bylaw that %s.", verb, strings.ToLower(bylawNames[law])))
		} else {
			w.PostNotice(fmt.Sprintf("Day %d: The moot voted down the proposal on %s (%d of %d for).", w.Day(), strings.ToLower(bylawNames[law]), yes, len(heads)))
		}
	}
	vp.Proposed = nil
	// the spring pardons: first offenders who've made good
	for _, id := range sortedKeys(w.Records) {
		recs := w.Records[id]
		if len(w.recordOf(id)) != 1 {
			continue
		}
		owes := false
		for _, d := range w.Debts {
			owes = owes || !d.Paid && d.From == id
		}
		if a := w.actorByID(id); a != nil && !owes && a != w.Player {
			for _, c := range recs {
				c.Spent = true
			}
			w.PostNotice(fmt.Sprintf("Day %d: At the moot the elder pardoned %s, who has made good.", w.Day(), a.Name))
		}
	}
}

// favoursBylaw: how a household votes on a change to a bylaw.
func (w *World) favoursBylaw(v *Actor, law string) bool {
	vp := w.pol()
	tr := v.NPC.Tr
	making := !vp.Laws[law]
	h := hash01(fmt.Sprintf("law:%d:%s:%d", v.ID, law, w.Year()))
	switch law {
	case "leave":
		if making {
			return h < 0.7
		}
		return h < 0.25+0.004*math.Max(0, v.NPC.R(w.Player.ID).Aff)
	case "tithe":
		if making {
			return h < 0.3+0.4*tr.Generous
		}
		return h < 0.5
	case "boil":
		if making {
			return h < 0.55+0.1*float64(len(w.FluxCases))
		}
		return h < 0.4
	}
	return false
}

// ProposeBylaw: someone in office puts a change to the next moot.
func (w *World) ProposeBylaw(law string) string {
	vp := w.pol()
	if !w.playerInOffice() {
		return "Only the elder and the council can put bylaws to the moot."
	}
	for _, l := range vp.Proposed {
		if l == law {
			return "That's already down for the moot."
		}
	}
	vp.Proposed = append(vp.Proposed, law)
	verb := "make"
	if vp.Laws[law] {
		verb = "lift"
	}
	return fmt.Sprintf("At the next moot the households will vote whether to %s the bylaw: %s.", verb, strings.ToLower(bylawNames[law]))
}

// politicsDay: posting the moot, quarrels, rents.
func (w *World) politicsDay() {
	if w.Player == nil || w.Over == nil {
		return
	}
	vp := w.pol()
	today := w.dayIndex()
	// offices left empty by death or leaving
	if a := w.actorByID(vp.Elder); vp.Elder != w.Player.ID && (a == nil || a.NPC == nil || a.NPC.Dead || a.Removed || a.NPC.Away != "") {
		if len(vp.Council) > 0 {
			vp.Elder = vp.Council[0]
			vp.Council = vp.Council[1:]
			if a := w.actorByID(vp.Elder); a != nil {
				w.PostNotice(fmt.Sprintf("Day %d: %s will serve as elder until the spring moot.", w.Day(), a.Name))
			}
		}
	}
	if w.Season() == 0 && w.SeasonDay() == 1 && vp.MootPosted != today {
		vp.MootPosted = today
		var names []string
		for _, c := range w.mootCandidates(true) {
			names = append(names, c.Name)
		}
		w.PostNotice(fmt.Sprintf("Day %d: The spring moot meets in the square at six bells on the fourth day of spring. Standing: %s. Any householder of a year's standing may put their name forward.", w.Day(), strings.Join(names, ", ")))
	}
	// quarrels between neighbours
	if hash01(fmt.Sprintf("dispute:%d", today)) < 0.04 {
		w.newDispute()
	}
	w.landDay() // your tenants' rent, and quarrels over your bounds (land_more.go)
	for _, d := range vp.Disputes {
		if d.Settled {
			continue
		}
		judge := vp.Elder
		if judge == w.Player.ID && (d.A == judge || d.B == judge) && len(vp.Council) > 0 {
			// the elder can't judge their own quarrel: the council does
			if today >= d.Deadline {
				w.settle(d, w.npcJudgement(d, vp.Council[0]), vp.Council[0])
			}
			continue
		}
		if judge == w.Player.ID {
			if today >= d.Deadline && len(vp.Council) > 0 {
				w.settle(d, w.npcJudgement(d, vp.Council[0]), vp.Council[0])
				for _, a := range w.householdHeads() {
					a.NPC.R(w.Player.ID).Respect -= 2 // the elder let it lie
				}
				w.Toast("The council settled a quarrel you left unheard; folk noticed.", 0xffc080)
			}
			continue
		}
		if today >= d.Day+2 {
			w.settle(d, w.npcJudgement(d, judge), judge)
		}
	}
	w.creditDay() // payments on land bought on credit (landcredit.go)
	w.chestDay()  // and what the chest buys for the works
	// leases fall due at the start of each season
	p := w.Player
	for _, pl := range vp.Plots {
		if pl.Owner == p.ID && pl.Leased && today >= pl.RentDue {
			if p.Coins >= pl.Rent {
				p.Coins -= pl.Rent
				vp.Chest += pl.Rent
				pl.RentDue = today + DaysPerSeason
				w.Toast(fmt.Sprintf("The season's rent on %s: %d coins.", pl.Name, pl.Rent), 0xd0d0a0)
			} else {
				pl.Owner, pl.Leased = 0, false
				w.removeStakes(pl)
				w.Toast(fmt.Sprintf("You couldn't pay the rent on %s: the lease has lapsed.", pl.Name), 0xffa070)
			}
		}
	}
	// the tithe for the works
	if vp.Laws["tithe"] && w.WeekDay() == 0 {
		for _, a := range w.householdHeads() {
			if a.Coins >= 2 {
				a.Coins -= 2
				if wk := w.currentWork(); wk != nil {
					d := workDefFor(wk.Key)
					for _, id := range wk.needs() {
						if wk.Have[id] < d.Needs[id] {
							wk.Have[id]++
							break
						}
					}
				}
			}
		}
		if wk := w.currentWork(); wk != nil {
			w.finishWork(wk)
		}
	}
}

var disputeWhats = []string{"the hedge between their gardens", "a strip of the common field", "grazing on the meadow", "who owns the old apple tree on the lane",
	"a gate left open and a goat in the beans", "the path across a back garden", "a ditch that floods next door", "firewood from a fallen tree on the boundary"}

func (w *World) newDispute() {
	vp := w.pol()
	heads := w.householdHeads()
	if len(heads) < 2 {
		return
	}
	today := w.dayIndex()
	i := int(hash01(fmt.Sprintf("dA:%d", today)) * float64(len(heads)))
	a := heads[i%len(heads)]
	// the nearest other household
	var b *Actor
	bd := 1e9
	for _, h := range heads {
		if h == a || h.NPC.Home == nil || a.NPC.Home == nil {
			continue
		}
		ax, ay := a.NPC.Home.Center()
		hx, hy := h.NPC.Home.Center()
		if d := dist(ax, ay, hx, hy); d < bd {
			b, bd = h, d
		}
	}
	if b == nil {
		return
	}
	for _, d := range vp.Disputes {
		if !d.Settled && (d.A == a.ID || d.B == a.ID) {
			return
		}
	}
	vp.NextID++
	what := disputeWhats[int(hash01(fmt.Sprintf("dW:%d", today))*float64(len(disputeWhats)))%len(disputeWhats)]
	d := &Dispute{ID: vp.NextID, A: a.ID, B: b.ID, What: what, Day: today, Deadline: today + 7}
	vp.Disputes = append(vp.Disputes, d)
	if len(vp.Disputes) > 30 {
		vp.Disputes = vp.Disputes[len(vp.Disputes)-30:]
	}
	a.NPC.R(b.ID).Aff -= 4
	b.NPC.R(a.ID).Aff -= 4
	if vp.Elder == w.Player.ID {
		w.Toast(fmt.Sprintf("%s and %s have brought a quarrel to the elder: %s.", firstName(a.Name), firstName(b.Name), what), 0xe0d0a0)
	}
}

// npcJudgement: an elder's ruling: by who's in the right as they see it
// (the dice of the case), leaning a little to friends.
func (w *World) npcJudgement(d *Dispute, judge int) int {
	j := w.actorByID(judge)
	ra, rb := 0.0, 0.0
	if j != nil && j.NPC != nil {
		ra, rb = j.NPC.R(d.A).Aff, j.NPC.R(d.B).Aff
	}
	h := hash01(fmt.Sprintf("judge:%d", d.ID))
	switch {
	case h < 0.2:
		return 0 // split
	case h+0.002*(ra-rb) < 0.6:
		return d.A
	}
	return d.B
}

// settle: the ruling, and how the parties take it.
func (w *World) settle(d *Dispute, forID, judge int) {
	d.Settled, d.For, d.By = true, forID, judge
	a, b := w.actorByID(d.A), w.actorByID(d.B)
	j := w.actorByID(judge)
	if a == nil || b == nil || j == nil {
		return
	}
	jn := j.Name
	switch forID {
	case 0:
		for _, x := range []*Actor{a, b} {
			if x.NPC != nil {
				x.NPC.R(judge).Respect += 2
			}
		}
		w.PostNotice(fmt.Sprintf("Day %d: %s heard the quarrel between %s and %s over %s, and split it between them.", w.Day(), jn, a.Name, b.Name, d.What))
	default:
		win, lose := a, b
		if forID == d.B {
			win, lose = b, a
		}
		if win.NPC != nil {
			win.NPC.R(judge).Aff += 6
		}
		if lose.NPC != nil {
			lose.NPC.R(judge).Aff -= 5
			lose.NPC.Remember(w, MemInsult, judge, 0.3, "ruled against me over "+d.What)
		}
		w.PostNotice(fmt.Sprintf("Day %d: %s heard the quarrel between %s and %s over %s, and found for %s.", w.Day(), jn, a.Name, b.Name, d.What, firstName(win.Name)))
	}
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s judged the quarrel over %s between %s and %s.", jn, d.What, a.Name, b.Name), judge)
	if d.Plot != "" {
		w.boundaryRuling(d, forID)
	}
}

// HearDispute: the player, as elder, rules.
func (w *World) HearDispute(d *Dispute, forID int) string {
	if w.pol().Elder != w.Player.ID {
		return "Only the elder hears the village's quarrels."
	}
	if d.Settled {
		return "That's settled."
	}
	w.settle(d, forID, w.Player.ID)
	w.Player.P.GrowSkill("leadership", 1)
	return "It's settled, and written on the board."
}

// ---------------------------------------------------------------------------
// Land: plots at the village's edge, leave to build on the common

// surveyPlots: open ground at the edge of the village, marked out once.
func (w *World) surveyPlots() {
	vp := w.Pol
	m := w.Over
	if m == nil || len(vp.Plots) > 0 {
		return
	}
	const pw, ph = 7, 6
	taken := func(x, y int) bool {
		for _, p := range vp.Plots {
			if x+pw+1 > p.X && x < p.X+p.W+1 && y+ph+1 > p.Y && y < p.Y+p.H+1 {
				return true
			}
		}
		return false
	}
	names := []string{"the plot by the north lane", "the plot below the chapel hill", "the plot on the east edge", "the plot by the west meadow", "the plot past the mill track"}
	for y := 18; y < OverH-ph-2 && len(vp.Plots) < 4; y++ {
		for x := 22; x < OverW-pw-6 && len(vp.Plots) < 4; x++ {
			dx, dy := (float64(x+pw/2)-62)/40, (float64(y+ph/2)-44)/27
			r := dx*dx + dy*dy
			if r < 0.45 || r > 0.9 || taken(x, y) {
				continue
			}
			ok := true
			for yy := y; yy < y+ph && ok; yy++ {
				for xx := x; xx < x+pw && ok; xx++ {
					t := m.At(xx, yy)
					if t != TGrass || !m.Walkable(xx, yy) || m.BldAt(xx, yy) >= 0 || m.PortalAt(xx, yy) != nil || w.inAllotment(m, xx, yy) {
						ok = false
					}
					if o := w.objAtTile(m, xx, yy); o != nil && o.Kind != OGrass && o.Kind != OFlowers {
						ok = false
					}
				}
			}
			if !ok || w.Player != nil && (w.othersLand(w.Player, m, x, y) != nil || w.othersLand(w.Player, m, x+pw-1, y+ph-1) != nil) {
				continue
			}
			vp.Plots = append(vp.Plots, &Plot{Name: names[len(vp.Plots)], X: x, Y: y, W: pw, H: ph, Price: 120 + 20*len(vp.Plots), Rent: 12})
		}
	}
}

func (w *World) plotAt(tx, ty int) *Plot {
	for _, p := range w.pol().Plots {
		if tx >= p.X && tx < p.X+p.W && ty >= p.Y && ty < p.Y+p.H {
			return p
		}
	}
	return nil
}

// villageCommon: inside the village, and nobody's plot.
func (w *World) villageCommon(tx, ty int) bool {
	dx, dy := (float64(tx)-62)/40, (float64(ty)-44)/27
	return dx*dx+dy*dy < 1 && w.plotAt(tx, ty) == nil
}

// buildLeave: whether the player may put a house up here, and why not.
func (w *World) buildLeave(tx, ty int) string {
	vp := w.pol()
	p := w.Player
	if pl := w.plotAt(tx, ty); pl != nil {
		if pl.Owner == p.ID {
			return ""
		}
		return "That's " + pl.Name + ": buy or lease it from the elder first."
	}
	if w.villageCommon(tx, ty) && vp.Laws["leave"] && !vp.Leave[p.ID] && vp.Elder != p.ID {
		return "That's the village common: a house here needs the council's leave (ask at the notice board), or buy a plot."
	}
	return ""
}

// AskLeave: the council's leave to build on the common.
func (w *World) AskLeave() string {
	vp := w.pol()
	p := w.Player
	if vp.Leave[p.ID] || !vp.Laws["leave"] {
		return "You don't need to ask: build away."
	}
	if p.Coins < 10 {
		return "There's a fee of 10 coins for the clerk's trouble."
	}
	yes := 0
	for _, id := range append([]int{vp.Elder}, vp.Council...) {
		if id == p.ID {
			yes++
			continue
		}
		if a := w.actorByID(id); a != nil && a.NPC != nil && a.NPC.R(p.ID).Aff+a.NPC.R(p.ID).Respect > 25 {
			yes++
		}
	}
	p.Coins -= 10
	if yes >= 2 {
		vp.Leave[p.ID] = true
		return "The council gives you leave to build on the common (10 coins to the clerk). Keep off the roads and the fields."
	}
	return "The council won't give you leave, not yet: they don't know you well enough. (The clerk keeps the 10 coins.)"
}

// BuyPlot / LeasePlot: the elder sells or lets the village's plots.
func (w *World) BuyPlot(pl *Plot, lease bool) string {
	p := w.Player
	if pl.Owner != 0 {
		return "That plot's taken."
	}
	if w.isMinor(p) {
		return w.ageCan(p, "property")
	}
	cost := pl.Price
	if lease {
		cost = pl.Rent
	}
	if p.Coins < cost {
		return fmt.Sprintf("You need %d coins.", cost)
	}
	p.Coins -= cost
	w.Pol.Chest += cost
	pl.Owner, pl.Leased = p.ID, lease
	if lease {
		pl.RentDue = w.dayIndex() + DaysPerSeason
	}
	w.placeStakes(pl)
	if lease {
		w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s leased %s from the village.", p.Name, pl.Name), p.ID)
		return fmt.Sprintf("You lease %s: %d coins a season. The reeve's stakes mark its corners. You can build on it without asking anyone.", pl.Name, pl.Rent)
	}
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s bought %s from the village.", p.Name, pl.Name), p.ID)
	return fmt.Sprintf("You buy %s for %d coins. The surveyor's stakes mark its corners. It's yours to build on, and it passes to your heirs.", pl.Name, pl.Price)
}

func (w *World) placeStakes(pl *Plot) {
	m := w.Over
	for _, c := range [][2]int{{pl.X, pl.Y}, {pl.X + pl.W - 1, pl.Y}, {pl.X, pl.Y + pl.H - 1}, {pl.X + pl.W - 1, pl.Y + pl.H - 1}} {
		if w.objAtTile(m, c[0], c[1]) != nil {
			continue
		}
		o := w.put(m, OProp, c[0], c[1], 0, 0, single(PaintStake(), 3, 14))
		o.Name = "Boundary stake"
	}
}

func (w *World) removeStakes(pl *Plot) {
	m := w.Over
	for _, o := range append([]*Object(nil), m.Objects...) {
		if o.Name == "Boundary stake" && o.TX >= pl.X && o.TX < pl.X+pl.W && o.TY >= pl.Y && o.TY < pl.Y+pl.H {
			w.RemoveObject(o)
		}
	}
}

// rebuildStakes: after loading.
func (w *World) rebuildStakes() {
	if w.Pol == nil {
		return
	}
	for _, pl := range w.Pol.Plots {
		if pl.Owner != 0 {
			w.placeStakes(pl)
		}
	}
}

func PaintStake() *Img {
	m := e.NewImage(6, 16)
	m.FillRect(2, 2, 2, 14, e.Hex(0x8a6a44))
	m.FillRect(1, 1, 4, 3, e.Hex(0xd04a3a)) // a rag tied on
	m.Outline(cOutline)
	return m
}

// ---------------------------------------------------------------------------
// The moot itself: folk gather in the square.

func (w *World) mootSpot() (float64, float64) {
	for _, o := range w.Over.Objects {
		if o.Kind == ONotice {
			return o.X, o.Y + 2*TS
		}
	}
	return tileCenter(62, 44)
}

// planMoot: household heads, those standing and the curious go to the
// square; the elder stands by the board.
func (w *World) planMoot(a *Actor) *Activity {
	n := a.NPC
	vp := w.pol()
	if !w.mootLive() || n.Sick.bedridden() || n.Injured || isChild(a) || a.Map != w.Over || n.Away != "" || n.Companion || a.Kind != KNPC {
		return nil
	}
	going := containsActor(w.householdHeads(), a) || a.ID == vp.Elder || hasInt(vp.Council, a.ID) || hash01(fmt.Sprintf("mootgo:%d:%d", a.ID, w.Year())) < 0.4
	if !going {
		return nil
	}
	cx, cy := w.mootSpot()
	x, y := cx, cy
	if a.ID != vp.Elder {
		ang := hash01(fmt.Sprintf("mootang:%d", a.ID)) * math.Pi
		x, y = cx+math.Cos(ang)*3*TS, cy+math.Sin(ang)*2.5*TS+TS
	}
	end := math.Floor(w.Clock/1440)*1440 + (mootHour+1)*60
	act := newAct(ActCeremony, "at the moot", goTo(w.Over, x, y), useTick(AnIdle, HNone, 60, func(w *World, a *Actor, dm float64) {
		a.FaceToward(cx, cy)
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.04) {
			a.Say(pickAmb(w, "Aye!", "Hear, hear.", "What about the ditch on the east lane?", "Let them speak!", "Same as last year, I say."), 2.5)
		}
	}, nil))
	act.Until = end
	return act
}

// mootTick: the moot sits from six to seven; the count is made at seven.
func (w *World) mootTick() {
	if !w.mootToday() || w.Player == nil {
		return
	}
	vp := w.pol()
	p := w.Player
	if w.mootLive() && p.Map == w.Over {
		cx, cy := w.mootSpot()
		if dist(p.X, p.Y, cx, cy) < 6*TS && vp.Attended != w.dayIndex() {
			vp.Attended = w.dayIndex()
			if vp.Standing {
				w.Toast("You speak for yourself at the moot. Heads nod.", 0xe0d0a0)
			} else {
				w.Toast("You stand with the village at the moot.", 0xe0d0a0)
			}
		}
	}
	if w.Hour() >= mootHour+1 && vp.LastMoot != w.dayIndex() {
		w.holdMoot()
	}
}

// ---------------------------------------------------------------------------
// The village's affairs: the notice board's page.

type VillageMenu struct {
	l       list
	msg     string
	page    int // 0 main, 1 quarrels, 2 bylaws, 3 works, 4 plots
	actions []func(g *Game) string
}

func (m *VillageMenu) Name() string { return "village" }

func (m *VillageMenu) Update(g *Game) bool {
	w := g.W
	vp := w.pol()
	p := w.Player
	var items []string
	m.actions = nil
	add := func(s string, f func(g *Game) string) {
		items = append(items, s)
		m.actions = append(m.actions, f)
	}
	switch m.page {
	case 0:
		if why := w.mayStand(); why == "" {
			add("Put your name forward for the spring moot", func(g *Game) string { return w.StandForMoot() })
		}
		add("Building plots", func(g *Game) string { m.page = 4; return "" })
		add("The court's business", func(g *Game) string { m.page = 5; return "" })
		if len(w.recordOf(p.ID)) > 0 || w.Crime.Jailed > 0 {
			add("Petition the elder for a pardon", func(g *Game) string { return w.PetitionPardon() })
		}
		if vp.Laws["leave"] && !vp.Leave[p.ID] && vp.Elder != p.ID {
			add("Ask the council's leave to build on the common (10 coins)", func(g *Game) string { return w.AskLeave() })
		}
		if w.playerInOffice() {
			open := 0
			for _, d := range vp.Disputes {
				if !d.Settled {
					open++
				}
			}
			if vp.Elder == p.ID {
				add(fmt.Sprintf("Quarrels to hear (%d)", open), func(g *Game) string { m.page = 1; return "" })
			}
			add("Put a bylaw to the next moot", func(g *Game) string { m.page = 2; return "" })
			add("Choose the next village work", func(g *Game) string { m.page = 3; return "" })
		}
		add("Close", func(g *Game) string { return "#close" })
	case 1:
		for _, d := range vp.Disputes {
			d := d
			if d.Settled {
				continue
			}
			a, b := w.actorByID(d.A), w.actorByID(d.B)
			if a == nil || b == nil {
				continue
			}
			add(fmt.Sprintf("%s v %s, over %s: find for %s", firstName(a.Name), firstName(b.Name), d.What, firstName(a.Name)), func(g *Game) string { return w.HearDispute(d, d.A) })
			add(fmt.Sprintf("   ... find for %s", firstName(b.Name)), func(g *Game) string { return w.HearDispute(d, d.B) })
			add("   ... split it between them", func(g *Game) string { return w.HearDispute(d, 0) })
		}
		add("Back", func(g *Game) string { m.page = 0; return "" })
	case 2:
		for _, law := range []string{"leave", "tithe", "boil"} {
			law := law
			verb := "Make"
			if vp.Laws[law] {
				verb = "Lift"
			}
			add(verb+": "+strings.ToLower(bylawNames[law]), func(g *Game) string { return w.ProposeBylaw(law) })
		}
		add("Back", func(g *Game) string { m.page = 0; return "" })
	case 3:
		for i := range workDefs {
			d := &workDefs[i]
			if d.When != nil || w.workDone(d.Key) {
				continue
			}
			add(d.Title, func(g *Game) string {
				vp.WorkFirst = d.Key
				return "The council agrees: " + d.Short + " next."
			})
		}
		add("Back", func(g *Game) string { m.page = 0; return "" })
	case 4:
		for _, pl := range vp.Plots {
			pl := pl
			switch {
			case pl.Owner == p.ID && pl.Leased:
				add(fmt.Sprintf("%s: yours on lease, %d coins a season", capFirst(pl.Name), pl.Rent), nil)
			case pl.Owner == p.ID && pl.Owes > 0:
				add(fmt.Sprintf("%s: yours on credit, %d still owed (%d due %s)", capFirst(pl.Name), pl.Owes, min(pl.Install, pl.Owes), w.whenDay(pl.PayDue)), nil)
				add(fmt.Sprintf("   Pay %d toward it now", min(pl.Install, pl.Owes)), func(g *Game) string { return w.PayOnPlot(pl) })
			case pl.Owner == p.ID && pl.Tenant != 0:
				add(fmt.Sprintf("%s: yours, let to %s for %d a season", capFirst(pl.Name), w.nameOf(pl.Tenant), pl.TRent), nil)
				add("   End the tenancy", func(g *Game) string { return w.EndTenancy(pl) })
			case pl.Owner == p.ID:
				add(capFirst(pl.Name)+": yours", nil)
				if !pl.Leased {
					add(fmt.Sprintf("   Let it to a tenant (%d a season)", tenantRent(pl)), func(g *Game) string { return w.LetPlot(pl) })
				}
			case pl.Owner != 0:
				add(capFirst(pl.Name)+": taken", nil)
			default:
				add(fmt.Sprintf("Buy %s (%d coins)", pl.Name, pl.Price), func(g *Game) string { return w.BuyPlot(pl, false) })
				add(fmt.Sprintf("Lease %s (%d coins a season)", pl.Name, pl.Rent), func(g *Game) string { return w.BuyPlot(pl, true) })
				add(fmt.Sprintf("Buy %s on credit (%d down, then %d a season)", pl.Name, creditDown(pl), creditInstall(pl)), func(g *Game) string { return w.BuyPlotOnCredit(pl) })
			}
		}
		add("Back", func(g *Game) string { m.page = 0; return "" })
	case 5:
		for _, h := range w.Hearings {
			h := h
			if j, _ := w.judgeOf(h); !h.Done && j == p.ID && !h.Grave && h.Day <= w.dayIndex() {
				who := w.fullName(h.Accused)
				add(fmt.Sprintf("Rule on %s (%s; evidence %d%%): by custom", who, h.Crime, int(h.Evidence*100)), func(g *Game) string { return w.Rule(h, "custom") })
				add("   ... dismiss it", func(g *Game) string { return w.Rule(h, "dismiss") })
				add("   ... pardon them", func(g *Game) string { return w.Rule(h, "pardon") })
			}
		}
		for _, l := range w.hearingLines() {
			if len(items) < 14 {
				add(l, nil)
			}
		}
		add("Back", func(g *Game) string { m.page = 0; return "" })
	}
	m.l.items = items
	m.l.off = make([]bool, len(items))
	for i, f := range m.actions {
		m.l.off[i] = f == nil
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 130, 168, 380, 13, 10
	c := m.l.update(g)
	if c == -2 {
		if m.page != 0 {
			m.page = 0
			return false
		}
		return true
	}
	if c >= 0 && c < len(m.actions) && m.actions[c] != nil {
		msg := m.actions[c](g)
		if msg == "#close" {
			return true
		}
		if msg != "" {
			m.msg = msg
		}
	}
	return false
}

func (m *VillageMenu) Draw(g *Game, fb *Img) {
	w := g.W
	vp := w.pol()
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 110, 40, 420, 290)
	header(fb, 126, 48, "Village affairs")
	name := func(id int) string {
		if a := w.actorByID(id); a != nil {
			return a.Name
		}
		return "nobody"
	}
	var council []string
	for _, id := range vp.Council {
		council = append(council, name(id))
	}
	lines := []string{
		fmt.Sprintf("Thistledown is governed by its moot. Elder: %s. Council: %s. Captain of the watch: %s.", name(vp.Elder), strings.Join(council, ", "), name(vp.Captain)),
	}
	var laws []string
	for _, k := range []string{"leave", "tithe", "boil"} {
		if vp.Laws[k] || k == "boil" && w.boiling() {
			laws = append(laws, strings.ToLower(bylawNames[k]))
		}
	}
	if len(laws) > 0 {
		lines = append(lines, "Bylaws: "+strings.Join(laws, "; ")+".")
	}
	if len(vp.Tally) > 0 {
		lines = append(lines, "Last moot: "+strings.Join(vp.Tally, "; ")+".")
	}
	if vp.Standing {
		lines = append(lines, "Your name is down for the spring moot.")
	}
	y := 70
	for _, l := range lines {
		for _, ll := range e.Wrap(l, 390) {
			if y < 160 {
				fb.Text(126, y, ll, uiInk, 1)
				y += 10
			}
		}
		y += 2
	}
	m.l.draw(fb, uiInk)
	if m.msg != "" {
		yy := 302
		for i, ll := range e.Wrap(m.msg, 390) {
			if i < 2 {
				fb.Text(126, yy+i*10, ll, e.Hex(0x3a5a2a), 1)
			}
		}
	}
}

func removeInt(l []int, x int) []int {
	out := l[:0]
	for _, v := range l {
		if v != x {
			out = append(out, v)
		}
	}
	return out
}
