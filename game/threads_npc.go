package game

import (
	"fmt"
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// The Seven Threads in the world's people (THREADS Volume II). Most people
// have little or no potential; of those who have some, almost none have
// woken it. A village may have nobody who can work magic at all; the
// valley has Mira Venn at the Archive, whose own power is to see what
// others carry (Discrimination), and, in some worlds, one or two others.
//
// One person in the whole world has the Awakening, the power to wake a
// sleeping gift in someone else. Who and where is fixed when the world is
// made and kept in a registry: it never passes on, is never inherited and
// is never made again. When that person dies, nobody in the world has it,
// unless the realm's keeper (SIN) makes it so.

// AwakeningHolder: someone with the Awakening.
type AwakeningHolder struct {
	Name       string
	ID         int    `json:",omitempty"` // a valley person's ID (0: they live abroad)
	Settlement string `json:",omitempty"` // abroad: where they live
	Kingdom    string `json:",omitempty"`
	Born       int    // their birth day
	Dies       int    `json:",omitempty"` // abroad: the day their life runs out, if nothing ends it sooner
	Died       int    `json:",omitempty"` // the day they died (0: living)
	Aware      bool   // whether they know what they have
	Way        string // how they live with it
	Woken      int    `json:",omitempty"` // gifts they've woken
	Known      bool   `json:",omitempty"` // word of them has reached the valley
	Made       bool   `json:",omitempty"` // made by the realm's keeper, not natural
}

// ThreadsState: the Seven Threads' world-level record.
type ThreadsState struct {
	Set    bool
	Holder *AwakeningHolder   `json:",omitempty"` // the one natural holder
	Made   []*AwakeningHolder `json:",omitempty"` // any the realm's keeper has made since
	Realm  []*MagicTradition  `json:",omitempty"` // the kingdoms' magic (threads_realm.go)
}

var awakeningWays = []string{"unaware", "unaware", "unaware", "hidden", "freely", "for a fee", "refuses", "scholar"}

var awakeningWayWords = map[string]string{
	"unaware":   "doesn't know what they have",
	"hidden":    "knows, and keeps it hidden",
	"freely":    "wakes sleeping gifts for whoever asks, for nothing",
	"for a fee": "wakes sleeping gifts, for a price",
	"refuses":   "knows, and won't use it on anyone",
	"scholar":   "studies it, and wakes a gift now and then to learn more",
}

// settleThreads: the Seven Threads given to the world's people, once:
// when the world is made, or when an older save first loads.
func (w *World) settleThreads() {
	if w.Threads == nil {
		w.Threads = &ThreadsState{}
	}
	ts := w.Threads
	if ts.Set {
		return
	}
	ts.Set = true
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.Kind == KNPC {
			w.settleNPCThread(a)
		}
	}
	ts.Holder = w.pickAwakeningHolder()
}

// settleNPCThread: whether a person's gift is awake, and if so what power
// it is and how far they've taken it.
func (w *World) settleNPCThread(a *Actor) {
	n := a.NPC
	m := &n.Magic
	key := fmt.Sprintf("%d:%d", w.Seed, a.ID)
	if a.Name == "Mira Venn" {
		// the Archive's keeper: the valley's one trained practitioner
		if m.Affinity != int(AffRadiance) && m.Affinity != int(AffUnthread) {
			m.Affinity = int(AffUnthread)
		}
		m.Potential = math.Max(m.Potential, 0.72)
		m.Control = math.Max(m.Control, 0.7)
		m.Capacity = 20 + m.Potential*180
		m.Awake, m.Power, m.Stage = true, 49, 2 // Discrimination: she sees what others carry
	} else if m.Affinity >= 0 && m.Potential >= 0.35 && w.ageYears(a) >= adultAge(raceOf(a)) {
		// woken without anyone's help, by need, by study, by accident:
		// a handful in a country, not one in every village
		if hash01("thread-awake:"+key) < 0.11*math.Pow(m.Potential, 4) {
			m.Awake = true
			m.Power = choosePower(Affinity(m.Affinity), "npc:"+key)
			m.Stage = 1
			if r := hash01("thread-stage:" + key); r < 0.2 {
				m.Stage = 2
				if r < 0.03 {
					m.Stage = 3
				}
			}
		}
	}
	if m.Awake {
		a.MaxMP = m.Capacity
		a.MP = a.MaxMP
	}
}

