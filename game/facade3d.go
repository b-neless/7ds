package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Facades for the 3D buildings, painted at full storey height so doors are
// a little taller than a person and windows sit at eye level: material
// walls (timber-framed plaster, dressed stone, planks, brick) on a stone
// footing, doors with frames, steps and iron fittings, mullioned windows
// with shutters, sills and flower boxes, a hanging sign on a bracket, and
// lanterns by the door. Two-storey buildings get an upper floor with its
// own windows and a jettied beam.

const (
	storyH  = 44 // texels for one storey
	doorW   = 14
	doorH   = 30
	winW    = 12
	winH    = 14
	footing = 4
)

type facadeArt struct {
	img      *Img
	lit      *Img
	doors    [][4]int // x, y, w, h in texels
	windows  [][4]int
	lanterns [][2]int
	sign     [4]int
}

func facadeHeight(st BStyle) int {
	if st.Facade >= 3 {
		return storyH*2 - 6
	}
	return storyH
}

func paintFacade3D(bw int, doors, windows []int, st BStyle) *facadeArt {
	W := bw * AS
	H := facadeHeight(st)
	img := e.NewImage(W, H)
	fa := &facadeArt{img: img}
	wc := e.Hex(st.WallC)
	tc := e.Hex(st.TrimC)
	if st.TrimC == 0 {
		tc = e.Hex(0x5a3a24)
	}
	two := st.Facade >= 3
	floorY := H - storyH // where the ground floor starts (0 for one storey)
	// ---- wall material: the authored material tile, in the wall's colours
	wallTile := []string{"wall_plaster", "wall_stone", "wall_planks", "wall_brick"}[st.Wall%4]
	r1, r2, r3, r4 := e.Shade(wc, 0.68), e.Shade(wc, 0.88), wc, e.Lighten(wc, 0.1)
	if st.Wall == 3 {
		r1 = e.Hex(0xd8ccb8) // light mortar between bricks
	}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if c, ok := tilePx(wallTile, x, y, r1, r2, r3, r4); ok {
				img.Set(x, y, c|0xff000000)
				continue
			}
			c := wc
			switch st.Wall {
			case 0: // lime plaster, slightly mottled
				n := e.Rnd01(x/2, y/2, st.Seed)
				if n > 0.93 {
					c = e.Shade(wc, 0.93)
				} else if n < 0.05 {
					c = e.Lighten(wc, 0.05)
				}
			case 1: // dressed stone in courses
				row := y / 6
				off := (row % 2) * 5
				bx := (x + off) % 10
				if y%6 == 0 || bx == 0 {
					c = e.Shade(wc, 0.72)
				} else {
					t := e.Rnd01((x+off)/10, row, st.Seed)
					switch {
					case t < 0.25:
						c = e.Shade(wc, 0.9)
					case t > 0.8:
						c = e.Lighten(wc, 0.07)
					}
					if y%6 == 1 || bx == 1 {
						c = e.Lighten(c, 0.08)
					}
				}
			case 2: // horizontal planks with nail heads
				if y%5 == 0 {
					c = e.Shade(wc, 0.68)
				} else if y%5 == 1 {
					c = e.Lighten(wc, 0.1)
				} else if e.Rnd01(x/12, y/5, st.Seed) < 0.3 {
					c = e.Shade(wc, 0.9)
				}
				if y%5 == 2 && x%16 == 3 {
					c = e.Shade(wc, 0.55)
				}
			case 3: // brick in running bond
				row := y / 3
				off := (row % 2) * 4
				if y%3 == 0 || (x+off)%8 == 0 {
					c = e.Hex(0xd8ccb8)
				} else if e.Rnd01((x+off)/8, row, st.Seed) < 0.3 {
					c = e.Shade(wc, 0.86)
				} else if e.Rnd01((x+off)/8, row, st.Seed+1) < 0.15 {
					c = e.Lighten(wc, 0.08)
				}
			}
			img.Set(x, y, c)
		}
	}
	isDoor := map[int]bool{}
	for _, d := range doors {
		isDoor[d] = true
	}
	isWin := map[int]bool{}
	for _, w := range windows {
		isWin[w] = true
	}
	// ---- timber framing on plaster: posts at the ends and every other
	// bay, rails at sill and lintel, braces in the empty bays
	if st.Wall == 0 {
		beam := func(x, y, w, h int) {
			img.FillRect(x, y, w, h, tc)
			img.FillRect(x, y, w, 1, e.Lighten(tc, 0.18))
		}
		beam(0, 0, W, 3)
		beam(0, H-footing-3, W, 3)
		if two {
			beam(0, floorY-2, W, 4)
		}
		for i := 0; i <= bw; i += 2 {
			x := i*AS - 1
			if i == 0 {
				x = 0
			}
			if i >= bw {
				x = W - 3
			}
			img.FillRect(x, 0, 3, H-footing, tc)
			img.FillRect(x, 0, 1, H-footing, e.Lighten(tc, 0.15))
		}
		for i := 0; i < bw; i++ {
			if isDoor[i] || isWin[i] {
				continue
			}
			x0 := i*AS + 2
			if i%2 == 0 {
				img.ThickLine(x0, H-footing-4, x0+AS-4, floorY+4, 2, tc)
			} else {
				img.ThickLine(x0, floorY+4, x0+AS-4, H-footing-4, 2, tc)
			}
		}
		if two {
			for i := 0; i < bw; i++ {
				if i%2 == 1 {
					continue
				}
				x0 := i*AS + 2
				img.ThickLine(x0, floorY-4, x0+AS-4, 5, 2, tc)
			}
		}
	} else if two {
		// a string course between the floors
		img.FillRect(0, floorY-2, W, 3, e.Shade(wc, 0.7))
		img.FillRect(0, floorY-2, W, 1, e.Lighten(wc, 0.12))
	}
	// ---- stone footing
	for y := H - footing; y < H; y++ {
		for x := 0; x < W; x++ {
			c := e.Hex(0x8e887e)
			if y == H-footing || (x+(y-H)*3)%7 == 0 {
				c = e.Hex(0x6a645c)
			} else if y == H-footing+1 {
				c = e.Hex(0xa8a296)
			}
			img.Set(x, y, c)
		}
	}
	// shade toward the far end and under the eaves
	for y := 0; y < 5; y++ {
		for x := 0; x < W; x++ {
			img.Set(x, y, e.Shade(img.At(x, y), 0.7+0.06*float64(y)))
		}
	}
	// ---- windows
	winPal := pxlPalette{'t': e.Lighten(tc, 0.15), 'T': tc, 'F': e.Shade(tc, 0.75), 'f': e.Hex(0xece4d0),
		'c': e.Hex(0xdcc4a2), 'G': e.Hex(0x92c8ea), 'g': e.Hex(0x5e90c4), 'd': e.Hex(0x3a6a9c), 'w': e.Hex(0xe0f4ff),
		'b': e.Hex(0xb88a5a), 'B': e.Hex(0x8a6440)}
	window := func(cx, y, w, h int, shutters bool) {
		if sp := pxl("window"); sp != nil {
			x := cx - winW/2
			if shutters && st.Shutters != 0 {
				sc := e.Hex(st.Shutters)
				shPal := pxlPalette{'1': e.Shade(sc, 0.6), '2': e.Shade(sc, 0.8), '3': sc, '4': e.Lighten(sc, 0.2)}
				drawPxl(img, pxl("shutter"), x-5, y, shPal, false, false)
				drawPxl(img, pxl("shutter"), x+winW+1, y, shPal, false, true)
			}
			drawPxl(img, sp, x-2, y-3, winPal, false, false)
			if st.Flowers {
				for xx := -1; xx < winW+1; xx++ {
					img.Set(x+xx, y+winH+3, e.Hex(0x6a4a2a))
					img.Set(x+xx, y+winH+4, e.Hex(0x5a3a22))
					if (xx+cx)%2 == 0 {
						img.Set(x+xx, y+winH+2, e.Hex([]uint32{0xe05a7a, 0xf0d040, 0xf4f0f0, 0xa060e0}[((xx+cx)/2)%4]))
					} else {
						img.Set(x+xx, y+winH+2, e.Hex(0x3a8a3a))
					}
				}
			}
			fa.windows = append(fa.windows, [4]int{x, y, winW, winH})
			return
		}
		x := cx - w/2
		if shutters && st.Shutters != 0 {
			sc := e.Hex(st.Shutters)
			for _, sx := range []int{x - 5, x + w + 1} {
				img.FillRect(sx, y, 4, h, sc)
				img.FillRect(sx, y, 4, 1, e.Lighten(sc, 0.2))
				img.HLine(sx, sx+3, y+h/3, e.Shade(sc, 0.7))
				img.HLine(sx, sx+3, y+2*h/3, e.Shade(sc, 0.7))
				img.VLine(sx+3, y, y+h-1, e.Shade(sc, 0.8))
			}
		}
		// lintel and frame
		img.FillRect(x-2, y-3, w+4, 2, tc)
		img.FillRect(x-1, y-1, w+2, h+2, e.Hex(0xe8e0cc))
		img.RectLine(x-1, y-1, w+2, h+2, e.Shade(tc, 0.8))
		for yy := 0; yy < h; yy++ {
			for xx := 0; xx < w; xx++ {
				c := e.Mix(e.Hex(0x8cc4e8), e.Hex(0x3a6a9a), float64(yy)/float64(h))
				if xx+yy == w-3 || xx+yy == w-2 || xx+yy == w+3 {
					c = e.Hex(0xdaf2ff)
				}
				img.Set(x+xx, y+yy, c)
			}
		}
		// mullions
		img.VLine(x+w/2, y, y+h-1, e.Hex(0xe8e0cc))
		img.HLine(x, x+w-1, y+h/2, e.Hex(0xe8e0cc))
		// curtain tops
		img.HLine(x, x+w-1, y, e.Hex(0xd8c0a0))
		img.HLine(x, x+w/2-2, y+1, e.Hex(0xc8a888))
		// sill
		img.FillRect(x-2, y+h+1, w+4, 2, e.Hex(0x9a7048))
		img.HLine(x-2, x+w+1, y+h+1, e.Hex(0xb88a5a))
		if st.Flowers {
			for xx := -1; xx < w+1; xx++ {
				img.Set(x+xx, y+h+3, e.Hex(0x6a4a2a))
				img.Set(x+xx, y+h+4, e.Hex(0x5a3a22))
				img.Set(x+xx, y+h, e.Hex(0x3a8a3a))
				if (xx+cx)%2 == 0 {
					img.Set(x+xx, y+h-1, e.Hex([]uint32{0xe05a7a, 0xf0d040, 0xf4f0f0, 0xa060e0}[((xx+cx)/2)%4]))
				}
			}
		}
		fa.windows = append(fa.windows, [4]int{x, y, w, h})
	}
	ground := H - footing - 4 - winH - 6
	for _, i := range windows {
		window(i*AS+AS/2, ground, winW, winH, true)
	}
	if two {
		for i := 0; i < bw; i++ {
			if i%2 == 0 && bw > 4 {
				continue
			}
			window(i*AS+AS/2, floorY-winH-6, winW-2, winH-2, false)
		}
	}
	// ---- doors: planked, framed, round-headed, with a step
	dc := e.Hex(0x8a5430)
	doorPal := pxlPalette{'F': e.Shade(tc, 0.8), 'f': e.Lighten(tc, 0.12),
		'1': e.Shade(dc, 0.6), '2': e.Shade(dc, 0.76), '3': dc, '4': e.Lighten(dc, 0.14),
		'i': e.Hex(0x3a3a44), 'I': e.Hex(0x5e5e6a), 'm': e.Hex(0xe8c048), 'M': e.Hex(0xa88a30),
		's': e.Hex(0xbab2a6), 'S': e.Hex(0x9a948a)}
	for _, i := range doors {
		x := i*AS + (AS-doorW)/2
		y := H - footing - doorH + 2
		if sp := pxl("door"); sp != nil {
			drawPxl(img, sp, x-3, y-4, doorPal, false, false)
			fa.doors = append(fa.doors, [4]int{x, y - 3, doorW, doorH + 3})
			if st.Lanterns {
				for _, lx := range []int{x - 7, x + doorW + 3} {
					ly := y + 2
					img.FillRect(lx+1, ly-2, 2, 2, e.Hex(0x2a2a34))
					img.FillRect(lx, ly, 4, 5, e.Hex(0x2a2a34))
					img.FillRect(lx+1, ly+1, 2, 3, e.Hex(0xffe08a))
					img.HLine(lx, lx+3, ly+5, e.Hex(0x2a2a34))
					fa.lanterns = append(fa.lanterns, [2]int{lx + 2, ly + 2})
				}
			}
			continue
		}
		frame := e.Shade(tc, 0.85)
		img.FillRect(x-2, y-2, doorW+4, doorH+2, frame)
		img.FillRect(x-1, y-3, doorW+2, 1, frame)
		img.FillRect(x+1, y-4, doorW-2, 1, frame)
		for yy := 0; yy < doorH; yy++ {
			for xx := 0; xx < doorW; xx++ {
				if yy < 2 && (xx < 2-yy || xx > doorW-3+yy) {
					continue // rounded head
				}
				c := dc
				if xx%4 == 3 {
					c = e.Shade(dc, 0.72)
				} else if xx%4 == 0 {
					c = e.Lighten(dc, 0.12)
				}
				img.Set(x+xx, y+yy, c)
			}
		}
		// iron straps and ring handle
		for _, sy := range []int{y + 5, y + doorH - 7} {
			img.HLine(x, x+doorW-1, sy, e.Hex(0x3a3a44))
			img.HLine(x, x+doorW/2, sy+1, e.Hex(0x5a5a66))
		}
		img.Set(x+doorW-4, y+doorH/2, e.Hex(0xe8c048))
		img.Set(x+doorW-4, y+doorH/2+1, e.Hex(0xa88a30))
		// step
		img.FillRect(x-3, H-footing, doorW+6, 2, e.Hex(0xb8b0a4))
		img.FillRect(x-3, H-footing+2, doorW+6, 2, e.Hex(0x9a948a))
		fa.doors = append(fa.doors, [4]int{x, y - 3, doorW, doorH + 3})
		if st.Lanterns {
			for _, lx := range []int{x - 7, x + doorW + 3} {
				ly := y + 2
				img.FillRect(lx+1, ly-2, 2, 2, e.Hex(0x2a2a34))
				img.FillRect(lx, ly, 4, 5, e.Hex(0x2a2a34))
				img.FillRect(lx+1, ly+1, 2, 3, e.Hex(0xffe08a))
				img.HLine(lx, lx+3, ly+5, e.Hex(0x2a2a34))
				fa.lanterns = append(fa.lanterns, [2]int{lx + 2, ly + 2})
			}
		}
	}
	// ---- hanging sign on a bracket beside the first door
	if st.Sign != 0 && len(doors) > 0 {
		d := doors[0]
		sx := d*AS + AS + 2
		if d >= bw-1 {
			sx = d*AS - 16
		}
		sy := H - footing - doorH + 6
		img.HLine(sx-2, sx+14, sy-4, e.Hex(0x2a2a34))
		img.VLine(sx-2, sy-6, sy-3, e.Hex(0x2a2a34))
		img.Set(sx+2, sy-3, e.Hex(0x2a2a34))
		img.Set(sx+10, sy-3, e.Hex(0x2a2a34))
		img.Set(sx+2, sy-2, e.Hex(0x2a2a34))
		img.Set(sx+10, sy-2, e.Hex(0x2a2a34))
		img.FillRect(sx, sy-1, 13, 11, e.Hex(0xc89a5e))
		img.RectLine(sx, sy-1, 13, 11, e.Hex(0x5a3a22))
		img.HLine(sx+1, sx+11, sy, e.Hex(0xe0b878))
		drawSignIcon3D(img, sx+6, sy+4, st.Sign)
		fa.sign = [4]int{sx, sy - 1, 13, 11}
	}
	// the lit version: warm light behind the glass
	fa.lit = e.NewImage(W, H)
	copy(fa.lit.Pix, img.Pix)
	for _, wr := range fa.windows {
		for y := wr[1]; y < wr[1]+wr[3]; y++ {
			for x := wr[0]; x < wr[0]+wr[2]; x++ {
				c := fa.lit.At(x, y)
				if (c & 255) > (c >> 16 & 255) { // the glass, not the bars
					fa.lit.Set(x, y, e.Mix(0xffd070, c, 0.2)|0xff000000)
				}
			}
		}
	}
	return fa
}

