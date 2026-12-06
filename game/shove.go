package game

import (
	"fmt"
	"math"
	"strings"
)

// The Shield Shove (LIFE §45, a shield competition): the smith's winter
// contest in the Warden Post ring, with wooden shields from the forge.
// Two meet shield to shield in a chalked circle at the middle of the ring
// and push; whoever is driven out of the circle loses. No striking: hands
// stay behind the shield, and a blow puts you out. If neither is out when
// time's called, whoever stands nearer the middle wins. Winners go through.
//
// The shove is a real contest of strength and wind. A villager pushes by
// their build and their trade (a smith or a woodcutter shoves hard), their
// nerve and their fighting art (the Stone Root roots, the Lantern Guard
// is a shield-bearer's art), and eases off when they're blown, which is
// your moment. You push by holding your shield up (block) and pressing
// towards them: your strength (Vigor) and your wind (stamina, which the
// push spends) decide how hard. Let your shield down or stop pressing and
// you're driven back.

const (
	shoveRadius = 2.2 * TS // the chalk circle
	shoveMins   = 20.0     // then it's given to whoever's nearer the middle
	shoveSpeed  = 34.0     // px a second, per unit of force the stronger has over the weaker
)

func init() {
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "shove", Name: "the Shield Shove", What: "the shove", Kind: "shield shove", Season: 3, Day: 3, Hour: 11, Fee: 2, Max: 8, MaxGold: 15,
			Venue: "ring", Where: "the Warden Post yard, in a chalk circle in the ring",
			Rules:    "Wooden shields, lent from the forge. Two meet shield to shield in the chalk circle and push; whoever is driven out of the circle loses. No striking: a blow puts you out. If neither is out when time's called, whoever stands nearer the middle wins. Winners go through to the next round.",
			Eligible: "Anyone sixteen or older, villager or visitor, who isn't sick, hurt or under arrest.",
			orgRole:  RoleSmith,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BForge)
				if b != nil && b.Stock[IIronShield] > 0 {
					return IIronShield, 1, b
				}
				return INone, 0, b
			}})
}

func shoveTourney(t *Tourney) bool { return t.def().Kind == "shield shove" }

// shoveState: the shove going on (not kept: one broken off by a reload is
// called again).
type shoveState struct {
	match  int
	cx, cy float64 // where the shields meet
	ax, ay float64 // the line of the push (from A towards B)
	wind   [2]float64
	easing [2]float64 // a villager getting their breath back, until then
	at     float64
	sheets [2]*Sheet // a villager's own look, while they carry the forge's shield
	ids    [2]int
}

// shoveStrength: a villager's push, before their wind.
func (w *World) shoveStrength(a *Actor) float64 {
	if a.P != nil {
		s := 0.55 + a.P.Vigor/200
		if w.tech(a, "stoneroot", "rooted") {
			s *= 1.25
		}
		if st := w.activeStyle(a); st != nil && st.Key == "lantern" {
			s *= 1.1
		}
		return s
	}
	n := a.NPC
	if n == nil {
		return 0.6
	}
	s := 0.5 + 0.25*hash01(fmt.Sprintf("build%d", a.ID)) + 0.1*n.Tr.Brave
	switch n.Role {
	case RoleSmith:
		s += 0.2
	case RoleWoodcutter:
		s += 0.15
	case RoleFarmer, RoleWarden:
		s += 0.1
	}
	if st := w.activeStyle(a); st != nil {
		switch st.Key {
		case "stoneroot":
			s += 0.08 + w.styleLevel(a, "stoneroot")/500
		case "lantern":
			s += 0.04 + w.styleLevel(a, "lantern")/800
		}
	}
	if n.Age > 50 {
		s -= float64(n.Age-50) / 80
	}
	return math.Max(0.25, s)
}

