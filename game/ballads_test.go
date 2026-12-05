package game

import (
	"strings"
	"testing"
)

func TestBalladsAboutYou(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	lark := w.ByName["Lark"]
	lark.BubbleT = 0
	// nobody's heard of you yet: only the old songs
	for i := 0; i < 20; i++ {
		lark.BubbleT = 0
		if w.bardSings(lark) {
			t.Fatal("a ballad about a nobody")
		}
	}
	// make a name: kills, an oath, a house
	p.P.Kills, p.P.Rank = 12, 1
	w.AddFame(15)
	tav := w.BuildingByKind(BTavern)
	x, y := tav.Center()
	w.Teleport(p, tav.Map, x, y)
	w.Teleport(lark, tav.Map, x+30, y)
	sang := false
	for i := 0; i < 40 && !sang; i++ {
		lark.BubbleT = 0
		sang = w.bardSings(lark)
	}
	if !sang || !strings.Contains(lark.Bubble, firstName(p.Name)) {
		t.Fatalf("no ballad: %q", lark.Bubble)
	}
	if p.P.BalladDay == 0 {
		t.Fatal("you didn't notice your own ballad")
	}
	if strings.ContainsRune(lark.Bubble, '?') {
		t.Fatalf("a glyph is missing: %q", lark.Bubble)
	}
}
