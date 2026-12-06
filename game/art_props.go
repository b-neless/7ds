package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Art holds a prop's animation frames and the anchor offset (the pixel in
// the sprite that sits on the object's base point in the world).
type Art struct {
	Frames  []*Img
	OX, OY  int
	Native  bool // painted for the 16px grid
	half    *Art
	Plant   int // plant kind for seasonal recolouring (0 = not a plant)
	seasons [4]*Art
}

// nativeArt wraps art painted directly for the 16px grid.
func nativeArt(ox, oy int, frames ...*Img) *Art {
	return &Art{Frames: frames, OX: ox, OY: oy, Native: true}
}

func single(img *Img, ox, oy int) *Art { return &Art{Frames: []*Img{img}, OX: ox, OY: oy} }

// blobShade paints a lit sphere-like blob with a 4-colour ramp and dither.
func blobShade(m *Img, cx, cy, rx, ry float64, ramp [4]uint32, seed uint32) {
	for y := int(cy - ry - 1); y <= int(cy+ry+1); y++ {
		for x := int(cx - rx - 1); x <= int(cx+rx+1); x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			d := dx*dx + dy*dy
			if d > 1 {
				continue
			}
			l := -(dx*0.6 + dy*0.8) // light from top-left
			l += (e.Rnd01(x, y, seed) - 0.5) * 0.55
			l -= d * 0.35
			i := 1
			switch {
			case l > 0.45:
				i = 3
			case l > 0.05:
				i = 2
			case l < -0.55:
				i = 0
			}
			m.Set(x, y, ramp[i])
		}
	}
}

var oakRamp = [4]uint32{e.Hex(0x34502a), e.Hex(0x4e7034), e.Hex(0x66863e), e.Hex(0x8eb054)}

// tall grass is brighter and greener than tree leaves, as on the handheld routes
var tallGrassRamp = [4]uint32{e.Hex(0x1a6e18), e.Hex(0x249a1e), e.Hex(0x3ab426), e.Hex(0x68d850)}
var pineRamp = [4]uint32{e.Hex(0x1f4a3a), e.Hex(0x2a6248), e.Hex(0x3a805a), e.Hex(0x58a06a)}
var birchRamp = [4]uint32{e.Hex(0x4a7e3a), e.Hex(0x62a046), e.Hex(0x86c05a), e.Hex(0xa8d878)}
var autumnRamp = [4]uint32{e.Hex(0x8a3a22), e.Hex(0xb85a2a), e.Hex(0xd88a3a), e.Hex(0xf0b85a)}

func trunk(m *Img, cx, top, bottom, w int, seed uint32) {
	bc := e.Hex(0x6e4a30)
	for y := top; y <= bottom; y++ {
		ww := w
		if y > bottom-4 {
			ww = w + (y-(bottom-4))/1
		}
		x0 := cx - ww/2
		for x := x0; x < x0+ww; x++ {
			c := bc
			if x == x0 {
				c = e.Lighten(bc, 0.15)
			} else if x >= x0+ww-2 {
				c = e.Shade(bc, 0.7)
			}
			if e.Rnd01(x, y/3, seed) > 0.8 {
				c = e.Shade(c, 0.8)
			}
			m.Set(x, y, c)
		}
	}
}

// PaintTree paints a tree of the given kind. frame 1 is a wind-swayed variant.
func PaintTree(kind int, seed uint32, frame int) *Img {
	sw := 0
	if frame == 1 {
		sw = 1
	}
	switch kind {
	case 1: // pine
		m := e.NewImage(64, 112)
		trunk(m, 32, 80, 106, 6, seed)
		tiers := []struct{ y, w, h int }{{14, 22, 26}, {30, 34, 30}, {50, 46, 32}, {68, 56, 24}}
		for i, t := range tiers {
			off := 0
			if i < 2 {
				off = sw
			}
			for y := 0; y < t.h; y++ {
				half := int(float64(t.w) / 2 * float64(y+3) / float64(t.h+3))
				for x := -half; x <= half; x++ {
					l := -float64(x)/float64(half+1)*0.7 - float64(y)/float64(t.h)*0.4 + 0.25
					l += (e.Rnd01(x+32, y+t.y, seed) - 0.5) * 0.6
					ci := 1
					if l > 0.45 {
						ci = 3
					} else if l > 0.1 {
						ci = 2
					} else if l < -0.45 {
						ci = 0
					}
					m.Set(32+x+off, t.y+y, pineRamp[ci])
				}
			}
		}
		m.Outline(e.Hex(0x14302a))
		return m
	case 2, 4: // birch / autumn birch
		ramp := birchRamp
		if kind == 4 {
			ramp = autumnRamp
		}
		m := e.NewImage(72, 104)
		for y := 56; y <= 98; y++ {
			for x := 33; x < 39; x++ {
				c := e.Hex(0xe8e4dc)
				if x == 38 {
					c = e.Hex(0xb8b0a8)
				}
				if e.Rnd01(x/3, y, seed) > 0.82 {
					c = e.Hex(0x3a3434)
				}
				m.Set(x, y, c)
			}
		}
		blobs := [][4]float64{{36, 30, 22, 20}, {22, 42, 14, 13}, {50, 42, 14, 13}, {36, 52, 16, 10}, {28, 22, 12, 11}, {46, 22, 11, 11}}
		for i, b := range blobs {
			off := 0.0
			if b[1] < 40 {
				off = float64(sw)
			}
			blobShade(m, b[0]+off, b[1], b[2], b[3], ramp, seed+uint32(i))
		}
		m.Outline(e.Shade(ramp[0], 0.6))
		return m
	default: // oak (3 = fruit)
		m := e.NewImage(96, 112)
		trunk(m, 48, 60, 104, 10, seed)
		// roots
		m.FillRect(40, 101, 4, 3, e.Hex(0x5e3e28))
		m.FillRect(53, 101, 4, 3, e.Hex(0x5e3e28))
		r := e.NewRand(uint64(seed) + 11)
		blobs := [][4]float64{{48, 44, 34, 30}, {26, 54, 18, 16}, {70, 54, 18, 16}, {34, 26, 20, 17}, {62, 26, 20, 17}, {48, 18, 18, 14}, {48, 62, 22, 12}}
		for i, b := range blobs {
			off := 0.0
			if b[1] < 40 {
				off = float64(sw)
			}
			blobShade(m, b[0]+off+r.FRange(-2, 2), b[1]+r.FRange(-2, 2), b[2], b[3], oakRamp, seed+uint32(i))
		}
		// small dark gaps for depth
		for i := 0; i < 14; i++ {
			x, y := 20+r.Intn(56), 14+r.Intn(50)
			if m.At(x, y)>>24 != 0 {
				m.Set(x, y, oakRamp[0])
				m.Set(x+1, y, oakRamp[0])
			}
		}
		if kind == 3 {
			for i := 0; i < 12; i++ {
				x, y := 22+r.Intn(52), 18+r.Intn(46)
				if m.At(x, y)>>24 != 0 {
					m.FillRect(x, y, 2, 2, e.Hex(0xd8342a))
					m.Set(x, y, e.Hex(0xff8a7a))
				}
			}
		}
		m.Outline(e.Hex(0x183a24))
		return m
	}
}

