// Package engine holds the platform-independent core: a software
// framebuffer with pixel-art drawing primitives, a bitmap font, input
// state, deterministic random numbers and noise, and an audio mixer.
package engine

import "math"

// Image is a 32-bit ARGB raster (0xAARRGGBB). The same layout is used for
// sprites and for the framebuffer, which the Windows layer blits directly.
type Image struct {
	W, H int
	Pix  []uint32
}

func NewImage(w, h int) *Image {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return &Image{W: w, H: h, Pix: make([]uint32, w*h)}
}

func RGB(r, g, b uint8) uint32 { return 0xFF000000 | uint32(r)<<16 | uint32(g)<<8 | uint32(b) }

// Hex turns 0xRRGGBB into an opaque colour.
func Hex(h uint32) uint32 { return 0xFF000000 | (h & 0xFFFFFF) }

func Alpha(c uint32) uint32 { return c >> 24 }

func WithAlpha(c uint32, a uint8) uint32 { return c&0xFFFFFF | uint32(a)<<24 }

func clamp255(v float64) uint32 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint32(v)
}

// Shade multiplies the RGB channels by f, keeping alpha.
func Shade(c uint32, f float64) uint32 {
	r := clamp255(float64(c>>16&255) * f)
	g := clamp255(float64(c>>8&255) * f)
	b := clamp255(float64(c&255) * f)
	return c&0xFF000000 | r<<16 | g<<8 | b
}

// Mix linearly interpolates between two colours (t=0 → a).
func Mix(a, b uint32, t float64) uint32 {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	ar, ag, ab, aa := float64(a>>16&255), float64(a>>8&255), float64(a&255), float64(a>>24)
	br, bg, bb, ba := float64(b>>16&255), float64(b>>8&255), float64(b&255), float64(b>>24)
	return clamp255(aa+(ba-aa)*t)<<24 | clamp255(ar+(br-ar)*t)<<16 | clamp255(ag+(bg-ag)*t)<<8 | clamp255(ab+(bb-ab)*t)
}

// Lighten moves a colour towards white.
func Lighten(c uint32, t float64) uint32 { return Mix(c, c|0xFFFFFF, t) }

// Darken moves a colour towards a cool dark tone (better than pure black for pixel art).
func Darken(c uint32, t float64) uint32 { return Mix(c, c&0xFF000000|0x1a1424, t) }

// Over composites src over dst.
func Over(dst, src uint32) uint32 {
	a := src >> 24
	if a == 255 {
		return src
	}
	if a == 0 {
		return dst
	}
	da := dst >> 24
	if da == 0 {
		return src
	}
	ia := 255 - a
	r := ((src>>16&255)*a + (dst>>16&255)*ia) / 255
	g := ((src>>8&255)*a + (dst>>8&255)*ia) / 255
	b := ((src&255)*a + (dst&255)*ia) / 255
	oa := da
	if a > oa {
		oa = a
	}
	return oa<<24 | r<<16 | g<<8 | b
}

func (m *Image) In(x, y int) bool { return x >= 0 && y >= 0 && x < m.W && y < m.H }

func (m *Image) At(x, y int) uint32 {
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return 0
	}
	return m.Pix[y*m.W+x]
}

func (m *Image) Set(x, y int, c uint32) {
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return
	}
	m.Pix[y*m.W+x] = c
}

// Blend draws c over the pixel at x,y.
func (m *Image) Blend(x, y int, c uint32) {
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return
	}
	i := y*m.W + x
	m.Pix[i] = Over(m.Pix[i], c)
}

func (m *Image) Clear(c uint32) {
	for i := range m.Pix {
		m.Pix[i] = c
	}
}

func (m *Image) Clone() *Image {
	n := NewImage(m.W, m.H)
	copy(n.Pix, m.Pix)
	return n
}

func (m *Image) FillRect(x, y, w, h int, c uint32) {
	x0, y0, x1, y1 := max(x, 0), max(y, 0), min(x+w, m.W), min(y+h, m.H)
	for yy := y0; yy < y1; yy++ {
		row := m.Pix[yy*m.W:]
		for xx := x0; xx < x1; xx++ {
			row[xx] = c
		}
	}
}

// BlendRect blends colour c (using its own alpha) over a rectangle.
func (m *Image) BlendRect(x, y, w, h int, c uint32) {
	x0, y0, x1, y1 := max(x, 0), max(y, 0), min(x+w, m.W), min(y+h, m.H)
	for yy := y0; yy < y1; yy++ {
		row := m.Pix[yy*m.W:]
		for xx := x0; xx < x1; xx++ {
			row[xx] = Over(row[xx], c)
		}
	}
}

func (m *Image) RectLine(x, y, w, h int, c uint32) {
	m.HLine(x, x+w-1, y, c)
	m.HLine(x, x+w-1, y+h-1, c)
	m.VLine(x, y, y+h-1, c)
	m.VLine(x+w-1, y, y+h-1, c)
}

