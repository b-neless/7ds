package game

import (
	"fmt"
	"math"
	"strings"
)

// The Bloomtide Mêlée (LIFE §45): a team battle in the Warden Post ring,
// held by the Wardens in spring. The entrants are drawn by lot into two
// sides, blue and red (an odd one over sits it out), and lent wooden
// swords; then everyone fights at once. Whoever yields or goes down is out
// and leaves the ring; the side with anyone still on their feet wins, or,
// if it runs long, the side with more standing. Strike only the other
// side: a blow at your own, a blow after a yield, a real weapon or a step
// out of the ring puts you out. Villagers pick their foes as the fight
// moves (the nearest of the other side, or whoever's just hit them) and
// gang up on a lone fighter as real fighters would; you choose your own.
// The purse goes to whoever of the winning side put the most of the other
// out; the whole winning side is honoured.

const meleeMins = 30.0

var meleeColours = [2]uint32{0x4a7ad8, 0xd84a4a}
var meleeSideNames = [2]string{"blue", "red"}

func init() {
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "melee", Name: "the Bloomtide Mêlée", What: "the mêlée", Kind: "mêlée", Judged: "melee", Season: 0, Day: 9, Hour: 10, Fee: 2, Max: 8, MaxGold: 20,
			Venue: "ring", Where: "the Warden Post yard, in the ring",
			Rules:    "Two sides drawn by lot, blue and red, with wooden swords lent at the ring; an odd one over sits it out. Everyone fights at once. Yield or go down and you're out of it: leave the ring. The side with anyone still standing wins; if it runs long, the side with more on their feet. Strike only the other side: a blow at your own, a blow after a yield, a real weapon or a step out of the ring puts you out. The purse goes to whoever of the winning side put the most of the other side out.",
			Eligible: "Anyone sixteen or older, villager or visitor, who isn't sick, hurt or under arrest.",
			orgRole:  RoleWarden,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BForge)
				if b != nil && b.Stock[IWoodShield] > 0 {
					return IWoodShield, 1, b
				}
				return INone, 0, b
			}})
}

func meleeTourney(t *Tourney) bool { return t.def().Judged == "melee" }

// meleeState: the mêlée being fought (not kept: one broken off by a reload
// is called again from the start, the same sides).
type meleeState struct {
	key     string
	side    map[int]int    // fighter → 0 blue, 1 red
	out     map[int]string // fighters out of it, and why
	kills   map[int]int    // the other side put out, by whom
	started bool
	at      float64
}

func (ms *meleeState) standing(side int) []int {
	var out []int
	for id, s := range ms.side {
		if s == side && ms.out[id] == "" {
			out = append(out, id)
		}
	}
	sortInts(out)
	return out
}

// meleeSide: someone's side in the mêlée being fought, if they're still in it.
func (w *World) meleeSide(a *Actor) (int, bool) {
	ms := w.melee
	if ms == nil || !ms.started || a == nil {
		return 0, false
	}
	s, ok := ms.side[a.ID]
	if !ok || ms.out[a.ID] != "" {
		return 0, false
	}
	return s, true
}

// meleeSpot: where a fighter lines up: their side of the ring.
func meleeSpot(side, i int) (float64, float64) {
	cx, cy := ringCentre()
	return cx + float64(side*2-1)*2.2*TS, cy + float64(i-1)*0.9*TS
}

