package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Puddles and cold breath: two small things the weather leaves behind.
//
// After rain, puddles gather in the hollows of the dirt paths, the
// fields and the square. They grow while it rains and shrink as the
// ground dries, mirror the sky (pale by day, dark blue at night),
// dimple with rings while rain is still falling, and splash when anyone
// walks through them, leaving wet prints for a few steps.
//
// On cold days (all winter, and autumn nights and mornings) everyone's
// breath shows: a little white puff every few seconds, quicker when
// they're running, and from horses and dogs too.

type puddle struct {
	X, Y float64 // centre, world units
	R    float64 // full radius when the ground is soaked
	seed uint32
}

// puddleSpots: where water gathers on a map. The same every time.
func (m *Map) puddleSpots() []puddle {
	if m.pudDone {
		return m.puds
	}
	m.pudDone = true
	if m.Indoor || m.Under {
		return nil
	}
	m.pudAt = map[int32]int16{}
	for ty := 1; ty < m.H-1; ty++ {
		for tx := 1; tx < m.W-1; tx++ {
			t := m.At(tx, ty)
			chance := uint32(0)
			switch t {
			case TDirt, TFarm:
				chance = 7
			case TCobble:
				chance = 4
			}
			if chance == 0 || m.BldAt(tx, ty) >= 0 || m.Block[ty*m.W+tx] > 0 {
				continue
			}
			h := hash3(uint32(tx), uint32(ty), m.Seed^0x9d2c5680)
			if h%100 >= chance {
				continue
			}
			p := puddle{
				X:    float64(tx*TS) + 10 + float64(h>>8%12),
				Y:    float64(ty*TS) + 12 + float64(h>>12%8),
				R:    11 + float64(h>>16%10),
				seed: h,
			}
			m.pudAt[int32(ty*m.W+tx)] = int16(len(m.puds))
			m.puds = append(m.puds, p)
		}
	}
	return m.puds
}

func hash3(a, b, c uint32) uint32 {
	h := a*0x8da6b343 ^ b*0xd8163841 ^ c*0xcb1ab31f
	h ^= h >> 15
	h *= 0x2c1b3c6d
	h ^= h >> 12
	h *= 0x297a2d39
	h ^= h >> 15
	return h
}

// puddleWet: how full the puddles are right now (0 = none).
func (w *World) puddleWet() float64 {
	if w.Season() == 3 {
		return 0 // snow lies instead
	}
	return e.Clamp((w.groundWet-0.25)/0.5, 0, 1)
}

// puddleAt: the puddle under (x, y), if there's water in it.
func (w *World) puddleAt(m *Map, x, y float64) *puddle {
	wet := w.puddleWet()
	if wet <= 0 || m == nil {
		return nil
	}
	m.puddleSpots()
	if m.pudAt == nil {
		return nil
	}
	tx, ty := int(x)/TS, int(y)/TS
	i, ok := m.pudAt[int32(ty*m.W+tx)]
	if !ok {
		return nil
	}
	p := &m.puds[i]
	r := p.R * (0.45 + 0.55*wet)
	if math.Abs(x-p.X) > r || math.Abs(y-p.Y) > r*0.7 {
		return nil
	}
	return p
}

// splashThrough: called as someone takes a step.
func (w *World) splashThrough(a *Actor) {
	if w.puddleAt(a.Map, a.X, a.Y) == nil {
		return
	}
	w.EmitAmb(a.Map, PSplash, a.X, a.Y, 1, 3, 0xc0d8f0)
	a.wetFeet = max(a.wetFeet, 5)
	if a == w.Player {
		w.Sound("splash", a)
	}
}

// skyTint: what a puddle reflects.
func (w *World) skyTint() uint32 {
	d := w.Daylight()
	c := e.Mix(e.Hex(0x1c2840), e.Hex(0xb4d0ec), d)
	if w.Weather.Cloud > 0.4 || w.Weather.Raining() {
		c = e.Mix(c, e.Hex(0x7a8ca8), 0.45*d)
	}
	return c
}

// drawPuddle fills an ellipse centred on (cx, cy) with radii rx, ry.
func drawPuddle(img *Img, cx, cy, rx, ry float64, sky uint32, wet float64, ring float64) {
	x0, x1 := int(cx-rx)-1, int(cx+rx)+1
	y0, y1 := int(cy-ry)-1, int(cy+ry)+1
	for y := max(0, y0); y <= min(img.H-1, y1); y++ {
		for x := max(0, x0); x <= min(img.W-1, x1); x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			d := dx*dx + dy*dy
			if d > 1 {
				continue
			}
			i := y*img.W + x
			under := img.Pix[i]
			var c uint32
			switch {
			case d > 0.72: // the wet, dark rim
				c = e.Mix(under, e.Shade(under, 0.55), 0.8*wet)
			default: // still water, mirroring the sky
				c = e.Mix(e.Shade(sky, 0.8), e.Shade(under, 0.5), 0.2)
				if dy < -0.3 && dx < -0.05 && dx > -0.6 {
					c = e.Mix(c, 0xffffffff, 0.3) // a glint of light
				}
				c = e.Mix(under, c, 0.9*wet)
			}
			if ring > 0 {
				// a raindrop ring
				rr := math.Sqrt(d)
				if math.Abs(rr-ring) < 0.14 {
					c = e.Lighten(c, 0.22)
				}
			}
			img.Pix[i] = c
		}
	}
}

// rippleAt: the rain ring in a puddle at time t (0 = none).
func (w *World) rippleAt(p *puddle, t float64) float64 {
	if !w.Weather.Raining() {
		return 0
	}
	ph := t*1.4 + float64(p.seed%97)/97*3
	return 0.15 + 0.8*(ph-math.Floor(ph))
}

