package game

import (
	"fmt"
	"math"
	"strings"
)

// Childhoods far away (BIRTH §178, §179, §226). A child of the realm's
// records, living far from anywhere you are, isn't stood still until you
// come: once a week their childhood is reckoned by the same rules a lived
// one goes by, from what is true of them. Who has the care of them (a
// mother or father there with them; if both are dead or gone, a
// grandparent, an aunt or uncle, a grown brother or sister of the place
// takes them in, or the neighbours do); how well fed they are (the place's
// fortunes, the household's means, a plague or a sacking, life on the
// road, no one to see to them); illness (more for a child kept short, a
// plague year worst, less where there's a healer); how they come on
// (thriving or held back by want and sickness); lessons (at a school of
// the place, or from a parent who has their letters, or a tutor in a
// comfortable house); the trade learnt at a parent's side from ten; the
// roads they travel with their family; and what they'll remember. When you
// come there and they're lived as themselves, it's all theirs: the lessons
// and the trade, how well they've thriven, an illness still on them, the
// one who raised them, and the memories.

// kidStep: the weeks a reckoning covers.
const kidStep = 4

// FolkKid: a childhood lived by the records.
type FolkKid struct {
	Fed     float64  `json:"f"`           // how well fed, a running measure (0..1)
	Ill     int      `json:"i,omitempty"` // illnesses had
	Sick    int      `json:"s,omitempty"` // weeks left of one now
	Carer   int      `json:"c,omitempty"` // who has the care of them: a parent, or whoever took them in (-1 the neighbours)
	Lessons float64  `json:"l,omitempty"` // hours of lessons, in tenths (as a lived child's)
	Craft   float64  `json:"a,omitempty"` // a trade learnt at someone's side (0..1)
	Trade   string   `json:"t,omitempty"`
	At      string   `json:"p,omitempty"` // where they were last week
	Mem     []string `json:"m,omitempty"` // what they'll remember
	Weeks   int      `json:"w,omitempty"` // weeks reckoned (four at a time)
}

// folkChildhoodsDay: once a week, a quarter of the realm's children: each
// child's childhood reckoned four weeks at a time.
func (w *World) folkChildhoodsDay(day int) {
	r := w.Realm
	if r == nil || len(w.Folk) == 0 || (day%7+7)%7 != 0 {
		return
	}
	week := day / 7
	ix := w.folkIdx()
	schools := map[string]bool{}
	for _, fh := range r.FaithHouses {
		if fh.Kind == "school" && fh.Closed == 0 {
			schools[fh.Where] = true
		}
	}
	for _, f := range w.Folk {
		if f.Died != 0 || f.Live || ((f.ID+week)%4+4)%4 != 0 {
			continue
		}
		age := w.folkAge(f, day)
		if age < 0 || age >= adultAge(f.Race) {
			if f.Kid != nil && age >= adultAge(f.Race) {
				f.Kid = &FolkKid{Fed: f.Kid.Fed, Mem: f.Kid.Mem} // grown: the memories stay
			}
			continue
		}
		w.folkChildWeek(f, ix, day, age, schools)
	}
}

// folkKidOf: the record of a child's childhood, begun if need be.
func folkKidOf(f *Folk) *FolkKid {
	if f.Kid == nil {
		f.Kid = &FolkKid{Fed: 0.85, At: f.At}
	}
	return f.Kid
}

func (k *FolkKid) remember(s string) {
	for _, m := range k.Mem {
		if m == s {
			return
		}
	}
	k.Mem = append(k.Mem, s)
	for len(k.Mem) > 6 {
		// the roads go first: the losses, the people and the learning stay
		drop := 0
		for i, m := range k.Mem[:len(k.Mem)-1] {
			if strings.HasPrefix(m, "leaving ") || strings.HasPrefix(m, "the long road") {
				drop = i
				break
			}
		}
		k.Mem = append(k.Mem[:drop], k.Mem[drop+1:]...)
	}
}

// parentNoun: what a child calls a parent.
func parentNoun(fem bool) string {
	if fem {
		return "my mother"
	}
	return "my father"
}

