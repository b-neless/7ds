package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Drawing the birds in sight: a few pixels each, in their own colours,
// behind whatever stands in front of them. Perched and on the ground
// they're side on, facing the way they last moved; in the air their wings
// beat (slowly for the big birds, a blur for the small) or lie flat as
// they glide and circle; swimmers sit low on the water with their necks
// up; waders stand on long legs.

// lbDraw: depth-tested pixels for one bird.
type lbDraw struct {
	pen  e.Pen // art pixels on the scene, at the bird's true position
	inv  float32
	x, y int
	f    int  // facing: 1 right, -1 left
	img  *Img // drawing straight onto a picture (the flat view)
}

func (d *lbDraw) set(dx, dy int, c uint32) {
	x, y := d.x+dx*d.f, d.y+dy
	if d.img != nil {
		if c>>24 == 0xff {
			d.img.Set(x, y, c)
		} else {
			d.img.Blend(x, y, c)
		}
		return
	}
	if d.pen.Behind(x, y, d.inv, 1.06) {
		return // something nearer is in the way (or it's off the picture)
	}
	d.pen.Set(x, y, c)
}

// blend: a see-through pixel (a ripple, a splash).
func (d *lbDraw) blend(dx, dy int, c uint32) {
	x, y := d.x+dx*d.f, d.y+dy
	if d.img != nil {
		d.img.Blend(x, y, c)
		return
	}
	d.pen.Blend(x, y, c)
}

func (d *lbDraw) row(dx0, dx1, dy int, c uint32) {
	for x := dx0; x <= dx1; x++ {
		d.set(x, dy, c)
	}
}

func (g *Game) drawLiveBirds3D(s *scene3, m *Map) {
	w := g.W
	if len(w.LiveBirds) == 0 || w.Player == nil || w.Player.Map != m {
		return
	}
	r := s.r
	// seed and crumbs on the ground
	for i, fp := range w.BirdFood {
		if fp.Map != m.ID || fp.Left <= 0.01 {
			continue
		}
		sx, sy, dep := s.cam.Project(fp.X, m.GroundY(fp.X, fp.Y), fp.Y)
		if sx < -10 || sy < -10 || sx > float64(r.LW+10) || sy > float64(r.LH+10) {
			continue
		}
		pn, x, y := r.PenAt(sx, sy)
		d := &lbDraw{pen: pn, inv: float32(1 / dep), x: x, y: y, f: 1}
		col := e.Hex(0xd8c088)
		if fp.Kind == 1 {
			col = e.Hex(0xe8d8b0)
		}
		n := min(14, 2+int(fp.Left/3))
		for k := 0; k < n; k++ {
			h := e.Rnd01(i, k, 91)
			d.set(int((h-0.5)*12), int((e.Rnd01(i, k, 92)-0.5)*5), col)
		}
	}
	for _, b := range w.LiveBirds {
		if !w.birdVisible(b) {
			continue // in the leaves (birdfolk.go)
		}
		sx, sy, dep := s.cam.Project(b.X, b.H, b.Y)
		pn, x, y := r.PenAt(sx+0.5, sy+0.5) // (rounded to the nearest pixel before)
		if x < -16 || y < -16 || x > r.LW+16 || y > r.LH+16 {
			continue
		}
		d := &lbDraw{pen: pn, inv: float32(1 / dep), x: x, y: y, f: b.Face}
		if d.f == 0 {
			d.f = 1
		}
		bd := Birds[b.Sp]
		if b.State == lbFly || b.State == lbSweep || b.State == lbHover || b.State == lbStoop {
			// its shadow on the ground, while it's low
			if gy := m.GroundY(b.X, b.Y); b.H-gy < 90 {
				gx, gyy, _ := s.cam.Project(b.X, gy, b.Y)
				sh := e.WithAlpha(0x10180c, uint8(float64(70-int(b.H-gy)*2/3)*w.skyShadow()))
				spn, px0, py := r.PenAt(gx, gyy)
				for k := -1 - bd0(b).Size/2; k <= 1+bd0(b).Size/2; k++ {
					spn.Blend(px0+k, py, sh)
				}
			}
		}
		drawBird(d, bd, b)
	}
}

