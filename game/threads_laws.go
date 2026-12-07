package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The ten Legendary Laws (THREADS §34-38). They belong to the realm's
// myths, and nobody living has one: they are never woken, inherited,
// learned, found or made by the world. Only the realm's keeper (SIN) can
// give one, to you or someone chosen, and take it away again.
//
// A Law is a condition with a judgement. Its holder places a Mark on
// someone (Ability I): from then on the Law watches what that person
// actually does, not what anyone guesses. A broken condition is only
// noted, and the holder feels it, until the holder pronounces Judgement on
// them (Ability II): then the next breach, or one already on record, brings
// the Law's penalty. A Dominion (Ability III) lays the condition, binding
// at once, over everyone in a place for a while. Each penalty is a status
// like any other, reversible and saved; nobody is ever removed from the
// world by one. Every activation is recorded with its cause, applies once,
// and never itself sets off another.

// The conditions, and the real events that break them.
const (
	LawTruth        = 121 // a deliberate lie (Veracity VLie), never a mistake or a silence
	LawPeace        = 122 // killing someone with your own hand
	LawCompassion   = 123 // a blow struck in hatred (a real grudge, or at someone down or yielding)
	LawFaith        = 124 // the sworn oath: no crime against the valley's law
	LawRest         = 125 // magic forced from a reserve already near empty
	LawSilence      = 126 // telling of the holder's own deeds
	LawAllegiance   = 127 // acting against the holder: a blow, or a crime against them
	LawPatience     = 128 // striking first, at someone who hadn't struck you
	LawPurity       = 129 // keeping a Hollow shard (the corruption's own stuff)
	LawSelflessness = 130 // taking what's another's, or selling your magic
)

var lawBreach = map[int]string{
	LawTruth: "lie", LawPeace: "kill", LawCompassion: "hate", LawFaith: "crime", LawRest: "overexert",
	LawSilence: "speak", LawAllegiance: "betray", LawPatience: "strikefirst", LawPurity: "corruption", LawSelflessness: "acquire",
}

var lawCondition = map[int]string{
	LawTruth:        "not to tell a deliberate lie",
	LawPeace:        "not to kill anyone with their own hand",
	LawCompassion:   "not to strike anyone in hatred",
	LawFaith:        "the oath sworn: to break none of the valley's laws",
	LawRest:         "not to force magic from a reserve near empty",
	LawSilence:      "not to speak of what the holder has done",
	LawAllegiance:   "not to act against the holder",
	LawPatience:     "not to strike first",
	LawPurity:       "not to keep anything of the Hollow",
	LawSelflessness: "not to take what is another's, nor sell their magic",
}

// lawPenalty: each Law's judgement: a status, and how long (seconds).
var lawPenalty = map[int]struct {
	St   string
	Dur  float64
	Text string
}{
	LawTruth:        {"stone", 1440, "turns to stone where they stand"},
	LawPeace:        {"lifeless", 3 * 1440, "is struck through with a deathly weakness"},
	LawCompassion:   {"stayed", 600, "finds the blow taken out of them"},
	LawFaith:        {"oathcurse", 4 * 1440, "is cursed for the broken oath"},
	LawRest:         {"sealed", 1440, "feels their magic sealed away"},
	LawSilence:      {"mute", 1440, "loses their voice"},
	LawAllegiance:   {"bound", 1440, "can no longer lift a hand against the holder"},
	LawPatience:     {"agony", 600, "doubles over in a pain with no wound"},
	LawPurity:       {"hollowsick", 3 * 1440, "is taken by the Hollow sickness"},
	LawSelflessness: {"content", 3 * 1440, "finds they want nothing more than they have"},
}

// lawPenaltyKeys: the statuses only a Law gives; ordinary magic can't
// undo them.
func lawPenaltyKey(k string) bool {
	for _, p := range lawPenalty {
		if p.St == k {
			return true
		}
	}
	return false
}