// callMelee: the sides are drawn and called to the ring.
func (w *World) callMelee(t *Tourney) {
	ms := &meleeState{key: t.Key, side: map[int]int{}, out: map[int]string{}, kills: map[int]int{}}
	var in []*TMatch
	for _, m := range t.Matches {
		if !m.Done && !t.isOut(m.A) {
			in = append(in, m)
		}
	}
	if len(in)%2 == 1 {
		// the last lot drawn sits it out, fee back
		m := in[len(in)-1]
		in = in[:len(in)-1]
		m.Done, m.How = true, "sat it out, the odd one over"
		t.setOut(m.A, "sat it out, the odd one over")
		if a := w.actorByID(m.A); a != nil {
			a.Coins += t.fee()
			t.Fees = max(0, t.Fees-t.fee())
			if a == w.Player {
				w.Toast("You drew the odd lot: you sit this one out, and your fee comes back.", 0xe0d0a0)
			}
		}
	}
	if len(in) < 4 {
		w.callOff(t, "Not enough fighters for two sides.")
		return
	}
	p := w.Player
	org := w.tOrg(t)
	n := [2]int{}
	for i, m := range in {
		s := i % 2
		ms.side[m.A] = s
		a := w.actorByID(m.A)
		if a == nil {
			continue
		}
		if a == p {
			var mates []string
			for _, o := range in {
				if o.A != p.ID && ms.side[o.A] == s {
					if x := w.actorByID(o.A); x != nil {
						mates = append(mates, firstName(x.Name))
					}
				}
			}
			w.Toast(fmt.Sprintf("You're drawn for the %s side, with %s. Take your place on the %s of the ring.", meleeSideNames[s], joinAnd(mates), []string{"west", "east"}[s]), 0xffe060)
			if p.P.Weapon != IPracticeSword {
				if !t.Lent {
					t.Lent, t.PrevWeap = true, p.P.Weapon
				}
				if p.Inv.Count(IPracticeSword) == 0 {
					p.Inv.Add(IPracticeSword, 1)
				}
				p.P.Weapon = IPracticeSword
				w.RefreshLook(p)
				w.Toast("You're handed a wooden practice sword.", 0xe0d0a0)
			}
		} else if a.NPC != nil {
			w.toMeleeSpot(a, s, n[s])
		}
		n[s]++
	}
	w.melee = ms
	t.CalledAt = w.Clock
	if org != nil {
		org.Say("Sides are drawn! Blue to the west, red to the east. Into the ring!", 4)
	}
}

// toMeleeSpot: a villager takes their place in the line.
func (w *World) toMeleeSpot(a *Actor, side, i int) {
	if a.Seat != nil || a.Sleeping {
		w.StandUp(a)
		a.Sleeping = false
	}
	x, y := meleeSpot(side, i)
	cx, cy := ringCentre()
	act := newAct(ActFestival, "lining up for the mêlée", runTo(w.Over, x, y), &Step{Kind: SFace, X: cx, Y: cy}, use(AnIdle, HWoodSword, 60, nil))
	act.Interruptible = false
	act.Until = w.Clock + 60
	a.NPC.Act = act
	w.SetActivity(a, act)
}

// inRing: in the ring.
func inRing(a *Actor) bool {
	cx, cy := ringCentre()
	return a.Map != nil && a.Map.ID == "over" && dist(a.X, a.Y, cx, cy) < 5*TS
}

// runMelee: from the call to the last one standing.
func (w *World) runMelee(t *Tourney) {
	ms := w.melee
	if ms == nil || ms.key != t.Key {
		if w.Clock < t.NextAt {
			return
		}
		w.callMelee(t)
		return
	}
	if !ms.started {
		ready := true
		for id := range ms.side {
			a := w.actorByID(id)
			if a == nil || w.eligible(t, a) != "" {
				ms.out[id] = "couldn't fight"
				continue
			}
			if !inRing(a) {
				ready = false
			}
		}
		if ready || w.Clock-t.CalledAt > tCallWait {
			for id := range ms.side {
				if a := w.actorByID(id); a != nil && ms.out[id] == "" && !inRing(a) {
					ms.out[id] = "didn't answer the call"
				}
			}
			w.startMelee(t)
		}
		return
	}
	// out of the ring is out of it
	for id := range ms.side {
		if ms.out[id] != "" {
			continue
		}
		a := w.actorByID(id)
		if a == nil || !inRing(a) && dist(a.X, a.Y, ringCentreX(), ringCentreY()) > 7*TS {
			w.meleeOut(t, a, id, "left the ring")
		}
	}
	if w.meleeDecided(t) {
		return
	}
	w.meleePair(t)
	if w.Clock-ms.at > meleeMins {
		w.finishMelee(t)
	}
}

func ringCentreX() float64 { x, _ := ringCentre(); return x }
func ringCentreY() float64 { _, y := ringCentre(); return y }

// startMelee: everyone at once.
func (w *World) startMelee(t *Tourney) {
	ms := w.melee
	ms.started, ms.at = true, w.Clock
	t.FightAt = w.Clock
	for id := range ms.side {
		if a := w.actorByID(id); a != nil && ms.out[id] == "" {
			a.HP = math.Max(a.HP, a.MaxHP*0.8)
		}
	}
	if org := w.tOrg(t); org != nil {
		org.Say("Fight!", 2)
	}
	if !w.meleeDecided(t) {
		w.meleePair(t)
	}
}

