package game

import (
	"fmt"
	"math"
)

// A child's grief (BIRTH §121). When someone of a child's own family dies
// (a mother or father, a brother or sister, a grandparent) it's a child's
// loss, by their age: a baby only knows that a face and a voice are gone,
// and is harder to settle for a while; an older child is told, by the
// parent left, as gently as they can, and misses them for days, each
// morning, the days longer the older they are; it's kept. Nothing in it is
// shown; it's felt.

// familyLoss: what someone is to you in your own family ("" if not close kin).
func (w *World) familyLoss(p, t *Actor) string {
	if p.P == nil || t.NPC == nil {
		return ""
	}
	fem := t.NPC.Pron == "she"
	pick := func(m, f string) string {
		if fem {
			return f
		}
		return m
	}
	for _, id := range p.P.Parents {
		if id == 0 {
			continue
		}
		if t.ID == id {
			return pick("father", "mother")
		}
		if t.NPC.Parents[0] == id || t.NPC.Parents[1] == id {
			return pick("brother", "sister")
		}
		if par := w.actorByID(id); par != nil && par.NPC != nil && (par.NPC.Parents[0] == t.ID || par.NPC.Parents[1] == t.ID) {
			return pick("grandfather", "grandmother")
		}
	}
	return ""
}

// childBereaved: a child of the family hears of a death in it.
func (w *World) childBereaved(t *Actor) {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) || !w.isMinor(p) || t == p {
		return
	}
	rel := w.familyLoss(p, t)
	if rel == "" {
		return
	}
	age := w.ageYears(p) / growScale(p)
	if age < 3 {
		// a face and a voice gone: harder to settle for a while
		c := w.ensureCare(p)
		c.Comfort = math.Max(0, c.Comfort-35)
		w.rememberChildhood(p, t.ID, "a face and a voice that were always there, gone:")
		return
	}
	pd := p.P
	pd.Mourning, pd.MournFor = 3+int(age/2), t.ID
	w.rememberChildhood(p, t.ID, fmt.Sprintf("lost my %s,", rel))
	// told, by the parent left, as gently as they can
	for _, par := range w.playerParents() {
		if par == t || par.NPC == nil || par.NPC.Dead {
			continue
		}
		par.Say(pickAmb(w, "Come here, love. I've something to tell you, and it's hard.", "Sit with me. It's about your "+rel+".", "They've gone, sweetheart. They're not coming back. But we're here."), 6)
		w.hearLine(p, par, par.Bubble, 2)
		par.NPC.Remember(w, MemChild, p.ID, 0.7, "told "+firstName(p.Name)+" about "+firstName(t.Name))
		break
	}
}

// mourningDay: a morning of missing them.
func (w *World) mourningDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Mourning <= 0 {
		return
	}
	pd := p.P
	pd.Mourning--
	who := "them"
	if t := w.actorByID(pd.MournFor); t != nil {
		if rel := w.familyLoss(p, t); rel != "" {
			who = "your " + rel
		}
	}
	w.Toast(fmt.Sprintf("You wake and remember, and miss %s.", who), 0xb0b8d0)
	if pd.Mourning == 0 {
		w.rememberChildhood(p, pd.MournFor, "the first days without them, and the morning it hurt a little less: missing")
	}
}