func TreeArt(kind int, seed uint32) *Art {
	if a := authoredTree(kind, seed); a != nil {
		return a
	}
	a := &Art{Frames: []*Img{PaintTree(kind, seed, 0), PaintTree(kind, seed, 1)}, Plant: treePlant(kind)}
	switch kind {
	case 1:
		a.OX, a.OY = 32, 106
	case 2, 4:
		a.OX, a.OY = 36, 98
	default:
		a.OX, a.OY = 48, 104
	}
	return a
}

func PaintBush(seed uint32, berries bool) *Img {
	if img := pxl2x("bush_0", leafPal(oakRamp), seed%2 == 1); img != nil {
		if berries {
			for _, pt := range [][2]int{{5, 5}, {11, 4}, {8, 9}, {13, 8}, {4, 10}} {
				x, y := pt[0]*2, pt[1]*2
				if img.At(x, y)>>24 != 0 {
					img.FillRect(x, y, 2, 2, e.Hex(0x5a5ad8))
					img.FillRect(x, y, 1, 1, e.Hex(0xa0a0ff))
				}
			}
		}
		return img
	}
	m := e.NewImage(34, 26)
	blobShade(m, 11, 15, 9, 8, oakRamp, seed)
	blobShade(m, 23, 15, 9, 8, oakRamp, seed+1)
	blobShade(m, 17, 11, 10, 8, oakRamp, seed+2)
	if berries {
		r := e.NewRand(uint64(seed))
		for i := 0; i < 7; i++ {
			m.Set(6+r.Intn(22), 6+r.Intn(14), e.Hex(0x5a5ad8))
		}
	}
	m.Outline(e.Hex(0x183a24))
	return m
}

func PaintRock(seed uint32, ore uint32, cave bool) *Img {
	m := e.NewImage(32, 26)
	base := e.Hex(0x9a948c)
	if cave {
		base = e.Hex(0x6e645c)
	}
	ramp := [4]uint32{e.Shade(base, 0.6), e.Shade(base, 0.82), base, e.Lighten(base, 0.25)}
	blobShade(m, 16, 15, 13, 10, ramp, seed)
	blobShade(m, 12, 11, 8, 7, ramp, seed+3)
	// facets
	m.Line(9, 16, 16, 9, e.Shade(base, 0.7))
	m.Line(16, 9, 24, 15, e.Lighten(base, 0.3))
	if ore != 0 {
		r := e.NewRand(uint64(seed) + 5)
		oc := e.Hex(ore)
		for i := 0; i < 9; i++ {
			x, y := 6+r.Intn(20), 6+r.Intn(14)
			if m.At(x, y)>>24 != 0 {
				m.Set(x, y, oc)
				m.Set(x+1, y, e.Lighten(oc, 0.4))
				m.Set(x, y+1, e.Shade(oc, 0.7))
			}
		}
	} else if !cave {
		// moss
		for x := 6; x < 24; x++ {
			if e.Rnd01(x, 0, seed) > 0.4 {
				m.Set(x, 6+int(e.Rnd01(x, 1, seed)*3), e.Hex(0x5a9a46))
			}
		}
	}
	m.Outline(e.Hex(0x2a2428))
	return m
}

func PaintFlowers(col uint32, seed uint32, frame int) *Img {
	m := e.NewImage(24, 18)
	r := e.NewRand(uint64(seed))
	for i := 0; i < 7; i++ {
		x, y := 3+r.Intn(18), 6+r.Intn(10)
		sx := 0
		if frame == 1 && i%2 == 0 {
			sx = 1
		}
		m.VLine(x, y, y+4, e.Hex(0x3a8a3a))
		c := e.Hex(col)
		if i%3 == 2 {
			c = e.Hex(0xf4f0e0)
		}
		m.Set(x+sx, y-1, c)
		m.Set(x-1+sx, y, c)
		m.Set(x+1+sx, y, c)
		m.Set(x+sx, y+1, c)
		m.Set(x+sx, y, e.Hex(0xf0d040))
	}
	return m
}

// PaintTallGrass: a full clump of broad, pointed leaves that fills its tile,
// so a patch of them reads as one deep leafy mass. Two rows of blades, the
// back row taller and darker; the second frame sways the tips.
func PaintTallGrass(seed uint32, frame int) *Img {
	if img := pxl2x("tallgrass_"+itoa(frame%2), leafPal(tallGrassRamp), seed%2 == 1); img != nil {
		return img
	}
	// painted at double size like the other props: 36x32, halved on screen
	// to a clump that covers its whole tile
	m := e.NewImage(36, 32)
	r := e.NewRand(uint64(seed))
	leaf := func(bx, h, lean int, dark, mid, lite uint32) {
		for y := 0; y < h; y++ {
			t := float64(y) / float64(h)
			wd := 4
			if t > 0.75 {
				wd = 2
			}
			x := bx + int(float64(lean)*t*t*5)
			c := mid
			if t < 0.3 {
				c = dark
			} else if t > 0.66 {
				c = lite
			}
			for k := 0; k < wd; k++ {
				cc := c
				if k < 2 && wd > 2 {
					cc = e.Lighten(c, 0.14)
				} else if k >= wd-2 && wd > 2 {
					cc = e.Shade(c, 0.9)
				}
				m.Set(x+k-wd/2, 31-y, cc)
			}
		}
	}
	sway := 0
	if frame == 1 {
		sway = 1
	}
	// handheld tall grass: a dense carpet of short blades that hides the
	// feet and shins, not the whole body
	for i := 0; i < 7; i++ {
		bx := 4 + i*5 + r.Intn(2)
		leaf(bx, 15+r.Intn(5), sway+r.Intn(3)-1, oakRamp[0], oakRamp[1], oakRamp[2])
	}
	for i := 0; i < 6; i++ {
		bx := 6 + i*5 + r.Intn(2)
		leaf(bx, 9+r.Intn(4), sway+r.Intn(3)-1, oakRamp[1], oakRamp[2], oakRamp[3])
	}
	m.Outline(e.Shade(oakRamp[0], 0.7))
	return m
}

func PaintFenceH() *Img {
	m := e.NewImage(32, 26)
	wc := e.Hex(0x9a6a3a)
	shadedRect(m, 1, 4, 5, 20, wc)
	m.FillRect(1, 4, 5, 2, e.Lighten(wc, 0.25))
	shadedRect(m, 0, 9, 32, 4, wc)
	shadedRect(m, 0, 16, 32, 4, wc)
	m.Outline(cOutline)
	return m
}

