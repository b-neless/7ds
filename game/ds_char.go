package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Chibi character sprites in the handheld style: 32x32 frames (40x40 for
// giant-kin), a big head (about 45% of the body), short limbs, coloured dark
// outlines and light from the upper left. Sprites are composed in layers:
// back items, legs, torso and clothing, arms, head and face, hair, facial
// hair, headwear, race features, held items and conditions. Equipment in the
// Look (helmet, armour, cloak, sheathed weapon, shield) changes the sprite.

type cmetrics struct {
	fw, fh, cx, feet                   int
	headW, headH, torsoW, torsoH, legH int
	big                                bool
}

// sdvFigures: the Stardew-direction figures (SDV §11-12, §19): compact but
// not big-headed: an adult's head about two fifths of their height, a real
// torso, arms and legs, two tiles tall; children, toddlers and babies each
// their own build, not a grown-up shrunk. Every frame is painted to the one
// set of proportions (the old hand-drawn big heads are set aside).
var sdvFigures = true

func chibiMetrics(l *Look) cmetrics {
	if sdvFigures {
		return sdvMetrics(l)
	}
	// handheld-trainer proportions: a big round head on a sturdy little body
	// measured against Diamond/Pearl captures: a short body under a big head
	// (shoulders on row 20, feet on row 30)
	m := cmetrics{fw: 32, fh: 32, headW: 15, headH: 14, torsoW: 10, torsoH: 6, legH: 4}
	switch l.Build {
	case 0:
		m.torsoW = 9
	case 2:
		m.torsoW = 11
	case 3:
		m.torsoW = 12
	}
	switch l.Height {
	case 0:
		m.legH = 4
	case 2:
		m.legH = 6
		m.torsoH = 7
	}
	if l.Baby == 3 {
		// a toddler: a big round head on a short, small body
		m.headW, m.headH, m.torsoW, m.torsoH, m.legH = 12, 11, 6, 4, 2
	} else if l.Child {
		switch l.Grow {
		case 1: // little: a big head on a small body
			m.headW, m.headH, m.torsoW, m.torsoH, m.legH = 13, 12, 7, 5, 2
		case 3: // nearly grown: longer in the leg, broader
			m.headW, m.headH, m.torsoW, m.torsoH, m.legH = 14, 13, 9, 6, 4
		default:
			m.headW, m.headH, m.torsoW, m.torsoH, m.legH = 14, 13, 8, 6, 3
		}
	}
	if raceBig(l.Race) {
		m.fw, m.fh = 40, 40
		m.headW, m.headH = 16, 15
		m.torsoW += 5
		m.torsoH += 3
		m.legH += 2
		m.big = true
	}
	m.cx = m.fw / 2
	m.feet = m.fh - 2
	return m
}

const inkC = 0x20141c

func sc(v int) int {
	// scale old pose offsets (painted for 48px sprites) to chibi size
	if v >= 0 {
		return (v + 1) / 2
	}
	return -((-v + 1) / 2)
}

// lsc: a limb's swing, scaled to the figure: the new figures' longer arms
// and legs take three quarters of the painted stride, the old stubby ones
// half.
func lsc(v int) int {
	if !sdvFigures {
		return sc(v)
	}
	if v >= 0 {
		return (v*3 + 2) / 4
	}
	return -((-v*3 + 2) / 4)
}

func paintChibi(l *Look, dir int, p Pose) *Img {
	if dir == DirRight {
		return paintChibi(l, DirLeft, p).FlippedX()
	}
	m := chibiMetrics(l)
	img := e.NewImage(m.fw, m.fh)
	cx, feet := m.cx, m.feet
	legH := m.legH
	if p.Sit {
		legH = max(2, legH-2)
	}
	hipY := feet - legH
	bob := 0
	if p.BodyDY < 0 {
		bob = -1
	} else if p.BodyDY > 0 {
		bob = 1
	}
	if l.Elder {
		bob++
	}
	shoulderY := hipY - m.torsoH + 1 + bob
	headTop := shoulderY - m.headH + 1 + p.Bow
	if l.Elder {
		headTop++
	}
	tw := m.torsoW
	side := dir == DirLeft
	if side {
		tw = max(tw-2, 5)
	}
	tx0 := cx - tw/2
	tx1 := tx0 + tw - 1
	skin := e.Hex(l.Skin)
	c1, c2 := e.Hex(l.C1), e.Hex(l.C2)
	pants, boots := e.Hex(l.Pants), e.Hex(l.Boots)
	armour := l.Top == TopArmor
	if armour {
		pants = e.Hex(0x8a93a0)
		boots = e.Hex(0x6a7280)
	}
	longSkirt := l.Top == TopDress || l.Top == TopRobe

	// ---- behind the body: wings, cape, back weapon
	if l.Race == Sylph || l.Race == Lumen {
		chibiWings(img, l, dir, cx, shoulderY, p)
	}
	if dir != DirUp {
		paintTail(img, l, dir, cx, hipY, p)
	}
	if l.Cape && dir != DirUp {
		cc := e.Hex(l.CapeC)
		dk := e.Shade(cc, 0.72)
		if side {
			for y := shoulderY + 1; y <= hipY+2; y++ {
				w := 2 + (y-shoulderY)/3
				img.FillRect(tx1-1, y, w, 1, dk)
			}
		} else {
			img.FillRect(tx0-1, shoulderY+1, tw+2, hipY-shoulderY+3, dk)
		}
	}
	if dir != DirUp {
		chibiSheathed(img, l, dir, cx, tx0, tx1, shoulderY, hipY, true)
	}
	if dir == DirUp && p.Held != HNone {
		chibiHeld(img, p, cx+tw/2, hipY, dir)
	}

	// ---- far arm in side view
	sleeve := e.Hex(sleeveColor(l))
	if armour {
		sleeve = e.Hex(0xaab2be)
	}
	iron := e.Hex(0x9aa2ac)
	armC := func(ironArm bool, c uint32) uint32 {
		if ironArm {
			return iron
		}
		return c
	}
	if side && !l.NoArmL {
		sx, sy := cx+1, shoulderY+1
		hx, hy := sx+lsc(p.HandL[0]), hipY+lsc(p.HandL[1])
		img.ThickLine(sx, sy, hx, hy, 2, e.Shade(armC(l.IronArmL, sleeve), 0.7))
		img.FillRect(hx, hy, 2, 2, e.Shade(armC(l.IronArmL, skin), 0.8))
	}

	// ---- legs
	if !longSkirt || p.Sit {
		chibiLegs(img, m, dir, p, cx, tx0, tx1, hipY, feet, pants, boots)
	} else {
		// boots peek under the hem
		if side {
			img.FillRect(cx-2+lsc(p.LegA), feet-1, 3, 2, boots)
		} else {
			img.FillRect(tx0+1, feet-1-lsc(p.LegA), tw/2-1, 2, boots)
			img.FillRect(cx+1, feet-1-lsc(p.LegB), tw/2-1, 2, e.Shade(boots, 0.85))
		}
	}

	// ---- torso and clothing
	chibiTorso(img, l, dir, cx, tw, tx0, tx1, shoulderY, hipY, feet, c1, c2, skin, p.Sit)

	// ---- arms
	if side {
		if !l.NoArmR {
			sx, sy := cx-1, shoulderY+1
			hx, hy := sx+lsc(p.HandR[0]), hipY+lsc(p.HandR[1])
			img.ThickLine(sx, sy, hx, hy, 2, armC(l.IronArmR, sleeve))
			img.FillRect(hx, hy, 2, 2, armC(l.IronArmR, skin))
			if p.Held != HNone {
				chibiHeld(img, p, hx, hy, dir)
			}
		}
	} else {
		lsx, rsx := tx0-2, tx1+1
		sy := shoulderY + 1
		lhx, lhy := lsx+lsc(p.HandL[0]), hipY+lsc(p.HandL[1])
		rhx, rhy := rsx+lsc(p.HandR[0]), hipY+lsc(p.HandR[1])
		if dir == DirUp {
			lhx, rhx = rsx-lsc(p.HandL[0]), lsx-lsc(p.HandR[0])
			lsx, rsx = rsx, lsx
		}
		if !l.NoArmL {
			img.ThickLine(lsx, sy, lhx, lhy, 2, armC(l.IronArmL, sleeve))
			img.FillRect(lhx, lhy, 2, 2, armC(l.IronArmL, skin))
		}
		if !l.NoArmR {
			img.ThickLine(rsx, sy, rhx, rhy, 2, e.Shade(armC(l.IronArmR, sleeve), 0.88))
			img.FillRect(rhx, rhy, 2, 2, e.Shade(armC(l.IronArmR, skin), 0.92))
		}
		if armour {
			pc := e.Hex(0xc8d0da)
			img.FillRect(tx0-2, shoulderY, 3, 2, pc)
			img.FillRect(tx1, shoulderY, 3, 2, e.Shade(pc, 0.88))
		}
		if dir == DirDown && p.Held != HNone {
			hx, hy := lhx, lhy
			if p.HeldInR {
				hx, hy = rhx, rhy
			}
			chibiHeld(img, p, hx, hy, dir)
		}
		if l.Shield && dir == DirDown && p.Held == HNone {
			chibiShield(img, lhx-1, lhy-3, l)
		}
	}

	if dir == DirUp {
		paintTail(img, l, dir, cx, hipY, p)
	}
	// ---- head, face, hair, headwear: hand-drawn when the look is covered,
	// added after the body's outline pass below
	authHead := authoredHeadOK(l)
	if !authHead {
		chibiHead(img, l, m, dir, p, cx, headTop, skin)
	}

	// ---- over the back in back view: cape, shield, sheathed weapon
	if dir == DirUp {
		if l.Cape {
			cc := e.Hex(l.CapeC)
			img.FillRect(tx0-1, shoulderY+1, tw+2, hipY-shoulderY+3, cc)
			img.FillRect(tx0-1, shoulderY+1, tw+2, 1, e.Lighten(cc, 0.18))
			img.FillRect(cx, shoulderY+3, 1, hipY-shoulderY, e.Shade(cc, 0.8))
		}
		chibiSheathed(img, l, dir, cx, tx0, tx1, shoulderY, hipY, false)
		if l.Shield {
			chibiShield(img, cx-3, shoulderY+1, l)
		}
	}

	chibiOutline(img)
	if authHead {
		hd := e.NewImage(m.fw, m.fh)
		drawAuthoredHead(hd, l, dir, shoulderY-1+p.Bow, p.Eyes == 1)
		drawAuthoredExpression(hd, l, dir, shoulderY-1+p.Bow, p)
		img.Draw(hd, cx-16, 0)
	}
	if p.Glow || l.Race == Lumen {
		amt := 0.12
		if p.Glow {
			amt = 0.3
		}
		for i, c := range img.Pix {
			if c>>24 != 0 {
				img.Pix[i] = e.Mix(c, e.Hex(0xfff0a0), amt)
			}
		}
	}
	return img
}

// chibiOutline adds a dark outline tinted by the neighbouring colour.
func chibiOutline(img *Img) {
	W, H := img.W, img.H
	src := make([]uint32, len(img.Pix))
	copy(src, img.Pix)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if src[y*W+x]>>24 != 0 {
				continue
			}
			var nc uint32
			found := false
			for _, o := range [4][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
				nx, ny := x+o[0], y+o[1]
				if nx < 0 || ny < 0 || nx >= W || ny >= H {
					continue
				}
				c := src[ny*W+nx]
				if c>>24 > 0x80 {
					nc, found = c, true
					break
				}
			}
			if found {
				img.Pix[y*W+x] = e.Mix(nc, e.Hex(inkC), 0.74)
			}
		}
	}
}

