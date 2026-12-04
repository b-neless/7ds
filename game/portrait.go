package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Portraits are painted on their own at bust scale (44x44), not enlarged
// from the walking sprite: an egg-shaped face with ears, real eyes (white,
// iris, pupil, lid and a glint), brows that carry the mood, a nose, a mouth,
// the same hair style and colours as the sprite painted as large locks,
// headwear, facial hair, marks and scars, the race's features, and the
// collar of what they're wearing. Expressions follow the Pose fields used
// everywhere else (Eyes, Mouth, Brow, Blush).

const portraitSize = 40

func paintPortrait(l *Look, p Pose) *Img {
	S := portraitSize
	img := e.NewImage(S, S)
	skin := e.Hex(l.Skin)
	skS := e.Shade(skin, 0.84)
	skD := e.Shade(skin, 0.7)
	skL := e.Lighten(skin, 0.1)
	cx := 20.0
	cy := 19.0
	rx, ry := 9.5, 10.5
	if l.Child {
		rx, ry, cy = 9.5, 9.5, 21
	}
	if raceBig(l.Race) {
		rx += 1
	}
	// ---- shoulders and clothing
	c1, c2 := e.Hex(l.C1), e.Hex(l.C2)
	if l.Top == TopArmor {
		c1, c2 = e.Hex(0xb8c0cc), e.Hex(0x8a93a0)
	}
	if l.Top == TopJerkin {
		c1 = c2
	}
	for y := 32; y < S; y++ {
		w := 11 + (y-32)*2
		for x := int(cx) - w; x <= int(cx)+w; x++ {
			c := c1
			if x > int(cx)+w-3 {
				c = e.Shade(c1, 0.82)
			} else if x < int(cx)-w+3 {
				c = e.Lighten(c1, 0.1)
			}
			img.Set(x, y, c)
		}
	}
	if l.Cape {
		cc := e.Hex(l.CapeC)
		for y := 32; y < S; y++ {
			w := 11 + (y-32)*2
			img.Set(int(cx)-w, y, cc)
			img.Set(int(cx)-w+1, y, cc)
			img.Set(int(cx)+w, y, e.Shade(cc, 0.8))
			img.Set(int(cx)+w-1, y, e.Shade(cc, 0.8))
		}
	}
	// neck and collar
	img.FillRect(int(cx)-4, 29, 9, 6, skS)
	img.FillRect(int(cx)-4, 33, 9, 1, skD)
	switch l.Top {
	case TopArmor:
		img.FillRect(int(cx)-9, 34, 19, 3, e.Hex(0xd8dee8))
		img.FillRect(int(cx)-1, 36, 3, 8, e.Hex(0xe8eef6))
	case TopRobe, TopDress:
		for i := 0; i < 5; i++ {
			img.Set(int(cx)-4+i, 34+i, c2)
			img.Set(int(cx)+4-i, 34+i, c2)
		}
	case TopApron:
		img.FillRect(int(cx)-6, 38, 13, 6, c2)
	default:
		img.FillRect(int(cx)-5, 34, 11, 2, c2)
		img.Set(int(cx), 36, c2)
	}
	// ---- the face
	face := func(x, y int) bool {
		dx := (float64(x) + 0.5 - cx) / rx
		dy := (float64(y) + 0.5 - cy) / ry
		if dy > 0.25 {
			// the jaw narrows toward the chin
			dx *= 1 + (dy-0.25)*0.55
		}
		return dx*dx+dy*dy <= 1
	}
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			if !face(x, y) {
				continue
			}
			dx := (float64(x) + 0.5 - cx) / rx
			dy := (float64(y) + 0.5 - cy) / ry
			lit := -dx*0.6 - dy*0.35
			c := skin
			switch {
			case lit < -0.55:
				c = skD
			case lit < -0.28:
				c = skS
			case lit > 0.45:
				c = skL
			}
			img.Set(x, y, c)
		}
	}
	// ears
	earY := int(cy) + 1
	ear := func(x int, left bool) {
		img.FillRect(x, earY-2, 2, 5, skS)
		img.Set(x+map[bool]int{true: 1, false: 0}[left], earY, skD)
	}
	ear(int(cx-rx)-1, true)
	ear(int(cx+rx), false)
	if l.Race == Sylph || l.Race == Faelorn {
		for i := 0; i < 5; i++ {
			img.Set(int(cx-rx)-1-i, earY-2-i/2, skS)
			img.Set(int(cx+rx)+1+i, earY-2-i/2, skS)
		}
	}
	// ---- eyes, brows, nose, mouth
	eyeY := int(cy) + 1
	if l.Child {
		eyeY = int(cy) + 2
	}
	iris := e.Hex(l.Eye)
	if (l.Race == Duskborn && l.Mark == 4) || l.Race == Hollowborn {
		iris = e.Hex(0xd060ff)
	}
	ink := e.Hex(0x2a1e26)
	hairC := e.Hex(l.HairC)
	browC := e.Shade(hairC, 0.6)
	for side := -1; side <= 1; side += 2 {
		ex := int(cx) + side*4 - 1
		if side < 0 {
			ex = int(cx) - 6
		}
		switch p.Eyes {
		case 1: // closed
			img.FillRect(ex, eyeY+1, 4, 1, ink)
		case 2: // happy arcs
			img.Set(ex, eyeY+1, ink)
			img.FillRect(ex+1, eyeY, 2, 1, ink)
			img.Set(ex+3, eyeY+1, ink)
		default:
			img.FillRect(ex, eyeY, 4, 3, e.Hex(0xf8f6f0))
			img.FillRect(ex+1, eyeY, 2, 3, iris)
			img.Set(ex+1, eyeY+1, e.Shade(iris, 0.45))
			img.Set(ex+2, eyeY+1, e.Shade(iris, 0.45))
			img.Set(ex+1, eyeY, e.Hex(0xffffff))
			img.FillRect(ex-1, eyeY-1, 6, 1, ink) // upper lid
			if p.Eyes == 3 {
				img.FillRect(ex, eyeY-1, 4, 1, e.Hex(0xf8f6f0))
				img.FillRect(ex-1, eyeY-2, 6, 1, ink)
			}
			if l.Elder {
				img.Set(ex, eyeY+4, skD)
				img.Set(ex+3, eyeY+4, skD)
			}
		}
		// brows carry the mood
		by := eyeY - 3
		switch p.Brow {
		case 1: // angry: inner ends down
			if side < 0 {
				img.Set(ex, by-1, browC)
				img.FillRect(ex+1, by, 2, 1, browC)
				img.Set(ex+3, by+1, browC)
			} else {
				img.Set(ex, by+1, browC)
				img.FillRect(ex+1, by, 2, 1, browC)
				img.Set(ex+3, by-1, browC)
			}
		case 2: // worried: inner ends up
			if side < 0 {
				img.Set(ex, by+1, browC)
				img.FillRect(ex+1, by, 2, 1, browC)
				img.Set(ex+3, by-1, browC)
			} else {
				img.Set(ex, by-1, browC)
				img.FillRect(ex+1, by, 2, 1, browC)
				img.Set(ex+3, by+1, browC)
			}
		default:
			img.FillRect(ex, by, 4, 1, browC)
		}
	}
	// nose
	ny := eyeY + 4
	img.Set(int(cx), ny, skD)
	img.Set(int(cx)+1, ny+1, skD)
	img.Set(int(cx)-1, ny+1, skS)
	// mouth
	my := eyeY + 7
	lip := e.Mix(skin, e.Hex(0x9a3a3a), 0.6)
	switch p.Mouth {
	case 1: // smile
		img.Set(int(cx)-3, my-1, lip)
		img.FillRect(int(cx)-2, my, 5, 1, lip)
		img.Set(int(cx)+3, my-1, lip)
	case 2: // talking
		img.FillRect(int(cx)-2, my-1, 5, 3, e.Hex(0x5a1820))
		img.FillRect(int(cx)-1, my+1, 3, 1, e.Hex(0xd86a6a))
	case 3: // frown
		img.Set(int(cx)-3, my+1, lip)
		img.FillRect(int(cx)-2, my, 5, 1, lip)
		img.Set(int(cx)+3, my+1, lip)
	default:
		img.FillRect(int(cx)-2, my, 4, 1, lip)
	}
	if p.Blush || l.Mark == 3 {
		bc := e.Mix(skin, e.Hex(0xe06070), 0.35)
		if l.Mark == 3 {
			bc = e.Shade(skin, 0.75) // freckles
		}
		for _, x := range []int{int(cx) - 7, int(cx) - 5, int(cx) + 5, int(cx) + 7} {
			img.Set(x, eyeY+4, bc)
		}
	}
	switch l.Mark {
	case 1: // scar across the cheek
		for i := 0; i < 6; i++ {
			img.Set(int(cx)+3+i/2, eyeY-2+i, e.Mix(skin, e.Hex(0x8a3a3a), 0.5))
		}
	case 2:
		img.FillRect(int(cx)-8, eyeY+3, 1, 4, e.Hex(0x3a5a8a))
	case 4:
		mc := e.Hex(raceMarkColor(l.Race))
		img.FillRect(int(cx)-8, eyeY+4, 2, 1, mc)
		img.FillRect(int(cx)+7, eyeY+4, 2, 1, mc)
	}
	if l.Race == Stoneborn {
		for i := 0; i < 6; i++ {
			x := int(cx) - 7 + int(e.Rnd01(i, int(l.Skin), 7)*14)
			y := int(cy) - 6 + int(e.Rnd01(i, int(l.Skin), 8)*14)
			img.Set(x, y, skD)
		}
	}
	// facial hair
	if l.Beard > 0 {
		bc := hairC
		bs := e.Shade(hairC, 0.78)
		for y := my - 2; y <= int(cy+ry)+2; y++ {
			for x := int(cx - rx); x <= int(cx+rx); x++ {
				if !face(x, y) && y < int(cy+ry) {
					continue
				}
				dx := math.Abs(float64(x) + 0.5 - cx)
				if l.Beard == 1 && y > my+1 {
					continue // moustache only
				}
				if l.Beard == 1 && (y < my-1 || dx > 5) {
					continue
				}
				if y == my && dx < 2.5 && l.Beard > 1 {
					continue // the mouth shows through
				}
				if y > int(cy+ry)-1 && dx > rx-2-float64(y-int(cy+ry))*2 {
					continue
				}
				c := bc
				if (x+y)%3 == 0 || x > int(cx)+3 {
					c = bs
				}
				img.Set(x, y, c)
			}
		}
	}
	portraitHair(img, l, cx, cy, rx, ry, eyeY)
	portraitHat(img, l, cx, cy, rx, ry)
	// race features over the hair
	switch l.Race {
	case Duskborn, Wyrmblood:
		hc := e.Hex(0x3a2a3a)
		if l.Race == Wyrmblood {
			hc = e.Hex(0x8a6a4a)
		}
		for i := 0; i < 5; i++ {
			img.Set(int(cx)-6-i/2, int(cy-ry)-1-i, hc)
			img.Set(int(cx)+6+i/2, int(cy-ry)-1-i, hc)
		}
	case Wildkin:
		ec := e.Hex(l.HairC)
		for i := 0; i < 6; i++ {
			img.FillRect(int(cx)-9+i/2, int(cy-ry)-5+i, 4-i/2, 1, ec)
			img.FillRect(int(cx)+6-i/2+i/2, int(cy-ry)-5+i, 4-i/2, 1, ec)
		}
	case Lumen:
		hc := e.WithAlpha(0xffe070, 200)
		for x := int(cx) - 8; x <= int(cx)+8; x++ {
			img.Blend(x, 1, hc)
		}
	}
	chibiOutline(img)
	return img
}

