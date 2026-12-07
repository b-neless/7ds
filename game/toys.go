package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Children's games. Besides tag round the square and the winter's snow
// and ice, the village children:
//   - fly kites on a breezy day (spring to autumn), running to launch them
//     on the open meadow and then standing with the line, the kite bobbing
//     high on the wind with its tail of bows;
//   - skim stones from the riverbank in the warm months, each throw
//     skipping a line of splashes across the water;
//   - bowl a hoop along the lanes with a stick, running after it;
//   - sit in the spring meadow making daisy chains.
// The toy is drawn with the child (both renderers) for as long as the game
// lasts.

type Toy int

const (
	toyNone Toy = iota
	toyKite
	toyHoop
)

// childGame: one of the games above, if the day suits it.
func (w *World) childGame(a *Actor) *Activity {
	s, wt := w.Season(), w.Weather
	if s == 3 || wt.Raining() || w.IsNight() {
		return nil
	}
	r := w.Rng
	switch {
	case w.applesOn() && r.Chance(0.3):
		if act := w.planScrumping(a); act != nil {
			return act
		}
	case wt.Wind >= 0.4 && r.Chance(0.55):
		return w.planKite(a)
	case s <= 1 && !w.flooding() && r.Chance(0.25):
		if act := w.planSkimStones(a); act != nil {
			return act
		}
	case s == 0 && r.Chance(0.25):
		return w.planDaisies(a)
	}
	if r.Chance(0.25) {
		return w.planHoop(a)
	}
	return nil
}

// openGround: a patch of open grass, near where the child is, roomy enough
// to run about on.
func (w *World) openGround(a *Actor, rad int) (float64, float64, bool) {
	m := w.Over
	tx, ty := a.TileXY()
	r := w.Rng
	open := func(x, y int) bool {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if !(m.In(x+dx, y+dy) && m.At(x+dx, y+dy) == TGrass && m.Walkable(x+dx, y+dy) && m.BldAt(x+dx, y+dy) < 0) {
					return false
				}
			}
		}
		return true
	}
	for k := 0; k < 60; k++ {
		x, y := tx+r.Intn(2*rad+1)-rad, ty+r.Intn(2*rad+1)-rad
		if open(x, y) {
			cx, cy := tileCenter(x, y)
			return cx, cy, true
		}
	}
	// no luck at random: the nearest open patch within reach
	for d := 1; d <= rad; d++ {
		for dy := -d; dy <= d; dy++ {
			for dx := -d; dx <= d; dx++ {
				if (abs(dx) == d || abs(dy) == d) && open(tx+dx, ty+dy) {
					cx, cy := tileCenter(tx+dx, ty+dy)
					return cx, cy, true
				}
			}
		}
	}
	return 0, 0, false
}

func (w *World) planKite(a *Actor) *Activity {
	x, y, ok := w.openGround(a, 18)
	if !ok {
		return nil
	}
	m := w.Over
	dx := 4.0 * TS
	if w.Rng.Chance(0.5) {
		dx = -dx
	}
	act := newAct(ActPlay, "flying a kite", goTo(m, x, y),
		&Step{Kind: SFx, Fx: func(w *World, a *Actor) bool { a.Toy = toyKite; return true }},
		runTo(m, x+dx, y), // running to get her up
		useTick(AnWave, HNone, 25, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.05) {
				a.Say(pickAmb(w, "Higher! Go higher!", "Look how high it is!", "Don't you dare come down.", "Feel it pull!"), 2.2)
			}
		}, nil))
	act.Until = w.Clock + 45
	return act
}

// bankSpot: the nearest dry riverbank square beside open water (a couple
// of squares of it to skip across), within a walk of the child.
func (w *World) bankSpot(a *Actor) (float64, float64, int, bool) {
	m := w.Over
	tx, ty := a.TileXY()
	for r := 0; r <= 30; r++ {
		for y := ty - r; y <= ty+r; y++ {
			for x := tx - r; x <= tx+r; x++ {
				if max(abs(x-tx), abs(y-ty)) != r || !m.In(x, y) || !m.Walkable(x, y) || m.BldAt(x, y) >= 0 || m.At(x, y) == TBridge {
					continue
				}
				for _, d := range []int{-1, 1} {
					if m.At(x+d, y).IsWater() && m.At(x+2*d, y).IsWater() {
						cx, cy := tileCenter(x, y)
						return cx, cy, d, true
					}
				}
			}
		}
	}
	return 0, 0, 0, false
}