func chibiLegs(img *Img, m cmetrics, dir int, p Pose, cx, tx0, tx1, hipY, feet int, pants, boots uint32) {
	if p.Sit {
		// thighs forward, feet dangling
		if dir == DirLeft {
			img.FillRect(cx-4, hipY, 5, 2, pants)
			img.FillRect(cx-4, hipY+2, 2, feet-hipY-2, pants)
			img.FillRect(cx-5, feet-1, 3, 2, boots)
		} else {
			img.FillRect(tx0+1, hipY+1, tx1-tx0-1, 2, pants)
			img.FillRect(tx0+1, feet-1, 3, 2, boots)
			img.FillRect(tx1-3, feet-1, 3, 2, boots)
		}
		return
	}
	if dir == DirLeft {
		// far leg darker, then near leg; LegA/LegB are forward offsets
		far, near := lsc(p.LegB), lsc(p.LegA)
		for i, off := range []int{far, near} {
			pc, bc := pants, boots
			if i == 0 {
				pc, bc = e.Shade(pants, 0.75), e.Shade(boots, 0.75)
			}
			x := cx - 2 - off
			img.FillRect(x, hipY+1, 3, feet-hipY-2, pc)
			img.FillRect(x-1, feet-1, 4, 2, bc)
		}
		return
	}
	// two legs with a dark parting between them
	lw := (tx1 - tx0 - 2) / 2
	liftL, liftR := lsc(p.LegA), lsc(p.LegB)
	if dir == DirUp {
		liftL, liftR = liftR, liftL
	}
	draw := func(x0, lift int, shade float64) {
		pc, bc := e.Shade(pants, shade), e.Shade(boots, shade)
		bottom := feet - lift
		img.FillRect(x0, hipY+1, lw, max(1, bottom-hipY-2), pc)
		img.FillRect(x0+lw-1, hipY+1, 1, max(1, bottom-hipY-2), e.Shade(pc, 0.85))
		img.FillRect(x0, bottom-1, lw, 2, bc)
		img.Set(x0, bottom, 0) // rounded toe
		img.Set(x0+lw-1, bottom, 0)
		img.Set(x0+1, bottom, bc)
		img.Set(x0, bottom-1, e.Lighten(bc, 0.25))
	}
	draw(tx0+1, liftL, 1)
	draw(tx1-lw, liftR, 0.86)
}

