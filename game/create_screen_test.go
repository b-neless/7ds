package game

import "testing"

// The hero creation screen fits the screen (UI): its rows scroll inside
// the panel without running into the help line, every row can be scrolled
// to, and the Begin button is always on screen and starts the game when
// clicked.
func TestCreateScreenFits(t *testing.T) {
	if createRowY+createRows*createRowH > createBeginY {
		t.Fatal("the list runs into the Begin button")
	}
	if _, by, _, bh := beginRect(); by+bh > 10+createPanelH-4 || 10+createPanelH > ScreenH-14 {
		t.Fatal("the Begin button or the panel runs into the help line")
	}
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	m := NewCreateMenu(g)
	for i := range createFields {
		m.sel = i
		m.scrollTo()
		if i < createListLen() && (i < m.top || i >= m.top+createRows) {
			t.Fatalf("%s can't be scrolled to", createFields[i])
		}
	}
	// a click on the Begin button begins
	bx, by, bw, bh := beginRect()
	in := g.In
	in.UsingMouse = true
	in.MouseX, in.MouseY = bx+bw/2, by+bh/2
	in.SetMouse(0, true)
	m.Update(g)
	if g.W == nil || g.W.Player == nil {
		t.Fatal("clicking Begin didn't start the game")
	}
}