func PaintFenceV() *Img {
	m := e.NewImage(12, 40)
	wc := e.Hex(0x9a6a3a)
	shadedRect(m, 3, 0, 5, 38, wc)
	m.Outline(cOutline)
	return m
}

func PaintLampPost(lit bool) *Img {
	m := e.NewImage(16, 56)
	ic := e.Hex(0x3a3a44)
	m.FillRect(7, 14, 3, 40, ic)
	m.FillRect(5, 51, 7, 3, ic)
	m.FillRect(4, 3, 9, 11, ic)
	g := e.Hex(0x7a8a9a)
	if lit {
		g = e.Hex(0xffe08a)
	}
	m.FillRect(5, 5, 7, 7, g)
	m.FillRect(8, 5, 1, 7, ic)
	m.FillRect(3, 2, 11, 2, ic)
	m.Set(8, 0, ic)
	m.Set(8, 1, ic)
	m.Outline(cOutline)
	return m
}

func PaintWell() *Img {
	m := e.NewImage(52, 62)
	sc := e.Hex(0xa49c90)
	// stone ring
	m.FillEllipse(4, 34, 44, 24, e.Shade(sc, 0.8))
	for y := 40; y < 58; y++ {
		for x := 4; x < 48; x++ {
			if m.At(x, y)>>24 != 0 {
				c := sc
				if (y/4+(x/7)%2*2)%4 == 0 || (x+(y/4)*3)%7 == 0 {
					c = e.Shade(sc, 0.72)
				}
				m.Set(x, y, c)
			}
		}
	}
	m.FillEllipse(9, 36, 34, 13, e.Hex(0x1e2a3a))
	m.FillEllipse(12, 39, 28, 8, e.Hex(0x2e4a6a))
	// posts and roof
	wc := e.Hex(0x7a5232)
	shadedRect(m, 6, 12, 4, 34, wc)
	shadedRect(m, 42, 12, 4, 34, wc)
	m.FillRect(8, 22, 36, 2, wc)
	rc := e.Hex(0xa8483a)
	for y := 2; y < 16; y++ {
		w := 20 + (y-2)*2
		m.FillRect(26-w/2, y, w, 1, rc)
		if y%3 == 0 {
			m.FillRect(26-w/2, y, w, 1, e.Shade(rc, 0.8))
		}
	}
	m.FillRect(20, 24, 8, 2, e.Hex(0xc8c0b0))
	m.FillRect(23, 26, 6, 5, e.Hex(0x8a6a4a))
	m.Outline(cOutline)
	return m
}

func PaintStall(awn uint32, goods int, frame int) *Img {
	m := e.NewImage(76, 66)
	wc := e.Hex(0x8a5a32)
	shadedRect(m, 6, 20, 4, 44, wc)
	shadedRect(m, 66, 20, 4, 44, wc)
	// counter
	shadedRect(m, 4, 42, 68, 20, e.Hex(0xa87444))
	m.FillRect(4, 42, 68, 3, e.Hex(0xc89464))
	for x := 10; x < 70; x += 12 {
		m.VLine(x, 46, 60, e.Hex(0x8a5a32))
	}
	// goods
	r := e.NewRand(uint64(goods) + 3)
	for i := 0; i < 9 && goods >= 0; i++ {
		x := 9 + i*7
		var c uint32
		switch goods {
		case 0:
			c = []uint32{0xd8342a, 0xe8a030, 0x7ac040}[i%3]
		case 1:
			c = []uint32{0x6aa84a, 0x8ad06a, 0xc06ad0}[i%3]
		case 2:
			c = []uint32{0x9aa8b8, 0xc8d0dc, 0x8a6a4a}[i%3]
		case 4: // fish laid on ice
			c = []uint32{0x8ab4d0, 0xb8d4e8, 0x6a94b8}[i%3]
		default:
			c = []uint32{0xc8883a, 0xe0b060, 0xf0dcb0}[i%3]
		}
		m.FillEllipse(x, 36+r.Intn(3), 6, 6, e.Hex(c))
		m.Set(x+1, 37, e.Lighten(e.Hex(c), 0.4))
	}
	// striped awning with scalloped edge
	ac := e.Hex(awn)
	for y := 0; y < 22; y++ {
		inset := (22 - y) / 4
		for x := inset; x < 76-inset; x++ {
			c := ac
			if ((x+frame)/8)%2 == 1 {
				c = e.Hex(0xf4ecd8)
			}
			if y < 3 {
				c = e.Lighten(c, 0.12)
			}
			m.Set(x, y, c)
		}
	}
	for x := 0; x < 76; x += 8 {
		c := ac
		if (x/8)%2 == 1 {
			c = e.Hex(0xf4ecd8)
		}
		m.FillEllipse(x, 19+frame%2, 8, 6, c)
	}
	m.Outline(cOutline)
	return m
}

func PaintCrate() *Img {
	m := e.NewImage(26, 26)
	wc := e.Hex(0xb07a44)
	// the lid: three boards seen from above, lit
	top := e.Lighten(wc, 0.2)
	m.FillRect(1, 1, 24, 6, top)
	m.HLine(2, 23, 3, e.Shade(top, 0.86))
	m.HLine(2, 23, 5, e.Shade(top, 0.86))
	// the side: boards, corner posts, a brace, the nails
	shadedRect(m, 1, 7, 24, 18, wc)
	for _, y := range []int{12, 18} {
		m.HLine(3, 22, y, e.Shade(wc, 0.8))
	}
	m.FillRect(1, 7, 3, 18, e.Shade(wc, 0.72))
	m.FillRect(22, 7, 3, 18, e.Shade(wc, 0.66))
	m.Line(4, 23, 21, 8, e.Shade(wc, 0.78))
	m.Line(4, 22, 21, 7, e.Lighten(wc, 0.08))
	for _, p := range [][2]int{{2, 9}, {23, 9}, {2, 22}, {23, 22}} {
		m.Set(p[0], p[1], e.Hex(0x3a3a40))
	}
	m.HLine(1, 24, 7, e.Shade(wc, 0.6)) // the lid's edge
	m.Outline(cOutline)
	return m
}

