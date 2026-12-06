package game

import "testing"

// A bow fires real arrows: they fly, strike, are used up, and some can be
// picked up again; no arrows, no shot.
func TestArchery(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	x, y := tileCenter(60, 45)
	w.Teleport(p, w.Over, x, y)
	p.Inv.Add(IBow, 1)
	p.P.Weapon = IBow
	wp := w.weaponOf(p)
	if !wp.Ranged {
		t.Fatal("the bow isn't ranged")
	}
	if msg := w.loose(p, wp, 1); msg == "" {
		t.Fatal("loosed with no arrows")
	}
	p.Inv.Add(IArrow, 10)
	wolf := w.SpawnWolf(w.Over, p.X+5*TS, p.Y, false, false, false)
	hp := wolf.HP
	p.AimX, p.AimY = 1, 0
	w.loose(p, wp, 1)
	if p.Inv.Count(IArrow) != 9 {
		t.Fatal("the arrow wasn't used")
	}
	for i := 0; i < 120 && len(w.Arrows) > 0; i++ {
		w.Step(tick)
	}
	if wolf.HP >= hp && !wolf.Removed {
		t.Fatal("the arrow never struck the wolf")
	}
	// at nothing: they fall at the end of their flight, some whole
	wolf.Removed = true
	p.AimX, p.AimY = 0, 1
	for i := 0; i < 9; i++ {
		w.loose(p, wp, 1)
		for j := 0; j < 200 && len(w.Arrows) > 0; j++ {
			w.Step(tick)
		}
	}
	lying := 0
	for _, o := range w.Over.Objects {
		if o.Kind == OItem && ItemID(o.Var) == IArrow && !o.Hidden {
			lying += o.Stage
		}
	}
	if lying == 0 || lying >= 9 {
		t.Fatalf("%d of 9 arrows lie whole afterwards", lying)
	}
	// handling: big weapons slow you, a dagger doesn't, drawing a bow does
	if moveFactor(Items[IGreatsword].Weapon, false) >= 1 || moveFactor(Items[IDagger].Weapon, false) <= 1 || moveFactor(wp, true) > 0.6 {
		t.Fatal("weapons all handle the same")
	}
}

// People know when to stop: a villager fighting you yields when badly hurt,
// and striking them after is cruelty the village sees; hurt by a beast,
// they back off.
func TestCombatSelfPreservation(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	var v *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleFarmer && !a.NPC.Dead {
			v = a
			break
		}
	}
	w.Teleport(p, v.Map, v.X+20, v.Y)
	v.HP = v.MaxHP * 0.2
	if steps := w.selfPreservation(v, p); steps == nil || v.NPC.yielded <= w.Clock {
		t.Fatal("badly hurt, they fought on against you")
	}
	var witness *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a != v && !a.NPC.Dead && !a.Sleeping {
			witness = a
			break
		}
	}
	w.Teleport(witness, v.Map, v.X-30, v.Y)
	before := witness.NPC.R(p.ID).Aff
	w.Damage(p, v, 1, 1, 0, 10, false)
	if witness.NPC.R(p.ID).Aff >= before-10 {
		t.Fatal("striking someone who'd yielded went unremarked")
	}
	// a beast: they back off rather than die
	wolf := w.SpawnWolf(v.Map, v.X+40, v.Y, false, false, false)
	v.HP = v.MaxHP * 0.25
	if steps := w.selfPreservation(v, wolf); steps == nil {
		t.Fatal("badly hurt by a wolf, they fought on")
	}
	v.HP = v.MaxHP
	if steps := w.selfPreservation(v, wolf); steps != nil {
		t.Fatal("unhurt, they ran")
	}
}
