package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Trees as low-poly models: a tapering trunk and a canopy of overlapping
// leafy puffs (stacked cones for pines), sized from the painted tree they
// replace, lit from the sky so tops are bright and undersides deep.

var sunDir = [3]float64{-0.35, 0.82, 0.45}

func init() {
	l := math.Sqrt(sunDir[0]*sunDir[0] + sunDir[1]*sunDir[1] + sunDir[2]*sunDir[2])
	sunDir[0], sunDir[1], sunDir[2] = sunDir[0]/l, sunDir[1]/l, sunDir[2]/l
}

func litBy(nx, ny, nz float64) float32 {
	d := nx*sunDir[0] + ny*sunDir[1] + nz*sunDir[2]
	return float32(0.5 + 0.55*math.Max(0, d))
}

func (g *Game) treeMesh(o *Object) *mesh3 {
	s := g.scene()
	key := float64(CurrentSeason) + math.Floor(treeGrowth(o)*40)*10 // (rebuilt as it grows)
	if ms := s.trees[o]; ms != nil && ms.ox == key {
		return ms
	}
	art := o.Art
	if art == nil || len(art.Frames) == 0 {
		return nil
	}
	plant, width, height, sh := treeDims(o)
	ms := buildTreeShaped(plant, width, height, o.ID, sh)
	ms.ox = key
	s.trees[o] = ms
	return ms
}

// puff adds a squashed low-poly sphere.
func puff(ms *mesh3, cx, cy, cz, rx, ry, rz float64, tex *Img, seg, rings int, bottomDark bool) {
	pt := func(i, j int) (float64, float64, float64, float64, float64, float64) {
		th := float64(i) / float64(seg) * 2 * math.Pi
		ph := float64(j)/float64(rings)*math.Pi - math.Pi/2
		nx := math.Cos(ph) * math.Cos(th)
		ny := -math.Sin(ph)
		nz := math.Cos(ph) * math.Sin(th)
		return cx + nx*rx, cy + ny*ry, cz + nz*rz, nx, ny, nz
	}
	for j := 0; j < rings; j++ {
		for i := 0; i < seg; i++ {
			x0, y0, z0, n0x, n0y, n0z := pt(i, j)
			x1, y1, z1, n1x, n1y, n1z := pt(i+1, j)
			x2, y2, z2, n2x, n2y, n2z := pt(i+1, j+1)
			x3, y3, z3, n3x, n3y, n3z := pt(i, j+1)
			u0 := float64(i) / float64(seg) * 2 * math.Pi * rx / 2
			u1 := float64(i+1) / float64(seg) * 2 * math.Pi * rx / 2
			v0 := float64(j) / float64(rings) * math.Pi * ry / 2
			v1 := float64(j+1) / float64(rings) * math.Pi * ry / 2
			sh := func(nx, ny, nz float64) float32 {
				l := litBy(nx, ny, nz)
				if bottomDark && ny < -0.2 {
					l *= 0.8
				}
				return l
			}
			a := e.Vert{X: x0, Y: y0, Z: z0, U: u0, V: v0}
			b := e.Vert{X: x1, Y: y1, Z: z1, U: u1, V: v0}
			c := e.Vert{X: x2, Y: y2, Z: z2, U: u1, V: v1}
			d := e.Vert{X: x3, Y: y3, Z: z3, U: u0, V: v1}
			a.R, a.G, a.B = sh(n0x, n0y, n0z), sh(n0x, n0y, n0z), sh(n0x, n0y, n0z)
			b.R, b.G, b.B = sh(n1x, n1y, n1z), sh(n1x, n1y, n1z), sh(n1x, n1y, n1z)
			c.R, c.G, c.B = sh(n2x, n2y, n2z), sh(n2x, n2y, n2z), sh(n2x, n2y, n2z)
			d.R, d.G, d.B = sh(n3x, n3y, n3z), sh(n3x, n3y, n3z), sh(n3x, n3y, n3z)
			// ring j runs from the top (j=0) down; these winds face outward
			ms.tris = append(ms.tris, tri3{a, c, b, tex, e.ModeOpaque}, tri3{a, d, c, tex, e.ModeOpaque})
		}
	}
}