// PaintCharcoalHeap: a smith's heap of charcoal under its ash, with a
// lump or two still glowing at the edge.
func PaintCharcoalHeap() *Img {
	m := e.NewImage(32, 24)
	r := e.NewRand(77)
	m.FillEllipse(1, 15, 30, 8, e.Hex(0x8a8680)) // the ash round its foot
	m.FillEllipse(3, 5, 26, 17, e.Hex(0x2a2628))
	for i := 0; i < 40; i++ {
		x, y := 5+r.Intn(22), 7+r.Intn(13)
		if m.At(x, y)>>24 == 0 {
			continue
		}
		c := []uint32{0x3e3a3e, 0x4a464a, 0x5a5658, 0x1e1a1e}[r.Intn(4)]
		m.FillRect(x, y, 2, 1+r.Intn(2), e.Hex(c))
	}
	for x := 8; x < 24; x += 3 {
		m.Set(x, 7+r.Intn(2), e.Hex(0x6a6668)) // light on the crown
	}
	for _, p := range [][2]int{{7, 18}, {23, 17}, {10, 19}} {
		m.Set(p[0], p[1], e.Hex(0xd0602a))
		m.Set(p[0]+1, p[1], e.Hex(0x9a3a1a))
	}
	m.Outline(cOutline)
	return m
}

func PaintBarrel(water bool) *Img {
	m := e.NewImage(22, 28)
	wc := e.Hex(0x9a6a3a)
	m.FillEllipse(1, 4, 20, 23, wc)
	for x := 1; x < 21; x++ {
		for y := 4; y < 27; y++ {
			if m.At(x, y)>>24 != 0 && x > 14 {
				m.Set(x, y, e.Shade(wc, 0.78))
			}
		}
	}
	m.HLine(2, 19, 9, e.Hex(0x4a4a52))
	m.HLine(2, 19, 21, e.Hex(0x4a4a52))
	top := e.Hex(0xb88a5a)
	if water {
		top = e.Hex(0x3a6aa0)
	}
	m.FillEllipse(2, 2, 18, 7, top)
	if water {
		m.Set(7, 4, e.Hex(0xa8d0f0))
	}
	m.Outline(cOutline)
	return m
}

func PaintSack() *Img {
	m := e.NewImage(18, 18)
	c := e.Hex(0xd8c08a)
	m.FillEllipse(1, 4, 16, 14, c)
	m.FillRect(6, 1, 6, 5, c)
	m.HLine(6, 11, 4, e.Shade(c, 0.6))
	m.Outline(cOutline)
	return m
}

func PaintHay() *Img {
	m := e.NewImage(32, 24)
	c := e.Hex(0xe0bc5a)
	r := e.NewRand(31)
	// a bale with its corners worn round: the top lit, the face in shade
	shadedRect(m, 1, 5, 30, 18, c)
	m.FillRect(2, 1, 28, 5, e.Lighten(c, 0.2))
	m.FillRect(1, 2, 30, 3, e.Lighten(c, 0.2))
	for i := 0; i < 70; i++ {
		x, y := 2+r.Intn(28), 6+r.Intn(16)
		// straw lies along the bale
		m.HLine(x, min(30, x+1+r.Intn(3)), y, e.Shade(c, 0.72+r.Float()*0.2))
	}
	for i := 0; i < 24; i++ {
		x, y := 2+r.Intn(28), 1+r.Intn(4)
		m.Set(x, y, e.Lighten(c, 0.35))
	}
	// twine round it, and stray straws sticking out
	for _, x := range []int{9, 22} {
		m.VLine(x, 1, 22, e.Hex(0x8a6a3a))
		m.Set(x, 5, e.Hex(0x6a4a2a))
	}
	for _, p := range [][2]int{{0, 9}, {31, 13}, {4, 23}, {27, 23}} {
		m.Set(p[0], p[1], e.Shade(c, 0.85))
	}
	m.FillRect(1, 21, 30, 2, e.Shade(c, 0.62))
	m.Outline(cOutline)
	return m
}

func PaintBench(back bool) *Img {
	m := e.NewImage(50, 28)
	wc := e.Hex(0xa0703e)
	if back {
		shadedRect(m, 2, 0, 46, 5, wc)
		m.FillRect(4, 5, 3, 6, e.Shade(wc, 0.7))
		m.FillRect(43, 5, 3, 6, e.Shade(wc, 0.7))
	}
	shadedRect(m, 1, 10, 48, 7, e.Lighten(wc, 0.1))
	m.FillRect(4, 17, 3, 9, e.Shade(wc, 0.7))
	m.FillRect(43, 17, 3, 9, e.Shade(wc, 0.7))
	m.Outline(cOutline)
	return m
}

func PaintSign() *Img {
	m := e.NewImage(28, 42)
	wc := e.Hex(0x8a5a32)
	shadedRect(m, 12, 10, 4, 31, wc)
	shadedRect(m, 1, 4, 26, 12, e.Hex(0xb88a52))
	m.HLine(5, 22, 8, e.Hex(0x5a3a22))
	m.HLine(5, 18, 11, e.Hex(0x5a3a22))
	m.Outline(cOutline)
	return m
}

func PaintNoticeBoard() *Img {
	m := e.NewImage(46, 50)
	wc := e.Hex(0x7a5232)
	shadedRect(m, 4, 16, 4, 33, wc)
	shadedRect(m, 38, 16, 4, 33, wc)
	shadedRect(m, 1, 4, 44, 28, e.Hex(0xa87a48))
	m.FillRect(0, 1, 46, 4, e.Hex(0x9a3a2a))
	for i, p := range [][4]int{{5, 8, 10, 12}, {17, 9, 11, 9}, {30, 7, 10, 13}, {8, 21, 12, 8}, {23, 20, 9, 9}} {
		c := e.Hex(0xf4f0e0)
		if i == 2 {
			c = e.Hex(0xf0e0a0)
		}
		m.FillRect(p[0], p[1], p[2], p[3], c)
		m.HLine(p[0]+2, p[0]+p[2]-3, p[1]+3, e.Hex(0x8a8070))
		m.HLine(p[0]+2, p[0]+p[2]-4, p[1]+5, e.Hex(0x8a8070))
		m.Set(p[0]+p[2]/2, p[1], e.Hex(0xc03a3a))
	}
	m.Outline(cOutline)
	return m
}

func PaintDummy(hit bool) *Img {
	m := e.NewImage(28, 48)
	wc := e.Hex(0x7a5232)
	shadedRect(m, 12, 12, 4, 35, wc)
	m.FillRect(3, 17, 22, 4, wc)
	hc := e.Hex(0xd8b860)
	m.FillEllipse(6, 14, 16, 20, hc)
	m.FillEllipse(8, 2, 12, 12, hc)
	m.HLine(7, 20, 24, e.Hex(0x9a7a3a))
	m.Set(11, 7, cOutline)
	m.Set(16, 7, cOutline)
	m.FillRect(10, 19, 8, 8, e.Hex(0xc03a3a))
	m.FillRect(12, 21, 4, 4, cWhite)
	if hit {
		for i, c := range m.Pix {
			if c>>24 != 0 {
				m.Pix[i] = e.Mix(c, cWhite, 0.4)
			}
		}
	}
	m.Outline(cOutline)
	return m
}

