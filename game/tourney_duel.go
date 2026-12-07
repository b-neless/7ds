package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The Weaving Duel (LIFE §52): the Archive, the valley's school of letters
// and of the weave, holds a duel each autumn in the square, organised by
// whoever keeps the Archive. Two who have a gift for the weave stand
// between the Archive's ward stones and weave at each other's ward in
// turn; a ward that takes more than its weaver can hold breaks, and that
// duel's lost. Nobody is harmed: the stones take the force, and that's
// the whole of the rules. The stones are what make it possible: a gift
// still asleep can push at them, though it could cast nowhere else (the
// Seven Threads keep magic itself rare, threads_npc.go). Each weave really
// comes from the duellist: their
// gift's strength and their control for a villager; your own arcana, gift
// and mana for you (and a weave you've no mana left for falters). A bracket
// like the Bouts, winners through.

const (
	duelWard      = 100.0
	duelExchanges = 14 // weaves each before it's given on what's left of the wards
)

func init() {
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "duel", Name: "the Archive's Weaving Duel", What: "the duel", Kind: "weaving duel", Season: 2, Day: 9, Hour: 15, Fee: 2, Max: 8, MaxGold: 15,
			Venue: "square", Where: "the square, between the Archive's ward stones",
			Rules:    "Two stand between the Archive's ward stones and weave in turn at each other's ward. The stones take the force: no weave touches a person. The stones are old and do the work: even a gift still asleep can push at them, though only a woken one could cast anywhere else. A ward that breaks loses the duel; if neither has broken after fourteen weaves each, the stronger ward wins. Step away from your stone and you've given it up.",
			Eligible: "Anyone sixteen or older with a gift for the weave.",
			orgRole:  RoleScholar,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BLibrary)
				if b != nil && b.Stock[IBook] > 0 {
					return IBook, 1, b
				}
				return INone, 0, b
			}})
}

func duelTourney(t *Tourney) bool { return t.def().Kind == "weaving duel" }

// duelSpot: the ward stones in the square, west and east.
func duelSpot(side int) (float64, float64) {
	if side == 0 {
		return tileCenter(57, 46)
	}
	return tileCenter(63, 46)
}

// duelState: the duel going on now (not kept: a duel broken off by a
// reload is woven again from the call).
type duelState struct {
	match int
	ward  [2]float64
	turn  int
	at    float64
	n     int
}

// gifted: whether someone has the weave in them.
func (w *World) gifted(a *Actor) bool {
	if a.P != nil {
		return a.P.Aff >= 0 && int(a.P.Aff) < int(NumAff) && a.MaxMP > 0
	}
	return a.NPC != nil && a.NPC.Magic.Affinity >= 0 && a.NPC.Magic.Potential >= 0.12
}

// duelAff: the affinity someone weaves with.
func duelAff(a *Actor) Affinity {
	if a.P != nil {
		return a.P.Aff
	}
	return Affinity(a.NPC.Magic.Affinity)
}

// duelWill: who'd stand between the stones: the gifted, the curious, the
// proud.
func (w *World) duelWill(a *Actor) float64 {
	n := a.NPC
	if !w.gifted(a) {
		return 0
	}
	s := 0.15 + 0.7*n.Magic.Potential + 0.2*n.Magic.Control + 0.2*n.Tr.Curious + 0.1*n.Tr.Brave
	if n.Age > 65 {
		s -= 0.3
	}
	switch n.Role {
	case RoleInnkeeper, RoleCook, RolePriest:
		s -= 0.4
	}
	return s
}

// duelWeave: the force of one weave (yours costs mana; with none left it
// falters).
func (w *World) duelWeave(a *Actor) float64 {
	if a.P != nil {
		force := 14 * w.spellPower(a)
		if cost := spellCost(a.P.Aff, false); a.MP < cost {
			force *= 0.3
		} else {
			a.MP -= cost
		}
		return force
	}
	mg := a.NPC.Magic
	return 14 * (0.6 + 2*mg.Potential) * (0.7 + 0.6*mg.Control)
}

// wardHold: how much of a weave someone's ward turns aside.
func wardHold(a *Actor) float64 {
	if a.P != nil {
		return math.Min(0.9, 0.25+a.P.Arcana/150)
	}
	return math.Min(0.9, 0.2+0.6*a.NPC.Magic.Control)
}

var affColour = [NumAff]uint32{0xff7040, 0xa0e0ff, 0xd0f0d0, 0xc0a070, 0xfff080, 0xfff0c0, 0xa090c0}

// toDuel: an NPC answers the call to their stone.
func (w *World) toDuel(t *Tourney, x *Actor, side int) {
	if x.Seat != nil || x.Sleeping {
		w.StandUp(x)
		x.Sleeping = false
	}
	sx, sy := duelSpot(side)
	ox, oy := duelSpot(1 - side)
	act := newAct(ActFestival, "at the ward stone", goTo(w.Over, sx, sy), &Step{Kind: SFace, X: ox, Y: oy}, use(AnIdle, HNone, 60, nil))
	act.Interruptible = false
	act.Until = w.Clock + 60
	x.NPC.Act = act
	w.SetActivity(x, act)
}