// folkCarer: who has the care of a child now, and in what way.
func (w *World) folkCarer(f *Folk, ix *folkIndex, day int) (*Folk, string) {
	here := func(x *Folk) bool { return x != nil && x.Died == 0 && x.At == f.At }
	// a mother first for the very young, then either parent
	var ps []*Folk
	for _, id := range f.Parents {
		if p := ix.byID[id]; here(p) {
			ps = append(ps, p)
		}
	}
	if len(ps) > 0 {
		best := ps[0]
		for _, p := range ps {
			if p.Fem && w.folkAge(f, day) < 3 {
				best = p
			}
		}
		return best, "parent"
	}
	// whoever took them in still has them; the neighbours' care is looked
	// at again now and then
	if k := f.Kid; k != nil {
		if k.Carer > 0 {
			if c := ix.byID[k.Carer]; here(c) {
				return c, "kin"
			}
		} else if k.Carer == -1 && (k.Weeks/kidStep)%3 != 0 {
			return nil, "neighbours"
		}
	}
	// kin of the place: a grandparent, a grown brother or sister, an aunt
	// or uncle
	var gps []int
	for _, id := range f.Parents {
		if p := ix.byID[id]; p != nil {
			gps = append(gps, p.Parents[0], p.Parents[1])
		}
	}
	for _, id := range gps {
		if g := ix.byID[id]; id != 0 && here(g) && w.folkAge(g, day) < lifespan(g.Race)*0.9 {
			return g, "grandparent"
		}
	}
	kids := w.folkKidsIndex(day)
	grown := func(x *Folk) bool { return x != f && here(x) && w.folkAge(x, day) >= adultAge(x.Race) }
	for _, id := range f.Parents {
		for _, x := range kids[id] {
			if id != 0 && grown(x) {
				return x, "brother or sister"
			}
		}
	}
	for _, g := range gps {
		for _, x := range kids[g] {
			if g != 0 && grown(x) && x.ID != f.Parents[0] && x.ID != f.Parents[1] {
				return x, "aunt or uncle"
			}
		}
	}
	return nil, "neighbours"
}

// folkKidsIndex: the realm's people by their parents, made when it's
// wanted and kept a month.
func (w *World) folkKidsIndex(day int) map[int][]*Folk {
	if w.kidsIx != nil && day >= w.kidsIxDay && day-w.kidsIxDay < 28 {
		return w.kidsIx // (a month old at most: who's alive and where is checked as it's used)
	}
	ix := map[int][]*Folk{}
	for _, x := range w.Folk {
		if x.Died != 0 {
			continue
		}
		for _, id := range x.Parents {
			if id != 0 {
				ix[id] = append(ix[id], x)
			}
		}
	}
	w.kidsIx, w.kidsIxDay = ix, day
	return ix
}

