package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The search for the Awakening (BIRTH §142-143, THREADS 147). Some
// sleeping gifts lie too deep for lessons: Mira can feel them but not reach
// them. Only the one person in the world with the Awakening could wake one,
// and nobody in the valley knows who or where that is. A parent set on it
// asks: Mira, the travellers who pass through, the realm's news; they put
// coin aside; and when they have a lead and the fares, they take the child
// with them along the real roads, by caravan and coach, town by town, to
// look. The holder may be far off, unknown, unwilling, unable, unaware of
// what they have, or dead. Nothing moves them nearer to make a better
// story, and a family may come home with nothing.

// AwakeningSearch: a family's search, kept with the child it's for.
type AwakeningSearch struct {
	Parent  int
	Began   int      // the day
	State   string   // "asking", "saving", "travelling", "found", "failed", "given up"
	Leads   []string `json:",omitempty"` // places someone said
	Tried   []string `json:",omitempty"` // places looked in, and not found
	Clues   []string `json:",omitempty"` // what they've heard, and from whom
	Savings int      `json:",omitempty"`
	Outcome string   `json:",omitempty"`
}

// deepGift: a sleeping gift that lessons can't reach (fixed at birth).
func deepGift(a *Actor) bool {
	return a.P != nil && a.P.DeepGift && a.P.Gift != giftNone
}

// searchDay: the family's search, a day at a time.
func (w *World) searchDay() {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) {
		return
	}
	pd := p.P
	s := pd.Search
	if s == nil {
		w.maybeBeginSearch(p)
		return
	}
	par := w.actorByID(s.Parent)
	if par == nil || par.NPC == nil || par.NPC.Dead {
		if s.State == "asking" || s.State == "saving" {
			s.State, s.Outcome = "given up", "with nobody left to take you"
		}
		return
	}
	if s.State != "asking" && s.State != "saving" {
		return
	}
	day := w.dayIndex()
	key := fmt.Sprintf("search:%d:%d", p.ID, day)
	// asking: someone in the valley who's been about the realm
	if hash01(key+":ask") < 0.25 {
		w.searchClue(p, s, par, key)
	}
	// putting coin aside, a little each day, as the house can spare it
	if par.Coins > 25 {
		put := min(5, par.Coins-25)
		par.Coins -= put
		s.Savings += put
	}
	lead := w.searchLead(s)
	if lead == "" {
		if day-s.Began > 4*DaysPerYear {
			s.State, s.Outcome = "given up", "four years of asking, and nobody could say where"
			par.Say("We've asked everyone there is to ask. I'm sorry, love.", 4)
			w.Message("The search", fmt.Sprintf("%s has given up the search: four years of asking, and nobody could say where.", firstName(par.Name)))
		}
		return
	}
	s.State = "saving"
	legs := w.legsTo(w.Realm.Home().Name, lead)
	if len(legs) == 0 || len(w.legsTo(lead, w.Realm.Home().Name)) == 0 {
		// no road there, or none back: not a journey to take a child on
		s.Tried = append(s.Tried, lead)
		s.Clues = append(s.Clues, fmt.Sprintf("%s is beyond any road we could take there and back.", lead))
		return
	}
	cost := 0
	for _, l := range legs {
		cost += 2 * l.Price
	}
	if s.Savings+par.Coins < 2*cost || pd.Booking != nil || pd.Away != "" || pd.Journey != nil {
		return
	}
	// enough for there and back: the first leg is booked
	first := legs[0]
	d := w.nextDeparture(first)
	if w.seatsLeft(first, d) < 2 {
		return
	}
	take := min(s.Savings, 2*first.Price)
	s.Savings -= take
	par.Coins -= 2*first.Price - take
	pd.Booking = &Booking{Passage: first.ID, Day: d, Paid: 2 * first.Price, Guardian: par.ID, Family: true}
	s.State = "travelling"
	w.Message("The search", fmt.Sprintf("%s: \"We're going to %s. Someone there may be able to wake what's in you. The %s leaves %s; I'll walk you down.\"", firstName(par.Name), lead, serviceKinds[first.Kind], w.whenDay(d)))
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s set out with %s to look for the Awakening in %s.", p.Name, par.Name, lead), p.ID, par.ID)
}

// maybeBeginSearch: a parent who's been told the gift lies too deep for
// lessons, and who has the heart for it, begins.
func (w *World) maybeBeginSearch(p *Actor) {
	pd := p.P
	if !pd.MagicKnown || pd.awake() || !deepGift(p) || !pd.Codex["deep-gift"] {
		return
	}
	var par *Actor
	for _, id := range pd.Parents {
		a := w.actorByID(id)
		if a == nil || a.NPC == nil || a.NPC.Dead {
			continue
		}
		if a.NPC.Hopes == "mage" || parentingOf(a.NPC).Invest >= 0.6 {
			par = a
			break
		}
	}
	if par == nil {
		return
	}
	pd.Search = &AwakeningSearch{Parent: par.ID, Began: w.dayIndex(), State: "asking"}
	par.NPC.Remember(w, MemChild, p.ID, 0.8, fmt.Sprintf("swore to find whoever can wake what's in %s", firstName(p.Name)))
	w.Message("The search", fmt.Sprintf("%s: \"Mira says there's one person in the world who can wake a gift like yours. Nobody knows who. I'm going to find out.\"", firstName(par.Name)))
}

