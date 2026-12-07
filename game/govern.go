package game

import (
	"fmt"
	"math"
	"strings"
)

// Elder of the place you founded (LIFE §100). When a founding of yours is
// finished, its families choose you as its first elder, and you really
// govern it, from its elders' hall:
//
//   - judging its quarrels: each season or so two families fall out (over
//     a boundary, water, strayed beasts, an inheritance or a debt). Hear
//     the witnesses first if you like (an hour), then find for one side,
//     or split it. A fair judgment steadies the place; an unfair one
//     sours it, and a family that's been wronged may leave. Leave a quarrel
//     unjudged a whole season and they lose patience;
//   - making its laws: common work, a market day, a toll on the founders'
//     road, open gates to newcomers. Each has its real effect every
//     season on how the place fares, how it grows, and your dues;
//   - taking the elder's dues, a share of what the place makes each
//     season, more with a toll;
//   - stepping down, when the place elects its own after you.
//
// It goes on whether you're there or not; you can only act in person.

// PlaceDispute: a quarrel brought to the elder.
type PlaceDispute struct {
	Kind  string
	A, B  string // the two families
	Day   int
	Heard bool
	Right int // 0 the first family has the right of it, 1 the second, 2 both have a fair claim
}

type placeLaw struct {
	Key, Name, Effect string
	Prosper, Grow     float64 // a season's effect
	Dues              float64 // on the elder's dues
	MinPop            int
}

var placeLaws = []placeLaw{
	{"common", "common work", "every family gives a day a week to the common work: the place fares better", 0.6, 0, 0, 0},
	{"market", "a market day", "a market each week: the place fares better and draws families, once it's big enough", 1.0, 0.02, 0, 30},
	{"toll", "a toll on the founders' road", "half as much again in dues, but traders grumble and come less", -0.4, 0, 0.5, 0},
	{"gates", "open gates to newcomers", "a strip of land for any family that comes: the place grows faster, and thins its stores", -0.3, 0.04, 0, 0},
}

func placeLawOf(key string) *placeLaw {
	for i := range placeLaws {
		if placeLaws[i].Key == key {
			return &placeLaws[i]
		}
	}
	return nil
}

var disputeKinds = []string{"a boundary stone that's moved", "the share of the well", "beasts that strayed into a sown field", "who inherits a dead man's strip", "a debt of seed corn"}

// youGovern: the place is yours to govern.
func (w *World) youGovern(s *Settlement) bool {
	return s != nil && w.Player != nil && s.Elder != "" && s.Elder == w.Player.Name && !s.Abandoned
}

// governDay: each season, the laws have their effect and the families
// bring their quarrels (no dice drawn: the realm's history is untouched).
func (w *World) governDay(day int) {
	if day%DaysPerSeason != 0 {
		return
	}
	for _, s := range w.Realm.Settlements {
		if s.Elder == "" || s.Abandoned {
			continue
		}
		for _, k := range s.Laws {
			if l := placeLawOf(k); l != nil {
				s.Prosper = e_clamp(s.Prosper+l.Prosper, 0, 100)
				if l.Grow > 0 && s.Pop >= l.MinPop {
					s.Pop += max(1, int(float64(s.Pop)*l.Grow))
				}
			}
		}
		if d := s.Dispute; d != nil && day-d.Day >= DaysPerSeason {
			// left unjudged: they lose patience
			s.Prosper = e_clamp(s.Prosper-1, 0, 100)
			s.Standing = math.Max(-10, s.Standing-1)
			if s.Pop > familySize*3 {
				s.Pop -= familySize
				w.folkLeave(s, familySize)
			}
			w.realmNews(day, s, 0.1, HGeneral, fmt.Sprintf("At %s the %s family gave up waiting for the elder's judgment and left.", s.Name, d.B))
			s.Dispute = nil
		}
		if s.Dispute == nil && hash01(fmt.Sprintf("dispute:%s:%d", s.Name, day)) < 0.75 {
			sur := func(tag string) string {
				return surnames[int(hash01(fmt.Sprintf("%s:%s:%d", tag, s.Name, day))*float64(len(surnames)))%len(surnames)]
			}
			a, b := sur("fa"), sur("fb")
			if a == b {
				b = surnames[(int(hash01("fb2"+s.Name)*float64(len(surnames)))+1)%len(surnames)]
			}
			h := hash01(fmt.Sprintf("right:%s:%d", s.Name, day))
			right := 2
			if h < 0.35 {
				right = 0
			} else if h < 0.7 {
				right = 1
			}
			s.Dispute = &PlaceDispute{Kind: disputeKinds[int(hash01(fmt.Sprintf("dk:%s:%d", s.Name, day))*float64(len(disputeKinds)))%len(disputeKinds)], A: a, B: b, Day: day, Right: right}
		}
	}
}

