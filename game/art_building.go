package game

import (
	e "github.com/b-neless/7ds/engine"
)

// BStyle describes a building's look. Every building in the world gets its
// own style, so no two houses are identical.
type BStyle struct {
	Wall      int // 0 plaster+timber, 1 stone, 2 planks, 3 brick
	WallC     uint32
	TrimC     uint32
	Roof      int // 0 shingle, 1 thatch, 2 slate
	RoofC     uint32
	Facade    int // facade height in tiles (2 or 3)
	Chimney   int // tile offset, -1 none
	Sign      int // 0 none, else icon id
	Tower     bool
	Shutters  uint32
	Flowers   bool
	Lanterns  bool
	Inner     int // interior wall style 0 plaster 1 wood 2 stone
	InnerC    uint32
	Seed      uint32
}

const (
	SignMug = 1 + iota
	SignAnvil
	SignBread
	SignBook
	SignCoin
	SignShield
	SignStar
	SignHerb
)

// ExteriorArt is a painted building exterior plus hotspots the renderer uses.
type ExteriorArt struct {
	Img       *Img
	OX, OY    int      // image offset relative to the footprint's top-left pixel
	Windows   [][4]int // window rects in image coordinates
	Doors     [][4]int
	ChimneyX  int
	ChimneyY  int
	Lanterns  [][2]int
	Native    bool // painted for the 16px grid
}

const bOver = 6

