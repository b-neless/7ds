package game

import (
	"math"
	"runtime"
	"sync"

	e "github.com/b-neless/7ds/engine"
)

// Props, trees, characters, shadows, particles and light in the 3D scene.

func (g *Game) objectVisible3D(m *Map, o *Object) bool {
	if o.Hidden || o.Art == nil {
		return false
	}
	if o.Bld >= 0 && !m.Indoor {
		b := g.W.Buildings[o.Bld]
		if b.exterior3D() {
			return false
		}
	}
	return true
}

// sprite3 puts an image into the scene standing at a world point.
func (g *Game) sprite3(s *scene3, m *Map, img *Img, x, y, up float64, ox, oy int, o e.SpriteOpt) (int, int, float64) {
	sx, sy, d := s.cam.Project(x, m.GroundY(x, y)+up, y)
	s.r.Sprite(img, sx-float64(ox), sy-float64(oy), d, o)
	return int(math.Floor(sx)) - ox, int(math.Floor(sy)) - oy, d
}

func (g *Game) drawObjects3D(s *scene3, m *Map, x0, z0, x1, z1 int) {
	w := g.W
	p := g.focus()
	X0, X1 := float64((x0-2)*TS), float64((x1+3)*TS)
	Z0, Z1 := float64((z0-2)*TS), float64((z1+4)*TS)
	var fidx map[int]*Object
	for _, o := range m.Objects {
		if o.Kind == OTree && o.Hidden && o.Respawn > 0 && o.Art != nil && o.X >= X0 && o.X <= X1 && o.Y >= Z0 && o.Y <= Z1 {
			s.draw(g.stumpOf(s, o), o.X, m.GroundY(o.X, o.Y), o.Y) // a felled tree's stump
			continue
		}
		if o.X < X0 || o.X > X1 || o.Y < Z0 || o.Y > Z1 || !g.objectVisible3D(m, o) {
			continue
		}
		if (o.Kind == OFence || o.Kind == OGate) && objModel(o) == nil && objOverride(o) == nil {
			// fences are built as one connected structure
			if fidx == nil {
				fidx = fenceIndex(m)
			}
			s.r.Cull = false
			s.draw(g.fenceMesh(s, m, fidx, o), 0, 0, 0)
			s.r.Cull = true
			continue
		}
		if ms := objModel(o); ms != nil {
			// a supplied low-poly model replaces the sprite
			s.r.Cull = false
			s.draw(ms, o.X, m.GroundY(o.X, o.Y), o.Y)
			s.r.Cull = true
			continue
		}
		if o.Kind == OWell && o.Name == "Fountain" && objOverride(o) == nil {
			g.drawFountain(s, m, o)
			continue
		}
		if (o.Kind == OBed || o.Kind == OCradle) && objOverride(o) == nil {
			// a bed (or cradle) and whoever's in it, in its layers (beds.go)
			var img *Img
			var ox, oy int
			if o.Kind == OBed {
				img, ox, oy = g.bedComposite(o)
			} else {
				img, ox, oy = g.cradleComposite(o)
			}
			sx, sy, _ := s.cam.Project(o.X, m.GroundY(o.X, o.Y), o.Y)
			d := s.cam.Depth(o.X, m.GroundY(o.X, o.Y), o.Y+4) // at its foot: the floor in front can't cut it
			s.r.Sprite(img, sx-float64(ox), sy-float64(oy), d, e.SpriteOpt{})
			continue
		}
		if o.Kind == OTree && o.Art.Plant != plantNone && g.Set.Trees3D {
			if ms := g.treeMesh(o); ms != nil {
				gy := m.GroundY(o.X, o.Y)
				s.draw(ms, o.X, gy, o.Y)
				continue
			}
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
		if o.Flat && !furn {
			g.decal3(s, m, img, o.X-float64(art.OX*RS), o.Y-float64(art.OY*RS))
			continue
		}
		opt := e.SpriteOpt{}
		if o.HitT > 0 {
			opt.Flash = 160
		}
		if o.Kind == OTree && p.Map == m {
			// see through a canopy you're standing behind
			if p.Y < o.Y && p.Y > o.Y-float64(art.OY*RS)*1.4 && math.Abs(p.X-o.X) < float64(art.OX*RS) {
				opt.Alpha = 130
			}
		}
		by := o.Y + o.SortDY + sortUp
		sx, sy, _ := s.cam.Project(o.X, m.GroundY(o.X, o.Y), o.Y)
		d := s.cam.Depth(o.X, m.GroundY(o.X, o.Y), by)
		if o.SortDY == 0 && sortUp == 0 {
			opt.Upright, opt.BaseRow = &s.cam, art.OY
		}
		s.r.Sprite(img, sx-float64(art.OX), sy-float64(art.OY), d, opt)
		if o.Over != nil && !furn {
			ov := halfImg(o.Over, art == o.Art)
			s.r.Sprite(ov, sx-float64(art.OX), sy-float64(art.OY), d*0.999, e.SpriteOpt{})
		}
	}
	g.drawSites3D(s, m)
	g.drawBuildGhost3D(s, m)
	// fires on the ground
	for _, f := range w.Fires {
		if f.Map != m {
			continue
		}
		fx, fz := float64(f.TX*TS), float64(f.TY*TS)
		for i := 0; i < 5; i++ {
			hx := fx + 4 + float64((i*3)%12)*2
			hh := 3 + 4*(0.5+0.5*math.Sin(g.Time*12+float64(i*3+f.TX)))
			sx, sy, d := g.project3(m, hx, fz+TS-4, 0)
			for yy := 0; yy < int(hh); yy++ {
				col := e.Hex(0xff7a20)
				if yy > int(hh)/2 {
					col = e.Hex(0xffd040)
				}
				img := firePix(col)
				s.r.Sprite(img, sx, sy-float64(yy), d*0.99, e.SpriteOpt{})
			}
		}
	}
}

var firePixCache = map[uint32]*Img{}

func firePix(c uint32) *Img {
	if p := firePixCache[c]; p != nil {
		return p
	}
	p := e.NewImage(1, 1)
	p.Pix[0] = c | 0xff000000
	firePixCache[c] = p
	return p
}

// decal3 lays a flat painting on the ground (rugs, crops, dig sites).
func (g *Game) decal3(s *scene3, m *Map, img *Img, x, z float64) {
	w, h := float64(img.W*RS), float64(img.H*RS)
	gy := m.GroundY(x+w/2, z+h/2) + 0.6
	s.r.Quad(&s.cam, vtx(x, gy, z, 0, 0, 1), vtx(x+w, gy, z, float64(img.W), 0, 1), vtx(x+w, gy, z+h, float64(img.W), float64(img.H), 1), vtx(x, gy, z+h, 0, float64(img.H), 1), img, e.ModeCutout)
}

// drawShadows3D: buildings and trees throw soft shadows away from the sun.
func (g *Game) drawShadows3D(s *scene3, m *Map, x0, z0, x1, z1 int) {
	w := g.W
	if m.Indoor || m.Under {
		return
	}
	day := w.Daylight()
	if day < 0.25 {
		return
	}
	r := s.r
	r.NewShadowPass()
	r.ShadowK = float32(0.34 * math.Min(1, day*1.4) * (1 - w.Weather.Cloud*0.6))
	// the sun goes from east (morning) to west (evening), always a little south
	k := (12.5 - w.Hour()) / 6
	sdx, sdz := -k*0.9, -0.55
	for _, b := range w.bldsFor(m) {
		if b.Map != m || !b.exterior3D() || b.X > x1+4 || b.X+b.W < x0-4 || b.Y > z1+4 || b.Y+b.H < z0-4 {
			continue
		}
		bm := g.bmeshFor(b)
		hgt := bm.hw + (bm.ridge-bm.base-bm.hw)*0.6
		X0, X1 := float64(b.X*TS), float64((b.X+b.W)*TS)
		Z0, Z1 := float64(b.Y*TS), float64((b.Y+b.H)*TS)
		ox, oz := sdx*hgt, sdz*hgt
		pts := [][2]float64{{X0, Z0}, {X1, Z0}, {X1, Z1}, {X0, Z1}, {X0 + ox, Z0 + oz}, {X1 + ox, Z0 + oz}, {X1 + ox, Z1 + oz}, {X0 + ox, Z1 + oz}}
		hull := convexHull(pts)
		gy := bm.base + 0.8
		for i := 1; i+1 < len(hull); i++ {
			r.Tri(&s.cam, vtx(hull[0][0], gy, hull[0][1], 0, 0, 1), vtx(hull[i][0], gy, hull[i][1], 0, 0, 1), vtx(hull[i+1][0], gy, hull[i+1][1], 0, 0, 1), nil, e.ModeShadow)
		}
	}
	X0, X1 := float64((x0-2)*TS), float64((x1+3)*TS)
	Z0, Z1 := float64((z0-2)*TS), float64((z1+4)*TS)
	for _, o := range m.Objects {
		if o.Kind != OTree || o.X < X0 || o.X > X1 || o.Y < Z0 || o.Y > Z1 || !g.objectVisible3D(m, o) {
			continue
		}
		rad, hgt := 26.0, 90.0
		if g.Set.Trees3D {
			if ms := g.treeMesh(o); ms != nil {
				rad, hgt = ms.shadowR, ms.sOffZ
			}
		} else if art := o.Art.scaled(); len(art.Frames) > 0 {
			rad = float64(art.Frames[0].W) * 0.8
			hgt = float64(art.OY) * 1.6
		}
		cx, cz := o.X+sdx*hgt*0.7, o.Y+sdz*hgt*0.7
		gy := m.GroundY(o.X, o.Y) + 0.8
		const n = 12
		for i := 0; i < n; i++ {
			a0 := float64(i) / n * 2 * math.Pi
			a1 := float64(i+1) / n * 2 * math.Pi
			r.Tri(&s.cam, vtx(cx, gy, cz, 0, 0, 1), vtx(cx+math.Cos(a0)*rad, gy, cz+math.Sin(a0)*rad*0.8, 0, 0, 1), vtx(cx+math.Cos(a1)*rad, gy, cz+math.Sin(a1)*rad*0.8, 0, 0, 1), nil, e.ModeShadow)
		}
	}
}

func convexHull(p [][2]float64) [][2]float64 {
	// gift wrapping; tiny inputs
	n := len(p)
	l := 0
	for i := 1; i < n; i++ {
		if p[i][0] < p[l][0] || (p[i][0] == p[l][0] && p[i][1] < p[l][1]) {
			l = i
		}
	}
	var hull [][2]float64
	cur := l
	for {
		hull = append(hull, p[cur])
		nxt := (cur + 1) % n
		for i := 0; i < n; i++ {
			cr := (p[nxt][0]-p[cur][0])*(p[i][1]-p[cur][1]) - (p[nxt][1]-p[cur][1])*(p[i][0]-p[cur][0])
			if cr < 0 {
				nxt = i
			}
		}
		cur = nxt
		if cur == l || len(hull) > n {
			break
		}
	}
	return hull
}

func (g *Game) drawActors3D(s *scene3, m *Map, x0, z0, x1, z1 int) {
	w := g.W
	X0, X1 := float64((x0-2)*TS), float64((x1+3)*TS)
	Z0, Z1 := float64((z0-2)*TS), float64((z1+4)*TS)
	// blob shadows first, so nobody is darkened by their own
	for _, a := range w.actorsFor(m) {
		if a.Map != m || a.Removed || a.Sleeping || a.CarriedBy != nil || a.X < X0 || a.X > X1 || a.Y < Z0 || a.Y > Z1 || g.hiddenInside(m, a.X, a.Y) || underground(a) {
			continue
		}
		if a.Swimming || a.Boat != nil || a.InBoat != nil || a.Bug != nil || a.Hawk != nil {
			continue
		}
		sw := 10.0
		if a.Sheet != nil {
			sw = float64(a.Sheet.W) * 3 / 8
		}
		if a.Wolf != nil || a.Horse != nil {
			sw = 13
		}
		if a.Pet != nil {
			sw = 9
		}
		if a.Cart != nil {
			sw = 22
		}
		if a.Wild != nil {
			sw = 8
			if a.Wild.Kind == WildDeer {
				sw = 15
			}
			if a.Wild.Kind == WildBoar {
				sw = 14
			}
		}
		sx, sy, d := g.project3(m, a.X, a.Y, 0)
		s.r.ShadowEllipse(sx, sy, sw/2+1, 2.2, d*0.97, 0.36)
	}
	for _, a := range w.actorsFor(m) {
		if a.Map != m || a.Removed || a.CarriedBy != nil || a.X < X0 || a.X > X1 || a.Y < Z0 || a.Y > Z1 {
			continue
		}
		if g.hiddenInside(m, a.X, a.Y) || w.inBedDrawn(a) || inCradleDrawn(a) || underground(a) {
			continue // in bed: drawn with the bed (beds.go)
		}
		img := g.actorFrame(a)
		if img == nil {
			continue
		}
		up := 0.0
		ox, oy := img.W/2, img.H-1
		if a.Sleeping && a.Sheet != nil {
			up = 33 * 0.8
			oy = img.H / 2
			if a.Seat != nil && a.Seat.Kind == OBedroll {
				up = 6 // on the ground
			}
		}
		if a.KO && a.Sheet != nil {
			oy = img.H - 3
		}
		opt := e.SpriteOpt{}
		if a.Swimming && a.Sheet != nil && !a.KO {
			opt.ClipBottom = img.H - img.H*13/20
			oy = img.H*13/20 - 2
		}
		if a.HurtT > 0 {
			opt.Flash = uint8(math.Min(255, a.HurtT*900))
		}
		if a.Iframe > 0 && a.Cb.Dodge > 0 {
			opt.Alpha = 200
		}
		if a.P != nil {
			if r, gg, b, ok := a.P.dingy(); ok {
				opt.Light = [3]float32{r, gg, b}
			}
		}
		if a.P != nil && a.P.Glow > 0.2 {
			t := e.Mix(0xffffff, a.P.GlowC, a.P.Glow*0.3)
			opt.Light = [3]float32{float32(t>>16&255) / 255, float32(t>>8&255) / 255, float32(t&255) / 255}
		}
		if a.Invisible > 0 {
			opt.Alpha = 70
		}
		if a.hasFx("stone") {
			// turned to stone by the Law of Truth: grey and still
			opt.Flash, opt.Light = 110, [3]float32{0.62, 0.62, 0.66}
		}
		if a.P != nil && a.P.Sneaking && opt.Alpha == 0 {
			opt.Alpha = 175 // hugging the shadows
		}
		if a.P != nil && a.P.flying() {
			up += (7 + math.Sin(g.Time*6)*1.5) * 2 / math.Cos(camPitch)
		}
		up += (a.hopLift() + a.airLift()) / math.Cos(camPitch)
		up += a.climbLift()
		sunk := 0
		if a.Sink > 0 && img.H > 8 {
			// in the mud: the legs gone under, the rest lower down
			sunk = int(a.Sink * float64(img.H) * 0.5)
			img = img.Sub(0, 0, img.W, img.H-sunk)
		}
		if h := mountUnder(a); h != nil {
			seat := 9 * mkOf(h.Horse).Size // sat on her back, however tall she is
			if a.hopDur > 0 {
				seat *= math.Min(1, a.hopT/a.hopDur) // swinging up into the saddle
			}
			oy += int(math.Round(seat))
		}
		if a.Bug != nil {
			up += a.Bug.alt
		}
		if a.Hawk != nil {
			up += a.Hawk.alt
			opt.DepthBias = 0.01 // on the fist, or in the air: never behind whoever holds her
		}
		if a.Boat != nil {
			oy = img.H/2 + 1
		}
		if a.InBoat != nil {
			oy -= boatSeatDrop
		}
		sx, sy, d := g.project3(m, a.X, a.Y, up)
		if a.Seat != nil && a.Seat.Kind == OChair && a.Seat.Spots[a.SeatSpot].Dir == DirUp {
			d = s.cam.Depth(a.X, m.GroundY(a.X, a.Y), a.Seat.Y+a.Seat.SortDY-0.5)
		}
		if a.Sleeping {
			d = s.cam.Depth(a.X, m.GroundY(a.X, a.Y), a.Y+4)
		}
		px, py := sx-float64(ox-actorSway(a, g.Time)), sy-float64(oy-sunk)
		if !a.Sleeping && !a.KO && a.Boat == nil && a.InBoat == nil && a.Seat == nil && a.hopDur == 0 && up == 0 {
			// stood upright on the ground: a vertical plane, so walls
			// behind don't cut off heads
			opt.Upright, opt.BaseRow = &s.cam, oy-sunk
		}
		if a.Boat != nil {
			// the hull behind whoever sits in it, the near side in front
			s.r.Sprite(img, px, py, d*1.002, opt)
			for _, o := range w.Actors {
				if o.InBoat == a {
					rim, _ := boatRimImg(a)
					s.r.Sprite(rim, px, py, d*0.996, opt)
				}
			}
			continue
		}
		s.r.Sprite(img, px, py, d, opt)
		if a.Swimming && a.Sheet != nil && !a.KO {
			rp := rippleImg(g.Time)
			s.r.Sprite(rp, sx-7, sy-1, d*0.999, e.SpriteOpt{})
		}
		if a.Sheet != nil && !a.Sleeping {
			g.drawCarried3(s, a, px+float64(img.W/2), py+float64(img.H), d)
		}
		if a == w.Player && a.Sheet != nil && !a.Sleeping {
			// never lost behind scenery: a faint silhouette shows through
			// tall things (walls, trees), but grass, counters and fences
			// simply cover the legs as they would
			s.r.Sprite(img, px, py, d, e.SpriteOpt{Behind: 0xfff0f4ff, BehindA: 90, NoZWrite: true, Light: opt.Light, Flash: opt.Flash, DepthBias: 0.0005, ClipBottom: img.H * 9 / 20, Upright: opt.Upright, BaseRow: opt.BaseRow})
		}
	}
}

func (g *Game) drawCarried3(s *scene3, a *Actor, bx, by float64, d float64) {
	if a.Toy != toyNone {
		g.drawToy3(s, a, bx, by, d)
	}
	if a.Carry != INone {
		ic := halfImg(Items[a.Carry].Icon, false)
		s.r.Sprite(ic, bx-float64(ic.W/2), by-float64(a.Sheet.H+ic.H/2-4), d*0.995, e.SpriteOpt{})
	}
	if a.Hauling != nil {
		art := a.Hauling.Art.scaled()
		img := art.Frames[0]
		s.r.Sprite(img, bx-float64(img.W/2), by-float64(a.Sheet.H+img.H-8), d*0.995, e.SpriteOpt{})
	}
	if c := a.CarryingActor; c != nil && c.Cuddled {
		// as their carrier's people carry babies (baby_carry.go): part of
		// the carrier's upright plane, a hair in front of it (or, on the
		// back seen from the front, a hair behind)
		if img, pose := g.carriedLittle(a); img != nil {
			rise := a.Sheet.H - pose.row + img.H/2
			bias := float32(0.004)
			if pose.behind {
				bias = -0.004
			}
			s.r.Sprite(img, bx+float64(pose.dx-img.W/2), by-float64(rise), d, e.SpriteOpt{Upright: &s.cam, BaseRow: rise, DepthBias: bias})
			if st := carryStraps(&a.Sheet.Look, a.Dir, pose, carryCloth(a)); st != nil {
				s.r.Sprite(st, bx-float64(st.W/2), by-float64(st.H), d, e.SpriteOpt{Upright: &s.cam, BaseRow: st.H, DepthBias: 0.002})
			}
		}
	} else if a.CarryingActor != nil && a.CarryingActor.Sheet != nil {
		img := a.CarryingActor.Sheet.Frame(AnKO, DirDown, 0, HNone)
		s.r.Sprite(img, bx-float64(img.W/2), by-float64(a.Sheet.H+img.H/2-6), d*0.995, e.SpriteOpt{})
	}
}

// drawParticles3D: smoke, sparks, hearts, rings and projectiles.
func (g *Game) drawParticles3D(s *scene3, m *Map) {
	w := g.W
	vw, vh := s.r.LW, s.r.LH
	upK := 1 / math.Cos(camPitch)
	for _, pt := range w.Parts {
		if pt.Map != m {
			continue
		}
		fx, fy, _ := g.project3(m, pt.X, pt.Y, pt.Z*upK)
		// a pen at the particle's true position: art pixels, placed finely
		view, x, y := s.r.PenAt(fx, fy)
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
		case PLeaf:
			// a leaf, tumbling: edge-on, then flat
			col := e.WithAlpha(pt.Col, uint8(e.Clamp(a*255+90, 0, 255)))
			view.Blend(x, y, col)
			if int(pt.Life*7+pt.X)%2 == 0 {
				view.Blend(x+1, y, col)
			} else {
				view.Blend(x, y+1, col)
			}
		case PSwallow:
			// a swallow: swept-back wings and the forked tail
			col, belly := e.Hex(0x1c2440), e.Hex(0xe8e0d0)
			f := int(pt.Life*12+pt.Size) % 2
			dir := 1
			if pt.VX < 0 {
				dir = -1
			}
			view.Set(x, y, col)
			view.Set(x+dir, y, col)
			view.Set(x, y+1, belly)
			view.Set(x-dir, y-1+f, col) // wings
			view.Set(x-dir*2, y-2+f*2, col)
			view.Set(x-dir, y+1-f, col)
			view.Set(x-dir*2, y+2-f*2, col)
			view.Set(x-dir*2, y, col) // tail streamers
			view.Set(x-dir*3, y-1, col)
			view.Set(x-dir*3, y+1, col)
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
		fx, fy, _ := g.project3(m, pr.X, pr.Y, 10*upK)
		view, x, y := s.r.PenAt(fx, fy)
		r := int(pr.Radius / 2)
		view.FillCircle(x, y, r+1, e.WithAlpha(pr.Col, 120))
		view.FillCircle(x, y, max(r, 1), pr.Col|0xFF000000)
		view.Set(x, y, e.Hex(0xffffff))
	}
}

// light3D: daylight, dusk and night colour the scene; lamps, windows,
// fires and torches throw warm pools; people stay readable.
func (g *Game) light3D(s *scene3, m *Map) {
	R := g.R
	view := s.r.View()
	vw, vh := view.W, view.H
	kf := float32(s.r.K)
	lw, lh := s.r.LW/lightCell+2, s.r.LH/lightCell+2
	if R.lw != lw || R.lh != lh {
		R.lw, R.lh = lw, lh
		R.lr = make([]float32, lw*lh)
		R.lg = make([]float32, lw*lh)
		R.lb = make([]float32, lw*lh)
	}
	ar, ag, ab := g.ambient(m)
	// a floor so night is blue and moody but never murk
	ar, ag, ab = math.Max(ar, 0.42), math.Max(ag, 0.46), math.Max(ab, 0.62)
	pb := g.playerBuilding()
	if pb == nil && !m.Indoor && !m.Under {
		ar, ag, ab = g.W.moonTint(ar, ag, ab)
	}
	if pb != nil && !m.Indoor {
		ar, ag, ab = ar*0.6+0.36, ag*0.6+0.3, ab*0.6+0.22 // warm inside
	}
	if m.Indoor {
		ar, ag, ab = math.Max(ar, 0.7), math.Max(ag, 0.62), math.Max(ab, 0.5)
	}
	g.collectLights3D(s, m)
	if ar > 0.97 && ag > 0.97 && ab > 0.97 && len(R.lights) == 0 {
		return
	}
	for k := range R.lr {
		R.lr[k], R.lg[k], R.lb[k] = float32(ar), float32(ag), float32(ab)
	}
	for _, l := range R.lights {
		cx, cy := l.x/lightCell, l.y/lightCell
		rr := l.r / lightCell
		lr, lg, lb := float64(l.c>>16&255)/255, float64(l.c>>8&255)/255, float64(l.c&255)/255
		i0, i1 := max(0, int(cx-rr)), min(lw-1, int(cx+rr))
		j0, j1 := max(0, int(cy-rr)), min(lh-1, int(cy+rr))
		for j := j0; j <= j1; j++ {
			for i := i0; i <= i1; i++ {
				dx, dy := float64(i)-cx, (float64(j)-cy)*1.25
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
	cap := func(v float32) float32 {
		if v > 1.35 {
			return 1.35
		}
		return v
	}
	// each column's cell and the share of the next, once for the frame
	if len(R.colI) != vw {
		R.colI, R.colT = make([]int32, vw), make([]float32, vw)
	}
	for x := 0; x < vw; x++ {
		lx := float32(x) / kf / lightCell // the light grid is in art pixels
		i := int(lx)
		tx := lx - float32(i)
		if i >= lw-1 {
			i, tx = lw-2, 1
		}
		R.colI[x], R.colT[x] = int32(i), tx
	}
	// bands of rows, one to a core
	bands := min(runtime.NumCPU(), 8)
	var wg sync.WaitGroup
	h := (vh + bands - 1) / bands
	for b := 0; b < bands; b++ {
		y0, y1 := b*h, min((b+1)*h, vh)
		if y0 >= y1 {
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			rowR := make([]float32, lw)
			rowG := make([]float32, lw)
			rowB := make([]float32, lw)
			for y := y0; y < y1; y++ {
				fy := float32(y) / kf / lightCell
				j := int(fy)
				ty := fy - float32(j)
				if j >= lh-1 {
					j, ty = lh-2, 1
				}
				k0, k1 := j*lw, (j+1)*lw
				for i := 0; i < lw; i++ {
					rowR[i] = cap(R.lr[k0+i] + (R.lr[k1+i]-R.lr[k0+i])*ty)
					rowG[i] = cap(R.lg[k0+i] + (R.lg[k1+i]-R.lg[k0+i])*ty)
					rowB[i] = cap(R.lb[k0+i] + (R.lb[k1+i]-R.lb[k0+i])*ty)
				}
				row := view.Pix[y*vw : y*vw+vw]
				for x := range row {
					i, tx := R.colI[x], R.colT[x]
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
		}()
	}
	wg.Wait()
}

// collectLights3D gathers light sources and projects them onto the view.
func (g *Game) collectLights3D(s *scene3, m *Map) {
	R := g.R
	R.lights = R.lights[:0]
	w := g.W
	night := 1 - w.Daylight()
	upK := 1 / math.Cos(camPitch)
	add := func(x, y, up, rad float64, c uint32, i float64) {
		if i <= 0.01 {
			return
		}
		sx, sy, d := s.cam.Project(x, m.GroundY(x, y)+up, y)
		pr := rad * s.cam.F / d
		if sx+pr < 0 || sy+pr < 0 || sx-pr > float64(s.r.LW) || sy-pr > float64(s.r.LH) {
			return
		}
		R.lights = append(R.lights, light{sx, sy, pr, c, i})
	}
	addAt := func(x, h, z, rad float64, c uint32, i float64) {
		if i <= 0.01 {
			return
		}
		sx, sy, d := s.cam.Project(x, h, z)
		pr := rad * s.cam.F / d
		if sx+pr < 0 || sy+pr < 0 || sx-pr > float64(s.r.LW) || sy-pr > float64(s.r.LH) {
			return
		}
		R.lights = append(R.lights, light{sx, sy, pr, c, i})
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
		strength := 0.3 + night*0.7
		if m.Under || m.Indoor || o.Bld >= 0 {
			strength = 0.55 + night*0.35
		}
		add(o.X, o.Y, 20*upK, o.Light, o.LightC, in*strength)
	}
	if !m.Indoor && night > 0.2 {
		for _, b := range w.bldsFor(m) {
			if b.Map != m || b == pb || !b.exterior3D() {
				continue
			}
			bm := g.bmeshFor(b)
			if b.lit(w) {
				for _, wp := range bm.windows {
					addAt(wp[0], bm.base+4, wp[2]+16, 40, 0xffc070, night*0.8)
				}
			}
			for _, l := range bm.lights {
				addAt(l[0], l[1], l[2], 60, 0xffd080, night*flick(b.ID))
			}
		}
	}
	for _, f := range w.Fires {
		if f.Map == m {
			x, y := tileCenter(f.TX, f.TY)
			add(x, y, 10, 90, 0xff8a30, flick(f.TX*7+f.TY))
		}
	}
	for _, p := range w.Projs {
		if p.Map == m {
			add(p.X, p.Y, 10*upK, 70, p.Col, 0.9)
		}
	}
	for _, a := range w.Actors {
		if a.Map != m || a.Removed {
			continue
		}
		if a.P != nil {
			if a.P.Glow > 0 {
				add(a.X, a.Y, 16*upK, 90+a.P.Glow*60, a.P.GlowC, 0.6+a.P.Glow*0.4)
			}
			if m.Under && (a.Inv.Count(ITorch) > 0 || a.P.Race == Lumen) {
				add(a.X, a.Y, 14*upK, 150, 0xffc080, 0.9)
			} else if m.Under || ((a.P.Race == Duskborn || a.P.Race == Hollowborn) && w.IsNight()) {
				add(a.X, a.Y, 14*upK, 70, 0xc0c8e0, 0.45)
			}
			if a == w.Player && night > 0.4 && !m.Under {
				add(a.X, a.Y, 14*upK, 46, 0xd8e0ff, 0.22*night) // you can always see yourself
			}
		}
		if a.Mon != nil && a.Mon.Corrupt {
			add(a.X, a.Y, 10*upK, 50, 0xa060ff, 0.5)
		}
		if a.Held == HTorch {
			add(a.X, a.Y, 16*upK, 110, 0xffb060, flick(a.ID))
		}
		if a.P != nil && a.P.Equip[SlotOff] == IRelicLantern {
			add(a.X, a.Y, 16*upK, 170, 0xb0e0ff, 0.9)
		}
		if f := a.fx("revealed"); f != nil && w.Player != nil && f.Src == w.Player.ID && night > 0.2 {
			add(a.X, a.Y, 10*upK, 34, 0xc0ffc0, 0.5) // felt by Life Survey: a faint glow only you see
		}
		if f := a.fx("glow"); f != nil {
			// a light called up by magic (Radiance's Light Weave and its like)
			add(a.X, a.Y, 18*upK, 60+30*math.Min(6, math.Max(2, f.Mag)), 0xfff0c8, 0.95)
		}
	}
	for _, p := range w.Parts {
		if p.Glow && p.Map == m && len(R.lights) < 90 && p.Kind != PFirefly {
			add(p.X, p.Y, p.Z*upK, 22, p.Col, p.Life/p.Max*0.6)
		}
		if p.Kind == PFirefly && p.Map == m && len(R.lights) < 120 {
			add(p.X, p.Y, p.Z*upK, 16, 0xd0ff80, 0.5*night)
		}
	}
}