// meleePair: anyone without a foe takes the nearest of the other side.
func (w *World) meleePair(t *Tourney) {
	ms := w.melee
	ids := make([]int, 0, len(ms.side))
	for id := range ms.side {
		ids = append(ids, id)
	}
	sortInts(ids)
	for _, id := range ids {
		a := w.actorByID(id)
		if a == nil || ms.out[id] != "" {
			continue
		}
		if f := a.Cb.Spar; f != nil {
			if s, ok := w.meleeSide(f); ok && s != ms.side[id] {
				if a.NPC == nil || a.NPC.Act != nil && a.NPC.Act.Target == f {
					continue // still at it
				}
			}
		}
		var foe *Actor
		best := math.MaxFloat64
		for _, oid := range ms.standing(1 - ms.side[id]) {
			o := w.actorByID(oid)
			if o == nil {
				continue
			}
			if d := dist(a.X, a.Y, o.X, o.Y); d < best {
				foe, best = o, d
			}
		}
		if foe == nil {
			continue
		}
		w.meleeEngage(t, a, foe)
	}
}

// meleeEngage: a fights foe (a villager turns to them).
func (w *World) meleeEngage(t *Tourney, a, foe *Actor) {
	a.Cb.Spar = foe
	if a.NPC != nil {
		w.SetActivity(a, w.planBout(t, a, foe))
	}
}

// meleeStruck: a blow in the mêlée, before it lands: the one struck turns
// on whoever struck them; a blow at your own side, or with a real weapon,
// puts the striker out.
func (w *World) meleeStruck(src, t *Actor) {
	ms := w.melee
	if ms == nil || !ms.started || src == nil || t == nil {
		return
	}
	ss, ok1 := w.meleeSide(src)
	ts, ok2 := w.meleeSide(t)
	if !ok1 || !ok2 {
		return
	}
	tt := w.tourneyToday()
	if tt == nil || !meleeTourney(tt) {
		return
	}
	if src == w.Player && src.P.Weapon != IPracticeSword {
		w.meleeOut(tt, src, src.ID, "struck with a real weapon")
		return
	}
	if ss == ts {
		w.meleeOut(tt, src, src.ID, "struck their own side")
		return
	}
	src.Cb.Spar = t
	if t.Cb.Spar != src {
		w.meleeEngage(tt, t, src)
	}
}

// meleeOver: a fighter yields or goes down in the mêlée: out of it, and
// the one who put them out gets the credit. True if it was the mêlée's.
func (w *World) meleeOver(winner, loser *Actor) bool {
	ms := w.melee
	if ms == nil || !ms.started {
		return false
	}
	t := w.tourneyToday()
	if t == nil || !meleeTourney(t) {
		return false
	}
	if _, ok := w.meleeSide(loser); !ok {
		return false
	}
	how := "yielded"
	if loser.HP <= 1 {
		how = "went down"
	}
	if s, ok := w.meleeSide(winner); ok && s != ms.side[loser.ID] {
		ms.kills[winner.ID]++
		if how == "yielded" && winner.NPC != nil && w.amb().Chance(0.1*winner.NPC.Tr.Temper) {
			w.boutHit(winner, loser, 3, 0, 0)
			winner.Say("Take that!", 2)
			if w.melee == nil {
				return true // that blow settled it
			}
			w.meleeOut(t, loser, loser.ID, how)
			w.meleeOut(t, winner, winner.ID, "struck after the yield")
			w.meleeDecided(t)
			return true
		}
		winner.Cb.Spar = nil
	}
	w.meleeOut(t, loser, loser.ID, how)
	if w.melee != nil && !w.meleeDecided(t) {
		w.meleePair(t)
	}
	return true
}

