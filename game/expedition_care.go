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
	if w.childrenCanCome(x, a) {
		return "" // they'll bring them
	}
	if w.expMinder(x, a) == nil {
		return fmt.Sprintf("%s shakes their head. \"I've children at home and nobody I'd leave them with.\"", firstName(a.Name))
	}
	return ""
}

// Older children going along when it's safe: a company bound only a few
// days out into gentle country (no mountains, snow, jungle, marsh, desert,
// ash or Hollow on the way's end) can take a parent's children of twelve
// and over, with no other parent at home, along with them, to help with the
// camp and see a little of the world beside their mother or father. They
// eat and sleep with the company, the grown-ups keep them back from
// anything that comes, and they come home with them.

const expChildAge = 12

// expSafe: an expedition a child could go on.
func (w *World) expSafe(x *Expedition) bool {
	if x.Days > 4 || w.Realm == nil {
		return false
	}
	switch w.Realm.at(x.TX, x.TY) {
	case RBMountain, RBSnow, RBJungle, RBMarsh, RBHollow, RBAshland, RBDesert, RBTundra:
		return false
	}
	return true
}

// childrenCanCome: a parent's children are all old enough, and the company
// safe enough, to bring them.
func (w *World) childrenCanCome(x *Expedition, a *Actor) bool {
	kids := w.youngChildrenOf(a)
	if len(kids) == 0 || !w.expSafe(x) {
		return false
	}
	for _, c := range kids {
		if w.AgeOf(c) < expChildAge {
			return false
		}
	}
	return true
}

// bringChildren: signing on, a parent brings their older children along
// (nothing paid them: they're there with their family).
func (w *World) bringChildren(x *Expedition, a *Actor) string {
	if w.otherParentHome(x, a) != nil || !w.childrenCanCome(x, a) {
		return ""
	}
	var names []string
	for _, c := range w.youngChildrenOf(a) {
		if !x.hasMember(c.ID) {
			x.Members = append(x.Members, &ExpMember{ID: c.ID, Name: c.Name, Role: "apprentice"})
			names = append(names, firstName(c.Name))
		}
	}
	if len(names) == 0 {
		return ""
	}
	return fmt.Sprintf(" %s comes along too: \"It's not far, and it's gentle country. They'll help with the camp.\"", strings.Join(names, " and "))
}

// hasMember: someone's signed on (or along).
func (x *Expedition) hasMember(id int) bool {
	for _, m := range x.Members {
		if m.ID == id {
			return true
		}
	}
	return false
}

// expGrown: the grown members of a company (the children along don't count).
func (x *Expedition) expGrown() int {
	n := 0
	for _, m := range x.Members {
		if m.Role != "apprentice" {
			n++
		}
	}
	return n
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
		if c.NPC.MindedBy != 0 || x.hasMember(c.ID) {
			continue // already minded (both parents going), or along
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
