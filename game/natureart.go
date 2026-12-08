package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The wild's standing things at the one scale (FIXES §29): boulders, ore
// veins, cave rock and stumps drawn at their true size, a pixel to a
// pixel, in flat bands of their own ramp lit from the top left (no
// dithered gradient), outlined in their own darkest colour.

// paintRockN: a boulder: two lumps run together, lit from the top left, a
// crack or two, moss on the top in the open, flecks of ore in a vein.
func paintRockN(seed uint32, ore uint32, cave bool) *Img {
	m := e.NewImage(16, 13)
	base := uint32(0x9a948c)
	if cave {
		base = 0x6e645c
	}
	rp := hueRamp(base)
	r := e.NewRand(uint64(seed) + 11)
	type lump struct{ cx, cy, rx, ry float64 }
	ls := []lump{
		{8, 8, 6.8, 4.6},
		{5.5 + r.Float()*4, 5.2 + r.Float()*0.8, 3.6 + r.Float(), 3.2},
	}
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			best, bl := -1.0, -9.0
			for _, l := range ls {
				dx, dy := (float64(x)+0.5-l.cx)/l.rx, (float64(y)+0.5-l.cy)/l.ry
				d := dx*dx + dy*dy
				if d > 1 {
					continue
				}
				lt := -(dx*0.62 + dy*0.78) * math.Sqrt(1-d*0.5)
				if l.cy < ls[0].cy {
					lt += 0.12 // the upper lump catches more of the light
				}
				if lt > bl {
					best, bl = d, lt
				}
			}
			if best < 0 {
				continue
			}
			c := rp[rBase]
			switch {
			case bl > 0.5:
				c = rp[rHi]
			case bl > 0.18:
				c = rp[rLight]
			case bl < -0.42:
				c = rp[rDark]
			case bl < -0.08:
				c = rp[rShade]
			}
			m.Set(x, y, c)
		}
	}
	// a crack, down from the top
	x := 6 + r.Intn(5)
	for y := 4; y < 9; y++ {
		if m.At(x, y)>>24 != 0 {
			m.Set(x, y, rp[rDark])
		}
		if r.Chance(0.4) {
			x++
		}
	}
	switch {
	case ore != 0:
		oc := e.Hex(ore)
		for i := 0; i < 6; i++ {
			fx, fy := 3+r.Intn(10), 4+r.Intn(6)
			if m.At(fx, fy)>>24 != 0 && m.At(fx+1, fy)>>24 != 0 {
				m.Set(fx, fy, oc)
				m.Set(fx+1, fy, e.Lighten(oc, 0.35))
			}
		}
	case !cave:
		moss := hueRamp(0x5a9a46)
		for x := 2; x < 14; x++ {
			for y := 0; y < m.H; y++ {
				if m.At(x, y)>>24 != 0 {
					if e.Rnd01(x, 0, seed) > 0.55 {
						m.Set(x, y, moss[rBase])
						if e.Rnd01(x, 1, seed) > 0.6 && m.At(x, y+1)>>24 != 0 {
							m.Set(x, y+1, moss[rShade])
						}
					}
					break
				}
			}
		}
	}
	outlineOpaque(m, rp[rOut])
	return m
}

// paintStumpN: a felled tree's stump: its cut top with the rings, the bark
// round its sides, a root or two.
func paintStumpN() *Img {
	m := e.NewImage(12, 9)
	bark := hueRamp(0x6e4a30)
	cut := hueRamp(0xc89a68)
	// the sides, in bark, a root each side
	m.FillRect(2, 3, 8, 5, bark[rBase])
	m.FillRect(7, 3, 3, 5, bark[rShade])
	m.VLine(2, 3, 7, bark[rLight])
	m.FillRect(0, 7, 3, 1, bark[rShade])
	m.FillRect(9, 7, 3, 1, bark[rDark])
	for _, x := range []int{4, 6, 8} {
		m.VLine(x, 4, 7, bark[rDark]) // the bark's furrows
	}
	// the cut top, an oval, its rings
	for y := 1; y <= 4; y++ {
		for x := 2; x <= 9; x++ {
			dx, dy := (float64(x)+0.5-6)/4, (float64(y)+0.5-2.6)/1.9
			if dx*dx+dy*dy <= 1 {
				m.Set(x, y, cut[rBase])
			}
		}
	}
	m.HLine(4, 7, 2, cut[rLight])
	m.HLine(4, 7, 3, cut[rShade])
	m.Set(5, 2, cut[rShade])
	m.Set(6, 3, cut[rDark]) // the heart
	outlineOpaque(m, bark[rOut])
	return m
}

