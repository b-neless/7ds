package game

import (
	"math"
	"strings"
)

// Hearsay: what someone knows comes from somewhere. They saw it, someone
// told them, or it was posted by herald. Every retelling can change a story:
// cheerful talkers make it bigger, careless ones get the culprit wrong, and
// people who dislike someone find it easy to believe the worst of them.
// Culprits never confess in gossip; asked, they lie. The wrong person can
// end up blamed, and the village treats them accordingly.

type Hearsay struct {
	From  int `json:",omitempty"` // who told them (0: they saw it, or it was public)
	How   int `json:",omitempty"` // 0 saw or knew, 1 told, 2 herald or caravan
	Blame int `json:",omitempty"` // who they believe did it, if not the truth; -1 a stranger
	Big   int `json:",omitempty"` // how much it has grown in the telling (0..3)
}

func (n *NPC) hearsay(id int) *Hearsay {
	if n.Src == nil {
		return nil
	}
	return n.Src[id]
}

// believedCulprit: who this person thinks did it.
func (w *World) believedCulprit(n *NPC, ev *Event) int {
	if h := n.hearsay(ev.ID); h != nil && h.Blame != 0 {
		return h.Blame
	}
	return ev.Who
}

// retell: the hearer's version of the teller's story.
func (w *World) retell(from, to *Actor, ev *Event) *Hearsay {
	fn := from.NPC
	h := &Hearsay{From: from.ID, How: 1}
	if src := fn.hearsay(ev.ID); src != nil {
		h.Blame, h.Big = src.Blame, src.Big
	}
	// it grows in the telling
	if w.Rng.Chance((fn.Tr.Social+fn.Tr.Cheer)/2*0.3) && h.Big < 3 {
		h.Big++
	}
	if ev.Who == 0 || ev.Kind == EvGift || ev.Kind == EvMarriage || ev.Kind == EvBirth || ev.Kind == EvRealm || ev.Kind == EvLegend {
		return h
	}
	// the culprit always points elsewhere
	if ev.Crime && ev.Who == from.ID {
		h.Blame = w.scapegoat(from, ev)
		return h
	}
	// careless memory, or a convenient villain
	if ev.Crime && h.Blame == 0 && w.Rng.Chance(0.1*(1.2-fn.Tr.Diligent)) {
		h.Blame = w.scapegoat(from, ev)
	}
	return h
}

// scapegoat: someone the teller dislikes, or a stranger.
func (w *World) scapegoat(teller *Actor, ev *Event) int {
	var pick int
	worst := -15.0
	for id, r := range teller.NPC.Rel {
		if id == ev.Who || id == ev.Victim || id == teller.ID {
			continue
		}
		if a := w.actorByID(id); a == nil || a.NPC == nil || a.NPC.Dead || a.NPC.Role == RoleChild {
			continue
		}
		if r.Aff < worst || r.Aff == worst && pick != 0 && id < pick {
			worst, pick = r.Aff, id // ties go to the lower id, so it's the same every time
		}
	}
	if pick == 0 {
		return -1
	}
	return pick
}

// distort renders an event as this teller believes it.
func (w *World) distort(ev *Event, teller *Actor, text string) string {
	if teller == nil || teller.NPC == nil {
		return text
	}
	n := teller.NPC
	h := n.hearsay(ev.ID)
	// a culprit asked about their own crime
	if ev.Crime && ev.Who == teller.ID {
		if h == nil || h.Blame == 0 {
			h = &Hearsay{Blame: w.scapegoat(teller, ev)}
		}
	}
	if h == nil {
		return text
	}
	if h.Blame != 0 && ev.Who != 0 {
		real := w.nameOf(ev.Who)
		fake := "some stranger"
		if h.Blame > 0 {
			fake = w.nameOf(h.Blame)
		}
		if real != "" {
			text = strings.Replace(text, real, fake, 1)
		}
	}
	if h.Big > 0 {
		text = exaggerate(ev, text, h.Big)
	}
	return text
}

func exaggerate(ev *Event, text string, big int) string {
	switch ev.Kind {
	case EvWolves:
		return []string{text, "A whole pack of wolves came right into the village!", "Wolves the size of ponies were in the square, they say!", "A hundred wolves, I heard, with eyes like lamps!"}[min(big, 3)]
	case EvFire:
		return []string{text, "There was a terrible fire! Half the " + ev.Place + " went up!", "The whole village nearly burned, they say!", "Fire from the sky, they're saying, and the " + ev.Place + " in ashes!"}[min(big, 3)]
	case EvTheft:
		return strings.Replace(text, " stole from ", []string{" stole from ", " robbed ", " cleaned out ", " stripped bare "}[min(big, 3)], 1)
	case EvAssault:
		return strings.Replace(text, " attacked ", []string{" attacked ", " beat ", " nearly killed ", " half murdered "}[min(big, 3)], 1)
	case EvHeroic:
		return strings.Replace(text, "fought off the wolves", []string{"fought off the wolves", "fought off a whole pack", "killed a dozen wolves single-handed", "killed a hundred wolves with their bare hands"}[min(big, 3)], 1)
	}
	if big >= 2 {
		return text + " Or so they say."
	}
	return text
}

// sourceTalk answers "how do you know?" about the last thing they told you.
func (w *World) sourceTalk(npc *Actor) string {
	n := npc.NPC
	if n.lastTold == 0 {
		return "Know what?"
	}
	var ev *Event
	for _, e := range w.Events {
		if e.ID == n.lastTold {
			ev = e
		}
	}
	if ev == nil {
		return "I forget where I heard it, to be honest."
	}
	if ev.Kind == EvLegend {
		return "Everyone knows that story. My grandmother told it to me."
	}
	if ev.Crime && ev.Who == npc.ID {
		return pickStr(w, "Why are you looking at me like that? Everyone's saying it.", "I... heard it about. Does it matter?")
	}
	h := n.hearsay(ev.ID)
	switch {
	case h == nil || h.How == 0:
		if ev.Kind == EvRealm {
			return "Corin brought word with the caravan. Or was it a herald? It's all over the village."
		}
		return pickStr(w, "I saw it with my own eyes.", "I was there.", "Saw it myself.")
	case h.How == 2:
		return "It was posted on the notice board by royal herald."
	default:
		t := w.actorByID(h.From)
		if t == nil {
			return "Someone told me. I don't remember who."
		}
		s := firstName(t.Name) + " told me."
		if t.NPC != nil && t.NPC.Tr.Cheer > 0.7 && h.Big > 0 {
			s += " Though " + firstName(t.Name) + " does like a good story."
		} else if r := n.R(t.ID); r.Trust > 40 {
			s += " I'd trust " + firstName(t.Name) + " with my life."
		}
		return s
	}
}

// shareOpinion: the hearer changes their view of whoever they now believe did it.
func (w *World) shareOpinion(to *Actor, ev *Event, culprit int) {
	if culprit <= 0 {
		return
	}
	n := to.NPC
	r := n.R(culprit)
	switch {
	case ev.Crime:
		r.Aff = math.Max(-100, r.Aff-ev.Sal*12)
		r.Trust = math.Max(0, r.Trust-ev.Sal*10)
	case ev.Kind == EvHeroic || ev.Kind == EvGift || ev.Kind == EvQuest:
		r.Aff = math.Min(100, r.Aff+ev.Sal*8)
		r.Respect = math.Min(100, r.Respect+ev.Sal*8)
	}
	r.Fam = math.Min(100, r.Fam+2)
}
