package game

import "testing"

// A whole childhood, end to end (BIRTH §232): born, then the years of a
// childhood lived by the world day by day (the household's days, the
// realm's, lessons for the place's children, deaths and births, unseen),
// and grown: the same person at the age the calendar says, come of age,
// with their family's history behind them.
func TestAWholeChildhood(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	if growScale(p) > 1.2 {
		t.Skip("a slow-growing people's childhood: too many years for a test")
	}
	id, born := p.ID, p.P.BornAt
	mo := p.P.Parents[0]
	if c := p.CarriedBy; c != nil {
		w.DropActor(c)
	}
	w.PassYears(int(adultAge(raceOf(p))) + 1)
	for i := 0; i < 120; i++ {
		g.Update()
		g.UI.reset()
	}
	if w.Player.ID != id || p.P.BornAt != born || p.Removed {
		t.Fatal("not the same life")
	}
	if age := w.ageYears(p); age < adultAge(raceOf(p)) {
		t.Fatalf("only %.1f after the years of a childhood", age)
	}
	if w.isMinor(p) || p.P.Look.Child || w.stageOf(p) < StageAdult {
		t.Fatal("never came of age")
	}
	if p.P.Parents[0] != mo {
		t.Fatal("their mother forgotten")
	}
}