func (m *Image) HLine(x0, x1, y int, c uint32) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	for x := x0; x <= x1; x++ {
		m.Blend(x, y, c)
	}
}

func (m *Image) VLine(x, y0, y1 int, c uint32) {
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	for y := y0; y <= y1; y++ {
		m.Blend(x, y, c)
	}
}

// Line draws a Bresenham line.
func (m *Image) Line(x0, y0, x1, y1 int, c uint32) {
	dx, dy := absi(x1-x0), -absi(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		m.Blend(x0, y0, c)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// ThickLine draws a line with a square brush of the given size.
func (m *Image) ThickLine(x0, y0, x1, y1, size int, c uint32) {
	dx, dy := absi(x1-x0), -absi(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	off := size / 2
	for {
		m.FillRect(x0-off, y0-off, size, size, c)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// FillEllipse fills an axis-aligned ellipse inside the given box.
func (m *Image) FillEllipse(x, y, w, h int, c uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	cx, cy := float64(x)+float64(w)/2, float64(y)+float64(h)/2
	rx, ry := float64(w)/2, float64(h)/2
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			dx := (float64(xx) + 0.5 - cx) / rx
			dy := (float64(yy) + 0.5 - cy) / ry
			if dx*dx+dy*dy <= 1.0 {
				m.Blend(xx, yy, c)
			}
		}
	}
}

func (m *Image) FillCircle(cx, cy, r int, c uint32) {
	m.FillEllipse(cx-r, cy-r, 2*r+1, 2*r+1, c)
}

// DrawOpt controls sprite drawing.
type DrawOpt struct {
	FlipX  bool
	FlipY  bool
	Alpha  uint8  // 0 means fully opaque (255)
	Flash  uint8  // amount of white overlay
	Tint   uint32 // multiply colour (0 = none)
	Solid  uint32 // if non-zero, draw as a silhouette of this colour
	Ignore bool
}

// Draw blits src with alpha blending at x,y.
func (m *Image) Draw(src *Image, x, y int) {
	if src == nil {
		return
	}
	x0, y0 := max(0, -x), max(0, -y)
	x1, y1 := min(src.W, m.W-x), min(src.H, m.H-y)
	for sy := y0; sy < y1; sy++ {
		srow := src.Pix[sy*src.W:]
		base := (sy+y)*m.W + x
		for sx := x0; sx < x1; sx++ {
			c := srow[sx]
			a := c >> 24
			if a == 0 {
				continue
			}
			if a == 255 {
				m.Pix[base+sx] = c
			} else {
				m.Pix[base+sx] = Over(m.Pix[base+sx], c)
			}
		}
	}
}

// DrawEx blits src with flipping, alpha, flash and tint options.
func (m *Image) DrawEx(src *Image, x, y int, o DrawOpt) {
	if src == nil {
		return
	}
	if !o.FlipX && !o.FlipY && o.Alpha == 0 && o.Flash == 0 && o.Tint == 0 && o.Solid == 0 {
		m.Draw(src, x, y)
		return
	}
	ga := uint32(255)
	if o.Alpha != 0 {
		ga = uint32(o.Alpha)
	}
	tr, tg, tb := uint32(255), uint32(255), uint32(255)
	if o.Tint != 0 {
		tr, tg, tb = o.Tint>>16&255, o.Tint>>8&255, o.Tint&255
	}
	x0, y0 := max(0, -x), max(0, -y)
	x1, y1 := min(src.W, m.W-x), min(src.H, m.H-y)
	for dy := y0; dy < y1; dy++ {
		sy := dy
		if o.FlipY {
			sy = src.H - 1 - dy
		}
		for dx := x0; dx < x1; dx++ {
			sx := dx
			if o.FlipX {
				sx = src.W - 1 - dx
			}
			c := src.Pix[sy*src.W+sx]
			a := c >> 24
			if a == 0 {
				continue
			}
			if o.Solid != 0 {
				c = o.Solid&0xFFFFFF | a<<24
			} else {
				r, g, b := c>>16&255, c>>8&255, c&255
				if o.Tint != 0 {
					r, g, b = r*tr/255, g*tg/255, b*tb/255
				}
				if o.Flash != 0 {
					f := uint32(o.Flash)
					r = r + (255-r)*f/255
					g = g + (255-g)*f/255
					b = b + (255-b)*f/255
				}
				c = a<<24 | r<<16 | g<<8 | b
			}
			a = a * ga / 255
			c = c&0xFFFFFF | a<<24
			i := (dy+y)*m.W + dx + x
			m.Pix[i] = Over(m.Pix[i], c)
		}
	}
}

// DrawRegion blits a sub-rectangle of src.
func (m *Image) DrawRegion(src *Image, sx, sy, sw, sh, dx, dy int) {
	for y := 0; y < sh; y++ {
		yy := dy + y
		syy := sy + y
		if yy < 0 || yy >= m.H || syy < 0 || syy >= src.H {
			continue
		}
		for x := 0; x < sw; x++ {
			xx := dx + x
			sxx := sx + x
			if xx < 0 || xx >= m.W || sxx < 0 || sxx >= src.W {
				continue
			}
			c := src.Pix[syy*src.W+sxx]
			if c>>24 == 255 {
				m.Pix[yy*m.W+xx] = c
			} else if c>>24 != 0 {
				m.Pix[yy*m.W+xx] = Over(m.Pix[yy*m.W+xx], c)
			}
		}
	}
}

// CopyRegion copies (no blending) a sub-rectangle; pixels outside src become fill.
func (m *Image) CopyRegion(src *Image, sx, sy, dx, dy, w, h int, fill uint32) {
	for y := 0; y < h; y++ {
		yy := dy + y
		if yy < 0 || yy >= m.H {
			continue
		}
		syy := sy + y
		drow := m.Pix[yy*m.W:]
		if syy < 0 || syy >= src.H {
			for x := 0; x < w; x++ {
				if xx := dx + x; xx >= 0 && xx < m.W {
					drow[xx] = fill
				}
			}
			continue
		}
		srow := src.Pix[syy*src.W:]
		for x := 0; x < w; x++ {
			xx := dx + x
			if xx < 0 || xx >= m.W {
				continue
			}
			sxx := sx + x
			if sxx < 0 || sxx >= src.W {
				drow[xx] = fill
			} else {
				drow[xx] = srow[sxx]
			}
		}
	}
}

// DrawScaled draws src scaled by an integer factor.
func (m *Image) DrawScaled(src *Image, x, y, s int) {
	if s <= 1 {
		m.Draw(src, x, y)
		return
	}
	for sy := 0; sy < src.H; sy++ {
		for sx := 0; sx < src.W; sx++ {
			c := src.Pix[sy*src.W+sx]
			if c>>24 == 0 {
				continue
			}
			m.BlendRect(x+sx*s, y+sy*s, s, s, c)
		}
	}
}

// ScaleInto resamples a region of src (nearest neighbour) to fill dst.
func ScaleInto(dst, src *Image, sx, sy, sw, sh float64) {
	if sw <= 0 || sh <= 0 {
		return
	}
	stepX, stepY := sw/float64(dst.W), sh/float64(dst.H)
	for y := 0; y < dst.H; y++ {
		syi := int(math.Floor(sy + (float64(y)+0.5)*stepY))
		if syi < 0 {
			syi = 0
		}
		if syi >= src.H {
			syi = src.H - 1
		}
		srow := src.Pix[syi*src.W:]
		drow := dst.Pix[y*dst.W:]
		for x := 0; x < dst.W; x++ {
			sxi := int(math.Floor(sx + (float64(x)+0.5)*stepX))
			if sxi < 0 {
				sxi = 0
			}
			if sxi >= src.W {
				sxi = src.W - 1
			}
			drow[x] = srow[sxi]
		}
	}
}

// Outline adds a 1px outline (4-neighbourhood) around opaque pixels.
// If col is 0 each outline pixel uses a darkened version of its neighbour.
func (m *Image) Outline(col uint32) {
	out := make([]uint32, len(m.Pix))
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			i := y*m.W + x
			if m.Pix[i]>>24 > 40 {
				continue
			}
			var n uint32
			if x > 0 && m.Pix[i-1]>>24 > 128 {
				n = m.Pix[i-1]
			} else if x < m.W-1 && m.Pix[i+1]>>24 > 128 {
				n = m.Pix[i+1]
			} else if y > 0 && m.Pix[i-m.W]>>24 > 128 {
				n = m.Pix[i-m.W]
			} else if y < m.H-1 && m.Pix[i+m.W]>>24 > 128 {
				n = m.Pix[i+m.W]
			}
			if n != 0 {
				if col != 0 {
					out[i] = col
				} else {
					out[i] = Darken(n|0xFF000000, 0.72)
				}
			}
		}
	}
	for i, c := range out {
		if c != 0 {
			m.Pix[i] = c
		}
	}
}

// Bounds returns the tight bounding box of non-transparent pixels.
func (m *Image) Bounds() (x0, y0, x1, y1 int) {
	x0, y0, x1, y1 = m.W, m.H, -1, -1
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if m.Pix[y*m.W+x]>>24 != 0 {
				x0, y0 = min(x0, x), min(y0, y)
				x1, y1 = max(x1, x), max(y1, y)
			}
		}
	}
	return
}

// Sub copies a rectangle into a new image.
func (m *Image) Sub(x, y, w, h int) *Image {
	n := NewImage(w, h)
	n.CopyRegion(m, x, y, 0, 0, w, h, 0)
	return n
}

// FlippedX returns a horizontally mirrored copy.
func (m *Image) FlippedX() *Image {
	n := NewImage(m.W, m.H)
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			n.Pix[y*m.W+x] = m.Pix[y*m.W+m.W-1-x]
		}
	}
	return n
}

func absi(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
