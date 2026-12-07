package game

import (
	"fmt"
	"strings"
)

// Parents on expeditions (BIRTH §151). A parent of children still at home
// thinks of them before signing on:
//
//   - with a baby at home, only if the other parent stays with it; nobody
//     takes a baby, or leaves one, for a company bound into wild country;
//   - with older children, if the other parent stays, or if there's someone
//     they trust to mind them: kin first, then a household that knows the
//     children. Otherwise they say no;
//   - while they're away the children stay with whoever minds them, and go
//     home when a parent comes back;
//   - a parent who'd otherwise settle far away or stay at the camp comes
//     home to children;
//   - one who dies away leaves the children with the other parent, or with
//     whoever was minding them, for good.

// youngChildrenOf: a parent's children who are still children.
func (w *World) youngChildrenOf(a *Actor) []*Actor {
	var out []*Actor
	if a.NPC == nil {
		return nil
	}
	for _, id := range a.NPC.Children {
		c := w.actorByID(id)
		if c != nil && c.NPC != nil && !c.NPC.Dead && !c.Removed && isChild(c) {
			out = append(out, c)
		}
	}
	return out
}

// otherParentHome: the children's other parent, alive, at home and not
// signed on for this company too.
func (w *World) otherParentHome(x *Expedition, a *Actor) *Actor {
	for _, c := range w.youngChildrenOf(a) {
		for _, pid := range c.NPC.Parents {
			if pid == 0 || pid == a.ID {
				continue
			}
			o := w.actorByID(pid)
			if o == nil || o.NPC == nil || o.NPC.Dead || o.Removed || o.NPC.Away != "" || o.NPC.Expedition != 0 {
				continue
			}
			going := false
			for _, m := range x.Members {
				if m.ID == o.ID {
					going = true
				}
			}
			if !going {
				return o
			}
		}
	}
	return nil
}

// expMinder: who would mind the children: kin first, then a household that
// knows them, never anyone in this company.
func (w *World) expMinder(x *Expedition, a *Actor) *Actor {
	kids := w.youngChildrenOf(a)
	if len(kids) == 0 {
		return nil
	}
	away := map[int]bool{a.ID: true}
	for _, m := range x.Members {
		away[m.ID] = true
	}
	var alive []*Actor
	for _, o := range w.Actors {
		if o.NPC != nil && !o.NPC.Dead && !o.Removed && !away[o.ID] && o.NPC.Expedition == 0 {
			alive = append(alive, o)
		}
	}
	for _, k := range w.kinToRaise(kids[0]) {
		if !away[k.ID] && k.NPC.Home != nil && k.NPC.Home.Kind != BTavern {
			return k
		}
	}
	m := w.carerFor(kids[0], alive, true) // asked directly
	if m != nil && (m.NPC.R(a.ID).Aff < 30 || away[m.ID]) {
		return nil // not someone they'd trust with their children
	}
	return m
}

// childcareFor: why a parent won't sign on, if they won't.
func (w *World) childcareFor(x *Expedition, a *Actor) string {
	kids := w.youngChildrenOf(a)
	if len(kids) == 0 {
		return ""
	}
	if w.otherParentHome(x, a) != nil {
		return ""
	}
	for _, c := range kids {
		if w.careAge(c) {
			return fmt.Sprintf("%s shakes their head. \"Not with a baby at home. Not that far, not for that long.\"", firstName(a.Name))
		}
	}
	if w.expMinder(x, a) == nil {
		return fmt.Sprintf("%s shakes their head. \"I've children at home and nobody I'd leave them with.\"", firstName(a.Name))
	}
	return ""
}

// leaveChildrenMinded: setting out, the children go to whoever minds them
// (unless the other parent's at home).
func (w *World) leaveChildrenMinded(x *Expedition, a *Actor) {
	if w.otherParentHome(x, a) != nil {
		return
	}
	m := w.expMinder(x, a)
	if m == nil {
		return
	}
	var names []string
	for _, c := range w.youngChildrenOf(a) {
		if c.NPC.MindedBy != 0 {
			continue // already minded (both parents going)
		}
		c.NPC.MindedBy = m.ID
		if c.NPC.Home != nil {
			c.NPC.MindedFrom = c.NPC.Home.ID + 1
		}
		w.MoveHouse(c, m.NPC.Home)
		c.NPC.Act, c.Path = nil, nil
		names = append(names, firstName(c.Name))
	}
	if len(names) > 0 {
		m.NPC.Remember(w, MemHelped, a.ID, 0.5, "minding "+strings.Join(names, " and ")+" while "+firstName(a.Name)+" is away")
		x.note(w, fmt.Sprintf("%s left %s with %s.", firstName(a.Name), strings.Join(names, " and "), m.Name))
	}
}

// childrenBackHome: a parent home again (or lost): children who were
// minded go back to their own home, if a parent is there.
func (w *World) childrenBackHome(a *Actor) {
	for _, id := range a.NPC.Children {
		c := w.actorByID(id)
		if c == nil || c.NPC == nil || c.NPC.MindedBy == 0 {
			continue
		}
		var home *Building
		if i := c.NPC.MindedFrom - 1; i >= 0 && i < len(w.Buildings) {
			home = w.Buildings[i]
		}
		parentThere := false
		for _, pid := range c.NPC.Parents {
			if pa := w.actorByID(pid); pa != nil && pa.NPC != nil && !pa.NPC.Dead && !pa.Removed && pa.NPC.Expedition == 0 && pa.NPC.Home == home {
				parentThere = true
			}
		}
		if parentThere && home != nil {
			w.MoveHouse(c, home)
			c.NPC.MindedBy, c.NPC.MindedFrom = 0, 0
			c.NPC.Act, c.Path = nil, nil
			continue
		}
		if !w.livingParent(c) {
			c.NPC.Guardian = c.NPC.MindedBy // nobody to go back to: the minder keeps them
			c.NPC.MindedBy, c.NPC.MindedFrom = 0, 0
		}
	}
}
