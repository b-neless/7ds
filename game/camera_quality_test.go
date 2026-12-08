package game

import (
	"fmt"
	"math"
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// Camera and rendering stability (CAMERA §1-12), measured rather than
// judged by eye.
//
// Shimmer: the camera pans at a steady speed over a fixed scene and each
// renderer setting draws every frame. The same frames are also drawn at
// 2560x1440 and averaged down to the screen: the "true" picture, what a
// perfect renderer would show. What should change from one frame to the
// next is how the true picture changed; anything else is shimmer: texels
// and edges jumping when they shouldn't, or not moving when they should.
// The figure is the mean, over every pixel and every pair of frames, of
// how far the renderer's change differs from the true change (in grey
// levels, 0-255).

// rqScene: a world, the player standing in it, nothing moving but the camera.
func rqScene(t *testing.T) *Game {
	t.Helper()
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	pd := NewPlayerData()
	pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
	g.StartNew("Bench", pd, 5)
	g.UI.reset()
	w := g.W
	for w.Hour() < 11 {
		w.Step(tick)
	}
	w.SetWeather(WClear)
	for i := 0; i < 120; i++ {
		g.Update()
	}
	g.fade = 0
	return g
}

// rqFrame draws the world (no HUD) with the camera at (cx, cy).
func rqFrame(g *Game, cx, cy float64, k int, smooth bool) *Img {
	g.Set.WorldRes, g.Set.WorldResSet, g.Set.HardTexels = k, true, !smooth
	g.Cam.X, g.Cam.Y, g.Cam.sx, g.Cam.sy, g.Cam.Zoom = cx, cy, 0, 0, 1
	s := g.scene()
	g.renderScene(s)
	fb := e.NewImage(ScreenW, ScreenH)
	presentWorld(fb, s.r.View(), s.r.K)
	return fb
}

func luma(c uint32) float64 {
	return 0.299*float64(c>>16&255) + 0.587*float64(c>>8&255) + 0.114*float64(c&255)
}

type rqConf struct {
	name   string
	k      int
	smooth bool
}

var rqConfs = []rqConf{
	{"320x180 nearest (before)", 1, false},
	{"640x360 nearest", 2, false},
	{"640x360 smooth texels", 2, true},
	{"960x540 smooth, averaged", 3, true},
	{"1280x720 nearest, averaged", 4, false},
	{"1280x720 smooth, averaged", 4, true},
}

// rqShimmer: the shimmer of each setting for a pan of n frames at v
// world units a frame (one world unit is one screen pixel) in direction
// (dx, dy), from (x0, y0).
func rqShimmer(g *Game, x0, y0, dx, dy, v float64, n int) []float64 {
	truth := make([]*Img, n)
	for i := range truth {
		truth[i] = rqFrame(g, x0+dx*v*float64(i), y0+dy*v*float64(i), 8, false)
	}
	out := make([]float64, len(rqConfs))
	for ci, c := range rqConfs {
		var prev *Img
		sum, cnt := 0.0, 0
		for i := 0; i < n; i++ {
			f := rqFrame(g, x0+dx*v*float64(i), y0+dy*v*float64(i), c.k, c.smooth)
			if prev != nil {
				// the middle of the picture: the edges carry geometry
				// coming into view, the same for every setting
				for y := 20; y < ScreenH-20; y++ {
					for x := 20; x < ScreenW-20; x++ {
						j := y*ScreenW + x
						d := (luma(f.Pix[j]) - luma(prev.Pix[j])) - (luma(truth[i].Pix[j]) - luma(truth[i-1].Pix[j]))
						sum += math.Abs(d)
						cnt++
					}
				}
			}
			prev = f
		}
		out[ci] = sum / float64(cnt)
	}
	return out
}

func TestCameraShimmer(t *testing.T) {
	if testing.Short() {
		t.Skip("renders at 2560x1440")
	}
	g := rqScene(t)
	w := g.W
	type place struct {
		name   string
		m      *Map
		tx, ty int
	}
	places := []place{{"the village square (paving, stalls, the fountain)", w.Over, 60, 45}}
	if up := w.Maps["kettle_up"]; up != nil {
		places = append(places, place{"the Kettle's upstairs (floorboards, beds, walls)", up, up.W / 2, up.H / 2})
	}
	if b := w.BuildingByKind(BChapel); b != nil {
		places = append(places, place{"by the chapel (roofs, walls, fences, trees, grass)", w.Over, b.X + b.W/2, b.Y + b.H + 3})
	}
	dirs := [][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {0.7071, 0.7071}, {-0.7071, 0.7071}, {0.7071, -0.7071}, {-0.7071, -0.7071}}
	total := make([]float64, len(rqConfs))
	runs := 0
	var rep []string
	for _, pl := range places {
		x, y := tileCenter(pl.tx, pl.ty)
		w.Teleport(w.Player, pl.m, x, y)
		for _, sp := range []struct {
			name string
			v    float64
		}{{"slow (0.3 px a frame)", 0.3}, {"fast (3 px a frame)", 3}} {
			sum := make([]float64, len(rqConfs))
			for _, d := range dirs {
				r := rqShimmer(g, x, y-16, d[0], d[1], sp.v, 5)
				for i := range r {
					sum[i] += r[i] / float64(len(dirs))
					total[i] += r[i]
				}
				runs++
			}
			line := fmt.Sprintf("%s, %s:", pl.name, sp.name)
			for i, c := range rqConfs {
				line += fmt.Sprintf("  %s %.2f", c.name, sum[i])
			}
			rep = append(rep, line)
		}
	}
	for i := range total {
		total[i] /= float64(runs)
	}
	for _, l := range rep {
		t.Log(l)
	}
	for i, c := range rqConfs {
		t.Logf("overall shimmer, %s: %.2f", c.name, total[i])
	}
	before, now := total[0], total[2]
	if now > before*0.6 {
		t.Fatalf("the new renderer shimmers %.2f against %.2f before", now, before)
	}
}

// Characters move smoothly (CAMERA §8, §9): a figure slid a tenth of an
// art pixel at a time is drawn moving a tenth of a pixel at a time (its
// weight on the screen follows it), not standing still and then jumping.
func TestSpritesMoveSmoothly(t *testing.T) {
	img := e.NewImage(8, 12)
	img.FillRect(1, 0, 6, 12, e.Hex(0xffffff))
	measure := func(k int, smooth bool) (float64, float64) {
		r := e.NewRasterK(40, 30, k)
		r.Smooth = smooth
		var xs []float64
		for i := 0; i < 30; i++ {
			r.Clear(0xff000000)
			r.Sprite(img, 10+float64(i)*0.1, 8, 100, e.SpriteOpt{})
			fb := e.NewImage(80, 60)
			v := r.View()
			// to the 2x screen, as the game presents it
			switch {
			case k == 1:
				for y := 0; y < 60; y++ {
					for x := 0; x < 80; x++ {
						fb.Pix[y*80+x] = v.Pix[(y/2)*v.W+x/2]
					}
				}
			case k == 2:
				copy(fb.Pix, v.Pix)
			default:
				downsample(fb, v)
			}
			sum, wsum := 0.0, 0.0
			for y := 0; y < 60; y++ {
				for x := 0; x < 80; x++ {
					l := luma(fb.Pix[y*80+x])
					sum += l * (float64(x) + 0.5)
					wsum += l
				}
			}
			xs = append(xs, sum/wsum)
		}
		// how far the drawn centre strays from steady motion (screen pixels)
		n := float64(len(xs))
		var mx, my, sxy, sxx float64
		for i, x := range xs {
			mx += float64(i) / n
			my += x / n
		}
		for i, x := range xs {
			sxy += (float64(i) - mx) * (x - my)
			sxx += (float64(i) - mx) * (float64(i) - mx)
		}
		slope := sxy / sxx
		worst, steps := 0.0, 0.0
		for i, x := range xs {
			worst = math.Max(worst, math.Abs(x-(my+slope*(float64(i)-mx))))
			if i > 0 && math.Abs(x-xs[i-1]) > 1e-6 {
				steps++
			}
		}
		return worst, steps / (n - 1)
	}
	bw, bs := measure(1, false)
	nw, ns := measure(2, true)
	fw, fs := measure(4, true)
	t.Logf("before (320x180, nearest): strays up to %.2f screen px, moves on %.0f%% of frames", bw, bs*100)
	t.Logf("640x360 smooth: strays up to %.2f px, moves on %.0f%% of frames", nw, ns*100)
	t.Logf("1280x720 smooth, averaged: strays up to %.2f px, moves on %.0f%% of frames", fw, fs*100)
	if nw > bw*0.25 || ns < 0.95 {
		t.Fatalf("sprites still step: %.2f px off steady motion, moving on %.0f%% of frames", nw, ns*100)
	}
}

// Frames drawn between ticks show the moment they're drawn (CAMERA §7,
// §10): on a 59.94, 75 or 144 Hz display, a camera moving steadily moves
// the same distance every frame for the same time, rather than by one
// tick on some frames, two or none on others.
func TestFramesShowTheirMoment(t *testing.T) {
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	g.toTitle()
	type res struct{ before, now float64 }
	out := map[string]res{}
	for _, hz := range []float64{60, 59.94, 75, 144} {
		run := func(interp bool) float64 {
			g2 := g
			g2.Interp = interp
			step := 1.0 / 60
			frame := 1 / hz
			acc, prevX := 0.0, math.NaN()
			var moves []float64
			for f := 0; f < int(hz*3); f++ {
				// a little timing noise, as a real machine has
				acc += frame + 0.0006*math.Sin(float64(f)*1.7)
				for acc >= step {
					g2.Update()
					acc -= step
				}
				g2.RenderAlpha = acc / step
				restore := g2.beginLerp()
				x := g2.Cam.X
				restore()
				if !math.IsNaN(prevX) {
					moves = append(moves, math.Abs(x-prevX))
				}
				prevX = x
			}
			// steadiness: how far each frame's movement strays from the
			// average, as a share of it (every frame is the same length)
			mean := 0.0
			for _, m := range moves {
				mean += m / float64(len(moves))
			}
			dev := 0.0
			for _, m := range moves {
				dev += math.Abs(m - mean)
			}
			return dev / float64(len(moves)) / math.Max(mean, 1e-9)
		}
		out[fmt.Sprint(hz)] = res{run(false), run(true)}
	}
	var lines []string
	for _, hz := range []string{"60", "59.94", "75", "144"} {
		r := out[hz]
		lines = append(lines, fmt.Sprintf("%s Hz: unevenness %.0f%% before, %.0f%% now", hz, r.before*100, r.now*100))
	}
	t.Log(strings.Join(lines, "; "))
	// what's left is the machine's own timing noise (put in above, a
	// few percent of a frame) and the menu camera's gentle easing
	for _, hz := range []string{"60", "59.94", "75", "144"} {
		r := out[hz]
		if r.now > 0.12 || r.before > 0.2 && r.now > r.before*0.3 {
			t.Fatalf("%s Hz: camera movement still uneven (%.0f%%)", hz, r.now*100)
		}
	}
}

// Every way the camera moves is as even (CAMERA §7): walking, running,
// on the diagonal, on horseback, carried as a baby in someone's arms, and
// following someone else (as SIN's observation does). On a 75 Hz display
// with timing wobble, how unevenly the view moves from frame to frame,
// before (frames showing the latest tick) and now.
func TestCameraFollowsEveryWay(t *testing.T) {
	type mode struct {
		name  string
		setup func(t *testing.T) *Game
		hold  []e.Action
	}
	walker := func(t *testing.T) *Game {
		g := newTestGame(t)
		w := g.W
		x, y := tileCenter(50, 44)
		w.Teleport(w.Player, w.Over, x, y)
		return g
	}
	modes := []mode{
		{"walking", walker, []e.Action{e.ARight}},
		{"running", walker, []e.Action{e.ARight, e.ARun}},
		{"diagonally", walker, []e.Action{e.ARight, e.ADown}},
		{"on horseback", func(t *testing.T) *Game {
			g := walker(t)
			w := g.W
			p := w.Player
			p.Coins = horsePrice
			w.BuyHorse(w.ByName["Gil Barrow"])
			h := w.myHorse()
			h.X, h.Y = p.X+20, p.Y
			if msg := w.Mount(p, h); msg != "" {
				t.Fatalf("couldn't mount: %q", msg)
			}
			return g
		}, []e.Action{e.ARight}},
		{"following someone (observing)", func(t *testing.T) *Game {
			g := walker(t)
			w := g.W
			npc := w.ByName["Gil Barrow"]
			x, y := tileCenter(40, 44)
			w.Teleport(npc, w.Over, x, y)
			tx, ty := tileCenter(70, 44)
			act := newAct(ActWork, "walking", goTo(w.Over, tx, ty))
			act.Interruptible = false
			w.SetActivity(npc, act)
			g.observe = npc
			return g
		}, nil},
		{"carried as a baby", func(t *testing.T) *Game {
			g := bornGame(t, 777)
			w := g.W
			p := w.Player
			mo := w.actorByID(p.P.Parents[0])
			// the same long straight walk along the valley's lane, wherever
			// they were born
			m, x0, x1, row := w.Over, 40, 70, 44
			x, y := tileCenter(x0, row)
			w.StandUp(mo)
			mo.holdT = 0
			w.Teleport(mo, m, x, y)
			if p.CarriedBy != nil {
				p.CarriedBy.CarryingActor, p.CarriedBy = nil, nil
			}
			w.Teleport(p, m, x+8, y)
			w.takeChild(mo, p)
			tx, ty := tileCenter(x1, row)
			act := newAct(ActWork, "walking", goTo(m, tx, ty))
			act.Interruptible = false
			w.SetActivity(mo, act)
			return g
		}, nil},
	}
	for _, m := range modes {
		run := func(interp bool) float64 {
			g := m.setup(t)
			g.UI.reset()
			for _, a := range m.hold {
				g.In.SetAction(a, true)
			}
			for i := 0; i < 90; i++ {
				g.Update() // up to speed
			}
			g.Interp = interp
			step, frame := 1.0/60, 1.0/75
			acc, prevX, prevD := 0.0, math.NaN(), math.NaN()
			var dd, d1 float64
			n := 0
			for f := 0; f < 150; f++ {
				acc += frame + 0.0006*math.Sin(float64(f)*1.7)
				for acc >= step {
					g.Update()
					acc -= step
				}
				g.RenderAlpha = acc / step
				x, _ := g.ViewCamera()
				if !math.IsNaN(prevX) {
					d := x - prevX
					if !math.IsNaN(prevD) {
						dd += math.Abs(d - prevD)
						d1 += math.Abs(d)
						n++
					}
					prevD = d
				}
				prevX = x
			}
			if d1 < 1e-6 {
				t.Fatalf("%s: the camera never moved", m.name)
			}
			return dd / d1 // jerk against movement: 0 is perfectly even
		}
		before, now := run(false), run(true)
		t.Logf("%s: unevenness %.0f%% before, %.0f%% now", m.name, before*100, now*100)
		if now > 0.15 || now > before*0.5 {
			t.Fatalf("%s: the camera still moves unevenly (%.0f%%)", m.name, now*100)
		}
	}
}
