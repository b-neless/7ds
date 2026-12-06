package game

import (
	"fmt"
	"math"
)

// The Winter Wendrun (LIFE §52): the valley's own board game, and a
// championship of it at the Kettle on a winter evening, a bracket like the
// Bouts but at a table. Wendrun is an old race game: twenty squares to
// home, two pieces a side, thrown with four casting sticks; land on a
// rival to send it home, every fourth square is safe, and the top throw
// goes again. Each game is really played out by those rules, throw by
// throw, each side choosing its moves as well as they're able (your own
// skill at games, a villager's wits and years at the table). Called, come
// to the Kettle; leave mid-game and you've given it up.

// wendrun: the rules.
var wendrun = &GameRules{Track: 20, Pieces: 2, Throw: 2, Capture: true, Safe: 4, Again: true}

const tGameMins = 20 // a game at the table

func init() {
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "wendrun", Name: "the Winter Wendrun", What: "the Wendrun", Kind: "board game", Season: 3, Day: 15, Hour: 18, Fee: 1, Max: 8, MaxGold: 10,
			Venue: "kettle", Where: "the Gilded Kettle, at the long table",
			Rules:    "Wendrun, by the old rules: twenty squares to home, two pieces each, thrown with four casting sticks; land on a rival to send it home; every fourth square is safe; the top throw goes again. One game a match; winners go through. Leave the table mid-game and you've given it up.",
			Eligible: "Anyone, of any age, who isn't sick.",
			orgRole:  RoleInnkeeper,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BTavern)
				if b != nil && b.Stock[IMead] > 0 {
					return IMead, 1, b
				}
				return INone, 0, b
			}})
}

func boardTourney(t *Tourney) bool { return t.def().Kind == "board game" }

// gameWill: who'd put their name down for a game at the Kettle: the
// sociable, the curious, the old hands.
func (w *World) gameWill(a *Actor) float64 {
	n := a.NPC
	s := 0.1 + 0.3*n.Tr.Social + 0.3*n.Tr.Curious
	if n.Age > 50 {
		s += 0.25 // the long winter evenings
	}
	if n.Role == RoleInnkeeper || n.Role == RoleCook {
		s -= 0.5
	}
	return s
}

// boardSkill: how well someone plays (0..1).
func (w *World) boardSkill(t *Tourney, a *Actor) float64 {
	if a.P != nil {
		return math.Min(0.95, 0.3+a.P.Skill("games")/100*0.65)
	}
	n := a.NPC
	s := 0.3 + 0.3*n.Tr.Curious + 0.15*math.Min(1, float64(n.Age)/70) + 0.15*hash01(fmt.Sprintf("wits%d:%d", t.Year, a.ID))
	return math.Min(0.95, s)
}

// toTable: an NPC answers the call to the Kettle's table.
func (w *World) toTable(t *Tourney, x *Actor) {
	if x.Seat != nil || x.Sleeping {
		w.StandUp(x)
		x.Sleeping = false
	}
	m, cx, cy, _ := w.venue(t)
	act := newAct(ActFestival, "at the Wendrun table", goTo(m, cx, cy+TS), use(AnIdle, HNone, 60, nil))
	act.Interruptible = false
	act.Until = w.Clock + 60
	x.NPC.Act = act
	w.SetActivity(x, act)
}

// atTable: in the Kettle.
func (w *World) atTable(t *Tourney, a *Actor) bool {
	m, _, _, b := w.venue(t)
	return a.Map == m && (b == nil || w.BuildingAt(a.Map, a.X, a.Y) == b || a.Map.Indoor)
}

// runBoardMatch: a game at the table, from the call to the last throw.
func (w *World) runBoardMatch(t *Tourney, m *TMatch) {
	a, b := w.actorByID(m.A), w.actorByID(m.B)
	if t.FightAt == 0 {
		for i, x := range []*Actor{a, b} {
			o := []*Actor{b, a}[i]
			if x == nil || w.eligible(t, x) != "" {
				w.finishMatch(t, m, o.ID, x.ID, "walkover")
				return
			}
		}
		if w.atTable(t, a) && w.atTable(t, b) {
			t.FightAt = w.Clock
			if org := w.tOrg(t); org != nil {
				org.Say(fmt.Sprintf("%s and %s, sticks in hand. Throw!", firstName(a.Name), firstName(b.Name)), 3)
			}
			return
		}
		for _, x := range []*Actor{a, b} {
			if x.NPC != nil && (x.NPC.Act == nil || x.NPC.Act.Label != "at the Wendrun table") {
				w.toTable(t, x)
			}
		}
		if w.Clock-t.CalledAt > tCallWait {
			for i, x := range []*Actor{a, b} {
				if !w.atTable(t, x) {
					o := []*Actor{b, a}[i]
					t.setOut(x.ID, "didn't come to the table")
					w.finishMatch(t, m, o.ID, x.ID, "walkover")
					return
				}
			}
		}
		return
	}
	// leaving the table gives it up
	for i, x := range []*Actor{a, b} {
		if !w.atTable(t, x) {
			o := []*Actor{b, a}[i]
			t.setOut(x.ID, "left the table")
			w.finishMatch(t, m, o.ID, x.ID, "forfeit")
			return
		}
	}
	if w.Clock-t.FightAt < tGameMins {
		return
	}
	idx := 0
	for i, x := range t.Matches {
		if x == m {
			idx = i
		}
	}
	res := playBoard(wendrun, [2]float64{w.boardSkill(t, a), w.boardSkill(t, b)}, uint64(t.Day)*7919+uint64(idx)*104729+uint64(t.Year))
	win, lose := a, b
	if res.Winner == 1 {
		win, lose = b, a
	}
	m.Hits = res.Captures
	if p := w.Player; p == a || p == b {
		p.P.GrowSkill("games", 1.2)
	}
	w.finishMatch(t, m, win.ID, lose.ID, fmt.Sprintf("home first in %d throws", res.Turns))
}