// cone adds an open cone (a pine tier) from a ring at y0 to an apex at y1.
func cone(ms *mesh3, cx, y0, cz, r, y1 float64, tex *Img, seg int) {
	for i := 0; i < seg; i++ {
		a0 := float64(i) / float64(seg) * 2 * math.Pi
		a1 := float64(i+1) / float64(seg) * 2 * math.Pi
		nx, nz := math.Cos((a0+a1)/2), math.Sin((a0+a1)/2)
		slopeN := r / (y1 - y0)
		l := litBy(nx, slopeN, nz)
		p0 := e.Vert{X: cx + math.Cos(a0)*r, Y: y0, Z: cz + math.Sin(a0)*r, U: float64(i) * 8, V: 16, R: l * 0.85, G: l * 0.85, B: l * 0.85}
		p1 := e.Vert{X: cx + math.Cos(a1)*r, Y: y0, Z: cz + math.Sin(a1)*r, U: float64(i+1) * 8, V: 16, R: l * 0.85, G: l * 0.85, B: l * 0.85}
		ap := e.Vert{X: cx, Y: y1, Z: cz, U: float64(i)*8 + 4, V: 0, R: l * 1.1, G: l * 1.1, B: l * 1.1}
		ms.tris = append(ms.tris, tri3{ap, p1, p0, tex, e.ModeOpaque})
		// underside, darker
		cb := e.Vert{X: cx, Y: y0 + (y1-y0)*0.15, Z: cz, U: 0, V: 0, R: 0.4, G: 0.4, B: 0.4}
		q0, q1 := p0, p1
		q0.R, q0.G, q0.B = 0.42, 0.42, 0.42
		q1.R, q1.G, q1.B = 0.42, 0.42, 0.42
		ms.tris = append(ms.tris, tri3{cb, q0, q1, tex, e.ModeOpaque})
	}
}

// trunk adds a six-sided tapering trunk.
func trunk3(ms *mesh3, r0, r1, h float64, tex *Img) {
	const seg = 6
	for i := 0; i < seg; i++ {
		a0 := float64(i) / seg * 2 * math.Pi
		a1 := float64(i+1) / seg * 2 * math.Pi
		nx, nz := math.Cos((a0+a1)/2), math.Sin((a0+a1)/2)
		l := litBy(nx, 0, nz)
		b0 := e.Vert{X: math.Cos(a0) * r0, Y: 0, Z: math.Sin(a0) * r0, U: float64(i) * 4, V: h / kV, R: l, G: l, B: l}
		b1 := e.Vert{X: math.Cos(a1) * r0, Y: 0, Z: math.Sin(a1) * r0, U: float64(i+1) * 4, V: h / kV, R: l, G: l, B: l}
		t0 := e.Vert{X: math.Cos(a0) * r1, Y: h, Z: math.Sin(a0) * r1, U: float64(i) * 4, V: 0, R: l, G: l, B: l}
		t1 := e.Vert{X: math.Cos(a1) * r1, Y: h, Z: math.Sin(a1) * r1, U: float64(i+1) * 4, V: 0, R: l, G: l, B: l}
		ms.tris = append(ms.tris, tri3{t0, b1, b0, tex, e.ModeOpaque}, tri3{t0, t1, b1, tex, e.ModeOpaque})
	}
}

// buildTree sizes a model from the painted tree: w pixels wide, oy pixels
// from its top to its foot.
func buildTree(plant, w, oy, seed int) *mesh3 {
	return buildTreeShaped(plant, float64(w)*2*0.92, float64(oy)*kV, seed, treeShape{Size: 1, Trunk: 1, Crown: 1})
}