// drawPuddles3D: after the terrain, before anything that stands on it.
func (g *Game) drawPuddles3D(s *scene3, m *Map, x0, z0, x1, z1 int) {
	w := g.W
	wet := w.puddleWet()
	if wet <= 0 {
		return
	}
	r := s.r
	sky := w.skyTint()
	X0, X1 := float64((x0-1)*TS), float64((x1+2)*TS)
	Z0, Z1 := float64((z0-1)*TS), float64((z1+2)*TS)
	for i := range m.puddleSpots() {
		p := &m.puds[i]
		if p.X < X0 || p.X > X1 || p.Y < Z0 || p.Y > Z1 {
			continue
		}
		gy := m.GroundY(p.X, p.Y) + 0.2
		cx, cy, d := s.cam.Project(p.X, gy, p.Y)
		ex, _, _ := s.cam.Project(p.X+p.R, gy, p.Y)
		_, ey, _ := s.cam.Project(p.X, gy, p.Y+p.R*0.7)
		k := 0.45 + 0.55*wet
		rx, ry := math.Abs(ex-cx)*k, math.Abs(ey-cy)*k
		ix, iy := int(cx), int(cy)
		if ix < 0 || iy < 0 || ix >= r.W || iy >= r.H || rx < 1 {
			continue
		}
		if z := r.Z[iy*r.W+ix]; z > float32(1/d)*1.04 {
			continue
		}
		drawPuddle(r.Color, cx, cy, rx, math.Max(1, ry), sky, wet, w.rippleAt(p, g.Time))
	}
}

// drawPuddles2D: the classic flat view.
func (g *Game) drawPuddles2D(view *Img, m *Map, vx0, vy0 int) {
	w := g.W
	wet := w.puddleWet()
	if wet <= 0 {
		return
	}
	sky := w.skyTint()
	k := 0.45 + 0.55*wet
	for i := range m.puddleSpots() {
		p := &m.puds[i]
		cx, cy := p.X/RS-float64(vx0), p.Y/RS-float64(vy0)
		rx := p.R / RS * k
		if cx < -rx || cy < -rx || cx > float64(view.W)+rx || cy > float64(view.H)+rx {
			continue
		}
		drawPuddle(view, cx, cy, rx, rx*0.6, sky, wet, w.rippleAt(p, g.Time))
	}
}

// ---------------------------------------------------------------------------
// Cold breath

// breathShows: cold enough to see your breath outdoors.
func (w *World) breathShows() bool {
	switch w.Season() {
	case 3:
		return true
	case 2:
		return w.IsNight() || w.Hour() < 9 || w.Weather.Raining()
	case 0:
		return w.Hour() < 6.5 && w.Weather.Raining()
	}
	return false
}

// breathHeight: where the mouth is, above the ground.
func breathHeight(a *Actor) (fwd, up float64, ok bool) {
	switch a.Kind {
	case KPlayer, KNPC, KBandit, KKnight:
		if a.Riding != nil {
			return 12, 44, true
		}
		if isChild(a) {
			return 9, 18, true
		}
		return 12, 27, true
	case KHorse:
		return 22, 30, true
	case KPet:
		return 9, 9, true
	}
	return 0, 0, false
}

// updateBreath runs every tick with real seconds.
func (w *World) updateBreath(dt float64) {
	if !w.breathShows() {
		return
	}
	p := w.Player
	for _, a := range w.Actors {
		if a.Removed || a.KO || a.Map == nil || a.Map.Indoor || a.Map.Under || a.Swimming || a.InBoat != nil {
			continue
		}
		if p != nil && (a.Map != p.Map || dist(a.X, a.Y, p.X, p.Y) > 14*TS) {
			continue // only where someone could see it
		}
		fwd, up, ok := breathHeight(a)
		if !ok || (a.Sleeping && a.Kind != KHorse) || w.BuildingAt(a.Map, a.X, a.Y) != nil {
			continue
		}
		a.breathT -= dt
		if a.breathT > 0 {
			continue
		}
		// since the last breath: walking briskly or running breathes faster
		moving := math.Hypot(a.X-a.lastX, a.Y-a.lastY) > 40
		a.lastX, a.lastY = a.X, a.Y
		a.breathT = 2.6 + float64(a.ID%7)*0.12
		if moving {
			a.breathT = 1.5
		}
		dx, dy := 0.0, 0.0
		switch a.Dir {
		case DirLeft:
			dx = -fwd
		case DirRight:
			dx = fwd
		case DirDown:
			dy, up = 9, up-5 // out towards you, under the chin
		case DirUp:
			dy = -6
		}
		w.EmitAmb(a.Map, PBreath, a.X+dx, a.Y+dy, up, 1, 0)
		if pt := w.Parts[len(w.Parts)-1]; pt.Kind == PBreath {
			pt.VX += dx * 0.6
		}
	}
}

// drawBreath draws one puff (shared by both views).
func drawBreath(view e.Canvas, x, y int, pt *Particle) {
	a := pt.Life / pt.Max
	r := int(pt.Size / 2)
	// a soft grey edge so it shows against snow, white inside, two lobes
	edge := e.WithAlpha(0x8494b0, uint8(e.Clamp(a*120, 0, 255)))
	core := e.WithAlpha(0xffffff, uint8(e.Clamp(a*210, 0, 255)))
	view.FillEllipse(x-r-1, y-r-1, 2*r+3, 2*r+2, edge)
	view.FillEllipse(x-r, y-r, 2*r+1, 2*r, core)
	if r >= 2 {
		view.FillEllipse(x+r-1, y-r-1, r+1, r, core)
	}
}
