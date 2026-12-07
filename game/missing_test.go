package game

import (
	"strings"
	"testing"
)

// Missing people (NO PREDETERMINED LIFE §9, §20, §56): lost on an
// expedition, unseen, they're missing, not dead: the spouse still married,
// the children's parent still living. Seven years on, the family takes them
// for dead; one who truly died is counted dead then. One who lived walks
// home years later with their story, to find their spouse married again.
// Dying far from home, witnessed, widows the spouse at once.
func TestMissingPeople(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var couples [][2]*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Spouse != 0 && a.ID < a.NPC.Spouse && !a.NPC.Dead {
			if b := w.actorByID(a.NPC.Spouse); b != nil && b.NPC != nil && !b.NPC.Dead {
				couples = append(couples, [2]*Actor{a, b})
			}
		}
	}
	for len(couples) < 2 {
		// marry two single grown villagers for the second
		var single []*Actor
		for _, o := range w.Actors {
			if w.unmarriedAdult(o) && !o.Removed && len(single) < 2 && !related2(single, o) {
				single = append(single, o)
			}
		}
		if len(single) < 2 {
			t.Fatal("not two single people to marry")
		}
		w.Marry(single[0], single[1])
		couples = append(couples, [2]*Actor{single[0], single[1]})
	}
	x := &Expedition{ID: 7, Name: "the Grey Fells company"}
	lose := func(a *Actor, back int) {
		m := &ExpMember{ID: a.ID, Name: a.Name, Role: "guide", Dead: true, Lost: true, Fate: "lost in a river crossing"}
		x.Members = append(x.Members, m)
		w.goneMissing(a, x, m)
		a.NPC.Missing.Back = back
		if back == 0 {
			a.NPC.Missing.Story = "drowned in the crossing"
		}
	}
	// the one who never comes home
	a, b := couples[0][0], couples[0][1]
	lose(a, 0)
	if a.NPC.Dead || !a.Removed || a.NPC.Away != "missing" || b.NPC.Spouse != a.ID {
		t.Fatal("lost but treated as dead, or not gone")
	}
	// the one who comes home after ten years
	c, d := couples[1][0], couples[1][1]
	lose(c, w.dayIndex()+10*DaysPerYear)
	found := false
	for _, h := range w.History {
		if strings.Contains(h.Text, c.Name+" did not come home") {
			found = true
		}
	}
	if !found {
		t.Fatal("no word in the chronicle")
	}
	// six years: still hoping
	w.DayOffset += 6 * DaysPerYear
	w.missingDay()
	if a.NPC.Dead || b.NPC.Spouse != a.ID {
		t.Fatal("given up before seven years")
	}
	// seven: taken for dead
	w.DayOffset += DaysPerYear
	w.missingDay()
	if !a.NPC.Dead || b.NPC.Spouse != 0 {
		t.Fatal("the drowned man not counted dead after seven years, or his wife not freed")
	}
	if c.NPC.Dead || d.NPC.Spouse != 0 || !c.NPC.Missing.Believed {
		t.Fatal("the one who lived: wrongly dead, or the spouse still bound")
	}
	// SIN sees the truth the family doesn't
	dir := w.missingDirectory()
	if !strings.Contains(dir, c.Name+": taken for dead") || !strings.Contains(dir, "alive,") || !strings.Contains(dir, "drowned in the crossing") {
		t.Fatalf("the missing directory: %q", dir)
	}
	// the spouse marries again; ten years on, the lost one walks home
	var other *Actor
	for _, o := range w.Actors {
		if o.NPC != nil && !o.NPC.Dead && !o.Removed && o.NPC.Spouse == 0 && o != d && o != b && !isChild(o) {
			other = o
			break
		}
	}
	d.NPC.Spouse, other.NPC.Spouse = other.ID, d.ID
	w.DayOffset += 3 * DaysPerYear
	w.missingDay()
	if c.Removed || c.NPC.Away != "" || c.NPC.Missing != nil {
		t.Fatal("never came home")
	}
	if c.NPC.Spouse != 0 || d.NPC.Spouse != other.ID {
		t.Fatal("came home still married to a spouse who'd married again")
	}
	back := false
	for _, h := range w.History {
		if strings.Contains(h.Text, c.Name+" came home after 10 years") {
			back = true
		}
	}
	if !back {
		t.Fatal("the homecoming isn't in the chronicle")
	}
	// dying far from home, seen to: the spouse is widowed at once
	e := other
	w.diedAway(e, "of a fever on the road")
	if d.NPC.Spouse != 0 {
		t.Fatal("a widow still married to the dead")
	}
}

func related2(l []*Actor, o *Actor) bool {
	for _, a := range l {
		if related(a, o) {
			return true
		}
	}
	return false
}