// buildTreeShaped: a tree of its own build (treegrow.go): its girth,
// lean, the limbs out of its trunk, and a dead one if it's ailing.
func buildTreeShaped(plant int, width, height float64, seed int, sh treeShape) *mesh3 {
	ms := &mesh3{}
	season := CurrentSeason
	rnd := func(k int) float64 { return e.Rnd01(seed, k, 71) }
	tk := sh.Trunk
	if tk == 0 {
		tk = 1
	}
	leaves := leafTex(plant, season)
	switch plant {
	case plantPine:
		th := height * 0.16
		trunk3(ms, 6*tk, 4*tk, th+10, barkTex(false))
		r := width * 0.5
		y := th
		tiers := 3
		for i := 0; i < tiers; i++ {
			tr := r * (1 - float64(i)*0.24)
			ty0 := y
			ty1 := y + (height-th)*0.5
			cone(ms, 0, ty0, 0, tr, ty1, leaves, 9)
			y += (height - th) * 0.26
		}
		ms.shadowR, ms.sOffZ = r*0.8, height*0.6
	case plantBirch:
		th := height * 0.5
		trunk3(ms, 4*tk, 3*tk, th+14, barkTex(true))
		r := width * 0.36
		puff(ms, 0, th+r*0.7, 0, r, r*0.95, r*0.85, leaves, 8, 4, true)
		puff(ms, r*0.25*(rnd(1)-0.5), th+r*1.6, r*0.1, r*0.75, r*0.75, r*0.7, leaves, 8, 4, false)
		ms.shadowR, ms.sOffZ = r*0.9, height*0.7
	default: // oak, apple, maple: a broad crown of three puffs
		th := height * 0.34
		trunk3(ms, 7*tk, 5*tk, th+16, barkTex(false))
		r := width * 0.42
		cy := th + r*0.62
		// limbs out of the trunk into the crown
		for k := 0; k < 2+int(rnd(7)*2); k++ {
			a := rnd(10+k) * 2 * math.Pi
			limb(ms, 0, th*0.8, 0, math.Cos(a)*r*0.55, th+r*0.35, math.Sin(a)*r*0.35, 2.2*tk, barkTex(false))
		}
		if sh.Ailing {
			// a dead limb out of the side, bare
			a := rnd(20) * math.Pi
			limb(ms, 0, th*0.9, 0, math.Cos(a)*r*1.15, th+r*0.9, 4, 1.6*tk, barkTex(false))
		}
		puff(ms, 0, cy, 0, r, r*0.78, r*0.9, leaves, 9, 4, true)
		puff(ms, -r*0.5, cy+r*0.15, r*0.25, r*0.62, r*0.6, r*0.6, leaves, 8, 3, true)
		puff(ms, r*0.52, cy+r*0.12, r*0.2, r*0.6, r*0.58, r*0.6, leaves, 8, 3, true)
		puff(ms, r*0.08*(rnd(2)-0.5), cy+r*0.62, -r*0.08, r*0.62, r*0.55, r*0.6, leaves, 8, 3, false)
		ms.shadowR, ms.sOffZ = r*1.05, height*0.6
	}
	if sh.Lean != 0 {
		for i := range ms.tris {
			for _, v := range []*e.Vert{&ms.tris[i].a, &ms.tris[i].b, &ms.tris[i].c} {
				v.X += v.Y * sh.Lean
			}
		}
	}
	return ms
}

