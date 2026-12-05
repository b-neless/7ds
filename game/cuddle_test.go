package game

import (
	"strings"
	"testing"
)

// Your own trusting cat comes up into your arms; a stray claws and bolts;
// a wild rabbit kicks free and a hedgehog curls up; with your arms full
// you can't fight, cast, jump or climb, and you walk slower; set down,
// they carry on. A child you don't know won't be lifted, but will with a
// trusting parent by; carried off out of their parents' sight they come
// after you, and further, it's a child taken. A familiar carrier comforts
// a tired child to sleep. Parents carry their babies about.
func TestPickingUpLittleOnes(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	m := w.Over
	x, y := w.openMeadow(60, 40, 12, 6)
	px, py := tileCenter(x+3, y+3)
	w.Teleport(p, m, px, py)
	p.Dir = DirRight
	ahead := func(a *Actor) {
		a.Map, a.X, a.Y = m, p.X+16, p.Y
	}
	cat := w.SpawnPet(m, p.X+16, p.Y, PetCat, 0)
	cat.Pet.Owner, cat.Pet.Trust = p.ID, 60
	if w.littleAhead(p) != cat {
		t.Fatal("the cat isn't within reach")
	}
	if msg := w.LiftLittle(p, cat); p.CarryingActor != cat || !strings.Contains(msg, "settles") {
		t.Fatalf("your own cat: %q", msg)
	}
	if !strings.Contains(w.Jump(p, false), "arms") || !strings.Contains(w.ClimbTree(p, &Object{}), "arms") {
		t.Fatal("jumped or climbed with a cat in your arms")
	}
	if s := w.carrySpeed(p); s >= 1 || s < 0.85 {
		t.Fatalf("carrying a cat at %.2f pace", s)
	}
	w.SetDownLittle(p)
	if p.CarryingActor != nil || cat.CarriedBy != nil || cat.Cuddled {
		t.Fatal("couldn't set the cat down")
	}
	// a stray
	stray := w.SpawnPet(m, p.X+16, p.Y, PetCat, 1)
	cat.X += 6 * TS
	hp := p.HP
	if msg := w.LiftLittle(p, stray); p.CarryingActor != nil || p.HP >= hp || !strings.Contains(msg, "claws") {
		t.Fatalf("a stray cat: %q", msg)
	}
	stray.Removed = true
	// wild things
	rab := w.SpawnWild(m, p.X+16, p.Y, WildRabbit)
	if msg := w.LiftLittle(p, rab); p.CarryingActor != nil || !strings.Contains(msg, "kicks") {
		t.Fatalf("a wild rabbit: %q", msg)
	}
	rab.Removed = true
	hog := w.SpawnWild(m, p.X+16, p.Y, WildHedgehog)
	if msg := w.LiftLittle(p, hog); p.CarryingActor != hog || !strings.Contains(msg, "prickly") {
		t.Fatalf("a hedgehog: %q", msg)
	}
	w.SetDownLittle(p)
	hog.Removed = true
	// children: a baby born to two villagers
	var mother, father *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Spouse != 0 && a.NPC.Pron == "she" && w.AgeOf(a) < 45 {
			mother = a
			father = w.actorByID(a.NPC.Spouse)
			break
		}
	}
	if mother == nil || father == nil {
		t.Skip("no couple")
	}
	baby := w.Birth(mother, father)
	if baby == nil || !w.littleOne(baby) {
		t.Fatal("a newborn can't be lifted")
	}
	// far from her parents and a stranger to her: no
	w.Teleport(mother, m, p.X+40*TS, p.Y)
	w.Teleport(father, m, p.X+40*TS, p.Y+TS)
	ahead(baby)
	if msg := w.LiftLittle(p, baby); p.CarryingActor != nil || !strings.Contains(msg, "shrinks") {
		t.Fatalf("lifted a stranger's baby: %q", msg)
	}
	// her mother by, and trusting you
	w.Teleport(mother, m, p.X-2*TS, p.Y)
	mother.Sleeping = false
	mr := mother.NPC.R(p.ID)
	mr.Aff, mr.Fam = 50, 40
	w.LiftLittle(p, baby)
	if p.CarryingActor != baby {
		t.Fatal("the mother's leave and still not lifted")
	}
	// comfort: a familiar carrier, a tired baby
	baby.NPC.R(p.ID).Fam = 60
	baby.NPC.Needs[NEnergy] = 20
	w.cuddleTick()
	if !baby.Sleeping {
		t.Fatal("a tired baby didn't doze off in familiar arms")
	}
	// carried off
	baby.NPC.R(p.ID).Fam = 0
	w.Teleport(mother, m, p.X-20*TS, p.Y)
	w.Teleport(father, m, p.X-21*TS, p.Y)
	w.cuddleTick()
	if baby.NPC.taken != 1 {
		t.Fatalf("parents twenty steps off didn't come after you (%d)", baby.NPC.taken)
	}
	aff := mother.NPC.R(p.ID).Aff
	w.Teleport(mother, m, p.X-40*TS, p.Y)
	w.Teleport(father, m, p.X-41*TS, p.Y)
	w.cuddleTick()
	if baby.NPC.taken != 2 || mother.NPC.R(p.ID).Aff >= aff {
		t.Fatal("carried off forty steps and no alarm")
	}
	w.SetDownLittle(p)
	// parents carry their own babies
	w.Teleport(mother, m, baby.X+TS, baby.Y)
	mother.Sleeping, mother.NPC.Act = false, nil
	father.CarryingActor = nil
	w.cuddleTick()
	if baby.CarriedBy != mother && baby.CarriedBy != father {
		t.Fatal("the baby's mother left her lying there")
	}
	_ = cat
}
