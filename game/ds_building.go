package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Building exteriors in the handheld style, painted for the 16px grid: a
// short front wall with framed windows and an arched door under a large,
// bright roof of shingle rows, hip ends, a ridge cap, dormers on deep roofs
// and a chimney. Every building keeps its own style (materials, colours,
// shutters, flower boxes, lanterns, hanging sign, bell tower).

const dsOver = 3

func PaintExteriorDS(bw, bh int, doors, windows []int, st BStyle, snow bool) *ExteriorArt {
	rise := 8
	if st.Tower {
		rise = 40
	}
	W := bw*AS + dsOver*2
	H := bh*AS + rise
	img := e.NewImage(W, H)
	ea := &ExteriorArt{Img: img, OX: -dsOver, OY: -rise, ChimneyX: -1, Native: true}
	fac := st.Facade
	if fac < 2 {
		fac = 2
	}
	facH := fac*AS - 6
	if fac >= 3 {
		facH = fac*AS - 10
	}
	facTop := H - facH
	roofBottom := facTop + 2
	fx0, fx1 := dsOver, W-dsOver

	// ---- front wall
	wc := e.Hex(st.WallC)
	tc := e.Hex(st.TrimC)
	for y := facTop; y < H; y++ {
		for x := fx0; x < fx1; x++ {
			c := wc
			ly := y - facTop
			switch st.Wall {
			case 0: // plaster
				if e.Rnd01(x, y, st.Seed) > 0.96 {
					c = e.Shade(wc, 0.94)
				}
			case 1: // stone blocks
				row := ly / 4
				off := (row % 2) * 3
				if ly%4 == 0 || (x+off)%6 == 0 {
					c = e.Shade(wc, 0.74)
				} else if e.Rnd01((x+off)/6, row, st.Seed) < 0.3 {
					c = e.Shade(wc, 0.9)
				} else if ly%4 == 1 {
					c = e.Lighten(wc, 0.1)
				}
			case 2: // planks
				if ly%3 == 0 {
					c = e.Shade(wc, 0.72)
				} else if e.Rnd01(x/9, ly/3, st.Seed) < 0.3 {
					c = e.Shade(wc, 0.92)
				}
			case 3: // brick
				row := ly / 2
				off := (row % 2) * 2
				if ly%2 == 0 || (x+off)%4 == 0 {
					c = e.Hex(0xd8ccb8)
				} else if e.Rnd01((x+off)/4, row, st.Seed) < 0.3 {
					c = e.Shade(wc, 0.88)
				}
			}
			img.Set(x, y, c)
		}
	}
	// the right end of the wall is in shade
	for y := facTop; y < H; y++ {
		img.Set(fx1-1, y, e.Shade(img.At(fx1-1, y), 0.75))
		img.Set(fx1-2, y, e.Shade(img.At(fx1-2, y), 0.88))
	}
	// stone footing
	for x := fx0; x < fx1; x++ {
		for y := H - 3; y < H; y++ {
			c := e.Hex(0x9a948a)
			if y == H-3 || (x+y)%5 == 0 {
				c = e.Hex(0x7a746c)
			}
			img.Set(x, y, c)
		}
	}
	isDoor := map[int]bool{}
	for _, d := range doors {
		isDoor[d] = true
	}
	if st.Wall == 0 {
		// timber framing
		img.FillRect(fx0, facTop+1, fx1-fx0, 2, tc)
		img.FillRect(fx0, H-5, fx1-fx0, 2, tc)
		if fac >= 3 {
			img.FillRect(fx0, facTop+AS-1, fx1-fx0, 2, tc)
		}
		for i := 0; i <= bw; i += 2 {
			x := fx0 + i*AS - 1
			if i == 0 {
				x = fx0
			}
			if i >= bw {
				x = fx1 - 2
			}
			img.FillRect(x, facTop+1, 2, H-facTop-4, tc)
		}
		for i := 0; i < bw; i++ {
			if isDoor[i] || containsInt(windows, i) || i%2 == 1 {
				continue
			}
			x0 := fx0 + i*AS + 3
			img.Line(x0, H-6, x0+AS-4, facTop+4, tc)
		}
	}

	// ---- windows
	winRow := func(y, h int, list []int, small bool) {
		for _, i := range list {
			w := 8
			if small {
				w = 6
			}
			x := fx0 + i*AS + (AS-w)/2
			if st.Shutters != 0 && !small {
				sc := e.Hex(st.Shutters)
				img.FillRect(x-3, y, 2, h, sc)
				img.FillRect(x+w+1, y, 2, h, e.Shade(sc, 0.85))
				img.Set(x-3, y+h/2, e.Shade(sc, 0.65))
				img.Set(x+w+2, y+h/2, e.Shade(sc, 0.65))
			}
			img.FillRect(x-1, y-1, w+2, h+2, e.Hex(0xf0ece0))
			img.RectLine(x-1, y-1, w+2, h+2, e.Hex(0x5a3a22))
			for yy := 0; yy < h; yy++ {
				for xx := 0; xx < w; xx++ {
					c := e.Mix(e.Hex(0x9ad4f4), e.Hex(0x4a84c0), float64(yy)/float64(h))
					if xx+yy == w-2 || xx+yy == w-1 {
						c = e.Hex(0xe8f8ff)
					}
					img.Set(x+xx, y+yy, c)
				}
			}
			img.VLine(x+w/2, y, y+h-1, e.Hex(0xf0ece0))
			if h >= 6 {
				img.HLine(x, x+w-1, y+h/2, e.Hex(0xf0ece0))
			}
			img.FillRect(x-2, y+h+1, w+4, 1, e.Hex(0x9a7048))
			if st.Flowers && !small {
				for xx := 0; xx < w+2; xx++ {
					img.Set(x-1+xx, y+h+2, e.Hex(0x3a8a3a))
					if xx%2 == 0 {
						img.Set(x-1+xx, y+h+1, e.Hex([]uint32{0xe05a7a, 0xf0d040, 0xf4f0f0, 0xa060e0}[(xx/2+i)%4]))
					}
				}
			}
			ea.Windows = append(ea.Windows, [4]int{x, y, w, h})
		}
	}
	winRow(H-15, 7, windows, false)
	if fac >= 3 {
		var up []int
		for i := 0; i < bw; i++ {
			if i%2 == 1 || bw <= 4 {
				up = append(up, i)
			}
		}
		winRow(facTop+5, 5, up, true)
	}

	// ---- doors
	for _, i := range doors {
		w, h := 10, 13
		x := fx0 + i*AS + (AS-w)/2
		y := H - h
		frame := e.Hex(0x5a3a22)
		img.FillRect(x-1, y-1, w+2, h+1, frame)
		img.FillRect(x+1, y-2, w-2, 1, frame)
		dc := e.Hex(0x9a6034)
		for yy := 0; yy < h; yy++ {
			for xx := 0; xx < w; xx++ {
				if yy == 0 && (xx == 0 || xx == w-1) {
					continue
				}
				c := dc
				if xx%3 == 2 {
					c = e.Shade(dc, 0.78)
				}
				if xx == 0 {
					c = e.Lighten(dc, 0.15)
				}
				img.Set(x+xx, y+yy, c)
			}
		}
		img.HLine(x, x+w-1, y+3, e.Hex(0x3a3a44))
		img.HLine(x, x+w-1, y+h-4, e.Hex(0x3a3a44))
		img.Set(x+w-3, y+h/2+1, e.Hex(0xf0c848))
		// doorstep
		img.FillRect(x-1, H-1, w+2, 1, e.Hex(0xb8b0a4))
		ea.Doors = append(ea.Doors, [4]int{x, y - 1, w, h + 1})
		if st.Lanterns {
			for _, lx := range []int{x - 4, x + w + 2} {
				img.FillRect(lx, y+1, 2, 1, e.Hex(0x3a3a44))
				img.FillRect(lx, y+2, 2, 3, e.Hex(0xffe08a))
				img.Set(lx, y+5, e.Hex(0x3a3a44))
				ea.Lanterns = append(ea.Lanterns, [2]int{lx + 1, y + 3})
			}
		}
	}
	// hanging sign
	if st.Sign != 0 && len(doors) > 0 {
		d := doors[0]
		sx := fx0 + d*AS + AS + 1
		if d >= bw-1 {
			sx = fx0 + d*AS - 11
		}
		sy := H - 22
		img.HLine(sx-1, sx+9, sy-2, e.Hex(0x3a3a44))
		img.Set(sx+1, sy-1, e.Hex(0x3a3a44))
		img.Set(sx+7, sy-1, e.Hex(0x3a3a44))
		img.FillRect(sx, sy, 9, 7, e.Hex(0xc89a5e))
		img.RectLine(sx, sy, 9, 7, e.Hex(0x5a3a22))
		drawSignIconSmall(img, sx+4, sy+3, st.Sign)
	}

	// ---- roof: shingle rows, hip ends, ridge, eave
	paintRoofDS(img, ea, W, roofBottom, st, fx0, fx1, snow)

	// chimney
	if st.Chimney >= 0 {
		cx := fx0 + st.Chimney*AS + 5
		cy := 2
		cc := e.Hex(0xa89888)
		if st.Wall == 3 {
			cc = e.Hex(0xb06050)
		}
		for y := cy; y < cy+12; y++ {
			for x := cx; x < cx+6; x++ {
				c := cc
				if (y-cy)%3 == 0 || (x-cx+((y-cy)/3)%2*2)%4 == 0 {
					c = e.Shade(cc, 0.76)
				}
				if x == cx+5 {
					c = e.Shade(c, 0.72)
				}
				img.Set(x, y, c)
			}
		}
		img.FillRect(cx-1, cy-1, 8, 2, e.Shade(cc, 0.62))
		img.FillRect(cx+1, cy-1, 4, 1, e.Hex(0x1a1214))
		if snow {
			img.FillRect(cx-1, cy-2, 8, 1, e.Hex(0xf4f8ff))
		}
		ea.ChimneyX, ea.ChimneyY = cx+3, cy-2
	}
	if st.Tower {
		paintTowerDS(img, W, roofBottom, st, snow)
	}
	chibiOutline(img)
	return ea
}

