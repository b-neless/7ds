package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Justice, from the arrest to life afterwards.
//
// The Wardens are the guards and the investigators: they work a case a
// clue a day, and when the evidence they hold narrows to one person they
// bring that person before a hearing (they don't simply know: a case with
// too little evidence goes cold). A confession does it too. Hearings sit
// at the Warden Post at ten bells: the elder judges the village's own
// small wrongs; the crown's magistrate rides out from Kingsbridge for
// anything graver. The gaoler keeps the cells.
//
// A judge weighs what's actually there: the clues that fit the accused
// and no one else, a confession, the accused's past, and whoever speaks
// for them (you can, if you're known and trusted). The outcomes are the
// valley's customs: dismissed for want of evidence; a fine; compensation
// to the one wronged, worked off if there's no coin; days in the cells;
// a pardon; and reconciliation, an apology made before the village. The
// elder may pardon a first offence at the spring moot.
//
// After it, people go on. An offender pays off what they owe week by
// week and the one they wronged forgives them when it's paid; the elder
// finds paid work for those who stole from hunger; the village's trust
// comes back with time; someone shunned may move away; and two years
// without trouble and a record is spent, and they can stand at the moot
// again. The same goes for you.

type Hearing struct {
	ID        int
	Accused   int
	Victim    int `json:",omitempty"`
	Crime     string
	Case      int     `json:",omitempty"`
	Evidence  float64 // 0..1, what the Wardens hold
	Confessed bool    `json:",omitempty"`
	Day       int     // the day index it sits
	Grave     bool    `json:",omitempty"` // for the magistrate
	Advocate  int     `json:",omitempty"` // who speaks for the accused
	Value     int     `json:",omitempty"` // what was taken, in coin
	Repaid    bool    `json:",omitempty"` // restitution already made
	Witnesses []int   `json:",omitempty"` // whoever's word the case rests on
	Verdict   string  `json:",omitempty"` // dismissed, guilty, pardoned
	Outcome   string  `json:",omitempty"`
	Done      bool    `json:",omitempty"`
}

// Conviction: a mark on someone's record.
type Conviction struct {
	Day   int
	Crime string
	Spent bool `json:",omitempty"`
}

const hearingHour = 10

var magistrates = []string{"Magistrate Hollin Vere", "Magistrate Ada Thorncross", "Magistrate Ewan Lark"}

// magistrate: the crown's justice for the valley this year.
func (w *World) magistrate() string {
	return magistrates[w.Year()%len(magistrates)]
}

// judgeOf: who sits.
func (w *World) judgeOf(h *Hearing) (int, string) {
	if h.Grave {
		return 0, w.magistrate()
	}
	vp := w.pol()
	if a := w.actorByID(vp.Elder); a != nil {
		return a.ID, a.Name
	}
	return 0, w.magistrate()
}

// gaoler: the Warden who keeps the cells.
func (w *World) gaoler() *Actor {
	var best *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && !a.NPC.Dead && !a.Removed && (best == nil || a.ID > best.ID) {
			best = a
		}
	}
	return best
}

