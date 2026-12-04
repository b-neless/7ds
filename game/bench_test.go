package game

import (
	"testing"
	"time"

	e "github.com/b-neless/7ds/engine"
)

// TestFrameBudget measures update+render cost in a busy scene.
func TestFrameBudget(t *testing.T) {
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	pd := NewPlayerData()
	pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
	g.StartNew("Bench", pd, 5)
	g.UI.reset()
	w := g.W
	for w.Hour() < 19.5 {
		w.Step(tick)
	}
	x, y := tileCenter(54, 33)
	w.Teleport(w.Player, w.Over, x, y)
	fb := e.NewImage(ScreenW, ScreenH)
	for i := 0; i < 60; i++ {
		g.Update()
		g.Draw(fb)
	}
	t0 := time.Now()
	n := 600
	for i := 0; i < n; i++ {
		g.Update()
		g.Draw(fb)
	}
	per := time.Since(t0) / time.Duration(n)
	t.Logf("tavern at night: %v per frame (update + render at %dx%d)", per, ScreenW, ScreenH)
	x, y = tileCenter(60, 45)
	w.Teleport(w.Player, w.Over, x, y)
	w.SetWeather(WStorm)
	for i := 0; i < 600; i++ {
		w.Step(tick)
	}
	t0 = time.Now()
	for i := 0; i < n; i++ {
		g.Update()
		g.Draw(fb)
	}
	per2 := time.Since(t0) / time.Duration(n)
	t.Logf("square in a storm: %v per frame", per2)
	if per > 16*time.Millisecond || per2 > 16*time.Millisecond {
		t.Errorf("frame budget exceeded")
	}
}
