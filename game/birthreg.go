package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The world's pregnancies, and which of them is you (WORLD BIRTH §3-5,
// §20-22, §25). Every pregnancy in the world is kept on the mother: the
// valley's on its people (their Expecting), the realm's on its records
// (their Due day, where they are, their household and lodging). A new life
// is one of these, chosen from all of them alike by the world's own seed:
// no place, people, family or kind of home is favoured, so lives begin
// wherever there are pregnancies, as often as there are (a city's many,
// a hamlet's few, the valley's own share and no more).
//
// Once chosen, the world goes on, day by day, until her time comes; she
// lives as she would (her household may move; she may die, and then it
// wasn't to be and the world waits for another). The birth is where she
// is when it comes.

// Pregnancy: one of the world's pregnancies.
type Pregnancy struct {
	Mother  int
	Valley  bool   // one of the valley's people (else the realm's records)
	Due     int    // the day it's due
	Place   string // where she is now
	Kingdom string
	Kind    string // what kind of place: city, town, village, hamlet, camp, valley
	Lodging string // house, rooms, none, camp (the valley: house)
}

// pregnancies: every pregnancy in the world now, in a fixed order.
func (w *World) pregnancies() []Pregnancy {
	var out []Pregnancy
	today := w.dayIndex()
	home := w.homeName()
	hk := ""
	if h := w.Realm.Home(); h != nil {
		hk = h.Kingdom
	}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || n.Away != "" || n.Expecting <= 0 || n.Region != "" {
			continue
		}
		if n.Home == nil {
			continue
		}
		out = append(out, Pregnancy{Mother: a.ID, Valley: true, Due: today + int(math.Ceil(n.Expecting/1440)), Place: home, Kingdom: hk, Kind: "valley", Lodging: "house"})
	}
	for _, f := range w.Folk {
		if f.Died != 0 || f.Due == 0 || f.Live {
			continue
		}
		pg := Pregnancy{Mother: f.ID, Due: f.Due, Place: f.At, Lodging: f.Lodging, Kind: "camp"}
		if s := w.Realm.S(f.At); s != nil {
			pg.Kind, pg.Kingdom = s.Kind, s.Kingdom
		}
		out = append(out, pg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Mother < out[j].Mother })
	return out
}

// pickPregnancy: of the world's pregnancies now, the one that will be you:
// any of them as likely as any other, by the world's seed and the day.
func (w *World) pickPregnancy() *Pregnancy { return w.pickPregnancyWhere(nil) }

// pickPregnancyWhere: the same, among those a controlled test allows.
func (w *World) pickPregnancyWhere(only func(w *World, p Pregnancy) bool) *Pregnancy {
	ps := w.pregnancies()
	if only != nil {
		var keep []Pregnancy
		for _, p := range ps {
			if only(w, p) {
				keep = append(keep, p)
			}
		}
		ps = keep
	}
	// every pregnancy where people are: the valley, a settlement, a
	// founding's camp (one whose people are on the road between, or gone
	// beyond the realm's roads, can't be lived)
	var ok []Pregnancy
	for _, p := range ps {
		if fd := w.founding(p.Place); p.Valley || w.Realm.S(p.Place) != nil || fd != nil && fd.Fate == "" {
			ok = append(ok, p)
		}
	}
	if len(ok) == 0 {
		return nil
	}
	h := hash01(fmt.Sprintf("birth:%d:%d:%d", w.Seed, w.dayIndex(), len(ok)))
	p := ok[int(h*float64(len(ok)))%len(ok)]
	return &p
}

// pickBirth: (the valley's alone, for the older tests) the valley mother
// chosen, if the world's choice fell in the valley.
func (w *World) pickBirth() *Actor {
	if p := w.pickPregnancy(); p != nil && p.Valley {
		return w.actorByID(p.Mother)
	}
	return nil
}

// heldFolk: the realm mother whose child you'll be (nil if none, or if
// she's died).
func (w *World) heldFolk() *Folk {
	if w.heldBirth == 0 {
		return nil
	}
	f := w.folkIdx().byID[w.heldBirth]
	if f == nil || f.Died != 0 || f.Due == 0 {
		return nil
	}
	return f
}

// deliverAbroad: the birth out in the realm, where she is when her time
// comes: her place made live (liveplace.go), her household stepped out of
// the records into the world, the child born at home (in the house, the
// rented rooms, or the corner of the street where they keep their things),
// and the child is you.
func (w *World) deliverAbroad(f *Folk) *Actor {
	place, house := f.At, f.House
	lp, h := w.activate(place, house)
	w.heldBirth = 0
	if lp == nil || h == nil {
		return nil
	}
	mother := w.actorByID(f.ID)
	if mother == nil || mother.NPC == nil || mother.NPC.Dead {
		return nil
	}
	n := mother.NPC
	f.Due = 0
	var father *Actor
	if sp := w.actorByID(n.Spouse); sp != nil && sp.NPC != nil && !sp.NPC.Dead && !sp.Removed {
		father = sp
	}
	// the hour the child comes: any hour, as children do
	hour := hash01(fmt.Sprintf("birthhour:%d:%d", w.Seed, mother.ID)) * 24
	w.Clock = math.Floor(w.Clock/1440)*1440 + hour*60
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Region == lp.Name {
			a.NPC.Act, a.Path = nil, nil
		}
	}
	// the mother lying in: on her bed, or her bedroll
	if bed := n.Bed; bed != nil {
		w.SitOn(mother, bed, max(0, n.BedSpot))
	}
	mother.Sleeping = false
	n.Expecting = 0
	if n.Sick != nil && n.Sick.Kind == IllPregnancy {
		n.Sick = nil
	}
	// the family by her
	i := 0
	for _, a := range w.Actors {
		if a == mother || a.NPC == nil || a.NPC.Region != lp.Name || a.NPC.House != house || a.NPC.Dead || w.careAge(a) {
			continue
		}
		a.Sleeping = false
		w.StandUp(a)
		w.Teleport(a, mother.Map, mother.X+float64(i%2*2-1)*22*float64(1+i/2), mother.Y+18)
		w.Unstick(a)
		a.FaceToward(mother.X, mother.Y)
		i++
	}
	baby := w.Birth(mother, father)
	if baby == nil {
		return nil
	}
	w.LyingIn = setDayFor(w.LyingIn, mother.ID, w.dayIndex()+lyingInDays)
	w.Realm.Births = append(w.Realm.Births, &BirthRecord{Day: w.dayIndex(), Child: baby.ID, Mother: mother.ID, Place: place, Lodging: h.Lodging, Settled: true, Kingdom: w.kingdomOf(place)})
	return w.bindNewborn(baby, mother)
}