func paintRoofDS(img *Img, ea *ExteriorArt, W, roofBottom int, st BStyle, fx0, fx1 int, snow bool) {
	rc := e.Hex(st.RoofC)
	ramp := [4]uint32{e.Shade(rc, 0.6), e.Shade(rc, 0.84), rc, e.Lighten(rc, 0.18)}
	hip := min(W/5, 14)
	top := 0
	// a hip roof seen from above: a narrow back slope, the ridge, then the
	// broad front slope facing the viewer
	ridge := max(4, roofBottom*3/10)
	for y := top; y < roofBottom; y++ {
		var t float64
		if y < ridge {
			t = float64(y-top) / float64(ridge-top)
		} else {
			t = float64(roofBottom-y) / float64(roofBottom-ridge)
		}
		inset := int(float64(hip) * t)
		for x := 0; x < W; x++ {
			var c uint32
			ry := roofBottom - y
			switch st.Roof {
			case 1: // thatch: soft straw bands
				n := e.Rnd01(x/2, y, st.Seed+1)
				c = ramp[2]
				if ry%5 == 0 {
					c = ramp[1]
				} else if n > 0.8 {
					c = ramp[3]
				} else if n < 0.12 {
					c = ramp[1]
				}
			default: // shingle (0) or slate (2)
				rowH, sw := 4, 6
				if st.Roof == 2 {
					rowH, sw = 3, 5
				}
				row := ry / rowH
				off := (row % 2) * (sw / 2)
				c = ramp[2]
				if ry%rowH == 0 {
					c = ramp[1]
				} else if ry%rowH == rowH-1 {
					c = ramp[3]
				}
				if (x+off)%sw == 0 && ry%rowH != rowH-1 {
					c = ramp[1]
				}
				if e.Rnd01((x+off)/sw, row, st.Seed) < 0.12 && ry%rowH != 0 {
					c = e.Shade(c, 0.92)
				}
			}
			if x < inset || x >= W-inset {
				// hip ends are turned away from the light (left a little brighter)
				c = e.Shade(c, 0.78)
				if x < inset {
					c = e.Lighten(c, 0.06)
				}
			} else if y < ridge {
				c = e.Shade(c, 0.8)
			}
			img.Set(x, y, c)
		}
		if inset > 0 {
			img.Set(inset, y, ramp[0])
			img.Set(W-inset-1, y, ramp[0])
		}
	}
	// ridge cap
	img.FillRect(hip, ridge-1, W-2*hip, 2, ramp[0])
	img.FillRect(hip, ridge+1, W-2*hip, 1, ramp[3])
	img.FillRect(0, top, W, 1, ramp[0])
	// eave: a bright lip and a shadow on the wall below
	img.FillRect(0, roofBottom-2, W, 1, ramp[3])
	img.FillRect(0, roofBottom-1, W, 1, ramp[0])
	img.FillRect(fx0, roofBottom, fx1-fx0, 1, e.WithAlpha(0x000000, 100))
	img.FillRect(fx0, roofBottom+1, fx1-fx0, 1, e.WithAlpha(0x000000, 50))
	// dormer windows on deep roofs
	if roofBottom > 56 && !st.Tower {
		dy := roofBottom - 26
		for x := fx0 + 10; x+12 < fx1-6; x += 26 {
			img.FillRect(x, dy+3, 10, 8, e.Hex(st.WallC))
			img.FillRect(x+2, dy+5, 6, 5, e.Hex(0x6aa4d8))
			img.Set(x+2, dy+5, e.Hex(0xe8f8ff))
			img.VLine(x+5, dy+5, dy+9, e.Hex(0xf0ece0))
			for i := 0; i < 5; i++ {
				img.FillRect(x-1+i, dy+3-i, 12-2*i, 1, ramp[2-i%2])
			}
			img.FillRect(x-1, dy+3, 12, 1, ramp[0])
		}
	}
	if snow {
		// snow lies on the roof, thinning toward the eave
		for y := top; y < roofBottom-2; y++ {
			for x := 0; x < W; x++ {
				if img.Pix[y*W+x]>>24 == 0 {
					continue
				}
				depth := float64(y-top) / float64(roofBottom-top)
				n := e.Rnd01(x/3, y/2, st.Seed+7)
				if depth < 0.75 || n > depth*1.1 {
					c := e.Hex(0xf2f6fc)
					if (y-top)%4 == 3 {
						c = e.Hex(0xd8e2f0)
					}
					img.Pix[y*W+x] = c
				}
			}
		}
		for x := 0; x < W; x += 2 {
			if e.Rnd01(x, 3, st.Seed) > 0.5 {
				img.Set(x, roofBottom-1, e.Hex(0xe8f0fa))
			}
		}
	}
}