// drawBird: a bird as it is just now (FIXES §49): standing, hopping,
// pecking, looking about, its wings opening to take off, beating, gliding,
// turning, its wings spread and legs down to land, perched, swimming,
// bathing, carrying nest stuff, asleep on its roost.
func drawBird(d *lbDraw, bd *BirdDef, b *LiveBird) {
	switch {
	case b.Roost && (b.State == lbPerch || b.State == lbGround):
		drawBirdRoosting(d, bd, b)
	case b.State == lbFly && b.T < 0.22 && b.FH < b.TH+40:
		drawBirdWingsUp(d, bd, b, false) // taking off: wings up, legs still down
	case b.State == lbFly && b.Dur-b.T < 0.28 && (b.Next == lbPerch || b.Next == lbGround || b.Next == lbWade):
		drawBirdWingsUp(d, bd, b, true) // landing: wings spread, legs reaching
	case b.State == lbFly || b.State == lbSweep || b.State == lbSoar || b.State == lbHover:
		glide := b.State == lbSoar || (b.State == lbFly && bd.Size >= 3 && math.Sin(b.Flap*1.3) > 0.2)
		drawBirdFlying(d, bd, b, glide)
	case b.State == lbStoop:
		drawBirdFlying(d, bd, b, true)
	case b.State == lbSwim:
		drawBirdSwimming(d, bd, b)
	default:
		if b.Look > 0 && int(b.Look*5)%2 == 0 {
			d.f = -d.f // a quick look over its shoulder
		}
		drawBirdStanding(d, bd, b)
		if b.Bathe > 0 {
			drawBathing(d, b)
		}
	}
	if b.Twig && b.State != lbSwim {
		// a straw or twig for the nest, in its bill
		d.set(3, -3-bd.Size, e.Hex(0x9a7a4a))
		d.set(4, -4-bd.Size, e.Hex(0x9a7a4a))
	}
}

// drawBirdRoosting: fluffed up into a ball, head sunk into its shoulders,
// eyes shut.
func drawBirdRoosting(d *lbDraw, bd *BirdDef, b *LiveBird) {
	body, wing, belly := e.Hex(bd.Body), e.Hex(bd.Wing), e.Hex(bd.Belly)
	L := []int{4, 5, 6, 7, 9}[bd.Size]
	H := []int{3, 4, 4, 5, 6}[bd.Size]
	for k := 0; k < H; k++ {
		a, z := -L/2, L-L/2-1
		if k == 0 || k == H-1 {
			a, z = a+1, z-1
		}
		for x := a; x <= z; x++ {
			c := body
			switch {
			case k == 0:
				c = belly
			case x < 0:
				c = wing
			}
			d.set(x, -1-k, c)
		}
	}
	d.set(L-L/2-2, -H+1, e.Shade(body, 0.6)) // the shut eye
}

// drawBirdWingsUp: wings raised over the back (taking off) or spread and
// cupped (landing), the legs hanging.
func drawBirdWingsUp(d *lbDraw, bd *BirdDef, b *LiveBird, landing bool) {
	drawBirdStanding(d, bd, &LiveBird{Sp: b.Sp, State: lbPerch, Face: b.Face})
	wing := e.Hex(bd.Wing)
	span := []int{3, 4, 5, 6, 8}[bd.Size]
	H := []int{3, 3, 4, 4, 5}[bd.Size]
	top := -H - 1
	for k := 1; k <= span; k++ {
		y := top - k + 1
		if landing {
			y = top - k/2 // spread wide, cupped to brake
		}
		d.set(-k/2, y, wing)
		d.set(k/2+1, y, e.Shade(wing, 0.85))
	}
}

// drawBathing: splashing in the bath or the shallows, drops flying.
func drawBathing(d *lbDraw, b *LiveBird) {
	drop := e.WithAlpha(0xe8f4ff, 200)
	ph := int(b.Flap*12) % 4
	for k := 0; k < 3; k++ {
		x := -3 + k*3 + (ph+k)%2
		y := -2 - (ph+k*2)%4
		d.set(x, y, drop)
	}
}

func bd0(b *LiveBird) *BirdDef { return Birds[b.Sp] }

