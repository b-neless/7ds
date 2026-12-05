package game

import "testing"

// Someone whose plan keeps failing (a place they can't reach) stops and
// thinks instead of retrying every tick.
func TestNoTightFailLoops(t *testing.T) {
	w := newTestWorld(t)
	var a *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && !isChild(x) {
			a = x
			break
		}
	}
	w.StandUp(a)
	a.Sleeping = false
	// a goal in solid rock, again and again
	bad := func() *Activity {
		return newAct(ActStroll, "walking into a wall", goTo(w.Over, -500, -500))
	}
	n := a.NPC
	// a few quick failures (a seat taken, say) are normal: they just retry
	for i := 0; i < 5; i++ {
		w.SetActivity(a, bad())
		n.Act.Failed = true
		w.updateNPC(a, tick)
		if n.Act != nil && n.Act.Label == "at a loss" {
			t.Fatal("gave up after a few quick failures")
		}
	}
	// but failing at the same thing for half an hour, they stop and think
	paused := false
	for i := 0; i < 40 && !paused; i++ {
		w.Clock++
		w.SetActivity(a, bad())
		n.Act.Failed = true
		w.updateNPC(a, tick)
		paused = n.Act != nil && n.Act.Label == "at a loss"
	}
	if !paused {
		t.Fatal("half an hour of failing and they keep trying")
	}
}
