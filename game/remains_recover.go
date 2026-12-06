package game

import (
	"fmt"
	"math"
	"sort"
)

// A friend brings their things home (LIFE §34). When someone dies away
// from home and lies where they fell, a friend of theirs (a close one, or
// a fellow Warden if they were one) goes out to them before the funeral,
// gathers up what they had with them, and carries it home to the family:
// the sword, the purse, the keepsake. The family remember who did it.
// Nobody but kin or a friend acting for them takes from the dead; anyone
// else would be thieving (remains.go).

// recoverer: who'd go for a dead friend's things.
func (w *World) recoverer(dead *Actor, o *Object) *Actor {
	heir := o.Owner
	var c []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a == dead || a == heir || n.Dead || a.Removed || isChild(a) || a.Kind != KNPC || n.Away != "" || a.Sleeping || n.Jailed {
			continue
		}
		if n.Act != nil && !n.Act.Interruptible {
			continue
		}
		r := n.Rel[dead.ID]
		close := r != nil && r.Aff >= 50
		comrade := dead.NPC != nil && dead.NPC.Role == RoleWarden && n.Role == RoleWarden
		if close || comrade {
			c = append(c, a)
		}
	}
	sort.Slice(c, func(i, j int) bool {
		ri, rj := c[i].NPC.Rel[dead.ID], c[j].NPC.Rel[dead.ID]
		ai, aj := 0.0, 0.0
		if ri != nil {
			ai = ri.Aff
		}
		if rj != nil {
			aj = rj.Aff
		}
		return ai > aj || ai == aj && c[i].ID < c[j].ID
	})
	if len(c) == 0 {
		return nil
	}
	return c[0]
}

// atHome: the remains lie in the heir's own house.
func (w *World) remainsAtHome(o *Object) bool {
	h := o.Owner
	if h == nil || h.NPC == nil || h.NPC.Home == nil {
		return h == nil
	}
	return w.BuildingAt(o.Map, o.X, o.Y-4) == h.NPC.Home
}

// recoveryHour: by daylight, a friend sets out for a fallen friend's
// things.
func (w *World) recoveryHour() {
	if h := w.Hour(); h < 8 || h > 17 {
		return
	}
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind != ORemains || o.Hidden || o.Owner == nil || len(o.Items) == 0 || o.Recovering || w.remainsAtHome(o) || !o.Found && w.remoteSpot(o) {
				continue
			}
			worth := false
			for id := range o.Items {
				worth = worth || id != ISpoiled
			}
			if !worth {
				continue
			}
			dead := w.deadOf(o)
			if dead == nil {
				continue
			}
			if a := w.recoverer(dead, o); a != nil {
				o.Recovering = true
				w.SetActivity(a, w.planRecover(a, dead, o))
			}
		}
	}
}

// planRecover: out to them, gather it up, home to the family.
func (w *World) planRecover(a *Actor, dead *Actor, o *Object) *Activity {
	heir := o.Owner
	var carried map[ItemID]int
	take := fxS(func(w *World, a *Actor) bool {
		carried = map[ItemID]int{}
		for id, k := range o.Items {
			if id != ISpoiled {
				carried[id] = k
				delete(o.Items, id)
				if id == IGoldCoin {
					a.Coins += k // carried for them, not theirs
				} else {
					a.Inv.Add(id, k)
				}
			}
		}
		a.Say(fmt.Sprintf("I'll see these home to %s, old friend.", firstName(heir.Name)), 3)
		return true
	})
	hx, hy := heir.X, heir.Y
	hm := heir.Map
	if hh := heir.NPC; hh != nil && hh.Home != nil {
		hm = hh.Home.Map
		hx, hy = hh.Home.Center()
	}
	give := fxS(func(w *World, a *Actor) bool {
		var names []string
		ids := make([]int, 0, len(carried))
		for id := range carried {
			ids = append(ids, int(id))
		}
		sort.Ints(ids)
		for _, i := range ids {
			id, k := ItemID(i), carried[ItemID(i)]
			if id == IGoldCoin {
				k = min(k, a.Coins)
				a.Coins -= k
				heir.Coins += k
			} else {
				k = min(k, a.Inv.Count(id))
				a.Inv.Take(id, k)
				heir.Inv.Add(id, k)
			}
			names = append(names, countName(id, k))
		}
		if heir == w.Player {
			w.Toast(fmt.Sprintf("%s brings you %s's things from where they fell: %s.", a.Name, firstName(dead.Name), joinAnd(names)), 0xd0c8b8)
		} else if heir.NPC != nil {
			heir.NPC.Remember(w, MemHelped, a.ID, 0.8, fmt.Sprintf("brought home %s's things", firstName(dead.Name)))
			r := heir.NPC.R(a.ID)
			r.Aff = math.Min(100, r.Aff+10)
		}
		w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s brought %s's things home to %s.", a.Name, dead.Name, heir.Name), a.ID, heir.ID)
		a.Say("They'd have wanted you to have them.", 3)
		return true
	})
	act := newAct(ActRespond, "bringing "+firstName(dead.Name)+"'s things home", goTo(o.Map, o.X, o.Y+TS), &Step{Kind: SFace, X: o.X, Y: o.Y}, use(AnWork, HNone, 3, nil), take, goTo(hm, hx, hy+TS), give)
	act.Interruptible = false
	act.Until = w.Clock + 240
	return act
}