func chibiTorso(img *Img, l *Look, dir, cx, tw, tx0, tx1, sy, hipY, feet int, c1, c2, skin uint32, sit bool) {
	side := dir == DirLeft
	main := c1
	switch l.Top {
	case TopJerkin:
		main = c2
	case TopArmor:
		main = e.Hex(0xb8c0cc)
	}
	shade := e.Shade(main, 0.82)
	lite := e.Lighten(main, 0.16)
	for y := sy; y <= hipY; y++ {
		for x := tx0; x <= tx1; x++ {
			c := main
			switch {
			case x == tx1 || (side && x == tx0):
				c = shade
			case x == tx0 && !side && y > sy:
				c = lite
			case y == hipY:
				c = e.Shade(main, 0.9)
			}
			if y == sy && (x <= tx0+1 || x >= tx1-1) {
				continue // shoulders slope
			}
			img.Set(x, y, c)
		}
	}
	// light across the chest, a seam down the middle
	for x := tx0 + 1; x <= cx-1; x++ {
		img.Set(x, sy+1, lite)
	}
	if !side && dir == DirDown {
		for y := sy + 2; y < hipY-1; y++ {
			img.Set(cx, y, e.Shade(main, 0.9))
		}
	}
	switch l.Top {
	case TopTunic:
		belt := e.Hex(0x6a4428)
		img.FillRect(tx0, hipY-1, tw, 1, belt)
		if !side {
			img.Set(cx, hipY-1, e.Hex(0xd8b048))
		}
		// tunic hem flares a little
		if !sit {
			img.FillRect(tx0-1, hipY, 1, 2, shade)
			img.FillRect(tx1+1, hipY, 1, 2, shade)
			img.FillRect(tx0, hipY+1, tw, 1, main)
		}
	case TopVest:
		vc := c2
		img.FillRect(tx0, sy+1, 2, hipY-sy, vc)
		img.FillRect(tx1-1, sy+1, 2, hipY-sy, e.Shade(vc, 0.85))
		if dir == DirUp {
			img.FillRect(tx0, sy+1, tw, hipY-sy, vc)
		}
	case TopApron, TopSmock: // (the hand-drawn standing set draws a smock as an apron too)
		if dir != DirUp {
			ac := c2
			w := tw - 2
			if side {
				w = 3
			}
			x := tx0 + 1
			if side {
				x = tx0
			}
			img.FillRect(x, sy+2, w, hipY-sy+3, ac)
			img.FillRect(x, sy+2, w, 1, e.Shade(ac, 0.85))
		} else {
			img.FillRect(cx-1, sy+1, 2, hipY-sy, c2)
		}
	case TopArmor:
		// plate with a bright ridge and a belt
		if !side {
			img.FillRect(cx-1, sy+1, 2, hipY-sy-1, e.Lighten(main, 0.2))
		}
		img.FillRect(tx0, hipY-1, tw, 1, e.Hex(0x5a4030))
		img.FillRect(tx0, hipY, tw, 2, e.Hex(0x8a93a0))
	case TopJerkin:
		if !side && dir != DirUp {
			for y := sy + 1; y < hipY; y += 2 {
				img.Set(cx, y, e.Hex(0xe8d8b0))
			}
		}
		img.FillRect(tx0, hipY-1, tw, 1, e.Shade(main, 0.6))
	case TopCoat:
		// long coat to the knees, open front
		for y := hipY; y <= min(hipY+3, feet-2); y++ {
			img.FillRect(tx0, y, tw, 1, main)
			img.Set(tx1, y, shade)
		}
		if !side && dir != DirUp {
			img.FillRect(cx-1, sy+1, 2, hipY-sy+2, c2)
		}
	case TopDress, TopRobe:
		w := tw
		for y := hipY; y <= feet-1; y++ {
			if (y-hipY)%2 == 1 && w < tw+4 {
				w++
			}
			x := cx - w/2
			img.FillRect(x, y, w, 1, main)
			img.Set(x+w-1, y, shade)
		}
		img.FillRect(cx-(tw+3)/2, feet-1, tw+3, 1, e.Shade(main, 0.7))
		if l.Top == TopRobe && !side && dir != DirUp {
			img.FillRect(cx, sy+1, 1, feet-sy-2, c2)
		} else if l.Top == TopDress {
			img.FillRect(tx0, hipY-1, tw, 1, c2)
		}
	}
	// collar / neck
	if dir == DirDown && l.Top != TopArmor {
		img.Set(cx-1, sy, e.Shade(skin, 0.9))
		img.Set(cx, sy, e.Shade(skin, 0.9))
	}
}

