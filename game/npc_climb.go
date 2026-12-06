package game

import (
	"fmt"
)

// Villagers climb trees of their own accord (WORLD §94): children at play
// on a dry day go up a grown tree near where they are, sit in the branches
// a while calling down what they can see, and climb back down; now and
// then one loses their footing at the start and drops back to the grass,
// unhurt, and tries another day. Up a tree they're really up it: drawn in
// the branches, seen from there, and brought down with it if it's felled.

// nearClimbable: a grown tree near someone, the nearest first.
func (w *World) nearClimbable(a *Actor, reach float64) *Object {
	var best *Object
	bd := reach * TS
	for _, o := range a.Map.Objects {
		if o.Kind != OTree {
			continue
		}
		if _, ok := climbable(o); !ok {
			continue
		}
		if d := dist(a.X, a.Y, o.X, o.Y); d < bd {
			bx, by := o.TX, o.TY+1
			if a.Map.Walkable(bx, by) {
				best, bd = o, d
			}
		}
	}
	return best
}

// npcClimb: up into the tree (no dice: a child's footing is from the
// child and the day).
func (w *World) npcClimb(a *Actor, t *Object) bool {
	h, ok := climbable(t)
	if !ok || a.InTree != 0 || a.Riding != nil {
		return false
	}
	sure := 0.75 + 0.2*a.NPC.Tr.Brave
	if w.Weather.Rain > 0.3 {
		sure -= 0.25
	}
	if hash01(fmt.Sprintf("climb%d:%d", a.ID, w.dayIndex())) > sure {
		a.Say(pickAmb(w, "Whoops!", "Nearly had it.", "Oof."), 2)
		return false // slipped at the first branch, and down on the grass
	}
	a.InTree, a.treeH = t.ID, h*0.8
	a.treeFX, a.treeFY = a.X, a.Y
	_, _, rad, _ := treeCrown(t)
	a.X, a.Y = t.X, t.Y+rad+4
	a.HasGoal = false
	return true
}

// planClimbTree: a child goes up a tree for a while.
func (w *World) planClimbTree(a *Actor) *Activity {
	if a.Map != w.Over || w.Weather.Rain > 0.2 || w.Season() == 3 || w.IsNight() {
		return nil
	}
	if age := w.AgeOf(a); age < 7 {
		return nil
	}
	t := w.nearClimbable(a, 15)
	if t == nil {
		return nil
	}
	up := false
	bx, by := tileCenter(t.TX, t.TY+1)
	act := newAct(ActPlay, "up a tree",
		goTo(w.Over, bx, by),
		fxS(func(w *World, a *Actor) bool {
			up = w.npcClimb(a, t)
			return true
		}),
		useTick(AnIdle, HNone, 10+20*hash01(fmt.Sprintf("perch%d", a.ID)), func(w *World, a *Actor, dm float64) {
			if !up {
				return
			}
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.08) {
				a.Say(pickAmb(w, "I can see the whole valley from up here!", "I can see the chapel roof!", "Bet you can't climb this high!", "There's a nest up here!"), 2.5)
			}
		}, nil),
		fxS(func(w *World, a *Actor) bool {
			if a.InTree != 0 {
				a.InTree, a.treeH = 0, 0
				a.X, a.Y = a.treeFX, a.treeFY
			}
			return true
		}))
	act.Interruptible = true
	return act
}

// climbingDown: anyone interrupted up a tree climbs down first.
func (w *World) climbingDown(a *Actor) {
	if a.NPC != nil && a.InTree != 0 && (a.NPC.Act == nil || a.NPC.Act.Label != "up a tree") {
		a.InTree, a.treeH = 0, 0
		a.X, a.Y = a.treeFX, a.treeFY
	}
}
