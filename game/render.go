package game

import (
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// The world is simulated at TS=32 units per tile but drawn at AS=16 art
// pixels per tile into a small view (320x180 at 1x zoom), then presented to
// the 640x360 framebuffer through the handheld-style camera: a gentle
// perspective where the top of the screen recedes and the foreground is
// slightly larger, like a tilted camera over a tiled world. UI is drawn on
// top at the framebuffer's full resolution.

type Camera struct {
	X, Y   float64
	Zoom   float64
	TZoom  float64
	sx, sy float64
	init   bool
	rng    *e.Rand // shake jitter, kept apart from the simulation's dice
}

type drawable struct {
	fn  func(view *Img) // drawn by its own routine (a bed and who's in it)
	y   float64
	o   *Object
	a   *Actor
	b   *Building
	img *Img
	x   int
	iy  int
	opt e.DrawOpt
}

type Renderer struct {
	view       *Img
	lr, lg, lb []float32
	lw, lh     int
	mask       []uint8
	draws      []drawable
	lights     []light
	ox, oy     int // view origin in world units
	vx0, vy0   int // view origin in art pixels
	lens       float64
	lensK      float64
	s3         *scene3
	use3D      bool
	wlayer     *Img    // the weather, at the art's resolution, over a finer world (render_quality.go)
	colI       []int32 // light3D's per-column cell and blend, made once a frame
	colT       []float32
}

type light struct {
	x, y, r float64
	c       uint32
	i       float64
}

const lightCell = 2
const lensAmount = 0.10

// focus is who the camera follows: the player, a possessed body, or
// someone being observed.
func (g *Game) focus() *Actor {
	w := g.W
	if w.Possessed != nil && !w.Possessed.Removed {
		return w.Possessed
	}
	if g.observe != nil && !g.observe.Removed {
		return g.observe
	}
	return w.Player
}

func (g *Game) updateCamera(dt float64) {
	w := g.W
	p := g.focus()
	c := &g.Cam
	if c.Zoom == 0 {
		c.Zoom, c.TZoom = 1, 1
	}
	c.Zoom = e.Approach(c.Zoom, c.TZoom, dt*2.5)
	tx, ty := p.X, p.Y-16
	tx += p.AimX*26 + g.lookX
	ty += p.AimY*18 + g.lookY
	if b := g.playerBuilding(); b != nil && !p.Map.Indoor && b.Map == p.Map {
		tx, ty = roomFraming(b, tx, ty, c.Zoom)
	}
	if !c.init {
		c.X, c.Y = tx, ty
		c.init = true
	}
	// a short ease (an eighth of a second) so the view follows closely
	// without jolting: no long elastic lag behind a runner or rider
	k := 1 - math.Exp(-dt*8)
	c.X += (tx - c.X) * k
	c.Y += (ty - c.Y) * k
	vw, vh := float64(ScreenW)/c.Zoom, float64(ScreenH)/c.Zoom
	m := p.Map
	mw, mh := float64(m.W*TS), float64(m.H*TS)
	if mw > vw {
		c.X = e.Clamp(c.X, vw/2, mw-vw/2)
	} else {
		c.X = mw / 2
	}
	if mh > vh {
		c.Y = e.Clamp(c.Y, vh/2-20, mh-vh/2)
	} else {
		c.Y = mh / 2
	}
	shake := w.Shake * g.Set.Shake
	if c.rng == nil {
		c.rng = e.NewRand(0x5ca1ab1e)
	}
	if shake > 0.1 {
		c.sx = (c.rng.Float()*2 - 1) * shake
		c.sy = (c.rng.Float()*2 - 1) * shake
	} else {
		c.sx, c.sy = 0, 0
	}
	dx, dy := g.drunkSway()
	c.sx += dx
	c.sy += dy
	w.Shake = math.Max(0, w.Shake-dt*18)
}

// roomFraming: inside a building the camera frames the room the way a
// handheld frames an interior map: centred when the room fits on screen,
// otherwise kept from showing more of the outside than it must.
func roomFraming(b *Building, tx, ty, zoom float64) (float64, float64) {
	vw := float64(ScreenW) / zoom
	vz := float64(ScreenH) / zoom / math.Sin(camPitch)
	x0, x1 := float64(b.X*TS), float64((b.X+b.W)*TS)
	if x1-x0 <= vw-TS {
		tx = (x0 + x1) / 2
	} else {
		tx = e.Clamp(tx, x0+vw/2-TS/2, x1-vw/2+TS/2)
	}
	// the back wall stands up out of the floor's top edge
	z0 := float64(b.Y*TS) - 2*storyH/math.Sin(camPitch)
	z1 := float64((b.Y+b.H)*TS) + 8
	lz := ty + 16
	if z1-z0 <= vz {
		lz = (z0 + z1) / 2
	} else {
		lz = e.Clamp(lz, z0+vz/2, z1-vz/2)
	}
	return tx, lz - 16
}

// ambient returns the light colour for a map at the current time.
func (g *Game) ambient(m *Map) (float64, float64, float64) {
	w := g.W
	if m.Under {
		return 0.34, 0.3, 0.38
	}
	type key struct{ h, r, gg, b float64 }
	keys := []key{{0, 0.24, 0.28, 0.5}, {4.5, 0.26, 0.29, 0.5}, {6, 0.88, 0.66, 0.6}, {7.5, 1, 0.96, 0.92}, {12, 1, 1, 1}, {17, 1, 0.97, 0.92}, {19, 1, 0.74, 0.56}, {20.5, 0.46, 0.42, 0.66}, {22, 0.26, 0.29, 0.52}, {24, 0.24, 0.28, 0.5}}
	h := w.solarHour() // the light keeps to the sun, not the clock
	var r, gg, b float64
	for i := 0; i < len(keys)-1; i++ {
		if h >= keys[i].h && h <= keys[i+1].h {
			t := (h - keys[i].h) / (keys[i+1].h - keys[i].h)
			r = e.Lerp(keys[i].r, keys[i+1].r, t)
			gg = e.Lerp(keys[i].gg, keys[i+1].gg, t)
			b = e.Lerp(keys[i].b, keys[i+1].b, t)
			break
		}
	}
	cl := w.Weather.Cloud*0.16 + w.Weather.Rain*0.14
	r, gg, b = r*(1-cl), gg*(1-cl), b*(1-cl*0.7)
	if f := w.frost(); f > 0 && !m.Indoor {
		// a hoarfrost morning: cold, pale, blue-white
		r, gg, b = r*(1-0.12*f), gg*(1-0.03*f), math.Min(1.12, b*(1+0.1*f))
	}
	if gl := w.skyGlow(); gl != 0 && !m.Indoor {
		if gl > 0 {
			// a red sky, sunset or dawn
			r, gg, b = math.Min(1.15, r*(1+0.14*gl)), gg*(1-0.08*gl), b*(1-0.14*gl)
		} else {
			// pale and watery: the colour drains out of it
			k := -gl
			avg := (r + gg + b) / 3
			r, gg, b = r+(avg-r)*0.45*k, gg+(avg-gg)*0.45*k, b+(avg*1.04-b)*0.45*k
		}
	}
	if ht := w.heat(); ht > 0 && !m.Indoor {
		// a scorcher: the light goes hard and golden
		r, gg, b = math.Min(1.1, r*(1+0.07*ht)), gg*(1+0.01*ht), b*(1-0.1*ht)
	}
	if m.Indoor {
		r, gg, b = r*0.7+0.1, gg*0.7+0.08, b*0.7+0.05
	}
	if g.W.nightSight() {
		// Night Sight: the dark lifts to a grey dusk
		lum := (r + gg + b) / 3
		if lum < 0.62 {
			k := 0.75 * (0.62 - lum) / 0.62
			r, gg, b = r+(0.6-r)*k, gg+(0.62-gg)*k, b+(0.66-b)*k
		}
	}
	return r, gg, b
}

func (g *Game) collectLights(m *Map, vx0, vy0, vw, vh float64) {
	R := g.R
	R.lights = R.lights[:0]
	w := g.W
	night := 1 - w.Daylight()
	add := func(x, y, r float64, c uint32, i float64) {
		if x+r < vx0 || y+r < vy0 || x-r > vx0+vw || y-r > vy0+vh || i <= 0.01 {
			return
		}
		R.lights = append(R.lights, light{x, y, r, c, i})
	}
	flick := func(seed int) float64 {
		return 0.85 + 0.15*math.Sin(g.Time*9+float64(seed)) + 0.05*math.Sin(g.Time*23+float64(seed)*3)
	}
	pb := g.playerBuilding()
	for _, o := range m.Objects {
		if o.Hidden || o.Light <= 0 {
			continue
		}
		if o.Bld >= 0 && w.Buildings[o.Bld] != pb && !m.Indoor {
			continue
		}
		lit := o.Lit
		if o.Kind == OLamp {
			lit = o.Lit || w.Weather.Fog > 0.4
		}
		if !lit {
			continue
		}
		in := 1.0
		if o.Kind == OCandle || o.Kind == OHearth || o.Kind == OFurnace || o.Kind == OCampfire || o.Kind == OOven || o.Kind == OStove {
			in = flick(o.ID)
		}
		strength := 0.35 + night*0.75
		if m.Under || m.Indoor || o.Bld >= 0 {
			strength = 0.6 + night*0.4
		}
		add(o.X, o.Y-20, o.Light, o.LightC, in*strength)
	}
	if !m.Indoor && night > 0.2 {
		for _, b := range w.bldsFor(m) {
			if b.Map != m || b.Ext == nil || b == pb {
				continue
			}
			ext := b.ext()
			bx, by := float64(b.X*TS+ext.OX*RS), float64(b.Y*TS+ext.OY*RS)
			if b.lit(w) {
				for _, win := range ext.Windows {
					add(bx+float64((win[0]+win[2]/2)*RS), by+float64((win[1]+win[3])*RS)+10, 46, 0xffc070, night*0.9)
				}
			}
			for _, l := range ext.Lanterns {
				add(bx+float64(l[0]*RS), by+float64(l[1]*RS)+8, 60, 0xffd080, night*flick(b.ID))
			}
		}
	}
	for _, f := range w.Fires {
		if f.Map == m {
			x, y := tileCenter(f.TX, f.TY)
			add(x, y, 90, 0xff8a30, flick(f.TX*7+f.TY))
		}
	}
	for _, p := range w.Projs {
		if p.Map == m {
			add(p.X, p.Y, 70, p.Col, 0.9)
		}
	}
	for _, a := range w.Actors {
		if a.Map != m || a.Removed {
			continue
		}
		if a.P != nil {
			if a.P.Glow > 0 {
				add(a.X, a.Y-16, 90+a.P.Glow*60, a.P.GlowC, 0.6+a.P.Glow*0.4)
			}
			if m.Under && (a.Inv.Count(ITorch) > 0 || a.P.Race == Lumen) {
				add(a.X, a.Y-14, 150, 0xffc080, 0.9)
			} else if m.Under || ((a.P.Race == Duskborn || a.P.Race == Hollowborn) && w.IsNight()) {
				add(a.X, a.Y-14, 70, 0xc0c8e0, 0.45)
			}
		}
		if a.Mon != nil && a.Mon.Corrupt {
			add(a.X, a.Y-10, 50, 0xa060ff, 0.5)
		}
		if a.Held == HTorch {
			add(a.X, a.Y-16, 110, 0xffb060, flick(a.ID))
		}
		if a.P != nil && a.P.Equip[SlotOff] == IRelicLantern {
			add(a.X, a.Y-16, 170, 0xb0e0ff, 0.9)
		}
	}
	for _, p := range w.Parts {
		if p.Glow && p.Map == m && len(R.lights) < 90 && p.Kind != PFirefly {
			add(p.X, p.Y-p.Z, 22, p.Col, p.Life/p.Max*0.6)
		}
		if p.Kind == PFirefly && p.Map == m && len(R.lights) < 120 {
			add(p.X, p.Y-p.Z, 16, 0xd0ff80, 0.5*night)
		}
	}
}

func (b *Building) lit(w *World) bool {
	if b.facade && b.Kind == BHouse {
		// a town's houses: people home of an evening, abed by midnight
		h := w.Hour()
		return (h > 17 || h < 0.5) && hash01("lit:"+b.Map.Town+":"+string(rune(b.X))+":"+string(rune(b.Y))) < 0.75
	}
	if b.Kind == BTavern || b.Kind == BWarden || b.Kind == BChapel {
		h := w.Hour()
		return h > 17 || h < 1
	}
	for _, r := range b.Residents {
		if !r.Sleeping && w.BuildingAt(r.Map, r.X, r.Y) == b {
			return true
		}
	}
	return false
}

// updateFades eases roofs away when the player is inside a building.
func (g *Game) updateFades(dt float64) {
	pb := g.playerBuilding()
	for _, b := range g.W.Buildings {
		target := 1.0
		if b == pb || b.Map.Indoor {
			target = 0
		}
		b.Fade = e.Approach(b.Fade, target, dt*5)
	}
}

func (g *Game) playerBuilding() *Building {
	p := g.focus()
	return g.W.BuildingAt(p.Map, p.X, p.Y)
}

// hiddenInside: people inside a building are hidden unless you're inside too.
func (g *Game) hiddenInside(m *Map, x, y float64) bool {
	if m.Indoor {
		return false
	}
	tx, ty := int(x)/TS, int(y)/TS
	bi := m.BldAt(tx, ty)
	if bi < 0 {
		return false
	}
	b := g.W.Buildings[bi]
	return b.Fade > 0.98
}

func ap(v float64) int { return int(math.Floor(v / RS)) }

// DrawWorld renders the current map into fb.
func (g *Game) DrawWorld(fb *Img) {
	g.R.use3D = !g.Set.Classic2D
	if g.R.use3D {
		g.DrawWorld3D(fb)
		return
	}
	w := g.W
	p := g.focus()
	m := p.Map
	R := g.R
	c := &g.Cam
	zoom := c.Zoom
	vw, vh := int(math.Ceil(float64(ScreenW)/RS/zoom)), int(math.Ceil(float64(ScreenH)/RS/zoom))
	if R.view == nil || R.view.W != vw || R.view.H != vh {
		R.view = e.NewImage(vw, vh)
		R.mask = make([]uint8, vw*vh)
	}
	view := R.view
	vx0 := ap(c.X+c.sx) - vw/2
	vy0 := ap(c.Y+c.sy) - vh/2
	R.vx0, R.vy0 = vx0, vy0
	R.ox, R.oy = vx0*RS, vy0*RS
	R.lens = lensAmount
	if g.Set.FlatCamera {
		R.lens = 0
	}
	if m.Ground == nil {
		BakeGround(m)
	}
	Rebake(m)
	view.CopyRegion(m.Ground, vx0, vy0, 0, 0, vw, vh, e.Hex(0x0b0a10))

	t := g.Time
	g.drawWater(view, m, vx0, vy0)
	g.drawPuddles2D(view, m, vx0, vy0)
	g.drawPrints2D(view, m, vx0, vy0)

	// fires on the ground
	for _, f := range w.Fires {
		if f.Map != m {
			continue
		}
		fx, fy := f.TX*AS-vx0, f.TY*AS-vy0
		for i := 0; i < 5; i++ {
			hx := fx + 2 + (i*3)%12
			h := 3 + int(4*(0.5+0.5*math.Sin(t*12+float64(i*3+f.TX))))
			for yy := 0; yy < h; yy++ {
				col := e.Hex(0xff7a20)
				if yy > h/2 {
					col = e.Hex(0xffd040)
				}
				view.Set(hx, fy+13-yy, col)
			}
		}
	}

	// shadows: sun-dependent tree shadows plus soft ovals under people
	for i := range R.mask {
		R.mask[i] = 0
	}
	day := w.Daylight()
	if !m.Indoor && !m.Under && day > 0.2 {
		k := (12.5 - w.Hour()) / 6 * 0.9
		for _, o := range m.Objects {
			if o.Hidden || o.Art == nil || (o.Kind != OTree && o.Kind != OWell && o.Kind != OLamp && o.Kind != OBanner && o.Kind != OStall) {
				continue
			}
			art := o.Art.seasonal()
			if ov := objOverride(o); ov != nil {
				art = ov
			}
			img := art.Frames[0]
			sx := ap(o.X) - art.OX - vx0
			sy := ap(o.Y) - art.OY - vy0
			if sx > vw+40 || sx+img.W < -40 || sy > vh+20 || sy+img.H < -20 {
				continue
			}
			baseY := art.OY
			for yy := 0; yy < img.H; yy++ {
				rel := float64(baseY - yy)
				if rel < 0 {
					continue
				}
				dy := sy + baseY - int(rel*0.42)
				dx := int(rel * k)
				if dy < 0 || dy >= vh {
					continue
				}
				for xx := 0; xx < img.W; xx++ {
					if img.Pix[yy*img.W+xx]>>24 > 100 {
						x := sx + xx + dx
						if x >= 0 && x < vw {
							R.mask[dy*vw+x] = 1
						}
					}
				}
			}
		}
	}
	for _, a := range w.Actors {
		if a.Map != m || a.Removed || a.Sleeping || g.hiddenInside(m, a.X, a.Y) {
			continue
		}
		sw := 10
		if a.Sheet != nil {
			sw = a.Sheet.W * 3 / 8
		}
		if a.Wolf != nil {
			sw = 12
		}
		if a.Pet != nil {
			sw = 8
		}
		cx, cy := ap(a.X)-vx0, ap(a.Y)-vy0
		hw := sw / 2
		for yy := -1; yy <= 1; yy++ {
			for xx := -hw; xx <= hw; xx++ {
				fx := float64(xx) / float64(hw)
				fy := float64(yy) / 1.6
				if fx*fx+fy*fy <= 1 {
					x, y := cx+xx, cy+yy
					if x >= 0 && y >= 0 && x < vw && y < vh {
						R.mask[y*vw+x] = 2
					}
				}
			}
		}
	}
	shadeAmt := 0.66 + (1-day)*0.22
	for i, v := range R.mask {
		if v == 1 {
			view.Pix[i] = e.Shade(view.Pix[i], shadeAmt+0.1)
		} else if v == 2 {
			view.Pix[i] = e.Shade(view.Pix[i], 0.62)
		}
	}

	// sprites, sorted by their base line
	R.draws = R.draws[:0]
	inView := func(x, y, w0, h0 int) bool { return x < vw && y < vh && x+w0 > 0 && y+h0 > 0 }
	for _, o := range m.Objects {
		if o.Hidden || o.Art == nil {
			continue
		}
		if o.Bld >= 0 && !m.Indoor && w.Buildings[o.Bld].Fade > 0.98 {
			continue
		}
		if o.Kind == OBed {
			// in layers, with whoever sleeps in it (beds.go)
			o := o
			R.draws = append(R.draws, drawable{y: o.Y + o.SortDY + 1, fn: func(view *Img) { g.bedDraw(view, o, vx0, vy0) }})
			continue
		}
		if o.Kind == OCradle {
			o := o
			R.draws = append(R.draws, drawable{y: o.Y, fn: func(view *Img) { g.cradleDraw(view, o, vx0, vy0) }})
			continue
		}
		art := o.Art.seasonal()
		sortUp, furn := 0.0, false
		if ov := objOverride(o); ov != nil {
			art = ov
		} else if fa, up := w.furnLook(o); fa != nil {
			art, sortUp, furn = fa, up, true // redrawn furniture (furniture.go)
		}
		fr := 0
		if len(art.Frames) > 1 {
			fr = int(o.Anim) % len(art.Frames)
			if o.Kind == OLamp {
				fr = 0
				if o.Lit || w.Weather.Fog > 0.4 {
					fr = 1 // lit by the lamplighter (or in fog)
				}
			}
		}
		img := art.Frames[fr]
		x, y := ap(o.X)-art.OX-vx0, ap(o.Y)-art.OY-vy0
		if !inView(x, y, img.W, img.H) {
			continue
		}
		opt := e.DrawOpt{}
		if o.HitT > 0 {
			opt.Flash = 160
		}
		if o.Flat && !furn {
			view.DrawEx(img, x, y, opt)
			continue
		}
		if o.Kind == OTree && p.Map == m {
			// see-through canopy when the player stands behind a tree
			if p.Y < o.Y && p.Y > o.Y-float64(art.OY*RS)+10 && math.Abs(p.X-o.X) < float64(art.OX*RS)-6 {
				opt.Alpha = 120
			}
		}
		R.draws = append(R.draws, drawable{y: o.Y + o.SortDY + sortUp, o: o, img: img, x: x, iy: y, opt: opt})
		if o.Over != nil && !furn {
			R.draws = append(R.draws, drawable{y: o.Y + 0.5, img: halfImg(o.Over, art == o.Art), x: x, iy: y})
		}
	}
	for _, b := range w.bldsFor(m) {
		if b.Map != m {
			continue
		}
		if b.Fade < 0.99 {
			bwImg := b.backWall()
			x, y := (b.X+1)*AS-vx0, b.Y*AS-vy0
			if inView(x, y, bwImg.W, bwImg.H) {
				R.draws = append(R.draws, drawable{y: float64((b.Y+2)*TS) - 0.5, img: bwImg, x: x, iy: y, opt: e.DrawOpt{Alpha: uint8(math.Max(1, 255*(1-b.Fade)))}})
			}
		}
		if b.Fade > 0.01 && b.Ext != nil {
			ext := b.ext()
			x, y := b.X*AS+ext.OX-vx0, b.Y*AS+ext.OY-vy0
			if inView(x, y, ext.Img.W, ext.Img.H) {
				a := uint8(255 * b.Fade)
				if a == 255 {
					a = 0
				}
				R.draws = append(R.draws, drawable{y: float64((b.Y + b.H) * TS), b: b, img: ext.Img, x: x, iy: y, opt: e.DrawOpt{Alpha: a}})
			}
		}
	}
	for _, a := range w.Actors {
		if a.Map != m || a.Removed || a.CarriedBy != nil {
			continue
		}
		if g.hiddenInside(m, a.X, a.Y) || w.inBedDrawn(a) || inCradleDrawn(a) || underground(a) {
			continue // (someone in bed is drawn with the bed)
		}
		img := g.actorFrame(a)
		if img == nil {
			continue
		}
		x, y := ap(a.X)-img.W/2-vx0, ap(a.Y)-img.H+1-vy0
		if a.Sleeping && a.Sheet != nil && a.Seat != nil && a.Seat.Kind == OBedroll {
			y = ap(a.Y-8) - img.H/2 - vy0
		}
		if ph, _ := w.bedPhase(a); ph == phSitEdge && a.Seat != nil {
			// sitting on the bed's edge before lying down
			y = ap(a.Seat.Y-20) - img.H + 1 - vy0
		}
		if a.KO && a.Sheet != nil {
			y = ap(a.Y) - img.H + 3 - vy0
		}
		if a.Swimming && a.Sheet != nil && !a.KO {
			// only head and shoulders above the water
			ch := img.H * 13 / 20
			img = img.Sub(0, 0, img.W, ch)
			y = ap(a.Y) - ch + 2 - vy0
			rx, ry := ap(a.X)-7-vx0, ap(a.Y)-1-vy0
			R.draws = append(R.draws, drawable{y: a.Y + 0.1, img: rippleImg(g.Time), x: rx, iy: ry})
		}
		if !inView(x, y, img.W, img.H) {
			continue
		}
		opt := e.DrawOpt{}
		if a.HurtT > 0 {
			opt.Flash = uint8(math.Min(255, a.HurtT*900))
		}
		if a.Iframe > 0 && a.Cb.Dodge > 0 {
			opt.Alpha = 200
		}
		if a.P != nil && a.P.Glow > 0.2 {
			opt.Tint = e.Mix(0xffffff, a.P.GlowC, a.P.Glow*0.3)
		}
		if a.Invisible > 0 {
			opt.Alpha = 70
		}
		sy := a.Y
		if air := a.airLift(); air > 0 {
			// up in the air (a duck flying): its shadow on the ground below
			up := int(air / kV)
			y -= up
			sw := img.W / 2
			R.draws = append(R.draws, drawable{y: a.Y - 0.5, fn: func(view *Img) {
				sx, sy := ap(a.X)-vx0, ap(a.Y)-vy0
				al := uint8(float64(max(12, 60-up)) * w.skyShadow())
				for k := -sw / 2; k <= sw/2; k++ {
					view.Blend(sx+k, sy, e.WithAlpha(0x10180c, al))
				}
			}})
		}
		if a.P != nil && a.P.flying() {
			y -= 7 + int(math.Sin(g.Time*6)*1.5)
		}
		if mountUnder(a) != nil {
			// up in the saddle, or behind it
			y -= 9
			if a.Dir == DirLeft || a.Dir == DirRight {
				y -= 1
			}
			sy = a.Y + 0.3
		}
		if a.Seat != nil && a.Seat.Kind == OChair && a.Seat.Spots[a.SeatSpot].Dir == DirUp {
			sy = a.Seat.Y + a.Seat.SortDY - 0.5
		}
		R.draws = append(R.draws, drawable{y: sy, a: a, img: img, x: x, iy: y, opt: opt})
	}
	// the birds about, each where it really is and as high (birdfolk.go)
	if p.Map == w.Over {
		for _, b := range w.LiveBirds {
			if !w.birdVisible(b) {
				continue
			}
			b := b
			R.draws = append(R.draws, drawable{y: b.Y + 0.2, fn: func(view *Img) { g.drawBird2D(view, b, vx0, vy0) }})
		}
	}
	sort.SliceStable(R.draws, func(i, j int) bool { return R.draws[i].y < R.draws[j].y })
	for _, d := range R.draws {
		if d.fn != nil {
			d.fn(view)
			continue
		}
		if d.a != nil && d.a.Sheet != nil && !d.a.Sleeping && carryingLittle(d.a) {
			g.drawCarriedBehind(view, d.a, vx0, vy0) // a baby on the back, the far side of them
		}
		view.DrawEx(d.img, d.x, d.iy, d.opt)
		if d.b != nil {
			g.drawBuildingOverlay(view, d.b, d.x, d.iy)
		}
		if d.a != nil && d.a.Sheet != nil && !d.a.Sleeping {
			g.drawCarried(view, d.a, vx0, vy0)
		}
	}
	// the player is never lost behind scenery
	if p.Map == m && p.Sheet != nil && !g.hiddenInside(m, p.X, p.Y) {
		img := g.actorFrame(p)
		x, y := ap(p.X)-img.W/2-vx0, ap(p.Y)-img.H+1-vy0
		occluded := false
		for _, d := range R.draws {
			if d.y > p.Y && d.a == nil && d.img != nil && (d.b != nil || (d.o != nil && (d.o.Kind == OTree || d.o.Kind == OCave))) {
				if x+img.W > d.x && x < d.x+d.img.W && y+img.H > d.iy && y < d.iy+d.img.H {
					px, py := ap(p.X)-vx0-d.x, ap(p.Y)-7-vy0-d.iy
					if px >= 0 && py >= 0 && px < d.img.W && py < d.img.H && d.img.Pix[py*d.img.W+px]>>24 > 100 {
						occluded = true
						break
					}
				}
			}
		}
		if occluded {
			view.DrawEx(img, x, y, e.DrawOpt{Solid: 0xf0f0ff, Alpha: 90})
		}
	}

	g.drawParticles(view, m, vx0, vy0)
	g.drawWeather(view, m)
	g.applyLighting(view, m, vx0, vy0)

	if w.Flash > 0 {
		f := w.Flash
		if g.Set.ReduceFlash {
			f *= 0.25
		}
		view.BlendRect(0, 0, vw, vh, e.WithAlpha(0xf0f4ff, uint8(e.Clamp(f*150, 0, 255))))
	}

	g.present(fb, view)
	g.drawOverlays(fb, m, float64(R.ox), float64(R.oy), zoom)
}

// drawWater animates open water with drifting highlight dashes.
func (g *Game) drawWater(view *Img, m *Map, vx0, vy0 int) {
	if m.WaterPx == nil {
		return
	}
	W := m.W * AS
	H := m.H * AS
	f := int(g.Time * 3)
	for y := 0; y < view.H; y++ {
		wy := y + vy0
		if wy < 0 || wy >= H {
			continue
		}
		row := m.WaterPx[wy*W:]
		vrow := view.Pix[y*view.W:]
		cy := wy / 6
		for x := 0; x < view.W; x++ {
			wx := x + vx0
			if wx < 0 || wx >= W || !row[wx] {
				continue
			}
			cx := (wx + (cy%2)*5) / 10
			h := int(e.Rnd01(cx, cy, 515) * 1000)
			ph := (f + h) % 6
			lx := (wx + (cy%2)*5) % 10
			ly := wy % 6
			start := h % 5
			if ly == 2 && ph < 3 && lx >= start+ph/2 && lx < start+3+ph/2 {
				vrow[x] = e.Lighten(vrow[x], 0.45)
			} else if ly == 3 && ph == 1 && lx == start+1 {
				vrow[x] = e.Lighten(vrow[x], 0.2)
			}
		}
	}
}

// drawCarried draws what a character is holding above their head or in
// their arms: an item icon, a prop or another person.
func (g *Game) drawCarried(view *Img, a *Actor, vx0, vy0 int) {
	if mountUnder(a) != nil {
		vy0 += 9 // up in the saddle with them (a little one held in front)
	}
	if a.Toy != toyNone {
		g.drawToy(view, a, ap(a.X)-vx0, ap(a.Y)-vy0)
	}
	if a.Carry != INone {
		ic := halfImg(Items[a.Carry].Icon, false)
		view.Draw(ic, ap(a.X)-ic.W/2-vx0, ap(a.Y)-a.Sheet.H-ic.H/2+4-vy0)
	}
	if a.Hauling != nil {
		art := a.Hauling.Art.scaled()
		img := art.Frames[0]
		view.Draw(img, ap(a.X)-img.W/2-vx0, ap(a.Y)-a.Sheet.H-img.H+8-vy0)
	}
	if c := a.CarryingActor; c != nil && c.Cuddled {
		// carried as their carrier's people carry babies (baby_carry.go)
		if img, pose := g.carriedLittle(a); img != nil {
			if !pose.behind {
				view.Draw(img, ap(a.X)+pose.dx-img.W/2-vx0, ap(a.Y)-a.Sheet.H+1+pose.row-img.H/2-vy0)
			}
			if st := carryStraps(&a.Sheet.Look, a.Dir, pose, carryCloth(a)); st != nil {
				view.Draw(st, ap(a.X)-st.W/2-vx0, ap(a.Y)-st.H+1-vy0)
			}
		}
	} else if a.CarryingActor != nil && a.CarryingActor.Sheet != nil {
		c := a.CarryingActor
		img := c.Sheet.Frame(AnKO, DirDown, 0, HNone)
		view.Draw(img, ap(a.X)-img.W/2-vx0, ap(a.Y)-a.Sheet.H-img.H/2+6-vy0)
	}
}

// drawCarriedBehind: a little one carried on the far side of someone, as
// seen (on their back, when they face you), drawn before them.
func (g *Game) drawCarriedBehind(view *Img, a *Actor, vx0, vy0 int) {
	if mountUnder(a) != nil {
		vy0 += 9
	}
	if img, pose := g.carriedLittle(a); img != nil && pose.behind {
		view.Draw(img, ap(a.X)+pose.dx-img.W/2-vx0, ap(a.Y)-a.Sheet.H+1+pose.row-img.H/2-vy0)
	}
}

func (g *Game) drawParticles(view *Img, m *Map, vx0, vy0 int) {
	w := g.W
	vw, vh := view.W, view.H
	for _, pt := range w.Parts {
		if pt.Map != m {
			continue
		}
		x, y := ap(pt.X)-vx0, ap(pt.Y-pt.Z)-vy0
		if x < -10 || y < -10 || x > vw+10 || y > vh+10 {
			continue
		}
		a := pt.Life / pt.Max
		switch pt.Kind {
		case PBreath:
			drawBreath(view, x, y, pt)
		case PBolt:
			c := e.Hex(pt.Col)
			if pt.Life/pt.Max < 0.4 {
				c = e.WithAlpha(pt.Col, 140)
			}
			view.Blend(x, y, c)
			view.Blend(x+1, y, c)
			view.Blend(x, y+1, c)
			view.Blend(x-1, y, e.WithAlpha(0xb8b0ff, 120))
			view.Blend(x+2, y, e.WithAlpha(0xb8b0ff, 120))
		case PSmoke, PSteam:
			al := uint8(e.Clamp(a*120, 0, 255))
			col := e.WithAlpha(0x8a8a92, al)
			if pt.Kind == PSteam {
				col = e.WithAlpha(0xf0f0f0, al)
			}
			r := int(pt.Size / 2)
			view.FillEllipse(x-r, y-r, 2*r+1, 2*r+1, col)
		case PNote:
			col := e.WithAlpha(pt.Col, uint8(a*255))
			view.Set(x, y, col)
			view.VLine(x+1, y-3, y, col)
			view.Set(x+2, y-3, col)
		case PHeart:
			col := e.WithAlpha(0xff6a8a, uint8(a*255))
			view.Set(x-1, y-1, col)
			view.Set(x+1, y-1, col)
			view.Set(x, y, col)
		case PRing:
			r := int(pt.Size / 2)
			col := e.WithAlpha(pt.Col, uint8(a*200))
			for i := 0; i < 24; i++ {
				an := float64(i) / 24 * math.Pi * 2
				view.Blend(x+int(math.Cos(an)*float64(r)), y+int(math.Sin(an)*float64(r)*0.5), col)
			}
		case PBird:
			col := e.Hex(0x2a2a34)
			f := int(pt.Life*10) % 2
			view.Set(x, y, col)
			view.Set(x-1, y-f, col)
			view.Set(x+1, y-f, col)
		case PMist:
			// a low, soft bank of mist: faint at its birth and death
			fade := math.Min(1, math.Min(pt.Life, pt.Max-pt.Life)/4)
			col := e.WithAlpha(0xe8eef4, uint8(46*fade))
			r := int(pt.Size / 2)
			view.FillEllipse(x-r, y-r/3, 2*r+1, r*2/3+1, col)
			view.FillEllipse(x-r/2, y-r/4-1, r+1, r/2+1, col)
		case PLantern:
			// a paper lantern rising: warm paper, a bright heart
			fade := math.Min(1, pt.Life/6)
			paper := e.WithAlpha(0xffa040, uint8(220*fade))
			heart := e.WithAlpha(0xfff0b0, uint8(255*fade))
			view.Blend(x, y, paper)
			view.Blend(x+1, y, paper)
			view.Blend(x, y+1, heart)
			view.Blend(x+1, y+1, paper)
			view.Blend(x, y+2, paper)
			view.Blend(x+1, y+2, paper)
		case PGoose:
			// a grey goose seen from below: long neck forward, slow wingbeats
			col, dark := e.Hex(0x2e2e36), e.Hex(0x141418)
			f := int(pt.Life*3+pt.Size) % 2
			nx := 1
			if pt.VX < 0 {
				nx = -1
			}
			view.Set(x, y, col)
			view.Set(x+nx, y, col)
			view.Set(x+nx*2, y, col)
			view.Set(x+nx*3, y, dark) // the black head
			view.Set(x-nx, y, col)    // tail
			// seen from below: wings out either side of the shoulder,
			// sweeping back on the downstroke
			span := 2 + f
			for k := 1; k <= span; k++ {
				wx := x + nx - nx*(k-1) // swept back, an arrowhead from below
				view.Set(wx, y-k, col)
				view.Set(wx, y+k, col)
			}
		case PBat:
			col := e.Hex(0x1c1820)
			f := int(pt.Life*16) % 2 // quick, fluttering wingbeats
			view.Set(x, y, col)
			view.Set(x, y+1, col)
			view.Set(x-1, y-f, col)
			view.Set(x+1, y-f, col)
			view.Set(x-2, y-1+f*2, col)
			view.Set(x+2, y-1+f*2, col)
		default:
			col := e.WithAlpha(pt.Col, uint8(e.Clamp(a*255+60, 0, 255)))
			view.Blend(x, y, col)
		}
	}
	for _, pr := range w.Projs {
		if pr.Map != m {
			continue
		}
		x, y := ap(pr.X)-vx0, ap(pr.Y)-vy0-5
		r := int(pr.Radius / 2)
		view.FillCircle(x, y, r+1, e.WithAlpha(pr.Col, 120))
		view.FillCircle(x, y, max(r, 1), pr.Col|0xFF000000)
		view.Set(x, y, e.Hex(0xffffff))
	}
}

func (g *Game) drawBuildingOverlay(view *Img, b *Building, x, y int) {
	w := g.W
	night := 1 - w.Daylight()
	ext := b.ext()
	if night > 0.25 && b.lit(w) && b.Fade > 0.5 {
		a := uint8(e.Clamp(night*230*b.Fade, 0, 230))
		for _, win := range ext.Windows {
			view.BlendRect(x+win[0], y+win[1], win[2], win[3], e.WithAlpha(0xffc860, a))
		}
	}
	for i, d := range ext.Doors {
		if i < len(b.DoorOpen) && b.DoorOpen[i] > 0 {
			view.BlendRect(x+d[0]+1, y+d[1]+2, d[2]-2, d[3]-2, e.WithAlpha(0x140e10, uint8(e.Clamp(b.DoorOpen[i]*255, 0, 255))))
		}
	}
}

func (g *Game) actorFrame(a *Actor) *Img {
	if a.Pet != nil {
		return petFrame(a)
	}
	if a.Boat != nil {
		return boatFrame(a)
	}
	if a.Cart != nil {
		return cartFrame(a)
	}
	if a.Wild != nil {
		return wildFrame(a)
	}
	if a.Bug != nil {
		return bugFrame(a)
	}
	if a.Hawk != nil {
		return hawkFrame(a)
	}
	if a.Sheet != nil && a.Seat != nil && a.Seat.Kind == OBed {
		if ph, _ := g.W.bedPhase(a); ph == phSitEdge {
			return a.Sheet.Frame(AnSit, DirDown, 0, HNone)
		}
	}
	if a.Sheet != nil && a.Seat == nil && a.bedOut > 0 && !a.Moving {
		if since := g.W.Clock - a.bedOut; since >= 0 && since < bedStretT {
			return a.Sheet.Frame(AnCheer, DirDown, 0, HNone) // a stretch, on getting up
		}
	}
	if a.InBoat != nil && a.Sheet != nil && a.Anim != AnFish {
		return a.Sheet.Frame(AnSit, a.Dir, 0, HNone)
	}
	if a.Horse != nil {
		f := 0
		if a.Moving {
			f = int(a.AnimT*8) % 4
		}
		return mountSheet(a.Horse.Kind, a.Horse.Coat).frame(a.Dir, f)
	}
	if a.Riding != nil && a.Sheet != nil && a.hopDur > 0 {
		return a.Sheet.Frame(AnJump, a.Dir, 1, HNone) // swinging up
	}
	if h := mountUnder(a); h != nil && a.Sheet != nil {
		// in the saddle (or up behind it), rising and falling with her stride
		f := 0
		if h.Moving || a.Moving {
			f = int(h.AnimT*8) % 4
		}
		held := HNone
		if a.Held == HSpear || a.Held == HTorch {
			held = a.Held // a lance at the lists, a torch on the road at night
		}
		return a.Sheet.Frame(AnRide, a.Dir, f, held)
	}
	if form := formOf(a); form != "" && a.Wolf == nil {
		// in a shape magic gave them (threads_fx.go)
		f := 0
		if a.Moving {
			f = int(a.AnimT*10) % 4
		}
		if a.Cb.AtkT > 0 {
			f = 4
		}
		if a.HurtT > 0 {
			f = 5
		}
		eye := uint32(0xf0d060)
		if a.P != nil {
			eye = AffColor[a.P.Aff%NumAff]
		}
		return formSheet(form, eye).frame(a.Dir, f)
	}
	if a.Wolf != nil {
		f := 0
		if a.Moving {
			f = int(a.AnimT*10) % 4
		}
		if a.Mon != nil && a.Mon.State == MLunge {
			f = 4
		}
		if a.HurtT > 0 {
			f = 5
		}
		return a.Wolf.frame(a.Dir, f)
	}
	if a.Sheet == nil {
		return nil
	}
	an := a.Anim
	if a.Sleeping {
		an = AnSleep
	}
	if a.KO {
		an = AnKO
	}
	if an2, f, ok := movementAnim(a, an); ok {
		return a.Sheet.Frame(an2, a.Dir, f, a.Held)
	}
	if a.CarryingActor != nil || a.Hauling != nil {
		if a.Moving {
			an = AnCarry
		} else {
			an = AnCarry
		}
	}
	return a.Sheet.Frame(an, a.Dir, a.Frame(), a.Held)
}

func (g *Game) applyLighting(view *Img, m *Map, vx0, vy0 int) {
	R := g.R
	vw, vh := view.W, view.H
	lw, lh := vw/lightCell+2, vh/lightCell+2
	if R.lw != lw || R.lh != lh {
		R.lw, R.lh = lw, lh
		R.lr = make([]float32, lw*lh)
		R.lg = make([]float32, lw*lh)
		R.lb = make([]float32, lw*lh)
	}
	ar, ag, ab := g.ambient(m)
	pb := g.playerBuilding()
	if pb == nil && !m.Indoor && !m.Under {
		ar, ag, ab = g.W.moonTint(ar, ag, ab)
	}
	g.collectLights(m, float64(vx0*RS), float64(vy0*RS), float64(vw*RS), float64(vh*RS))
	if ar > 0.97 && ag > 0.97 && ab > 0.97 && len(R.lights) == 0 && pb == nil {
		return
	}
	for j := 0; j < lh; j++ {
		for i := 0; i < lw; i++ {
			k := j*lw + i
			r, gg, b := ar, ag, ab
			if pb != nil && !m.Indoor {
				tx, ty := (vx0+i*lightCell)/AS, (vy0+j*lightCell)/AS
				if m.BldAt(tx, ty) == pb.ID {
					r, gg, b = r*0.72+0.08, gg*0.72+0.07, b*0.72+0.05
				}
			}
			R.lr[k], R.lg[k], R.lb[k] = float32(r), float32(gg), float32(b)
		}
	}
	for _, l := range R.lights {
		cx, cy := (l.x/RS-float64(vx0))/lightCell, (l.y/RS-float64(vy0))/lightCell
		rr := l.r / RS / lightCell
		lr, lg, lb := float64(l.c>>16&255)/255, float64(l.c>>8&255)/255, float64(l.c&255)/255
		i0, i1 := max(0, int(cx-rr)), min(lw-1, int(cx+rr))
		j0, j1 := max(0, int(cy-rr)), min(lh-1, int(cy+rr))
		for j := j0; j <= j1; j++ {
			for i := i0; i <= i1; i++ {
				dx, dy := float64(i)-cx, (float64(j)-cy)*1.2
				d := math.Sqrt(dx*dx+dy*dy) / rr
				if d >= 1 {
					continue
				}
				f := (1 - d) * (1 - d) * l.i
				k := j*lw + i
				R.lr[k] += float32(lr * f)
				R.lg[k] += float32(lg * f)
				R.lb[k] += float32(lb * f)
			}
		}
	}
	rowR := make([]float32, lw)
	rowG := make([]float32, lw)
	rowB := make([]float32, lw)
	cap13 := func(v float32) float32 {
		if v > 1.3 {
			return 1.3
		}
		return v
	}
	for y := 0; y < vh; y++ {
		fy := float32(y) / lightCell
		j := int(fy)
		ty := fy - float32(j)
		if j >= lh-1 {
			j, ty = lh-2, 1
		}
		k0, k1 := j*lw, (j+1)*lw
		for i := 0; i < lw; i++ {
			rowR[i] = cap13(R.lr[k0+i] + (R.lr[k1+i]-R.lr[k0+i])*ty)
			rowG[i] = cap13(R.lg[k0+i] + (R.lg[k1+i]-R.lg[k0+i])*ty)
			rowB[i] = cap13(R.lb[k0+i] + (R.lb[k1+i]-R.lb[k0+i])*ty)
		}
		row := view.Pix[y*vw : y*vw+vw]
		for x := range row {
			i := x / lightCell
			tx := float32(x%lightCell) / lightCell
			if i >= lw-1 {
				i, tx = lw-2, 1
			}
			lr := rowR[i] + (rowR[i+1]-rowR[i])*tx
			lg := rowG[i] + (rowG[i+1]-rowG[i])*tx
			lb := rowB[i] + (rowB[i+1]-rowB[i])*tx
			c := row[x]
			r := float32(c>>16&255) * lr
			gg := float32(c>>8&255) * lg
			b := float32(c&255) * lb
			if r > 255 {
				r = 255
			}
			if gg > 255 {
				gg = 255
			}
			if b > 255 {
				b = 255
			}
			row[x] = 0xFF000000 | uint32(r)<<16 | uint32(gg)<<8 | uint32(b)
		}
	}
}

// drawWeather: rain, snow and fog over the view; whether it drew any.
func (g *Game) drawWeather(view *Img, m *Map) bool {
	w := g.W
	if m.Indoor || m.Under {
		return false
	}
	drew := false
	pb := g.playerBuilding()
	rain := w.Weather.Rain
	snowing := w.Weather.Snow > 0.02
	if rain > 0.02 && !snowing {
		drew = true
		n := int(rain * 110)
		if pb != nil {
			n /= 6
		}
		wind := w.Weather.Wind * 3
		for i := 0; i < n; i++ {
			bx := e.Rnd01(i, 1, 77) * float64(view.W+30)
			by := e.Rnd01(i, 2, 77) * float64(view.H+30)
			sp := 210 + e.Rnd01(i, 3, 77)*80
			y := math.Mod(by+g.Time*sp, float64(view.H+30)) - 15
			x := math.Mod(bx+g.Time*sp*wind/20, float64(view.W+30)) - 15
			view.Line(int(x), int(y), int(x+wind), int(y+4), e.WithAlpha(0xc8d8f0, 120))
		}
		for i := 0; i < n/5; i++ {
			ph := math.Mod(g.Time*3+e.Rnd01(i, 5, 9), 1)
			x := int(e.Rnd01(i, int(g.Time*3+e.Rnd01(i, 5, 9)), 11) * float64(view.W))
			y := int(e.Rnd01(i, int(g.Time*3+e.Rnd01(i, 5, 9)), 12) * float64(view.H))
			if ph < 0.25 {
				view.Blend(x-1, y, e.WithAlpha(0xe0ecff, 140))
				view.Blend(x+1, y, e.WithAlpha(0xe0ecff, 140))
			}
		}
	}
	if snowing {
		drew = true
		n := int(w.Weather.Snow * 140)
		if pb != nil {
			n /= 6
		}
		for i := 0; i < n; i++ {
			bx := e.Rnd01(i, 1, 79) * float64(view.W+20)
			by := e.Rnd01(i, 2, 79) * float64(view.H+20)
			sp := 18 + e.Rnd01(i, 3, 79)*16
			y := math.Mod(by+g.Time*sp, float64(view.H+20)) - 10
			x := math.Mod(bx+math.Sin(g.Time*1.3+float64(i))*4+g.Time*w.Weather.Wind*8, float64(view.W+20)) - 10
			c := e.WithAlpha(0xffffff, 220)
			view.Blend(int(x), int(y), c)
			if i%3 == 0 {
				view.Blend(int(x)+1, int(y), e.WithAlpha(0xffffff, 140))
			}
		}
	}
	if w.Weather.Fog > 0.05 {
		drew = true
		f := w.Weather.Fog
		const bs = 4
		for y := 0; y < view.H; y += bs {
			for x := 0; x < view.W; x += bs {
				n := e.ValueNoise((float64(x+g.R.vx0)+g.Time*3)*0.024, float64(y+g.R.vy0)*0.036, 5)
				a := uint8(e.Clamp((n*0.8+0.2)*f*150, 0, 200))
				view.BlendRect(x, y, bs, bs, e.WithAlpha(0xd8dce4, a))
			}
		}
	}
	return drew
}

// present scales the view into the framebuffer through the camera lens.
func (g *Game) present(fb, view *Img) {
	R := g.R
	vw, vh := view.W, view.H
	L := R.lens
	R.lensK = float64(ScreenW) / float64(vw)
	cxv := float64(vw) / 2
	for Y := 0; Y < ScreenH; Y++ {
		v := (float64(Y) + 0.5) / float64(ScreenH)
		sy := float64(vh) * (v + L*v*(1-v))
		s := 1 - L*v
		row := int(sy)
		if row >= vh {
			row = vh - 1
		}
		a0 := cxv * (1 - s)
		step := s * float64(vw) / float64(ScreenW)
		src := view.Pix[row*vw : row*vw+vw]
		dst := fb.Pix[Y*ScreenW : Y*ScreenW+ScreenW]
		fx := int64((a0 + 0.5*step) * 65536)
		st := int64(step * 65536)
		for X := range dst {
			i := int(fx >> 16)
			if i >= vw {
				i = vw - 1
			}
			dst[X] = src[i]
			fx += st
		}
	}
}

// worldToScreen converts world coordinates to framebuffer coordinates,
// following the camera lens.
func (g *Game) worldToScreen(x, y float64) (int, int) {
	return g.worldToScreenUp(x, y, 0)
}

// worldToScreenUp: a point up (in screen terms, as world units) above the
// ground at x,y, e.g. over someone's head.
func (g *Game) worldToScreenUp(x, y, up float64) (int, int) {
	R := g.R
	if R.use3D && R.s3 != nil && g.W != nil {
		m := g.focus().Map
		sx, sy, _ := R.s3.cam.Project(x, m.GroundY(x, y), y)
		return int(sx * 2), int(sy*2 - up*g.Cam.Zoom)
	}
	y -= up
	if R.view == nil {
		return 0, 0
	}
	vw, vh := float64(R.view.W), float64(R.view.H)
	px := x/RS - float64(R.vx0)
	py := y/RS - float64(R.vy0)
	L := R.lens
	v := py / vh
	if L > 0 {
		d := (1+L)*(1+L) - 4*L*py/vh
		if d < 0 {
			d = 0
		}
		v = ((1 + L) - math.Sqrt(d)) / (2 * L)
	}
	s := 1 - L*v
	cxv := vw / 2
	X := (px - cxv*(1-s)) * float64(ScreenW) / (s * vw)
	return int(X), int(v * float64(ScreenH))
}

func (g *Game) screenToWorld(sx, sy int) (float64, float64) {
	R := g.R
	if R.use3D && R.s3 != nil && g.W != nil {
		p := g.focus()
		x, z, ok := R.s3.cam.Unproject(float64(sx)/2, float64(sy)/2, p.Map.GroundY(p.X, p.Y))
		if ok {
			return x, z
		}
		return p.X, p.Y
	}
	if R.view == nil {
		return 0, 0
	}
	vw, vh := float64(R.view.W), float64(R.view.H)
	L := R.lens
	v := (float64(sy) + 0.5) / float64(ScreenH)
	py := vh * (v + L*v*(1-v))
	s := 1 - L*v
	px := vw/2*(1-s) + float64(sx)*s*vw/float64(ScreenW)
	return (px + float64(R.vx0)) * RS, (py + float64(R.vy0)) * RS
}

// ---------------------------------------------------------------------------
// Art not yet redrawn for the 16px grid is converted from its 32px painting
// by a majority-colour 2x2 reduction that keeps dark outlines.

func (a *Art) scaled() *Art {
	if a.Native {
		return a
	}
	if a.half == nil {
		h := &Art{Native: true, OX: (a.OX + 1) / 2, OY: (a.OY + 1) / 2}
		for _, f := range a.Frames {
			h.Frames = append(h.Frames, halfImg(f, false))
		}
		a.half = h
	}
	return a.half
}

var halfCache = map[*Img]*Img{}

// halfImg reduces a 2x painting; native images are returned unchanged.
func halfImg(src *Img, native bool) *Img {
	if native || src == nil {
		return src
	}
	if h, ok := halfCache[src]; ok {
		return h
	}
	W, H := (src.W+1)/2, (src.H+1)/2
	out := e.NewImage(W, H)
	var cols [4]uint32
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			n := 0
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					sx, sy := x*2+dx, y*2+dy
					if sx < src.W && sy < src.H {
						c := src.Pix[sy*src.W+sx]
						if c>>24 > 127 {
							cols[n] = c
							n++
						}
					}
				}
			}
			if n < 2 {
				continue
			}
			best, bestN := cols[0], 0
			for i := 0; i < n; i++ {
				k := 0
				for j := 0; j < n; j++ {
					if cols[j] == cols[i] {
						k++
					}
				}
				if k > bestN || k == bestN && lum(cols[i]) < lum(best) {
					best, bestN = cols[i], k
				}
			}
			out.Pix[y*W+x] = best
		}
	}
	halfCache[src] = out
	return out
}