// birthRegistry: SIN's view of the world's births (WORLD BIRTH §21, §23).
func (w *World) birthRegistry() string {
	ps := w.pregnancies()
	today := w.dayIndex()
	byKind, byKing, byHome := map[string]int{}, map[string]int{}, map[string]int{}
	for _, p := range ps {
		byKind[p.Kind]++
		byKing[p.Kingdom]++
		byHome[p.Lodging]++
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Pregnancies in the world now: %d.\n", len(ps))
	list := func(title string, m map[string]int) {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		parts := []string{}
		for _, k := range ks {
			name := k
			if name == "" {
				name = "(none)"
			}
			parts = append(parts, fmt.Sprintf("%s %d", name, m[k]))
		}
		fmt.Fprintf(&b, "  %s: %s\n", title, strings.Join(parts, ", "))
	}
	list("by kind of place", byKind)
	list("by kingdom", byKing)
	list("by home", byHome)
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].Due < ps[j].Due })
	b.WriteString("Next due:\n")
	for i, p := range ps {
		if i >= 8 {
			break
		}
		name := w.nameOf(p.Mother)
		if f := w.folkIdx().byID[p.Mother]; f != nil {
			name = f.Name
		}
		fmt.Fprintf(&b, "  %s, in %s (%s, %s): in %d days\n", name, p.Place, p.Kind, p.Lodging, p.Due-today)
	}
	settled, camps := 0, 0
	at := map[string]int{}
	for _, r := range w.Realm.Births {
		if r.Settled {
			settled++
		} else {
			camps++
		}
		at[r.Lodging]++
	}
	fmt.Fprintf(&b, "Births on record: %d in settlements, %d in camps (in a house %d, in rooms %d, with no roof %d).", settled, camps, at["house"], at["rooms"], at["none"])
	if p := w.Player; p != nil && p.P != nil && bornInWorld(p) {
		fmt.Fprintf(&b, "\nYou were born in %s.", w.livingPlace(w.actorByID(p.P.Parents[0])))
	}
	return b.String()
}

// liveReport: SIN's view of the places lives are lived in.
func (w *World) liveReport() string {
	if len(w.Live) == 0 {
		return "No place out in the realm is lived in yet: every life so far has been the valley's."
	}
	var b strings.Builder
	for _, lp := range w.Live {
		fmt.Fprintf(&b, "%s (a %s of %s, lived in since day %d):\n", lp.Name, lp.Facts.S.Kind, lp.Facts.S.Kingdom, lp.Day)
		for _, h := range lp.Homes {
			where := h.Name
			if where == "" {
				where = fmt.Sprintf("no roof: their things at %d,%d", h.X, h.Y)
			}
			var who []string
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Region == lp.Name && a.NPC.House == h.House && !a.NPC.Dead {
					l := "?"
					if a.NPC.Act != nil {
						l = a.NPC.Act.Label
					}
					who = append(who, fmt.Sprintf("%s (%s, %d coins, %s)", a.Name, a.NPC.Title, a.Coins, l))
				}
			}
			fmt.Fprintf(&b, "  %s: %s\n", where, strings.Join(who, "; "))
		}
		for _, r := range lp.Rooms {
			fmt.Fprintf(&b, "  inside: %s\n", r.Name)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// goToFolk: SIN goes to someone living in the realm: their place made
// live with their household, as it is.
func (w *World) goToFolk(name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return "", fmt.Errorf("who?")
	}
	var f *Folk
	for _, g := range w.Folk {
		if g.Died == 0 && strings.ToLower(g.Name) == name {
			f = g
			break
		}
	}
	if f == nil {
		for _, g := range w.Folk {
			if g.Died == 0 && strings.Contains(strings.ToLower(g.Name), name) {
				f = g
				break
			}
		}
	}
	if f == nil {
		return "", fmt.Errorf("nobody of that name living in the realm")
	}
	if fd := w.founding(f.At); w.Realm.S(f.At) == nil && (fd == nil || fd.Fate != "") {
		return "", fmt.Errorf("%s is at %s, which isn't a place that can be walked", f.Name, f.At)
	}
	w.activate(f.At, f.House)
	a := w.actorByID(f.ID)
	if a == nil {
		return "", fmt.Errorf("couldn't reach %s", f.Name)
	}
	p := w.Player
	p.P.Away, p.P.Walking = "", ""
	w.StandUp(p)
	w.Teleport(p, a.Map, a.X, a.Y+TS)
	p.Invisible = 0
	return f.Name, nil
}
