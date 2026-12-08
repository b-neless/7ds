package game

import (
	"fmt"
	"math"
	"strings"
)

// Magical potential. Not everyone is born with much of a gift, and the
// player needn't be either: at the start choose a strong gift (awake from
// childhood), a modest or a faint one (there, but asleep), or none at all.
// A sleeping gift has to be woken: lessons with Mira at the Archive, a
// day apart, three for a modest gift and five for a faint one; until then
// reaching for it gives only a flicker. Weaker gifts cast weaker spells,
// cost more to cast, and grow in mastery more slowly. With no gift you
// can't cast at all, but you have more wind and grow hardier faster.
//
// Magic tires you. Spend your mana to the last drop and you're spent: for
// a minute you can't cast, your breath comes slowly, and pushing on hurts.

var giftNames = []string{"Strong", "Modest", "Faint", "None"}
var giftBlurb = []string{
	"Awake from childhood: full strength from the start.",
	"There, but asleep: wake it with three lessons. Somewhat weaker; mastery grows more slowly.",
	"A thread of it: five lessons to wake it, weak and slow to master.",
	"No gift at all. You can't cast, but you've more wind and grow hardier faster.",
}

const (
	giftStrong = iota
	giftModest
	giftFaint
	giftNone
)

// giftPower: how strong a gift's spells are.
func giftPower(g int) float64 { return []float64{1, 0.8, 0.6, 0}[min(max(g, 0), 3)] }

// giftGrowth: how fast its mastery comes.
func giftGrowth(g int) float64 { return []float64{1, 0.7, 0.4, 0}[min(max(g, 0), 3)] }

// lessonsToWake: what it takes to wake.
func lessonsToWake(g int) int { return []int{0, 3, 5, 0}[min(max(g, 0), 3)] }

// awake: can they reach their gift yet?
func (p *PlayerData) awake() bool {
	return p.Gift == giftStrong || p.Gift != giftNone && p.WakeLessons >= lessonsToWake(p.Gift)
}

// castBlocked: why you can't cast right now ("" if you can).
func (w *World) castBlocked(a *Actor) string {
	p := a.P
	switch {
	case p == nil:
		return ""
	case p.Gift == giftNone:
		return "You've no gift for magic. Some are born without it."
	case !p.awake():
		return fmt.Sprintf("You reach for the %s and feel only a flicker. It's asleep in you: %s can help wake it.", AffNames[p.Aff], w.teacherWord(a))
	case p.SpentT > 0:
		return "You're spent. Nothing answers when you reach for it."
	}
	return ""
}

// spendMana: after a cast; at the bottom of the well, you're spent.
func (w *World) spendMana(a *Actor) {
	p := a.P
	if p == nil || a.MP > 0.5 {
		return
	}
	p.SpentT = 60
	w.Toast("You've spent everything. Your head swims; for a while nothing will come.", 0xa090d0)
}

// spentTick: the minute it lasts (real seconds), and what it does.
func (w *World) spentTick(a *Actor, dt float64) {
	p := a.P
	if p == nil || p.SpentT <= 0 {
		return
	}
	p.SpentT = math.Max(0, p.SpentT-dt)
	a.St = math.Min(a.St, a.MaxSt*0.6) // the breath comes slowly
	if a.Running {
		a.HP = math.Max(1, a.HP-dt*0.5) // and pushing on hurts
	}
}

// wakeLesson: one of a teacher's lessons (Mira's, or a scholar's with the
// old learning, out in the realm), toward waking a sleeping gift.
func (w *World) wakeLesson(npc, p *Actor) string {
	who, where := "Mira", "at the Archive"
	if npc != nil && npc.Name != "Mira Venn" {
		who, where = firstName(npc.Name), "in "+regionOf(npc)
	}
	pd := p.P
	pd.WakeLessons++
	need := lessonsToWake(pd.Gift)
	if deepGift(p) && pd.WakeLessons >= need {
		// too deep for lessons: only the Awakening could reach it
		// (threads_search.go)
		pd.WakeLessons = need - 1
		if !pd.Codex["deep-gift"] {
			pd.Codex["deep-gift"] = true
			w.magicLog(p, who+" found your gift lies deeper than lessons reach.")
			return "*a long silence* ...It's there. I can feel it. But it's down so deep my lessons can't reach it, and I don't think anyone's could. There is one person in the world, they say, who can wake a gift like that. Nobody I know has ever found them."
		}
		return "It's still there, and still out of reach. I'm sorry. Lessons won't do it."
	}
	if pd.WakeLessons >= need {
		w.magicLog(p, fmt.Sprintf("The %s woke in you, %s.", AffNames[pd.Aff], where))
		w.Toast(fmt.Sprintf("Your %s is awake. You can cast.", AffNames[pd.Aff]), AffColor[pd.Aff])
		w.Emit(p.Map, PStar, p.X, p.Y-16, 10, 20, AffColor[pd.Aff])
		return fmt.Sprintf("There. Do you feel it answer? It's yours now: the %s, awake. Go gently with it.", AffNames[pd.Aff])
	}
	return fmt.Sprintf("Breathe. Look for it under everything else... There, a flicker. Not yet. (%d of %d lessons.)", pd.WakeLessons, need)
}

