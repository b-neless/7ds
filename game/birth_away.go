package game

import (
	"fmt"
	"sort"
)

// Born away from home (WORLD BIRTH §5): the child comes where the mother
// is when her time comes, and that isn't always at home. A woman who keeps
// a stall may be at it in the square on a working day; anyone may be at
// the market buying, or round at her mother's or a sister's house of an
// afternoon or evening. The family come running, the place's midwife is
// fetched, and the child is born there, in the street by the stall or in
// the kin's house, and carried home after. The hour is the hour children
// come (any), and where she is by it is her own day's. Or at the inn, of an
// evening for the company; the innkeeper gives them a room upstairs.

// labourAway: where labour finds a mother, if not at home ("market" or
// "visiting"), putting her there.
func (w *World) labourAway(lp *LivePlace, mother *Actor, f *Folk, hour float64) string {
	m := w.liveMap(lp)
	if m == nil || mother.NPC == nil {
		return ""
	}
	roll := hash01(fmt.Sprintf("labourwhere:%d:%d", w.Seed, mother.ID))
	work := hour >= 9 && hour < 17 && !w.IsRestDay()
	day := hour >= 9 && hour < 21
	evening := hour >= 17 && hour < 22
	kind := ""
	switch {
	case w.labourTest != "":
		kind = w.labourTest // (a test's controlled choice)
	case work && (mother.NPC.Occupation == "merchant" || mother.NPC.Occupation == "trader") && roll < 0.6:
		kind = "market"
	case day && roll < 0.1:
		kind = "market"
	case day && roll < 0.22:
		kind = "visiting"
	case evening && roll < 0.3:
		kind = "inn"
	}
	switch kind {
	case "market":
		st := w.foodStall(m)
		if st == nil {
			return ""
		}
		x, y := tileCenter(st.TX+1, st.TY+1)
		w.StandUp(mother)
		w.Teleport(mother, m, x, y+TS)
		w.Unstick(mother)
		return "market"
	case "inn":
		r := w.innUpstairs(lp)
		if r == nil {
			return ""
		}
		w.StandUp(mother)
		w.Teleport(mother, r, float64(2*TS+TS/2), float64(2*TS+TS/2))
		w.Unstick(mother)
		return "inn"
	case "visiting":
		kin := w.kinHouseOf(lp, f)
		if kin == 0 {
			return ""
		}
		_, h := w.activate(lp.Name, kin)
		b := w.liveHomeBld(h)
		if h == nil || b == nil {
			return ""
		}
		x, y := w.insidePoint(b)
		w.StandUp(mother)
		w.Teleport(mother, b.Map, x, y)
		w.Unstick(mother)
		return "visiting"
	}
	return ""
}

// kinHouseOf: a household of a mother's own kin in her place (her mother's
// or father's, or a brother's or sister's), not her own.
func (w *World) kinHouseOf(lp *LivePlace, f *Folk) int {
	var houses []int
	for _, g := range w.folkIdx().living(lp.Name) {
		if g.House == f.House || g.House == 0 || g.Lodging != "house" && g.Lodging != "rooms" {
			continue
		}
		parent := g.ID == f.Parents[0] || g.ID == f.Parents[1]
		sibling := f.Parents[0] != 0 && g.Parents[0] == f.Parents[0]
		if (parent || sibling) && g.ID != 0 {
			houses = append(houses, g.House)
		}
	}
	if len(houses) == 0 {
		return 0
	}
	sort.Ints(houses)
	return houses[0]
}

// bornAway: a birth away from home, remembered by the parents for what it
// was.
func (w *World) bornAway(mother, father *Actor, kind string) {
	what := map[string]string{
		"market":   "had the baby at the market, by the stalls, with half the square running for the midwife",
		"visiting": "had the baby at my kin's house, not home: it came before I could get back",
		"inn":      "had the baby at the inn: the innkeeper gave us a room upstairs, and the whole house sat up for the news",
	}[kind]
	if what == "" {
		return
	}
	mother.NPC.Remember(w, MemHelped, mother.ID, 0.6, what)
	if father != nil && father.NPC != nil {
		father.NPC.Remember(w, MemHelped, mother.ID, 0.5, map[string]string{
			"market":   "ran to the market when they told me: the baby came there",
			"visiting": "the baby came at her kin's house, not at home",
			"inn":      "the baby came at the inn, in a room the innkeeper gave us",
		}[kind])
	}
}

// innUpstairs: a room upstairs at the place's inn.
func (w *World) innUpstairs(lp *LivePlace) *Map {
	m := w.liveMap(lp)
	if m == nil {
		return nil
	}
	for i, b := range m.Facades {
		if b.Kind == BTavern {
			dx, dy := facadeDoor(b)
			return w.liveRoom(lp, fmt.Sprintf("innroom:%d", i), b.Name+": a room upstairs", dx, dy)
		}
	}
	return nil
}
