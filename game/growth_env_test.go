package game

import "testing"

// Growing as a childhood makes you (BIRTH §29): the same chores make a
// well-fed, well child stronger than one kept short of food, or ill.
func TestGrowingAsAChildhoodMakesYou(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 8)
	c := w.ensureCare(p)
	grow := func() float64 {
		v0 := p.P.Vigor
		for i := 0; i < 20; i++ {
			w.childGrowth(p, "water")
		}
		return p.P.Vigor - v0
	}
	c.Thrive = 1
	p.P.Sick = nil
	well := grow()
	c.Thrive = 0.2
	hungry := grow()
	c.Thrive = 1
	p.P.Sick = &Illness{}
	ill := grow()
	p.P.Sick = nil
	if well <= 0 || hungry >= well || ill >= well {
		t.Fatalf("growth: well %.2f, kept short %.2f, ill %.2f", well, hungry, ill)
	}
}
