package game

import (
	"fmt"
	"sort"
	"strings"
)

// SIN's view of childhood (BIRTH §208-212). Ordinary play never shows
// these: hidden potential, care records and the like are for the
// administrator only.
//
//	/child <name|me>     a newborn or child: age, stage, abilities and when the rest come,
//	                     care (needs, crying, carrier, minder, feeds), words, hidden magic
//	/household <name|me> parents, siblings, grandparents, home, cradle
//	/care                every baby in the valley: who has them, how they are, who's practised
//	/childhood           the valley's children by age, cared for, schooled, orphaned; births and deaths

func init() {
	reg("Life", "child", "child <name|me>", "Inspect a newborn or child: stage, abilities and when the rest come, care, words, hidden magic.", false, func(c *sinCtx, a []string) (string, error) {
		x, err := c.findActor(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		return c.w.inspectChild(x), nil
	})
	reg("Life", "household", "household <name|me>", "Inspect someone's household: parents, siblings, grandparents, home and cradle.", false, func(c *sinCtx, a []string) (string, error) {
		x, err := c.findActor(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		return c.w.inspectFamily(x), nil
	})
	reg("Life", "care", "care", "Every baby in the valley: who has them, how they are, who answers and how practised they are.", false, func(c *sinCtx, a []string) (string, error) {
		return c.w.inspectCare(), nil
	})
	reg("Life", "childhood", "childhood", "The valley's children: how many at each age, cared for, at lessons, orphaned; births and infant deaths on record.", false, func(c *sinCtx, a []string) (string, error) {
		return c.w.childhoodStats(), nil
	})
	reg("Life", "world", "world", "The world's people: how many living, by kingdom, in founding camps, children, expecting; how they're housed; births in settlements and in camps (world_folk.go).", false, func(c *sinCtx, a []string) (string, error) {
		return c.w.worldCensus(), nil
	})
	reg("Life", "births", "births", "The world's birth registry: every pregnancy now, by kind of place, kingdom and home; the next due, and where; births on record by where they happened (birthreg.go). Hidden from ordinary play.", false, func(c *sinCtx, a []string) (string, error) {
		return c.w.birthRegistry(), nil
	})
	reg("Life", "live", "live", "Places out in the realm where a life is lived (liveplace.go): their homes, who lives in them, the insides people go into.", false, func(c *sinCtx, a []string) (string, error) {
		return c.w.liveReport(), nil
	})
	reg("Teleport", "realm person", "realm person <name>", "Go to anyone living in the realm by name (their place is made live, with their household, as it is).", true, func(c *sinCtx, a []string) (string, error) {
		who, err := c.w.goToFolk(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		c.g.Cam.init = false
		return "Teleported to " + who + ".", nil
	})
	reg("Life", "missing", "missing", "Everyone missing or taken for dead, what their families know, and the truth (missing.go); children taken in or minded, and by whom.", false, func(c *sinCtx, a []string) (string, error) {
		return c.w.missingDirectory(), nil
	})
}

// missingDirectory (NO PREDETERMINED LIFE §94): the truth, for SIN only.
func (w *World) missingDirectory() string {
	var b strings.Builder
	n := 0
	for _, a := range w.Actors {
		mi := a.NPC
		if mi == nil {
			continue
		}
		if m := mi.Missing; m != nil || mi.Dead && strings.Contains(mi.DeathCause, "where nobody saw") {
			n++
			if m == nil {
				fmt.Fprintf(&b, "%s: taken for dead. Truth: %s.\n", a.Name, mi.DeathCause)
				continue
			}
			known := "missing"
			if m.Believed {
				known = "taken for dead"
			}
			truth := "died out there: " + m.Story
			if m.Alive {
				truth = "alive, " + m.Story
			}
			if m.Back > 0 {
				truth = fmt.Sprintf("alive, %s; home %s", m.Story, dateOfDay(m.Back))
			}
			fmt.Fprintf(&b, "%s: %s since %s (%s). Truth: %s.\n", a.Name, known, dateOfDay(m.Since), m.Where, truth)
		}
	}
	if n == 0 {
		b.WriteString("Nobody is missing.\n")
	}
	for _, a := range w.Actors {
		c := a.NPC
		if c == nil || c.Dead || a.Removed {
			continue
		}
		if g := w.actorByID(c.Guardian); c.Guardian != 0 && g != nil {
			fmt.Fprintf(&b, "%s: raised by %s (guardian); birth parents kept.\n", a.Name, g.Name)
		}
		if m := w.actorByID(c.MindedBy); c.MindedBy != 0 && m != nil {
			fmt.Fprintf(&b, "%s: minded by %s while their parents are away.\n", a.Name, m.Name)
		}
	}
	if p := w.Player; p != nil && p.P != nil && p.P.Guardian != 0 {
		if g := w.actorByID(p.P.Guardian); g != nil {
			fmt.Fprintf(&b, "%s (you): raised by %s (guardian); birth parents kept.\n", p.Name, g.Name)
		}
	}
	return strings.TrimSpace(b.String())
}

// inspectChild: everything about one child.
func (w *World) inspectChild(x *Actor) string {
	var b strings.Builder
	age := w.ageYears(x)
	fmt.Fprintf(&b, "%s, %.2f years (%s)", x.Name, age, lifeStageNames[w.stageOf(x)])
	if x.P != nil && bornInWorld(x) {
		fmt.Fprintf(&b, ", born in the world on %s", dateOfDay(int(x.P.BornAt/1440)))
	}
	b.WriteString("\n")
	var can, cannot []string
	for c := Cap(0); c < NumCaps; c++ {
		if c == CapRead {
			continue
		}
		if w.can(x, c) {
			can = append(can, capNames[c])
		} else {
			cannot = append(cannot, fmt.Sprintf("%s at about %.1f", capNames[c], w.capReadyAge(x, c)))
		}
	}
	fmt.Fprintf(&b, "Can: %s\n", strings.Join(can, ", "))
	if len(cannot) > 0 {
		fmt.Fprintf(&b, "Not yet: %s\n", strings.Join(cannot, ", "))
	}
	fmt.Fprintf(&b, "Developmental pace: %.2f (1 is typical)\n", w.devPace(x))
	if c := w.careOf(x); c != nil {
		fmt.Fprintf(&b, "Care: hunger %.0f, energy %.0f, comfort %.0f, clean %.0f, thriving %.0f; crying %v (%s, %.0f min); feeds %d\n",
			c.Hunger, c.Energy, c.Comfort, c.Clean, c.Thrive, c.Crying, c.CryWhy, c.CryT, c.Feeds)
		for _, k := range []struct {
			label string
			id    int
		}{{"carried by", c.Carrier}, {"minded by", c.Minder}, {"being tended by", c.Tender}} {
			if a := w.actorByID(k.id); a != nil && k.id != 0 {
				fmt.Fprintf(&b, "  %s %s\n", k.label, a.Name)
			}
		}
	}
	if x.P != nil && x.P.Dev != nil {
		d := x.P.Dev
		fmt.Fprintf(&b, "Words understood: %d (%s); said: %d; letters %.0f%%; memories %d\n", len(d.Words), strings.Join(lastN(d.Words, 8), ", "), len(d.Said), d.Letters*100, len(d.Memories))
		if x.P.Langs != nil {
			fmt.Fprintf(&b, "Common tongue: %.0f%%\n", x.P.Langs[common]*100)
			if t := w.homeTongue(x); t != common {
				fmt.Fprintf(&b, "%s (the tongue of home): %.0f%%\n", t, x.P.Langs[t]*100)
			}
		}
	}
	// the hidden part
	switch {
	case x.P != nil:
		known := "not yet found"
		if x.P.MagicKnown {
			known = "found"
		}
		fmt.Fprintf(&b, "[hidden] magic: %s gift of %s, potential %.2f; %s\n", giftNames[min(max(x.P.Gift, 0), 3)], AffNames[x.P.Aff%NumAff], x.P.Potential, known)
	case x.NPC != nil:
		m := x.NPC.Magic
		aff := "none"
		if m.Affinity >= 0 && m.Affinity < int(NumAff) {
			aff = AffNames[m.Affinity]
		}
		fmt.Fprintf(&b, "[hidden] magic: potential %.2f, affinity %s\n", m.Potential, aff)
	}
	return strings.TrimRight(b.String(), "\n")
}

func lastN(s []string, n int) []string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

// inspectFamily: someone's family as it stands.
func (w *World) inspectFamily(x *Actor) string {
	var b strings.Builder
	parents := w.parentIDs(x)
	name := func(id int) string {
		a := w.actorByID(id)
		if a == nil {
			return fmt.Sprintf("#%d (gone)", id)
		}
		s := fmt.Sprintf("%s (%d)", a.Name, int(w.AgeOf(a)))
		if a.NPC != nil && a.NPC.Dead {
			s += " (dead)"
		}
		return s
	}
	fmt.Fprintf(&b, "%s\n", x.Name)
	for _, id := range parents {
		if id == 0 {
			continue
		}
		fmt.Fprintf(&b, "Parent: %s\n", name(id))
		if p := w.actorByID(id); p != nil && p.NPC != nil {
			for _, gid := range p.NPC.Parents {
				if gid != 0 {
					fmt.Fprintf(&b, "  Grandparent: %s\n", name(gid))
				}
			}
			for _, sib := range p.NPC.Children {
				if sib != x.ID {
					fmt.Fprintf(&b, "  Sibling (through them): %s\n", name(sib))
				}
			}
		}
	}
	var home *Building
	if x.NPC != nil {
		home = x.NPC.Home
	} else if x.P != nil {
		home = w.homeOfChild(x)
	}
	if home != nil {
		fmt.Fprintf(&b, "Home: %s", home.Display())
		if w.objIn(home, OCradle) != nil {
			b.WriteString(", with a cradle")
		}
		b.WriteString("\n")
	}
	if x.NPC != nil && len(x.NPC.Children) > 0 {
		for _, id := range x.NPC.Children {
			fmt.Fprintf(&b, "Child: %s\n", name(id))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// parentIDs: a person's parents, living or not (the player's, or a villager's).
func (w *World) parentIDs(x *Actor) []int {
	if x.P != nil && bornInWorld(x) {
		return x.P.Parents[:]
	}
	if x.NPC != nil {
		return x.NPC.Parents[:]
	}
	return nil
}

// inspectCare: every baby and who cares for them.
func (w *World) inspectCare() string {
	var ids []int
	for id := range w.Care {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	var b strings.Builder
	for _, id := range ids {
		c := w.Care[id]
		a := w.actorByID(id)
		if a == nil || a.Removed || a.NPC != nil && a.NPC.Dead {
			continue
		}
		who := "nobody holding them"
		if a.CarriedBy != nil {
			who = "in " + a.CarriedBy.Name + "'s arms"
		} else if c.Cradle {
			who = "in the cradle"
		}
		fmt.Fprintf(&b, "%s (%.1f): %s; hunger %.0f, comfort %.0f, clean %.0f, thriving %.0f", a.Name, w.ageYears(a), who, c.Hunger, c.Comfort, c.Clean, c.Thrive)
		if c.Crying {
			fmt.Fprintf(&b, "; CRYING (%s) %.0f min", c.CryWhy, c.CryT)
		}
		if t := w.actorByID(c.Tender); t != nil && c.Tender != 0 {
			fmt.Fprintf(&b, "; %s coming", t.Name)
		}
		b.WriteString("\n")
		for _, x := range w.carersOf(a) {
			fmt.Fprintf(&b, "  carer %s, practice %.1f\n", x.Name, w.CareXP[x.ID])
		}
	}
	if b.Len() == 0 {
		return "No babies in the valley just now."
	}
	return strings.TrimRight(b.String(), "\n")
}

// childhoodStats: the valley's children in numbers.
func (w *World) childhoodStats() string {
	bands := []struct {
		name   string
		lo, hi float64
	}{{"under 1", 0, 1}, {"1-2", 1, 3}, {"3-5", 3, 6}, {"6-11", 6, 12}, {"12 to grown", 12, 100}}
	counts := make([]int, len(bands))
	cared, orphans, schooled, total := 0, 0, 0, 0
	for _, a := range w.Actors {
		if a.Removed || a.NPC != nil && a.NPC.Dead {
			continue
		}
		if a.NPC == nil && a != w.Player {
			continue
		}
		age := w.AgeOf(a)
		if a.P != nil && bornInWorld(a) {
			age = w.ageYears(a)
		}
		if age >= adultAge(raceOf(a)) {
			continue
		}
		total++
		for i, bd := range bands {
			if age >= bd.lo && age < bd.hi {
				counts[i]++
			}
		}
		if w.careOf(a) != nil {
			cared++
		}
		living := 0
		for _, id := range w.parentIDs(a) {
			if p := w.actorByID(id); p != nil && (p.NPC == nil || !p.NPC.Dead) {
				living++
			}
		}
		if living == 0 {
			orphans++
		}
		if a.NPC != nil && a.NPC.Role == RoleChild && age >= 5 {
			schooled++
		}
	}
	// counted from the people themselves (family_census.go): the chronicle
	// never words a death as an infant's, so counting its wording found none
	fc := w.familyCensus(-1 << 30)
	births, infantDeaths := fc.Births, fc.InfantDeaths
	var b strings.Builder
	fmt.Fprintf(&b, "Children in the valley: %d\n", total)
	for i, bd := range bands {
		fmt.Fprintf(&b, "  %s: %d\n", bd.name, counts[i])
	}
	fmt.Fprintf(&b, "With a care record (babies and toddlers): %d\nOrphaned: %d\nOf school age, in the children's round: %d\nBirths on record: %d; infant deaths: %d", cared, orphans, schooled, births, infantDeaths)
	fmt.Fprintf(&b, "\nSince the world began (seed %d, %d days), %s.", w.Seed, w.dayIndex(), fc)
	return b.String()
}
