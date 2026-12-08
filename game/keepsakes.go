package game

import "sort"

// Keepsakes (BIRTH §185). A toy a parent gives a child for a birthday is
// more than a toy: it's kept as a keepsake, marked with who gave it and
// when, and it stays one as the child grows (in the bag it says so). Let go
// of (sold, given away, put down and left), it's remembered as let go.

// keepsake: something given that will mean something (the first of its
// kind given is the one remembered).
func (w *World) keepsake(p *Actor, id ItemID, how string) {
	if p == nil || p.P == nil || id == INone {
		return
	}
	if p.P.Treasured == nil {
		p.P.Treasured = map[ItemID]string{}
	}
	if p.P.Treasured[id] == "" {
		p.P.Treasured[id] = how
	}
}

// keepsakesDay: a keepsake no longer in the bag is remembered as let go,
// once.
func (w *World) keepsakesDay() {
	p := w.Player
	if p == nil || p.P == nil || len(p.P.Treasured) == 0 {
		return
	}
	var ids []int
	for id := range p.P.Treasured {
		ids = append(ids, int(id))
	}
	sort.Ints(ids) // (in a fixed order)
	for _, i := range ids {
		id := ItemID(i)
		how := p.P.Treasured[id]
		if p.Inv.Count(id) > 0 || how == "" {
			continue
		}
		w.rememberChildhood(p, 0, "let go of the "+lowerFirst(Items[id].Name)+" that was "+how+";")
		delete(p.P.Treasured, id)
	}
}