func PaintCart() *Img {
	m := e.NewImage(68, 46)
	wc := e.Hex(0xa0703e)
	shadedRect(m, 4, 8, 52, 22, wc)
	m.FillRect(4, 8, 52, 3, e.Lighten(wc, 0.2))
	for x := 8; x < 56; x += 10 {
		m.VLine(x, 11, 29, e.Shade(wc, 0.75))
	}
	m.ThickLine(56, 24, 67, 30, 2, e.Shade(wc, 0.8))
	for _, cx := range []int{14, 44} {
		m.FillCircle(cx, 34, 9, e.Hex(0x5a3a22))
		m.FillCircle(cx, 34, 6, e.Hex(0x8a5a32))
		m.FillCircle(cx, 34, 2, e.Hex(0x3a3a44))
	}
	// cargo
	m.FillRect(8, 2, 14, 8, e.Hex(0xd8c08a))
	m.FillRect(24, 0, 12, 10, e.Hex(0xb07a44))
	m.FillEllipse(38, 1, 14, 9, e.Hex(0xe0bc5a))
	m.Outline(cOutline)
	return m
}

func PaintBanner(col uint32, frame int) *Img {
	m := e.NewImage(28, 68)
	m.FillRect(3, 2, 3, 64, e.Hex(0x6a4a2a))
	m.FillCircle(4, 2, 2, e.Hex(0xe0c040))
	c := e.Hex(col)
	for y := 0; y < 26; y++ {
		for x := 0; x < 18; x++ {
			wave := int(math.Round(math.Sin(float64(x)*0.5+float64(frame)*1.6) * 1.5))
			yy := 6 + y + wave*x/16
			cc := c
			if x > 13 || y > 22 {
				cc = e.Shade(c, 0.8)
			}
			if (x-9)*(x-9)+(y-11)*(y-11) < 18 {
				cc = e.Hex(0xe8c848)
			}
			m.Set(6+x, yy, cc)
		}
	}
	m.Outline(cOutline)
	return m
}

func PaintCrop(kind, stage int) *Img {
	m := e.NewImage(32, 34)
	if paintNewCrop(m, kind, stage) {
		if kind == 2 || kind == 3 {
			m.Outline(e.Hex(0x1a3a1a)) // (wheat, cabbages and beans draw their own edges)
		}
		return m
	}
	switch kind {
	case 0: // wheat
		c := []uint32{0x6ab04a, 0x8ac050, 0xc8b048, 0xe8c858}[stage]
		h := []int{6, 12, 18, 22}[stage]
		for i := 0; i < 7; i++ {
			x := 4 + i*4
			for y := 0; y < h; y++ {
				m.Set(x+(y/8)%2, 31-y, e.Hex(c))
			}
			if stage >= 2 {
				m.FillRect(x, 31-h, 2, 4, e.Lighten(e.Hex(c), 0.2))
			}
		}
	default: // cabbage / turnip
		r := 3 + stage*3
		if stage == 0 {
			m.FillRect(14, 26, 4, 4, e.Hex(0x6ab04a))
		} else {
			blobShade(m, 16, 30-float64(r)/2, float64(r), float64(r)*0.8, [4]uint32{e.Hex(0x3a7a3a), e.Hex(0x5aa04a), e.Hex(0x8ac86a), e.Hex(0xb0e090)}, uint32(stage))
		}
	}
	m.Outline(e.Hex(0x1a3a1a))
	return m
}

func PaintCampfire(frame int) *Img {
	m := e.NewImage(30, 30)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * math.Pi * 2
		m.FillCircle(15+int(math.Cos(a)*10), 22+int(math.Sin(a)*5), 3, e.Hex(0x8a847a))
	}
	m.ThickLine(8, 23, 22, 20, 3, e.Hex(0x6a4428))
	m.ThickLine(8, 20, 22, 24, 3, e.Hex(0x7a5232))
	if frame >= 0 {
		for i := 0; i < 3; i++ {
			h := 10 + (frame*3+i*5)%6
			x := 11 + i*4
			for y := 0; y < h; y++ {
				w := (h - y) / 3
				c := e.Hex(0xff8a20)
				if y > h/2 {
					c = e.Hex(0xffd040)
				}
				m.FillRect(x-w/2, 21-y, w+1, 1, c)
			}
		}
	}
	m.Outline(cOutline)
	return m
}

func PaintGrave(seed uint32) *Img {
	m := e.NewImage(18, 22)
	c := e.Hex(0xa0a0a8)
	shadedRect(m, 2, 4, 14, 17, c)
	m.FillEllipse(2, 1, 14, 8, c)
	m.HLine(6, 11, 9, e.Shade(c, 0.7))
	m.VLine(8, 7, 14, e.Shade(c, 0.7))
	m.Outline(cOutline)
	return m
}

func PaintCaveEntrance() *Img {
	m := e.NewImage(64, 60)
	rc := e.Hex(0x7a6e62)
	m.FillEllipse(2, 4, 60, 70, rc)
	for y := 0; y < 60; y++ {
		for x := 0; x < 64; x++ {
			if m.At(x, y)>>24 != 0 && e.Rnd01(x/3, y/2, 9) > 0.7 {
				m.Set(x, y, e.Shade(rc, 0.8))
			}
		}
	}
	m.FillEllipse(14, 16, 36, 56, e.Hex(0x0e0a10))
	m.FillEllipse(18, 22, 28, 50, e.Hex(0x050408))
	// timber frame
	m.FillRect(14, 22, 4, 38, e.Hex(0x6a4428))
	m.FillRect(46, 22, 4, 38, e.Hex(0x6a4428))
	m.FillRect(12, 20, 40, 4, e.Hex(0x7a5232))
	m.Outline(cOutline)
	return m
}

func PaintBridgeRail() *Img {
	m := e.NewImage(32, 14)
	wc := e.Hex(0x8a5a32)
	shadedRect(m, 0, 3, 32, 3, wc)
	shadedRect(m, 2, 0, 4, 13, e.Shade(wc, 0.9))
	shadedRect(m, 18, 0, 4, 13, e.Shade(wc, 0.9))
	m.Outline(cOutline)
	return m
}

// ---------------------------------------------------------------------------
// Furniture.