// summon: a hearing set for tomorrow at ten.
func (w *World) summon(accused *Actor, victim int, crime string, evidence float64, confessed bool, value int, caseID int) *Hearing {
	for _, h := range w.Hearings {
		if !h.Done && h.Accused == accused.ID && h.Crime == crime {
			return h
		}
	}
	w.nextHearing++
	h := &Hearing{ID: w.nextHearing, Accused: accused.ID, Victim: victim, Crime: crime, Evidence: evidence, Confessed: confessed, Day: w.dayIndex() + 1, Value: value, Case: caseID}
	h.Grave = crime == "assault" || crime == "kidnapping" || crime == "murder"
	if h.Grave {
		h.Day = w.dayIndex() + 3 // the magistrate's ride out
	}
	if cs := w.caseByID(caseID); cs != nil && caseID != 0 {
		for _, cl := range cs.Clues {
			if cl.Holder != 0 && cl.Holder != accused.ID && hasInt(cl.Matches, accused.ID) && !hasInt(h.Witnesses, cl.Holder) {
				h.Witnesses = append(h.Witnesses, cl.Holder)
			}
		}
	}
	// a friend or kin who's well thought of may speak for them
	if !confessed {
		var best *Actor
		bestAff := 40.0
		for _, o := range w.Actors {
			n := o.NPC
			if n == nil || o.Kind != KNPC || o == accused || o.ID == victim || n.Dead || o.Removed || isChild(o) || n.Role == RoleWarden || hasInt(h.Witnesses, o.ID) {
				continue
			}
			if r := n.Rel[accused.ID]; r != nil && r.Aff > bestAff && w.standing(o) > 10 {
				best, bestAff = o, r.Aff
			}
		}
		if best != nil {
			h.Advocate = best.ID
		}
	}
	w.Hearings = append(w.Hearings, h)
	_, judge := w.judgeOf(h)
	w.PostNotice(fmt.Sprintf("Day %d: %s is to answer for %s before %s at the Warden Post, at ten bells on day %d.", w.Day(), accused.Name, crime, judge, h.Day+1-w.DayOffset))
	return h
}

// SpeakFor: the player will speak for the accused.
func (w *World) SpeakFor(h *Hearing) string {
	p := w.Player
	if h.Accused == p.ID {
		return "You can't speak for yourself as an advocate. Plead, or find someone who will."
	}
	h.Advocate = p.ID
	a := w.actorByID(h.Accused)
	if a != nil && a.NPC != nil {
		a.NPC.R(p.ID).Aff = math.Min(100, a.NPC.R(p.ID).Aff+8)
	}
	return "You'll speak for them at the hearing. Be at the Warden Post at ten bells."
}

// advocacy: how much an advocate's word weighs.
func (w *World) advocacy(h *Hearing) float64 {
	if h.Advocate == 0 {
		return 0
	}
	adv := w.actorByID(h.Advocate)
	if adv == nil {
		return 0
	}
	s := w.standing(adv)
	if adv == w.Player {
		fame := 0.0
		if adv.P.Fame != nil {
			fame = adv.P.Fame[w.Over.Name]
		}
		s += fame
		if !w.atHearing(adv) {
			return 0 // an advocate who doesn't come says nothing
		}
	}
	return math.Max(0, math.Min(0.3, s/150))
}

func (w *World) atHearing(a *Actor) bool {
	post := w.BuildingByKind(BWarden)
	return post != nil && w.BuildingAt(a.Map, a.X, a.Y) == post
}

// recordOf: someone's unspent convictions.
func (w *World) recordOf(id int) []*Conviction {
	var l []*Conviction
	for _, c := range w.Records[id] {
		if !c.Spent {
			l = append(l, c)
		}
	}
	return l
}