func PaintExterior(bw, bh int, doors, windows []int, st BStyle) *ExteriorArt {
	rise := 22
	if st.Tower {
		rise = 84
	}
	W := bw*TS + bOver*2
	H := bh*TS + rise
	img := e.NewImage(W, H)
	ea := &ExteriorArt{Img: img, OX: -bOver, OY: -rise, ChimneyX: -1}
	fac := st.Facade
	if fac < 2 {
		fac = 2
	}
	facTop := H - fac*TS
	roofBottom := facTop + 5

	// ---- facade wall
	wc := e.Hex(st.WallC)
	tc := e.Hex(st.TrimC)
	fx0, fx1 := bOver, W-bOver
	for y := facTop; y < H; y++ {
		for x := fx0; x < fx1; x++ {
			c := wc
			n := e.Rnd01(x, y, st.Seed)
			switch st.Wall {
			case 0:
				c = e.Shade(wc, 0.96+n*0.06)
			case 1:
				row := (y - facTop) / 8
				off := (row % 2) * 7
				if (y-facTop)%8 == 0 || (x+off)%14 == 0 {
					c = e.Shade(wc, 0.7)
				} else {
					c = e.Shade(wc, 0.9+0.15*e.Rnd01((x+off)/14, row, st.Seed))
				}
			case 2:
				if (y-facTop)%6 == 0 {
					c = e.Shade(wc, 0.72)
				} else {
					c = e.Shade(wc, 0.92+n*0.1)
				}
			case 3:
				row := (y - facTop) / 5
				off := (row % 2) * 5
				if (y-facTop)%5 == 0 || (x+off)%10 == 0 {
					c = e.Hex(0xc8bca8)
				} else {
					c = e.Shade(wc, 0.9+0.15*e.Rnd01((x+off)/10, row, st.Seed))
				}
			}
			img.Set(x, y, c)
		}
	}
	// side shading of the facade
	img.FillRect(fx1-3, facTop, 3, H-facTop, e.WithAlpha(0x000000, 40))
	for y := facTop; y < H; y++ {
		img.Blend(fx1-2, y, e.WithAlpha(0x000000, 40))
		img.Blend(fx1-1, y, e.WithAlpha(0x000000, 60))
	}
	// foundation
	fc := e.Hex(0x8a847c)
	for x := fx0; x < fx1; x++ {
		for y := H - 6; y < H; y++ {
			c := fc
			if (x/9+y)%5 == 0 || y == H-6 {
				c = e.Shade(fc, 0.75)
			}
			img.Set(x, y, c)
		}
	}
	isDoor := map[int]bool{}
	for _, d := range doors {
		isDoor[d] = true
	}
	// timber framing
	if st.Wall == 0 {
		img.FillRect(fx0, facTop+4, fx1-fx0, 4, tc)
		img.FillRect(fx0, H-10, fx1-fx0, 4, tc)
		if fac >= 3 {
			img.FillRect(fx0, facTop+TS+2, fx1-fx0, 4, tc)
		}
		for i := 0; i <= bw; i++ {
			x := fx0 + i*TS - 2
			if i == 0 {
				x = fx0
			}
			if i == bw {
				x = fx1 - 4
			}
			img.FillRect(x, facTop+4, 4, H-facTop-10, tc)
		}
		low := facTop + (fac-2)*TS + 8
		if fac >= 3 {
			low = facTop + TS + 6
		}
		for i := 0; i < bw; i++ {
			if isDoor[i] || containsInt(windows, i) {
				continue
			}
			x0 := fx0 + i*TS + 2
			if i%2 == 0 {
				img.ThickLine(x0, H-10, x0+TS-6, low, 3, tc)
			} else {
				img.ThickLine(x0, low, x0+TS-6, H-10, 3, tc)
			}
		}
	}

	// ---- windows (lower floor), and upper floor windows
	winRow := func(y, h int, list []int, small bool) {
		for _, i := range list {
			w := 18
			if small {
				w = 14
			}
			x := fx0 + i*TS + (TS-w)/2
			if st.Shutters != 0 {
				sc := e.Hex(st.Shutters)
				shadedRect(img, x-5, y, 5, h, sc)
				shadedRect(img, x+w, y, 5, h, sc)
				img.HLine(x-4, x-2, y+h/2, e.Shade(sc, 0.7))
				img.HLine(x+w+1, x+w+3, y+h/2, e.Shade(sc, 0.7))
			}
			img.FillRect(x-1, y-1, w+2, h+2, e.Hex(0x4a3020))
			for yy := 0; yy < h; yy++ {
				for xx := 0; xx < w; xx++ {
					c := e.Mix(e.Hex(0x9fd0ee), e.Hex(0x5a8ab8), float64(yy)/float64(h))
					if xx+yy > w-2 && xx+yy < w+2 || xx+yy > w+4 && xx+yy < w+6 {
						c = e.Hex(0xe0f4ff)
					}
					img.Set(x+xx, y+yy, c)
				}
			}
			img.FillRect(x+w/2-1, y, 2, h, e.Hex(0x4a3020))
			img.FillRect(x, y+h/2-1, w, 2, e.Hex(0x4a3020))
			shadedRect(img, x-3, y+h, w+6, 3, e.Hex(0x9a7048))
			if st.Flowers && !small {
				for xx := 0; xx < w+2; xx += 3 {
					fcx := []uint32{0xe05a7a, 0xf0d040, 0xf4f0f0, 0xa060e0}[(xx/3+i)%4]
					img.Set(x-1+xx, y+h+1, e.Hex(0x3a8a3a))
					img.Set(x-1+xx, y+h, e.Hex(fcx))
				}
			}
			ea.Windows = append(ea.Windows, [4]int{x, y, w, h})
		}
	}
	lowerY := H - 6 - 26
	winRow(lowerY, 16, windows, false)
	if fac >= 3 {
		var up []int
		for i := 0; i < bw; i++ {
			if i%2 == 1 || bw <= 4 {
				up = append(up, i)
			}
		}
		winRow(facTop+12, 14, up, true)
	}

	// ---- doors
	for _, i := range doors {
		w, h := 22, 30
		x := fx0 + i*TS + (TS-w)/2
		y := H - h
		img.FillRect(x-2, y-2, w+4, h+2, e.Hex(0x5a3a22))
		img.FillEllipse(x-2, y-6, w+4, 12, e.Hex(0x5a3a22))
		dc := e.Hex(0x8a5530)
		img.FillRect(x, y, w, h, dc)
		img.FillEllipse(x, y-4, w, 10, dc)
		for xx := x + 5; xx < x+w; xx += 5 {
			img.VLine(xx, y-2, y+h-1, e.Shade(dc, 0.75))
		}
		img.HLine(x, x+w-1, y+6, e.Hex(0x3a3a44))
		img.HLine(x, x+w-1, y+h-8, e.Hex(0x3a3a44))
		img.FillRect(x+w-6, y+h/2, 2, 3, e.Hex(0xe0c060))
		ea.Doors = append(ea.Doors, [4]int{x, y - 4, w, h + 4})
		if st.Lanterns {
			for _, lx := range []int{x - 9, x + w + 4} {
				img.FillRect(lx, y+2, 5, 7, e.Hex(0x3a3a44))
				img.FillRect(lx+1, y+3, 3, 5, e.Hex(0xffe08a))
				ea.Lanterns = append(ea.Lanterns, [2]int{lx + 2, y + 5})
			}
		}
	}
	// hanging sign
	if st.Sign != 0 && len(doors) > 0 {
		d := doors[0]
		sx := fx0 + d*TS + TS + 4
		if d == bw-1 {
			sx = fx0 + d*TS - 22
		}
		sy := H - 50
		img.FillRect(sx-2, sy-3, 22, 2, e.Hex(0x3a3a44))
		img.VLine(sx+2, sy-2, sy, e.Hex(0x3a3a44))
		img.VLine(sx+15, sy-2, sy, e.Hex(0x3a3a44))
		shadedRect(img, sx, sy, 18, 14, e.Hex(0xb88a52))
		img.RectLine(sx, sy, 18, 14, e.Hex(0x5a3a22))
		drawSignIcon(img, sx+9, sy+7, st.Sign)
	}

	// ---- roof
	rc := e.Hex(st.RoofC)
	hip := min(W/4, 40)
	for y := 0; y < roofBottom; y++ {
		t := float64(roofBottom-y) / float64(roofBottom)
		inset := int(float64(hip) * t)
		for x := 0; x < W; x++ {
			front := x >= inset && x < W-inset
			var c uint32
			switch st.Roof {
			case 1: // thatch
				n := e.Rnd01(x, y/3, st.Seed+1)
				c = e.Shade(rc, 0.82+n*0.3)
				if (roofBottom-y)%9 == 0 {
					c = e.Shade(rc, 0.78)
				}
			default:
				rowH := 7
				if st.Roof == 2 {
					rowH = 5
				}
				row := (roofBottom - y) / rowH
				off := (row % 2) * 5
				sw := 10
				if st.Roof == 2 {
					sw = 8
				}
				v := 0.9 + 0.16*e.Rnd01((x+off)/sw, row, st.Seed)
				c = e.Shade(rc, v)
				if (roofBottom-y)%rowH == 0 {
					c = e.Shade(rc, 0.7)
				} else if (roofBottom-y)%rowH == rowH-1 {
					c = e.Lighten(c, 0.08)
				}
				if (x+off)%sw == 0 {
					c = e.Shade(c, 0.85)
				}
			}
			if !front {
				c = e.Shade(c, 0.72)
				if x < inset {
					c = e.Lighten(c, 0.05)
				}
			}
			// subtle gradient: lighter towards the eave (faces the sun)
			c = e.Shade(c, 0.88+0.18*(1-t))
			img.Set(x, y, c)
		}
		// hip lines
		if inset > 0 {
			img.Set(inset, y, e.Shade(rc, 0.55))
			img.Set(W-inset-1, y, e.Shade(rc, 0.55))
		}
	}
	// ridge cap
	img.FillRect(hip, 0, W-2*hip, 4, e.Shade(rc, 0.6))
	img.FillRect(hip, 0, W-2*hip, 1, e.Lighten(rc, 0.2))
	// eave
	img.FillRect(0, roofBottom-3, W, 3, e.Shade(rc, 0.62))
	img.FillRect(fx0, roofBottom, fx1-fx0, 3, e.WithAlpha(0x000000, 90))
	if st.Roof == 1 {
		for x := 0; x < W; x += 2 {
			img.Set(x, roofBottom, e.Shade(rc, 0.7))
		}
	}

	// chimney
	if st.Chimney >= 0 {
		cx := fx0 + st.Chimney*TS + 10
		cy := 6
		cc := e.Hex(0x9a8a7a)
		if st.Wall == 3 {
			cc = e.Hex(0xa8584a)
		}
		for y := cy; y < cy+24; y++ {
			for x := cx; x < cx+12; x++ {
				c := cc
				if (y-cy)%5 == 0 || (x-cx+((y-cy)/5)%2*3)%6 == 0 {
					c = e.Shade(cc, 0.72)
				}
				if x == cx+11 {
					c = e.Shade(c, 0.7)
				}
				img.Set(x, y, c)
			}
		}
		img.FillRect(cx-1, cy-2, 14, 3, e.Shade(cc, 0.6))
		img.FillRect(cx+2, cy-2, 8, 1, e.Hex(0x1a1214))
		ea.ChimneyX, ea.ChimneyY = cx+6, cy-3
	}
	// bell tower
	if st.Tower {
		tx := W/2 - 14
		tcol := e.Hex(st.WallC)
		for y := 20; y < roofBottom-10; y++ {
			for x := tx; x < tx+28; x++ {
				c := e.Shade(tcol, 0.92+0.1*e.Rnd01(x, y, 5))
				if x >= tx+24 {
					c = e.Shade(c, 0.75)
				}
				img.Set(x, y, c)
			}
		}
		img.FillRect(tx+7, 34, 14, 18, e.Hex(0x1a1214))
		img.FillEllipse(tx+7, 30, 14, 10, e.Hex(0x1a1214))
		bell := PaintBell()
		img.Draw(bell, tx+4, 34)
		for y := 0; y < 22; y++ {
			w := 4 + y*14/11
			img.FillRect(W/2-w/2, y, w, 1, e.Shade(rc, 0.85+0.1*float64(y%3)))
		}
		img.FillRect(W/2-1, -0, 2, 4, e.Hex(0xe8c848))
	}
	img.Outline(cOutline)
	return ea
}

