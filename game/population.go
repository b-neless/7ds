package game

import (
	"strings"
)

// Population. The village's size follows a setting: Quiet lets people
// drift away to the towns, Bustling draws more settlers and lodgers. People
// who leave are not deleted; they live on elsewhere and can be asked about.

// bigText is the Large text setting: speech, conversation, books, captions
// and notices are drawn at double size.
var bigText bool

func tsc() int {
	if bigText {
		return 2
	}
	return 1
}

var PopNames = []string{"Normal", "Bustling", "Quiet"}

func densityFor(mode int) float64 {
	switch mode {
	case 1:
		return 1.35
	case 2:
		return 0.75
	}
	return 1
}

// popTarget is how many people the valley tends toward.
func (w *World) popTarget() int {
	d := w.Density
	if d == 0 {
		d = 1
	}
	return int(float64(w.startPop)*d + 0.5)
}

// canLeave: only unattached grown-ups who came or were born after the
// founding cast pack up and go; the player's people stay.
func (w *World) canLeave(a *Actor) bool {
	n := a.NPC
	if n == nil || !n.Extra || n.Dead || a.Removed || n.Spouse != 0 || len(n.Children) > 0 || n.Courting != 0 {
		return false
	}
	if a.Sheet != nil && a.Sheet.Look.Child || n.Role == RoleChild || n.Role == RoleWarden {
		return false
	}
	if n.Companion || n.Jailed || n.Sick != nil || a.CarriedBy != nil || a.Restrained {
		return false
	}
	if w.Player != nil {
		if r := n.Rel[w.Player.ID]; r != nil && (r.Aff > 40 || r.Attract > 10) {
			return false
		}
		if w.Player.P.Spouse == a.ID {
			return false
		}
		if w.Player.Map == a.Map && dist(a.X, a.Y, w.Player.X, w.Player.Y) < 12*TS {
			return false // nobody vanishes in front of you
		}
	}
	return true
}

// emigration: above the target, someone moves away now and then.
func (w *World) emigration(alive []*Actor) {
	if w.startPop == 0 || len(alive) <= w.popTarget() || !w.Rng.Chance(0.08) {
		return
	}
	var cands []*Actor
	for _, a := range alive {
		if w.canLeave(a) {
			cands = append(cands, a)
		}
	}
	if len(cands) == 0 {
		return
	}
	a := cands[w.Rng.Intn(len(cands))]
	place := "Kingsbridge"
	if w.Realm != nil && len(w.Realm.Settlements) > 0 {
		s := w.Realm.Settlements[w.Rng.Intn(len(w.Realm.Settlements))]
		if s.Name != "Thistledown" {
			place = s.Name
		}
	}
	w.MoveAway(a, place)
}

// MoveAway sends someone off to live elsewhere.
func (w *World) MoveAway(a *Actor, place string) {
	n := a.NPC
	w.keeperGone(a) // their workplace stands vacant (work_change.go)
	n.Away = place
	a.Removed = true
	w.carryAway(a, place) // what they know goes with them (inventions.go)
	if n.Home != nil {
		for i, r := range n.Home.Residents {
			if r == a {
				n.Home.Residents = append(n.Home.Residents[:i], n.Home.Residents[i+1:]...)
				break
			}
		}
		if n.Home.Owner == a {
			n.Home.Owner = nil
		}
	}
	w.ChronicleKind(HGeneral, 1, a.Name+" packed up and moved to "+place+".", a.ID)
	// friends know where they went
	for _, b := range w.Actors {
		if b.NPC != nil && !b.Removed && b.NPC.R(a.ID).Aff > 20 {
			b.NPC.Knows[a.ID] = true
		}
	}
}

func awayLine(who *Actor) string {
	fn := firstName(who.Name)
	return fn + " moved to " + who.NPC.Away + ". " + strings.ToUpper(who.NPC.Pron[:1]) + who.NPC.Pron[1:] + " wanted a bigger life than the valley."
}
