package game

import (
	"strings"
	"testing"
)

// Riding with a little one (BIRTH §153): a small child up in front of you,
// the same child the whole way; only in a saddle, on a sound animal, and on
// a small one only if her bags aren't full too; slower, tiring her sooner,
// never at a gallop; a fright and you slide down holding them rather than
// being thrown; set down, you get down together; still in your arms after a
// load.
func TestRidingWithALittleOne(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	x, y := w.openMeadow(60, 40, 10, 4)
	cx, cy := tileCenter(x+2, y+2)
	w.Teleport(p, w.Over, cx, cy)
	horse := buyMount(t, w, mHorse)
	var mother, father *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Spouse != 0 && a.NPC.Pron == "she" && w.AgeOf(a) < 45 {
			mother, father = a, w.actorByID(a.NPC.Spouse)
			break
		}
	}
	if mother == nil || father == nil {
		t.Skip("no couple")
	}
	child := w.Birth(mother, father)
	if child == nil {
		t.Fatal("no child")
	}
	child.NPC.Born -= 3 * DaysPerYear // three years old
	w.Teleport(mother, w.Over, p.X-2*TS, p.Y)
	mother.Sleeping = false
	mr := mother.NPC.R(p.ID)
	mr.Aff, mr.Fam = 50, 40
	w.Teleport(child, w.Over, p.X+14, p.Y)
	p.Dir = DirRight
	if msg := w.LiftLittle(p, child); p.CarryingActor != child {
		t.Fatalf("not lifted: %q", msg)
	}
	speed := func(run bool) float64 {
		w.Teleport(horse, w.Over, p.X, p.Y)
		was := p.Riding
		p.Riding = horse
		v := w.mountPace(p, run)
		p.Riding = was
		return v
	}
	held := speed(true)
	// bareback: no
	horse.Horse.Saddle = false
	if msg := w.Mount(p, horse); p.Riding != nil || !strings.Contains(msg, "bareback") {
		t.Fatalf("bareback with a child: %q", msg)
	}
	horse.Horse.Saddle = true
	// lame: no
	horse.Horse.Lame = 2
	if msg := w.Mount(p, horse); p.Riding != nil || !strings.Contains(msg, "lame") {
		t.Fatalf("a lame horse and a child: %q", msg)
	}
	horse.Horse.Lame = 0
	// up, the same child in your arms
	if msg := w.Mount(p, horse); p.Riding != horse || p.CarryingActor != child || child.CarriedBy != p {
		t.Fatalf("not up with the child: %q", msg)
	}
	// no gallop, and a little slower than alone
	if walk := w.mountPace(p, false); held > walk+1e-9 {
		t.Fatalf("galloped with a child: %.2f against a walk of %.2f", held, walk)
	}
	tire := func() float64 {
		horse.Horse.Tire = 0
		p.Moving = true
		for i := 0; i < 60; i++ {
			w.mountTick(p, 1, false)
		}
		p.Moving = false
		return horse.Horse.Tire
	}
	withChild := tire()
	p.CarryingActor, child.CarriedBy = nil, nil
	alone := tire()
	aloneRun := w.mountPace(p, true)
	p.CarryingActor, child.CarriedBy = child, p
	if withChild <= alone || aloneRun <= held {
		t.Fatalf("a child's weight: tiring %.4f against %.4f, gallop %.2f against %.2f", withChild, alone, aloneRun, held)
	}
	// still in your arms after a save and load, still in the saddle
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	child = w.actorByID(child.ID)
	horse = p.Riding
	if horse == nil || p.CarryingActor != child || child.CarriedBy != p || !child.Cuddled {
		t.Fatal("the child or the saddle lost in a load")
	}
	// a wolf: you slide down holding them, not thrown
	hp := p.HP
	wolf := w.SpawnWolf(w.Over, p.X+3*TS, p.Y, false, false, false)
	horse.Horse.Bond = 0
	for i := 0; i < 2000 && p.Riding != nil; i++ {
		w.mountTick(p, 0.1, false)
	}
	wolf.Removed = true
	if p.Riding != nil {
		t.Fatal("the horse never shied")
	}
	if p.CarryingActor != child || p.HP < hp {
		t.Fatalf("thrown with a child: holding %v, %.0f of %.0f health", p.CarryingActor != nil, p.HP, hp)
	}
	// up again, then set down: you get down together, never dropped from the saddle
	horse.Horse.Tire, horse.Horse.Bond = 0, 80
	w.Teleport(horse, w.Over, p.X, p.Y)
	if msg := w.Mount(p, horse); p.Riding != horse {
		t.Fatalf("not up again: %q", msg)
	}
	if msg := w.LiftLittle(p, child); !strings.Contains(msg, "saddle") && msg != "" {
		t.Fatalf("lifting from the saddle: %q", msg)
	}
	w.Dismount(p)
	w.SetDownLittle(p)
	if p.CarryingActor != nil || child.CarriedBy != nil {
		t.Fatal("not set down")
	}
	// a little one can't be lifted from the saddle
	if msg := w.Mount(p, horse); p.Riding != horse {
		t.Fatalf("not up alone: %q", msg)
	}
	w.Teleport(child, w.Over, p.X+14, p.Y)
	if msg := w.LiftLittle(p, child); p.CarryingActor != nil || !strings.Contains(msg, "saddle") {
		t.Fatalf("lifted a child from the saddle: %q", msg)
	}
}