// elderDues: what the place owes its elder since the dues were last taken.
func (w *World) elderDues(s *Settlement) int {
	seasons := (w.dayIndex() - s.DuesFrom) / DaysPerSeason
	if seasons <= 0 {
		return 0
	}
	seasons = min(seasons, 4) // a year's at most: what's not taken goes to the common chest
	per := float64(s.Pop) / 10 * (0.5 + s.Prosper/100)
	for _, k := range s.Laws {
		if l := placeLawOf(k); l != nil {
			per *= 1 + l.Dues
		}
	}
	return int(per * float64(seasons))
}

// TakeDues: the elder's share.
func (w *World) TakeDues(s *Settlement) string {
	if !w.youGovern(s) {
		return "You aren't its elder."
	}
	n := w.elderDues(s)
	if n <= 0 {
		return "Nothing's owed yet: the dues come in by the season."
	}
	w.Player.Coins += n
	s.DuesFrom = w.dayIndex() - (w.dayIndex()-s.DuesFrom)%DaysPerSeason
	return fmt.Sprintf("The reeve counts out the elder's dues from the common chest: %d coins.", n)
}

// HearWitnesses: an hour listening, and you know who has the right of it.
func (w *World) HearWitnesses(s *Settlement) string {
	d := s.Dispute
	if !w.youGovern(s) || d == nil {
		return "There's no quarrel before you."
	}
	d.Heard = true
	switch d.Right {
	case 0:
		return fmt.Sprintf("You hear them out, and their neighbours. It's plain the %ss have the right of it.", d.A)
	case 1:
		return fmt.Sprintf("You hear them out, and their neighbours. It's plain the %ss have the right of it.", d.B)
	}
	return fmt.Sprintf("You hear them out, and their neighbours. Both the %ss and the %ss have a fair claim.", d.A, d.B)
}

// Judge: find for one side (0 or 1) or split it (2).
func (w *World) Judge(s *Settlement, verdict int) string {
	d := s.Dispute
	if !w.youGovern(s) || d == nil {
		return "There's no quarrel before you."
	}
	s.Dispute = nil
	day := w.dayIndex()
	what := []string{"for the " + d.A + "s", "for the " + d.B + "s", "that it be split between them"}[verdict]
	switch {
	case verdict == d.Right:
		s.Prosper = e_clamp(s.Prosper+1, 0, 100)
		s.Standing = math.Min(10, s.Standing+1)
		return fmt.Sprintf("You find %s, and it's taken as just. The families shake on it, and the place is the steadier for it.", what)
	case verdict == 2 || d.Right == 2:
		s.Prosper = e_clamp(s.Prosper-0.3, 0, 100)
		return fmt.Sprintf("You find %s. Nobody's happy, but they'll live with it.", what)
	}
	// unjust
	s.Prosper = e_clamp(s.Prosper-1.5, 0, 100)
	s.Standing = math.Max(-10, s.Standing-2)
	wronged := []string{d.A, d.B}[d.Right]
	if s.Standing < 0 && s.Pop > familySize*3 {
		s.Pop -= familySize
		w.folkLeave(s, familySize)
		w.realmNews(day, s, 0.1, HGeneral, fmt.Sprintf("At %s the %s family, wronged by the elder's judgment, packed up and left.", s.Name, wronged))
		return fmt.Sprintf("You find %s. The %ss were in the right, and everyone knows it; they pack up and leave.", what, wronged)
	}
	return fmt.Sprintf("You find %s. The %ss were in the right, and the place knows it. There's muttering at the well.", what, wronged)
}

// MakeLaw and RepealLaw: the elder's laws.
func (w *World) MakeLaw(s *Settlement, key string) string {
	l := placeLawOf(key)
	if !w.youGovern(s) || l == nil {
		return ""
	}
	if hasStr(s.Laws, key) {
		return "It's already law."
	}
	if s.Pop < l.MinPop {
		return fmt.Sprintf("%s is too small for %s yet.", s.Name, l.Name)
	}
	s.Laws = append(s.Laws, key)
	w.realmNews(w.dayIndex(), s, 0.05, HGeneral, fmt.Sprintf("At %s the elder has made it law: %s.", s.Name, l.Name))
	return fmt.Sprintf("It's cried at the well and nailed to the hall door: %s. (%s.)", l.Name, l.Effect)
}

func (w *World) RepealLaw(s *Settlement, key string) string {
	if !w.youGovern(s) || !hasStr(s.Laws, key) {
		return ""
	}
	var keep []string
	for _, k := range s.Laws {
		if k != key {
			keep = append(keep, k)
		}
	}
	s.Laws = keep
	return fmt.Sprintf("%s is law no longer.", capFirst(placeLawOf(key).Name))
}

