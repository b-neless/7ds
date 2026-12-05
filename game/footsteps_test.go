package game

import "testing"

// The footfall follows the ground: grass, cobbles, boards, snow, ice,
// water.
func TestFootstepsByGround(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	m := w.Over
	atSeason(w, 1)
	find := func(want Tile) (float64, float64, bool) {
		for i, tt := range m.T {
			x, y := i%m.W, i/m.W
			if tt == want && m.BldAt(x, y) < 0 {
				cx, cy := tileCenter(x, y)
				return cx, cy, true
			}
		}
		return 0, 0, false
	}
	for tile, want := range map[Tile]string{TGrass: "step_grass", TCobble: "step_stone", TBridge: "step_wood", TWater: "step_splash"} {
		x, y, ok := find(tile)
		if !ok {
			continue
		}
		p.Map, p.X, p.Y = m, x, y
		if w.puddleAt(m, x, y) != nil {
			continue
		}
		if got := w.stepSound(p); got != want {
			t.Errorf("on %v: %s, want %s", tile, got, want)
		}
	}
	x, y, _ := find(TGrass)
	p.X, p.Y = x, y
	atSeason(w, 3)
	if got := w.stepSound(p); got != "step_snow" {
		t.Fatalf("winter grass: %s", got)
	}
	// every footfall has a sound behind it
	initAudio()
	for _, n := range []string{"step_grass", "step_stone", "step_wood", "step_snow", "step_ice", "step_splash"} {
		if len(sfx[n]) == 0 {
			t.Fatalf("no sound for %s", n)
		}
	}
}