// atStone: standing at your ward stone.
func atStone(a *Actor, side int) bool {
	sx, sy := duelSpot(side)
	return a.Map != nil && a.Map.ID == "over" && dist(a.X, a.Y, sx, sy) < 2*TS
}

// wardStonesUp: the Archive's two stones in the square.
func (w *World) wardStonesUp(r *tourneyRing) {
	for side := 0; side < 2; side++ {
		x, y := duelSpot(side)
		tx, ty := int(x)/TS, int(y)/TS-1
		if w.objAtTile(w.Over, tx, ty) != nil {
			continue
		}
		o := w.put(w.Over, OProp, tx, ty, 0, 0, wardStoneArt())
		o.Name = "Ward stone"
		r.posts = append(r.posts, o)
	}
}

// wardStoneArt: a standing stone carved with the Archive's sigils.
func wardStoneArt() *Art {
	m := e.NewImage(16, 30)
	stone := e.Hex(0x8a8a92)
	m.FillEllipse(2, 0, 12, 10, stone)
	m.FillRect(2, 5, 12, 24, stone)
	glow := e.Hex(0x9ad0ff)
	m.VLine(8, 6, 22, glow)
	m.HLine(5, 11, 12, glow)
	m.FillCircle(8, 17, 2, glow)
	m.Outline(cOutline)
	return single(m, 8, 29)
}

// runDuelMatch: a duel between the stones, from the call to the broken
// ward.
func (w *World) runDuelMatch(t *Tourney, m *TMatch) {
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
			if x == nil || w.eligible(t, x) != "" {
				w.finishMatch(t, m, o.ID, x.ID, "walkover")
				return
			}
		}
		if atStone(a, 0) && atStone(b, 1) {
			t.FightAt = w.Clock
			w.duel = &duelState{match: idx, ward: [2]float64{duelWard, duelWard}, at: w.Clock}
			if org := w.tOrg(t); org != nil {
				org.Say(fmt.Sprintf("%s and %s, ward up! Weave!", firstName(a.Name), firstName(b.Name)), 3)
			}
			return
		}
		for side, x := range []*Actor{a, b} {
			if x.NPC != nil && (x.NPC.Act == nil || x.NPC.Act.Label != "at the ward stone") {
				w.toDuel(t, x, side)
			}
		}
		if w.Clock-t.CalledAt > tCallWait {
			for side, x := range []*Actor{a, b} {
				if !atStone(x, side) {
					o := []*Actor{b, a}[side]
					t.setOut(x.ID, "didn't come to the stone")
					w.finishMatch(t, m, o.ID, x.ID, "walkover")
					return
				}
			}
		}
		return
	}
	d := w.duel
	if d == nil || d.match != idx {
		// broken off (a reload): woven again from the call
		t.FightAt, t.CalledAt = 0, w.Clock
		w.callMatch(t, m)
		return
	}
	for side, x := range []*Actor{a, b} {
		if !atStone(x, side) {
			o := []*Actor{b, a}[side]
			t.setOut(x.ID, "stepped away from the stone")
			w.duel = nil
			w.finishMatch(t, m, o.ID, x.ID, "forfeit")
			return
		}
	}
	if w.Clock-d.at < 1 {
		return // a weave a minute
	}
	d.at = w.Clock
	// one weave, from whoever's turn it is, at the other's ward
	src, dst := []*Actor{a, b}[d.turn], []*Actor{a, b}[1-d.turn]
	force := w.duelWeave(src)
	hold := wardHold(dst)
	r := 0.75 + 0.5*hash01(fmt.Sprintf("duel:%d:%d:%d:%d", t.Year, idx, d.n, d.turn))
	took := force * r * (1 - 0.6*hold)
	d.ward[1-d.turn] = math.Max(0, d.ward[1-d.turn]-took)
	src.FaceToward(dst.X, dst.Y)
	src.PlayAnim(AnCast, HNone, 0.8)
	col := affColour[duelAff(src)%NumAff]
	for k := 1; k <= 4; k++ {
		f := float64(k) / 5
		w.EmitAmb(w.Over, PMagic, src.X+(dst.X-src.X)*f, src.Y+(dst.Y-src.Y)*f, 20, 4, col)
	}
	w.EmitAmb(w.Over, PMagic, dst.X, dst.Y, 24, 10, 0x9ad0ff) // the ward takes it
	if src.P != nil {
		src.P.Arcana = math.Min(100, src.P.Arcana+0.15) // a duel teaches
	}
	d.turn = 1 - d.turn
	if d.turn == 0 {
		d.n++
	}
	switch {
	case d.ward[0] <= 0 || d.ward[1] <= 0:
		win, lose := a, b
		if d.ward[0] <= 0 {
			win, lose = b, a
		}
		w.duel = nil
		w.finishMatch(t, m, win.ID, lose.ID, fmt.Sprintf("broke the ward in %d weaves", d.n+1))
	case d.n >= duelExchanges:
		win, lose := a, b
		if d.ward[1] > d.ward[0] {
			win, lose = b, a
		}
		w.duel = nil
		w.finishMatch(t, m, win.ID, lose.ID, "on the stronger ward")
	}
}
