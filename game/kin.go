package game

import "fmt"

// Kin: who's who in your family, in the words a family uses (Mum, Dad, Gran,
// your sister, your cousin). Shown over their heads, so a baby can tell
// their family from the other faces about, and in the family tree.

// parentIDs: someone's mother and father, by ID (0 where unknown).
func parentIDs(a *Actor) [2]int {
	switch {
	case a == nil:
	case a.P != nil:
		return a.P.Parents
	case a.NPC != nil:
		return a.NPC.Parents
	}
	return [2]int{}
}

// childIDs: someone's children.
func childIDs(a *Actor) []int {
	switch {
	case a == nil:
	case a.P != nil:
		return a.P.Children
	case a.NPC != nil:
		return a.NPC.Children
	}
	return nil
}

// spouseID: who someone's married to (0: nobody).
func spouseID(a *Actor) int {
	switch {
	case a == nil:
	case a.P != nil:
		return a.P.Spouse
	case a.NPC != nil:
		return a.NPC.Spouse
	}
	return 0
}

func hasParent(ps [2]int, id int) bool { return id != 0 && (ps[0] == id || ps[1] == id) }

// shareParent: two people with a mother or father in common (and whether
// they share both).
func shareParent(a, b [2]int) (any, both bool) {
	n := 0
	for _, x := range a {
		if x != 0 && (x == b[0] || x == b[1]) {
			n++
		}
	}
	return n > 0, n == 2 || n == 1 && (a[0] == 0 || a[1] == 0 || b[0] == 0 || b[1] == 0)
}

// kinWord: what a is to p, in family words; "" for no kin. Close family
// first.
func (w *World) kinWord(p, a *Actor) string {
	if p == nil || a == nil || a == p {
		return ""
	}
	pp, ap := parentIDs(p), parentIDs(a)
	switch {
	case hasParent(pp, a.ID):
		return pickByLook(a, "Dad", "Mum", "Parent")
	case p.P != nil && p.P.Guardian == a.ID:
		return "Guardian"
	case spouseID(p) == a.ID && a.ID != 0:
		return pickByLook(a, "Husband", "Wife", "Spouse")
	case hasParent(ap, p.ID):
		return pickByLook(a, "Son", "Daughter", "Child")
	}
	if sh, both := shareParent(pp, ap); sh {
		if both {
			return pickByLook(a, "Brother", "Sister", "Sibling")
		}
		return pickByLook(a, "Half-brother", "Half-sister", "Half-sibling")
	}
	for _, pid := range pp {
		par := w.actorByID(pid)
		if par == nil {
			continue
		}
		gp := parentIDs(par)
		if hasParent(gp, a.ID) {
			return pickByLook(a, "Grandad", "Gran", "Grandparent")
		}
		if sh, _ := shareParent(gp, ap); sh && pid != a.ID {
			return pickByLook(a, "Uncle", "Aunt", "Aunt or uncle")
		}
		// a cousin: their parent is a brother or sister of yours
		for _, apid := range ap {
			if q := w.actorByID(apid); q != nil && q != par {
				if sh, _ := shareParent(gp, parentIDs(q)); sh {
					return "Cousin"
				}
			}
		}
	}
	for _, cid := range childIDs(p) {
		if hasParent(ap, cid) {
			return pickByLook(a, "Grandson", "Granddaughter", "Grandchild")
		}
	}
	// a niece or nephew: their parent is your brother or sister
	for _, apid := range ap {
		if q := w.actorByID(apid); q != nil {
			if sh, _ := shareParent(pp, parentIDs(q)); sh {
				return pickByLook(a, "Nephew", "Niece", "Nibling")
			}
		}
	}
	return ""
}

// closeKin: the nearest family (parents, guardian, brothers and sisters,
// spouse, children, grandparents), whose names show from further off.
func closeKin(word string) bool {
	switch word {
	case "", "Cousin", "Nephew", "Niece", "Nibling", "Uncle", "Aunt", "Aunt or uncle":
		return false
	}
	return true
}

// ageLabel: an age, as a family would say it.
func (w *World) ageLabel(a *Actor) string {
	y := w.ageYears(a)
	if a.NPC != nil && a.P == nil {
		y = w.AgeOf(a)
	}
	return w.yearsLabel(y)
}

// yearsLabel: an age in years, as people say it.
func (w *World) yearsLabel(y float64) string {
	days := y * DaysPerYear
	switch {
	case days < 1:
		return "newborn"
	case y < 1:
		// a year is DaysPerYear days: count it out in months of the year
		months := int(y * 12)
		if months < 1 {
			return fmt.Sprintf("%d days old", int(days))
		}
		if months == 1 {
			return "1 month old"
		}
		return fmt.Sprintf("%d months old", months)
	case y < 2:
		return fmt.Sprintf("1 year, %d months", int((y-1)*12))
	}
	return fmt.Sprintf("%d years old", int(y))
}