func chibiHead(img *Img, l *Look, m cmetrics, dir int, p Pose, cx, top int, skin uint32) {
	hw, hh := m.headW, m.headH
	side := dir == DirLeft
	x0 := cx - hw/2
	if side {
		hw--
		x0 = cx - hw/2 - 1
	}
	x1, y1 := x0+hw-1, top+hh-1
	sk2 := e.Shade(skin, 0.86)
	skL := e.Lighten(skin, 0.1)
	// an egg shape: round crown, full cheeks, a narrower chin
	fcx := float64(x0+x1) / 2
	rx := float64(hw) / 2
	corner := func(x, y int) bool {
		dy := float64(y - top)
		dx := math.Abs(float64(x) - fcx)
		switch {
		case dy < 3:
			// the crown: an ellipse cap
			k := (3 - dy) / 3.4
			return dx > rx*math.Sqrt(math.Max(0, 1-k*k))-0.2
		case y >= y1-2:
			inset := 0.7
			switch y {
			case y1 - 1:
				inset = 1.5
			case y1:
				inset = 3
			}
			return dx > rx-inset-0.2
		}
		return false
	}
	for y := top; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if corner(x, y) {
				continue
			}
			c := skin
			switch {
			case side && x <= x0+1 && y > top+3:
				c = sk2
			case !side && x >= x1-1 && y > top+2:
				c = sk2
			case y >= y1-1:
				c = sk2
			case !side && x <= x0+2 && y > top+3 && y < y1-2:
				c = skL
			}
			img.Set(x, y, c)
		}
	}
	if l.Race == Stoneborn {
		for i := 0; i < 5; i++ {
			x := x0 + 2 + int(e.Rnd01(i, int(l.Skin), 7)*float64(hw-4))
			y := top + 2 + int(e.Rnd01(i, int(l.Skin), 8)*float64(hh-4))
			img.Set(x, y, e.Shade(skin, 0.78))
		}
	}
	// ears
	if l.Race == Sylph {
		ey := top + hh/2 - 1
		if dir == DirDown {
			img.Set(x0-1, ey, skin)
			img.Set(x0-2, ey-1, skin)
			img.Set(x1+1, ey, sk2)
			img.Set(x1+2, ey-1, sk2)
		} else if side {
			img.Set(x1-2, ey-1, sk2)
			img.Set(x1-1, ey-2, sk2)
		}
	}
	eyeY := top + hh*7/13
	if m.big {
		eyeY = top + hh/2 + 1
	}
	dark := e.Hex(0x2a2030)
	iris := e.Mix(e.Hex(l.Eye), dark, 0.35)
	if (l.Race == Duskborn && l.Mark == 4) || l.Race == Hollowborn {
		iris = e.Hex(0xd060ff)
	}
	if dir != DirUp {
		eyes := []int{x0 + 3, x1 - 4}
		if side {
			eyes = []int{x0 + 2}
		}
		for _, ex := range eyes {
			switch p.Eyes {
			case 1:
				img.Set(ex, eyeY+1, dark)
				img.Set(ex+1, eyeY+1, e.Shade(skin, 0.6))
			case 2:
				img.Set(ex, eyeY, dark)
				img.Set(ex-1, eyeY+1, dark)
				img.Set(ex+1, eyeY+1, dark)
			case 3:
				img.Set(ex, eyeY, dark)
				img.Set(ex, eyeY+1, iris)
				img.Set(ex+1, eyeY, e.Hex(0xffffff))
				img.Set(ex+1, eyeY+1, e.Hex(0xe8e8f0))
			default:
				// a tall dark eye with the iris low and a glint high
				img.Set(ex, eyeY-1, dark)
				img.Set(ex, eyeY, dark)
				img.Set(ex, eyeY+1, iris)
				img.Set(ex+1, eyeY, dark)
				img.Set(ex+1, eyeY+1, e.Shade(iris, 0.8))
				img.Set(ex+1, eyeY-1, e.Hex(0xfcfcff))
			}
			switch p.Brow {
			case 1:
				if ex < cx || side {
					img.Set(ex-1, eyeY-2, dark)
					img.Set(ex, eyeY-1, dark)
				} else {
					img.Set(ex+1, eyeY-2, dark)
					img.Set(ex, eyeY-1, dark)
				}
			case 2:
				if ex < cx || side {
					img.Set(ex, eyeY-2, dark)
					img.Set(ex-1, eyeY-1, dark)
				} else {
					img.Set(ex, eyeY-2, dark)
					img.Set(ex+1, eyeY-1, dark)
				}
			}
		}
		mouthY := eyeY + 3
		mx := cx - 1
		if side {
			mx = x0 + 1
		}
		lip := e.Mix(skin, e.Hex(0x8a2a2a), 0.55)
		switch p.Mouth {
		case 1:
			img.Set(mx, mouthY, lip)
			img.Set(mx+1, mouthY, lip)
		case 2:
			img.Set(mx, mouthY, e.Hex(0x5a1820))
			img.Set(mx+1, mouthY, e.Hex(0x5a1820))
			img.Set(mx, mouthY-1, lip)
		case 3:
			img.Set(mx, mouthY+1, lip)
			img.Set(mx+1, mouthY, lip)
		}
		if p.Blush || l.Mark == 3 {
			bc := e.Mix(skin, e.Hex(0xe06070), 0.4)
			if l.Mark == 3 {
				bc = e.Shade(skin, 0.75)
			}
			img.Set(x0+2, eyeY+2, bc)
			if !side {
				img.Set(x1-2, eyeY+2, bc)
			}
		}
		switch l.Mark {
		case 1: // scar
			sx := x1 - 3
			if side {
				sx = x0 + 3
			}
			img.Set(sx, eyeY-1, e.Shade(skin, 0.6))
			img.Set(sx+1, eyeY+1, e.Shade(skin, 0.6))
		case 2: // tattoo
			img.Set(x0+2, eyeY+2, e.Hex(0x3a5a8a))
			img.Set(x0+2, eyeY+3, e.Hex(0x3a5a8a))
		case 4:
			mc := raceMarkColor(l.Race)
			img.Set(x0+2, eyeY+2, e.Hex(mc))
			if !side {
				img.Set(x1-2, eyeY+2, e.Hex(mc))
			}
		}
		if l.Bandage {
			bc := e.Hex(0xf4f0e8)
			for x := x0; x <= x1; x++ {
				img.Set(x, top+2, bc)
			}
			img.Set(x1-1, top+3, e.Hex(0xc04040))
		}
	}
	chibiBeard(img, l, dir, x0, x1, top, y1, eyeY, cx)
	chibiHair(img, l, dir, x0, x1, top, y1, eyeY, cx)
	if l.Race == Duskborn && l.Hat != HatHelm && l.Hat != HatHood {
		hc := e.Hex(0x3a2a3a)
		if dir == DirDown || dir == DirUp {
			img.Set(x0+2, top-1, hc)
			img.Set(x0+1, top-2, hc)
			img.Set(x1-2, top-1, hc)
			img.Set(x1-1, top-2, hc)
		} else {
			img.Set(x0+4, top-1, hc)
			img.Set(x0+5, top-2, hc)
		}
	}
	paintRaceFeatures(img, l, dir, x0, x1, top, y1, eyeY, cx)
	chibiHat(img, l, dir, x0, x1, top, y1, eyeY, cx)
	if l.Race == Lumen && l.Hat != HatHelm {
		hc := e.WithAlpha(0xffe070, 200)
		for x := x0 + 2; x <= x1-2; x++ {
			img.Blend(x, top-4, hc)
		}
		img.Blend(x0+1, top-3, hc)
		img.Blend(x1-1, top-3, hc)
	}
}