func containsInt(l []int, v int) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

func drawSignIcon(img *Img, cx, cy, icon int) {
	switch icon {
	case SignMug:
		img.FillRect(cx-3, cy-3, 6, 7, e.Hex(0x9a7048))
		img.FillRect(cx-3, cy-4, 6, 2, cWhite)
		img.VLine(cx+3, cy-1, cy+2, e.Hex(0x9a7048))
		img.VLine(cx+4, cy-1, cy+2, e.Hex(0x9a7048))
	case SignAnvil:
		img.FillRect(cx-5, cy-2, 10, 3, e.Hex(0x3a3a44))
		img.FillRect(cx-2, cy+1, 4, 3, e.Hex(0x3a3a44))
		img.FillRect(cx-6, cy-1, 2, 1, e.Hex(0x3a3a44))
	case SignBread:
		img.FillEllipse(cx-5, cy-3, 10, 6, e.Hex(0xc8883a))
		img.Set(cx-2, cy-2, e.Hex(0xf0c070))
		img.Set(cx+1, cy-2, e.Hex(0xf0c070))
	case SignBook:
		img.FillRect(cx-5, cy-3, 10, 7, e.Hex(0x2a4a8a))
		img.VLine(cx, cy-3, cy+3, e.Hex(0xf4f0e0))
	case SignCoin:
		img.FillCircle(cx, cy, 4, e.Hex(0xe8c040))
		img.FillCircle(cx, cy, 2, e.Hex(0xc89a20))
	case SignShield:
		img.FillRect(cx-4, cy-4, 8, 6, e.Hex(0x3c6eb8))
		img.FillEllipse(cx-4, cy-1, 8, 6, e.Hex(0x3c6eb8))
		img.VLine(cx, cy-3, cy+3, e.Hex(0xe8c848))
	case SignStar:
		img.VLine(cx, cy-4, cy+4, e.Hex(0xe8c848))
		img.HLine(cx-4, cx+4, cy, e.Hex(0xe8c848))
		img.Set(cx-2, cy-2, e.Hex(0xe8c848))
		img.Set(cx+2, cy+2, e.Hex(0xe8c848))
		img.Set(cx+2, cy-2, e.Hex(0xe8c848))
		img.Set(cx-2, cy+2, e.Hex(0xe8c848))
	case SignHerb:
		img.VLine(cx, cy-1, cy+4, e.Hex(0x3a8a3a))
		img.FillEllipse(cx-4, cy-4, 5, 4, e.Hex(0x5ab04a))
		img.FillEllipse(cx, cy-5, 5, 4, e.Hex(0x5ab04a))
	}
}

