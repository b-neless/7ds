package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Pixel textures for the 3D scenery. Everything is painted at the same
// density as the 16px ground (one texel per two world units across, and
// one texel per kV units up a wall, so walls show one texel per screen
// pixel), with a shared palette so terrain, walls and roofs sit together.

var texCache = map[string]*Img{}

func cachedTex(key string, paint func() *Img) *Img {
	if t := texCache[key]; t != nil {
		return t
	}
	t := paint()
	texCache[key] = t
	return t
}

func shadeTex(c uint32, k float64) uint32 { return e.Shade(c, k) }

// rockFaceTex: an earthen cliff face in the warm ledge browns, with a dark
// rim line and a lit lip at the top of every face and soft strata below.
func rockFaceTex(under bool) *Img {
	pal := palSummer.Rock
	if CurrentGroundPal != nil {
		pal = CurrentGroundPal.Rock
	}
	key := "rockface" + itoa(int(pal[2]))
	if under {
		key = "rockface-u"
		pal = [4]uint32{0x2e2830, 0x4a4250, 0x5e5664, 0x7a7282}
	}
	return cachedTex(key, func() *Img {
		m := e.NewImage(32, 32)
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				c := e.Hex(pal[2])
				switch {
				case y == 0:
					c = e.Hex(pal[0])
				case y <= 2:
					c = e.Hex(pal[3])
				case y == 3:
					c = e.Hex(pal[1])
				default:
					band := (y - 4) / 7
					if (y-4)%7 == 6 {
						c = e.Hex(pal[1])
					} else if band%2 == 1 {
						c = e.Mix(e.Hex(pal[2]), e.Hex(pal[1]), 0.35)
					}
					// vertical runnels, softened
					if (x+band*3)%9 == 0 && e.Rnd01(x, band, 41) < 0.7 {
						c = e.Mix(c, e.Hex(pal[1]), 0.6)
					}
					if (x+band*3)%9 == 1 {
						c = e.Mix(c, e.Hex(pal[3]), 0.3)
					}
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// rockTopTex: the top of a ledge is grass like the ground around it
// (underground, dark stone).
func rockTopTex(under bool) *Img {
	gp := palSummer.Grass
	if CurrentGroundPal != nil {
		gp = CurrentGroundPal.Grass
	}
	key := "rocktop" + itoa(int(gp[2]))
	if under {
		key = "rocktop-u"
	}
	return cachedTex(key, func() *Img {
		m := e.NewImage(16, 16)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				var c uint32
				if under {
					c = e.Hex(0x5e5660)
					if e.Rnd01(x/2, y/2, 43) < 0.25 {
						c = e.Hex(0x4e4650)
					}
				} else {
					c = e.Hex(gp[2])
					if (x+y*5)%7 == 0 && y%4 == 1 {
						c = e.Hex(gp[1])
					} else if (x+y*5)%7 == 1 && y%4 == 0 {
						c = e.Hex(gp[3])
					}
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// bankTex: the earth face where land drops to water.
func bankTex() *Img {
	return cachedTex("bank", func() *Img {
		m := e.NewImage(16, 16)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				c := e.Hex(0x7a5a3a)
				if y < 3 {
					c = e.Hex(0x5a8a3a) // grass lip
					if y == 2 && e.Rnd01(x, 0, 45) < 0.5 {
						c = e.Hex(0x7a5a3a)
					}
				} else if e.Rnd01(x/2, y/2, 46) < 0.2 {
					c = e.Hex(0x6a4a30)
				} else if e.Rnd01(x, y, 47) < 0.08 {
					c = e.Hex(0x9a8a7a) // pebbles
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// waterTex: four frames of gently moving water; deep is darker and bluer.
func waterTex(deep bool, frame int) *Img {
	key := "water"
	if deep {
		key = "deep"
	}
	key += string(rune('0' + frame))
	return cachedTex(key, func() *Img {
		m := e.NewImage(32, 32)
		base := e.Hex(0x4a9ad8)
		dark := e.Hex(0x3a86c6)
		if deep {
			base, dark = e.Hex(0x3576be), e.Hex(0x2a64aa)
		}
		ph := float64(frame) / 4 * math.Pi * 2
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				v := math.Sin(float64(x)*0.39+math.Sin(float64(y)*0.2)*1.5+ph) + math.Sin(float64(y)*0.59-ph)
				c := base
				if v < -0.9 {
					c = dark
				}
				m.Set(x, y, c)
			}
		}
		// glints
		for i := 0; i < 6; i++ {
			gx := int(e.Rnd01(i, frame, 48)*28) + 2
			gy := int(e.Rnd01(i, frame, 49)*30) + 1
			ln := 2 + i%3
			for k := 0; k < ln; k++ {
				m.Set((gx+k)%32, gy, e.Hex(0xc8e8ff))
			}
		}
		return m
	})
}

// barkTex and the leaf textures for the 3D trees.
func barkTex(birch bool) *Img {
	key := "bark"
	if birch {
		key = "bark-b"
	}
	return cachedTex(key, func() *Img {
		m := e.NewImage(16, 16)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				c := e.Hex(0x6a4a30)
				if x%4 == 0 || e.Rnd01(x, y/3, 50) < 0.15 {
					c = e.Hex(0x4e3422)
				} else if x%4 == 2 {
					c = e.Hex(0x7a5a3c)
				}
				if birch {
					c = e.Hex(0xe8e4d8)
					if e.Rnd01(x/2, y, 51) < 0.12 || (y%5 == 0 && x%7 < 3) {
						c = e.Hex(0x3a3430)
					} else if x%4 == 3 {
						c = e.Hex(0xc8c4b8)
					}
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// leafRamp is the canopy palette by plant and season: dark, mid, light, highlight.
func leafRamp(plant, season int) [4]uint32 {
	switch plant {
	case plantPine:
		if season == 3 {
			return [4]uint32{0x1e4a3a, 0x2e6a4a, 0xd8e8f0, 0xffffff}
		}
		return [4]uint32{0x16402e, 0x245c40, 0x347a52, 0x4e9a62}
	case plantBirch:
		switch season {
		case 0:
			return [4]uint32{0x4a8a3a, 0x6aaa4a, 0x8ec85a, 0xb8e07a}
		case 2:
			return [4]uint32{0xa86a1a, 0xd09a2a, 0xf0c84a, 0xfff07a}
		case 3:
			return [4]uint32{0x6a5a4a, 0x8a7a6a, 0xd8e0e8, 0xffffff}
		}
		return [4]uint32{0x3a7a2a, 0x5a9a3a, 0x7aba4a, 0xa0d868}
	case plantApple:
		switch season {
		case 0:
			return [4]uint32{0x4a8a4a, 0xd88aa8, 0xf0b0c8, 0xfff0f8}
		case 2:
			return [4]uint32{0x6a6a2a, 0x8a8a3a, 0xc04a2a, 0xf06a3a}
		case 3:
			return [4]uint32{0x5a4a3a, 0x7a6a5a, 0xd8e0e8, 0xffffff}
		}
		return [4]uint32{0x2a6a2a, 0x3a8a3a, 0x5aaa4a, 0xd84a3a}
	case plantMaple:
		switch season {
		case 2:
			return [4]uint32{0x8a2a1a, 0xc04a20, 0xe87a30, 0xffb050}
		case 3:
			return [4]uint32{0x5a4a3a, 0x7a6a5a, 0xd8e0e8, 0xffffff}
		}
		return [4]uint32{0x2a5a2a, 0x3a7a32, 0x5a9a3e, 0x80c058}
	}
	switch season { // oak and bushes
	case 0:
		return [4]uint32{0x2e6a2e, 0x4a8a3a, 0x6aaa4a, 0x9ad068}
	case 2:
		return [4]uint32{0x6a4a1a, 0x9a6a20, 0xc89a30, 0xf0c050}
	case 3:
		return [4]uint32{0x4a3e34, 0x6a5a4c, 0xd8e0e8, 0xffffff}
	}
	return [4]uint32{0x1e5228, 0x2e6e32, 0x4a8e3e, 0x72b252}
}

// leafTex: clumps of leaves in four tones, edged with dark, with a ragged
// transparent fringe in the bottom rows for cut-out edges.
func leafTex(plant, season int) *Img {
	key := "leaf" + string(rune('a'+plant)) + string(rune('0'+season))
	return cachedTex(key, func() *Img {
		r := leafRamp(plant, season)
		m := e.NewImage(32, 32)
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				// clumps: a cell grid with round blobs, lit from the top-left
				cx, cy := (x/8)*8+4, (y/8)*8+4
				if (y/8)%2 == 1 {
					cx = ((x+4)/8)*8 + 0
				}
				dx, dy := float64(x-cx), float64(y-cy)
				d := math.Sqrt(dx*dx + dy*dy)
				c := e.Hex(r[1])
				switch {
				case d > 4.2:
					c = e.Hex(r[0])
				case dx+dy < -3:
					c = e.Hex(r[3])
				case dx+dy < 0:
					c = e.Hex(r[2])
				}
				if e.Rnd01(x, y, uint32(52+plant)) < 0.06 {
					c = e.Hex(r[0])
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// wallTex: the outer wall material of a building, for its sides.
func wallTex(st BStyle) *Img {
	key := "wall" + itoa(st.Wall) + itoa(int(st.WallC))
	return cachedTex(key, func() *Img {
		m := e.NewImage(16, 32)
		wc := e.Hex(st.WallC)
		tc := e.Hex(st.TrimC)
		for y := 0; y < 32; y++ {
			for x := 0; x < 16; x++ {
				c := wc
				switch st.Wall {
				case 0: // plaster with timber
					if x == 0 || x == 15 || y == 0 || y == 31 || (y == 15) {
						c = tc
					} else if e.Rnd01(x, y, st.Seed) > 0.95 {
						c = e.Shade(wc, 0.94)
					}
				case 1: // stone blocks
					row := y / 4
					off := (row % 2) * 4
					if y%4 == 0 || (x+off)%8 == 0 {
						c = e.Shade(wc, 0.74)
					} else if e.Rnd01((x+off)/8, row, st.Seed) < 0.3 {
						c = e.Shade(wc, 0.9)
					} else if y%4 == 1 {
						c = e.Lighten(wc, 0.08)
					}
				case 2: // planks
					if y%4 == 0 {
						c = e.Shade(wc, 0.72)
					} else if e.Rnd01(x/9, y/4, st.Seed) < 0.3 {
						c = e.Shade(wc, 0.9)
					}
				case 3: // brick
					row := y / 3
					off := (row % 2) * 3
					if y%3 == 0 || (x+off)%6 == 0 {
						c = e.Hex(0xd8ccb8)
					} else if e.Rnd01((x+off)/6, row, st.Seed) < 0.3 {
						c = e.Shade(wc, 0.88)
					}
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// innerWallTex: the inside face of a wall, by interior style.
func innerWallTex(st BStyle) *Img {
	key := "inner" + itoa(st.Inner) + itoa(int(st.InnerC))
	return cachedTex(key, func() *Img {
		m := e.NewImage(16, 64)
		ic := e.Hex(st.InnerC)
		for y := 0; y < 64; y++ {
			for x := 0; x < 16; x++ {
				c := ic
				switch st.Inner {
				case 1: // panelled wood
					if x%8 == 0 {
						c = e.Shade(ic, 0.7)
					} else if x%8 == 1 {
						c = e.Lighten(ic, 0.1)
					} else if e.Rnd01(x/8, y/5, 53) < 0.2 {
						c = e.Shade(ic, 0.92)
					}
				case 2: // dressed stone
					row := y / 5
					off := (row % 2) * 4
					if y%5 == 0 || (x+off)%8 == 0 {
						c = e.Shade(ic, 0.78)
					}
				case 3: // brick, in a running bond
					row := y / 3
					off := (row % 2) * 4
					if y%3 == 2 || (x+off)%8 == 0 {
						c = e.Shade(ic, 0.7)
					} else if e.Rnd01((x+off)/8, row, 55) < 0.35 {
						c = e.Shade(ic, 0.88)
					} else if y%3 == 0 {
						c = e.Mix(ic, 0xf0c0a0, 0.2)
					}
				case 4: // plaster between dark timbers: studs, a rail, a brace
					tc := e.Hex(0x5a3a26)
					switch {
					case x < 2:
						c = tc
						if x == 0 {
							c = e.Mix(tc, 0x8a6040, 0.5)
						}
					case y >= 30 && y < 32:
						c = tc
					case y < 30 && (x-2 == (29-y)*13/29 || x-2 == (29-y)*13/29+1):
						c = tc
					case e.Rnd01(x, y, 54) > 0.9:
						c = e.Shade(ic, 0.95)
					}
				default: // plaster over a skirting board
					if e.Rnd01(x, y, 54) > 0.96 {
						c = e.Shade(ic, 0.95)
					}
				}
				if y >= 59 {
					c = e.Hex(0x6a4a30) // skirting
					if y == 59 {
						c = e.Hex(0x8a6a48)
					}
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// roofTex: shingles, thatch or slate in the building's roof colour, with a
// light top edge on every course.
// roofTex paints bold handheld-style roofing: big readable shingles with a
// hard shadow under each course and a bright top edge, rather than fine
// noise that turns into a flat wall of colour from above.
func roofTex(st BStyle) *Img {
	key := "roof2" + itoa(st.Roof) + itoa(int(st.RoofC))
	return cachedTex(key, func() *Img {
		if img := roofOverride(st); img != nil {
			return img
		}
		rc := e.Hex(st.RoofC)
		dark := e.Shade(rc, 0.52)
		line := e.Shade(rc, 0.66)
		hi := e.Lighten(rc, 0.22)
		mid := e.Lighten(rc, 0.08)
		switch st.Roof {
		case 1: // thatch: thick rounded bundles in courses
			m := e.NewImage(32, 24)
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					row := y / 8
					ly := y % 8
					off := (row % 2) * 4
					lx := (x + off) % 8
					c := rc
					edge := 5.5 + 1.8*math.Sqrt(math.Max(0, 1-math.Pow((float64(lx)-3.5)/4, 2)))
					switch {
					case float64(ly) > edge:
						c = dark
					case float64(ly) > edge-1:
						c = line
					case ly == 0 || (ly == 1 && lx > 1 && lx < 6):
						c = hi
					case lx == 0:
						c = line
					case (x*3+y)%5 == 0:
						c = e.Shade(rc, 0.86)
					case lx == 1 || lx == 2:
						c = mid
					}
					m.Set(x, y, c)
				}
			}
			return m
		case 2: // slate: neat rectangular tiles
			m := e.NewImage(32, 30)
			for y := 0; y < 30; y++ {
				for x := 0; x < 32; x++ {
					row := y / 5
					ly := y % 5
					off := (row % 2) * 4
					lx := (x + off) % 8
					c := rc
					switch {
					case ly == 4:
						c = dark
					case lx == 0:
						c = line
					case ly == 0:
						c = hi
					case lx == 1:
						c = mid
					case lx >= 6 && ly >= 2:
						c = e.Shade(rc, 0.88)
					}
					m.Set(x, y, c)
				}
			}
			return m
		}
		// clay or wood shingles with round-bottomed ends
		m := e.NewImage(40, 36)
		for y := 0; y < 36; y++ {
			for x := 0; x < 40; x++ {
				row := y / 6
				ly := y % 6
				off := (row % 2) * 5
				lx := (x + off) % 10
				cx := (float64(lx) - 4.5) / 5
				edge := 3.2 + 2.2*math.Sqrt(math.Max(0, 1-cx*cx))
				c := rc
				switch {
				case float64(ly) > edge:
					c = dark
				case float64(ly) > edge-1:
					c = line
				case lx == 0 && ly < 4:
					c = line
				case ly == 0:
					c = hi
				case lx == 1 || (ly == 1 && lx < 6):
					c = mid
				case lx >= 7 && ly >= 2:
					c = e.Shade(rc, 0.88)
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// stoneTex: chimneys, foundations and well rims.
func stoneTex() *Img {
	return cachedTex("stone", func() *Img {
		m := e.NewImage(16, 16)
		base := e.Hex(0x9a8e80)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				row := y / 4
				off := (row % 2) * 4
				c := base
				if y%4 == 3 || (x+off)%8 == 7 {
					c = e.Shade(base, 0.66)
				} else if y%4 == 0 {
					c = e.Lighten(base, 0.1)
				} else if e.Rnd01((x+off)/8, row, 58) < 0.3 {
					c = e.Shade(base, 0.88)
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func plankTex() *Img {
	return cachedTex("plank", func() *Img {
		m := e.NewImage(16, 16)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				c := e.Hex(0x9a6a3c)
				if y%4 == 0 {
					c = e.Hex(0x5a3a22)
				} else if y%4 == 1 {
					c = e.Hex(0xb8844e)
				} else if e.Rnd01(x/5, y/4, 59) < 0.2 {
					c = e.Hex(0x8a5a32)
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// snowify whitens the top rows of a texture for winter roofs and ledges.
func snowTex(src *Img, key string) *Img {
	return cachedTex("snow-"+key, func() *Img {
		m := e.NewImage(src.W, src.H)
		copy(m.Pix, src.Pix)
		for y := 0; y < m.H; y++ {
			for x := 0; x < m.W; x++ {
				if e.Rnd01(x, y, 60) < 0.78 {
					v := 0xe8eef6
					if e.Rnd01(x/3, y/2, 61) < 0.3 {
						v = 0xc8d4e4
					}
					m.Set(x, y, e.Hex(uint32(v)))
				}
			}
		}
		return m
	})
}

// glintTex: sparse moving highlights laid over painted water.
func glintTex(frame int) *Img {
	return cachedTex("glint"+string(rune('0'+frame)), func() *Img {
		m := e.NewImage(32, 32)
		for i := 0; i < 7; i++ {
			gx := int(e.Rnd01(i, 0, 48)*28) + 2
			gy := int(e.Rnd01(i, 1, 49)*30) + 1
			ph := (frame + i) % 4
			ln := []int{0, 2, 3, 2}[ph]
			for k := 0; k < ln; k++ {
				m.Set((gx+k+frame)%32, gy, e.Hex(0xe0f4ff))
			}
			if ph == 2 {
				m.Set((gx+1+frame)%32, (gy+1)%32, e.Hex(0x9ad0f4))
			}
		}
		return m
	})
}