func chibiBeard(img *Img, l *Look, dir, x0, x1, top, y1, eyeY, cx int) {
	if l.Beard == 0 || dir == DirUp {
		return
	}
	hc := e.Hex(l.HairC)
	sh := e.Shade(hc, 0.82)
	side := dir == DirLeft
	switch l.Beard {
	case 1: // stubble
		for x := x0 + 1; x <= x1-1; x++ {
			if (x+y1)%2 == 0 {
				img.Set(x, y1-1, e.Mix(e.Hex(l.Skin), hc, 0.5))
			}
		}
	case 2, 5: // full / long
		for y := eyeY + 2; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if side && x > x0+hwHalf(x0, x1) {
					continue
				}
				if y == eyeY+2 && x > x0+1 && x < x1-1 && !side {
					continue
				}
				img.Set(x, y, sh)
			}
		}
		mx := cx - 1
		if side {
			mx = x0 + 1
		}
		img.Set(mx, eyeY+3, e.Hex(0x5a1820))
		if l.Beard == 5 {
			for y := y1 + 1; y <= y1+3; y++ {
				w := 4 - (y - y1)
				x := cx - w/2
				if side {
					x = x0 + 1
				}
				img.FillRect(x, y, w, 1, hc)
			}
		}
	case 3: // moustache
		mx := cx - 2
		if side {
			mx = x0
		}
		img.FillRect(mx, eyeY+2, 4, 1, hc)
	case 4: // goatee
		mx := cx - 1
		if side {
			mx = x0 + 1
		}
		img.FillRect(mx, y1-1, 2, 2, hc)
	}
}

func hwHalf(x0, x1 int) int { return (x1 - x0) / 2 }

// chibiHair paints hair as a rounded mass in the handheld manner: a full
// crown wider than the skull, a fringe of separate locks over the brow,
// side locks, and the style's own shape (tails, buns, braids, curls),
// shaded in four tones with light from the upper left.
func chibiHair(img *Img, l *Look, dir, x0, x1, top, y1, eyeY, cx int) {
	hat := l.Hat
	covered := hat == HatHelm || hat == HatHood || hat == HatChef || hat == HatScarf
	if covered && l.Hair != HairLong && l.Hair != HairBraid && l.Hair != HairPony {
		return
	}
	if l.Hair == HairBald {
		return
	}
	hc := e.Hex(l.HairC)
	hd := e.Shade(hc, 0.72)
	hs := e.Shade(hc, 0.86)
	hl := e.Lighten(hc, 0.24)
	hx := e.Lighten(hc, 0.42)
	side := dir == DirLeft
	W := x1 - x0 + 1
	fcx := float64(x0+x1) / 2
	rx := float64(W)/2 + 0.9
	crownCY := float64(top) + 3.2
	mask := map[[2]int]bool{}
	add := func(x, y int) {
		if x >= 0 && y >= 0 && x < img.W && y < img.H {
			mask[[2]int{x, y}] = true
		}
	}
	// the crown: a dome a little wider than the head
	ry := 4.9
	if l.Hair == HairMohawk {
		rx = 2.2
	}
	for y := top - 3; y <= top+4; y++ {
		for x := x0 - 2; x <= x1+2; x++ {
			dx := (float64(x) + 0.5 - fcx) / rx
			dy := (float64(y) + 0.5 - crownCY) / ry
			if dx*dx+dy*dy <= 1 {
				add(x, y)
			}
		}
	}
	// spiky or curly outlines along the top
	switch l.Hair {
	case HairMessy:
		for _, k := range []int{-5, -2, 1, 4} {
			add(int(fcx)+k, top-3)
			add(int(fcx)+k+1, top-4)
		}
	case HairCurly:
		for x := x0 - 2; x <= x1+2; x += 2 {
			add(x, top-1)
			add(x, top+3)
		}
	}
	long := l.Hair == HairLong || l.Hair == HairBraid
	sideBottom := eyeY - 1
	switch l.Hair {
	case HairLong, HairBraid:
		sideBottom = y1 + 5
	case HairBob, HairCurly:
		sideBottom = y1
	case HairShort, HairMohawk:
		sideBottom = eyeY - 2
	}
	switch {
	case dir == DirUp:
		// the back of the head is all hair
		bottom := y1 - 1
		if long {
			bottom = y1 + 6
		} else if l.Hair == HairBob || l.Hair == HairCurly {
			bottom = y1 + 1
		}
		// the dome carries the top; below it the hair falls full and rounded
		for y := top + 2; y <= bottom; y++ {
			inset := 0
			if y > y1-2 || y == bottom {
				inset = 1
			}
			if long && y > y1+3 {
				inset = 2
			}
			for x := x0 - 1 + inset; x <= x1+1-inset; x++ {
				// the ends of the locks make a scalloped hem
				if y == bottom && (x-x0)%3 != 1 {
					continue
				}
				add(x, y)
			}
		}
		switch l.Hair {
		case HairPony:
			for y := y1 - 3; y <= y1+5; y++ {
				add(cx-1, y)
				add(cx, y)
				if y < y1+3 {
					add(cx+1, y)
				}
			}
		case HairBraid:
			for y := y1 + 4; y <= y1+9; y++ {
				add(cx-1, y)
				add(cx, y)
			}
		case HairBun:
			for y := top - 5; y <= top-1; y++ {
				for x := cx - 3; x <= cx+2; x++ {
					if (x == cx-3 || x == cx+2) && (y == top-5 || y == top-1) {
						continue
					}
					add(x, y)
				}
			}
		}
	case side:
		// back of the head and nape; a lock falls over the brow at the front
		mid := x0 + W/2 - 1
		for y := top; y <= sideBottom; y++ {
			for x := mid; x <= x1+1; x++ {
				if y > eyeY && x < mid+2 && !long {
					continue
				}
				add(x, y)
			}
		}
		for y := top + 2; y <= top+4; y++ {
			for x := x0; x <= x0+3-(y-top-2); x++ {
				add(x, y)
			}
		}
		for x := x0 + 1; x < mid; x++ {
			add(x, top+2)
		}
		switch l.Hair {
		case HairPony:
			for y := top + 3; y <= top+10; y++ {
				add(x1+2, y)
				add(x1+3, y)
			}
		case HairBun:
			for y := top - 4; y <= top; y++ {
				for x := x1 - 2; x <= x1+2; x++ {
					add(x, y)
				}
			}
		case HairSwept:
			for x := x0 - 1; x <= x0+5; x++ {
				add(x, top+3)
			}
		case HairBraid:
			for y := y1 + 4; y <= y1+8; y++ {
				add(x1, y)
				add(x1+1, y)
			}
		}
	default:
		// front: fringe of locks over the brow, side locks framing the face
		lockW := 3
		depth := func(x int) int {
			rel := x - x0
			d := 2
			switch l.Hair {
			case HairSwept:
				d = 4 - rel*4/W
			case HairBob, HairLong, HairBraid:
				d = 3
			case HairMohawk:
				return -1
			case HairBun, HairPony:
				d = 2
			}
			if rel%lockW == lockW-1 {
				d++ // the tip of a lock
			}
			return d
		}
		for x := x0; x <= x1; x++ {
			d := depth(x)
			for y := top + 3; y <= top+3+d; y++ {
				add(x, y)
			}
		}
		for y := top + 2; y <= sideBottom; y++ {
			add(x0-1, y)
			add(x0, y)
			add(x1, y)
			add(x1+1, y)
			if long && y > eyeY {
				add(x0-2, y)
				add(x1+2, y)
			}
		}
		switch l.Hair {
		case HairBun:
			for y := top - 5; y <= top-1; y++ {
				for x := cx - 3; x <= cx+2; x++ {
					if (x == cx-3 || x == cx+2) && (y == top-5 || y == top-1) {
						continue
					}
					add(x, y)
				}
			}
		case HairPony:
			add(x1+2, top+3)
			add(x1+2, top+4)
			add(x1+2, top+5)
		case HairBraid:
			for y := y1 + 3; y <= y1+7; y++ {
				add(x1+1, y)
				add(x1+2, y)
			}
		}
	}
	if l.Hair == HairMohawk {
		// shaved sides: keep the central crest only
		for k := range mask {
			if k[0] < cx-2 || k[0] > cx+1 {
				delete(mask, k)
			}
		}
		for y := top - 3; y <= top+1; y++ {
			add(cx-1, y)
			add(cx, y)
		}
	}
	if covered {
		// under a hood or helm only what hangs below shows
		for k := range mask {
			if k[1] <= y1-1 {
				delete(mask, k)
			}
		}
	}
	in := func(x, y int) bool { return mask[[2]int{x, y}] }
	for k := range mask {
		x, y := k[0], k[1]
		nx := (float64(x) + 0.5 - fcx) / rx
		ny := (float64(y) + 0.5 - float64(top)) / 7
		lit := -nx*0.55 - ny*0.8
		c := hc
		switch {
		case !in(x, y+1):
			c = hd // the underside of each lock
		case !in(x+1, y) && nx > 0:
			c = hd
		case lit > 0.62:
			c = hx
		case lit > 0.25:
			c = hl
		case lit < -0.55:
			c = hs
		}
		// strands between locks on the fringe
		if dir == DirDown && y >= top+3 && (x-x0)%3 == 2 && in(x, y+1) {
			c = hs
		}
		if dir == DirUp && y > top+1 && (x-x0)%3 == 0 && in(x, y+1) {
			c = hs // the parting between locks
		}
		img.Set(x, y, c)
	}
}