func PaintBed(blanket uint32, double bool) (*Img, *Img) {
	w := 32
	if double {
		w = 56
	}
	base := e.NewImage(w, 58)
	wc := e.Hex(0x8a5a32)
	shadedRect(base, 0, 0, w, 10, wc)
	base.FillRect(0, 0, w, 2, e.Lighten(wc, 0.25))
	shadedRect(base, 1, 8, w-2, 46, e.Hex(0xf0ece0))
	shadedRect(base, 0, 50, w, 7, wc)
	pw := w - 8
	if double {
		pw = w/2 - 5
		base.FillRect(4, 11, pw, 8, e.Hex(0xfffcf4))
		base.FillRect(w/2+1, 11, pw, 8, e.Hex(0xfffcf4))
	} else {
		base.FillRect(4, 11, pw, 8, e.Hex(0xfffcf4))
	}
	base.Outline(cOutline)
	bl := e.NewImage(w, 58)
	bc := e.Hex(blanket)
	shadedRect(bl, 1, 23, w-2, 30, bc)
	bl.FillRect(1, 23, w-2, 4, e.Lighten(bc, 0.35))
	for y := 30; y < 52; y += 6 {
		for x := 3; x < w-3; x += 6 {
			bl.Set(x+(y/6)%2*3, y, e.Shade(bc, 0.8))
		}
	}
	// combine for the "unoccupied" look
	full := base.Clone()
	full.Draw(bl, 0, 0)
	return full, bl
}

func PaintTable(w int, round bool) *Img {
	m := e.NewImage(w, 40)
	wc := e.Hex(0xa87444)
	if round {
		// a round board on a turned pedestal with a cross-foot
		m.FillEllipse(w/2-10, 33, 20, 6, e.Shade(wc, 0.55))
		m.FillRect(w/2-3, 18, 6, 18, e.Shade(wc, 0.62))
		m.FillRect(w/2-3, 18, 2, 18, e.Shade(wc, 0.72))
		m.FillRect(w/2-4, 26, 8, 2, e.Shade(wc, 0.7))   // the turned collar
		m.FillEllipse(1, 3, w-2, 22, e.Shade(wc, 0.68)) // the rim, in shade
		m.FillEllipse(1, 0, w-2, 21, wc)
		for k, f := range []float64{0.75, 0.5, 0.25} {
			rw, rh := int(float64(w-2)*f), int(21*f)
			ringEllipse(m, float64(w)/2, 10, float64(rw)/2, float64(rh)/2, e.Shade(wc, 0.9-float64(k)*0.02)) // the grain's rings
		}
		m.FillEllipse(5, 2, w/2-2, 7, e.Lighten(wc, 0.14)) // light on the near side
	} else {
		m.FillRect(1, 2, w-2, 22, wc)
		for y := 4; y < 22; y += 6 {
			m.HLine(2, w-3, y, e.Shade(wc, 0.88))
		}
		m.FillRect(1, 2, w-2, 2, e.Lighten(wc, 0.2))
		m.FillRect(1, 24, w-2, 5, e.Shade(wc, 0.72))
		m.FillRect(3, 29, 4, 10, e.Shade(wc, 0.6))
		m.FillRect(w-7, 29, 4, 10, e.Shade(wc, 0.6))
	}
	m.Outline(cOutline)
	return m
}

func PaintChair(dir int) *Img {
	m := e.NewImage(22, 32)
	wc := e.Hex(0x9a6438)
	switch dir {
	case DirDown: // chair faces down: back at top
		shadedRect(m, 3, 0, 16, 16, wc)
		m.FillRect(5, 3, 12, 2, e.Shade(wc, 0.8))
		m.FillRect(5, 8, 12, 2, e.Shade(wc, 0.8))
		shadedRect(m, 2, 15, 18, 6, e.Lighten(wc, 0.12))
		m.FillRect(3, 21, 3, 9, e.Shade(wc, 0.7))
		m.FillRect(16, 21, 3, 9, e.Shade(wc, 0.7))
	case DirUp: // faces up: back at bottom, drawn in front of sitter
		shadedRect(m, 2, 12, 18, 6, e.Lighten(wc, 0.12))
		m.FillRect(3, 18, 3, 12, e.Shade(wc, 0.7))
		m.FillRect(16, 18, 3, 12, e.Shade(wc, 0.7))
		shadedRect(m, 3, 6, 16, 13, wc)
	default: // side
		shadedRect(m, 3, 15, 16, 6, e.Lighten(wc, 0.12))
		m.FillRect(4, 21, 3, 9, e.Shade(wc, 0.7))
		m.FillRect(15, 21, 3, 9, e.Shade(wc, 0.7))
		shadedRect(m, 15, 0, 4, 21, wc)
		if dir == DirLeft {
			m = m.FlippedX()
		}
	}
	m.Outline(cOutline)
	return m
}

func PaintStool() *Img {
	m := e.NewImage(18, 20)
	wc := e.Hex(0x9a6438)
	m.FillEllipse(1, 2, 16, 8, e.Lighten(wc, 0.1))
	m.FillRect(3, 8, 3, 11, e.Shade(wc, 0.7))
	m.FillRect(12, 8, 3, 11, e.Shade(wc, 0.7))
	m.Outline(cOutline)
	return m
}

func PaintCounter(w int, top uint32) *Img {
	m := e.NewImage(w, 40)
	wc := e.Hex(0x8a5a32)
	shadedRect(m, 0, 10, w, 28, wc)
	for x := 6; x < w-2; x += 10 {
		m.VLine(x, 14, 36, e.Shade(wc, 0.8))
	}
	tc := e.Hex(top)
	shadedRect(m, 0, 2, w, 10, tc)
	m.FillRect(0, 2, w, 2, e.Lighten(tc, 0.25))
	m.Outline(cOutline)
	return m
}

func PaintKeg() *Img {
	m := e.NewImage(28, 30)
	wc := e.Hex(0x9a6a3a)
	m.FillRect(0, 22, 28, 6, e.Hex(0x6a4428))
	m.FillEllipse(2, 2, 24, 22, wc)
	m.VLine(8, 4, 21, e.Hex(0x4a4a52))
	m.VLine(19, 4, 21, e.Hex(0x4a4a52))
	m.FillEllipse(9, 8, 10, 10, e.Lighten(wc, 0.15))
	m.FillRect(13, 16, 2, 5, e.Hex(0xc0a040))
	m.Outline(cOutline)
	return m
}

func PaintHearth(frame int, lit bool) *Img {
	m := e.NewImage(68, 76)
	sc := e.Hex(0x9a8a7a)
	for y := 0; y < 74; y++ {
		for x := 2; x < 66; x++ {
			c := sc
			if (y/6+((x/10)%2)*3)%6 == 0 || (x+((y/6)%2)*5)%10 == 0 {
				c = e.Shade(sc, 0.75)
			}
			m.Set(x, y, c)
		}
	}
	m.FillRect(0, 40, 68, 6, e.Hex(0x7a5232))
	m.FillRect(14, 46, 40, 28, e.Hex(0x1a1214))
	m.FillEllipse(14, 40, 40, 14, e.Hex(0x1a1214))
	m.ThickLine(20, 70, 46, 66, 4, e.Hex(0x5a3a22))
	if lit {
		for i := 0; i < 4; i++ {
			h := 12 + (frame*5+i*7)%10
			x := 22 + i*7
			for y := 0; y < h; y++ {
				w := (h - y) / 2
				c := e.Hex(0xff7a20)
				if y > h/3 {
					c = e.Hex(0xffb030)
				}
				if y > h*2/3 {
					c = e.Hex(0xffe060)
				}
				m.FillRect(x-w/2, 68-y, w+1, 1, c)
			}
		}
	}
	m.Outline(cOutline)
	return m
}