// limb: a branch, a four-sided timber from one point to another.
func limb(ms *mesh3, x0, y0, z0, x1, y1, z1, r float64, tex *Img) {
	dx, dy, dz := x1-x0, y1-y0, z1-z0
	l := math.Sqrt(dx*dx + dy*dy + dz*dz)
	if l < 1 {
		return
	}
	// two directions across the branch
	ux, uy, uz := -dz, 0.0, dx
	if ul := math.Hypot(ux, uz); ul > 0 {
		ux, uz = ux/ul, uz/ul
	} else {
		ux = 1
	}
	vx, vy, vz := uy*dz-uz*dy, uz*dx-ux*dz, ux*dy-uy*dx
	vl := math.Sqrt(vx*vx + vy*vy + vz*vz)
	vx, vy, vz = vx/vl, vy/vl, vz/vl
	corner := func(i int, x, y, z, rr float64) (float64, float64, float64) {
		a := float64(i) * math.Pi / 2
		c, s := math.Cos(a)*rr, math.Sin(a)*rr
		return x + ux*c + vx*s, y + uy*c + vy*s, z + uz*c + vz*s
	}
	for i := 0; i < 4; i++ {
		ax, ay, az := corner(i, x0, y0, z0, r)
		bx, by, bz := corner(i+1, x0, y0, z0, r)
		cx, cy, cz := corner(i+1, x1, y1, z1, r*0.5)
		qx, qy, qz := corner(i, x1, y1, z1, r*0.5)
		a := float64(i)*math.Pi/2 + math.Pi/4
		l := litBy(ux*math.Cos(a)+vx*math.Sin(a), uy*math.Cos(a)+vy*math.Sin(a), uz*math.Cos(a)+vz*math.Sin(a))
		v0 := e.Vert{X: ax, Y: ay, Z: az, U: 0, V: 0, R: l, G: l, B: l}
		v1 := e.Vert{X: bx, Y: by, Z: bz, U: 4, V: 0, R: l, G: l, B: l}
		v2 := e.Vert{X: cx, Y: cy, Z: cz, U: 4, V: 8, R: l, G: l, B: l}
		v3 := e.Vert{X: qx, Y: qy, Z: qz, U: 0, V: 8, R: l, G: l, B: l}
		ms.tris = append(ms.tris, tri3{v0, v1, v2, tex, e.ModeOpaque}, tri3{v0, v2, v3, tex, e.ModeOpaque})
	}
}

// ---------------------------------------------------------------------------
// The fountain: a round stone basin, a pillar with an upper bowl, and water
// that moves.

var fountainMesh *mesh3

func ring(ms *mesh3, rx, rz, y0, y1 float64, seg int, tex *Img, k float32) {
	for i := 0; i < seg; i++ {
		a0 := float64(i) / float64(seg) * 2 * math.Pi
		a1 := float64(i+1) / float64(seg) * 2 * math.Pi
		nx, nz := math.Cos((a0+a1)/2), math.Sin((a0+a1)/2)
		l := litBy(nx, 0, nz) * k
		u0, u1 := float64(i)*8, float64(i+1)*8
		v := (y1 - y0) / kV
		p0 := e.Vert{X: math.Cos(a0) * rx, Y: y1, Z: math.Sin(a0) * rz, U: u0, V: 0, R: l, G: l, B: l}
		p1 := e.Vert{X: math.Cos(a1) * rx, Y: y1, Z: math.Sin(a1) * rz, U: u1, V: 0, R: l, G: l, B: l}
		q0 := e.Vert{X: math.Cos(a0) * rx, Y: y0, Z: math.Sin(a0) * rz, U: u0, V: v, R: l, G: l, B: l}
		q1 := e.Vert{X: math.Cos(a1) * rx, Y: y0, Z: math.Sin(a1) * rz, U: u1, V: v, R: l, G: l, B: l}
		ms.tris = append(ms.tris, tri3{p0, q1, q0, tex, e.ModeOpaque}, tri3{p0, p1, q1, tex, e.ModeOpaque})
	}
}

// annulus: a flat ring at height y between two radii (a rim top).
func annulus(ms *mesh3, r0x, r0z, r1x, r1z, y float64, seg int, tex *Img, k float32) {
	for i := 0; i < seg; i++ {
		a0 := float64(i) / float64(seg) * 2 * math.Pi
		a1 := float64(i+1) / float64(seg) * 2 * math.Pi
		o0 := e.Vert{X: math.Cos(a0) * r1x, Y: y, Z: math.Sin(a0) * r1z, U: float64(i) * 8, V: 0, R: k, G: k, B: k}
		o1 := e.Vert{X: math.Cos(a1) * r1x, Y: y, Z: math.Sin(a1) * r1z, U: float64(i+1) * 8, V: 0, R: k, G: k, B: k}
		i0 := e.Vert{X: math.Cos(a0) * r0x, Y: y, Z: math.Sin(a0) * r0z, U: float64(i) * 8, V: 4, R: k, G: k, B: k}
		i1 := e.Vert{X: math.Cos(a1) * r0x, Y: y, Z: math.Sin(a1) * r0z, U: float64(i+1) * 8, V: 4, R: k, G: k, B: k}
		// as seen from above: outer edge toward the camera is "bottom"
		ms.tris = append(ms.tris, tri3{i0, o1, o0, tex, e.ModeOpaque}, tri3{i0, i1, o1, tex, e.ModeOpaque})
	}
}

