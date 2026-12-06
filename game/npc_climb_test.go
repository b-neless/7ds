package game

import "testing"

// Children climb trees at play: up into the branches of a grown tree
// near them, a while up there, and down again; called away, they come
// down first.
func TestChildrenClimbTrees(t *testing.T) {
	w := newTestWorld(t)
	for w.Season() == 3 {
		w.Clock += 1440
	}
	w.Clock = float64(w.dayIndex())*1440 + 11*60
	w.Weather.Kind, w.Weather.Rain = WClear, 0
	var kid *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && isChild(a) && w.AgeOf(a) >= 7 && !a.Removed {
			kid = a
			break
		}
	}
	if kid == nil {
		t.Skip("no child of seven or more")
	}
	var tree *Object
	for _, o := range w.Over.Objects {
		if _, ok := climbable(o); ok && w.Over.Walkable(o.TX, o.TY+1) {
			tree = o
			break
		}
	}
	if tree == nil {
		t.Skip("no climbable tree")
	}
	kid.Sleeping, kid.Seat = false, nil
	w.Teleport(kid, w.Over, tree.X+2*TS, tree.Y+TS)
	kid.NPC.Tr.Brave = 1 // sure-footed
	var act *Activity
	for i := 0; i < 5 && act == nil; i++ {
		act = w.planClimbTree(kid)
	}
	if act == nil {
		t.Fatal("no tree to climb")
	}
	kid.NPC.Act = act
	w.SetActivity(kid, act)
	up := false
	for i := 0; i < 60*20 && !up; i++ {
		w.Step(1.0 / 60)
		up = kid.InTree != 0
	}
	if !up || kid.climbLift() <= 0 {
		t.Fatal("never got up the tree")
	}
	// called away: down first
	kid.NPC.Act = nil
	w.Step(1.0 / 60)
	if kid.InTree != 0 {
		t.Fatal("walked off still up the tree")
	}
}
