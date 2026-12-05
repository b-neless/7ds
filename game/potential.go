package game

import (
	"fmt"
	"math"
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
		return fmt.Sprintf("You reach for the %s and feel only a flicker. It's asleep in you: Mira at the Archive can help wake it.", AffNames[p.Aff])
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

// wakeLesson: one of Mira's lessons, toward waking a sleeping gift.
func (w *World) wakeLesson(p *Actor) string {
	pd := p.P
	pd.WakeLessons++
	need := lessonsToWake(pd.Gift)
	if pd.WakeLessons >= need {
		w.Toast(fmt.Sprintf("Your %s is awake. You can cast.", AffNames[pd.Aff]), AffColor[pd.Aff])
		w.Emit(p.Map, PStar, p.X, p.Y-16, 10, 20, AffColor[pd.Aff])
		return fmt.Sprintf("There. Do you feel it answer? It's yours now: the %s, awake. Go gently with it.", AffNames[pd.Aff])
	}
	return fmt.Sprintf("Breathe. Look for it under everything else... There, a flicker. Not yet. (%d of %d lessons.)", pd.WakeLessons, need)
}