func PaintStove(steam int) *Img {
	m := e.NewImage(36, 48)
	ic := e.Hex(0x3a3a44)
	shadedRect(m, 2, 14, 32, 32, ic)
	m.FillRect(2, 14, 32, 3, e.Hex(0x5a5a66))
	m.FillRect(8, 28, 20, 10, e.Hex(0x1a1214))
	m.FillRect(10, 32, 16, 4, e.Hex(0xff8a30))
	m.FillEllipse(8, 4, 20, 14, e.Hex(0x5a5050))
	m.FillEllipse(10, 4, 16, 6, e.Hex(0xc0703a))
	m.Outline(cOutline)
	return m
}

func PaintOven(lit bool) *Img {
	m := e.NewImage(60, 60)
	bc := e.Hex(0xb8664a)
	m.FillEllipse(2, 2, 56, 64, bc)
	for y := 0; y < 60; y++ {
		for x := 0; x < 60; x++ {
			if m.At(x, y)>>24 != 0 && ((y/5)%2 == 0 && x%9 == 0 || (y/5)%2 == 1 && (x+4)%9 == 0 || y%5 == 0) {
				m.Set(x, y, e.Shade(bc, 0.72))
			}
		}
	}
	m.FillEllipse(16, 28, 28, 26, e.Hex(0x1a1214))
	if lit {
		m.FillEllipse(20, 38, 20, 14, e.Hex(0xff8a30))
		m.FillEllipse(24, 42, 12, 8, e.Hex(0xffd060))
	}
	m.FillRect(10, 50, 40, 8, e.Hex(0x8a7a6a))
	m.Outline(cOutline)
	return m
}

func PaintFurnace(lit bool, frame int) *Img {
	m := e.NewImage(52, 68)
	sc := e.Hex(0x6e6660)
	for y := 6; y < 66; y++ {
		for x := 2; x < 50; x++ {
			c := sc
			if (y/7+((x/9)%2)*3)%7 == 0 || (x+((y/7)%2)*4)%9 == 0 {
				c = e.Shade(sc, 0.72)
			}
			m.Set(x, y, c)
		}
	}
	m.FillRect(6, 0, 14, 10, e.Shade(sc, 0.8))
	m.FillRect(12, 36, 28, 20, e.Hex(0x120c0c))
	if lit {
		for x := 13; x < 39; x++ {
			h := 6 + int(e.Rnd01(x, frame, 3)*8)
			for y := 0; y < h; y++ {
				c := e.Hex(0xff6a1a)
				if y < h/2 {
					c = e.Hex(0xffb030)
				}
				m.Set(x, 55-y, c)
			}
		}
	}
	m.FillRect(10, 56, 32, 4, e.Hex(0x4a4442))
	// bellows
	m.FillRect(42, 44, 10, 10, e.Hex(0x7a5232))
	m.Outline(cOutline)
	return m
}

func PaintAnvil() *Img {
	m := e.NewImage(34, 26)
	ic := e.Hex(0x4a4a56)
	shadedRect(m, 10, 16, 14, 9, e.Hex(0x7a5232))
	m.FillRect(4, 4, 26, 6, ic)
	m.FillRect(0, 5, 6, 3, ic)
	m.FillRect(12, 10, 10, 6, e.Shade(ic, 0.85))
	m.FillRect(4, 4, 26, 1, e.Lighten(ic, 0.5))
	m.Outline(cOutline)
	return m
}

func PaintBookshelf(seed uint32) *Img {
	m := e.NewImage(34, 62)
	wc := e.Hex(0x6e4428)
	shadedRect(m, 0, 0, 34, 61, wc)
	r := e.NewRand(uint64(seed) + 1)
	for s := 0; s < 4; s++ {
		y := 4 + s*14
		m.FillRect(3, y, 28, 11, e.Hex(0x2a1a14))
		x := 3
		for x < 30 {
			w := 2 + r.Intn(3)
			h := 7 + r.Intn(4)
			c := e.Hex([]uint32{0x9a2a2a, 0x2a4a8a, 0x3a7a3a, 0xc89a3a, 0x6a3a7a, 0x8a5a32}[r.Intn(6)])
			if x+w > 31 {
				break
			}
			m.FillRect(x, y+11-h, w, h, c)
			m.Set(x, y+11-h+1, e.Lighten(c, 0.4))
			x += w
			if r.Chance(0.15) {
				x += 2
			}
		}
		m.FillRect(1, y+11, 32, 3, e.Lighten(wc, 0.1))
	}
	m.Outline(cOutline)
	return m
}

func PaintDesk() *Img {
	m := e.NewImage(52, 40)
	m.Draw(PaintTable(52, false), 0, 0)
	m.FillRect(8, 6, 12, 9, e.Hex(0xf4f0e4))
	m.HLine(10, 17, 9, e.Hex(0x8a8070))
	m.HLine(10, 16, 11, e.Hex(0x8a8070))
	m.FillRect(26, 5, 10, 8, e.Hex(0x7a2a2a))
	m.FillRect(42, 4, 4, 8, e.Hex(0xf4f0e0))
	m.Set(43, 2, e.Hex(0xffd040))
	m.Set(43, 3, e.Hex(0xff8a20))
	return m
}

func PaintAltar() *Img {
	m := e.NewImage(60, 46)
	sc := e.Hex(0xd8d0c4)
	shadedRect(m, 2, 14, 56, 30, sc)
	m.FillRect(2, 12, 56, 4, e.Lighten(sc, 0.2))
	cc := e.Hex(0x7a2a6a)
	m.FillRect(20, 14, 20, 24, cc)
	m.FillRect(28, 18, 4, 14, e.Hex(0xe8c848))
	m.FillRect(24, 22, 12, 4, e.Hex(0xe8c848))
	for _, x := range []int{6, 12, 46, 52} {
		m.FillRect(x, 2, 3, 10, e.Hex(0xf4f0e0))
		m.Set(x+1, 0, e.Hex(0xffd040))
		m.Set(x+1, 1, e.Hex(0xff8a20))
	}
	m.Outline(cOutline)
	return m
}