// a larger sign icon for the 3D facades
func drawSignIcon3D(img *Img, cx, cy, icon int) {
	d := e.Hex(0x3a2a22)
	switch icon {
	case SignMug:
		img.FillRect(cx-3, cy-2, 5, 5, e.Hex(0x9a7048))
		img.FillRect(cx-3, cy-3, 5, 1, e.Hex(0xf8f4ec))
		img.VLine(cx+2, cy-1, cy+1, e.Hex(0x9a7048))
		img.Set(cx+3, cy, e.Hex(0x9a7048))
	case SignAnvil:
		img.FillRect(cx-4, cy-2, 8, 2, d)
		img.FillRect(cx-1, cy, 3, 2, d)
		img.FillRect(cx-3, cy+2, 7, 1, d)
	case SignBread:
		img.FillRect(cx-4, cy-1, 8, 4, e.Hex(0xc8883a))
		img.HLine(cx-3, cx+2, cy-2, e.Hex(0xe0a858))
		img.Set(cx-2, cy, e.Hex(0xf0c070))
		img.Set(cx+1, cy, e.Hex(0xf0c070))
	case SignBook:
		img.FillRect(cx-4, cy-3, 8, 6, e.Hex(0x2a4a8a))
		img.VLine(cx, cy-3, cy+2, e.Hex(0xf4f0e0))
	case SignCoin:
		img.FillCircle(cx, cy, 3, e.Hex(0xe8c040))
		img.Set(cx, cy, e.Hex(0xb88a20))
	case SignShield:
		img.FillRect(cx-3, cy-3, 7, 4, e.Hex(0x3c6eb8))
		img.FillRect(cx-2, cy+1, 5, 1, e.Hex(0x3c6eb8))
		img.Set(cx, cy+2, e.Hex(0x3c6eb8))
		img.VLine(cx, cy-3, cy+1, e.Hex(0xe8c848))
	case SignStar:
		img.VLine(cx, cy-3, cy+3, e.Hex(0xe8c848))
		img.HLine(cx-3, cx+3, cy, e.Hex(0xe8c848))
	case SignHerb:
		img.VLine(cx, cy-1, cy+3, e.Hex(0x3a8a3a))
		img.FillRect(cx-3, cy-3, 3, 3, e.Hex(0x5ab04a))
		img.FillRect(cx+1, cy-3, 3, 3, e.Hex(0x5ab04a))
	default:
		drawSignIconSmall(img, cx, cy, icon)
	}
}