func paintTowerDS(img *Img, W, roofBottom int, st BStyle, snow bool) {
	tx := W/2 - 8
	tcol := e.Hex(st.WallC)
	rc := e.Hex(st.RoofC)
	for y := 14; y < roofBottom-4; y++ {
		for x := tx; x < tx+16; x++ {
			c := tcol
			if (y%4 == 0) || (x+(y/4)%2*3)%6 == 0 {
				c = e.Shade(tcol, 0.82)
			}
			if x >= tx+13 {
				c = e.Shade(c, 0.78)
			}
			img.Set(x, y, c)
		}
	}
	// belfry opening with the bell
	img.FillRect(tx+4, 20, 8, 10, e.Hex(0x1a1214))
	img.FillRect(tx+5, 19, 6, 1, e.Hex(0x1a1214))
	bc := e.Hex(0xe0b048)
	img.FillRect(tx+6, 22, 4, 4, bc)
	img.FillRect(tx+5, 26, 6, 1, bc)
	img.Set(tx+6, 22, e.Lighten(bc, 0.3))
	// pointed spire
	for y := 0; y < 15; y++ {
		w := 2 + y*16/14
		for x := W/2 - w/2; x < W/2-w/2+w; x++ {
			c := rc
			if x >= W/2 {
				c = e.Shade(rc, 0.78)
			}
			if snow && y < 8 {
				c = e.Hex(0xf2f6fc)
			}
			img.Set(x, y, c)
		}
	}
	img.FillRect(W/2-1, 0, 2, 2, e.Hex(0xf0c848))
}

