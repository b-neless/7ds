package game

import (
	"fmt"

	e "github.com/b-neless/7ds/engine"
)

// RunScript drives the game without a window (headless tests, CI smoke runs
// and screenshot capture). shot(name) renders and saves the current frame.
func RunScript(g *Game, name string, shot func(string)) error {
	ticks := func(n int) {
		for i := 0; i < n; i++ {
			g.Update()
		}
	}
	press := func(a e.Action) {
		g.In.SetAction(a, true)
		g.Update()
		g.In.SetAction(a, false)
		g.Update()
	}
	switch name {
	case "title":
		ticks(120)
		shot("title")
	case "create":
		ticks(10)
		press(e.AConfirm)
		ticks(30)
		shot("create")
	case "tour", "day", "smoke":
		ticks(30)
		shot("00_title")
		press(e.AConfirm)
		ticks(20)
		shot("01_create")
		pd := NewPlayerData()
		pd.Race = Human
		pd.Aff = AffEmber
		pd.Background = 1
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220, Cape: true, CapeC: 0xb83c3c}
		g.StartNew("Rowan", pd, 4242)
		ticks(90)
		shot("02_wake_upstairs")
		g.UI.reset()
		w := g.W
		p := w.Player
		// walk downstairs into the taproom
		x, y := tileCenter(53, 31)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(60 * 4)
		shot("03_taproom_morning")
		x, y = tileCenter(58, 46)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(60 * 20)
		shot("04_square_morning")
		if name == "smoke" {
			return nil
		}
		x, y = tileCenter(75, 37)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(60 * 30)
		shot("05_forge")
		// fast-forward to evening
		for w.Hour() < 19.5 {
			w.Step(1.0 / 60)
		}
		x, y = tileCenter(54, 33)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(60 * 10)
		shot("06_tavern_evening")
		x, y = tileCenter(60, 46)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		for w.Hour() < 22.5 {
			w.Step(1.0 / 60)
		}
		ticks(60)
		shot("07_square_night")
		w.SetWeather(WRain)
		for i := 0; i < 60*90; i++ {
			w.Step(1.0 / 60)
		}
		ticks(30)
		shot("08_rain")
		x, y = tileCenter(8, 4)
		w.Teleport(p, w.Maps["mine"], x, y)
		g.Cam.init = false
		ticks(30)
		shot("09_mine")
		for _, l := range w.Log[max(0, len(w.Log)-60):] {
			fmt.Println(l)
		}
	default:
		return fmt.Errorf("unknown script %q", name)
	}
	return nil
}