func (w *World) folkChildWeek(f *Folk, ix *folkIndex, day int, age float64, schools map[string]bool) {
	k := folkKidOf(f)
	k.Weeks += kidStep
	s := w.Realm.S(f.At)
	road := onTheRoad(f.At) || onTheSea(f.At)
	// where they are: a road travelled, a new home come to
	if f.At != k.At {
		travelling := false
		for _, id := range f.Parents {
			if p := ix.byID[id]; p != nil && (tradesTravelling(p.Work) || p.Keep == "nomad") {
				travelling = true
			}
		}
		switch {
		case travelling:
			k.remember("always on the move with my family, place to place") // the road is home
		case road && f.To != "":
			k.remember(fmt.Sprintf("the long road to %s when I was %d", f.To, int(age)))
		case !road && k.At != "" && !onTheRoad(k.At) && !onTheSea(k.At):
			k.remember(fmt.Sprintf("leaving %s for %s", k.At, f.At))
		}
		k.At = f.At
	}
	// who has the care of them
	carer, how := w.folkCarer(f, ix, day)
	was := ix.byID[k.Carer]
	switch {
	case carer != nil && k.Carer != carer.ID:
		if was != nil && was.Died != 0 {
			k.remember(fmt.Sprintf("losing %s when I was %d", parentNoun(was.Fem), int(age)))
		}
		if how != "parent" && k.Weeks > kidStep {
			k.remember(fmt.Sprintf("being taken in by %s", strings.Fields(carer.Name)[0]))
		}
		k.Carer = carer.ID
	case carer == nil && k.Carer != -1:
		if was != nil && was.Died != 0 {
			k.remember(fmt.Sprintf("losing %s when I was %d", parentNoun(was.Fem), int(age)))
		}
		k.remember("the neighbours who took me in")
		k.Carer = -1
	}
	// fed: the place's fortunes, the house's means, troubles
	want := 0.55
	if s != nil {
		want += s.Prosper / 250
		if s.Plague > 0 {
			want -= 0.15
		}
		if s.Sacked != 0 && day-s.Sacked < 90 {
			want -= 0.3
			k.remember(fmt.Sprintf("the year %s was sacked", s.Name))
		}
		if s.Damage > 0.3 {
			want -= 0.1
		}
	} else if road {
		want += 0.05 // on the road: what they carry, and what's bought on the way
	} else {
		want += 0.15 // a camp, a founding: as its stores go
	}
	if carer != nil {
		want += math.Min(0.25, tradeWage(carer.Work)/100)
	} else {
		want -= 0.2 // nobody's own to see to them
	}
	if ((day/DaysPerSeason)%4+4)%4 == 3 {
		want -= 0.05 // winter
	}
	want = math.Max(0.15, math.Min(1, want))
	k.Fed += (want - k.Fed) * 0.68 // (four weeks' worth)
	// illness
	if k.Sick > 0 {
		k.Sick--
	} else {
		ch := 0.012 + 0.05*(1-k.Fed)
		if s != nil && s.Plague > 0 {
			ch += 0.08
		}
		ch = 1 - math.Pow(1-ch, kidStep) // (four weeks' chances)
		if s != nil {
			ch *= 1 - 0.12*float64(s.Care) // a healer of the place
		}
		if hash01(fmt.Sprintf("kidill:%d:%d", f.ID, day)) < ch {
			k.Ill++
			k.Sick = 1 // over by the next reckoning (or still on them when lived)
			k.Fed = math.Max(0, k.Fed-0.05)
			if s != nil && s.Plague > 0 {
				k.remember(fmt.Sprintf("being ill in the plague at %s", s.Name))
			}
		}
	}
	// lessons: a school of the place, a parent with their letters, a tutor
	if age >= 6 && age < 13 && k.Sick == 0 {
		hours := 0.0
		switch {
		case schools[f.At]:
			hours = 12
			k.remember("going to the school in " + f.At)
		case carer != nil && (carer.Work == "scholar" || carer.Work == "merchant" || carer.Work == "noble" || carer.Work == "royal" || carer.Work == "ruler"):
			hours = 4 // letters at home
		case carer != nil && tradeWage(carer.Work) >= 22 && s != nil && s.Prosper > 60:
			hours = 6 // a tutor in a comfortable house
		}
		k.Lessons += hours * 10 * kidStep
	}
	// a trade at the carer's side from ten
	if age >= 10 && carer != nil && carer.Work != "" && carer.Work != "none" && k.Sick == 0 {
		if k.Trade != carer.Work {
			if k.Trade != "" {
				k.Craft *= 0.5 // a new trade: half of it's still use
			}
			k.Trade = carer.Work
			k.remember(fmt.Sprintf("learning to be a %s at %s's side", carer.Work, strings.Fields(carer.Name)[0]))
		}
		k.Craft = math.Min(1, k.Craft+0.006*kidStep)
	}
}

// liveChildhood: a child of the records lived as themselves now: their
// childhood is theirs.
func (w *World) liveChildhood(f *Folk, a *Actor) {
	k := f.Kid
	n := a.NPC
	if k == nil || n == nil {
		return
	}
	n.Lessons = math.Max(n.Lessons, k.Lessons)
	if k.Trade != "" && k.Craft > 0 {
		n.Trade, n.Craft = tradeRole(k.Trade), k.Craft
	}
	if w.careAge(a) {
		w.ensureCare(a).Thrive = k.Fed
	}
	if k.Sick > 0 {
		n.Sick = &Illness{Kind: 0, Days: float64(7 * k.Sick), Sev: 0.3, From: "the place's air"}
	}
	if k.Carer > 0 {
		r := n.R(k.Carer)
		r.Aff, r.Fam = math.Max(r.Aff, 70), math.Max(r.Fam, 90)
		if c := w.folkIdx().byID[k.Carer]; c != nil && f.Parents[0] != c.ID && f.Parents[1] != c.ID {
			r.Kin = "raised me"
		}
	}
	for _, m := range k.Mem {
		// each its own memory (not folded together as a day's alike are)
		n.Mem = append(n.Mem, &Memory{Kind: MemGrewUp, Who: k.Carer, Day: w.Day(), Sev: 0.4, Note: m, Str: 0.7})
	}
}