func (w *World) planSkimStones(a *Actor) *Activity {
	x, y, d, ok := w.bankSpot(a)
	if !ok {
		return nil
	}
	m := w.Over
	st := []*Step{goTo(m, x, y), {Kind: SFace, X: x + float64(d)*40, Y: y}}
	for i := 0; i < 4; i++ {
		skips := 2 + w.Rng.Intn(4)
		st = append(st, use(AnAttack, HNone, 0.4, nil))
		for k := 0; k < skips; k++ {
			k := k
			st = append(st, &Step{Kind: SFx, Fx: func(w *World, a *Actor) bool {
				sx := a.X + float64(d)*(26+float64(k)*17)
				w.EmitAmb(a.Map, PSplash, sx, a.Y-2, 0, 3-k/2, 0xc0e0ff)
				if k == 0 {
					w.Sound("splash", a)
				}
				return true
			}}, waitS(0.006))
		}
		st = append(st, &Step{Kind: SFx, Fx: func(w *World, a *Actor) bool {
			if a.BubbleT <= 0 {
				if skips >= 4 {
					a.Say(pickAmb(w, "Five! Did you see that?", "Beat that!", "A proper skimmer, that one."), 2)
				} else {
					a.Say(pickAmb(w, "Plop. That one sank.", "Two. Rubbish.", "Need a flatter stone."), 2)
				}
			}
			return true
		}}, waitS(1.5))
	}
	act := newAct(ActPlay, "skimming stones", st...)
	act.Until = w.Clock + 40
	return act
}

func (w *World) planHoop(a *Actor) *Activity {
	m := w.Over
	st := []*Step{{Kind: SFx, Fx: func(w *World, a *Actor) bool { a.Toy = toyHoop; return true }}}
	for i := 0; i < 5; i++ {
		x := float64(50*TS) + w.Rng.Float()*float64(20*TS)
		y := float64(39*TS) + w.Rng.Float()*float64(12*TS)
		st = append(st, runTo(m, x, y))
	}
	st = append(st, useTick(AnIdle, HNone, 1, func(w *World, a *Actor, dm float64) {
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.2) {
			a.Say(pickAmb(w, "It went all the way round the well!", "Keep it rolling!", "Whoops!"), 2)
		}
	}, nil))
	act := newAct(ActPlay, "bowling a hoop", st...)
	act.Until = w.Clock + 30
	return act
}

func (w *World) planDaisies(a *Actor) *Activity {
	x, y, ok := w.openGround(a, 16)
	if !ok {
		return nil
	}
	act := newAct(ActPlay, "making daisy chains", goTo(w.Over, x, y),
		useTick(AnFarm, HNone, 20, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.04) {
				a.Say(pickAmb(w, "This one's for Mam.", "It's long enough for a crown now.", "One more daisy..."), 2.2)
			}
		}, func(w *World, a *Actor) bool {
			w.EmitAmb(a.Map, PLeaf, a.X, a.Y-8, 6, 3, 0xffffff)
			return true
		}))
	act.Until = w.Clock + 30
	return act
}

// ---- drawing

var kiteImgs = map[uint32]*Img{}

// kiteImg: a diamond kite in two colours, crossed sticks.
func kiteImg(c1, c2 uint32) *Img {
	if img, ok := kiteImgs[c1^c2<<1]; ok {
		return img
	}
	m := e.NewImage(9, 11)
	for y := 1; y < 10; y++ {
		half := y - 1 // widening to the cross-stick...
		if y > 4 {
			half = 3 - (y-4)*3/5 // ...and tapering to the tail
		}
		for x := 4 - half; x <= 4+half; x++ {
			c := c1
			if (x < 4) != (y < 4) {
				c = c2
			}
			m.Set(x, y, e.Hex(c))
		}
	}
	m.VLine(4, 1, 9, e.Hex(0x6a4a2a))
	m.HLine(1, 7, 4, e.Hex(0x6a4a2a))
	m.Outline(cOutline)
	kiteImgs[c1^c2<<1] = m
	return m
}

var kiteColours = [][2]uint32{{0xd83c3c, 0xf0d050}, {0x3c6eb8, 0xf0f0e0}, {0x4a9a4a, 0xe8a040}, {0x9a4ab0, 0xf0c0d0}}

// toyKitePos: where a child's kite flies, on screen, from where their
// hand is; side is the way it streams (away from where they face).
func toyKitePos(a *Actor, t float64, bx, by int) (hx, hy, kx, ky int) {
	side := 1
	if a.Dir == DirRight {
		side = -1
	}
	h := 30
	if a.Sheet != nil {
		h = a.Sheet.H
	}
	hx, hy = bx+side*2, by-h*2/3
	ph := float64(a.ID % 7)
	kx = bx + side*(20+int(math.Sin(t*0.9+ph)*3))
	ky = by - h - 22 + int(math.Sin(t*2.2+ph)*2)
	return
}