// decide: the ruling. The judge weighs the evidence; then, if guilty,
// chooses among the customs.
func (w *World) decide(h *Hearing) {
	a := w.actorByID(h.Accused)
	if a == nil {
		h.Done, h.Verdict, h.Outcome = true, "dismissed", "the accused is gone"
		return
	}
	judgeID, judge := w.judgeOf(h)
	weight := h.Evidence
	if h.Confessed {
		weight = 1
	}
	weight -= w.advocacy(h)
	past := len(w.recordOf(a.ID))
	switch {
	case weight < 0.6:
		h.Verdict = "dismissed"
		h.Outcome = "dismissed for want of evidence"
	case past == 0 && !h.Grave && w.pardonable(a):
		h.Verdict = "pardoned"
		h.Outcome = "pardoned, a first offence, on condition of an apology to " + w.fullName(h.Victim) + " before the village"
		w.reconcile(a, h.Victim, 10)
	default:
		h.Verdict = "guilty"
		var parts []string
		comp := max(2, h.Value*2)
		if h.Victim != 0 && !h.Repaid {
			parts = append(parts, fmt.Sprintf("to pay %s %d coins in compensation", w.fullName(h.Victim), comp))
			w.owe(a, h.Victim, comp)
		}
		fine := 0
		switch {
		case h.Grave:
			fine = 25
		case past > 0:
			fine = 10 + 5*past
		}
		if fine > 0 {
			parts = append(parts, fmt.Sprintf("a fine of %d coins", fine))
			w.payFine(a, fine)
		}
		if w.Records == nil {
			w.Records = map[int][]*Conviction{}
		}
		if past >= 2 && a.NPC != nil {
			// the valley's oldest custom for the thrice-caught: sent over
			// the hills, to begin again somewhere they aren't known
			parts = append(parts, "to go over the hills and not come back within the year")
			h.Outcome = strings.Join(parts, ", ")
			w.Records[a.ID] = append(w.Records[a.ID], &Conviction{Day: w.dayIndex(), Crime: h.Crime})
			w.MoveAway(a, "over the hills")
			h.Done = true
			w.PostNotice(fmt.Sprintf("Day %d: %s heard the charge of %s against %s: %s.", w.Day(), judge, h.Crime, a.Name, h.Outcome))
			w.ChronicleKind(HCrime, 2, fmt.Sprintf("%s was sent over the hills for %s.", a.Name, h.Crime), a.ID)
			return
		}
		days := 0
		if h.Grave {
			days = 5
		} else if past >= 1 {
			days = 2 * past
		}
		if days > 0 {
			parts = append(parts, fmt.Sprintf("%d days in the cells", days))
			w.imprison(a, days)
		}
		if days == 0 && fine == 0 {
			parts = append(parts, "an apology made before the village")
			w.reconcile(a, h.Victim, 5)
		}
		h.Outcome = strings.Join(parts, ", ")
		if w.Records == nil {
			w.Records = map[int][]*Conviction{}
		}
		w.Records[a.ID] = append(w.Records[a.ID], &Conviction{Day: w.dayIndex(), Crime: h.Crime})
		w.trustFalls(a)
		if a.NPC != nil && a.Coins < 3 && !h.Grave {
			w.findWork(a)
		}
	}
	h.Done = true
	text := fmt.Sprintf("%s heard the charge of %s against %s: %s.", judge, h.Crime, a.Name, h.Outcome)
	if len(h.Witnesses) > 0 && !h.Confessed {
		var ws []string
		for _, id := range h.Witnesses {
			ws = append(ws, w.fullName(id))
		}
		text += " Witnesses: " + strings.Join(ws, ", ") + "."
	}
	if h.Advocate != 0 {
		text += fmt.Sprintf(" %s spoke for the accused.", w.fullName(h.Advocate))
	}
	w.PostNotice(fmt.Sprintf("Day %d: %s", w.Day(), text))
	w.ChronicleKind(HCrime, 2, text, a.ID)
	if judgeID != 0 {
		if j := w.actorByID(judgeID); j != nil && j.NPC != nil && a.NPC != nil {
			if h.Verdict == "guilty" {
				a.NPC.R(judgeID).Aff -= 5
			} else {
				a.NPC.R(judgeID).Aff += 5
			}
		}
	}
	if a == w.Player {
		w.Toast(text, 0xffd0a0)
	}
}

func (w *World) fullName(id int) string {
	if a := w.actorByID(id); a != nil {
		return a.Name
	}
	return "the one wronged"
}

// pardonable: a first offence by someone the village thinks well of, or
// who stole from hunger.
func (w *World) pardonable(a *Actor) bool {
	return w.standing(a) > 15 || a.Coins < 3
}

func (w *World) payFine(a *Actor, n int) {
	paid := min(a.Coins, n)
	a.Coins -= paid
	if n > paid {
		w.owe(a, 0, n-paid) // owed to the village
	}
}