// oreColour: a vein's colour, by what it gives.
func oreColour(o *Object) uint32 {
	for id := range o.Items {
		switch id {
		case ICopperOre:
			return 0x4ab08a
		case IIronOre:
			return 0xc07a4a
		case ICrystal:
			return 0x8ad0ff
		}
	}
	return 0xc07a4a
}

// natureArt: a wild thing's own picture (nil: keeps its own).
func (w *World) natureArt(o *Object, seed uint32) *Art {
	switch o.Kind {
	case ORock, ORockWall:
		cave := o.Map != nil && (o.Map.Under || o.Map.Indoor)
		s := uint32(o.TX*3+o.TY*7) % 16
		return furnCached(fmt.Sprint("rock", cave, s), func() *Art { return nativeArt(8, 12, paintRockN(s, 0, cave)) })
	case OOre:
		s := uint32(o.TX*17+o.TY) % 8
		c := oreColour(o)
		return furnCached(fmt.Sprint("ore", c, s), func() *Art { return nativeArt(8, 12, paintRockN(s, c, true)) })
	case OStump:
		return furnCached("stump", func() *Art { return nativeArt(6, 8, paintStumpN()) })
	}
	return nil
}

// paintFlowersN: a clump of flowers at their true size: stems and leaves,
// heads of the colour with a bright eye, a few white among them; the
// second frame nods the heads in the breeze.
func paintFlowersN(col uint32, seed uint32, frame int) *Img {
	m := e.NewImage(12, 9)
	r := e.NewRand(uint64(seed))
	stem := hueRamp(0x3a8a3a)
	c := e.Hex(col)
	for i := 0; i < 5; i++ {
		x, y := 1+r.Intn(10), 2+r.Intn(4)
		sx := 0
		if frame == 1 && i%2 == 0 {
			sx = 1
		}
		m.VLine(x, y+1, 8, stem[rBase])
		if i%2 == 1 {
			m.Set(x+1, y+4, stem[rLight]) // a leaf
		}
		hc := c
		if i%3 == 2 {
			hc = e.Hex(0xf4f0e0)
		}
		m.Set(x+sx, y-1, hc)
		m.Set(x-1+sx, y, hc)
		m.Set(x+1+sx, y, e.Shade(hc, 0.82))
		m.Set(x+sx, y+1, e.Shade(hc, 0.82))
		m.Set(x+sx, y, e.Hex(0xf0d040)) // the eye
	}
	return m
}

// flowerArt: a clump of flowers, native, two frames.
func flowerArt(col uint32, seed uint32) *Art {
	return nativeArt(6, 8, paintFlowersN(col, seed, 0), paintFlowersN(col, seed, 1))
}

// paintBannerN: a banner on its pole at the true size, its cloth waving,
// the badge on it in gold, outlined in the cloth's own darkest colour.
func paintBannerN(col uint32, frame int) *Img {
	m := e.NewImage(14, 34)
	pole := woodDark
	m.FillRect(1, 1, 2, 33, pole[rBase])
	m.VLine(1, 1, 33, pole[rLight])
	m.Set(1, 0, e.Hex(0xe0c040))
	m.Set(2, 0, e.Hex(0xb8962a))
	cr := hueRamp(col)
	for y := 0; y < 13; y++ {
		for x := 0; x < 9; x++ {
			wave := int(math.Round(math.Sin(float64(x)*0.9+float64(frame)*1.6) * 0.8))
			yy := 3 + y + wave*x/8
			cc := cr[rBase]
			switch {
			case x >= 7 || y >= 11:
				cc = cr[rShade]
			case x <= 1:
				cc = cr[rLight]
			}
			if (x-4)*(x-4)+(y-5)*(y-5) < 5 {
				cc = e.Hex(0xe8c848) // the badge
			}
			m.Set(3+x, yy, cc)
		}
	}
	outlineOpaque(m, cr[rOut])
	return m
}

// bannerArt: a banner, native, four frames of its waving.
func bannerArt(col uint32) *Art {
	return nativeArt(2, 33, paintBannerN(col, 0), paintBannerN(col, 1), paintBannerN(col, 2), paintBannerN(col, 3))
}