func chibiHat(img *Img, l *Look, dir, x0, x1, top, y1, eyeY, cx int) {
	if l.Hat == HatNone {
		return
	}
	c := e.Hex(l.HatC)
	sh := e.Shade(c, 0.78)
	hi := e.Lighten(c, 0.2)
	side := dir == DirLeft
	switch l.Hat {
	case HatCap:
		img.FillRect(x0, top-2, x1-x0+1, 4, c)
		img.FillRect(x1-1, top-2, 2, 4, sh)
		img.Set(x0+2, top-1, hi)
		if dir == DirDown {
			img.FillRect(x0+1, top+2, x1-x0-1, 1, sh)
		} else if side {
			img.FillRect(x0-2, top+1, 4, 1, sh)
		}
	case HatFeather:
		img.FillRect(x0, top-2, x1-x0+1, 4, c)
		img.FillRect(x0-1, top+1, x1-x0+3, 1, sh)
		fc := e.Hex(0xe8e0d0)
		if l.Race == Sylph {
			fc = e.Hex(0x80e0a0)
		}
		img.Set(x1-1, top-3, fc)
		img.Set(x1, top-4, fc)
		img.Set(x1+1, top-5, fc)
	case HatHood:
		for y := top - 2; y <= y1; y++ {
			for x := x0 - 1; x <= x1+1; x++ {
				if y == top-2 && (x <= x0 || x >= x1) {
					continue
				}
				// leave the face open
				if dir == DirDown && y >= top+2 && x >= x0+1 && x <= x1-1 {
					continue
				}
				if side && y >= top+2 && x <= x0+4 {
					continue
				}
				cc := c
				if x >= x1 {
					cc = sh
				}
				img.Set(x, y, cc)
			}
		}
		img.Set(x0+1, top-1, hi)
	case HatStraw:
		yc := e.Hex(0xe8c860)
		img.FillRect(x0+1, top-3, x1-x0-1, 3, yc)
		img.FillRect(x0+1, top-1, x1-x0-1, 1, e.Hex(0xb04030))
		img.FillRect(x0-3, top, x1-x0+7, 1, e.Shade(yc, 0.85))
		img.FillRect(x0-2, top+1, x1-x0+5, 1, e.Shade(yc, 0.7))
	case HatChef:
		wc := e.Hex(0xf8f8f4)
		img.FillRect(x0+1, top-5, x1-x0-1, 6, wc)
		img.FillRect(x0, top-6, x1-x0+1, 3, wc)
		img.FillRect(x1-1, top-6, 2, 7, e.Hex(0xd8d8dc))
		img.FillRect(x0, top, x1-x0+1, 2, e.Hex(0xe8e8ec))
	case HatHelm:
		mc := e.Hex(0xb8c2cc)
		ms := e.Shade(mc, 0.75)
		for y := top - 2; y <= eyeY; y++ {
			for x := x0 - 1; x <= x1+1; x++ {
				if y == top-2 && (x <= x0+1 || x >= x1-1) {
					continue
				}
				if y == top-1 && (x == x0-1 || x == x1+1) {
					continue
				}
				cc := mc
				if x >= x1 {
					cc = ms
				}
				if dir == DirDown && y >= eyeY-1 && x >= x0+1 && x <= x1-1 {
					continue
				}
				if side && y >= eyeY-1 && x <= x0+3 {
					continue
				}
				img.Set(x, y, cc)
			}
		}
		img.Set(x0+1, top-1, e.Lighten(mc, 0.3))
		img.Set(x0+2, top-1, e.Lighten(mc, 0.3))
		if dir == DirDown {
			img.FillRect(cx-1, eyeY-1, 2, 3, ms) // nasal guard
			img.FillRect(x0-1, eyeY-1, 2, 4, ms)
			img.FillRect(x1, eyeY-1, 2, 4, ms)
		}
		if l.HatC != 0 && l.HatC != 0xb8c2cc {
			// plume in the helmet's colour
			img.FillRect(cx-1, top-4, 2, 2, c)
			img.Set(cx+1, top-5, c)
		}
	case HatScarf:
		img.FillRect(x0-1, top-1, x1-x0+3, 4, c)
		img.FillRect(x1, top-1, 2, 4, sh)
		if dir == DirUp {
			img.FillRect(cx-1, top+3, 3, 3, sh)
		}
		if dir == DirDown {
			img.Set(x0+2, top, hi)
		}
	case HatCirclet:
		gc := e.Hex(0xf0c848)
		img.FillRect(x0, top+2, x1-x0+1, 1, gc)
		if dir == DirDown {
			img.Set(cx-1, top+2, e.Hex(l.HatC))
			img.Set(cx, top+2, e.Hex(l.HatC))
		}
	case HatBandana:
		img.FillRect(x0, top+1, x1-x0+1, 2, c)
		img.FillRect(x1-1, top+1, 2, 2, sh)
		if dir != DirDown {
			kx := x1 + 1
			img.Set(kx, top+2, c)
			img.Set(kx+1, top+3, sh)
		}
	}
}