func (w *World) imprison(a *Actor, days int) {
	if a == w.Player {
		w.Crime.Jailed = float64(days) * 1440
		if post := w.BuildingByKind(BWarden); post != nil {
			x, y := tileCenter(87, 41)
			w.Teleport(a, post.Map, x, y)
		}
		return
	}
	if a.NPC != nil {
		w.JailNPC(a, float64(days)*1440, "sentenced")
		a.NPC.Sentenced = true
		if g := w.gaoler(); g != nil && g != a {
			w.PostNotice(fmt.Sprintf("Day %d: %s has %s in the cells for %d days.", w.Day(), g.Name, a.Name, days))
		}
	}
}

// owe: a debt to be paid off.
func (w *World) owe(a *Actor, to, n int) {
	w.Debts = append(w.Debts, &Debt{From: a.ID, To: to, Left: n, Since: w.dayIndex()})
}

type Debt struct {
	From, To int
	Left     int
	Since    int
	Paid     bool `json:",omitempty"`
}

// reconcile: the apology, and the one wronged softens.
func (w *World) reconcile(a *Actor, victim int, amt float64) {
	v := w.actorByID(victim)
	if v == nil || v.NPC == nil {
		return
	}
	r := v.NPC.R(a.ID)
	r.Aff = math.Min(100, r.Aff+amt)
	r.Resent = math.Max(0, r.Resent-amt)
}

// trustFalls: a conviction costs someone the village's trust.
func (w *World) trustFalls(a *Actor) {
	for _, o := range w.Actors {
		if o.NPC != nil && o != a && !o.NPC.Dead && o.Kind == KNPC {
			r := o.NPC.R(a.ID)
			r.Trust = math.Max(0, r.Trust-12)
			r.Respect = math.Max(-100, r.Respect-6)
		}
	}
}

// findWork: the elder finds paid work for someone who stole from hunger.
func (w *World) findWork(a *Actor) {
	n := a.NPC
	if n == nil || n.Wage > 0 {
		return
	}
	employer := w.farmer()
	if employer == nil || employer == a {
		return
	}
	n.Wage, n.Employer = 3, employer.ID
	w.PostNotice(fmt.Sprintf("Day %d: The elder has found %s paid work with %s.", w.Day(), a.Name, employer.Name))
}

// planLabour: the afternoon's hours in the employer's fields.
func (w *World) planLabour(a *Actor) *Activity {
	n := a.NPC
	h := w.Hour()
	if h < 13 || h >= 16 || w.IsRestDay() {
		return nil
	}
	emp := w.actorByID(n.Employer)
	if emp == nil {
		n.Wage, n.Employer = 0, 0
		return nil
	}
	n.Worked = w.dayIndex()
	crate := w.objNamedKind(w.Over, OCrate, 32, 59)
	return &Activity{Kind: ActWork, Label: "labouring for " + firstName(emp.Name), Loop: func(w *World, a *Actor) []*Step {
		var crops []*Object
		for _, o := range w.Over.Objects {
			if o.Kind == OCrop && !o.Hidden && !o.Planted && !w.fallowRow(o) {
				crops = append(crops, o)
			}
		}
		return w.fieldSteps(a, crops, crate)
	}, Until: float64(w.dayIndex())*1440 + 16*60, Interruptible: true}
}

