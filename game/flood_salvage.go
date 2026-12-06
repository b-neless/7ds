package game

import (
	"fmt"
	"math"
	"sort"
)

// After the flood (LIFE §36). When the Wend goes back to its bed it
// leaves driftwood along the banks, branches and broken timber brought
// down from the woods upstream, and anything left lying on the low
// meadow is carried off and stranded where the water dropped it. For a
// couple of days after, villagers who've a use for it (the woodcutter,
// farmers and fishers, households short of coin) walk the banks
// salvaging: driftwood for the fire, and whatever else turns up. What's
// plainly yours (you put it down there) an honest finder brings back to
// you; someone less scrupulous keeps it, and you'll not know who. You can
// salvage too.

const salvageDays = 2

// strandFlotsam: when the water's gone down.
func (w *World) strandFlotsam() {
	m := w.Over
	banks := w.paddleBanks()
	if m == nil || len(banks) == 0 {
		return
	}
	// what lay on the meadow is carried off downstream
	var swept []*Object
	plain := map[int]bool{}
	for _, i := range w.plain {
		plain[int(i)] = true
	}
	for _, o := range m.Objects {
		if o.Kind == OItem && !o.Hidden && plain[o.TY*m.W+o.TX] {
			swept = append(swept, o)
		}
	}
	at := func(k int) (float64, float64) {
		b := banks[(k*7+3)%len(banks)]
		x, y := tileCenter(b.bx, b.by)
		return x + float64(k%3-1)*6, y
	}
	for k, o := range swept {
		x, y := at(k + 20)
		o.X, o.Y, o.TX, o.TY = x, y, int(x)/TS, int(y)/TS
		o.Flotsam = true
	}
	// and driftwood comes down
	n := 6
	if w.env().GreatNow {
		n = 12
	}
	for k := 0; k < n; k++ {
		x, y := at(k)
		o := w.putDown(m, x, y, IWood, 1)
		o.Name = "Driftwood"
		o.Flotsam = true
	}
	w.SalvageUntil = w.dayIndex() + salvageDays
	w.PostNotice(fmt.Sprintf("Day %d: The flood's left driftwood all along the Wend's banks, and whatever was on the meadow is strewn downstream.", w.Day()))
}

// flotsamLeft: what's still lying along the banks.
func (w *World) flotsamLeft() []*Object {
	var out []*Object
	for _, o := range w.Over.Objects {
		if o.Kind == OItem && !o.Hidden && o.Flotsam {
			out = append(out, o)
		}
	}
	return out
}

// salvager: someone who'd walk the banks for it.
func (w *World) salvager(a *Actor) bool {
	n := a.NPC
	if n == nil || isChild(a) || n.Dead || a.Removed || a.Kind != KNPC || n.Away != "" {
		return false
	}
	switch n.Role {
	case RoleWoodcutter, RoleFarmer, RoleFisher:
		return true
	}
	return a.Coins < 15
}

// planSalvage: down to the banks for the nearest thing stranded there.
func (w *World) planSalvage(a *Actor) *Activity {
	if w.dayIndex() > w.SalvageUntil || w.flooding() || !w.salvager(a) || a.Map != w.Over {
		return nil
	}
	left := w.flotsamLeft()
	if len(left) == 0 {
		return nil
	}
	sort.Slice(left, func(i, j int) bool {
		return dist(left[i].X, left[i].Y, a.X, a.Y) < dist(left[j].X, left[j].Y, a.X, a.Y)
	})
	o := left[0]
	return newAct(ActLeisure, "salvaging after the flood", goTo(w.Over, o.X, o.Y+4), use(AnWork, HNone, 2, func(w *World, a *Actor) bool {
		w.salvage(a, o)
		return true
	}))
}

// salvage: picked up: kept, or brought back to whoever it plainly is.
func (w *World) salvage(a *Actor, o *Object) {
	if o.Hidden || !o.Flotsam {
		return
	}
	id, k, owner := ItemID(o.Var), o.Stage, o.Owner
	p := w.Player
	honest := a.NPC.Tr.Generous > 0.4 || a.NPC.Tr.Pious > 0.5
	w.RemoveObject(o)
	if owner == p && p != nil && honest {
		p.Inv.Add(id, k)
		r := a.NPC.R(p.ID)
		r.Aff = math.Min(100, r.Aff+2)
		w.Toast(fmt.Sprintf("%s found your %s washed up by the flood and brings it back to you.", a.Name, lower(itemCount(id, k))), 0xd0e0c0)
		return
	}
	a.Inv.Add(id, k)
	if id == IWood && a.Inv.Count(IWood) >= 4 && a.NPC.Home != nil {
		// dried out, it goes on their fire
		a.Inv.Take(IWood, 2)
	}
}