// LawMark: a Law's condition on someone, or (a Dominion) over a place.
type LawMark struct {
	ID       int
	Law      int
	Holder   int
	Target   int     `json:",omitempty"` // 0 for a Dominion
	Binding  bool    `json:",omitempty"` // judgement pronounced
	Placed   float64 // the absolute minute
	Until    float64 // when it lapses
	Map      string  `json:",omitempty"` // a Dominion's place
	X, Y, R  float64 `json:",omitempty"`
	Breaches int     `json:",omitempty"` // noted, not yet judged
	Judged   int     `json:",omitempty"`
}

// LawEvent: one activation, with its cause.
type LawEvent struct {
	At      float64 // the absolute minute
	Law     int
	Who     int
	Name    string
	Breach  string
	Source  string // which mark or dominion, and whose
	Outcome string // noted, or the judgement given
}

// LawGrant: the keeper's grants, kept as provenance.
type LawGrant struct {
	Law     int
	Who     int
	Name    string
	At      float64
	Removed float64 `json:",omitempty"`
}

// LawState: everything the Laws have done.
type LawState struct {
	Marks  []*LawMark  `json:",omitempty"`
	Events []*LawEvent `json:",omitempty"`
	Grants []*LawGrant `json:",omitempty"`
	NextID int         `json:",omitempty"`
}

var Laws []*PowerDef
var lawByID = map[int]*PowerDef{}

func init() {
	mk := func(id int, name, mark, judge, dom, markD, judgeD, domD string) *PowerDef {
		return &PowerDef{ID: id, Name: name, Class: "Legendary Law", Aff: []Affinity{AffRadiance}, Tier: -1, Uses: "granted only by the realm's keeper", Limits: "a condition must be really broken", Moves: [3]MoveDef{
			{Name: mark, Kit: "lawmark", Cost: 10, CD: 5, B: 3, Desc: markD},
			{Name: judge, Kit: "lawjudge", Cost: 25, CD: 10, B: 3, Desc: judgeD},
			{Name: dom, Kit: "lawdomain", Cost: 60, CD: 120, B: 10, Dur: 1440, Desc: domD},
		}}
	}
	Laws = []*PowerDef{
		mk(LawTruth, "Law of Truth", "Truthmark", "Stone Judgement", "Dominion of Truth", "A truth condition on the person before you: the Law notes every lie they knowingly tell.", "Judgement on someone marked: a deliberate lie turns them to stone for a day (never a mistake, a guess or a silence).", "For a day, everyone within ten paces of here is under the Law of Truth."),
		mk(LawPeace, "Law of Peace", "Peace Mark", "Peace's Judgement", "Dominion of Peace", "Forbids the one before you to kill with their own hand.", "Judgement: a killing by their own hand leaves them deathly weak for three days. Accidents and deaths they didn't cause never count.", "For a day, a place where no one may kill."),
		mk(LawCompassion, "Law of Compassion", "Compassion Mark", "Hostility Suppression", "Dominion of Compassion", "Notes any blow they strike in hatred: at someone they truly hate, or someone already down or yielding.", "Judgement: a blow struck in hatred is taken out of their hands, and they can't strike for a while.", "For a day, a place where blows struck in hatred fail."),
		mk(LawFaith, "Law of Faith", "Sacred Oath", "Oath Judgement", "Dominion of Faith", "The one before you swears an oath before the Law: to break none of the valley's laws.", "Judgement: a broken oath brings a curse that saps them for days.", "For a day, everyone here is held to the oath."),
		mk(LawRest, "Law of Rest", "Rest Mark", "Sealed Exhaustion", "Dominion of Rest", "Notes magic forced from a reserve already near empty. Walking, work and living never count.", "Judgement: magic forced past exhaustion is sealed away for a day.", "For a day, a place where none may drive their magic past exhaustion."),
		mk(LawSilence, "Law of Silence", "Silence Mark", "Stolen Voice", "Dominion of Silence", "Forbids the one before you to speak of what you have done.", "Judgement: speaking of it costs them their voice for a day. They can still write and sign.", "For a day, nobody here may speak of your deeds."),
		mk(LawAllegiance, "Law of Allegiance", "Allegiance Mark", "Allegiance Judgement", "Dominion of Allegiance", "Registers their commitment to you: not to act against you.", "Judgement: a blow or a crime against you binds them, for a day, from raising a hand to you. They stay themselves.", "For a day, everyone here is held to the same commitment."),
		mk(LawPatience, "Law of Patience", "Patience Mark", "Agony Judgement", "Dominion of Patience", "A restraint: not to strike first.", "Judgement: striking first doubles them over in a pain with no wound, for a while.", "For a day, a place where the first blow brings the pain."),
		mk(LawPurity, "Law of Purity", "Purity Mark", "Affliction", "Dominion of Purity", "Forbids keeping anything of the Hollow, the corruption's own stuff.", "Judgement: a Hollow shard kept brings the Hollow sickness for three days: their magic won't come back, and they're weak.", "For a day, a place where the Hollow's stuff brings its sickness."),
		mk(LawSelflessness, "Law of Selflessness", "Desire Mark", "Desire Suppression", "Dominion of Selflessness", "Notes taking what is another's, or selling their magic.", "Judgement: they find they want nothing more than they have, for three days: they won't take, and won't charge.", "For a day, a place where greed falls quiet."),
	}
	for _, l := range Laws {
		lawByID[l.ID] = l
		for i := range l.Moves {
			m := &l.Moves[i]
			m.PowerID, m.Index = l.ID, i
			m.tagSet = map[string]bool{}
		}
	}
}

