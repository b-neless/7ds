package game

import (
	"testing"

	e "github.com/b-neless/7ds/engine"
)

func TestPhotoMode(t *testing.T) {
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	pd := NewPlayerData()
	pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
	g.StartNew("Snap", pd, 5)
	g.UI.reset()
	fb := e.NewImage(ScreenW, ScreenH)
	g.Draw(fb)
	withHUD := append([]uint32(nil), fb.Pix...)
	g.In.SetAction(e.APhoto, true)
	g.Update()
	if !g.photo {
		t.Fatal("P didn't turn photo mode on")
	}
	g.photoT = 0
	g.Draw(fb)
	// the HUD's top-left panel is gone: those pixels now show the world
	same := 0
	for y := 8; y < 40; y++ {
		for x := 8; x < 180; x++ {
			if fb.Pix[y*ScreenW+x] == withHUD[y*ScreenW+x] {
				same++
			}
		}
	}
	if same > 172*32*9/10 {
		t.Fatal("the HUD is still drawn in photo mode")
	}
	g.In = &e.Input{}
	g.In.SetAction(e.APhoto, true)
	g.Update()
	if g.photo {
		t.Fatal("P didn't bring the HUD back")
	}
}