// StepDown: the place elects its own after you.
func (w *World) StepDown(s *Settlement) string {
	if !w.youGovern(s) {
		return ""
	}
	s.Elder, s.Dispute, s.Charter = "", nil, true
	w.realmNews(w.dayIndex(), s, 0.15, HGeneral, fmt.Sprintf("%s, who founded %s, has stepped down as its elder; the families will elect their own.", w.Player.Name, s.Name))
	w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s stepped down as elder of %s.", w.Player.Name, s.Name), w.Player.ID)
	return "You hand the hall's key to the reeve. They'll choose their own elders now, by the charter you leave them."
}

// governOptions: the elder's business at the hall (the town's menu at the
// court).
func (w *World) governOptions(g *Game, s *Settlement, add func(string, func(*Game) bool), m *JourneyMenu) {
	if !w.youGovern(s) {
		return
	}
	add(fmt.Sprintf("As elder: %s (%d people, %s)", s.Name, s.Pop, prosperWord(s.Prosper)), func(g *Game) bool {
		var laws []string
		for _, k := range s.Laws {
			laws = append(laws, placeLawOf(k).Name)
		}
		l := "no laws of your making"
		if len(laws) > 0 {
			l = "its laws: " + strings.Join(laws, "; ")
		}
		m.msg = fmt.Sprintf("%s: %d people, %s, and %s. They think %s of their elder.", s.Name, s.Pop, prosperWord(s.Prosper), l, standingWord(s.Standing))
		return false
	})
	if d := s.Dispute; d != nil {
		if !d.Heard {
			add(fmt.Sprintf("Hear the %ss and the %ss over %s (an hour)", d.A, d.B, d.Kind), func(g *Game) bool {
				m.msg = w.HearWitnesses(s)
				g.SkipTime(w.Clock+60, "You hear the witnesses...", nil)
				return false
			})
		}
		for v, label := range []string{"Find for the " + d.A + "s", "Find for the " + d.B + "s", "Split it between them"} {
			v := v
			add(label+" ("+d.Kind+")", func(g *Game) bool { m.msg = w.Judge(s, v); return false })
		}
	}
	if n := w.elderDues(s); n > 0 {
		add(fmt.Sprintf("Take the elder's dues (%d coins)", n), func(g *Game) bool { m.msg = w.TakeDues(s); return false })
	}
	for _, l := range placeLaws {
		l := l
		if hasStr(s.Laws, l.Key) {
			add("Repeal "+l.Name, func(g *Game) bool { m.msg = w.RepealLaw(s, l.Key); return false })
		} else {
			add("Make it law: "+l.Name, func(g *Game) bool { m.msg = w.MakeLaw(s, l.Key); return false })
		}
	}
	add("Step down as elder", func(g *Game) bool { m.msg = w.StepDown(s); return false })
}

func prosperWord(p float64) string {
	switch {
	case p >= 65:
		return "doing well"
	case p >= 40:
		return "getting by"
	}
	return "struggling"
}

func standingWord(s float64) string {
	switch {
	case s >= 3:
		return "well"
	case s <= -3:
		return "poorly"
	}
	return "fairly"
}

// addFoundersCarriers: a carrier's wagon along the founders' road between
// a place you founded and the town its families set out from, so its
// elder can get there (and anyone else).
func (w *World) addFoundersCarriers() {
	r := w.Realm
	if r == nil || len(r.Passages) == 0 {
		return
	}
	for _, f := range r.Foundings {
		if !f.Player || f.Fate != "founded" || r.passageBetween(f.Name, f.From) {
			continue
		}
		a, b := r.S(f.From), r.S(f.Name)
		if a == nil || b == nil {
			continue
		}
		id := 0
		for _, p := range r.Passages {
			id = max(id, p.ID)
		}
		days := r.roadDays(a, b)
		op := givenNames[int(hash01("carrier:"+f.Name)*float64(len(givenNames)))%len(givenNames)] + " " + surnames[int(hash01("carriers:"+f.Name)*float64(len(surnames)))%len(surnames)]
		r.Passages = append(r.Passages,
			&Passage{ID: id + 1, Kind: "wagon", Operator: op, From: a.Name, To: b.Name, Every: 3, Hour: 7, Seats: 6, Price: 3 + days*3, Days: days},
			&Passage{ID: id + 2, Kind: "wagon", Operator: op, From: b.Name, To: a.Name, Every: 3, Phase: 1, Hour: 7, Seats: 6, Price: 3 + days*3, Days: days})
	}
}
