package game

import (
	"fmt"
	"math"
)

// Not everyone takes to you, and not by the same road. How someone warms
// to you depends on who they are and what you've shown yourself to be:
// the brave admire a fighter and the timid shy from one; the devout take
// to someone who keeps the services and gives; the curious are drawn to a
// mage; a hard, short-tempered soul tires of a chatterbox. And there's a
// chemistry no one can account for. The same gift or kind word lands
// warmly with one and barely at all with another; talking to someone over
// and over doesn't make them your friend.

// natureOfPlayer: what the village has seen you to be (each 0..1).
func (w *World) natureOfPlayer() (fighter, devout, mage, rogue float64) {
	pd := w.Player.P
	fighter = math.Min(1, float64(pd.Kills)/25)
	devout = math.Min(1, float64(pd.Donated)/120)
	if pd.ServiceDay > 0 && w.Day()+1-pd.ServiceDay < 14 {
		devout = math.Min(1, devout+0.5)
	}
	mage = math.Min(1, pd.Arcana/40)
	rogue = math.Min(1, float64(w.Crime.Offences)/4)
	return
}

// chemistry: how readily someone warms to you (about 0.3 to 1.6).
func (w *World) chemistry(npc *Actor) float64 {
	n := npc.NPC
	t := n.Tr
	fighter, devout, mage, rogue := w.natureOfPlayer()
	k := 1.0
	k += fighter * ((t.Brave - 0.5) * 0.8) // admired, or feared
	k += devout * ((t.Pious - 0.45) * 0.8)
	k += mage * ((t.Curious - 0.5) * 0.6)
	k -= rogue * (0.2 + (1-t.Temper)*0.2)
	k += (hash01(fmt.Sprintf("chem%d.%d", w.Seed, npc.ID)) - 0.5) * 0.5 // just how it is
	if t.Social < 0.3 {
		k *= 0.75 // slow to warm to anyone
	}
	return math.Max(0.3, math.Min(1.6, k))
}

// warmth: an affection gain as this person would feel it.
func (w *World) warmth(npc *Actor, gain float64) float64 {
	if gain <= 0 {
		return gain
	}
	return gain * w.chemistry(npc)
}

// chatter: talking someone's ear off. Past a point in a day, the
// short-tempered and the reserved like you a little less for each more.
// It returns a remark the first time it starts to grate.
func (w *World) chatter(npc *Actor) string {
	n := npc.NPC
	d := w.Day() + 1
	if n.talkDay != d {
		n.talkDay, n.talkN = d, 0
	}
	n.talkN++
	limit := 10 + int(n.Tr.Social*20) + int(math.Max(0, n.R(w.Player.ID).Aff)/5)
	if n.talkN <= limit || n.Tr.Temper < 0.45 && n.Tr.Social > 0.4 {
		return ""
	}
	r := n.R(w.Player.ID)
	r.Aff = math.Max(-100, r.Aff-0.5)
	if n.talkN == limit+1 {
		return pickAmb(w, "You do go on, don't you?", "Have you nothing else to do today?")
	}
	return ""
}

// opinionLine: what someone makes of you, beyond liking or not.
func (w *World) opinionLine(npc *Actor) string {
	n := npc.NPC
	r := n.R(w.Player.ID)
	fighter, devout, _, rogue := w.natureOfPlayer()
	ch := w.chemistry(npc)
	switch {
	case rogue > 0.4 && n.Tr.Temper > 0.4:
		return "But I don't trust you. I know what you've been about."
	case fighter > 0.5 && n.Tr.Brave > 0.65:
		return "I'll say this: you can handle yourself. I admire that."
	case fighter > 0.5 && n.Tr.Brave < 0.35:
		return "You frighten me a little, truth be told. All that fighting."
	case devout > 0.5 && n.Tr.Pious > 0.65:
		return "And it's good to see you at the chapel."
	case ch > 1.3 && r.Aff > 20:
		return "We're cut from the same cloth, you and I."
	case ch < 0.6:
		return "We've not much in common, I think."
	}
	return ""
}