func PaintShelf(goods int, seed uint32) *Img {
	m := e.NewImage(34, 58)
	wc := e.Hex(0x8a5a32)
	shadedRect(m, 0, 0, 34, 57, wc)
	r := e.NewRand(uint64(seed))
	for s := 0; s < 3; s++ {
		y := 4 + s*17
		m.FillRect(3, y, 28, 14, e.Hex(0x3a2418))
		for i := 0; i < 4; i++ {
			x := 4 + i*7
			var c uint32
			switch goods {
			case 1: // bread
				c = []uint32{0xc8883a, 0xe0a858, 0xb87830}[r.Intn(3)]
				m.FillEllipse(x, y+8, 7, 5, e.Hex(c))
			case 2: // tools
				c = 0x9aa8b8
				m.FillRect(x+2, y+2, 2, 11, e.Hex(0x8a5a32))
				m.FillRect(x, y+2, 6, 3, e.Hex(c))
			default: // jars and sacks
				c = []uint32{0x6a9ac0, 0xc0603a, 0xd8c08a, 0x7ac06a}[r.Intn(4)]
				m.FillRect(x, y+5, 6, 9, e.Hex(c))
				m.FillRect(x+1, y+4, 4, 1, e.Hex(0x8a6a4a))
			}
		}
		m.FillRect(1, y+14, 32, 3, e.Lighten(wc, 0.15))
	}
	m.Outline(cOutline)
	return m
}

func PaintWardrobe() *Img {
	m := e.NewImage(34, 60)
	wc := e.Hex(0x7a4a2a)
	shadedRect(m, 0, 2, 34, 57, wc)
	m.FillRect(0, 0, 34, 4, e.Lighten(wc, 0.2))
	m.VLine(16, 6, 56, e.Shade(wc, 0.7))
	m.FillRect(13, 28, 2, 4, e.Hex(0xe0c060))
	m.FillRect(18, 28, 2, 4, e.Hex(0xe0c060))
	m.Outline(cOutline)
	return m
}

func PaintChest() *Img {
	m := e.NewImage(30, 24)
	wc := e.Hex(0x9a6a3a)
	shadedRect(m, 1, 8, 28, 15, wc)
	m.FillEllipse(1, 1, 28, 12, e.Lighten(wc, 0.15))
	m.FillRect(1, 7, 28, 2, e.Hex(0x4a4a52))
	m.FillRect(13, 9, 4, 5, e.Hex(0xe0c060))
	m.Outline(cOutline)
	return m
}

func PaintRug(col uint32, w, h int) *Img {
	m := e.NewImage(w, h)
	c := e.Hex(col)
	m.FillRect(0, 0, w, h, c)
	m.RectLine(2, 2, w-4, h-4, e.Hex(0xe8c860))
	m.RectLine(5, 5, w-10, h-10, e.Shade(c, 0.7))
	m.FillEllipse(w/2-8, h/2-5, 16, 10, e.Hex(0xe8c860))
	for x := 0; x < w; x += 3 {
		m.Set(x, 0, e.Lighten(c, 0.3))
		m.Set(x, h-1, e.Lighten(c, 0.3))
	}
	return m
}

func PaintPlant() *Img {
	m := e.NewImage(18, 26)
	m.FillRect(4, 16, 10, 9, e.Hex(0xb8664a))
	m.FillRect(3, 15, 12, 2, e.Hex(0xc87a5a))
	blobShade(m, 9, 9, 7, 7, oakRamp, 7)
	m.Outline(cOutline)
	return m
}

func PaintCandle() *Img {
	m := e.NewImage(12, 30)
	ic := e.Hex(0x8a7a4a)
	m.FillRect(5, 8, 2, 20, ic)
	m.FillRect(2, 26, 8, 3, ic)
	m.FillRect(4, 4, 4, 5, e.Hex(0xf4f0e0))
	m.Set(5, 2, e.Hex(0xffd040))
	m.Set(6, 1, e.Hex(0xff8a20))
	m.Set(5, 3, e.Hex(0xffe080))
	m.Outline(cOutline)
	return m
}

func PaintWeaponRack() *Img {
	m := e.NewImage(42, 46)
	wc := e.Hex(0x7a5232)
	shadedRect(m, 2, 6, 38, 4, wc)
	shadedRect(m, 2, 36, 38, 4, wc)
	m.FillRect(2, 6, 4, 38, wc)
	m.FillRect(36, 6, 4, 38, wc)
	drawLong(m, HSword, 12, 38, -math.Pi/2)
	drawLong(m, HSpear, 20, 42, -math.Pi/2)
	drawLong(m, HAxe, 29, 38, -math.Pi/2)
	m.Outline(cOutline)
	return m
}

func PaintBars(open bool) *Img {
	m := e.NewImage(32, 56)
	ic := e.Hex(0x4a4a56)
	m.FillRect(0, 0, 32, 3, ic)
	if open {
		m.FillRect(0, 0, 3, 56, ic)
		return m
	}
	for x := 1; x < 32; x += 5 {
		m.FillRect(x, 0, 2, 56, ic)
		m.Set(x, 0, e.Lighten(ic, 0.4))
	}
	m.FillRect(0, 26, 32, 2, ic)
	return m
}

func PaintStairsUp() *Img {
	m := e.NewImage(34, 56)
	wc := e.Hex(0x8a5a32)
	for i := 0; i < 7; i++ {
		y := 48 - i*7
		shadedRect(m, 1, y, 32, 8, e.Shade(wc, 0.75+float64(i)*0.04))
		m.FillRect(1, y, 32, 2, e.Lighten(wc, 0.2+float64(i)*0.03))
	}
	m.FillRect(0, 0, 3, 56, e.Hex(0x6a4428))
	m.FillRect(31, 0, 3, 56, e.Hex(0x6a4428))
	m.Outline(cOutline)
	return m
}

func PaintStairsDown() *Img {
	m := e.NewImage(34, 34)
	m.FillRect(1, 1, 32, 32, e.Hex(0x140e10))
	wc := e.Hex(0x8a5a32)
	for i := 0; i < 4; i++ {
		shadedRect(m, 3, 2+i*8, 28, 5, e.Shade(wc, 1-float64(i)*0.18))
	}
	m.Outline(cOutline)
	return m
}

func PaintBell() *Img {
	m := e.NewImage(20, 22)
	bc := e.Hex(0xd0a040)
	m.FillEllipse(3, 2, 14, 16, bc)
	m.FillRect(1, 14, 18, 4, bc)
	m.FillRect(5, 4, 3, 8, e.Lighten(bc, 0.4))
	m.FillCircle(10, 19, 2, e.Shade(bc, 0.6))
	m.Outline(cOutline)
	return m
}

// ringEllipse: an ellipse's outline, a pixel at a time.
func ringEllipse(m *Img, cx, cy, rx, ry float64, c uint32) {
	n := int(math.Max(12, (rx+ry)*3))
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		m.Set(int(math.Round(cx+math.Cos(a)*rx)), int(math.Round(cy+math.Sin(a)*ry)), c)
	}
}