// magicLesson: one of Mira's paid lessons (waking a sleeping gift, then
// mastery).
func (w *World) magicLesson(npc, p *Actor, r *Rel) string {
	if p.P.Gift == giftNone {
		return "I'm sorry. There's nothing there to wake. Some are born without it, and they're none the worse for it."
	}
	if p.P.Codex["deep-gift"] && !p.P.awake() {
		return "I won't take your coin for lessons that can't reach it. If anyone can help you, it's the one with the Awakening, wherever they are."
	}
	if p.Coins < 20 {
		return "Lessons are twenty coins. Books don't buy themselves."
	}
	if p.P.Codex[fmt.Sprintf("lesson:%d", w.Day())] {
		return "One lesson a day. Your mind needs time to settle."
	}
	p.Coins -= 20
	npc.Coins += 20
	p.P.Codex[fmt.Sprintf("lesson:%d", w.Day())] = true
	if !p.P.awake() {
		return w.wakeLesson(npc, p)
	}
	w.Grow(p, "arcana", 2, 0)
	w.Grow(p, "mastery", 5, 0)
	r.Aff += 3
	return "Close your eyes. Feel the " + AffNames[p.P.Aff] + " the way you feel your own heartbeat... Good. (+Arcana, +mastery)"
}

// assessMagic: someone who knows the threads looks for one in you (BIRTH
// §139). Mira can feel a gift and which thread it runs in; she can't
// measure how deep it goes, and she can miss a faint one, as any teacher
// might. A strong gift she can't miss. What she finds is all you learn.
func (w *World) assessMagic(npc, p *Actor) string {
	pd := p.P
	if w.ageYears(p) < 4*growScale(p) {
		return "Bring them back when they're old enough to sit still for it. Four or five, say."
	}
	if pd.Codex[fmt.Sprintf("assess:%d", w.dayIndex()/DaysPerSeason)] {
		return "I looked this season. It won't have changed since. Come back next season if you like."
	}
	pd.Codex[fmt.Sprintf("assess:%d", w.dayIndex()/DaysPerSeason)] = true
	found := pd.Gift == giftStrong || pd.Gift == giftModest
	seeing := w.discernBy(npc, 0) // her own power, Discrimination, if she has it in her today (threads_npc.go)
	if pd.Gift == giftFaint {
		// a thread that faint she finds about half the times she looks by
		// hand; seeing with her power, nearly always
		odds := 0.5
		if seeing {
			odds = 0.9
		}
		found = hash01(fmt.Sprintf("assess:%d:%d", p.ID, w.dayIndex()/DaysPerSeason)) < odds
	}
	if !found {
		pd.Codex["assessed-none"] = true
		if pd.Gift == giftFaint {
			return "*holds your hands a long while* ...I can't find anything. That isn't always the end of it. Some threads are too faint to feel."
		}
		return "*holds your hands a long while* No. There's nothing I can find. Most people have none, and live full lives without it."
	}
	pd.MagicKnown = true
	delete(pd.Codex, "assessed-none")
	w.magicLog(p, fmt.Sprintf("%s found the %s in you.", firstName(npc.Name), AffNames[pd.Aff]))
	w.Emit(p.Map, PStar, p.X, p.Y-16, 6, 14, AffColor[pd.Aff])
	w.Toast(fmt.Sprintf("%s felt a gift in you: the %s.", firstName(npc.Name), AffNames[pd.Aff]), AffColor[pd.Aff])
	for _, id := range pd.Parents {
		if par := w.actorByID(id); par != nil && par.NPC != nil && !par.NPC.Dead {
			par.NPC.Remember(w, MemChild, p.ID, 0.6, fmt.Sprintf("heard %s found the %s in %s, on %s", firstName(npc.Name), AffNames[pd.Aff], firstName(p.Name), w.DateString()))
		}
	}
	if pd.awake() {
		hers := "her"
		if npc.NPC != nil && npc.NPC.Pron == "he" {
			hers = "his"
		}
		s := fmt.Sprintf("*"+hers+" eyebrows go up* Oh, there's no mistaking it. The %s, and it's awake already. You'll want lessons, or it'll find its own ways out.", AffNames[pd.Aff])
		if pw := w.powerOf(p); pw != nil && w.discernBy(npc, 1) {
			s += fmt.Sprintf(" *"+hers+" eyes go distant a moment* ...And it's taken a shape of its own. %s: %s. Not many have that.", pw.Name, lower(pw.Class))
		}
		return s
	}
	return fmt.Sprintf("*holds your hands a long while* ...There. The %s, I think, asleep. How much of it there is I can't tell you; nobody could. Lessons would wake it.", AffNames[pd.Aff])
}