// justiceDay: hearings sit; debts are paid; trust mends; records are spent.
func (w *World) justiceDay() {
	today := w.dayIndex()
	// wages for the days put in
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Wage == 0 || n.Dead || a.Removed || n.Worked < today-1 {
			continue
		}
		if emp := w.actorByID(n.Employer); emp != nil {
			pay := min(emp.Coins, n.Wage)
			emp.Coins -= pay
			a.Coins += pay
		}
	}
	// debts paid off a little at a time
	for _, d := range w.Debts {
		if d.Paid {
			continue
		}
		a := w.actorByID(d.From)
		if a == nil || a.NPC != nil && (a.NPC.Dead || a.Removed && a.NPC.Away != "") {
			d.Paid = true // written off
			continue
		}
		pay := min(d.Left, max(0, a.Coins-4), 3)
		if a == w.Player {
			pay = 0 // you pay yours yourself (Make amends)
			if today-d.Since == DaysPerYear/2 && d.To != 0 {
				w.Toast(fmt.Sprintf("You still owe %s %d coins. The Wardens haven't forgotten.", w.fullName(d.To), d.Left), 0xffa070)
				if v := w.actorByID(d.To); v != nil && v.NPC != nil {
					v.NPC.R(a.ID).Aff -= 5
				}
			}
		}
		if pay > 0 {
			a.Coins -= pay
			d.Left -= pay
			if v := w.actorByID(d.To); v != nil {
				v.Coins += pay
			}
		}
		if d.Left <= 0 {
			d.Paid = true
			w.reconcile(a, d.To, 15)
			if d.To != 0 {
				w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s has made good what they owed %s.", a.Name, w.fullName(d.To)), a.ID)
			}
		}
	}
	// the work lasts until they're square and on their feet
	for _, a := range w.Actors {
		if n := a.NPC; n != nil && n.Wage > 0 && a.Coins >= 15 {
			owes := false
			for _, d := range w.Debts {
				owes = owes || !d.Paid && d.From == a.ID
			}
			if !owes {
				n.Wage, n.Employer = 0, 0
			}
		}
	}
	// trust comes back with time; records are spent after two years
	for _, id := range sortedKeys(w.Records) {
		recs := w.Records[id]
		a := w.actorByID(id)
		if a == nil {
			continue
		}
		last := 0
		for _, c := range recs {
			last = max(last, c.Day)
		}
		if today-last > 2*DaysPerYear {
			for _, c := range recs {
				if !c.Spent {
					c.Spent = true
					w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s has kept out of trouble two years; the old charge is spent.", a.Name), a.ID)
				}
			}
		}
		if len(w.recordOf(id)) > 0 {
			for _, o := range w.Actors {
				if o.NPC != nil && o != a {
					if r := o.NPC.Rel[id]; r != nil && r.Trust < 40 {
						r.Trust += 0.1
					}
				}
			}
			// shunned, they may leave
			if a.NPC != nil && !a.Removed && !a.NPC.Jailed && w.standing(a) < -20 && hash01(fmt.Sprintf("leave:%d:%d", id, today)) < 0.01 {
				w.MoveAway(a, "Kingsbridge")
			}
		}
	}
	// the hearings due today are held at ten (see justiceTick); any left
	// from a day that passed unattended are decided in their absence
	for _, h := range w.Hearings {
		if !h.Done && h.Day < today {
			w.decide(h)
		}
	}
	if len(w.Hearings) > 40 {
		w.Hearings = w.Hearings[len(w.Hearings)-40:]
	}
}

// justiceTick: each minute: at ten bells the court sits.
func (w *World) justiceTick() {
	if w.Hour() < hearingHour+0.5 {
		return
	}
	for _, h := range w.Hearings {
		if h.Done || h.Day != w.dayIndex() {
			continue
		}
		if judgeID, _ := w.judgeOf(h); judgeID == w.Player.ID && !h.Grave {
			continue // you're the judge: rule in Village affairs
		}
		w.decide(h)
	}
}