// pickAwakeningHolder: the one natural holder of the Awakening, from the
// whole world's people: the valley's, and the realm's towns and villages
// by how many live in each (so nearly always somewhere far off).
func (w *World) pickAwakeningHolder() *AwakeningHolder {
	var valley []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.Kind == KNPC && a.Name != "Mira Venn" {
			valley = append(valley, a)
		}
	}
	type place struct {
		s   *Settlement
		pop int
	}
	var abroad []place
	total := len(valley)
	if w.Realm != nil {
		for _, s := range w.Realm.Settlements {
			if s.Home || s.Abandoned || s.Pop <= 0 {
				continue
			}
			abroad = append(abroad, place{s, s.Pop})
			total += s.Pop
		}
	}
	rng := e.NewRand(w.Seed*31 + 147) // its own dice: nothing else in the world changes
	h := &AwakeningHolder{Way: awakeningWays[rng.Intn(len(awakeningWays))]}
	h.Aware = h.Way != "unaware"
	pick := int(hash01(fmt.Sprintf("awakening:%d", w.Seed)) * float64(max(1, total)))
	today := w.Day()
	if pick < len(valley) || len(abroad) == 0 {
		a := valley[min(pick, len(valley)-1)]
		m := &a.NPC.Magic
		m.Power, m.Affinity = 147, int(AffRadiance)
		m.Potential = math.Max(m.Potential, 0.6)
		m.Capacity = 20 + m.Potential*180
		m.Awake, m.Stage = h.Aware, 2
		if m.Awake {
			a.MaxMP, a.MP = m.Capacity, m.Capacity
		}
		h.Name, h.ID, h.Born = a.Name, a.ID, a.NPC.Born
		return h
	}
	pick -= len(valley)
	for _, pl := range abroad {
		if pick < pl.pop {
			h.Settlement, h.Kingdom = pl.s.Name, pl.s.Kingdom
			break
		}
		pick -= pl.pop
	}
	if h.Settlement == "" {
		h.Settlement, h.Kingdom = abroad[0].s.Name, abroad[0].s.Kingdom
	}
	h.Name = w.envoyName(rng)
	age := 8 + rng.Float()*40
	h.Born = today - int(age*DaysPerYear)
	h.Dies = h.Born + int((52+rng.Float()*38)*DaysPerYear)
	return h
}

// threadsRealmDay: the Awakening holder's life abroad, a day at a time
// (with their own dice, so the realm's other days are unchanged).
func (w *World) threadsRealmDay(day int) {
	ts := w.Threads
	if ts == nil || ts.Holder == nil {
		return
	}
	w.realmMagicDay(day) // the kingdoms' traditions, academies and knights (threads_realm.go)
	for _, h := range append([]*AwakeningHolder{ts.Holder}, ts.Made...) {
		if h.Died != 0 || h.ID != 0 || day < h.Born {
			continue
		}
		if h.Dies > 0 && day >= h.Dies {
			h.Died = day
			if h.Known {
				w.realmNews(day, nil, 1, HDeath, fmt.Sprintf("%s of %s has died: the one who could wake a sleeping gift. Nobody else can.", h.Name, h.Settlement))
			}
			continue
		}
		key := fmt.Sprintf("awk:%s:%d", h.Name, day)
		if !h.Aware && day-h.Born > 16*DaysPerYear && hash01(key+":learn") < 0.25/float64(DaysPerYear) {
			// grown, and finding out what they have
			h.Aware = true
			h.Way = []string{"hidden", "freely", "for a fee", "refuses", "scholar"}[int(hash01(key+":way")*5)]
		}
		if h.Aware && (h.Way == "freely" || h.Way == "for a fee" || h.Way == "scholar") && hash01(key+":wake") < 1.5/float64(DaysPerYear) {
			h.Woken++
			if !h.Known && h.Woken >= 3 && h.Way != "scholar" {
				h.Known = true
				w.realmNews(day, nil, 1, HDiscovery, fmt.Sprintf("Word from %s: someone there, %s, can wake a gift that has slept for years.", h.Settlement, h.Name))
			}
		}
	}
}