// Riding two up (THE HUMAN EXPERIENCE §96–98): offered on foot with your
// horse by you; a stranger says no, a friend yes; a pony takes no grown
// passenger; a child only with their parent's leave, and then no gallop;
// the passenger sits behind you, slows and tires her, survives a load, is
// let down with thanks, asks to get down after a few hours; a fright
// throws a grown passenger with you, but a child slides down with you.
func TestRidingTwoUp(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	x, y := w.openMeadow(60, 40, 10, 4)
	cx, cy := tileCenter(x+2, y+2)
	w.Teleport(p, w.Over, cx, cy)
	horse := buyMount(t, w, mHorse)
	pony := buyMount(t, w, mPony)
	w.Teleport(pony, w.Over, p.X+40*TS, p.Y)
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !isChild(a) && !a.Removed && !a.NPC.Dead && a.Name != "Gil Barrow" && w.AgeOf(a) < 60 {
			friend = a
			break
		}
	}
	if friend == nil {
		t.Fatal("nobody grown in the valley")
	}
	near := func(a *Actor) {
		w.Teleport(a, w.Over, p.X+16, p.Y)
		a.Sleeping, a.NPC.Act = false, nil
	}
	near(friend)
	w.Teleport(horse, w.Over, p.X-10, p.Y)
	r := friend.NPC.R(p.ID)
	r.Aff, r.Fam = 0, 0
	if msg := w.OfferRide(p, friend); p.Riding != nil || !strings.Contains(msg, "walk") {
		t.Fatalf("a stranger took a ride: %q", msg)
	}
	r.Aff, r.Fam = 50, 50
	if len(w.rideOptions(friend)) != 1 {
		t.Fatal("no offer of a ride on the talk wheel")
	}
	alone := func(run bool) float64 {
		was := p.Pillion
		p.Pillion = nil
		p.Riding = horse
		v := w.mountPace(p, run)
		p.Riding, p.Pillion = nil, was
		return v
	}
	soloRun, soloWalk := alone(true), alone(false)
	if msg := w.OfferRide(p, friend); p.Riding != horse || p.Pillion != friend || friend.Behind != p {
		t.Fatalf("no ride: %q", msg)
	}
	w.pillionTick(0.1)
	if friend.Map != p.Map || dist(friend.X, friend.Y, p.X, p.Y) > 8 || dist(friend.X, friend.Y, p.X, p.Y) < 3 {
		t.Fatalf("the passenger isn't sat behind you: %.1f away", dist(friend.X, friend.Y, p.X, p.Y))
	}
	if mountUnder(friend) != horse {
		t.Fatal("the passenger isn't drawn on the horse")
	}
	two := w.mountPace(p, true)
	if two >= soloRun || two <= soloWalk {
		t.Fatalf("two up: %.2f, alone galloping %.2f, walking %.2f", two, soloRun, soloWalk)
	}
	// through a save and load
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	friend = w.actorByID(friend.ID)
	for _, a := range w.Actors {
		if a.Horse != nil && a.Horse.Owner == p.ID && a.Horse.Kind == mPony {
			pony = a // horses come back as themselves, not by ID
		}
	}
	horse = p.Riding
	if horse == nil || p.Pillion != friend || friend.Behind != p {
		t.Fatal("the passenger lost in a load")
	}
	// let down with thanks, after a fair ride
	friend.behindT = 30
	aff := friend.NPC.R(p.ID).Aff
	w.LetDown(p, false)
	if friend.Behind != nil || p.Pillion != nil || friend.NPC.R(p.ID).Aff <= aff || p.Riding != horse {
		t.Fatal("not let down, or no thanks")
	}
	// a few hours up behind you: they ask, and get down at the next stop
	w.Dismount(p)
	w.Teleport(horse, w.Over, p.X-10, p.Y)
	near(friend)
	w.OfferRide(p, friend)
	p.Moving = true
	for i := 0; i < 200 && !friend.behindAsk; i++ {
		w.pillionTick(1)
	}
	if !friend.behindAsk || friend.Behind == nil {
		t.Fatal("never asked to get down, or got down mid-ride")
	}
	p.Moving = false
	w.pillionTick(1)
	if friend.Behind != nil {
		t.Fatal("didn't get down at the stop")
	}
	// a fright: a grown passenger is thrown with you
	w.Dismount(p)
	w.Teleport(horse, w.Over, p.X-10, p.Y)
	near(friend)
	w.OfferRide(p, friend)
	horse.Horse.Bond, horse.Horse.Tire = 0, 0
	hp := friend.HP
	wolf := w.SpawnWolf(w.Over, p.X+3*TS, p.Y, false, false, false)
	for i := 0; i < 4000 && p.Riding != nil; i++ {
		w.mountTick(p, 0.1, false)
	}
	if p.Riding != nil || friend.Behind != nil || friend.HP >= hp {
		t.Fatalf("a grown passenger in a fright: still up %v, %.0f of %.0f", friend.Behind != nil, friend.HP, hp)
	}
	wolf.Removed = true
	// a pony takes no grown passenger
	w.Teleport(pony, w.Over, p.X-10, p.Y)
	w.Teleport(horse, w.Over, p.X+40*TS, p.Y)
	near(friend)
	if msg := w.OfferRide(p, friend); p.Riding != nil || !strings.Contains(msg, "two grown") {
		t.Fatalf("two grown people on a pony: %q", msg)
	}
	// a child: only with their parent's leave, and then no gallop
	var kid *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && isChild(a) && !w.littleOne(a) && !a.Removed && len(w.parentsOf(a)) > 0 {
			kid = a
			break
		}
	}
	if kid == nil {
		t.Skip("no child old enough to ride behind")
	}
	for _, pa := range w.parentsOf(kid) {
		w.Teleport(pa, w.Over, p.X+60*TS, p.Y)
	}
	near(kid)
	kid.NPC.R(p.ID).Aff, kid.NPC.R(p.ID).Fam = 80, 80
	if msg := w.OfferRide(p, kid); p.Riding != nil || !strings.Contains(msg, "say-so") {
		t.Fatalf("a child rode off without a parent's leave: %q", msg)
	}
	pa := w.parentsOf(kid)[0]
	w.Teleport(pa, w.Over, p.X-2*TS, p.Y)
	pa.Sleeping = false
	pa.NPC.R(p.ID).Aff, pa.NPC.R(p.ID).Fam = 60, 60
	if msg := w.OfferRide(p, kid); p.Pillion != kid {
		t.Fatalf("a child with leave: %q", msg)
	}
	if run, walk := w.mountPace(p, true), w.mountPace(p, false); run > walk+1e-9 {
		t.Fatalf("galloped with a child behind: %.2f", run)
	}
	// a fright with a child behind: you get down together, nobody thrown
	pony.Horse.Bond, pony.Horse.Tire = 0, 0
	kp, myhp := kid.HP, p.HP
	wolf = w.SpawnWolf(w.Over, p.X+3*TS, p.Y, false, false, false)
	for i := 0; i < 4000 && p.Riding != nil; i++ {
		w.mountTick(p, 0.1, false)
	}
	wolf.Removed = true
	if p.Riding != nil || kid.Behind != nil || kid.HP < kp || p.HP < myhp {
		t.Fatalf("a child behind in a fright: up %v, child %.0f/%.0f, you %.0f/%.0f", kid.Behind != nil, kid.HP, kp, p.HP, myhp)
	}
}
