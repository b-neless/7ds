package game

import "testing"

// fearScene: one deer (or rabbit) out in the open, nobody else about, the
// player a long way off; still air, so nothing's smelt.
func fearScene(t *testing.T, kind WildKind) (*World, *Actor) {
	t.Helper()
	w := newTestWorld(t)
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Wind = 0
	var an *Actor
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == kind && a.Map == w.Over && !a.Wild.Under && an == nil {
			an = a
		}
	}
	if an == nil {
		t.Skip("none about")
	}
	// everyone and everything else out of the way
	for _, a := range w.Actors {
		if a != an && a != w.Player && a.Map == an.Map && dist(a.X, a.Y, an.X, an.Y) < 30*TS {
			a.X += 60 * TS // well away
		}
	}
	an.Wild.Wary, an.Wild.Mood, an.Wild.Watch = 0, wsRelaxed, nil
	an.Wild.fleeT = 0
	w.Teleport(w.Player, an.Map, an.X-20*TS, an.Y)
	return w, an
}

// walkTo: the player walking (or running, or creeping) at a pace toward a
// point, a tick at a time, until something's true or they get there.
func walkTo(w *World, x float64, speed float64, run, sneak bool, until func() bool) {
	p := w.Player
	p.P.Sneaking = sneak
	for i := 0; i < 4000 && p.X < x; i++ {
		p.X += speed * tick
		p.Moving = true
		p.Anim = AnWalk
		if run {
			p.Anim = AnRun
		}
		w.updateWildlife(tick)
		if until() {
			break
		}
	}
	p.Moving, p.P.Sneaking = false, false
}

// An animal sees you coming before it runs: first it stops and watches,
// head up, turned your way; only if you keep coming does it go (FIXES
// §71-73).
func TestAnimalsWatchBeforeTheyRun(t *testing.T) {
	w, deer := fearScene(t, WildDeer)
	p := w.Player
	var alertAt, fleeAt float64
	walkTo(w, deer.X, 60, false, false, func() bool {
		d := dist(p.X, p.Y, deer.X, deer.Y)
		if alertAt == 0 && deer.Wild.Mood == wsAlert {
			alertAt = d
			if deer.Wild.Watch != p {
				t.Fatal("alert, but not watching you")
			}
			if (p.X < deer.X) != (deer.Dir == DirLeft) {
				t.Fatal("watching you, but facing away")
			}
			if wildFrame(deer).H <= wildFrame(&Actor{Wild: &Wildlife{Kind: WildDeer}, Dir: deer.Dir}).H {
				t.Fatal("watching you, but its head isn't up")
			}
		}
		if deer.Wild.Mood == wsFlee {
			fleeAt = d
			return true
		}
		return false
	})
	if alertAt == 0 || fleeAt == 0 {
		t.Fatalf("the deer never noticed (alert %v, fled %v)", alertAt, fleeAt)
	}
	if alertAt < fleeAt+20 {
		t.Fatalf("it ran the moment it saw you: alert at %.0f, fled at %.0f", alertAt, fleeAt)
	}
	// stop where you are, out of its flight distance: it settles again
	w2, deer2 := fearScene(t, WildDeer)
	p2 := w2.Player
	walkTo(w2, deer2.X, 60, false, false, func() bool { return deer2.Wild.Mood == wsAlert })
	for i := 0; i < 60*30; i++ {
		w2.updateWildlife(tick)
	}
	if deer2.Wild.Mood == wsFlee {
		t.Fatal("it ran from someone standing still a way off")
	}
	_ = p2
}

// Running at an animal puts it up from much further off than walking;
// creeping gets you nearer (FIXES §74).
func TestRunningScaresThemSooner(t *testing.T) {
	fled := func(run, sneak bool, speed float64) float64 {
		w, deer := fearScene(t, WildDeer)
		p := w.Player
		at := 0.0
		walkTo(w, deer.X, speed, run, sneak, func() bool {
			if deer.Wild.Mood == wsFlee {
				at = dist(p.X, p.Y, deer.X, deer.Y)
				return true
			}
			return false
		})
		return at
	}
	walk, run, creep := fled(false, false, 60), fled(true, false, 120), fled(false, true, 25)
	if !(run > walk*1.2) {
		t.Fatalf("running put it up at %.0f, walking at %.0f", run, walk)
	}
	if !(creep < walk*0.8) {
		t.Fatalf("creeping got you to %.0f, walking %.0f", creep, walk)
	}
}

// The villagers frighten animals as you do: a woman walking across the
// meadow puts the rabbits up (FIXES §75).
func TestOthersScareThemToo(t *testing.T) {
	w, rabbit := fearScene(t, WildRabbit)
	var npc *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && a.Sheet != nil {
			npc = a
			break
		}
	}
	if npc == nil {
		t.Skip("nobody")
	}
	npc.Map = rabbit.Map
	npc.X, npc.Y = rabbit.X-12*TS, rabbit.Y
	for i := 0; i < 4000 && rabbit.Wild.Mood != wsFlee && !rabbit.Wild.Under; i++ {
		npc.X += 50 * tick
		npc.Moving = true
		w.updateWildlife(tick)
		if npc.X > rabbit.X+TS {
			break
		}
	}
	if rabbit.Wild.Mood != wsFlee && !rabbit.Wild.Under {
		t.Fatal("the rabbit let someone walk straight up to it")
	}
	if rabbit.Wild.Watch == w.Player {
		t.Fatal("it ran from the player, a long way off")
	}
}

// An animal grows used to someone who's about and leaves it be: they get
// nearer before it goes; and one that's been chased is warier (FIXES §77-78).
func TestAnimalsGetUsedToYou(t *testing.T) {
	w, deer := fearScene(t, WildDeer)
	p := w.Player
	sp := &wildSpeciesList[WildDeer]
	if w.wildRec(deer) == nil {
		t.Skip("a deer with no record")
	}
	before := w.wildReach(deer, p, sp)
	for i := 0; i < 400; i++ {
		w.wildGrowUsed(deer, p, 0.0015*3)
	}
	after := w.wildReach(deer, p, sp)
	if !(after < before*0.8) {
		t.Fatalf("used to you: flight distance %.0f, was %.0f", after, before)
	}
	// a stranger's no nearer for it
	var other *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead {
			other = a
			break
		}
	}
	if other != nil && w.wildReach(deer, other, sp) < before*0.95 {
		t.Fatal("used to you made it used to everybody")
	}
	deer.Wild.Wary = 1
	if w.wildReach(deer, p, sp) <= after {
		t.Fatal("chased, it's no warier")
	}
}
