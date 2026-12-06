package game

import (
	"fmt"
	"math"
	"sort"
)

// The Wardens' issued kit (LIFE §33). A Warden's spear and the armour on
// their back are the Wardens', issued from the armoury at the Post, not
// theirs to leave: when a Warden dies the kit goes back to the Post's
// armoury and only their own things go to their kin. Taking it off the
// body is taking from the Wardens, kin or not, and a Warden who sees it
// will say so; hand it back to any Warden and it goes back on the rack,
// with the Wardens' thanks.

// issuedKit: what of a dead Warden's things belongs to the Wardens.
func (w *World) issuedKit(d *Actor, id ItemID) bool {
	if d == nil || d.NPC == nil || d.NPC.Role != RoleWarden {
		return false
	}
	if id == ISpear || id == ISword {
		return true
	}
	it := Items[id]
	return it != nil && it.Slot == SlotBody && it.Armour >= 10 // mail or plate, not a jerkin of their own
}

// kitBackToPost: the dead Warden's issue goes back to the armoury; what's
// left goes on to their kin (layToRest). Returns what went back.
func (w *World) kitBackToPost(o *Object, d *Actor) []string {
	post := w.BuildingByKind(BWarden)
	if post == nil || d == nil {
		return nil
	}
	var back []string
	for id, k := range o.Items {
		if k > 0 && w.issuedKit(d, id) {
			post.Stock[id] += k
			delete(o.Items, id)
			back = append(back, lower(Items[id].Name))
		}
	}
	sort.Strings(back)
	if len(back) > 0 {
		w.ChronicleKind(HGeneral, 1, fmt.Sprintf("The Wardens took back %s's %s for the armoury.", d.Name, joinAnd(back)))
	}
	return back
}

// tookKit: you've taken a Warden's issue off their body.
func (w *World) tookKit(a *Actor, d *Actor, id ItemID) {
	if a.P == nil {
		return
	}
	if a.P.KitFrom == nil {
		a.P.KitFrom = map[ItemID]int{}
	}
	a.P.KitFrom[id]++
	for _, b := range w.Actors {
		if b.NPC == nil || b.NPC.Role != RoleWarden || b.NPC.Dead || b.Removed || b == d || b.Sleeping || b.Map != a.Map || dist(b.X, b.Y, a.X, a.Y) > 9*TS || !w.LineOfSight(b.Map, b.X, b.Y-14, a.X, a.Y-14) {
			continue
		}
		r := b.NPC.R(a.ID)
		r.Aff = math.Max(-100, r.Aff-8)
		b.Say("That's the Wardens' "+lower(Items[id].Name)+", not "+firstName(d.Name)+"'s to leave. It goes back to the Post.", 4)
		b.NPC.Remember(w, MemTheft, a.ID, 0.5, "took the Wardens' kit off "+firstName(d.Name)+"'s body")
		return
	}
}

// returnedKit: handing a Warden's issue back to a Warden.
func (w *World) returnedKit(npc *Actor, id ItemID) (string, bool) {
	p := w.Player
	if npc.NPC == nil || npc.NPC.Role != RoleWarden || p.P.KitFrom[id] <= 0 {
		return "", false
	}
	p.P.KitFrom[id]--
	if post := w.BuildingByKind(BWarden); post != nil {
		post.Stock[id]++
	} else {
		npc.Inv.Add(id, 1)
	}
	r := npc.NPC.R(p.ID)
	r.Trust = math.Min(100, r.Trust+8)
	r.Respect = math.Min(100, r.Respect+5)
	return "The Wardens' " + lower(Items[id].Name) + ". Back on the rack where it belongs. Thank you.", true
}