// shovePush: how hard someone's pushing right now (and their wind spent).
func (w *World) shovePush(ss *shoveState, side int, a, foe *Actor, dt float64) float64 {
	f := w.shoveStrength(a)
	if a.P != nil {
		toward := 0.6
		if a.Moving {
			dx, dy := dirVec(a.Dir)
			if dx*(foe.X-a.X)+dy*(foe.Y-a.Y) > 0 {
				toward = 1 // pressing into them
			}
		}
		guard := 0.3
		if a.Cb.Block {
			guard = 1 // behind the shield
		}
		if a.St <= 0 {
			f *= 0.4 // blown
		}
		if guard == 1 && toward == 1 {
			a.St = math.Max(0, a.St-12*dt)
		}
		return f * guard * toward
	}
	// a villager pushes until blown, then eases off to get their breath
	if w.Clock < ss.easing[side] {
		ss.wind[side] = math.Min(100, ss.wind[side]+30*dt)
		return f * 0.4
	}
	ss.wind[side] -= (6 + 4*f) * dt
	if ss.wind[side] <= 0 {
		ss.wind[side] = 0
		ss.easing[side] = w.Clock + 1 + hash01(fmt.Sprintf("ease%d:%.0f", a.ID, w.Clock))
	}
	return f * (0.6 + 0.4*ss.wind[side]/100)
}

// runShoveMatch: a shove in the circle, from the call to the chalk line.
func (w *World) runShoveMatch(t *Tourney, m *TMatch) {
	a, b := w.actorByID(m.A), w.actorByID(m.B)
	idx := 0
	for i, x := range t.Matches {
		if x == m {
			idx = i
		}
	}
	if t.FightAt == 0 {
		for i, x := range []*Actor{a, b} {
			o := []*Actor{b, a}[i]
			if x == nil || w.eligible(t, x) != "" || x.KO {
				w.finishMatch(t, m, o.ID, x.ID, "walkover")
				return
			}
		}
		ready := true
		for side, x := range []*Actor{a, b} {
			sx, sy := w.ringSpot(side)
			if x.Map != w.Over || dist(x.X, x.Y, sx, sy) > 2*TS {
				ready = false
			}
		}
		if ready {
			w.startShove(t, m, idx)
			return
		}
		for side, x := range []*Actor{a, b} {
			if x.NPC != nil && (x.NPC.Act == nil || x.NPC.Act.Label != "taking the ring") {
				w.toRing(t, x, side)
			}
		}
		if w.Clock-t.CalledAt > tCallWait {
			for side, x := range []*Actor{a, b} {
				sx, sy := w.ringSpot(side)
				if x.Map != w.Over || dist(x.X, x.Y, sx, sy) > 2*TS {
					t.setOut(x.ID, "didn't answer the call")
					w.finishMatch(t, m, []*Actor{b, a}[side].ID, x.ID, "walkover")
					return
				}
			}
		}
		return
	}
	ss := w.shove
	if ss == nil || ss.match != idx {
		t.FightAt, t.CalledAt = 0, w.Clock // broken off: called again
		w.callMatch(t, m)
		return
	}
	if w.Clock-ss.at > shoveMins {
		cx, cy := ringCentre()
		da, db := dist(a.X, a.Y, cx, cy), dist(b.X, b.Y, cx, cy)
		win, lose := a, b
		if db < da {
			win, lose = b, a
		}
		w.endShove(t, m)
		w.finishMatch(t, m, win.ID, lose.ID, "was nearer the edge when time was called")
	}
}

// startShove: shield to shield in the middle of the circle.
func (w *World) startShove(t *Tourney, m *TMatch, idx int) {
	a, b := w.actorByID(m.A), w.actorByID(m.B)
	cx, cy := ringCentre()
	ss := &shoveState{match: idx, cx: cx, cy: cy, ax: 1, ay: 0, wind: [2]float64{100, 100}, at: w.Clock, ids: [2]int{m.A, m.B}}
	if b.X < a.X {
		ss.ax = -1
	}
	w.shove = ss
	t.FightAt = w.Clock
	a.Cb.Spar, b.Cb.Spar = b, a // either may yield
	p := w.Player
	for side, x := range []*Actor{a, b} {
		o := []*Actor{b, a}[side]
		x.HP = math.Max(x.HP, x.MaxHP*0.8)
		if x == p {
			if !t.Lent {
				t.Lent, t.PrevWeap = true, p.P.Weapon
			}
			if p.P.Equip[SlotOff] != IWoodShield {
				if !t.LentOff {
					t.LentOff, t.PrevOff = true, p.P.Equip[SlotOff]
					p.Inv.Add(IWoodShield, 1)
				}
				p.P.Equip[SlotOff] = IWoodShield
				w.Toast("You're handed a wooden shield. Hold it up (block) and press into them!", 0xffe060)
			}
			p.P.Weapon = INone // hands behind the shield
			w.RefreshLook(p)
			continue
		}
		if x.NPC != nil && x.Sheet != nil {
			ss.sheets[side] = x.Sheet
			l := x.Sheet.Look
			l.Shield, l.ShieldC, l.Weapon = true, 0x8a5a32, HNone // the forge's shield on their arm
			x.Sheet = NewSheet(l)
		}
		if x.NPC != nil {
			act := newAct(ActRespond, "shoving in "+t.def().What)
			act.Target = o
			act.Interruptible = false
			act.Loop = func(w *World, a *Actor) []*Step {
				if w.shove == nil {
					return nil
				}
				return []*Step{use(AnBlock, HNone, 1, nil)}
			}
			act.Until = w.Clock + shoveMins + 5
			x.NPC.Act = act
			w.SetActivity(x, act)
		}
	}
	w.shoveTick(0)
	if org := w.tOrg(t); org != nil {
		org.Say("Shields together... push!", 3)
	}
}

