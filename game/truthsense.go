package game

import (
	"fmt"
	"math"
)

// Truth and Truthsense. What people tell you is what they believe, and
// nearly always that's all it is: an honest answer can still be wrong
// (asked where someone is, a villager who hasn't seen them says where
// they ought to be at that hour). Some answers are lies, and only for a
// reason: a thief asked about the theft, or where they were last night;
// someone who dislikes you but fears you, or is too polite to say so,
// asked what they think of you. Some are unsure, some hold back, some
// didn't follow what you said.
//
// Truthsense is a rare gift: the feel of a deliberate falsehood as it's
// spoken. It tells you a lie is a lie, never what the truth is; with more
// mastery it also tells a sincere mistake, uncertainty and holding back
// from honesty; it costs a little mana each time and fails when you've
// none. Very few have it. In some valleys one villager does and keeps it
// quiet; become close enough and they may own to it, and teach you, over
// several days. A rare few are born with it.

type Veracity int

const (
	VHonest   Veracity = iota
	VLie               // knowingly false
	VMistaken          // sincerely believed, and wrong
	VUnsure            // a guess, said as one
	VHolding           // true, but not all of it
	VRefusal           // won't say
	VMisheard          // didn't follow you
)

// claim notes how someone's last statement stands.
func (w *World) claim(a *Actor, v Veracity) {
	if w.said == nil {
		w.said = map[int]Veracity{}
	}
	w.said[a.ID] = v
	if v == VLie {
		w.lawEvent("lie", a, nil) // the Law of Truth watches for a deliberate lie (threads_laws.go)
	}
}

func (w *World) lastClaim(a *Actor) Veracity {
	return w.said[a.ID]
}

