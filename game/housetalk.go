package game

import (
	"fmt"
	"strings"
)

// Household talk (BIRTH §113). Of an evening, when two of a household are
// at home together, they talk, about real things: the day's work, a
// brother or a mother of theirs, the animals, the news going round, the
// road ahead for a family that travels, something they remember. A child
// there hears it as they can (a little one as sounds and the words they
// know, an older child all of it) and learns from it: names, places, the
// world beyond the door.

// householdTalk: once in a while of an evening, a turn of talk at home.
func (w *World) householdTalk() {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) || p.Sleeping {
		return
	}
	h := w.Hour()
	if h < 18 || h >= 21.5 {
		return
	}
	home := w.homeOfParents(p)
	if home == nil || w.BuildingAt(p.Map, p.X, p.Y) != home {
		return
	}
	var them []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Sleeping && a.Map == p.Map && w.BuildingAt(a.Map, a.X, a.Y) == home && !w.isChildNPC(a) && a.BubbleT <= 0 {
			them = append(them, a)
		}
	}
	if len(them) < 2 || hash01(fmt.Sprintf("housetalk:%d:%d", p.ID, int(w.absMinute()))) > 1.0/40 {
		return
	}
	k := int(hash01(fmt.Sprintf("housetalkwho:%d", int(w.absMinute()))) * float64(len(them)))
	a, b := them[k%len(them)], them[(k+1)%len(them)]
	say, reply := w.talkTopic(a, b)
	if say == "" {
		return
	}
	a.Say(say, 5)
	w.hearLine(p, a, say, 1.5)
	b.Say(reply, 5)
	w.hearLine(p, b, reply, 1.5)
}

// talkTopic: what two of a household talk about, from what's true.
func (w *World) talkTopic(a, b *Actor) (string, string) {
	n := a.NPC
	topics := []func() (string, string){
		func() (string, string) { // the day's work
			if n.Act == nil && n.Occupation == "" {
				return "", ""
			}
			what := strings.ToLower(n.Title)
			if n.Occupation != "" {
				what = n.Occupation
			}
			return fmt.Sprintf("Long day. The %s's work doesn't do itself.", what), pickAmb(w, "Sit down. Eat something.", "You'll feel better for a sleep.", "Same as ever, then.")
		},
		func() (string, string) { // a relative
			for _, id := range n.Parents {
				if r := w.actorByID(id); id != 0 && r != nil && r.NPC != nil {
					who := "my mother"
					if r.NPC.Pron != "she" {
						who = "my father"
					}
					if r.NPC.Dead {
						return "I was thinking about " + who + " today. " + firstName(r.Name) + " would have liked to see the little one.", "They would. They'd have spoiled them rotten."
					}
					return "We should go and see " + who + ". " + firstName(r.Name) + " keeps asking after the little one.", "When the work's done. Soon."
				}
			}
			return "", ""
		},
		func() (string, string) { // the animals
			for _, x := range w.Actors {
				if x.Pet != nil && x.Pet.Owner != 0 && (x.Pet.Owner == a.ID || x.Pet.Owner == b.ID) && x.Pet.PetName != "" {
					return "Did " + x.Pet.PetName + " get fed?", pickAmb(w, "Fed and fussed over.", "I thought you'd done it!", "Twice, by the look of it.")
				}
			}
			return "", ""
		},
		func() (string, string) { // the news going round
			if w.Realm == nil {
				return "", ""
			}
			for i := len(w.Realm.News) - 1; i >= 0 && i >= len(w.Realm.News)-30; i-- {
				nw := w.Realm.News[i]
				if nw.Day <= w.dayIndex() && w.dayIndex()-nw.Day < DaysPerYear/2 && nw.Text != "" && (nw.Where == regionOf(a) || a.NPC.Region == "") {
					return "Did you hear? " + nw.Text, pickAmb(w, "There's always something.", "I'd heard. Strange times.", "Let's hope it doesn't come here.")
				}
			}
			return "", ""
		},
		func() (string, string) { // the road ahead
			if f := w.folkIdx().byID[a.ID]; f != nil && tradesTravelling(f.Work) {
				if next := w.nextMarket(f.At, f.House, w.dayIndex()); next != "" {
					return "We'll be on the road to " + next + " soon.", "Then we'd better see to the cart."
				}
			}
			return "", ""
		},
		func() (string, string) { // something remembered
			for i := len(n.Mem) - 1; i >= 0; i-- {
				if m := n.Mem[i]; m.Note != "" && m.Sev >= 0.4 {
					return "I keep thinking: " + m.Note + ".", "I remember. Who could forget?"
				}
			}
			return "", ""
		},
	}
	start := int(hash01(fmt.Sprintf("topic:%d:%d", a.ID, int(w.absMinute()))) * float64(len(topics)))
	for i := range topics {
		if s, r := topics[(start+i)%len(topics)](); s != "" {
			return s, r
		}
	}
	return "", ""
}

// tellYourDay: a child old enough joins the household's talk, telling a
// parent about their day: what they've done that's kept, and the parent
// answers it, and knows them a little better for it.
func (w *World) tellYourDay(par *Actor) string {
	p := w.Player
	d := w.devOf(p)
	var told string
	for i := len(d.Memories) - 1; i >= 0; i-- {
		if m := d.Memories[i]; m.Day >= w.dayIndex()-1 && m.Text != "" {
			told = m.Text
			break
		}
	}
	r := par.NPC.R(p.ID)
	r.Aff = min(100, r.Aff+1)
	r.Fam = min(100, r.Fam+1)
	if told == "" {
		return pickStr(w, "\"Nothing happened? Nothing at all? Then tomorrow something will.\"", "\"A quiet one, then. Those are good too.\"")
	}
	par.NPC.Remember(w, MemChild, p.ID, 0.3, "heard all about "+firstName(p.Name)+"'s day")
	return fmt.Sprintf("You tell them: you %s. \"%s\"", strings.TrimSuffix(strings.TrimSuffix(told, ","), " with"), pickStr(w, "Did you now! Tell me more.", "That's my clever one.", "And what did you think of that?", "Well! What a day you've had."))
}
