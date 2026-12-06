package game

import "testing"

// Getting up into the saddle and down again takes a moment: a spring from
// where you stand to where the horse stands, her standing still for it,
// and down onto the ground beside her (WORLD §109).
func TestMountingTakesAMoment(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	tx, ty := w.openMeadow(60, 40, 6, 4)
	x, y := tileCenter(tx+2, ty+1)
	w.Teleport(p, w.Over, x, y)
	h := w.SpawnHorse(w.Over, x+28, y, 0, "Bramble", p.ID)
	h.Horse.Trained, h.Horse.Saddle, h.Horse.Bridle = 3, true, true
	hx, hy := h.X, h.Y
	if why := w.Mount(p, h); why != "" {
		t.Fatal(why)
	}
	if p.hopDur == 0 || p.Riding != h {
		t.Fatal("up in the saddle in no time at all")
	}
	for i := 0; i < 10; i++ {
		w.Step(1.0 / 60)
		if h.X != hx || h.Y != hy {
			t.Fatal("she walked off while you were climbing up")
		}
	}
	for i := 0; i < 40; i++ {
		w.Step(1.0 / 60)
	}
	if p.hopDur != 0 || dist(p.X, p.Y, hx, hy) > 1 {
		t.Fatalf("not in the saddle: %.0f,%.0f vs %.0f,%.0f", p.X, p.Y, hx, hy)
	}
	w.Dismount(p)
	if p.hopDur == 0 {
		t.Fatal("down from the saddle in no time at all")
	}
	for i := 0; i < 40; i++ {
		w.Step(1.0 / 60)
	}
	if p.Riding != nil || dist(p.X, p.Y, h.X, h.Y) < 10 || dist(h.X, h.Y, hx, hy) > 1 {
		t.Fatal("not down beside her")
	}
}