// holderDied: a valley person with the Awakening is gone, and it goes with
// them.
func (w *World) holderDied(a *Actor) {
	if w.Threads == nil {
		return
	}
	for _, h := range append([]*AwakeningHolder{w.Threads.Holder}, w.Threads.Made...) {
		if h != nil && h.ID == a.ID && h.Died == 0 {
			h.Died = w.dayIndex()
		}
	}
}

// awakeningHolders: those living with the Awakening, natural and made.
func (w *World) awakeningHolders() []*AwakeningHolder {
	if w.Threads == nil {
		return nil
	}
	var out []*AwakeningHolder
	for _, h := range append([]*AwakeningHolder{w.Threads.Holder}, w.Threads.Made...) {
		if h != nil && h.Died == 0 {
			out = append(out, h)
		}
	}
	return out
}

// threadsCensus: how many of the valley's grown people can work magic, and
// how far.
func (w *World) threadsCensus() (adults, awake, advanced, masters int) {
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || a.Removed || a.Kind != KNPC || w.ageYears(a) < adultAge(raceOf(a)) {
			continue
		}
		adults++
		if m := a.NPC.Magic; m.Awake {
			awake++
			if m.Stage >= 2 {
				advanced++
			}
			if m.Stage >= 3 {
				masters++
			}
		}
	}
	return
}

// npcMagicMinute: an awakened person's reserve comes back as they rest.
func (w *World) npcMagicMinute() {
	for _, a := range w.Actors {
		if a.NPC == nil || !a.NPC.Magic.Awake || a.MP >= a.MaxMP || a.hasFx("hollowsick") {
			continue
		}
		k := 0.6
		if a.Sleeping {
			k = 1.5
		}
		a.MP = math.Min(a.MaxMP, a.MP+k*(1+a.NPC.Magic.Control))
	}
}

// sortedPowers: the catalogue in order of ID.
func sortedPowers() []*PowerDef {
	out := append([]*PowerDef(nil), Powers...)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// discernBy: someone with Discrimination looks with it (move 0 or 1),
// spending their own reserve. False if they haven't the power, the move,
// or the strength left today.
func (w *World) discernBy(npc *Actor, mv int) bool {
	if npc == nil || npc.NPC == nil {
		return false
	}
	m := npc.NPC.Magic
	pw := powerByID[m.Power]
	if !m.Awake || pw == nil || pw.ID != 49 || m.Stage < mv+1 {
		return false
	}
	cost := pw.Moves[mv].Cost
	if npc.MP < cost {
		return false
	}
	npc.MP -= cost
	npc.PlayAnim(AnCast, HNone, 0.35)
	w.Emit(npc.Map, PStar, npc.X, npc.Y-20, 6, 10, AffColor[Affinity(max(0, m.Affinity))%NumAff])
	return true
}

// wakeAtComingOfAge: as a gifted young person grows up their gift may
// wake of itself, at the same rarity as the world began with, and more
// surely if they've had lessons (their control). Nobody is woken to keep
// a number up (THREADS §14, §114).
func (w *World) wakeAtComingOfAge(a *Actor) {
	m := &a.NPC.Magic
	if m.Awake || m.Affinity < 0 || m.Potential < 0.35 {
		return
	}
	chance := 0.11 * math.Pow(m.Potential, 4) * (1 + 2*m.Control)
	key := fmt.Sprintf("%d:%d", w.Seed, a.ID)
	if hash01("grown-awake:"+key) >= chance {
		return
	}
	m.Awake = true
	m.Power = choosePower(Affinity(m.Affinity), "npc:"+key)
	m.Stage = 1
	m.Capacity = math.Max(m.Capacity, 20+m.Potential*180)
	a.MaxMP, a.MP = m.Capacity, m.Capacity
	w.ChronicleKind(HDiscovery, 1, fmt.Sprintf("%s's gift woke as they came of age: %s.", a.Name, powerByID[m.Power].Name), a.ID)
}