// lawOf: the Law someone holds (nil if none).
func lawOf(a *Actor) *PowerDef {
	switch {
	case a == nil:
	case a.P != nil:
		return lawByID[a.P.Law]
	case a.NPC != nil:
		return lawByID[a.NPC.Magic.Law]
	}
	return nil
}

func (w *World) laws() *LawState {
	if w.LawState == nil {
		w.LawState = &LawState{}
	}
	return w.LawState
}

// CastLaw: one of a held Law's abilities (k 1-3), at whoever's in front.
func (w *World) CastLaw(a *Actor, k int, ax, ay float64) string {
	law := lawOf(a)
	if law == nil || k < 1 || k > 3 {
		return "You hold no Law."
	}
	mv := &law.Moves[k-1]
	if a.Cb.LawCD[k-1] > 0 {
		return ""
	}
	if a.MP < mv.Cost {
		return "Not enough in your reserve."
	}
	l := math.Hypot(ax, ay)
	if l < 0.01 {
		ax, ay = dirVec(a.Dir)
		l = 1
	}
	ax, ay = ax/l, ay/l
	ls := w.laws()
	now := w.absMinute()
	var msg string
	switch mv.Kit {
	case "lawmark", "lawjudge":
		t := w.aimTarget(a, ax, ay, mv.B*TS)
		if t == nil || t.NPC == nil && t.P == nil {
			return "There's no one there."
		}
		if mv.Kit == "lawmark" {
			ls.NextID++
			ls.Marks = append(ls.Marks, &LawMark{ID: ls.NextID, Law: law.ID, Holder: a.ID, Target: t.ID, Placed: now, Until: now + 10*1440})
			msg = fmt.Sprintf("The %s settles on %s: %s.", law.Name, firstName(t.Name), lawCondition[law.ID])
		} else {
			mk := w.markOn(t, law.ID, a.ID)
			if mk == nil {
				return fmt.Sprintf("%s bears no mark of your Law to judge.", firstName(t.Name))
			}
			mk.Binding = true
			msg = fmt.Sprintf("Judgement is pronounced on %s.", firstName(t.Name))
			if mk.Breaches > 0 {
				// a breach already on record is judged now
				w.lawJudge(mk, t, lawBreach[law.ID], "a breach on record")
			}
		}
		w.lawSeen(a, t)
	case "lawdomain":
		ls.NextID++
		ls.Marks = append(ls.Marks, &LawMark{ID: ls.NextID, Law: law.ID, Holder: a.ID, Binding: true, Placed: now, Until: now + mv.Dur, Map: a.Map.ID, X: a.X, Y: a.Y, R: mv.B * TS})
		msg = fmt.Sprintf("The %s holds this place, for a day.", law.Name)
		w.lawSeen(a, nil)
	}
	a.MP -= mv.Cost
	a.Cb.LawCD[k-1] = mv.CD
	a.PlayAnim(AnCast, HNone, 0.5)
	w.Emit(a.Map, PRing, a.X, a.Y, 0, 1, 0xf2c45a)
	w.Emit(a.Map, PStar, a.X, a.Y-20, 10, 18, 0xf2c45a)
	w.Sound("chime", a)
	return msg
}