func disc(ms *mesh3, rx, rz, y float64, seg int, tex *Img, k float32) {
	c := e.Vert{X: 0, Y: y, Z: 0, U: 16, V: 16, R: k, G: k, B: k}
	for i := 0; i < seg; i++ {
		a0 := float64(i) / float64(seg) * 2 * math.Pi
		a1 := float64(i+1) / float64(seg) * 2 * math.Pi
		p0 := e.Vert{X: math.Cos(a0) * rx, Y: y, Z: math.Sin(a0) * rz, U: 16 + math.Cos(a0)*rx/2, V: 16 + math.Sin(a0)*rz/2, R: k, G: k, B: k}
		p1 := e.Vert{X: math.Cos(a1) * rx, Y: y, Z: math.Sin(a1) * rz, U: 16 + math.Cos(a1)*rx/2, V: 16 + math.Sin(a1)*rz/2, R: k, G: k, B: k}
		ms.tris = append(ms.tris, tri3{c, p0, p1, tex, e.ModeOpaque})
	}
}

func fountainStone() *mesh3 {
	if fountainMesh != nil {
		return fountainMesh
	}
	ms := &mesh3{}
	st := stoneTex()
	const R, RZ = 46.0, 30.0
	ring(ms, R, RZ, 0, 15, 14, st, 1)
	annulus(ms, R-6, RZ-5, R, RZ, 15, 14, st, 1.1)
	// the inside wall of the basin, seen across the water
	ring(ms, R-6, RZ-5, 8, 15, 14, st, 0.6)
	// pillar and upper bowl
	ring(ms, 6, 5, 8, 52, 8, st, 0.95)
	ring(ms, 17, 13, 52, 58, 10, st, 1)
	annulus(ms, 13, 10, 17, 13, 58, 10, st, 1.1)
	ring(ms, 3, 3, 58, 70, 6, st, 0.95)
	fountainMesh = ms
	return ms
}

func (g *Game) drawFountain(s *scene3, m *Map, o *Object) {
	cx, cz := o.X, o.Y-TS
	gy := m.GroundY(cx, cz)
	s.r.Cull = false
	s.draw(fountainStone(), cx, gy, cz)
	s.r.Cull = true
	frame := int(g.Time*4) % 4
	water := &mesh3{}
	disc(water, 40, 25, 11, 14, waterTex(false, frame), 1)
	disc(water, 13, 10, 57, 10, waterTex(false, (frame+2)%4), 1.05)
	s.draw(water, cx, gy, cz)
	// water falling from the bowl and the spout, catching the light
	for i := 0; i < 26; i++ {
		a := float64(i) / 26 * 2 * math.Pi
		t := math.Mod(g.Time*1.6+float64(i)*0.37, 1)
		r := 16 + t*10
		y := 57 - t*t*46
		px, py, d := s.cam.Project(cx+math.Cos(a)*r, gy+y, cz+math.Sin(a)*r*0.75)
		c := uint32(0xffd8f0ff)
		if i%3 == 0 {
			c = 0xffffffff
		}
		s.r.Sprite(firePix(c), int(px), int(py), d*0.995, e.SpriteOpt{})
	}
	for i := 0; i < 8; i++ {
		t := math.Mod(g.Time*1.2+float64(i)*0.125, 1)
		a := float64(i) / 8 * 2 * math.Pi
		y := 70 + math.Sin(t*math.Pi)*10
		r := t * 9
		px, py, d := s.cam.Project(cx+math.Cos(a)*r, gy+y, cz+math.Sin(a)*r*0.75)
		s.r.Sprite(firePix(0xffe8f8ff), int(px), int(py), d*0.995, e.SpriteOpt{})
	}
}