// meleeOut: out of the mêlée, out of the ring.
func (w *World) meleeOut(t *Tourney, a *Actor, id int, why string) {
	ms := w.melee
	if ms == nil {
		return // (it was already decided: a blow after the yield can end it)
	}
	if ms.out[id] != "" {
		return
	}
	ms.out[id] = why
	if a == nil {
		return
	}
	a.Cb.Spar = nil
	for oid := range ms.side {
		if o := w.actorByID(oid); o != nil && o.Cb.Spar == a {
			o.Cb.Spar = nil // their foe's gone: they'll find another
		}
	}
	a.HP = math.Max(a.HP, 1)
	if org := w.tOrg(t); org != nil {
		said := why
		switch why {
		case "yielded":
			said = "yields"
		case "went down":
			said = "is down"
		}
		org.Say(fmt.Sprintf("%s %s! Out!", firstName(a.Name), said), 2)
	}
	if a == w.Player {
		w.Toast(fmt.Sprintf("You're out of the mêlée: you %s. Leave the ring and watch.", why), 0xffe060)
		return
	}
	if a.NPC != nil {
		x, y := ringCentre()
		x += float64(ms.side[id]*2-1) * 6 * TS
		y += float64(len(ms.out)%3-1) * TS
		act := newAct(ActFestival, "out of the mêlée", goTo(w.Over, x, y), &Step{Kind: SFace, X: ringCentreX(), Y: ringCentreY()}, use(AnIdle, HNone, 20, nil))
		act.Interruptible = false
		act.Until = w.Clock + 25
		a.NPC.Act = act
		w.SetActivity(a, act)
		if why == "yielded" || why == "went down" {
			a.Say(pickAmb(w, "Enough! I'm out.", "Oof. That's me done.", "Go on, the rest of you!"), 2.5)
		}
	}
}

// meleeDecided: one side with nobody standing ends it.
func (w *World) meleeDecided(t *Tourney) bool {
	ms := w.melee
	if ms == nil || !ms.started {
		return false
	}
	if len(ms.standing(0)) == 0 || len(ms.standing(1)) == 0 {
		w.finishMelee(t)
		return true
	}
	return false
}

// finishMelee: the side left standing wins; the purse to whoever of them
// put the most out.
func (w *World) finishMelee(t *Tourney) {
	ms := w.melee
	b, r := ms.standing(0), ms.standing(1)
	win := 0
	switch {
	case len(r) > len(b):
		win = 1
	case len(r) == len(b):
		// level when time's called: the side with more left in them
		hp := [2]float64{}
		for s, ids := range [][]int{b, r} {
			for _, id := range ids {
				if a := w.actorByID(id); a != nil {
					hp[s] += a.HP / math.Max(1, a.MaxHP)
				}
			}
		}
		if hp[1] > hp[0] {
			win = 1
		}
	}
	p := w.Player
	org := w.tOrg(t)
	for _, m := range t.Matches {
		s, ok := ms.side[m.A]
		if !ok {
			continue
		}
		m.Done = true
		a := w.actorByID(m.A)
		k := ms.kills[m.A]
		standing := ms.out[m.A] == ""
		if a != nil {
			a.Cb.Spar = nil
			if a.NPC != nil && a.NPC.Act != nil && (a.NPC.Act.Kind == ActRespond || strings.HasSuffix(a.NPC.Act.Label, "mêlée")) {
				a.NPC.Act.Done = true
				w.SetActivity(a, nil)
			}
			a.HP = math.Max(a.HP, a.MaxHP*0.3)
		}
		if s == win {
			m.How = "marked"
			m.Score = math.Min(100, 40+15*float64(k)+map[bool]float64{true: 20, false: 0}[standing])
			m.What = fmt.Sprintf("on the winning %s side; put %d of the other side out%s", meleeSideNames[s], k, map[bool]string{true: ", still standing", false: ""}[standing])
			if a == p {
				p.P.Honours = append(p.P.Honours, fmt.Sprintf("Of the %s side that won %s, %d", meleeSideNames[s], t.def().Name, t.Year))
				w.AddFame(2)
			} else if a != nil && a.NPC != nil {
				a.NPC.Fame += 2
			}
		} else {
			m.How = "on the losing side"
			m.What = fmt.Sprintf("on the %s side; put %d out", meleeSideNames[s], k)
			t.setOut(m.A, "on the losing side")
		}
		if a != nil && a.NPC != nil {
			for oid, os := range ms.side {
				if oid != a.ID && os == s {
					if r := a.NPC.R(oid); r != nil {
						r.Aff = math.Min(100, r.Aff+3) // shoulder to shoulder
					}
				}
			}
		}
	}
	if org != nil {
		org.Say(fmt.Sprintf("Hold! The %s side has it!", meleeSideNames[win]), 4)
	}
	if s, ok := ms.side[p.ID]; ok {
		if s == win {
			w.Toast(fmt.Sprintf("The %s side wins the mêlée! You fought on it.", meleeSideNames[win]), 0xffe060)
		} else {
			w.Toast(fmt.Sprintf("The %s side wins the mêlée.", meleeSideNames[win]), 0xe0d0a0)
		}
	}
	w.melee = nil
	t.FightAt = 0
	w.judgeAll(t)
}