func drawSignIconSmall(img *Img, cx, cy, icon int) {
	d := e.Hex(0x3a2a22)
	switch icon {
	case SignMug:
		img.FillRect(cx-2, cy-1, 3, 3, e.Hex(0x9a7048))
		img.FillRect(cx-2, cy-2, 3, 1, cWhite)
		img.Set(cx+1, cy, e.Hex(0x9a7048))
	case SignAnvil:
		img.FillRect(cx-3, cy-1, 6, 2, d)
		img.FillRect(cx-1, cy+1, 2, 1, d)
	case SignBread:
		img.FillRect(cx-2, cy-1, 5, 3, e.Hex(0xc8883a))
		img.Set(cx-1, cy-1, e.Hex(0xf0c070))
	case SignBook:
		img.FillRect(cx-2, cy-2, 5, 4, e.Hex(0x2a4a8a))
		img.VLine(cx, cy-2, cy+1, e.Hex(0xf4f0e0))
	case SignCoin:
		img.FillRect(cx-1, cy-2, 3, 5, e.Hex(0xe8c040))
		img.FillRect(cx-2, cy-1, 5, 3, e.Hex(0xe8c040))
		img.Set(cx, cy, e.Hex(0xb88a20))
	case SignShield:
		img.FillRect(cx-2, cy-2, 5, 3, e.Hex(0x3c6eb8))
		img.FillRect(cx-1, cy+1, 3, 1, e.Hex(0x3c6eb8))
		img.Set(cx, cy+2, e.Hex(0x3c6eb8))
		img.VLine(cx, cy-2, cy+1, e.Hex(0xe8c848))
	case SignStar:
		img.VLine(cx, cy-2, cy+2, e.Hex(0xe8c848))
		img.HLine(cx-2, cx+2, cy, e.Hex(0xe8c848))
	case SignHerb:
		img.VLine(cx, cy-1, cy+2, e.Hex(0x3a8a3a))
		img.FillRect(cx-2, cy-2, 2, 2, e.Hex(0x5ab04a))
		img.FillRect(cx+1, cy-2, 2, 2, e.Hex(0x5ab04a))
	}
}