// markOn: a holder's mark of a Law on someone, still in force.
func (w *World) markOn(t *Actor, law, holder int) *LawMark {
	now := w.absMinute()
	for _, m := range w.laws().Marks {
		if m.Target == t.ID && m.Law == law && (holder == 0 || m.Holder == holder) && m.Until > now {
			return m
		}
	}
	return nil
}

// lawSeen: those who see a Law worked are amazed, or afraid, or troubled;
// only they know of it.
func (w *World) lawSeen(holder, target *Actor) {
	for _, t := range w.targetsIn(holder, holder.X, holder.Y, 8*TS) {
		if t.NPC == nil || !w.LineOfSight(t.Map, t.X, t.Y-14, holder.X, holder.Y-14) {
			continue
		}
		n := t.NPC
		if n.Tr.Brave > 0.6 || n.Tr.Curious > 0.6 {
			n.Emo.Confidence = math.Min(1, n.Emo.Confidence+0.1)
		} else {
			n.Emo.Fear = math.Min(1, n.Emo.Fear+0.3)
		}
		n.Remember(w, MemWitnessed, holder.ID, 0.8, "saw a Legendary Law worked by "+firstName(holder.Name))
	}
}

// lawEvent: something someone really did, which a Law may be watching
// for. other: who it was done to, if anyone.
func (w *World) lawEvent(breach string, who, other *Actor) {
	if who == nil || w.LawState == nil || len(w.LawState.Marks) == 0 || w.lawDepth > 0 {
		return
	}
	now := w.absMinute()
	ls := w.LawState
	// each Law watching this kind of breach, in a fixed order (the lowest
	// Law first), each at most once for the one deed
	var hits []*LawMark
	for _, m := range ls.Marks {
		if m.Until <= now || lawBreach[m.Law] != breach || m.Holder == who.ID {
			continue
		}
		switch {
		case m.Target == who.ID:
		case m.Target == 0 && who.Map != nil && who.Map.ID == m.Map && dist(who.X, who.Y, m.X, m.Y) <= m.R:
		default:
			continue
		}
		if breach == "speak" || breach == "betray" {
			if other == nil || other.ID != m.Holder {
				continue // about the holder, or against them
			}
		}
		hits = append(hits, m)
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Law != hits[j].Law {
			return hits[i].Law < hits[j].Law
		}
		return hits[i].ID < hits[j].ID
	})
	done := map[int]bool{}
	for _, m := range hits {
		if done[m.Law] {
			continue
		}
		done[m.Law] = true
		if m.Binding {
			w.lawJudge(m, who, breach, "the deed itself")
			continue
		}
		m.Breaches++
		w.lawRecord(m, who, breach, "noted: the holder feels it")
		if h := w.actorByID(m.Holder); h == w.Player {
			w.Toast(fmt.Sprintf("Your %s: %s has broken it (%s).", lawByID[m.Law].Name, firstName(who.Name), lawCondition[m.Law]), 0xf2c45a)
		}
	}
}

// lawJudge: the penalty, applied once, recorded with its cause.
func (w *World) lawJudge(m *LawMark, who *Actor, breach, cause string) {
	pen := lawPenalty[m.Law]
	w.lawDepth++ // a penalty never sets off another Law
	defer func() { w.lawDepth-- }()
	h := w.actorByID(m.Holder)
	w.addFx(who, pen.St, pen.Dur, 1, h)
	switch pen.St {
	case "agony":
		who.Cb.Stun = math.Max(who.Cb.Stun, 2)
	case "lifeless":
		who.HP = math.Min(who.HP, who.MaxHP*0.25)
	}
	m.Judged++
	m.Breaches = 0
	w.magicLog(who, fmt.Sprintf("Judged by the %s.", lawByID[m.Law].Name))
	w.lawRecord(m, who, breach, fmt.Sprintf("judged (%s): %s", cause, pen.Text))
	w.Float(who.Map, who.X, who.Y-44, lawByID[m.Law].Name, 0xf2c45a)
	w.Emit(who.Map, PStar, who.X, who.Y-20, 10, 20, 0xf2c45a)
	if who == w.Player {
		w.Toast(fmt.Sprintf("The %s judges you: you %s.", lawByID[m.Law].Name, strings.TrimPrefix(pen.Text, "is ")), 0xf2c45a)
	} else if h == w.Player {
		w.Toast(fmt.Sprintf("Your %s judges %s, who %s.", lawByID[m.Law].Name, firstName(who.Name), pen.Text), 0xf2c45a)
	}
	if h != nil {
		w.lawSeen(h, who)
	}
}