func chibiWings(img *Img, l *Look, dir, cx, sy int, p Pose) {
	wc := e.WithAlpha(0xdff8ff, 170)
	ec := e.WithAlpha(0x9ad8f0, 220)
	if l.Race == Lumen {
		wc = e.WithAlpha(0xfff4d0, 170)
		ec = e.WithAlpha(0xf0d080, 220)
	}
	lift := 0
	if p.BodyDY < 0 {
		lift = 1
	}
	wing := func(x, y, dx int) {
		for i := 0; i < 6; i++ {
			h := 6 - i
			for j := 0; j < h; j++ {
				c := wc
				if j == 0 || j == h-1 || i == 5 {
					c = ec
				}
				img.Blend(x+dx*i, y-i/2+j-lift, c)
			}
		}
	}
	switch dir {
	case DirLeft:
		wing(cx+2, sy, 1)
	default:
		wing(cx-5, sy, -1)
		wing(cx+4, sy, 1)
	}
}

func chibiShield(img *Img, x, y int, l *Look) {
	c := e.Hex(0x8a5a32)
	if l.ShieldC != 0 {
		c = e.Hex(l.ShieldC)
	}
	img.FillRect(x, y, 5, 5, c)
	img.FillRect(x+1, y+5, 3, 1, c)
	img.Set(x+2, y+6, c)
	img.FillRect(x, y, 5, 1, e.Hex(0xc8d0da))
	img.Set(x+2, y+2, e.Hex(0xf0c848))
}

// chibiSheathed draws an equipped weapon carried on the hip or back when it
// is not in use, so equipment is always visible on the sprite.
func chibiSheathed(img *Img, l *Look, dir, cx, tx0, tx1, sy, hipY int, behind bool) {
	w := l.Weapon
	if w == HNone || w == HFists {
		return
	}
	onBack := w == HSpear || w == HStaff || w == HPick || w == HAxe || l.BigWeapon
	if onBack {
		if behind == (dir == DirUp) {
			return
		}
		// diagonal across the back, visible above a shoulder
		x, y := tx1+1, sy-3
		if dir == DirUp {
			x = tx0 - 1
		}
		for i := 0; i < 10; i++ {
			c := woodC
			if i < 2 && (w == HSpear) {
				c = steelC
			}
			if i < 3 && w == HStaff {
				c = e.Hex(0x8a60d0)
			}
			if l.BigWeapon && w == HSword {
				c = steelC
				if i > 6 {
					c = e.Hex(0x6a4428)
				}
			}
			xx := x - i/2
			if dir == DirUp {
				xx = x + i/2
			}
			img.Set(xx, y+i, c)
		}
		return
	}
	if !behind || dir == DirUp {
		if dir != DirUp {
			return
		}
	}
	// sword or dagger at the left hip
	switch dir {
	case DirDown:
		img.FillRect(tx0-1, hipY-1, 1, 4, e.Hex(0x5a3a24))
		img.Set(tx0-1, hipY-2, e.Hex(0xd8b048))
	case DirLeft:
		for i := 0; i < 5; i++ {
			img.Set(tx1+1+i/2, hipY-1+i, e.Hex(0x5a3a24))
		}
		img.Set(tx1, hipY-2, e.Hex(0xd8b048))
	case DirUp:
		img.FillRect(tx1+1, hipY-1, 1, 4, e.Hex(0x5a3a24))
	}
}