// magicSign: a gifted child, once, shows something odd, and someone may
// notice (BIRTH §137). It proves nothing: only someone who knows the
// threads can say what it was.
func (w *World) magicSign(p *Actor) {
	pd := p.P
	if !bornInWorld(p) || pd.MagicKnown || pd.Codex["magic-sign"] || pd.Gift != giftStrong && pd.Gift != giftModest {
		return
	}
	age := w.ageYears(p) / growScale(p)
	at := 4 + 6*hash01(fmt.Sprintf("sign:%d", p.ID)) // sometime between four and ten
	if age < at {
		return
	}
	pd.Codex["magic-sign"] = true
	signs := [NumAff]string{
		"The candle by you flares up tall for a moment, then settles.",
		"Frost feathers across the cup in your hands, though the room's warm.",
		"Every door in the house bangs at once, and there's no wind.",
		"The stones under your hand feel warm, and heavy, and somehow listening.",
		"Your hair stands up and something snaps, small and bright, at your fingertips.",
		"For a breath the room is brighter than the window can account for.",
		"The lamp by you goes out, and comes back, and for a moment nobody can quite see you.",
	}
	w.Toast(signs[pd.Aff%NumAff], AffColor[pd.Aff])
	for _, id := range pd.Parents {
		par := w.actorByID(id)
		if par == nil || par.NPC == nil || par.NPC.Dead || par.Map != p.Map || dist(par.X, par.Y, p.X, p.Y) > 8*TS {
			continue
		}
		if par.Name == "Mira Venn" && par.NPC.Work != nil {
			// she knows the threads herself: she looks then and there
			par.Say("...Did you see that? Come here. Let me look at you properly.", 4)
			if msg := w.assessMagic(par, p); msg != "" {
				w.Toast("Mira: "+msg, 0xd0d8ff)
			}
			if pd.MagicKnown {
				w.magicAmbition(par, p)
			}
			break
		}
		if regionOf(par) != "" {
			par.Say("...Did you see that? Someone learned in such things would know what to make of it.", 4)
		} else {
			par.Say("...Did you see that? Mira at the Archive would know what to make of it.", 4)
		}
		par.NPC.Remember(w, MemWitnessed, p.ID, 0.4, fmt.Sprintf("saw something odd happen around %s, on %s", firstName(p.Name), w.DateString()))
		pd.SignSeenBy = par.ID // they may take the child to be looked at (outing.go)
		break
	}
}

// magicAmbition: a parent told their child has a gift may set their heart
// on it (BIRTH §141): from what they were told, not from the child's
// hidden measure. One who cares about schooling, or has some gift
// themselves, hopes for a mage, and puts coin aside each week for Mira's
// lessons, as far as the purse allows.
func (w *World) magicAmbition(par, child *Actor) {
	if par == nil || par.NPC == nil {
		return
	}
	pa := parentingOf(par.NPC)
	if pa.Invest < 0.45 && par.NPC.Magic.Potential < 0.3 {
		par.Say("Well. Magic. I don't know what we'll do with that.", 3)
		return
	}
	par.NPC.Hopes = "mage"
	par.Say(fmt.Sprintf("A gift! Our %s! You'll have lessons, I'll see to it.", firstName(child.Name)), 4)
	par.NPC.Remember(w, MemChild, child.ID, 0.6, fmt.Sprintf("set my heart on %s learning magic", firstName(child.Name)))
	child.P.LessonPurse = par.ID
}

// lessonPurseDay, each week: the coin a hopeful parent puts aside for
// their child's lessons, if they have it.
func (w *World) lessonPurseDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.LessonPurse == 0 || !w.isMinor(p) || w.WeekDay() != 0 {
		return
	}
	par := w.actorByID(p.P.LessonPurse)
	if par == nil || par.NPC == nil || par.NPC.Dead {
		p.P.LessonPurse = 0
		return
	}
	if par.Coins < 30 {
		w.Message("Lessons", fmt.Sprintf("%s: \"No lesson money this week, love. Next week, maybe.\"", firstName(par.Name)))
		return
	}
	who := "Mira"
	if regionOf(par) != "" {
		t := w.placeTeacher(regionOf(par))
		if t == nil {
			w.Message("Lessons", fmt.Sprintf("%s: \"There's nobody here who knows the threads to teach you. I'll keep it by.\"", firstName(par.Name)))
			return // (nobody of their own place to pay)
		}
		who = strings.Fields(t.Name)[0]
	}
	par.Coins -= 20
	p.Coins += 20
	w.Message("Lessons", fmt.Sprintf("%s presses twenty coins into your hand. \"For %s. Don't spend it on sweets.\"", firstName(par.Name), who))
}