// PaintBackWallDS paints the inside face of a building's back wall (two
// tiles tall), seen when the roof fades away.
func PaintBackWallDS(bw int, st BStyle, windows []int) *Img {
	W := bw * AS
	H := 2 * AS
	img := e.NewImage(W, H)
	ic := e.Hex(st.InnerC)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			c := ic
			switch st.Inner {
			case 1: // wood panelling
				if x%5 == 0 {
					c = e.Shade(ic, 0.76)
				} else if e.Rnd01(x/5, y/8, st.Seed) < 0.3 {
					c = e.Shade(ic, 0.92)
				}
			case 2: // stone
				row := y / 4
				off := (row % 2) * 4
				if y%4 == 0 || (x+off)%8 == 0 {
					c = e.Shade(ic, 0.74)
				} else if e.Rnd01((x+off)/8, row, st.Seed) < 0.3 {
					c = e.Shade(ic, 0.9)
				}
			case 3: // brick, in a running bond
				row := y / 3
				off := (row % 2) * 4
				if y%3 == 2 || (x+off)%8 == 0 {
					c = e.Shade(ic, 0.7)
				} else if e.Rnd01((x+off)/8, row, st.Seed) < 0.35 {
					c = e.Shade(ic, 0.88)
				} else if y%3 == 0 {
					c = e.Mix(ic, 0xf0c0a0, 0.2)
				}
			case 4: // plaster between dark timbers: posts, a rail, braces
				tc := e.Hex(0x5a3a26)
				lx := x % 24
				switch {
				case lx < 2:
					c = tc // a post
					if lx == 0 {
						c = e.Mix(tc, 0x8a6040, 0.5)
					}
				case y >= 14 && y < 16:
					c = tc // the middle rail
				case y < 14 && (lx-2 == (13-y)*20/13 || lx-2 == (13-y)*20/13+1):
					c = tc // a brace
				case e.Rnd01(x/3, y/3, st.Seed) < 0.12:
					c = e.Shade(ic, 0.95) // the plaster's unevenness
				}
			default: // plaster with a panelled dado
				if y > H-11 {
					c = e.Hex(0x8a5c38)
					if x%6 == 0 {
						c = e.Shade(c, 0.76)
					}
					if y == H-11 {
						c = e.Hex(0xb08050)
					}
				}
			}
			img.Set(x, y, c)
		}
	}
	img.FillRect(0, 0, W, 3, e.Hex(0x3a2a22))
	img.FillRect(0, 3, W, 1, e.Shade(ic, 0.62))
	img.FillRect(0, H-2, W, 2, e.Shade(ic, 0.55))
	if st.Wall == 0 {
		for i := 1; i < bw; i += 3 {
			img.FillRect(i*AS-1, 4, 2, H-6, e.Hex(st.TrimC))
		}
	}
	for _, i := range windows {
		x := i*AS + 3
		y := 7
		img.FillRect(x-1, y-1, 11, 11, e.Hex(0x4a3020))
		for yy := 0; yy < 9; yy++ {
			for xx := 0; xx < 9; xx++ {
				img.Set(x+xx, y+yy, e.Mix(e.Hex(0xb0e0f8), e.Hex(0x7ab8e0), float64(yy)/9))
			}
		}
		img.VLine(x+4, y, y+8, e.Hex(0x4a3020))
		img.HLine(x, x+8, y+4, e.Hex(0x4a3020))
		img.FillRect(x-2, y+9, 13, 1, e.Hex(0x9a7048))
	}
	return img
}