func chibiHeld(img *Img, p Pose, hx, hy, dir int) {
	h := p.Held
	ang := p.HeldAngle
	long := func(n int, shaft uint32) (int, int) {
		dx, dy := math.Cos(ang), math.Sin(ang)
		ex, ey := hx, hy
		for i := 0; i < n; i++ {
			ex, ey = hx+int(math.Round(dx*float64(i))), hy+int(math.Round(dy*float64(i)))
			img.Set(ex, ey, shaft)
		}
		return ex, ey
	}
	switch h {
	case HWoodSword:
		dx, dy := math.Cos(ang), math.Sin(ang)
		img.Set(hx, hy, e.Hex(0x4a3020))
		for i := 1; i < 8; i++ {
			img.Set(hx+int(math.Round(dx*float64(i))), hy+int(math.Round(dy*float64(i))), e.Hex(0xc09a68))
		}
	case HSword:
		dx, dy := math.Cos(ang), math.Sin(ang)
		// pommel and grip, guard, blade
		img.Set(hx-int(math.Round(dx)), hy-int(math.Round(dy)), e.Hex(0xd8b048))
		img.Set(hx, hy, e.Hex(0x5a3a24))
		gx, gy := hx+int(math.Round(dx)), hy+int(math.Round(dy))
		img.Set(gx-int(math.Round(dy)), gy+int(math.Round(dx)), e.Hex(0xd8b048))
		img.Set(gx+int(math.Round(dy)), gy-int(math.Round(dx)), e.Hex(0xd8b048))
		for i := 2; i < 9; i++ {
			c := steelC
			if i == 8 {
				c = e.Hex(0xffffff)
			}
			img.Set(hx+int(math.Round(dx*float64(i))), hy+int(math.Round(dy*float64(i))), c)
		}
	case HSpear:
		ex, ey := long(13, woodC)
		img.Set(ex+int(math.Round(math.Cos(ang))), ey+int(math.Round(math.Sin(ang))), steelC)
		img.Set(ex, ey, steelC)
	case HStaff:
		ex, ey := long(12, woodC)
		img.FillRect(ex-1, ey-1, 2, 2, e.Hex(0x9a70e8))
		img.Set(ex-1, ey-1, e.Hex(0xe0d0ff))
	case HAxe, HPick, HHammer:
		ex, ey := long(7, woodC)
		px, py := -math.Sin(ang), math.Cos(ang)
		for i := -1; i <= 1; i++ {
			img.Set(ex+int(math.Round(px*float64(i))), ey+int(math.Round(py*float64(i))), steelC)
		}
		switch h {
		case HAxe:
			img.Set(ex+int(math.Round(px*2)), ey+int(math.Round(py*2)), steelC)
			img.Set(ex-int(math.Round(math.Cos(ang))), ey-int(math.Round(math.Sin(ang))), steelC)
		case HPick:
			img.Set(ex+int(math.Round(px*2)), ey+int(math.Round(py*2)), e.Shade(steelC, 0.8))
			img.Set(ex-int(math.Round(px*2)), ey-int(math.Round(py*2)), e.Shade(steelC, 0.8))
		case HHammer:
			img.Set(ex+int(math.Round(math.Cos(ang))), ey+int(math.Round(math.Sin(ang))), e.Shade(steelC, 0.7))
		}
	case HRod:
		ex, ey := long(14, woodC)
		img.VLine(ex, ey, ey+5, e.WithAlpha(0xe0e0e0, 160))
	case HBroom:
		ex, ey := long(10, woodC)
		img.FillRect(ex-1, ey-1, 3, 3, e.Hex(0xd8b060))
	case HScythe:
		// a long snath; the blade hangs off its end, curving back
		ex, ey := long(10, woodC)
		dx, dy := math.Cos(ang), math.Sin(ang)
		px, py := -dy, dx
		if py > 0 {
			px, py = -px, -py // the blade's edge rides up off the ground
		}
		gx, gy := hx+int(math.Round(dx*4)), hy+int(math.Round(dy*4))
		img.Set(gx+int(math.Round(px)), gy+int(math.Round(py)), woodC) // the grip
		for i := 1; i <= 5; i++ {
			bx := float64(ex) + px*float64(i)*0.6 - dx*float64(i)*0.8
			by := float64(ey) + py*float64(i)*0.6 - dy*float64(i)*0.8
			c := steelC
			if i == 5 {
				c = e.Hex(0xffffff)
			}
			img.Set(int(math.Round(bx)), int(math.Round(by)), c)
		}
	case HTorch:
		img.FillRect(hx, hy-3, 1, 4, woodC)
		img.FillRect(hx-1, hy-6, 3, 3, e.Hex(0xff9a30))
		img.Set(hx, hy-6, e.Hex(0xfff080))
	case HBook:
		img.FillRect(hx-1, hy-2, 4, 3, e.Hex(0x7a3a2a))
		img.FillRect(hx, hy-2, 2, 1, e.Hex(0xf0e8d0))
	case HMug:
		img.FillRect(hx, hy-2, 2, 3, e.Hex(0xb08050))
		img.Set(hx, hy-2, e.Hex(0xfff8e0))
		img.Set(hx+2, hy-1, e.Hex(0x8a6038))
	case HBread, HDough:
		c := e.Hex(0xd8a050)
		if h == HDough {
			c = e.Hex(0xf0e8d0)
		}
		img.FillRect(hx-1, hy-1, 3, 2, c)
		img.Set(hx-1, hy-1, e.Lighten(c, 0.2))
	case HBowl:
		img.FillRect(hx-1, hy-1, 3, 2, e.Hex(0xc8a070))
		img.Set(hx, hy-2, e.Hex(0xe8d8a0))
	case HFish:
		img.FillRect(hx-1, hy-1, 4, 2, e.Hex(0x8ab0c8))
		img.Set(hx+3, hy-2, e.Hex(0x6a90a8))
	case HLute:
		img.FillRect(hx-2, hy-2, 4, 4, e.Hex(0xb07a40))
		img.Set(hx-1, hy-1, e.Hex(0x3a2418))
		img.Line(hx+2, hy-2, hx+5, hy-5, e.Hex(0x7a5030))
	case HBucket, HCan:
		img.FillRect(hx-1, hy, 3, 3, e.Hex(0x8a8a90))
		img.FillRect(hx-1, hy, 3, 1, e.Hex(0x5a90c8))
	case HBasket:
		img.FillRect(hx-2, hy, 4, 3, e.Hex(0xb08848))
		img.Set(hx-1, hy, e.Hex(0xe05040))
	case HLetter:
		img.FillRect(hx-1, hy-1, 3, 2, e.Hex(0xf4ecd8))
	case HFlower:
		img.VLine(hx, hy-3, hy, e.Hex(0x3a8a3a))
		img.Set(hx, hy-4, e.Hex(0xe85a8a))
	}
}

// ---------------------------------------------------------------------------
// Portraits for dialogue: the chibi head and shoulders at 4x.

func chibiPortrait(l *Look, p Pose) *Img {
	m := chibiMetrics(l)
	full := paintChibi(l, DirDown, p)
	hipY := m.feet - m.legH
	sy := hipY - m.torsoH + 1
	top := sy - m.headH - 5
	cw := m.headW + 8
	crop := full.Sub(m.cx-cw/2, max(top, 0), cw, m.headH+9)
	out := e.NewImage(crop.W*4, crop.H*4)
	out.DrawScaled(crop, 0, 0, 4)
	return out
}

// chibiLyingHead is the head alone, eyes closed, for characters in bed.
func chibiLyingHead(l *Look) *Img {
	m := chibiMetrics(l)
	full := paintChibi(l, DirDown, Pose{Eyes: 1, HandL: [2]int{0, 1}, HandR: [2]int{0, 1}})
	hipY := m.feet - m.legH
	sy := hipY - m.torsoH + 1
	top := sy - m.headH - 4
	return full.Sub(0, max(top, 0), m.fw, m.headH+5)
}

// sdvMetrics: the proportions of a figure, by build, height and age.
func sdvMetrics(l *Look) cmetrics {
	// a grown person: 13-wide head 12 tall (hair included), shoulders and a
	// body of 8, legs of 7: feet on row 30 of the 32-pixel frame
	// (matching the hand-drawn figures: shoulders on row 16, the chin on 15)
	m := cmetrics{fw: 32, fh: 32, headW: 13, headH: 12, torsoW: 10, torsoH: 9, legH: 6}
	switch l.Build {
	case 0:
		m.torsoW = 8
	case 2:
		m.torsoW = 10
	case 3:
		m.torsoW = 11
	}
	switch l.Height {
	case 0:
		m.legH, m.torsoH = 5, 9
	case 2:
		m.legH, m.torsoH = 7, 9
	}
	if l.Baby == 3 {
		// a toddler: a round head, a small soft body, short legs
		m.headW, m.headH, m.torsoW, m.torsoH, m.legH = 11, 10, 6, 4, 2
	} else if l.Child {
		switch l.Grow {
		case 1: // a little child
			m.headW, m.headH, m.torsoW, m.torsoH, m.legH = 12, 11, 7, 5, 3
		case 3: // nearly grown: longer in the leg (and still short of a grown one)
			m.headW, m.headH, m.torsoW, m.torsoH, m.legH = 13, 12, 8, 6, 5
		default:
			m.headW, m.headH, m.torsoW, m.torsoH, m.legH = 12, 11, 7, 6, 4
		}
	}
	if raceBig(l.Race) {
		m.fw, m.fh = 40, 40
		m.headW, m.headH = 15, 13
		m.torsoW += 4
		m.torsoH += 3
		m.legH += 2
		m.big = true
	}
	m.cx = m.fw / 2
	m.feet = m.fh - 2
	return m
}