// searchClue: what someone tells them. True word comes only if word of the
// holder has really got about; otherwise rumour, which is often wrong.
func (w *World) searchClue(p *Actor, s *AwakeningSearch, par *Actor, key string) {
	h := w.Threads.Holder
	var src *Actor
	var cands []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a != par && (a.NPC.Role == RoleTraveller || a.NPC.Role == RoleMerchant || a.NPC.Role == RoleScholar || a.NPC.Role == RoleInnkeeper) {
			cands = append(cands, a)
		}
	}
	if len(cands) == 0 {
		return
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	src = cands[int(hash01(key+":who")*float64(len(cands)))%len(cands)]
	from := firstName(src.Name)
	switch {
	case h == nil:
	case h.Died != 0 && h.Known && hash01(key+":dead") < 0.5:
		s.Clues = append(s.Clues, fmt.Sprintf("%s: the one in %s who could wake gifts died %s.", from, h.Settlement, dateOfDay(h.Died)))
		s.State, s.Outcome = "failed", "the only one who could have, died before we found them"
		par.Say("...Dead. Before we ever got there. There's nobody else, Mira says.", 4)
		w.Message("The search", fmt.Sprintf("%s heard from %s that the one with the Awakening died %s. There's nobody else.", firstName(par.Name), from, dateOfDay(h.Died)))
		return
	case h.Died == 0 && h.ID == 0 && h.Known && hash01(key+":true") < 0.6:
		s.Clues = append(s.Clues, fmt.Sprintf("%s: there's someone in %s, %s, who wakes sleeping gifts.", from, h.Settlement, h.Name))
		s.Leads = appendUniqueStr(s.Leads, h.Settlement)
		return
	}
	// rumour: a town named, as often as not wrongly
	if w.Realm == nil || len(w.Realm.Settlements) == 0 || hash01(key+":rumour") < 0.5 {
		s.Clues = append(s.Clues, fmt.Sprintf("%s had never heard of such a thing.", from))
		return
	}
	var towns []*Settlement
	for _, t := range w.Realm.Settlements {
		if !t.Home && !t.Abandoned && (t.Kind == "town" || t.Kind == "city") {
			towns = append(towns, t)
		}
	}
	if len(towns) == 0 {
		return
	}
	t := towns[int(hash01(key+":town")*float64(len(towns)))%len(towns)]
	s.Clues = append(s.Clues, fmt.Sprintf("%s: they say there's a wise woman in %s who can do such things. Or was it a man.", from, t.Name))
	if !strContains(s.Tried, t.Name) {
		s.Leads = appendUniqueStr(s.Leads, t.Name)
	}
}

// searchLead: the next place to look.
func (w *World) searchLead(s *AwakeningSearch) string {
	for _, l := range s.Leads {
		if !strContains(s.Tried, l) {
			return l
		}
	}
	return ""
}

// legsTo: the passages from one place to another, by the fewest changes.
func (w *World) legsTo(from, to string) []*Passage {
	if from == to {
		return nil
	}
	type node struct {
		place string
		legs  []*Passage
	}
	seen := map[string]bool{from: true}
	q := []node{{from, nil}}
	for len(q) > 0 {
		n := q[0]
		q = q[1:]
		svc := w.servicesFrom(n.place)
		sort.Slice(svc, func(i, j int) bool { return svc[i].ID < svc[j].ID })
		for _, sv := range svc {
			if seen[sv.To] || sv.Kind == "sending" {
				continue
			}
			legs := append(append([]*Passage(nil), n.legs...), sv)
			if sv.To == to {
				return legs
			}
			seen[sv.To] = true
			q = append(q, node{sv.To, legs})
		}
	}
	return nil
}

// searchArrived: in a town on the search. The parent asks after the
// holder; then they go on, or home.
func (w *World) searchArrived(town string) string {
	p := w.Player
	s := p.P.Search
	if s == nil || s.State != "travelling" {
		return ""
	}
	par := w.actorByID(s.Parent)
	if par == nil {
		return ""
	}
	lead := w.searchLead(s)
	msg := ""
	if town == lead {
		msg = w.askAfterAwakening(town, par)
		if s.State == "travelling" {
			s.Tried = append(s.Tried, town)
		}
	}
	// on toward the lead, or home
	next := w.searchLead(s)
	if s.State != "travelling" || next == "" {
		next = w.Realm.Home().Name
	}
	if legs := w.legsTo(town, next); len(legs) > 0 && p.P.Booking == nil {
		leg := legs[0]
		d := w.nextDeparture(leg)
		fare := 2 * leg.Price
		take := min(s.Savings, fare)
		s.Savings -= take
		par.Coins -= fare - take
		p.P.Booking = &Booking{Passage: leg.ID, Day: d, Paid: fare, Guardian: par.ID, Family: true}
		msg += fmt.Sprintf(" %s has two seats on the %s to %s, %s.", firstName(par.Name), serviceKinds[leg.Kind], leg.To, w.whenDay(d))
	}
	if next == w.Realm.Home().Name && s.State == "travelling" {
		s.State = "asking" // home to ask again
	}
	return strings.TrimSpace(msg)
}

