package game

import (
	"math"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

func roughness(s *e.Sound) float64 {
	r := 0.0
	for i := 1; i < len(s.S); i++ {
		r += math.Abs(float64(s.S[i] - s.S[i-1]))
	}
	return r
}

// LIFE §130: places sound like what they are; caves echo; walls muffle.
func TestPlacesSoundLikeThemselves(t *testing.T) {
	w := newTestWorld(t)
	gx, gy := tileCenter(58, 45)
	if ac := w.acousticAt(w.Over, gx, gy); ac != AcOpen {
		t.Fatalf("the green sounds like %s", acousticNames[ac])
	}
	for kind, want := range map[BKind]Acoustic{BTavern: AcTavern, BChapel: AcHall, BBakery: AcHouse} {
		b := w.BuildingByKind(kind)
		x, y := b.Center()
		if ac := w.acousticAt(b.Map, x, y); ac != want {
			t.Fatalf("%s sounds like %s", b.Name, acousticNames[ac])
		}
	}
	mine := w.Maps["mine"]
	if ac := w.acousticAt(mine, 100, 100); ac != AcCave {
		t.Fatalf("the mine sounds like %s", acousticNames[ac])
	}
	// somewhere among the trees
	found := false
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && w.acousticAt(w.Over, o.X, o.Y) == AcForest {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("nowhere in the valley sounds like a wood")
	}
	initAudio()
	dry := sfx["clang"][0]
	if cave := shapeSound(dry, AcCave, false, false); len(cave.S) <= len(dry.S)+int(0.5*e.SampleRate) {
		t.Fatal("the cave gives no echo")
	}
	if wall := shapeSound(dry, AcOpen, true, false); roughness(wall) > roughness(dry)*0.5 {
		t.Fatal("a wall doesn't dull the sound")
	}
	if shapeSound(dry, AcOpen, false, false) != dry {
		t.Fatal("the open field changed the sound")
	}
}

// LIFE §129, §131: music is someone playing, as near as they are; the
// valley's airs come and go with quiet between; a sleeping house and the
// deep woods are quiet.
func TestMusicAndQuiet(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleBard {
			a.Anim = AnIdle
		}
	}
	// the Kettle with nobody playing: only the talk
	k := w.BuildingByKind(BTavern)
	kx, ky := k.Center()
	w.Clock = float64(int(w.Clock/1440))*1440 + 20*60
	w.Teleport(p, k.Map, kx, ky)
	g.ms.env = w.acousticAt(p.Map, p.X, p.Y)
	if tr, _ := g.pickMusic(); tr != "" {
		t.Fatalf("the Kettle plays %q with no one playing", tr)
	}
	// the bard takes the stage
	bard := roleNPC(w, RoleBard)
	w.Teleport(bard, k.Map, kx+30, ky)
	bard.Anim, bard.Moving = AnPlay, false
	tr, near := g.pickMusic()
	if tr != "tavern" || near <= 0 {
		t.Fatal("the bard's playing isn't heard")
	}
	w.Teleport(bard, k.Map, kx+30+8*TS, ky)
	if _, far := g.pickMusic(); far >= near {
		t.Fatal("the music isn't quieter further off")
	}
	bard.Anim = AnIdle
	// the valley's airs, with quiet between
	gx, gy := tileCenter(58, 45)
	w.Clock = float64(int(w.Clock/1440))*1440 + 10*60
	w.Teleport(p, w.Over, gx, gy)
	g.ms = musicState{env: AcOpen}
	played, quiet := 0, 0
	for i := 0; i < scoreFrames+restMin+10; i++ {
		if tr, _ := g.pickMusic(); tr == "" {
			quiet++
		} else {
			played++
		}
	}
	if played < scoreFrames-1 || quiet < restMin {
		t.Fatalf("played %d frames, quiet %d", played, quiet)
	}
	// a sleeping house at night
	var home *Building
	for _, b := range w.Buildings {
		if b.Kind == BHouse && b.Map == w.Over {
			home = b
			break
		}
	}
	hx, hy := home.Center()
	w.Clock = float64(int(w.Clock/1440))*1440 + 23.5*60
	w.Teleport(p, home.Map, hx, hy)
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == home.Map && w.BuildingAt(a.Map, a.X, a.Y) == home {
			a.Sleeping = true
		}
	}
	g.ms = musicState{env: AcHouse}
	if tr, _ := g.pickMusic(); tr != "" {
		t.Fatalf("a sleeping house plays %q", tr)
	}
	// deep in the woods, nobody near
	for _, o := range w.Over.Objects {
		if o.Kind != OTree || w.acousticAt(w.Over, o.X, o.Y) != AcForest || dist(o.X, o.Y, gx, gy) < 40*TS {
			continue
		}
		w.Teleport(p, w.Over, o.X, o.Y+TS)
		alone := true
		for _, a := range w.Actors {
			if a.NPC != nil && a.Map == w.Over && dist(a.X, a.Y, p.X, p.Y) < 20*TS {
				alone = false
			}
		}
		if !alone {
			continue
		}
		g.ms = musicState{env: AcForest}
		if tr, _ := g.pickMusic(); tr != "" {
			t.Fatalf("the deep wood plays %q", tr)
		}
		break
	}
}

// LIFE §129: sounds come from what's being done: people walking, horses,
// the bench and the stove, the drip in a cave.
func TestSoundsFromActivity(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	heard := map[string]int{}
	w.Sfx = func(name string, x, y float64, m *Map, vol float32) { heard[name]++ }
	gx, gy := tileCenter(58, 45)
	w.Teleport(p, w.Over, gx, gy)
	a := villager(w)
	w.Teleport(a, w.Over, gx+20, gy)
	a.Moving = true
	for i := 0; i < 20; i++ {
		a.stride += TS
		w.npcFootfall(a)
	}
	if heard["step_grass"]+heard["step_stone"]+heard["step"]+heard["step_snow"]+heard["step_wood"] < 15 {
		t.Fatalf("someone walking past isn't heard: %v", heard)
	}
	// a horse walking
	for _, h := range w.Actors {
		if h.Horse != nil && !h.Removed {
			h.Map, h.X, h.Y, h.Moving = p.Map, p.X+30, p.Y, true
			for i := 0; i < 60; i++ {
				w.horseSounds(h, 0.1)
			}
			if heard["hoof"] == 0 {
				t.Fatal("a horse walks by in silence")
			}
			break
		}
	}
	if stationStrikeSound(StBench, 0) != "saw" || stationStrikeSound(StAnvil, 0) != "clang" || stationStrikeSound(StStove, 1) != "sizzle" {
		t.Fatal("the stations sound alike")
	}
	// a cave drips
	mine := w.Maps["mine"]
	w.Teleport(p, mine, 200, 200)
	for i := 0; i < 600; i++ {
		g.earTick()
	}
	if g.ms.env != AcCave || heard["drip"] == 0 {
		t.Fatal("the mine is silent")
	}
	// water near makes itself heard
	w.Teleport(p, w.Over, gx, gy)
	for y := 0; y < w.Over.H; y++ {
		for x := 0; x < w.Over.W; x++ {
			if w.Over.At(x, y) == TWater {
				wx, wy := tileCenter(x, y-1)
				w.Teleport(p, w.Over, wx, wy)
				g.ms.frames = 0
				g.earTick()
				if g.ms.water <= 0 {
					t.Fatal("the river is silent beside it")
				}
				return
			}
		}
	}
}
