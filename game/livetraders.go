package game

import (
	"fmt"
	"sort"
)

// Travelling merchants (BIRTH §240; WORLD BIRTH §7, §10, §15). A few
// households of the towns and cities live on the roads between markets:
// they stay some days in a market town (in rooms at the inn's end of the
// street, a stall in its square), then load the cart and take the road to
// the next, and so on, year in year out. Their children are born where the
// family is: in a market town or on the road; a child of theirs grows up
// travelling alongside, sees the markets again and again, and comes to know
// them; a child who goes round the stalls with a trader parent picks up the
// trade (and may or may not want it).

// traderStay: the days a travelling household stays in a market town.
func traderStay(house int, place string) int {
	return 4 + int(hash01(fmt.Sprintf("stay:%d:%s", house, place))*5)
}

// isTrader: a household that lives by travelling between markets.
func isTrader(hh []*Folk) bool {
	for _, f := range hh {
		if tradesTravelling(f.Work) {
			return true
		}
	}
	return false
}

// nextMarket: the market town a travelling household goes on to from where
// it is: one of the nearer towns or cities with a market, not the one
// they've just left, the same choice for the same household on the same
// day.
func (w *World) nextMarket(from string, house, day int) string {
	fs := w.Realm.S(from)
	if fs == nil {
		return ""
	}
	type cand struct {
		name string
		sc   float64
	}
	var cs []cand
	for _, s := range w.Realm.Settlements {
		if s.Name == from || s.Home || s.Abandoned || s.Kind != "town" && s.Kind != "city" {
			continue
		}
		d := float64(abs(s.X-fs.X) + abs(s.Y-fs.Y))
		if d > 40 {
			continue
		}
		cs = append(cs, cand{s.Name, d + hash01(fmt.Sprintf("route:%d:%d:%s", house, day, s.Name))*20})
	}
	if len(cs) == 0 {
		return ""
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].sc < cs[j].sc || cs[i].sc == cs[j].sc && cs[i].name < cs[j].name })
	return cs[0].name
}

// traderMoveOn: a travelling household whose days in a market town are up
// takes the road to the next (a child due on the way puts some off a few
// days; a baby days old keeps them all).
func (w *World) traderMoveOn(f *Folk, day int) {
	var hh []*Folk
	for _, g := range w.folkIdx().living(f.At) {
		if g.House == f.House {
			hh = append(hh, g)
		}
	}
	if len(hh) == 0 {
		return
	}
	next := w.nextMarket(f.At, f.House, day)
	if seafaring(hh) {
		next = w.nextPort(f.At, f.House, day) // a ship's household: the next port (ships.go)
	}
	wait := 0
	switch {
	case next == "":
		wait = traderStay(f.House, f.At) // no market in reach: they trade here a while longer
	case w.putsOffMove(hh, w.roadDays(f.At, next), day):
		wait = 2 // (they'll go when the little one's come and they're fit)
	}
	if wait > 0 {
		for _, g := range hh {
			g.Arr = day + wait
			w.folkIdx().arr[g.Arr] = append(w.folkIdx().arr[g.Arr], g)
		}
		return
	}
	for _, g := range hh {
		g.Arr = 0
	}
	from := f.At
	w.folkMoveHousehold(hh, next)
	w.moveCounts(from, next, len(hh))
}

// liveTradersDay: a travelling household living as itself whose days in a
// market town are up takes the road on, you with them if you're theirs and
// still a child (grown, you stay where you are).
func (w *World) liveTradersDay() {
	day := w.dayIndex()
	p := w.Player
	for _, lp := range append([]*LivePlace(nil), w.Live...) {
		if w.Realm.S(lp.Name) == nil {
			continue
		}
		for _, h := range append([]*LiveHome(nil), lp.Homes...) {
			hh := w.folkHousehold(lp.Name, h.House)
			if len(hh) == 0 || !isTrader(hh) {
				continue
			}
			lead := hh[0]
			for _, f := range hh {
				if f.Arr != 0 {
					lead = f
				}
			}
			if lead.Arr == 0 || lead.Arr > day || lead.To != "" {
				continue
			}
			mine := false
			for _, f := range hh {
				mine = mine || p != nil && f.ID == p.ID
			}
			if mine && (w.stageOf(p) >= StageAdult || w.livePlaceOf(p.Map) != lp) {
				continue
			}
			w.traderMoveOn(lead, day)
			if lead.At != lp.Name {
				w.relocateLive(lp, h, lead.At)
			}
		}
	}
}

// traderHouse: whether someone belongs to a travelling household (a child
// or the husband or wife of one of its traders).
func (w *World) traderHouse(f *Folk) bool {
	ix := w.folkIdx()
	for _, id := range []int{f.Parents[0], f.Parents[1], f.Spouse} {
		if g := ix.byID[id]; g != nil && g.House == f.House && tradesTravelling(g.Work) && g.Died == 0 {
			return true
		}
	}
	return false
}

// travellingCompanions: coming into a market town with a travelling
// household of your own (BIRTH §240), the other travelling households
// staying there are the people you see again and again on the round: they
// become people as you meet them, and a child comes to know them as
// companions of the road: the first meeting kept, and every meeting after
// a recognising ("the Hale family again").
func (w *World) travellingCompanions(lp *LivePlace, mine int) {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) {
		return
	}
	if p.P.PostOnce == nil {
		p.P.PostOnce = map[string]int{}
	}
	seen := map[int]bool{}
	for _, f := range w.folkIdx().living(lp.Name) {
		if f.House == mine || seen[f.House] || f.To != "" || !tradesTravelling(f.Work) {
			continue
		}
		seen[f.House] = true
		w.meetHousehold(lp, f.House) // (they're people now, there in the town)
		key := fmt.Sprintf("companions:%d", f.House)
		met := p.P.PostOnce[key]
		p.P.PostOnce[key] = met + 1
		fam := lastName(f.Name)
		if met == 0 {
			w.rememberChildhood(p, f.ID, fmt.Sprintf("met the %s family, who travel the markets too, at %s", fam, lp.Name))
		} else {
			w.rememberChildhood(p, f.ID, fmt.Sprintf("saw the %s family again at %s: companions of the road", fam, lp.Name))
			for _, g := range w.folkHousehold(lp.Name, f.House) {
				if a := w.actorByID(g.ID); a != nil && a.NPC != nil {
					r := a.NPC.R(p.ID)
					r.Fam = min(100, r.Fam+8)
				}
			}
		}
	}
}
