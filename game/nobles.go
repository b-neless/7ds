package game

import (
	"fmt"
	"sort"
)

// Noble houses (WORLD BIRTH §6, §9). A few households of each city are of
// the great houses: they hold an estate in the country round it (a manor
// in one of the kingdom's villages) as well as their house in the city,
// and they keep both: the summer at the manor, the rest of the year in
// town, on the road between as the seasons turn, the household all
// together. They live on their lands' rents, in a large house at either
// end with the means that go with it; their people are lords and ladies. A
// child of theirs grows up between the two.

// nobleEstate: the village a noble household's manor stands in: one of the
// kingdom's villages near the city, the same for the same household.
func (w *World) nobleEstate(city *Settlement, house int) string {
	type cand struct {
		name string
		sc   float64
	}
	var cs []cand
	for _, s := range w.Realm.Settlements {
		if s.Kingdom != city.Kingdom || s.Home || s.Abandoned || s.Kind != "village" && s.Kind != "hamlet" {
			continue
		}
		d := float64(abs(s.X-city.X) + abs(s.Y-city.Y))
		if d > 20 {
			continue
		}
		cs = append(cs, cand{s.Name, d + hash01(fmt.Sprintf("estate:%d:%s", house, s.Name))*10})
	}
	if len(cs) == 0 {
		return ""
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].sc < cs[j].sc || cs[i].sc == cs[j].sc && cs[i].name < cs[j].name })
	return cs[0].name
}

// atManor: whether a noble household is at its manor on a day: the summer
// half of the year (spring and summer).
func atManor(day int) bool { return floorDiv(day, DaysPerSeason)%4 < 2 }

// nobleMoveDay: the next day a noble household goes to its other seat.
func nobleMoveDay(house, day int) int {
	off := int(hash01(fmt.Sprintf("noblemove:%d", house)) * 3)
	b := floorDiv(day-off, 2*DaysPerSeason)*2*DaysPerSeason + off
	for b <= day {
		b += 2 * DaysPerSeason
	}
	return b
}

// nobleMoveOn: a noble household goes to its other seat, all together.
func (w *World) nobleMoveOn(f *Folk, day int) {
	if f.Ret == "" || w.Realm.S(f.Ret) == nil || w.Realm.S(f.Ret).Abandoned {
		return
	}
	var hh []*Folk
	for _, g := range w.folkIdx().living(f.At) {
		if g.House == f.House {
			g.Arr = 0
			hh = append(hh, g)
		}
	}
	if w.putsOffMove(hh, w.roadDays(f.At, f.Ret), day) {
		for _, g := range hh {
			g.Arr = day + 2 // (a little one just come, or one due on the road: a few days more)
			w.folkIdx().arr[g.Arr] = append(w.folkIdx().arr[g.Arr], g)
		}
		return
	}
	from, to := f.At, f.Ret
	for _, g := range hh {
		g.Ret = from // (where they'll go back to)
	}
	w.folkMoveHousehold(hh, to)
	w.moveCounts(from, to, len(hh))
}

// nobleArrive: a noble household at one of its seats (the other, where
// they came from, is where they'll go next, when the season turns).
func (w *World) nobleArrive(f *Folk) {
	f.Lodging = "house"
	f.Arr = nobleMoveDay(f.House, w.folkNow())
	w.folkIdx().arr[f.Arr] = append(w.folkIdx().arr[f.Arr], f)
}

// liveNoblesDay: a noble household living as itself whose season at one
// seat is over goes to the other, you with them if you're theirs and a
// child.
func (w *World) liveNoblesDay() {
	day := w.dayIndex()
	p := w.Player
	for _, lp := range append([]*LivePlace(nil), w.Live...) {
		if w.Realm.S(lp.Name) == nil {
			continue
		}
		for _, h := range append([]*LiveHome(nil), lp.Homes...) {
			hh := w.folkHousehold(lp.Name, h.House)
			var lead *Folk
			for _, f := range hh {
				if f.Keep == "noble" && f.Arr != 0 {
					lead = f
				}
			}
			if lead == nil || lead.Arr > day || lead.To != "" {
				continue
			}
			mine := false
			for _, f := range hh {
				mine = mine || p != nil && f.ID == p.ID
			}
			if mine && (w.stageOf(p) >= StageAdult || w.livePlaceOf(p.Map) != lp) {
				continue
			}
			w.nobleMoveOn(lead, day)
			if lead.At != lp.Name {
				w.relocateLive(lp, h, lead.At)
			}
		}
	}
}

// nobleTitle: what the great houses' people are called.
func nobleTitle(f *Folk) string {
	if f.Fem {
		return "Lady"
	}
	return "Lord"
}