// PaintBackWall paints the interior face of a building's back wall
// (2 tiles tall) visible when the player is inside.
func PaintBackWall(bw int, st BStyle, windows []int) *Img {
	W := bw * TS
	H := 2 * TS
	img := e.NewImage(W, H)
	ic := e.Hex(st.InnerC)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			c := ic
			switch st.Inner {
			case 1: // wood panelling
				if x%10 == 0 {
					c = e.Shade(ic, 0.75)
				} else {
					c = e.Shade(ic, 0.92+0.1*e.Rnd01(x/10, y/16, st.Seed))
				}
			case 2: // stone
				row := y / 8
				off := (row % 2) * 8
				if y%8 == 0 || (x+off)%16 == 0 {
					c = e.Shade(ic, 0.72)
				} else {
					c = e.Shade(ic, 0.9+0.14*e.Rnd01((x+off)/16, row, st.Seed))
				}
			default: // plaster with wainscot
				c = e.Shade(ic, 0.96+0.06*e.Rnd01(x, y, st.Seed))
				if y > H-22 {
					wc := e.Hex(0x7a5232)
					c = wc
					if x%12 == 0 {
						c = e.Shade(wc, 0.75)
					}
				}
			}
			img.Set(x, y, c)
		}
	}
	// top trim (wall top) and skirting shadow
	img.FillRect(0, 0, W, 6, e.Hex(0x3a2a22))
	img.FillRect(0, 6, W, 2, e.Shade(ic, 0.6))
	img.FillRect(0, H-3, W, 3, e.Shade(ic, 0.55))
	if st.Wall == 0 {
		for i := 1; i < bw; i += 3 {
			img.FillRect(i*TS-2, 8, 4, H-11, e.Hex(st.TrimC))
		}
	}
	// windows on the back wall
	for _, i := range windows {
		x := i*TS + 7
		y := 16
		img.FillRect(x-2, y-2, 22, 22, e.Hex(0x4a3020))
		for yy := 0; yy < 18; yy++ {
			for xx := 0; xx < 18; xx++ {
				img.Set(x+xx, y+yy, e.Mix(e.Hex(0xb0e0f8), e.Hex(0x7ab8e0), float64(yy)/18))
			}
		}
		img.FillRect(x+8, y, 2, 18, e.Hex(0x4a3020))
		img.FillRect(x, y+8, 18, 2, e.Hex(0x4a3020))
		img.FillRect(x-3, y+18, 24, 3, e.Hex(0x9a7048))
	}
	return img
}