// paintBackWall3D: the inside of the back wall, as tall as a storey.
func paintBackWall3D(bw int, st BStyle, windows []int) *Img {
	W, H := bw*AS, storyH
	img := e.NewImage(W, H)
	in := innerWallTex(st)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			sy := y * 32 / H
			if y >= H-6 {
				sy = 28 + (y-(H-6))*4/6
			}
			img.Set(x, y, in.At(x%16, min(31, sy)))
		}
	}
	// a ceiling beam shadow along the top
	for y := 0; y < 4; y++ {
		for x := 0; x < W; x++ {
			img.Set(x, y, e.Shade(img.At(x, y), 0.6+0.1*float64(y)))
		}
	}
	for _, i := range windows {
		x := i*AS + AS/2 - winW/2
		if x < 2 || x+winW > W-2 {
			continue
		}
		y := 12
		img.FillRect(x-2, y-2, winW+4, winH+4, e.Hex(0x6a4a30))
		for yy := 0; yy < winH; yy++ {
			for xx := 0; xx < winW; xx++ {
				c := e.Mix(e.Hex(0xb8e0f8), e.Hex(0x6aa0d0), float64(yy)/float64(winH))
				img.Set(x+xx, y+yy, c)
			}
		}
		img.VLine(x+winW/2, y, y+winH-1, e.Hex(0x6a4a30))
		img.HLine(x, x+winW-1, y+winH/2, e.Hex(0x6a4a30))
		// curtains
		cc := e.Hex(0xb04a4a)
		if st.Shutters != 0 {
			cc = e.Hex(st.Shutters)
		}
		img.FillRect(x-3, y-2, 3, winH+3, cc)
		img.FillRect(x+winW, y-2, 3, winH+3, e.Shade(cc, 0.85))
		img.FillRect(x-2, y+winH+2, winW+4, 2, e.Hex(0x8a6a48))
	}
	return img
}
