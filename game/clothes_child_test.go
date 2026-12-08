package game

import (
	"math"
	"strings"
	"testing"
)

// A young child's clothes are chosen for them (BIRTH §30): on a birthday
// under ten a parent makes something new to wear, in a colour of their
// people's cloth, seen and remembered; from ten, nothing's chosen for you.
func TestAYoungChildsClothes(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 4)
	p.P.BornAt = (math.Floor(w.absMinute()/1440) - 4*DaysPerYear) * 1440 // (controlled: today's the fourth birthday)
	before := p.P.Look.C1
	w.playerBirthday()
	if p.P.Look.C1 == before {
		t.Fatal("no new clothes for the birthday")
	}
	got := false
	for _, m := range w.devOf(p).Memories {
		got = got || strings.Contains(m.Text, "for my birthday, made by")
	}
	if !got {
		t.Fatal("the new clothes aren't remembered")
	}
	c := p.P.Look.C1
	w.newClothesFor(p, 11)
	if p.P.Look.C1 != c {
		t.Fatal("clothes chosen for a child of eleven")
	}
}