// portraitHair: the style from the Look, painted as large shaded locks.
func portraitHair(img *Img, l *Look, cx, cy, rx, ry float64, eyeY int) {
	hat := l.Hat
	covered := hat == HatHelm || hat == HatHood || hat == HatChef || hat == HatScarf
	if l.Hair == HairBald {
		return
	}
	hc := e.Hex(l.HairC)
	hd := e.Shade(hc, 0.7)
	hs := e.Shade(hc, 0.85)
	hl := e.Lighten(hc, 0.22)
	hx := e.Lighten(hc, 0.4)
	mask := map[[2]int]bool{}
	add := func(x, y int) {
		if x >= 0 && y >= 0 && x < img.W && y < img.H {
			mask[[2]int{x, y}] = true
		}
	}
	top := cy - ry
	crx, cry := rx+1.6, 7.0
	if l.Hair == HairMohawk {
		crx = 3
	}
	for y := int(top) - 3; y <= int(top)+9; y++ {
		for x := int(cx-crx) - 1; x <= int(cx+crx)+1; x++ {
			dx := (float64(x) + 0.5 - cx) / crx
			dy := (float64(y) + 0.5 - (top + 5)) / cry
			if dx*dx+dy*dy <= 1 {
				add(x, y)
			}
		}
	}
	// fringe: locks over the brow
	lock := 4
	for x := int(cx - rx); x <= int(cx+rx); x++ {
		d := 3
		rel := x - int(cx-rx)
		switch l.Hair {
		case HairSwept:
			d = 7 - rel*6/int(2*rx)
		case HairBob, HairLong, HairBraid:
			d = 4
		case HairMohawk:
			d = -1
		}
		if rel%lock == lock-1 || rel%lock == 0 {
			d++
		}
		for y := int(top) + 6; y <= int(top)+6+d; y++ {
			add(x, y)
		}
	}
	sideBottom := eyeY - 1
	switch l.Hair {
	case HairLong, HairBraid:
		sideBottom = img.H - 4
	case HairBob, HairCurly:
		sideBottom = int(cy + ry - 2)
	case HairShort, HairMohawk:
		sideBottom = eyeY - 3
	}
	for y := int(top) + 4; y <= sideBottom; y++ {
		w := 2
		if l.Hair == HairLong || l.Hair == HairBraid {
			w = 4
		}
		for k := 0; k < w; k++ {
			add(int(cx-rx)-1+k, y)
			add(int(cx+rx)+1-k, y)
		}
	}
	switch l.Hair {
	case HairMessy:
		for _, k := range []int{-8, -4, 0, 4, 8} {
			add(int(cx)+k, int(top)-4)
			add(int(cx)+k+1, int(top)-5)
			add(int(cx)+k, int(top)-3)
		}
	case HairCurly:
		for x := int(cx-crx) - 1; x <= int(cx+crx)+1; x += 3 {
			for y := int(top) - 3; y <= sideBottom; y += 4 {
				if mask[[2]int{x, y}] || mask[[2]int{x + 1, y + 1}] {
					add(x-1, y)
					add(x, y-1)
				}
			}
		}
	case HairBun:
		for y := int(top) - 8; y <= int(top)-1; y++ {
			for x := int(cx) - 4; x <= int(cx)+4; x++ {
				dx := (float64(x) + 0.5 - cx) / 4.5
				dy := (float64(y) + 0.5 - (top - 4.5)) / 4
				if dx*dx+dy*dy <= 1 {
					add(x, y)
				}
			}
		}
	case HairPony:
		for y := int(top) + 4; y <= int(cy)+10; y++ {
			add(int(cx+rx)+2, y)
			add(int(cx+rx)+3, y)
		}
	case HairBraid:
		for y := int(cy) + 8; y <= img.H-2; y++ {
			add(int(cx+rx)+1, y)
			add(int(cx+rx)+2, y)
		}
	}
	if l.Hair == HairMohawk {
		for k := range mask {
			if math.Abs(float64(k[0])+0.5-cx) > 3 {
				delete(mask, k)
			}
		}
	}
	if covered {
		for k := range mask {
			if float64(k[1]) < cy+2 {
				delete(mask, k)
			}
		}
	}
	in := func(x, y int) bool { return mask[[2]int{x, y}] }
	for k := range mask {
		x, y := k[0], k[1]
		nx := (float64(x) + 0.5 - cx) / crx
		ny := (float64(y) + 0.5 - top) / 12
		lit := -nx*0.5 - ny*0.85
		c := hc
		switch {
		case !in(x, y+1):
			c = hd
		case !in(x+1, y) && nx > 0:
			c = hd
		case lit > 0.55 && (x+y)%2 == 0:
			c = hx
		case lit > 0.2:
			c = hl
		case lit < -0.6:
			c = hs
		}
		if y > int(top)+5 && (x-int(cx-rx))%lock == lock-1 && in(x, y+1) {
			c = hs // partings between locks
		}
		img.Set(x, y, c)
	}
}