// askAfterAwakening: in a town, asking after someone who can wake a gift.
// What's found is what is: the holder lives here or not, and is as they
// are.
func (w *World) askAfterAwakening(town string, asker *Actor) string {
	p := w.Player
	s := p.P.Search
	h := w.Threads.Holder
	who := "You ask"
	if asker != nil && asker != p {
		who = firstName(asker.Name) + " asks"
	}
	if h == nil || h.Settlement != town || h.ID != 0 {
		return who + " at the inn and the market after anyone who can wake a sleeping gift. Nobody here has heard of such a person."
	}
	if h.Died != 0 {
		if s != nil {
			s.State, s.Outcome = "failed", "they died before we came"
		}
		return fmt.Sprintf("%s after %s. \"You've come too late. Buried %s.\" There's nobody else.", who, h.Name, dateOfDay(h.Died))
	}
	found := fmt.Sprintf("%s after anyone who can wake a gift, and is sent to %s's door.", who, h.Name)
	child := p
	if s == nil || !deepGift(child) && child.P.awake() {
		return found + " \"Who told you that?\" they say, and won't say more."
	}
	switch h.Way {
	case "unaware":
		s.State, s.Outcome = "failed", "the one they'd heard of didn't know they had any such power"
		return found + fmt.Sprintf(" %s laughs, kindly. \"Wake a gift? Me? I mend nets.\" They have no idea what's in them, and nothing happens.", h.Name)
	case "hidden", "refuses":
		s.State, s.Outcome = "failed", "the one with the power wouldn't use it"
		return found + fmt.Sprintf(" %s looks at the child for a long moment. \"No. I don't do that. I'm sorry you came so far.\"", h.Name)
	}
	pot, _, _ := w.potentialOf(child)
	if pot < 0.12 {
		s.State, s.Outcome = "failed", "there was too little there to wake"
		return found + fmt.Sprintf(" %s holds the child's hands and shakes their head. \"There's almost nothing there. I can't wake what isn't.\"", h.Name)
	}
	fee := 0
	if h.Way == "for a fee" {
		fee = 60
		if asker != nil && asker.Coins+s.Savings < fee {
			s.State, s.Outcome = "failed", "the price was more than the family had"
			return found + fmt.Sprintf(" \"Sixty coins.\" %s hasn't got it.", firstName(asker.Name))
		}
		take := min(s.Savings, fee)
		s.Savings -= take
		asker.Coins -= fee - take
	}
	// woken, as the child's own power
	pd := child.P
	pd.WakeLessons, pd.MagicKnown = 99, true
	w.ensurePower(child)
	h.Woken++
	s.State, s.Outcome = "found", fmt.Sprintf("%s of %s woke it", h.Name, town)
	pw := powerByID[pd.Power]
	w.magicLog(child, fmt.Sprintf("%s woke your gift in %s, with the Awakening.", h.Name, town))
	w.ChronicleKind(HDiscovery, 2, fmt.Sprintf("%s's gift was woken in %s by %s.", child.Name, town, h.Name), child.ID)
	name := "it"
	if pw != nil {
		name = pw.Name
	}
	return found + fmt.Sprintf(" %s takes the child's hands, and something deep down opens like a door. The %s is awake: %s.", h.Name, AffNames[pd.Aff], name)
}

func appendUniqueStr(l []string, s string) []string {
	if strContains(l, s) {
		return l
	}
	return append(l, s)
}

func strContains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// searchText: where the search stands, for the journal.
func (w *World) searchText() []string {
	p := w.Player
	s := p.P.Search
	if s == nil {
		return nil
	}
	par := w.nameOf(s.Parent)
	out := []string{fmt.Sprintf("The search for the Awakening, with %s, since %s: %s.", par, dateOfDay(s.Began), s.State)}
	for _, c := range s.Clues[max(0, len(s.Clues)-4):] {
		out = append(out, "  "+c)
	}
	if len(s.Tried) > 0 {
		out = append(out, "  Looked in: "+strings.Join(s.Tried, ", ")+".")
	}
	if s.Savings > 0 {
		out = append(out, fmt.Sprintf("  Put aside for the fares: %d coins.", s.Savings))
	}
	if s.Outcome != "" {
		out = append(out, "  "+capFirst(s.Outcome)+".")
	}
	_ = math.Abs
	return out
}