// drawBirdStanding: perched, on the ground, or wading.
func drawBirdStanding(d *lbDraw, bd *BirdDef, b *LiveBird) {
	body, wing, belly, beak := e.Hex(bd.Body), e.Hex(bd.Wing), e.Hex(bd.Belly), e.Hex(bd.Beak)
	legs := e.Hex(0x4a3a2a)
	peck := b.Peck > 0
	switch bd.Key {
	case "heron", "stork", "crane":
		// long legs, long neck, a dagger of a bill
		legs = e.Hex(bd.Beak)
		d.set(0, -1, legs)
		d.set(0, -2, legs)
		d.set(0, -3, legs)
		d.set(-1, -1, legs)
		d.set(-1, -2, legs)
		d.set(-1, -3, legs)
		d.row(-3, 1, -4, wing)
		d.row(-3, 2, -5, body)
		d.row(-2, 2, -6, body)
		d.set(-4, -5, wing) // tail
		if peck {
			d.set(2, -4, body)
			d.set(3, -3, body)
			d.set(4, -2, beak)
			d.set(5, -1, beak)
			return
		}
		d.set(2, -7, belly)
		d.set(2, -8, belly)
		d.set(2, -9, body)
		d.set(3, -10, body)
		d.set(4, -10, beak)
		d.set(5, -10, beak)
		d.set(6, -10, beak)
		return
	case "goose", "swan":
		d.set(0, -1, legs)
		d.set(-1, -1, legs)
		d.row(-3, 2, -2, belly)
		d.row(-3, 2, -3, wing)
		d.row(-2, 2, -4, body)
		if peck {
			d.set(3, -3, body)
			d.set(4, -2, body)
			d.set(5, -1, beak)
			return
		}
		d.set(3, -5, body)
		d.set(3, -6, body)
		d.set(3, -7, body)
		d.set(4, -7, beak)
		return
	case "tawnyowl", "barnowl":
		// upright and round-headed
		d.row(-1, 1, -1, belly)
		d.row(-1, 1, -2, belly)
		d.row(-1, 1, -3, wing)
		d.row(-1, 1, -4, body)
		d.row(-1, 1, -5, body)
		face := belly
		d.set(0, -4, face)
		d.set(1, -5, beak)
		return
	}
	sz := bd.Size
	upright := bd.Key == "kestrel" || bd.Key == "falcon" || bd.Key == "buzzard" || bd.Key == "eagle"
	if upright && b.State == lbPerch {
		h := 3 + sz
		for k := 1; k <= h; k++ {
			c := wing
			if k <= h/2 {
				c = belly
			}
			d.row(-1, 1, -k, c)
		}
		d.row(0, 1, -h-1, body)
		d.set(2, -h-1, beak)
		d.set(-2, -2, wing) // tail
		return
	}
	L := []int{5, 6, 7, 8, 10}[sz]
	H := []int{3, 3, 4, 4, 5}[sz]
	base := -1
	if sz >= 1 {
		d.set(0, -1, legs)
		if sz >= 3 {
			d.set(-1, -1, legs)
		}
		base = -2
	}
	x0, x1 := -L/2, L-L/2-1
	for k := 0; k < H; k++ {
		yy := base - k
		a, z := x0, x1
		if k == 0 || k == H-1 {
			a, z = x0+1, x1-1 // rounded
		}
		for xx := a; xx <= z; xx++ {
			c := body
			switch {
			case k == 0 || k == 1 && xx > 0:
				c = belly
			case xx < 1 && k < H-1:
				c = wing
			}
			d.set(xx, yy, c)
		}
	}
	// tail
	tail := 1
	switch bd.Key {
	case "magpie":
		tail = 5
	case "pheasant":
		tail = 6
	case "swallow", "woodpigeon", "dove", "jay", "crow", "raven", "gull", "starling":
		tail = 2
	}
	ty := base - H + 2
	for k := 1; k <= tail; k++ {
		d.set(x0-k+1, ty+k/3, wing)
		if tail > 2 && k <= tail-2 {
			d.set(x0-k+1, ty+k/3-1, wing)
		}
	}
	// head, eye and bill
	hy := base - H + 1
	hw := 2
	if sz >= 2 {
		hw = 3
	}
	hx := x1 - hw + 2
	head := body
	if bd.Key == "goldfinch" {
		head = e.Hex(0xd83a2a) // the red face
	}
	if peck {
		d.row(hx, hx+hw-1, hy+2, head)
		d.set(hx+hw, hy+3, beak)
		return
	}
	d.row(hx, hx+hw-1, hy, head)
	d.row(hx, hx+hw-1, hy-1, head)
	if bd.Key == "bluetit" {
		d.row(hx, hx+hw-1, hy-1, e.Hex(0x3a6ac8)) // the blue cap
	}
	d.set(hx+hw-1, hy-1, e.Hex(0x14100c)) // the eye
	d.set(hx+hw, hy, beak)
	if bd.Key == "kingfisher" || bd.Key == "woodpecker" || bd.Key == "blackbird" && sz >= 1 {
		d.set(hx+hw+1, hy, beak)
	}
}