// shoveTick, every frame: the two pushing, the line between them moving
// with whoever's stronger, the chalk.
func (w *World) shoveTick(dt float64) {
	ss := w.shove
	if ss == nil {
		return
	}
	t := w.tourneyToday()
	if t == nil || !shoveTourney(t) || ss.match >= len(t.Matches) {
		w.endShove(nil, &TMatch{A: ss.ids[0], B: ss.ids[1]}) // the day's over
		return
	}
	m := t.Matches[ss.match]
	a, b := w.actorByID(m.A), w.actorByID(m.B)
	if a == nil || b == nil || m.Done {
		w.endShove(t, m) // yielded, or a foul
		return
	}
	fa := w.shovePush(ss, 0, a, b, dt)
	fb := w.shovePush(ss, 1, b, a, dt)
	net := fa - fb
	// a little give and take, so it never runs on rails
	net += 0.08 * math.Sin(w.Clock*1.7+float64(ss.match))
	ss.cx += ss.ax * net * shoveSpeed * dt
	ss.cy += ss.ay * net * shoveSpeed * dt
	for side, x := range []*Actor{a, b} {
		s := float64(side*2 - 1)
		x.X, x.Y = ss.cx+s*ss.ax*9, ss.cy+s*ss.ay*9
		x.FaceToward(ss.cx-s*ss.ax*20, ss.cy-s*ss.ay*20)
		if x.NPC != nil {
			x.SetAnim(AnBlock, HNone)
		}
	}
	if dt > 0 && w.amb().Chance(dt*3) {
		w.EmitAmb(a.Map, PDust, ss.cx, ss.cy, 6, 2, 0xd8c8a0)
	}
	cx, cy := ringCentre()
	for side, x := range []*Actor{a, b} {
		if dist(x.X, x.Y, cx, cy) > shoveRadius {
			o := []*Actor{b, a}[side]
			w.Sound("hit", x)
			w.endShove(t, m)
			w.finishMatch(t, m, o.ID, x.ID, "was pushed out of the circle")
			return
		}
	}
}

// shoveFoul: a blow in the shove puts the striker out.
func (w *World) shoveFoul(src *Actor) bool {
	ss := w.shove
	if ss == nil || src == nil {
		return false
	}
	t := w.tourneyToday()
	if t == nil || !shoveTourney(t) || ss.match >= len(t.Matches) {
		return false
	}
	m := t.Matches[ss.match]
	if m.A != src.ID && m.B != src.ID {
		return false
	}
	w.endShove(t, m)
	w.boutFoul(t, src, "struck in the shove")
	return true
}

// endShove: the shields come apart; yours goes back to the forge.
func (w *World) endShove(t *Tourney, m *TMatch) {
	ss := w.shove
	w.shove = nil
	for side, id := range []int{m.A, m.B} {
		x := w.actorByID(id)
		if x == nil {
			continue
		}
		if ss != nil && ss.sheets[side] != nil {
			x.Sheet = ss.sheets[side] // the shield back to the forge
		}
		x.Cb.Spar = nil
		if x.NPC != nil && x.NPC.Act != nil && strings.HasPrefix(x.NPC.Act.Label, "shoving in ") {
			x.NPC.Act.Done = true
			w.SetActivity(x, nil)
		}
	}
}
