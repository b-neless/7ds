package game

import (
	"fmt"
	"math"
)

// Songs and ballads. The village bard sings as they play: old songs of the
// valley, and, once you've made a name for yourself, a ballad about you,
// verse by verse from what you've actually done. The first time each day
// you're there to hear your own ballad, you'll notice; so do the listeners.

// valleySongs: the bard's own songs (all original to this valley).
var valleySongs = []string{
	"The Wend runs cold, the Wend runs deep, and carries all my sorrows down...",
	"Bring me a mug and a merry tune, for the frost is on the thatch...",
	"Oh, the miller's daughter had a thistle in her hair...",
	"Seven threads the Weaver spun, and seven threads were lost...",
	"Come home, come home by the lantern road, before the wolves are out...",
	"Blossom on the Kingsbridge road, and a fair wind at your back...",
	"The Hollowing came in the violet dark, and the Wardens stood their ground...",
}

// balladFacts: verses you've earned.
func (w *World) balladFacts() []string {
	p := w.Player
	pd := p.P
	name := firstName(p.Name)
	var v []string
	if pd.Kills >= 5 {
		v = append(v, fmt.Sprintf("Sing of %s, whose blade has laid %d beasts low in the dark of the wood...", name, pd.Kills))
	}
	if pd.Rank >= 1 {
		v = append(v, fmt.Sprintf("%s took the Wardens' oath, and keeps the valley road...", name))
	}
	if n := w.relicsFound(); n > 0 {
		v = append(v, fmt.Sprintf("%s found a thread the Weaver lost, %s...", name, map[bool]string{true: "and holds it still", false: fmt.Sprintf("and %d more besides", n-1)}[n == 1]))
	}
	if sp := w.actorByID(pd.Spouse); sp != nil && pd.Spouse != 0 {
		v = append(v, fmt.Sprintf("And %s wed %s at the Chapel of the Dawn, and all the village cheered...", name, firstName(sp.Name)))
	}
	if pd.FestWins > 0 {
		v = append(v, fmt.Sprintf("Who won the day at the festival? Why, %s, of course...", name))
	}
	if w.taxHouse() != nil {
		v = append(v, fmt.Sprintf("%s keeps a house in Thistledown, with a light in the window...", name))
	}
	for _, wk := range w.Works {
		if wk.Done && wk.Mine > 0 {
			v = append(v, fmt.Sprintf("Who built %s? %s gave more than most...", workDefFor(wk.Key).Short, name))
			break
		}
	}
	if len(v) == 0 && w.fameTotal() >= 10 {
		v = append(v, fmt.Sprintf("There's a stranger come to Thistledown, and %s is their name...", name))
	}
	return v
}

// bardSings: a line between tunes. Returns true if it was your ballad.
func (w *World) bardSings(a *Actor) bool {
	p := w.Player
	if a.BubbleT > 0 {
		return false
	}
	facts := w.balladFacts()
	hearing := p != nil && p.Map == a.Map && dist(a.X, a.Y, p.X, p.Y) < 8*TS
	if len(facts) > 0 && w.fameTotal() >= 10 && w.amb().Chance(0.4) {
		a.Say("♪ "+facts[w.amb().Intn(len(facts))]+" ♪", 5)
		if hearing && p.P.BalladDay != w.today1() {
			p.P.BalladDay = w.today1()
			w.Toast(firstName(a.Name)+" is singing a ballad about you!", 0xffe0a0)
			for _, b := range w.Actors {
				if b.NPC != nil && b != a && b.Map == a.Map && dist(a.X, a.Y, b.X, b.Y) < 6*TS {
					r := b.NPC.R(p.ID)
					r.Fam = math.Min(100, r.Fam+2)
					r.Respect = math.Min(100, r.Respect+1)
				}
			}
		}
		return true
	}
	if v := w.songFor(a); v != nil {
		// a song of someone's own, if the bard knows one
		ensureSongSound(v)
		w.Sound(songSound(v), a)
		a.Say("♪ "+v.Name+" ♪", 4.5)
		for _, b := range w.Actors {
			if b.NPC != nil && b != a && b.Map == a.Map && dist(a.X, a.Y, b.X, b.Y) < 6*TS && !hasIt(v, b) && v.canLearn(w, b) && w.amb().Chance(0.15) {
				w.learnt(&v.Authorship, b, "hearing "+a.Name+" play it")
			}
		}
		if hearing && !hasIt(v, p) && w.amb().Chance(0.3) {
			w.learnt(&v.Authorship, p, "hearing "+a.Name+" play it")
			w.Toast(fmt.Sprintf("You've heard %s enough times to have it: %s's %s.", v.Name, v.ByName, "song"), 0xffe0a0)
		}
		return false
	}
	a.Say("♪ "+valleySongs[w.amb().Intn(len(valleySongs))]+" ♪", 4.5)
	return false
}
