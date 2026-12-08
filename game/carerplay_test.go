package game

import (
	"strings"
	"testing"
)

// A carer starts a game (BIRTH §56, §57): holding a baby who's awake and
// fed, now and then they play of their own accord (peekaboo, a toy, a
// clapping song); the baby is comforted, knows them better, comes on; the
// first peekaboo is kept.
func TestACarerPlays(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 0.5)
	cr := p.CarriedBy
	if cr == nil {
		t.Skip("not carried")
	}
	c := w.ensureCare(p)
	fam0 := w.devOf(p).Familiar[cr.ID]
	played := 0
	for i := 0; i < 6000 && w.devOf(p).Seen["peekaboo"] == 0; i++ {
		p.Sleeping, cr.Sleeping = false, false
		c.Crying, c.Hunger, c.Comfort = false, 90, 50
		w.Clock++
		w.carerPlays(p)
		if c.Comfort > 50 {
			played++
		}
	}
	if played == 0 || w.devOf(p).Seen["peekaboo"] == 0 {
		t.Fatalf("no carer ever started a game (%d games)", played)
	}
	if w.devOf(p).Familiar[cr.ID] <= fam0 {
		t.Fatal("playing didn't bring them closer")
	}
	kept := false
	for _, m := range w.devOf(p).Memories {
		kept = kept || strings.Contains(m.Text, "peekaboo")
	}
	if !kept {
		t.Fatal("the first peekaboo isn't kept")
	}
}