// planHearing: the accused, the judge, the one wronged and the Wardens go.
func (w *World) planHearing(a *Actor) *Activity {
	h := w.Hour()
	if h < hearingHour-0.5 || h >= hearingHour+0.6 {
		return nil
	}
	post := w.BuildingByKind(BWarden)
	if post == nil {
		return nil
	}
	for _, hr := range w.Hearings {
		if hr.Done || hr.Day != w.dayIndex() {
			continue
		}
		judgeID, _ := w.judgeOf(hr)
		if a.ID == hr.Accused || a.ID == hr.Victim || a.ID == judgeID || a.ID == hr.Advocate || hasInt(hr.Witnesses, a.ID) || a.NPC.Role == RoleWarden && a.NPC.BlockAt(h) == ActWork {
			x, y := post.Center()
			end := math.Floor(w.Clock/1440)*1440 + (hearingHour+0.6)*60
			act := newAct(ActCeremony, "at the hearing", goTo(post.Map, x+float64(a.ID%5-2)*10, y), useTick(AnIdle, HNone, 40, nil, nil))
			act.Until = end
			return act
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Bringing cases to a hearing

// wardensBringCase: when the Wardens' clues fit one person only, they
// bring them in. A thinner case goes cold.
func (w *World) wardensBringCase(cs *Case) bool {
	sus := w.caseSuspects(cs, true)
	if len(sus) != 1 || sus[0] == w.Player {
		return false
	}
	held, fit := 0, 0
	for _, cl := range cs.Clues {
		if cl.Wardens {
			held++
			if hasInt(cl.Matches, sus[0].ID) {
				fit++
			}
		}
	}
	ev := 0.4 + 0.15*float64(fit)
	cs.State = CaseSolved
	cs.Solver = "the Wardens"
	w.summon(sus[0], cs.Victim, "theft", math.Min(1, ev), false, cs.Count*3, cs.ID)
	return true
}

// confessionHearing: a confession (to you) goes to the elder for sentence.
func (w *World) confessionHearing(cs *Case, culprit *Actor) {
	w.summon(culprit, cs.Victim, "theft", 1, true, cs.Count*3, cs.ID).Repaid = true
}

// ---------------------------------------------------------------------------
// You, before the law and after

// compensationOrders: when you're taken in, the cases the Wardens hold
// against you are settled, and you're ordered to compensate whoever you
// wronged: a debt you pay yourself (Make amends).
func (w *World) compensationOrders() {
	p := w.Player
	for _, cs := range w.Cases {
		if cs.Culprit != p.ID || cs.State != CaseOpen || cs.Victim == 0 {
			continue
		}
		cs.State, cs.Solver = CaseSolved, "the Wardens"
		n := 6 + 3*cs.Count
		w.owe(p, cs.Victim, n)
		w.Toast(fmt.Sprintf("The Wardens order you to compensate %s: %d coins.", w.fullName(cs.Victim), n), 0xffd0a0)
		w.PostNotice(fmt.Sprintf("Day %d: %s is ordered to pay %s %d coins for the trouble at %s.", w.Day(), p.Name, w.fullName(cs.Victim), n, cs.Place))
	}
}

// MakeAmends: pay what you owe, and apologise to whoever you wronged.
func (w *World) MakeAmends(v *Actor) string {
	p := w.Player
	total := 0
	for _, d := range w.Debts {
		if !d.Paid && d.From == p.ID && d.To == v.ID {
			total += d.Left
		}
	}
	if total == 0 {
		return "\"You don't owe me anything.\""
	}
	if p.Coins < total {
		return fmt.Sprintf("\"It's %d you owe me. Come back when you have it.\"", total)
	}
	p.Coins -= total
	v.Coins += total
	for _, d := range w.Debts {
		if !d.Paid && d.From == p.ID && d.To == v.ID {
			d.Left, d.Paid = 0, true
		}
	}
	w.reconcile(p, v.ID, 20)
	w.Crime.Level = math.Max(0, w.Crime.Level-0.5)
	return fmt.Sprintf("You pay %s the %d coins and say you're sorry. %s looks at you a long moment. \"All right. We're square.\"", firstName(v.Name), total, capFirst(v.NPC.prn()))
}

// MakeGood: compensation, unasked by any court, to someone you stole from.
func (w *World) MakeGood(v *Actor, m *Memory) string {
	p := w.Player
	if p.Coins < 10 {
		return "You haven't the coin."
	}
	p.Coins -= 10
	v.Coins += 10
	m.Str = 0
	r := v.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+15)
	r.Trust = math.Min(100, r.Trust+10)
	v.NPC.Remember(w, MemApology, p.ID, 0.5, "paid back what was taken")
	w.Crime.Level = math.Max(0, w.Crime.Level-0.5)
	return fmt.Sprintf("You put ten coins in %s's hand and say what you took. %s weighs the coins, and you. \"Well. That's more than most would do.\"", firstName(v.Name), capFirst(v.NPC.prn()))
}

// PetitionPardon: ask the elder to pardon you.
func (w *World) PetitionPardon() string {
	p := w.Player
	rec := w.recordOf(p.ID)
	if len(rec) == 0 && w.Crime.Jailed <= 0 {
		return "There's nothing to pardon."
	}
	vp := w.pol()
	elder := w.actorByID(vp.Elder)
	if elder == nil || elder == p {
		return "There's no elder to ask."
	}
	for _, d := range w.Debts {
		if !d.Paid && d.From == p.ID {
			return "\"Make good what you owe first. Then ask me.\""
		}
	}
	r := elder.NPC.R(p.ID)
	if len(rec) > 1 || r.Aff+r.Respect < 30 {
		return "\"No. Not yet. Show us you've changed.\""
	}
	for _, c := range rec {
		c.Spent = true
	}
	w.Crime.Jailed = 0
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s pardoned %s.", elder.Name, p.Name), p.ID)
	return fmt.Sprintf("%s hears you out, and nods. \"Pardoned. Don't make me regret it.\"", elder.Name)
}

func sortedKeys(m map[int][]*Conviction) []int {
	var l []int
	for k := range m {
		l = append(l, k)
	}
	sort.Ints(l)
	return l
}

// recordWords: what the village remembers of someone's past.
func (w *World) recordWords(a *Actor) string {
	all := w.Records[a.ID]
	if len(all) == 0 {
		return ""
	}
	if len(w.recordOf(a.ID)) == 0 {
		return firstName(a.Name) + "? There was trouble once, years back. They made it right. That's all behind them."
	}
	c := all[len(all)-1]
	return fmt.Sprintf("%s was up before the court for %s, not long since. Give it time.", firstName(a.Name), c.Crime)
}

// hearingLines: the court's business, for Village affairs.
func (w *World) hearingLines() []string {
	var l []string
	hs := append([]*Hearing(nil), w.Hearings...)
	sort.SliceStable(hs, func(i, j int) bool { return hs[i].Day > hs[j].Day })
	for _, h := range hs {
		a := w.fullName(h.Accused)
		if h.Done {
			l = append(l, fmt.Sprintf("%s, %s: %s.", a, h.Crime, h.Outcome))
		} else {
			_, judge := w.judgeOf(h)
			l = append(l, fmt.Sprintf("%s, %s: before %s on day %d at ten.", a, h.Crime, judge, h.Day+1-w.DayOffset))
		}
	}
	return l
}

// Rule: the player, as elder, decides a hearing.
func (w *World) Rule(h *Hearing, verdict string) string {
	if j, _ := w.judgeOf(h); j != w.Player.ID || h.Done {
		return "That's not yours to rule on."
	}
	a := w.actorByID(h.Accused)
	if a == nil {
		return ""
	}
	switch verdict {
	case "dismiss":
		h.Verdict, h.Outcome, h.Done = "dismissed", "dismissed by the elder", true
	case "pardon":
		h.Verdict, h.Outcome, h.Done = "pardoned", "pardoned by the elder, with an apology to "+w.fullName(h.Victim), true
		w.reconcile(a, h.Victim, 10)
	default:
		w.decide(h) // the customs, applied as they stand
		if h.Verdict == "dismissed" {
			return "The evidence won't bear it: by custom it's dismissed."
		}
		return "Guilty: " + h.Outcome + "."
	}
	w.PostNotice(fmt.Sprintf("Day %d: The elder heard the charge of %s against %s: %s.", w.Day(), h.Crime, a.Name, h.Outcome))
	w.ChronicleKind(HCrime, 2, fmt.Sprintf("%s, as elder, heard the charge against %s: %s.", w.Player.Name, a.Name, h.Outcome), a.ID)
	w.Player.P.GrowSkill("leadership", 1)
	// the village watches how you judge
	for _, o := range w.householdHeads() {
		if verdict == "pardon" && len(w.recordOf(a.ID)) > 0 {
			o.NPC.R(w.Player.ID).Respect -= 2 // soft on the twice-caught
		}
	}
	return capFirst(h.Outcome) + "."
}