var dotImgs = map[uint32]*Img{}

func dot(c uint32) *Img {
	if d, ok := dotImgs[c]; ok {
		return d
	}
	d := e.NewImage(1, 1)
	d.Set(0, 0, e.Hex(c))
	dotImgs[c] = d
	return d
}

// toyPoints: the kite line (a sagging curve) and the tail, as screen dots.
func toyPoints(a *Actor, t float64, hx, hy, kx, ky int) (line, tail [][2]int) {
	n := int(math.Max(math.Abs(float64(kx-hx)), math.Abs(float64(ky-hy)))) + 2 // a dot a pixel
	for i := 1; i < n; i++ {
		f := float64(i) / float64(n)
		x := float64(hx) + (float64(kx)-float64(hx))*f
		y := float64(hy) + (float64(ky)-float64(hy))*f + math.Sin(f*math.Pi)*3
		line = append(line, [2]int{int(x), int(y)})
	}
	side := 1
	if kx < hx {
		side = -1
	}
	for i := 1; i <= 7; i++ {
		x := kx + side*i/2 + int(math.Sin(t*4+float64(i)*0.8)*1.5)
		tail = append(tail, [2]int{x, ky + 5 + i})
	}
	return
}

func hoopImg(t float64) *Img {
	m := e.NewImage(8, 8)
	c := e.Hex(0x9a6a3a)
	for i := 0; i < 24; i++ {
		an := float64(i) / 24 * 2 * math.Pi
		m.Set(4+int(math.Round(math.Cos(an)*3.2)), 4+int(math.Round(math.Sin(an)*3.2)), c)
	}
	an := t * 9
	m.Line(4, 4, 4+int(math.Round(math.Cos(an)*2.5)), 4+int(math.Round(math.Sin(an)*2.5)), e.Hex(0x6a4a2a))
	return m
}

// drawToy3 draws a child's kite or hoop in the 3D view.
func (g *Game) drawToy3(s *scene3, a *Actor, fbx, fby float64, d float64) {
	bx, by := int(math.Floor(fbx)), int(math.Floor(fby))
	ox, oy := fbx-float64(bx), fby-float64(by) // the part of a pixel the holder is past it
	at := func(x, y int) (float64, float64) { return float64(x) + ox, float64(y) + oy }
	switch a.Toy {
	case toyKite:
		hx, hy, kx, ky := toyKitePos(a, g.Time, bx, by)
		line, tail := toyPoints(a, g.Time, hx, hy, kx, ky)
		// up in the air, over the hedges and roofs below it
		up := d * 0.6
		for _, p := range line {
			x, y := at(p[0], p[1])
			s.r.Sprite(dot(0x4a3c30), x, y, up, e.SpriteOpt{}) // twine
		}
		for i, p := range tail {
			c := uint32(0xe8e0d0)
			if i%3 == 2 {
				c = kiteColours[a.ID%len(kiteColours)][0]
			}
			x, y := at(p[0], p[1])
			s.r.Sprite(dot(c), x, y, up, e.SpriteOpt{})
		}
		kc := kiteColours[a.ID%len(kiteColours)]
		img := kiteImg(kc[0], kc[1])
		x, y := at(kx-img.W/2, ky-img.H/2)
		s.r.Sprite(img, x, y, up, e.SpriteOpt{})
	case toyHoop:
		side := 1
		if a.Dir == DirLeft {
			side = -1
		}
		img := hoopImg(g.Time)
		if !a.Moving {
			img = hoopImg(0)
		}
		x, y := at(bx+side*6-img.W/2, by-img.H)
		s.r.Sprite(img, x, y, d*0.995, e.SpriteOpt{})
	}
}

// drawToy is the same for the flat renderer.
func (g *Game) drawToy(view *Img, a *Actor, bx, by int) {
	switch a.Toy {
	case toyKite:
		hx, hy, kx, ky := toyKitePos(a, g.Time, bx, by)
		line, tail := toyPoints(a, g.Time, hx, hy, kx, ky)
		for _, p := range line {
			view.Set(p[0], p[1], e.Hex(0x4a3c30))
		}
		for _, p := range tail {
			view.Set(p[0], p[1], e.Hex(0xe8e0d0))
		}
		kc := kiteColours[a.ID%len(kiteColours)]
		img := kiteImg(kc[0], kc[1])
		view.Draw(img, kx-img.W/2, ky-img.H/2)
	case toyHoop:
		side := 1
		if a.Dir == DirLeft {
			side = -1
		}
		img := hoopImg(g.Time)
		view.Draw(img, bx+side*6-img.W/2, by-img.H)
	}
}
