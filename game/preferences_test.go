package game

import (
	"strings"
	"testing"
)

// Developing preferences (BIRTH §111): what a child does grows into what
// they love: a child who feeds and holds animals day after day comes of
// age wanting a life with animals.
func TestAChildWhoLovesAnimals(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 8)
	for i := 0; i < 12; i++ {
		w.hobby("animals", 1)
	}
	w.hobby("play", 3)
	w.hobby("books", 2)
	w.playerComeOfAge()
	if p.P.Ambition != "animals" || !strings.Contains(hopeWords[p.P.Ambition], "animals") {
		t.Fatalf("a child who loved animals wants %q", p.P.Ambition)
	}
}
