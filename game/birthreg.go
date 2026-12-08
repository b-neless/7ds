package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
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
	Health  string // how she's faring, from what's true of her now (pregHealth)
	Race    Race   // the child's people (the mother's)
}

// ID: a pregnancy's own identity: the mother and the day it's due.
func (p Pregnancy) ID() string { return fmt.Sprintf("%d/%d", p.Mother, p.Due) }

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
		} else if wildCamp(f.At) {
			pg.Kind, pg.Lodging = "wild", "camp" // explorers' camp out in the wild
			if s := w.Realm.S(f.Ret); s != nil {
				pg.Kingdom = s.Kingdom
			}
		} else if onTheSea(f.At) {
			pg.Kind, pg.Lodging = "sea", "ship" // aboard ship, at sea (ships.go)
			if s := w.Realm.S(f.To); s != nil {
				pg.Kingdom = s.Kingdom
			}
		} else if f.To != "" {
			pg.Kind, pg.Lodging = "road", "road" // on the road between places
			if s := w.Realm.S(f.To); s != nil {
				pg.Kingdom = s.Kingdom
			}
		}
		out = append(out, pg)
	}
	for i := range out {
		out[i].Health = w.pregHealth(&out[i])
		if f := w.folkIdx().byID[out[i].Mother]; f != nil {
			out[i].Race = f.Race
		} else if a := w.actorByID(out[i].Mother); a != nil {
			out[i].Race = raceOf(a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Mother < out[j].Mother })
	return out
}

