package game

import (
	"fmt"
	"math"
)

// Brothers and sisters (BIRTH §105, §118). A child with brothers and
// sisters at home has days with them that are theirs: an older one who
// minds a little one (takes their hand, shows them things), games together
// when they're near in age, and squabbles (over a toy, a turn, a place by
// the fire) as brothers and sisters have, the more for a quick temper,
// made up again. Each is felt (how close they are), and kept.

// playerSiblings: your brothers and sisters living as themselves, near.
func (w *World) playerSiblings(p *Actor) []*Actor {
	if p == nil || p.P == nil {
		return nil
	}
	var out []*Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a == p || a.NPC.Dead || a.Removed || a.Map != p.Map {
			continue
		}
		same := false
		for _, id := range p.P.Parents {
			same = same || id != 0 && (a.NPC.Parents[0] == id || a.NPC.Parents[1] == id)
		}
		if same {
			out = append(out, a)
		}
	}
	return out
}

// siblingsDay: a morning's moment with a brother or sister at home.
func (w *World) siblingsDay() {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) || !w.isMinor(p) || p.Sleeping {
		return
	}
	age := w.ageYears(p) / growScale(p)
	if age < 2 {
		return
	}
	sibs := w.playerSiblings(p)
	if len(sibs) == 0 {
		return
	}
	s := sibs[w.dayIndex()%len(sibs)]
	if s.Sleeping || dist(s.X, s.Y, p.X, p.Y) > 12*TS {
		return
	}
	roll := hash01(fmt.Sprintf("sib:%d:%d:%d", p.ID, s.ID, w.dayIndex()))
	if roll > 0.5 {
		return // (not every day)
	}
	sa := w.AgeOf(s)
	gap := sa - age
	r := s.NPC.R(p.ID)
	who := "brother"
	if s.NPC.Pron == "she" {
		who = "sister"
	}
	switch {
	case gap >= 5 && age < 7:
		// an older one minds the little one
		s.Say(pickAmb(w, "Come here, you. Hold my hand.", "Look, I'll show you. Like this.", "Don't eat that! Here, have this instead."), 3)
		w.hearLine(p, s, s.Bubble, 2)
		r.Aff = math.Min(100, r.Aff+2)
		w.grewFamiliar(p, s, 0.05)
		w.rememberChildhood(p, s.ID, "was minded by my big "+who+",")
	case roll < 0.15+0.2*s.NPC.Tr.Temper:
		// a squabble, made up again
		over := pickAmb(w, "a toy", "whose turn it was", "the best place by the fire", "the last of the bread")
		s.Say(pickAmb(w, "Mine! Give it back!", "It's my turn!", "I'm telling!"), 3)
		w.hearLine(p, s, s.Bubble, 2)
		r.Aff = math.Max(-100, r.Aff-2)
		w.rememberChildhood(p, s.ID, "squabbled over "+over+" with my "+who+",")
		w.grewFamiliar(p, s, 0.01)
	default:
		// a game together
		game := pickAmb(w, "tag round the house", "hide-and-seek", "knucklebones", "making a den")
		s.Say(pickAmb(w, "Come and play!", "Bet you can't catch me!", "You can be the dragon."), 3)
		w.hearLine(p, s, s.Bubble, 2)
		r.Aff = math.Min(100, r.Aff+3)
		w.grewFamiliar(p, s, 0.04)
		w.hobby("play", 0.5)
		w.rememberChildhood(p, s.ID, "played "+game+" with my "+who+",")
	}
}
