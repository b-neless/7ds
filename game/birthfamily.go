package game

import (
	"fmt"
	"math"
)

// Birth circumstances (LIFE §61). A child's start can be into a chosen
// kind of household, as long as one like it really lives in the valley:
// a farming or fishing family, the smith's, the innkeeper's, a
// woodcutter's out by the forest, a Warden's; or taken in as a foundling
// by a couple with no children of their own, who are your family as truly
// as any. If there's no such household, you're born to another and told
// so. Royal, underground, caravan and island births would need places that
// can be walked, and the valley is the only one that can.

var BirthKinds = []string{"Any household", "A farming family", "A fishing family", "The smith's family", "The innkeeper's family", "A woodcutter's family, by the forest", "A Warden's family", "Taken in as a foundling"}

var BirthBlurb = []string{
	"Whichever of the valley's families you're born to.",
	"Up before dawn, fields and beasts, bread and cabbages.",
	"The river: nets, rods, the smell of the smokehouse.",
	"The forge's ring from morning to night, and iron in your blood.",
	"The Kettle: noise, music, travellers, and always something cooking.",
	"Out where the trees begin: axes, timber, and the woods for a garden.",
	"A Warden in the house: rounds, the yard, and the valley's peace.",
	"Left at a door as a baby and taken in by a couple (one with no children of their own, if there is one), who are your family as truly as any.",
}

// householdKind: whether a household is of a kind.
func householdKind(h household, kind int) bool {
	roles := []Role{h.a.NPC.Role, h.b.NPC.Role}
	has := func(rs ...Role) bool {
		for _, r := range roles {
			for _, x := range rs {
				if r == x {
					return true
				}
			}
		}
		return false
	}
	switch kind {
	case 1:
		return has(RoleFarmer)
	case 2:
		return has(RoleFisher)
	case 3:
		return has(RoleSmith)
	case 4:
		return has(RoleInnkeeper, RoleCook)
	case 5:
		return has(RoleWoodcutter)
	case 6:
		return has(RoleWarden)
	case 7:
		return len(h.a.NPC.Children) == 0 && len(h.b.NPC.Children) == 0
	}
	return true
}

// householdFor: the household for the kind asked for, or any if there's
// none like it (and a word to say so).
func (w *World) householdFor(p *Actor, kind int) (household, string, bool) {
	hs := w.households()
	if len(hs) == 0 {
		return household{}, "", false
	}
	var fit []household
	for _, h := range hs {
		if householdKind(h, kind) {
			fit = append(fit, h)
		}
	}
	note := ""
	if len(fit) == 0 {
		fit = hs
		if kind != 7 { // a family with children of their own can take a foundling in too
			note = fmt.Sprintf(" (There's no %s in this valley, so you were born to another.)", lower(BirthKinds[kind]))
		}
	}
	h := fit[int(hash01(fmt.Sprintf("born:%s:%d", p.Name, w.Seed))*float64(len(fit)))%len(fit)]
	return h, note, true
}

// takenIn: a foundling's start: the parents' memory of the day, and the
// chronicle's.
func (w *World) takenIn(p *Actor, h household) {
	p.P.Adopted = true
	for _, par := range []*Actor{h.a, h.b} {
		par.NPC.Remember(w, MemChild, p.ID, 0.9, "found "+firstName(p.Name)+" at our door and kept them")
		r := par.NPC.R(p.ID)
		r.Aff = math.Min(100, r.Aff+5)
	}
}
