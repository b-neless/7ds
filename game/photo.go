package game

import e "github.com/b-neless/7ds/engine"

// Photo mode. P hides the HUD and the menus' clutter for a clean view of
// the valley (press it again to bring it all back). F12 still saves a
// screenshot either way.

// togglePhoto switches photo mode.
func (g *Game) togglePhoto() {
	g.photo = !g.photo
	if g.photo {
		g.photoT = 3
	}
}

// drawPhotoHint: the one thing photo mode shows, briefly.
func (g *Game) drawPhotoHint(fb *Img) {
	if g.photoT <= 0 {
		return
	}
	a := uint8(e.Clamp(g.photoT*255, 0, 255))
	fb.TextShadow(10, ScreenH-14, "Photo mode: P brings the HUD back, F12 saves a screenshot", e.WithAlpha(0xf0e8d0, a), e.WithAlpha(0x101018, a), 1)
}