func (w *World) lawRecord(m *LawMark, who *Actor, breach, outcome string) {
	ls := w.laws()
	src := fmt.Sprintf("mark %d of %s's %s", m.ID, w.nameOf(m.Holder), lawByID[m.Law].Name)
	if m.Target == 0 {
		src = fmt.Sprintf("dominion %d of %s's %s", m.ID, w.nameOf(m.Holder), lawByID[m.Law].Name)
	}
	ls.Events = append(ls.Events, &LawEvent{At: w.absMinute(), Law: m.Law, Who: who.ID, Name: who.Name, Breach: breach, Source: src, Outcome: outcome})
	if len(ls.Events) > 400 {
		ls.Events = ls.Events[len(ls.Events)-400:]
	}
}

// lawMinute: what's checked as it stands (a shard kept), and marks that
// have lapsed.
func (w *World) lawMinute() {
	ls := w.LawState
	if ls == nil || len(ls.Marks) == 0 {
		return
	}
	now := w.absMinute()
	keep := ls.Marks[:0]
	for _, m := range ls.Marks {
		if m.Until > now {
			keep = append(keep, m)
		}
	}
	ls.Marks = keep
	if int(w.Clock)%30 != 0 {
		return
	}
	for _, a := range w.Actors {
		if (a.P != nil || a.NPC != nil) && !a.Removed && a.Inv != nil && a.Inv.Count(IShard) > 0 && !a.hasFx("hollowsick") {
			w.lawEvent("corruption", a, nil)
		}
	}
}

// lawHarm: a blow about to be struck, as the Laws see it. False if a Law
// stops it.
func (w *World) lawHarm(src, t *Actor, magic bool) bool {
	if src == nil || t == nil || src == t || w.lawDepth > 0 {
		return true
	}
	if src.hasFx("stayed") || src.hasFx("stone") {
		return false
	}
	if f := src.fx("bound"); f != nil && f.Src == t.ID {
		return false // bound by Allegiance from harming the holder
	}
	if w.LawState == nil || len(w.LawState.Marks) == 0 || t.Mon != nil || t.Wild != nil {
		return true
	}
	// hatred: a real grudge, or a blow at someone down or yielding
	hate := t.KO || t.Cb.Spar == nil && t.NPC != nil && t.NPC.Act != nil && t.NPC.Act.Kind == ActFlee
	if src.NPC != nil {
		if r := src.NPC.Rel[t.ID]; r != nil && (r.Aff <= -60 || r.Resent >= 60) {
			hate = true
		}
	}
	if hate {
		w.lawEvent("hate", src, t)
		if src.hasFx("stayed") {
			return false
		}
	}
	// striking first: the opening blow, when neither has struck the other
	// in the last hour
	if (t.lastStruckBy != src.ID || w.Clock-t.lastStruckAt > 60) && (src.lastStruckBy != t.ID || w.Clock-src.lastStruckAt > 60) {
		w.lawEvent("strikefirst", src, t)
	}
	w.lawEvent("betray", src, t)
	return !src.hasFx("stayed") && !src.hasFx("stone")
}

