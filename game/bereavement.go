package game

import (
	"fmt"
	"sort"
)

// Losing a parent (NO PREDETERMINED LIFE §7, §90). When someone dies
// leaving a husband or wife with young children, the household doesn't
// carry it alone, if it has people:
//
//   - their kin (the dead one's parents and brothers and sisters, the
//     widowed one's too) send what coin they can spare: a tenth of theirs;
//   - the neighbours who knew them bring food to the house, bread or what
//     they have, a little each;
//   - a widowed grandparent living alone may move in to help with the little
//     ones;
//   - and the widowed one is free to marry again in time.
//
// Help comes only from people who exist and have it to give: a family with
// no kin and no friends gets none, and has to manage.

// bereavementHelp: the dead's household is helped, as people can.
func (w *World) bereavementHelp(dead *Actor) {
	n := dead.NPC
	if n == nil {
		return
	}
	var kids []*Actor
	for _, id := range n.Children {
		if c := w.actorByID(id); c != nil && c.NPC != nil && !c.NPC.Dead && !c.Removed && isChild(c) {
			kids = append(kids, c)
		}
	}
	if len(kids) == 0 {
		return
	}
	// the one left raising them
	var left *Actor
	for _, pid := range w.parentIDs(kids[0]) {
		if a := w.actorByID(pid); pid != dead.ID && a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed {
			left = a
		}
	}
	if left == nil || left.NPC.Home == nil {
		return // nobody left to help: the children's care is fostering's (family_care.go)
	}
	home := left.NPC.Home
	kin := map[*Actor]bool{}
	for _, who := range []*Actor{dead, left} {
		for _, k := range w.grownKin(who) {
			if k != left && k != dead && !isChild(k) {
				kin[k] = true
			}
		}
	}
	var ks []*Actor
	for k := range kin {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return ks[i].ID < ks[j].ID })
	coins := 0
	for _, k := range ks {
		give := k.Coins / 10
		if give <= 0 {
			continue
		}
		k.Coins -= give
		left.Coins += give
		coins += give
		k.NPC.Remember(w, MemHelped, left.ID, 0.4, "sent what I could to "+firstName(left.Name)+" after "+firstName(dead.Name)+" died")
	}
	// neighbours who knew them bring food
	food := 0
	pan := w.pantryOf(home)
	for _, o := range w.Actors {
		on := o.NPC
		if on == nil || on.Dead || o.Removed || o == left || kin[o] || isChild(o) || on.Home == nil || on.Home == home {
			continue
		}
		r := on.Rel[dead.ID]
		if r == nil || r.Aff < 25 {
			continue
		}
		var from *Object
		if p := w.pantryOf(on.Home); p != nil && p.Items != nil {
			from = p
		}
		it := INone
		if from != nil {
			it = foodIn(from.Items)
		}
		switch {
		case it != INone && pan != nil:
			from.Items[it]--
			if from.Items[it] <= 0 {
				delete(from.Items, it)
			}
			if pan.Items == nil {
				pan.Items = map[ItemID]int{}
			}
			pan.Items[it]++
			food++
		case o.Coins >= 4:
			o.Coins -= 2
			left.Coins += 2
			coins += 2
		default:
			continue
		}
		left.NPC.R(o.ID).Aff += 4
	}
	// a widowed grandparent alone may come to help with the little ones
	moved := ""
	littles := false
	for _, c := range kids {
		if w.AgeOf(c) < 6 {
			littles = true
		}
	}
	if littles && !w.grownAtHomeBesides(home, left) {
		for _, k := range ks {
			kn := k.NPC
			if kn.Spouse != 0 || kn.Home == nil || kn.Home == home || kn.Home.Kind == BTavern || w.AgeOf(k) < 40 || w.AgeOf(k)/lifespan(raceOf(k)) > 0.85 {
				continue
			}
			alone := true
			for _, r := range kn.Home.Residents {
				if r != k {
					alone = false
				}
			}
			isGrand := false
			for _, pid := range append(append([]int(nil), dead.NPC.Parents[:]...), left.NPC.Parents[:]...) {
				if pid == k.ID {
					isGrand = true
				}
			}
			if alone && isGrand {
				w.MoveHouse(k, home)
				k.NPC.Act, k.Path = nil, nil
				kn.Remember(w, MemHelped, left.ID, 0.7, "came to live with "+firstName(left.Name)+" and the little ones")
				moved = firstName(k.Name)
				break
			}
		}
	}
	if coins > 0 || food > 0 || moved != "" {
		what := fmt.Sprintf("%d coins and %d loaves and dishes", coins, food)
		if moved != "" {
			what += "; " + moved + " came to live with them"
		}
		w.ChronicleKind(HGeneral, 1, fmt.Sprintf("After %s died, family and neighbours helped %s and the children: %s.", dead.Name, left.Name, what), left.ID, dead.ID)
	}
}

// grownAtHomeBesides: someone grown in the house besides this one.
func (w *World) grownAtHomeBesides(h *Building, a *Actor) bool {
	for _, r := range h.Residents {
		if r != a && r.NPC != nil && !r.NPC.Dead && !r.Removed && !isChild(r) {
			return true
		}
	}
	return false
}

// grownKin: a grown person's own family: their parents, brothers and
// sisters, and grown children, alive and here.
func (w *World) grownKin(a *Actor) []*Actor {
	var out []*Actor
	seen := map[int]bool{a.ID: true}
	add := func(o *Actor) {
		if o == nil || o.NPC == nil || seen[o.ID] || o.NPC.Dead || o.Removed || o.NPC.Away != "" || isChild(o) {
			return
		}
		seen[o.ID] = true
		out = append(out, o)
	}
	for _, pid := range a.NPC.Parents {
		if pid != 0 {
			add(w.actorByID(pid))
		}
	}
	for _, o := range w.Actors {
		if o.NPC == nil || o == a {
			continue
		}
		for _, pid := range a.NPC.Parents {
			if pid != 0 && (o.NPC.Parents[0] == pid || o.NPC.Parents[1] == pid) {
				add(o)
			}
		}
	}
	for _, id := range a.NPC.Children {
		add(w.actorByID(id))
	}
	return out
}
