package game

import (
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// A tool's wear shows on the hotbar (SDV §78): a little bar under its icon,
// full and green when sound, shorter and amber as it blunts, red worn out;
// none on a tool that's never been used; and the slot's line names its
// condition.
func TestToolWearOnTheHotbar(t *testing.T) {
	g := newTestGame(t)
	p := g.W.Player
	pd := p.P
	p.Inv.Add(IAxe, 1)
	pd.Hotbar[0], pd.HotSel = IAxe, 0
	const sw, gap = 24, 2
	hx := ScreenW/2 - (10*(sw+gap)+2*28+8)/2
	yy := ScreenH - 30 - 3 // (the chosen slot stands raised)
	bx, by := hx+3, yy+sw-6
	draw := func() *Img {
		fb := e.NewImage(ScreenW, ScreenH)
		g.drawHUD(fb)
		return fb
	}
	fb := draw()
	if c := fb.At(bx, by); c == e.Hex(0x6ac04a) || c == e.Hex(0xe0a83a) || c == e.Hex(0xd84a3a) {
		t.Fatal("a condition bar on a tool that's never been used")
	}
	if pd.Wear == nil {
		pd.Wear = map[ItemID]float64{}
	}
	pd.Wear[IAxe] = 0.7
	fb = draw()
	if fb.At(bx, by) != e.Hex(0xe0a83a) || fb.At(bx+sw-7, by) == e.Hex(0xe0a83a) {
		t.Fatal("a blunting axe's bar isn't short and amber")
	}
	pd.Wear[IAxe] = 0.95
	fb = draw()
	if fb.At(bx, by) != e.Hex(0xd84a3a) {
		t.Fatal("a worn-out axe's bar isn't red")
	}
	if w := conditionWord(0.95); w == "" || w == "sound" {
		t.Fatal("no word for a worn-out tool")
	}
}