// drawBirdFlying: seen from above and to the side, the body along the
// line of flight and the wings out either side of the shoulders, swept
// back; beating, they fold and open (fast for the small birds, slow for
// the big ones); gliding, they're held wide.
func drawBirdFlying(d *lbDraw, bd *BirdDef, b *LiveBird, glide bool) {
	body, wing, beak := e.Hex(bd.Body), e.Hex(bd.Wing), e.Hex(bd.Beak)
	if bd.Night {
		wing = e.Hex(bd.Belly) // an owl's pale underwing in the dusk
	}
	sz := bd.Size
	span := []int{3, 4, 5, 7, 9}[sz]
	L := []int{4, 5, 5, 6, 8}[sz]
	d.row(-L/2, L-L/2-1, 0, body)
	d.set(L-L/2, 0, beak)
	switch bd.Key {
	case "heron", "stork", "crane":
		d.set(-L/2-1, 0, beak) // the legs trailing
		d.set(-L/2-2, 0, beak)
	case "goose", "swan":
		d.set(L-L/2, 0, body) // the neck stretched out
		d.set(L-L/2+1, 0, beak)
	case "swallow":
		d.set(-L/2-1, -1, wing) // the forked tail
		d.set(-L/2-1, 1, wing)
	}
	n := span
	if !glide {
		rate := []float64{18, 14, 10, 7, 4}[sz]
		ph := math.Abs(math.Sin(b.Flap * rate))
		n = int(math.Round(float64(span) * (0.35 + 0.65*ph)))
	}
	for k := 1; k <= n; k++ {
		back := -(k * 2) / 3
		if glide && sz >= 3 {
			back = -k / 3 // broad wings held straight out
		}
		d.set(back, -k, wing)
		d.set(back, k, wing)
		if sz >= 3 && k < n {
			d.set(back-1, -k, wing) // a broad wing
			d.set(back-1, k, wing)
		}
	}
	if glide && sz >= 3 {
		// the long fingers at the tips
		back := -n/3 - 1
		d.set(back, -n-1, wing)
		d.set(back-1, n+1, wing)
	}
}

// drawBirdSwimming: low in the water, neck up.
func drawBirdSwimming(d *lbDraw, bd *BirdDef, b *LiveBird) {
	body, wing, beak := e.Hex(bd.Body), e.Hex(bd.Wing), e.Hex(bd.Beak)
	ripple := e.WithAlpha(0xd0e8f0, 120)
	L := []int{5, 6, 7, 9, 11}[bd.Size]
	d.row(-L/2, L-L/2-1, 0, wing)
	d.row(-L/2+1, L-L/2-1, -1, body)
	if b.Peck > 0 {
		d.set(L-L/2, 0, body) // head under
	} else {
		neck := 1 + bd.Size/2
		if bd.Key == "swan" {
			neck = 4
		}
		for k := 1; k <= neck; k++ {
			d.set(L-L/2-1, -1-k, body)
		}
		d.set(L-L/2, -1-neck, beak)
	}
	for k := -L / 2; k <= L-L/2; k++ {
		d.blend(k, 1, ripple)
	}
}

// drawBird2D: a bird in the flat view: its ground shadow while it flies
// (smaller and fainter the higher it is), and the bird itself as high
// above that as it really is.
func (g *Game) drawBird2D(view *Img, b *LiveBird, vx0, vy0 int) {
	m := g.W.Over
	gy := m.GroundY(b.X, b.Y)
	up := int((b.H - gy) / kV)
	x, y := ap(b.X)-vx0, ap(b.Y)-vy0
	bd := Birds[b.Sp]
	if b.State == lbFly || b.State == lbSweep || b.State == lbHover || b.State == lbSoar || b.State == lbStoop {
		if k := g.W.skyShadow(); up < 60 && k > 0.05 {
			a := uint8(float64(max(10, 70-up)) * k)
			w := 1 + bd.Size/2
			if up < 20 {
				w++
			}
			for k := -w; k <= w; k++ {
				view.Blend(x+k, y, e.WithAlpha(0x10180c, a))
			}
		}
	}
	f := b.Face
	if f == 0 {
		f = 1
	}
	drawBird(&lbDraw{img: view, x: x, y: y - up, f: f}, bd, b)
}

// skyShadow: how dark a small shadow on the ground is just now (FIXES §51):
// full in sunshine, faint under cloud or in rain or fog, gone at night.
func (w *World) skyShadow() float64 {
	k := e.Clamp(w.Daylight()*1.4-0.2, 0, 1)
	if wt := w.Weather; wt != nil {
		k *= 1 - 0.6*e.Clamp(wt.Cloud, 0, 1)
		k *= 1 - 0.5*e.Clamp(wt.Rain, 0, 1)
		k *= 1 - 0.7*e.Clamp(wt.Fog, 0, 1)
	}
	return k
}
