package game

import (
	"math"
	"strings"
	"testing"
)

// Keepsakes (BIRTH §185): a toy a parent gives for a birthday is kept as a
// keepsake, who gave it and when; let go of, it's remembered as let go.
func TestKeepsakes(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 5)
	p.P.BornAt = (math.Floor(w.absMinute()/1440) - 5*DaysPerYear) * 1440 // (controlled: today's the fifth birthday)
	par := w.actorByID(p.P.Parents[0])
	par.Inv.Add(ISpinTop, 1)
	w.playerBirthday()
	if p.Inv.Count(ISpinTop) == 0 {
		t.Skip("no gift this birthday")
	}
	ks := p.P.Treasured[ISpinTop]
	if !strings.Contains(ks, firstName(par.Name)) || !strings.Contains(ks, "birthday") {
		t.Fatalf("the birthday gift isn't a keepsake: %q", ks)
	}
	p.Inv.Take(ISpinTop, p.Inv.Count(ISpinTop))
	w.keepsakesDay()
	last := w.devOf(p).Memories[len(w.devOf(p).Memories)-1]
	if !strings.Contains(last.Text, "let go of the spinning top") || p.P.Treasured[ISpinTop] != "" {
		t.Fatalf("letting it go isn't remembered: %q", last.Text)
	}
}
