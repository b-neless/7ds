package game

import (
	"fmt"
	"strings"
	"testing"
)

// The family at a birth (BIRTH §22): brothers and sisters there meet the
// baby their own way, by their age, and remember it; a grandparent there
// is moved, and one who isn't hears the news; all of them family to the
// child from the first.
func TestTheFamilyMeetsTheBaby(t *testing.T) {
	w := GenerateWorld(777)
	w.SpawnRoster()
	w.Clock = 6.5 * 60
	w.unbornPlayer()
	var mother, sib, gran *Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || w.isChildNPC(a) || n.Home == nil || !w.canBear(a) {
			continue
		}
		for _, c := range w.Actors {
			if c.NPC != nil && !c.NPC.Dead && (c.NPC.Parents[0] == a.ID || c.NPC.Parents[1] == a.ID) && w.AgeOf(c)/(adultAge(raceOf(c))/16) >= 5 {
				mother, sib = a, c
			}
		}
		if mother != nil {
			break
		}
	}
	if mother == nil {
		t.Skip("no mother with a child old enough in the valley")
	}
	for _, id := range mother.NPC.Parents {
		if g := w.actorByID(id); g != nil && g.NPC != nil && !g.NPC.Dead {
			gran = g
		}
	}
	mother.NPC.Expecting = 1
	p := w.deliverPlayer(mother)
	if p == nil {
		t.Fatal("no birth")
	}
	w.Teleport(sib, mother.Map, mother.X+TS, mother.Y)
	w.birthMoment()
	remembers := func(a *Actor, what string) bool {
		for _, m := range a.NPC.Mem {
			if m.Who == p.ID && strings.Contains(m.Note, what) {
				return true
			}
		}
		return false
	}
	if !remembers(sib, "brother or sister") || sib.NPC.R(p.ID).Kin != "sibling" || sib.BubbleT <= 0 {
		t.Fatal("the brother or sister there didn't meet the baby")
	}
	if gran != nil && !remembers(gran, "grandchild") {
		t.Fatal("the grandparent never heard")
	}
}

// Parents talk about their child to others (BIRTH §69): a milestone a parent
// sees is news they tell whoever they talk to, and it goes round as news
// does, told in their own proud words and passed on in others'.
func TestParentsTellOthers(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	mo := w.actorByID(p.P.Parents[0])
	w.Teleport(mo, p.Map, p.X, p.Y)
	mo.Sleeping = false
	w.milestoneWitnessed(p, CapWalk)
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a != mo && !a.NPC.Dead && !w.isParentOf(a, p) && !w.isChildNPC(a) {
			friend = a
			break
		}
	}
	// (whatever else she knows that's bigger news, the friend's heard)
	for _, e := range w.Events {
		if mo.NPC.Knows[e.ID] && e.Kind != EvChild {
			friend.NPC.Knows[e.ID] = true
		}
	}
	ev := w.gossipFor(mo, friend)
	if ev == nil || ev.Kind != EvChild || ev.Who != p.ID {
		t.Fatal("the parent has no news of the child to tell")
	}
	if s := w.plainEventText(ev, mo); !strings.Contains(s, firstName(p.Name)) || !strings.Contains(s, "first steps") {
		t.Fatalf("not in a proud parent's words: %q", s)
	}
	w.shareEvent(mo, friend, ev)
	if !friend.NPC.Knows[ev.ID] {
		t.Fatal("the news didn't go round")
	}
	if s := w.plainEventText(ev, friend); !strings.Contains(s, firstName(mo.Name)) {
		t.Fatalf("passed on without who's proud of it: %q", s)
	}
}

// Meeting people is marked (BIRTH §98): the first time a little one comes
// to know a face (not their parents', known from the first), it's kept
// with the day, as first sights are, and remembered.
func TestMeetingPeopleIsMarked(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	var x *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !w.isParentOf(a, p) {
			x = a
			break
		}
	}
	w.grewFamiliar(p, x, 0.1)
	if _, ok := w.devOf(p).Seen[fmt.Sprintf("met:%d", x.ID)]; ok {
		t.Fatal("marked as known on a first glimpse")
	}
	w.grewFamiliar(p, x, 0.2)
	if _, ok := w.devOf(p).Seen[fmt.Sprintf("met:%d", x.ID)]; !ok {
		t.Fatal("coming to know someone isn't marked")
	}
	found := false
	for _, m := range w.devOf(p).Memories {
		found = found || m.Who == x.ID && m.Text == "came to know"
	}
	if !found {
		t.Fatal("not remembered")
	}
	n := len(w.devOf(p).Memories)
	w.grewFamiliar(p, x, 0.3)
	if len(w.devOf(p).Memories) != n {
		t.Fatal("marked twice")
	}
}

// Aunts, uncles and cousins (BIRTH §22): a brother or sister of the
// mother is moved if there and told if not, and a cousin big enough who's
// there meets the baby; family from the first. Controlled: the mother's
// brother or sister, and their child, made so in the valley.
func TestAuntsUnclesAndCousins(t *testing.T) {
	w := GenerateWorld(777)
	w.SpawnRoster()
	w.Clock = 6.5 * 60
	w.unbornPlayer()
	var mother, aunt, cousin *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !w.isChildNPC(a) && a.NPC.Home != nil && w.canBear(a) {
			mother = a
			break
		}
	}
	if mother == nil {
		t.Skip("no mother")
	}
	if mother.NPC.Parents[0] == 0 {
		mother.NPC.Parents[0] = 9999901 // (a grandmother of the records)
	}
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || a == mother || w.isParentOf(a, mother) || hasInt(mother.NPC.Children, a.ID) {
			continue
		}
		if aunt == nil && !w.isChildNPC(a) {
			aunt = a
			aunt.NPC.Parents = [2]int{mother.NPC.Parents[0], 0}
			continue
		}
		if aunt != nil && cousin == nil && w.isChildNPC(a) && w.AgeOf(a)/(adultAge(raceOf(a))/16) >= 5 {
			cousin = a
			cousin.NPC.Parents = [2]int{aunt.ID, 0}
			break
		}
	}
	if aunt == nil || cousin == nil {
		t.Skip("nobody to be an aunt or a cousin")
	}
	mother.NPC.Expecting = 1
	p := w.deliverPlayer(mother)
	if p == nil {
		t.Fatal("no birth")
	}
	w.Teleport(cousin, mother.Map, mother.X+TS, mother.Y)
	w.Teleport(aunt, w.Over, 3*TS, 3*TS) // (away: told, not there)
	w.birthMoment()
	remembers := func(a *Actor, what string) bool {
		for _, m := range a.NPC.Mem {
			if m.Who == p.ID && strings.Contains(m.Note, what) {
				return true
			}
		}
		return false
	}
	if !remembers(aunt, "heard their brother's or sister's child") || aunt.NPC.R(p.ID).Kin != "nephew or niece" {
		t.Fatal("the aunt or uncle wasn't told")
	}
	if !remembers(cousin, "new cousin") || cousin.NPC.R(p.ID).Kin != "cousin" || cousin.BubbleT <= 0 {
		t.Fatal("the cousin there didn't meet the baby")
	}
}
