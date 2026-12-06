package game

import "testing"

// How far you can jump depends on your strength and your years as well as
// your breath, your armour, your legs and your practice (WORLD §89).
func TestJumpByStrengthAndAge(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.St = p.MaxSt
	p.P.Age = 25
	p.P.Vigor = 5
	weak, _ := w.jumpReach(p, true)
	p.P.Vigor = 60
	strong, _ := w.jumpReach(p, true)
	if strong <= weak {
		t.Fatalf("strength doesn't help a jump: %.2f vs %.2f", strong, weak)
	}
	p.Inv.Add(IHammerWar, 1)
	p.P.Weapon = IHammerWar
	if laden, _ := w.jumpReach(p, true); laden >= strong {
		t.Fatal("a war hammer in your hands doesn't weigh on a jump")
	}
	p.P.Weapon = INone
	p.P.Age = 72
	old, _ := w.jumpReach(p, true)
	if old >= strong*0.9 {
		t.Fatalf("seventy-two jumps as far as twenty-five: %.2f vs %.2f", old, strong)
	}
	p.P.Age = 9
	child, _ := w.jumpReach(p, true)
	if child >= strong*0.8 {
		t.Fatalf("a child of nine jumps as far as a grown woman: %.2f vs %.2f", child, strong)
	}
}
