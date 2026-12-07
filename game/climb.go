package game

import (
	"math"
	"strings"
)

// Climbing trees. A grown oak, ash, beech, apple or pine can be climbed
// (not a sapling or a slip of a birch): face it and climb. It takes a
// minute and some breath, and how surely you go depends on your climbing
// (it grows with practice), a hurt arm or leg, the rain and how tired you
// are; slip and you come down, from however high you'd got. Up in the
// branches you can look about: into any nest in the tree, and out over the
// country at the birds about you, which don't take you for a threat up
// there. Then climb down, or jump, and take the drop.

// climbable: a tree big enough to climb, and how high its branches are.
func climbable(o *Object) (float64, bool) {
	if o == nil || o.Kind != OTree || o.Hidden || o.Art == nil || len(o.Art.Frames) == 0 {
		return 0, false
	}
	top, mid, _, trunk := treeCrown(o)
	if top < 120 {
		return 0, false // a sapling
	}
	if o.Art.Plant == plantBirch && trunk < 60 {
		return 0, false
	}
	return math.Min(mid, trunk+0.5*(mid-trunk)), true
}

// ClimbTree: up into the tree.
func (w *World) ClimbTree(a *Actor, t *Object) string {
	if !w.can(a, CapClimb) {
		return "You reach for the lowest branch. It's too high, and your arms aren't strong enough yet."
	}
	if a.CarryingActor != nil || a.Hauling != nil {
		return "Not with your arms full."
	}
	h, ok := climbable(t)
	if !ok {
		return "Too slight to climb."
	}
	p := a.P
	switch {
	case a.Riding != nil:
		return "Not from the saddle."
	case a.CarryingActor != nil || a.Hauling != nil:
		return "Not with your arms full."
	case a.St < 15:
		return "You're too winded to climb."
	}
	if p != nil {
		if p.Injury.LostArmL || p.Injury.LostArmR {
			return "Not with one arm."
		}
		if p.Injury.Arm > 6 {
			return "Not with that arm."
		}
	}
	skill := 0.0
	if p != nil {
		skill = p.Skill("climbing")
	}
	sure := 0.7 + skill/150
	if w.Weather.Rain > 0.3 {
		sure -= 0.2 // wet bark
	}
	if p != nil && p.Injury.Leg > 0 {
		sure -= 0.15
	}
	if a.St < 40 {
		sure -= 0.1
	}
	a.St -= 15
	if p != nil {
		p.GrowSkill("climbing", 1.5)
	}
	if !w.Rng.Chance(math.Min(0.97, sure)) {
		got := h * w.Rng.FRange(0.2, 0.7)
		w.landFrom(a, got)
		if got > 48 {
			return "Your hand slips and down you come."
		}
		return "You get a foot up, slip, and drop back down."
	}
	a.InTree, a.treeH = t.ID, h
	a.treeFX, a.treeFY = a.X, a.Y
	_, _, rad, _ := treeCrown(t)
	a.X, a.Y = t.X, t.Y+rad+4 // out on a branch on your side of the crown
	a.HasGoal = false
	a.SetAnim(AnIdle, HNone)
	lines := []string{"You climb up into the branches."}
	if l := w.lookFromTree(a, t); l != "" {
		lines = append(lines, l)
	}
	return strings.Join(lines, " ")
}

// lookFromTree: what you see from up here.
func (w *World) lookFromTree(a *Actor, t *Object) string {
	var out []string
	if l := w.nestLook(t.ID, t.TX, t.TY); len(l) > 0 {
		out = append(out, "Right by you: "+strings.Join(l, " "))
	}
	seen := map[string]bool{}
	var names []string
	for _, b := range w.LiveBirds {
		if dist(b.X, b.Y, a.X, a.Y) < 16*TS {
			k := Birds[b.Sp].Key
			b.Seen = true
			if !seen[k] {
				seen[k] = true
				w.birdNoted(k, "seen")
				names = append(names, Birds[b.Sp].Plural)
			}
		}
	}
	if len(names) > 0 {
		out = append(out, "From up here you can see "+joinAnd(names)+".")
	}
	return strings.Join(out, " ")
}

// ClimbDown: down the way you came.
func (w *World) ClimbDown(a *Actor) string {
	if a.InTree == 0 {
		return ""
	}
	a.InTree, a.treeH = 0, 0
	a.X, a.Y = a.treeFX, a.treeFY
	return "You climb back down."
}

// JumpFromTree: straight down, and take the drop.
func (w *World) JumpFromTree(a *Actor) string {
	if a.InTree == 0 {
		return ""
	}
	h := a.treeH
	a.InTree, a.treeH = 0, 0
	a.X, a.Y = a.treeFX, a.treeFY
	w.landFrom(a, h)
	return "You drop from the branches."
}

// treeFelledUnder: whoever's up a tree that comes down comes down with it.
func (w *World) treeFelledUnder(t *Object) {
	for _, a := range w.Actors {
		if a.InTree == t.ID {
			h := a.treeH
			a.InTree, a.treeH = 0, 0
			a.X, a.Y = a.treeFX, a.treeFY
			w.landFrom(a, h*0.8)
		}
	}
}

// climbLift: how high up a tree someone is.
func (a *Actor) climbLift() float64 {
	if a.InTree == 0 {
		return 0
	}
	return a.treeH
}