// pregHealth: how a mother-to-be is faring, from what's true of her now:
// sick, or sickness in her place; on the road or with no roof; going
// hungry where bread's dear; young for it, or nearer the end of her
// bearing years; else well.
func (w *World) pregHealth(p *Pregnancy) string {
	var why []string
	day := w.dayIndex()
	if p.Valley {
		if a := w.actorByID(p.Mother); a != nil && a.NPC != nil {
			if s := a.NPC.Sick; s != nil && s.Kind != IllPregnancy {
				why = append(why, "sick")
			}
			if age, ad := w.AgeOf(a), adultAge(raceOf(a)); age < ad+2 {
				why = append(why, "young for it")
			} else if age/lifespan(raceOf(a)) > 0.48 {
				why = append(why, "late in her years for it")
			}
		}
	} else if f := w.folkIdx().byID[p.Mother]; f != nil {
		if s := w.Realm.S(f.At); s != nil && s.Plague > 0 {
			why = append(why, "sickness in the place")
		}
		if age := w.folkAge(f, day); age < adultAge(f.Race)+2 {
			why = append(why, "young for it")
		} else if age/lifespan(f.Race) > 0.48 {
			why = append(why, "late in her years for it")
		}
		if mk := w.econ().Markets[f.At]; mk != nil && mk.Price["grain"] > 1.6*goodBase["grain"] {
			why = append(why, "hungry: bread's dear there")
		}
	}
	switch p.Lodging {
	case "none":
		why = append(why, "no roof of her own")
	case "road":
		why = append(why, "on the road")
	}
	if len(why) == 0 {
		return "well"
	}
	return strings.Join(why, ", ")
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
		if fd := w.founding(p.Place); p.Valley || w.Realm.S(p.Place) != nil || fd != nil && fd.Fate == "" || onTheRoad(p.Place) || wildCamp(p.Place) {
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
	// where she is when it comes (birth_away.go): at her stall or the
	// market, visiting her kin, or at home lying in, on her bed or bedroll
	away := w.labourAway(lp, mother, f, hour)
	if bed := n.Bed; bed != nil && away == "" {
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
	w.fetchMidwife(lp, mother)
	baby := w.Birth(mother, father)
	if baby == nil {
		return nil
	}
	w.LyingIn = setDayFor(w.LyingIn, mother.ID, w.dayIndex()+lyingInDays)
	lodging := h.Lodging
	if away != "" {
		lodging = away
		w.bornAway(mother, father, away)
	}
	w.Realm.Births = append(w.Realm.Births, &BirthRecord{Day: w.dayIndex(), Child: baby.ID, Mother: mother.ID, Place: place, Lodging: lodging, Settled: w.Realm.S(place) != nil, Kingdom: lp.Facts.S.Kingdom})
	return w.bindNewborn(baby, mother)
}

// birthRegistry: SIN's view of the world's births (WORLD BIRTH §21, §23).
func (w *World) birthRegistry() string {
	ps := w.pregnancies()
	today := w.dayIndex()
	byKind, byKing, byHome, byHealth := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	for _, p := range ps {
		byKind[p.Kind]++
		byKing[p.Kingdom]++
		byHome[p.Lodging]++
		if p.Health == "well" {
			byHealth["well"]++
		} else {
			byHealth["not well"]++
		}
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
	list("faring", byHealth)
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
		fmt.Fprintf(&b, "  [%s] %s (%s), in %s (%s, %s; %s): in %d days\n", p.ID(), name, RaceNames[p.Race], p.Place, p.Kind, p.Lodging, p.Health, p.Due-today)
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
	if fd := w.founding(f.At); w.Realm.S(f.At) == nil && (fd == nil || fd.Fate != "") && f.To == "" && !wildCamp(f.At) {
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

// fetchMidwife: someone comes to a birth out in the realm: a woman of the
// place who has borne children herself, sent for from her own house (or,
// in a town with a physician, the herb-wife from there). She's one of the
// place's people from its records, seen in its streets' people, by the bed.
func (w *World) fetchMidwife(lp *LivePlace, mother *Actor) {
	w.birthMidwife = nil
	m := w.liveMap(lp)
	if m == nil || mother.Map != m {
		return
	}
	day := w.dayIndex()
	var best *Folk
	bs := -1.0
	for _, f := range w.folkIdx().living(lp.Name) {
		if !f.Fem || f.Live || f.House == mother.NPC.House || w.folkAge(f, day) < adultAge(f.Race)+12 {
			continue
		}
		kids := 0
		for _, c := range w.folkIdx().living(lp.Name) {
			if c.Parents[0] == f.ID {
				kids++
			}
		}
		if kids == 0 {
			continue
		}
		sc := float64(kids) + hash01(fmt.Sprintf("midwife:%d:%d", f.ID, mother.ID))
		if sc > bs {
			best, bs = f, sc
		}
	}
	if best == nil {
		return // nobody came: the family managed alone
	}
	if s := w.Realm.S(lp.Name); s != nil {
		w.folkBandNow = w.folkBand()
		w.peopleTheTown(m, s)
	} else {
		w.townFolk, w.folkMap = nil, m
		w.folkBandNow = w.folkBand()
	}
	l := w.folkLook(best, day)
	a := &Actor{ID: -900, Kind: KNPC, Name: best.Name, Map: m, X: mother.X + 22, Y: mother.Y + 20, Dir: DirUp, Sheet: NewSheet(l), Anim: AnIdle}
	a.folk = &townFolkState{r: e.NewRand(uint64(best.ID) + 1), wait: 600, who: best.ID}
	a.FaceToward(mother.X, mother.Y)
	w.townFolk = append(w.townFolk, a)
	w.birthMidwife = a
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s came to help %s through the birth.", best.Name, mother.Name), mother.ID)
}

// expectantDay: a mother-to-be out in the realm near her time: she goes to
// the place's physician once to be looked at (paying for it), and in the
// last days she rests rather than going out to work.
func (w *World) expectantDay(a *Actor, lp *LivePlace, blk ActKind) *Activity {
	n := a.NPC
	if n.Expecting <= 0 || n.Expecting > 3*1440 || blk == ActSleep {
		return nil
	}
	m := w.liveMap(lp)
	if n.Consulted == 0 && w.Hour() >= 8 && w.Hour() < 17 {
		for _, o := range m.Objects {
			if o.Town != "physician" {
				continue
			}
			x, y := tileCenter(o.TX, o.TY+1)
			return newAct(ActHeal, "to the physician, the baby due soon", goTo(m, x, y), use(AnIdle, HNone, 25, func(w *World, a *Actor) bool {
				n.Consulted = w.dayIndex() + 1
				fee := 1 + lp.Facts.S.Care
				if a.Coins >= fee {
					a.Coins -= fee
				}
				a.Say("All's as it should be, they say. Any day now.", 3)
				return true
			}))
		}
	}
	if blk == ActWork && n.Expecting < 2*1440 {
		return w.regionAtHome(a, "resting: the baby's due any day", 60)
	}
	return nil
}