// portraitHat: headwear, painted to fit the bigger head.
func portraitHat(img *Img, l *Look, cx, cy, rx, ry float64) {
	if l.Hat == HatNone {
		return
	}
	c := e.Hex(l.HatC)
	if l.HatC == 0 {
		c = e.Hex(0x6a4a2a)
	}
	cs := e.Shade(c, 0.78)
	cl := e.Lighten(c, 0.2)
	top := int(cy - ry)
	x0, x1 := int(cx-rx)-2, int(cx+rx)+2
	switch l.Hat {
	case HatHelm:
		st := e.Hex(0xa8b0bc)
		for y := top - 3; y <= int(cy)-1; y++ {
			for x := x0; x <= x1; x++ {
				dx := (float64(x) + 0.5 - cx) / (rx + 2)
				dy := (float64(y) + 0.5 - float64(top+5)) / 9
				if dx*dx+dy*dy <= 1 {
					v := st
					if x > int(cx)+3 {
						v = e.Shade(st, 0.8)
					} else if x < int(cx)-4 && y < top+2 {
						v = e.Lighten(st, 0.2)
					}
					img.Set(x, y, v)
				}
			}
		}
		img.FillRect(int(cx)-1, int(cy)-2, 3, 6, e.Shade(st, 0.85)) // nasal
		img.FillRect(x0, int(cy)-2, x1-x0+1, 1, e.Shade(st, 0.7))
	case HatHood:
		for y := top - 4; y <= img.H-8; y++ {
			for x := x0 - 2; x <= x1+2; x++ {
				dx := (float64(x) + 0.5 - cx) / (rx + 4)
				dy := (float64(y) + 0.5 - cy) / (ry + 5)
				if dx*dx+dy*dy <= 1 && !(dx*dx*1.6+math.Pow((float64(y)+0.5-cy-1)/(ry-1), 2) <= 1) {
					v := c
					if x > int(cx)+5 {
						v = cs
					}
					img.Set(x, y, v)
				}
			}
		}
	case HatCap, HatStraw, HatFeather:
		brim := 2
		if l.Hat == HatStraw {
			c, cs, cl = e.Hex(0xe0c070), e.Hex(0xb89a50), e.Hex(0xf4dc90)
			brim = 4
		}
		for y := top - 4; y <= top+3; y++ {
			for x := x0 + 2; x <= x1-2; x++ {
				dx := (float64(x) + 0.5 - cx) / (rx)
				dy := (float64(y) + 0.5 - float64(top+3)) / 7
				if dx*dx+dy*dy <= 1 {
					v := c
					if x > int(cx)+4 {
						v = cs
					} else if y < top {
						v = cl
					}
					img.Set(x, y, v)
				}
			}
		}
		img.FillRect(x0-brim+2, top+3, x1-x0+2*brim-3, 2, cs)
		if l.Hat == HatFeather {
			for i := 0; i < 8; i++ {
				img.Set(x1-2+i/3, top-2-i, e.Hex(0xf0f0e8))
			}
		}
	case HatChef:
		for y := top - 8; y <= top+3; y++ {
			for x := x0 + 2; x <= x1-2; x++ {
				img.Set(x, y, e.Hex(0xf8f8f4))
			}
		}
		img.FillRect(x0+2, top+2, x1-x0-3, 2, e.Hex(0xd8d8d4))
	case HatScarf, HatBandana:
		for y := top - 2; y <= top+4; y++ {
			for x := x0 + 1; x <= x1-1; x++ {
				dx := (float64(x) + 0.5 - cx) / (rx + 1)
				dy := (float64(y) + 0.5 - float64(top+4)) / 7
				if dx*dx+dy*dy <= 1 {
					v := c
					if (x+y)%4 == 0 {
						v = cl
					} else if x > int(cx)+4 {
						v = cs
					}
					img.Set(x, y, v)
				}
			}
		}
		if l.Hat == HatScarf {
			img.FillRect(x1-3, top+4, 3, 5, cs)
		}
	case HatCirclet:
		for x := x0 + 2; x <= x1-2; x++ {
			img.Set(x, top+5, e.Hex(0xe8c048))
		}
		img.FillRect(int(cx)-1, top+4, 3, 3, c)
	}
}
