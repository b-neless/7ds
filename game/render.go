package game

import (
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

type Camera struct {
	X, Y      float64
	Zoom      float64
	TZoom     float64
	sx, sy    float64
	init      bool
}

type drawable struct {
	y   float64
	o   *Object
	a   *Actor
	b   *Building
	bw  bool // back wall
	img *Img
	x   int
	iy  int
	opt e.DrawOpt
}

type Renderer struct {
	view    *Img
	lr, lg  []float32
	lb      []float32
	lw, lh  int
	mask    []uint8
	draws   []drawable
	lights  []light
	ox, oy  int
}

type light struct {
	x, y, r   float64
	c         uint32
	i         float64
}

const lightCell = 4

func (g *Game) updateCamera(dt float64) {
	w := g.W
	p := w.Player
	c := &g.Cam
	if c.Zoom == 0 {
		c.Zoom, c.TZoom = 1, 1
	}
	c.Zoom = e.Approach(c.Zoom, c.TZoom, dt*2.5)
	tx, ty := p.X, p.Y-16
	// look-ahead in the facing direction
	tx += p.AimX * 26
	ty += p.AimY * 18
	if !c.init {
		c.X, c.Y = tx, ty
		c.init = true
	}
	k := 1 - math.Exp(-dt*5)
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
	if shake > 0.1 {
		c.sx = (w.Rng.Float()*2 - 1) * shake
		c.sy = (w.Rng.Float()*2 - 1) * shake
	} else {
		c.sx, c.sy = 0, 0
	}
	w.Shake = math.Max(0, w.Shake-dt*18)
}

// ambient returns the light colour for a map at the current time.
func (g *Game) ambient(m *Map) (float64, float64, float64) {
	w := g.W
	if m.Under {
		return 0.3, 0.27, 0.34
	}
	type key struct{ h, r, gg, b float64 }
	keys := []key{{0, 0.2, 0.24, 0.42}, {4.5, 0.22, 0.25, 0.42}, {6, 0.85, 0.6, 0.55}, {7.5, 1, 0.95, 0.9}, {12, 1, 1, 1}, {17, 1, 0.96, 0.9}, {19, 1, 0.7, 0.52}, {20.5, 0.42, 0.38, 0.6}, {22, 0.22, 0.25, 0.45}, {24, 0.2, 0.24, 0.42}}
	h := w.Hour()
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
	cl := w.Weather.Cloud*0.18 + w.Weather.Rain*0.15
	r, gg, b = r*(1-cl), gg*(1-cl), b*(1-cl*0.7)
	if m.Indoor {
		r, gg, b = r*0.7+0.08, gg*0.7+0.06, b*0.7+0.04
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
	flick := func(seed int) float64 { return 0.85 + 0.15*math.Sin(g.Time*9+float64(seed)) + 0.05*math.Sin(g.Time*23+float64(seed)*3) }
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
			lit = night > 0.3 || w.Weather.Fog > 0.4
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
	// windows glow at night; door lanterns
	if !m.Indoor && night > 0.2 {
		for _, b := range w.Buildings {
			if b.Map != m || b.Ext == nil || b == pb {
				continue
			}
			if b.lit(w) {
				for _, win := range b.Ext.Windows {
					add(float64(b.X*TS+b.Ext.OX+win[0]+win[2]/2), float64(b.Y*TS+b.Ext.OY+win[1]+win[3]+10), 46, 0xffc070, night*0.9)
				}
			}
			for _, l := range b.Ext.Lanterns {
				add(float64(b.X*TS+b.Ext.OX+l[0]), float64(b.Y*TS+b.Ext.OY+l[1]+8), 60, 0xffd080, night*flick(b.ID))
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
			} else if m.Under || (a.P.Race == Duskborn && w.IsNight()) {
				add(a.X, a.Y-14, 70, 0xc0c8e0, 0.45)
			}
		}
		if a.Mon != nil && a.Mon.Corrupt {
			add(a.X, a.Y-10, 50, 0xa060ff, 0.5)
		}
		if a.Held == HTorch {
			add(a.X, a.Y-16, 110, 0xffb060, flick(a.ID))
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

func (g *Game) playerBuilding() *Building {
	p := g.W.Player
	return g.W.BuildingAt(p.Map, p.X, p.Y)
}

// actorVisible: people inside a building are hidden unless you're inside too.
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

// DrawWorld renders the current map into fb.
func (g *Game) DrawWorld(fb *Img) {
	w := g.W
	p := w.Player
	m := p.Map
	R := g.R
	c := &g.Cam
	zoom := c.Zoom
	vw, vh := int(math.Ceil(float64(ScreenW)/zoom)), int(math.Ceil(float64(ScreenH)/zoom))
	if R.view == nil || R.view.W != vw || R.view.H != vh {
		R.view = e.NewImage(vw, vh)
		R.mask = make([]uint8, vw*vh)
	}
	view := R.view
	vx0 := int(math.Round(c.X+c.sx)) - vw/2
	vy0 := int(math.Round(c.Y+c.sy)) - vh/2
	R.ox, R.oy = vx0, vy0
	Rebake(m)
	view.CopyRegion(m.Ground, vx0, vy0, 0, 0, vw, vh, e.Hex(0x0b0a10))

	// animated water
	t := g.Time
	W := m.W * TS
	if m.WaterPx != nil {
		for y := 0; y < vh; y++ {
			wy := y + vy0
			if wy < 0 || wy >= m.H*TS {
				continue
			}
			row := m.WaterPx[wy*W:]
			vrow := view.Pix[y*vw:]
			fy := float64(wy)
			for x := 0; x < vw; x++ {
				wx := x + vx0
				if wx < 0 || wx >= W || !row[wx] {
					continue
				}
				fx := float64(wx)
				wave := math.Sin(fx*0.19+t*1.6+math.Sin(fy*0.11+t*0.8)*2) + math.Sin(fy*0.33-t*1.1+fx*0.04)
				if wave > 1.62 {
					vrow[x] = e.Lighten(vrow[x], 0.4)
				} else if wave > 1.35 {
					vrow[x] = e.Lighten(vrow[x], 0.15)
				} else if wave < -1.55 {
					vrow[x] = e.Shade(vrow[x], 0.9)
				}
			}
		}
	}

	pb := g.playerBuilding()
	for _, b := range w.Buildings {
		target := 1.0
		if b == pb || b.Map.Indoor {
			target = 0
		}
		b.Fade = e.Approach(b.Fade, target, 1.0/60*5)
	}

	// fires on the ground
	for _, f := range w.Fires {
		if f.Map != m {
			continue
		}
		fx, fy := f.TX*TS-vx0, f.TY*TS-vy0
		for i := 0; i < 6; i++ {
			hx := fx + 4 + (i*5)%24
			h := 6 + int(6*(0.5+0.5*math.Sin(t*12+float64(i*3+f.TX))))
			for yy := 0; yy < h; yy++ {
				col := e.Hex(0xff7a20)
				if yy > h/2 {
					col = e.Hex(0xffd040)
				}
				view.Set(hx, fy+26-yy, col)
				view.Set(hx+1, fy+26-yy, col)
			}
		}
	}

	// shadows: sun-dependent tree shadows plus blob shadows under people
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
			img := o.Art.Frames[0]
			sx := int(o.X) - o.Art.OX - vx0
			sy := int(o.Y) - o.Art.OY - vy0
			if sx > vw+80 || sx+img.W < -80 || sy > vh+40 || sy+img.H < -40 {
				continue
			}
			baseY := o.Art.OY
			for yy := 0; yy < img.H; yy += 1 {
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
		sw := 14.0
		if a.Sheet != nil {
			sw = float64(a.Sheet.W) * 0.45
		}
		if a.Wolf != nil {
			sw = 22
		}
		cx, cy := int(a.X)-vx0, int(a.Y)-vy0
		hw := int(sw / 2)
		for yy := -2; yy <= 2; yy++ {
			for xx := -hw; xx <= hw; xx++ {
				fx := float64(xx) / float64(hw)
				fy := float64(yy) / 2.5
				if fx*fx+fy*fy <= 1 {
					x, y := cx+xx, cy+yy
					if x >= 0 && y >= 0 && x < vw && y < vh {
						R.mask[y*vw+x] = 2
					}
				}
			}
		}
	}
	shadeAmt := 0.62 + (1-day)*0.25
	for i, v := range R.mask {
		if v == 1 {
			view.Pix[i] = e.Shade(view.Pix[i], shadeAmt+0.12)
		} else if v == 2 {
			view.Pix[i] = e.Shade(view.Pix[i], 0.6)
		}
	}

	// flat props (rugs, flower beds)
	R.draws = R.draws[:0]
	inView := func(x, y, w0, h0 int) bool { return x < vw && y < vh && x+w0 > 0 && y+h0 > 0 }
	for _, o := range m.Objects {
		if o.Hidden || o.Art == nil {
			continue
		}
		if o.Bld >= 0 && !m.Indoor && w.Buildings[o.Bld].Fade > 0.98 {
			continue
		}
		fr := 0
		if len(o.Art.Frames) > 1 {
			fr = int(o.Anim) % len(o.Art.Frames)
			if o.Kind == OLamp {
				fr = 0
				if 1-day > 0.3 || w.Weather.Fog > 0.4 {
					fr = 1
				}
			}
		}
		img := o.Art.Frames[fr]
		x, y := int(o.X)-o.Art.OX-vx0, int(o.Y)-o.Art.OY-vy0
		if !inView(x, y, img.W, img.H) {
			continue
		}
		opt := e.DrawOpt{}
		if o.HitT > 0 {
			opt.Flash = 160
		}
		if o.Flat {
			view.DrawEx(img, x, y, opt)
			continue
		}
		if o.Kind == OTree && p.Map == m {
			// see-through canopy when the player stands behind a tree
			if p.Y < o.Y && p.Y > o.Y-float64(o.Art.OY)+10 && math.Abs(p.X-o.X) < float64(o.Art.OX)-6 {
				opt.Alpha = 120
			}
		}
		R.draws = append(R.draws, drawable{y: o.Y + o.SortDY, o: o, img: img, x: x, iy: y, opt: opt})
		if o.Over != nil {
			R.draws = append(R.draws, drawable{y: o.Y + 0.5, img: o.Over, x: x, iy: y})
		}
	}
	for _, b := range w.Buildings {
		if b.Map != m {
			continue
		}
		if b.Fade < 0.99 {
			x, y := (b.X+1)*TS-vx0, b.Y*TS-vy0
			if inView(x, y, b.BackWall.W, b.BackWall.H) {
				R.draws = append(R.draws, drawable{y: float64((b.Y+2)*TS) - 0.5, img: b.BackWall, x: x, iy: y, opt: e.DrawOpt{Alpha: uint8(math.Max(1, 255*(1-b.Fade)))}})
			}
		}
		if b.Fade > 0.01 && b.Ext != nil {
			x, y := b.X*TS+b.Ext.OX-vx0, b.Y*TS+b.Ext.OY-vy0
			if inView(x, y, b.Ext.Img.W, b.Ext.Img.H) {
				a := uint8(255 * b.Fade)
				if a == 255 {
					a = 0
				}
				R.draws = append(R.draws, drawable{y: float64((b.Y + b.H) * TS), b: b, img: b.Ext.Img, x: x, iy: y, opt: e.DrawOpt{Alpha: a}})
			}
		}
	}
	for _, a := range w.Actors {
		if a.Map != m || a.Removed {
			continue
		}
		if g.hiddenInside(m, a.X, a.Y) {
			continue
		}
		img := g.actorFrame(a)
		if img == nil {
			continue
		}
		x, y := int(a.X)-img.W/2-vx0, int(a.Y)-img.H+2-vy0
		if a.Sleeping || a.KO {
			// lying sprites are anchored differently
			if a.KO && a.Sheet != nil {
				y = int(a.Y) - img.H + 4 - vy0
			}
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
		sy := a.Y
		if a.Seat != nil && a.Seat.Kind == OChair && a.Seat.Spots[a.SeatSpot].Dir == DirUp {
			sy = a.Seat.Y + a.Seat.SortDY - 0.5
		}
		R.draws = append(R.draws, drawable{y: sy, a: a, img: img, x: x, iy: y, opt: opt})
	}
	sort.SliceStable(R.draws, func(i, j int) bool { return R.draws[i].y < R.draws[j].y })
	for _, d := range R.draws {
		view.DrawEx(d.img, d.x, d.iy, d.opt)
		if d.b != nil {
			g.drawBuildingOverlay(view, d.b, d.x, d.iy)
		}
		if d.a != nil && d.a.Carry != INone && d.a.Sheet != nil && !d.a.Sleeping {
			ic := Items[d.a.Carry].Icon
			view.Draw(ic, int(d.a.X)-8-vx0, int(d.a.Y)-d.a.Sheet.H+2-vy0-6)
		}
	}
	// the player is never lost behind scenery
	if p.Map == m && p.Sheet != nil && !g.hiddenInside(m, p.X, p.Y) {
		img := g.actorFrame(p)
		x, y := int(p.X)-img.W/2-vx0, int(p.Y)-img.H+2-vy0
		occluded := false
		for _, d := range R.draws {
			if d.y > p.Y && d.a == nil && d.img != nil && (d.b != nil || (d.o != nil && (d.o.Kind == OTree || d.o.Kind == OCave))) {
				if x+img.W > d.x && x < d.x+d.img.W && y+img.H > d.iy && y < d.iy+d.img.H {
					// test pixel overlap at the torso
					px, py := int(p.X)-vx0-d.x, int(p.Y)-14-vy0-d.iy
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

	// particles
	for _, pt := range w.Parts {
		if pt.Map != m {
			continue
		}
		x, y := int(pt.X)-vx0, int(pt.Y-pt.Z)-vy0
		if x < -10 || y < -10 || x > vw+10 || y > vh+10 {
			continue
		}
		a := pt.Life / pt.Max
		switch pt.Kind {
		case PSmoke, PSteam:
			al := uint8(e.Clamp(a*120, 0, 255))
			col := e.WithAlpha(0x8a8a92, al)
			if pt.Kind == PSteam {
				col = e.WithAlpha(0xf0f0f0, al)
			}
			r := int(pt.Size)
			view.FillEllipse(x-r, y-r, 2*r+1, 2*r+1, col)
		case PNote:
			col := e.WithAlpha(pt.Col, uint8(a*255))
			view.Set(x, y, col)
			view.Set(x+1, y, col)
			view.VLine(x+1, y-4, y, col)
			view.Set(x+2, y-4, col)
		case PHeart:
			view.Text(x-2, y-4, string(e.GlyphHeart), e.WithAlpha(0xff6a8a, uint8(a*255)), 1)
		case PRing:
			r := int(pt.Size)
			col := e.WithAlpha(pt.Col, uint8(a*200))
			for i := 0; i < 32; i++ {
				an := float64(i) / 32 * math.Pi * 2
				view.Blend(x+int(math.Cos(an)*float64(r)), y+int(math.Sin(an)*float64(r)*0.5), col)
			}
		case PBird:
			col := e.Hex(0x2a2a34)
			f := int(pt.Life*10) % 2
			view.Set(x, y, col)
			view.Set(x-1, y-f, col)
			view.Set(x+1, y-f, col)
			view.Set(x-2, y-1+f, col)
			view.Set(x+2, y-1+f, col)
		default:
			col := e.WithAlpha(pt.Col, uint8(e.Clamp(a*255+60, 0, 255)))
			view.Blend(x, y, col)
			if pt.Kind == PMagic || pt.Kind == PStar || pt.Kind == PDebris {
				view.Blend(x+1, y, col)
				view.Blend(x, y+1, col)
			}
		}
	}
	// projectiles
	for _, pr := range w.Projs {
		if pr.Map != m {
			continue
		}
		x, y := int(pr.X)-vx0, int(pr.Y)-vy0-10
		r := int(pr.Radius)
		view.FillCircle(x, y, r+1, e.WithAlpha(pr.Col, 120))
		view.FillCircle(x, y, r, pr.Col|0xFF000000)
		view.FillCircle(x, y, max(r-2, 1), e.Hex(0xffffff))
	}

	g.drawWeather(view, m)
	g.applyLighting(view, m, vx0, vy0)

	// lightning flash
	if w.Flash > 0 {
		f := w.Flash
		if g.Set.ReduceFlash {
			f *= 0.25
		}
		view.BlendRect(0, 0, vw, vh, e.WithAlpha(0xf0f4ff, uint8(e.Clamp(f*150, 0, 255))))
	}

	// upscale into the framebuffer
	if vw == ScreenW && vh == ScreenH {
		copy(fb.Pix, view.Pix)
	} else {
		e.ScaleInto(fb, view, 0, 0, float64(ScreenW)/zoom, float64(ScreenH)/zoom)
	}
	g.drawOverlays(fb, m, float64(vx0), float64(vy0), zoom)
}

func (g *Game) drawBuildingOverlay(view *Img, b *Building, x, y int) {
	w := g.W
	night := 1 - w.Daylight()
	if night > 0.25 && b.lit(w) && b.Fade > 0.5 {
		a := uint8(e.Clamp(night*230*b.Fade, 0, 230))
		for _, win := range b.Ext.Windows {
			view.BlendRect(x+win[0], y+win[1], win[2], win[3], e.WithAlpha(0xffc860, a))
		}
	}
	for i, d := range b.Ext.Doors {
		if i < len(b.DoorOpen) && b.DoorOpen[i] > 0 {
			view.BlendRect(x+d[0]+1, y+d[1]+5, d[2]-2, d[3]-5, e.WithAlpha(0x140e10, uint8(e.Clamp(b.DoorOpen[i]*255, 0, 255))))
		}
	}
	if b.Locked && night > 0.5 {
		// nothing visual; locked doors simply refuse entry
	}
}

func (g *Game) actorFrame(a *Actor) *Img {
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
		return a.Wolf.frames[a.Dir][f]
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
	g.collectLights(m, float64(vx0), float64(vy0), float64(vw), float64(vh))
	if ar > 0.97 && ag > 0.97 && ab > 0.97 && len(R.lights) == 0 && pb == nil {
		return
	}
	for j := 0; j < lh; j++ {
		for i := 0; i < lw; i++ {
			k := j*lw + i
			r, gg, b := ar, ag, ab
			if pb != nil && !m.Indoor {
				tx, ty := (vx0+i*lightCell)/TS, (vy0+j*lightCell)/TS
				if m.BldAt(tx, ty) == pb.ID {
					r, gg, b = r*0.72+0.06, gg*0.72+0.05, b*0.72+0.03
				}
			}
			R.lr[k], R.lg[k], R.lb[k] = float32(r), float32(gg), float32(b)
		}
	}
	for _, l := range R.lights {
		cx, cy := (l.x-float64(vx0))/lightCell, (l.y-float64(vy0))/lightCell
		rr := l.r / lightCell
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

func (g *Game) drawWeather(view *Img, m *Map) {
	w := g.W
	if m.Indoor || m.Under {
		return
	}
	pb := g.playerBuilding()
	rain := w.Weather.Rain
	if rain > 0.02 {
		n := int(rain * 260)
		if pb != nil {
			n /= 6
		}
		wind := w.Weather.Wind * 6
		for i := 0; i < n; i++ {
			seed := uint32(i*7919) + uint32(g.Time*60)/3*0
			bx := e.Rnd01(i, 1, 77) * float64(view.W+60)
			by := e.Rnd01(i, 2, 77) * float64(view.H+60)
			sp := 420 + e.Rnd01(i, 3, 77)*160
			y := math.Mod(by+g.Time*sp, float64(view.H+60)) - 30
			x := math.Mod(bx+g.Time*sp*wind/20+float64(g.R.ox)*0, float64(view.W+60)) - 30
			_ = seed
			view.Line(int(x), int(y), int(x+wind), int(y+7), e.WithAlpha(0xc8d8f0, 110))
		}
		// splashes
		for i := 0; i < n/6; i++ {
			ph := math.Mod(g.Time*3+e.Rnd01(i, 5, 9), 1)
			x := int(e.Rnd01(i, int(g.Time*3+e.Rnd01(i, 5, 9)), 11) * float64(view.W))
			y := int(e.Rnd01(i, int(g.Time*3+e.Rnd01(i, 5, 9)), 12) * float64(view.H))
			if ph < 0.25 {
				view.Blend(x-1, y, e.WithAlpha(0xe0ecff, 120))
				view.Blend(x+1, y, e.WithAlpha(0xe0ecff, 120))
				view.Blend(x, y-1, e.WithAlpha(0xe0ecff, 90))
			}
		}
	}
	if w.Weather.Fog > 0.05 {
		f := w.Weather.Fog
		const bs = 6
		for y := 0; y < view.H; y += bs {
			for x := 0; x < view.W; x += bs {
				n := e.ValueNoise((float64(x+g.R.ox)+g.Time*6)*0.012, float64(y+g.R.oy)*0.018, 5)
				a := uint8(e.Clamp((n*0.8+0.2)*f*150, 0, 200))
				view.BlendRect(x, y, bs, bs, e.WithAlpha(0xd8dce4, a))
			}
		}
	}
}

// worldToScreen converts world coordinates to framebuffer coordinates.
func (g *Game) worldToScreen(x, y float64) (int, int) {
	z := g.Cam.Zoom
	return int((x - float64(g.R.ox)) * z), int((y - float64(g.R.oy)) * z)
}

func (g *Game) screenToWorld(sx, sy int) (float64, float64) {
	z := g.Cam.Zoom
	return float64(sx)/z + float64(g.R.ox), float64(sy)/z + float64(g.R.oy)
}