// lawsText: the keeper's view.
func (w *World) lawsText(what string) string {
	ls := w.laws()
	var b strings.Builder
	now := w.absMinute()
	switch what {
	case "marks", "domains":
		n := 0
		for _, m := range ls.Marks {
			if m.Until <= now || (what == "domains") != (m.Target == 0) {
				continue
			}
			n++
			who := w.nameOf(m.Target)
			if m.Target == 0 {
				who = fmt.Sprintf("%s within %.0f paces of (%d,%d)", m.Map, m.R/TS*1.3, int(m.X)/TS, int(m.Y)/TS)
			}
			fmt.Fprintf(&b, "%d. %s on %s, by %s; %s; %d noted, %d judged; %.0f minutes left.\n", m.ID, lawByID[m.Law].Name, who, w.nameOf(m.Holder), map[bool]string{true: "judgement pronounced", false: "only marked"}[m.Binding], m.Breaches, m.Judged, m.Until-now)
		}
		if n == 0 {
			return "None in force."
		}
	case "events":
		if len(ls.Events) == 0 {
			return "No Law has been set off."
		}
		for _, ev := range ls.Events[max(0, len(ls.Events)-20):] {
			fmt.Fprintf(&b, "%s: %s, %s (%s): %s; by %s.\n", dateOfDay(int(ev.At/1440)), lawByID[ev.Law].Name, ev.Name, ev.Breach, ev.Outcome, ev.Source)
		}
	default:
		for _, l := range Laws {
			holders := []string{}
			for _, a := range w.Actors {
				if lawOf(a) == l && !a.Removed {
					holders = append(holders, a.Name)
				}
			}
			h := "nobody"
			if len(holders) > 0 {
				h = strings.Join(holders, ", ")
			}
			fmt.Fprintf(&b, "%d %s: held by %s. %s\n", l.ID, l.Name, h, lawCondition[l.ID])
		}
		if len(ls.Grants) > 0 {
			b.WriteString("Grants:\n")
			for _, g := range ls.Grants {
				state := ""
				if g.Removed > 0 {
					state = fmt.Sprintf(", removed %s", dateOfDay(int(g.Removed/1440)))
				}
				fmt.Fprintf(&b, "  %s to %s by the keeper, %s%s\n", lawByID[g.Law].Name, g.Name, dateOfDay(int(g.At/1440)), state)
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// grantLaw / removeLaw: the keeper's hand.
func (w *World) grantLaw(x *Actor, law *PowerDef) (string, error) {
	switch {
	case x.P != nil:
		x.P.Law = law.ID
		if x.MaxMP < 80 {
			x.MaxMP = 120
		}
	case x.NPC != nil:
		x.NPC.Magic.Law = law.ID
		x.MaxMP = math.Max(x.MaxMP, 120)
	default:
		return "", fmt.Errorf("%s can't hold a Law", x.Name)
	}
	x.MP = x.MaxMP
	ls := w.laws()
	ls.Grants = append(ls.Grants, &LawGrant{Law: law.ID, Who: x.ID, Name: x.Name, At: w.absMinute()})
	w.magicLog(x, "The realm's keeper gave you the "+law.Name+".")
	return fmt.Sprintf("%s now holds the %s, by the keeper's hand.", x.Name, law.Name), nil
}

func (w *World) removeLaw(x *Actor) (string, error) {
	law := lawOf(x)
	if law == nil {
		return "", fmt.Errorf("%s holds no Law", x.Name)
	}
	if x.P != nil {
		x.P.Law = 0
	} else {
		x.NPC.Magic.Law = 0
	}
	ls := w.laws()
	for _, g := range ls.Grants {
		if g.Who == x.ID && g.Law == law.ID && g.Removed == 0 {
			g.Removed = w.absMinute()
		}
	}
	// what it set going ends with it
	keep := ls.Marks[:0]
	for _, m := range ls.Marks {
		if m.Holder != x.ID {
			keep = append(keep, m)
		}
	}
	ls.Marks = keep
	return fmt.Sprintf("The %s is taken from %s, and every mark of it with it.", law.Name, x.Name), nil
}

// clearLaw: the keeper undoes the Laws' penalties on someone (or everyone).
func (w *World) clearLaw(x *Actor) int {
	n := 0
	for _, a := range w.Actors {
		if x != nil && a != x {
			continue
		}
		for k := range a.Fx {
			if lawPenaltyKey(k) {
				delete(a.Fx, k)
				n++
			}
		}
	}
	return n
}
