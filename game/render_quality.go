package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Render quality (CAMERA §1-5). The world used to be drawn at 320x180 and
// every pixel doubled to the 640x360 screen, texels sampled nearest-
// neighbour: as the camera moved by fractions of a pixel, texel edges
// jumped whole pixels (two screen pixels, six on a 1080p display) at
// different moments in different places, so floorboards and brickwork
// seemed to crawl, and characters and their shadows moved in whole-pixel
// hops against ground that slid smoothly under them.
//
// Now the world is rasterised at a multiple of its own resolution (the
// art stays the same size: each art pixel simply covers more of the
// screen's pixels), from unrounded camera and object positions, with
// texel and sprite edges anti-aliased over one physical pixel. The
// options, from fastest:
//
//	1  320x180, nearest texels: the classic look and cost
//	2  640x360, the screen's own resolution: four times the precision
//	3  960x540, averaged down to the screen
//	4  1280x720, averaged down 2x2 to the screen (supersampled)
//
// Texels stay exactly as painted inside; only where one meets the next
// does a pixel mix them, by how much of it each covers.

// worldResNames: as the settings menu shows them.
var worldResNames = map[int]string{1: "Classic 320x180", 2: "Sharp 640x360", 3: "Fine 960x540", 4: "Finest 1280x720"}

// defaultWorldRes: what a new installation draws at.
const defaultWorldRes = 2

// worldK: physical pixels per art pixel in the world view.
func (g *Game) worldK() int {
	k := defaultWorldRes
	if g.Set != nil && g.Set.WorldResSet {
		k = g.Set.WorldRes
	}
	if k < 1 || k > 8 {
		k = defaultWorldRes // (the menu offers 1 to 4; up to 8 for measuring)
	}
	return k
}

// smoothTexels: anti-aliased texel edges (not at the classic resolution,
// which keeps its hard nearest-neighbour pixels).
func (g *Game) smoothTexels() bool {
	return g.worldK() > 1 && (g.Set == nil || !g.Set.HardTexels)
}

// presentWorld puts the world view into the 640x360 frame: doubled (k=1),
// copied (k=2), or averaged down (k=3, k=4).
func presentWorld(fb, view *Img, k int) {
	switch {
	case view.W == ScreenW && view.H == ScreenH:
		copy(fb.Pix, view.Pix)
	case view.W*2 == ScreenW && view.H*2 == ScreenH:
		for y := 0; y < ScreenH; y++ {
			src := view.Pix[(y/2)*view.W : (y/2)*view.W+view.W]
			dst := fb.Pix[y*ScreenW : y*ScreenW+ScreenW]
			for x := range dst {
				dst[x] = src[x>>1]
			}
		}
	default:
		downsample(fb, view)
	}
}

// downsample: each frame pixel is the area-weighted average of the view
// pixels it covers (exact box filter for 2:1, area weights for 3:2).
func downsample(fb, view *Img) {
	sx := float64(view.W) / float64(fb.W)
	sy := float64(view.H) / float64(fb.H)
	if sx == 2 && sy == 2 {
		for y := 0; y < fb.H; y++ {
			r0 := view.Pix[(2*y)*view.W:]
			r1 := view.Pix[(2*y+1)*view.W:]
			dst := fb.Pix[y*fb.W : (y+1)*fb.W]
			for x := range dst {
				a, b, c, d := r0[2*x], r0[2*x+1], r1[2*x], r1[2*x+1]
				r := (a>>16&255 + b>>16&255 + c>>16&255 + d>>16&255 + 2) >> 2
				gg := (a>>8&255 + b>>8&255 + c>>8&255 + d>>8&255 + 2) >> 2
				bb := (a&255 + b&255 + c&255 + d&255 + 2) >> 2
				dst[x] = 0xff000000 | r<<16 | gg<<8 | bb
			}
		}
		return
	}
	for y := 0; y < fb.H; y++ {
		y0, y1 := float64(y)*sy, float64(y+1)*sy
		for x := 0; x < fb.W; x++ {
			x0, x1 := float64(x)*sx, float64(x+1)*sx
			var r, gg, bb, wsum float64
			for j := int(y0); j < view.H && float64(j) < y1; j++ {
				wy := min(y1, float64(j+1)) - max(y0, float64(j))
				for i := int(x0); i < view.W && float64(i) < x1; i++ {
					wx := min(x1, float64(i+1)) - max(x0, float64(i))
					w := wx * wy
					c := view.Pix[j*view.W+i]
					r += float64(c>>16&255) * w
					gg += float64(c>>8&255) * w
					bb += float64(c&255) * w
					wsum += w
				}
			}
			if wsum > 0 {
				fb.Pix[y*fb.W+x] = 0xff000000 | uint32(r/wsum+0.5)<<16 | uint32(gg/wsum+0.5)<<8 | uint32(bb/wsum+0.5)
			}
		}
	}
}

// drawWeather3D: rain, snow and fog are drawn at the art's resolution
// into a layer of their own and laid over the world (their streaks and
// flakes are pixel art like everything else).
func (g *Game) drawWeather3D(s *scene3, m *Map) {
	r := s.r
	if r.K == 1 {
		g.drawWeather(r.View(), m)
		return
	}
	R := g.R
	if R.wlayer == nil || R.wlayer.W != r.LW || R.wlayer.H != r.LH {
		R.wlayer = e.NewImage(r.LW, r.LH)
	}
	ov := R.wlayer
	for i := range ov.Pix {
		ov.Pix[i] = 0
	}
	if !g.drawWeather(ov, m) {
		return // clear: nothing drawn
	}
	view := r.View()
	k := r.K
	for y := 0; y < ov.H; y++ {
		src := ov.Pix[y*ov.W : (y+1)*ov.W]
		for x, c := range src {
			a := c >> 24
			if a == 0 {
				continue
			}
			ia := 255 - a
			cr, cg, cb := (c>>16&255)*a, (c>>8&255)*a, (c&255)*a
			for yy := y * k; yy < y*k+k; yy++ {
				row := view.Pix[yy*view.W+x*k : yy*view.W+x*k+k]
				for i, d := range row {
					row[i] = 0xff000000 | div255(cr+(d>>16&255)*ia)<<16 | div255(cg+(d>>8&255)*ia)<<8 | div255(cb+(d&255)*ia)
				}
			}
		}
	}
}

// div255: v/255, rounded, for v up to 255*255.
func div255(v uint32) uint32 { return (v + 128 + (v+128)>>8) >> 8 }