func lum(c uint32) int { return int(c>>16&255)*3 + int(c>>8&255)*6 + int(c&255) }

// ext returns the building exterior in art pixels.
func (b *Building) ext() *ExteriorArt {
	if b.Ext.Native {
		if CurrentGroundPal.Snowy && !b.Map.Indoor && !b.Map.Under {
			if b.extSnow == nil {
				b.extSnow = PaintExteriorDS(b.W, b.H, b.Doors, b.Windows, b.Style, true)
			}
			return b.extSnow
		}
		return b.Ext
	}
	if b.extHalf == nil {
		x := b.Ext
		h := &ExteriorArt{Img: halfImg(x.Img, false), OX: x.OX / 2, OY: x.OY / 2, ChimneyX: x.ChimneyX / 2, ChimneyY: x.ChimneyY / 2, Native: true}
		for _, r := range x.Windows {
			h.Windows = append(h.Windows, [4]int{r[0] / 2, r[1] / 2, r[2] / 2, r[3] / 2})
		}
		for _, r := range x.Doors {
			h.Doors = append(h.Doors, [4]int{r[0] / 2, r[1] / 2, r[2] / 2, r[3] / 2})
		}
		for _, l := range x.Lanterns {
			h.Lanterns = append(h.Lanterns, [2]int{l[0] / 2, l[1] / 2})
		}
		b.extHalf = h
	}
	return b.extHalf
}

func (b *Building) backWall() *Img {
	if b.BackNative {
		return b.BackWall
	}
	return halfImg(b.BackWall, false)
}

var ripples [2]*Img

// rippleImg is the ring of water around a swimmer.
func rippleImg(t float64) *Img {
	if ripples[0] == nil {
		for f := 0; f < 2; f++ {
			m := e.NewImage(14, 5)
			c := e.WithAlpha(0xe8f4ff, uint32ToAlpha(200-f*60))
			// an ellipse outline, drawn point by point
			cx, cy, rx, ry := 6.5, 2.0, 6.5-float64(f), 2.0
			for i := 0; i < 48; i++ {
				a := float64(i) / 48 * 2 * math.Pi
				m.Set(int(math.Round(cx+math.Cos(a)*rx)), int(math.Round(cy+math.Sin(a)*ry)), c)
			}
			ripples[f] = m
		}
	}
	return ripples[int(t*3)%2]
}

func uint32ToAlpha(v int) uint8 { return uint8(max(0, min(255, v))) }