// truthsenser: the village's hidden practitioner, if this valley has one
// (chosen from the world's seed among settled adults).
func (w *World) truthsenser() *Actor {
	if w.Seed%5 >= 2 {
		return nil // most valleys have none
	}
	var cands []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n != nil && a.Kind == KNPC && !n.Dead && n.Role != RoleChild && n.Role != RoleTraveller && n.Age >= 30 && n.Home != nil {
			cands = append(cands, a)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	best := cands[0]
	bv := -1.0
	for _, a := range cands {
		if v := hash01(fmt.Sprint(w.Seed, "truthsense", a.ID)); v > bv {
			best, bv = a, v
		}
	}
	return best
}

// truthsenseInnate: the rare player born with it (one in fifty).
func truthsenseInnate(seed uint64, name string) bool {
	return hash01(fmt.Sprint(seed, "born-truthsense", name)) < 0.02
}

// senseClaim: what your Truthsense makes of someone's last statement, as
// a note for the talk log ("" if nothing). It costs mana.
func (w *World) senseClaim(a *Actor) string {
	p := w.Player
	if p == nil || p.P == nil || a == nil || a.NPC == nil {
		return ""
	}
	// Lie Sense and Clear Discernment (the Seven Threads) feel what the
	// gift feels while they last, already paid for
	m, byPower := p.P.Truthsense, false
	if p.hasFx("truth2") {
		m, byPower = 1, true
	} else if p.hasFx("truth") && m < 0.5 {
		m, byPower = 0.5, true
	}
	if m <= 0 {
		return ""
	}
	v := w.lastClaim(a)
	if v == VHonest && m < 0.8 {
		return ""
	}
	if !byPower {
		if p.MP < 2 {
			return " [Truthsense: too drained to feel anything]"
		}
		p.MP -= 2
	}
	note := ""
	switch v {
	case VLie:
		if hash01(fmt.Sprint(w.Clock, a.ID)) < 0.55+0.45*m {
			note = " [Truthsense: that rang false]"
			w.Emit(a.Map, PStar, a.X, a.Y-30, 10, 6, 0xb890f0)
			w.Sound("chime", p)
		}
	case VMistaken:
		if m >= 0.4 {
			note = " [Truthsense: they believe it]"
		}
	case VUnsure:
		if m >= 0.25 {
			note = " [Truthsense: they aren't sure]"
		}
	case VHolding, VRefusal:
		if m >= 0.6 {
			note = " [Truthsense: holding something back]"
		}
	case VMisheard:
		note = " [Truthsense: they didn't follow you]"
	case VHonest:
		note = " [Truthsense: sincere]"
	}
	if note != "" && !byPower {
		p.P.Truthsense = math.Min(1, p.P.Truthsense+0.004) // practice
	}
	return note
}

// truthsenseTalk: asked about the gift.
func (w *World) truthsenseTalk(npc *Actor, u *utter) string {
	p := w.Player
	ts := w.truthsenser()
	r := npc.NPC.R(p.ID)
	if npc != ts {
		w.claim(npc, VHonest)
		return pickStr(w, "Hearing lies? That's a tale for children. Nobody can.", "If anyone could, I'd want them on the Wardens.", "There are stories. I've never met anyone who could.")
	}
	if r.Aff < 60 {
		w.claim(npc, VLie) // they keep it to themselves
		return pickStr(w, "Hear lies? Me? What an idea.", "No. Nobody can do that.")
	}
	if !u.any("teach", "learn", "show me") {
		w.claim(npc, VHonest)
		p.P.TSKnown = true
		return "...You've guessed. Yes. I can feel when a lie's told. I don't speak of it: people would stop talking to me. Keep it to yourself."
	}
	if r.Aff < 75 {
		w.claim(npc, VHonest)
		return "Teach it? I don't know that it can be taught. Ask me again when we know each other better."
	}
	if p.P.Truthsense > 0 {
		w.claim(npc, VHonest)
		return "You have it already. Use it: it comes with use."
	}
	if p.P.TSLessonDay == w.today1() {
		return "One sitting a day. It tires you."
	}
	p.P.TSLessonDay = w.today1()
	p.P.TSLessons++
	p.P.TSKnown = true
	if p.P.TSLessons >= 3 {
		p.P.Truthsense = 0.1
		w.Toast("You have Truthsense: the feel of a lie as it's told. (It costs a little mana each time.)", 0xb890f0)
		return "There. Did you feel it, just then, when I told you the sky was green? That catch. That's it. Now you have it, and you'll wish you didn't."
	}
	return fmt.Sprintf("Close your eyes. Listen to me lie, then tell the truth, then lie again... (%d of three sittings.)", p.P.TSLessons)
}

// nightAccount: where someone was last night. A thief with an open case
// against them lies about it; everyone else says what they did.
func (w *World) nightAccount(npc *Actor) string {
	for _, cs := range w.Cases {
		if cs.State == CaseOpen && cs.Culprit == npc.ID && w.Day()-cs.Day <= 3 {
			w.claim(npc, VLie)
			return pickStr(w, "Home, asleep, like anyone with sense.", "In my bed. Where else would I be?", "Asleep. All night. Why?")
		}
	}
	if npc.NPC.Home != nil {
		return "At home, asleep. " + pickStr(w, "Same as every night.", "Nothing to tell.")
	}
	return "Sleeping wherever I could. Nothing to tell."
}

// politeLie: someone who doesn't like you but won't say so: from fear of
// you, or because they're the kind who smooths things over.
func (w *World) politeLie(npc *Actor) (string, bool) {
	n := npc.NPC
	r := n.R(w.Player.ID)
	if r.Aff > -10 || r.Fam < 5 {
		return "", false
	}
	afraid := r.Fear > 25
	polite := n.Tr.Social > 0.7 && n.Tr.Temper < 0.4 && r.Aff > -40
	if !afraid && !polite {
		return "", false
	}
	w.claim(npc, VLie)
	if afraid {
		return pickStr(w, "You? I've nothing against you. Nothing at all.", "I like you fine. Truly."), true
	}
	return pickStr(w, "Oh, you're... very nice. Yes.", "I like you well enough."), true
}

// believedPlace: where someone thinks another is, by what they know: in
// sight, or living or working with them, or close friends, they know;
// otherwise they guess from the hour (and may be wrong, sincerely).
func (w *World) believedPlace(npc, who *Actor) (*Building, bool) {
	n, wn := npc.NPC, who.NPC
	knows := n.Home != nil && n.Home == wn.Home || n.Work != nil && n.Work == wn.Work || n.R(who.ID).Fam > 60 || n.Spouse == who.ID
	if knows {
		return nil, false
	}
	switch wn.BlockAt(w.Hour()) {
	case ActWork:
		if wn.Work != nil {
			return wn.Work, true
		}
	case ActSleep:
		if wn.Home != nil {
			return wn.Home, true
		}
	}
	return nil, false
}
