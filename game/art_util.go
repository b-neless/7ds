package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Screen and tile metrics. The game renders at 640x360 and the platform
// scales by an integer factor (2x = 720p, 3x = 1080p, 4x = 1440p, 6x = 4K).
const (
	ScreenW = 640
	ScreenH = 360
	TS      = 32
)

type Img = e.Image

var (
	cOutline = e.Hex(0x221a26)
	cWhite   = e.Hex(0xffffff)
	cBlack   = e.Hex(0x000000)
	cShadow  = uint32(0x50000000)
)

// shadedRect fills a rect with base and adds a light left/top and dark
// right/bottom edge, the basic "volume" for pixel-art parts.
func shadedRect(m *Img, x, y, w, h int, base uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	m.FillRect(x, y, w, h, base)
	if w >= 3 {
		m.FillRect(x+w-1, y, 1, h, e.Shade(base, 0.78))
		m.FillRect(x, y, 1, h, e.Lighten(base, 0.12))
	}
	if h >= 3 {
		m.FillRect(x, y+h-1, w, 1, e.Shade(base, 0.82))
	}
}

// noiseRect fills a rect with per-pixel variation of base.
func noiseRect(m *Img, x, y, w, h int, base uint32, amt float64, seed uint32) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			v := e.Rnd01(xx, yy, seed)
			m.Set(xx, yy, e.Shade(base, 1-amt+2*amt*v))
		}
	}
}

// ditherShade darkens the lower-right part of the opaque area of an image
// region to suggest top-left lighting.
func roundCorners(m *Img, x, y, w, h, r int) {
	if r <= 0 {
		return
	}
	for i := 0; i < r; i++ {
		for j := 0; j < r-i; j++ {
			m.Set(x+j, y+i, 0)
			m.Set(x+w-1-j, y+i, 0)
		}
	}
}

func roundCornersBottom(m *Img, x, y, w, h, r int) {
	for i := 0; i < r; i++ {
		for j := 0; j < r-i; j++ {
			m.Set(x+j, y+h-1-i, 0)
			m.Set(x+w-1-j, y+h-1-i, 0)
		}
	}
}

// Palettes ------------------------------------------------------------------

var SkinTones = []uint32{0xffe0bf, 0xf4c99f, 0xe2ad80, 0xc78c5e, 0xa66d43, 0x7d4e2e, 0x5e3b24}

var HairColors = []uint32{0x2b2424, 0x4a3222, 0x7a4e2d, 0x9c4a2a, 0xd0692e, 0xe8c46a, 0xf2ead2, 0x9a9a9e, 0x4a6fd0, 0x4fa36a, 0xe07aa8, 0x7a4ab0, 0xc7cfd8}

var HairColorNames = []string{"Black", "Dark brown", "Brown", "Auburn", "Ginger", "Blond", "Platinum", "Grey", "Blue", "Green", "Rose", "Violet", "Silver"}

var EyeColors = []uint32{0x5a3a22, 0x3a7bd5, 0x3a9a55, 0x7d8a96, 0xd0901e, 0x8a4ad0, 0xd23c3c, 0xf0c040}

var EyeColorNames = []string{"Brown", "Blue", "Green", "Grey", "Amber", "Violet", "Crimson", "Gold"}

var ClothColors = []uint32{0xb83c3c, 0x3c6eb8, 0x3c9a5a, 0xd9a23a, 0x7a4ab0, 0x2e3a4c, 0xe8e0cc, 0x8a5a36, 0x5a6a3a, 0xd06a9a, 0x3aa0a8, 0x6a6a72, 0xc8642c, 0x1f2a44}

var ClothNames = []string{"Crimson", "Royal blue", "Forest", "Saffron", "Violet", "Midnight", "Linen", "Leather", "Moss", "Rose", "Teal", "Slate", "Rust", "Navy"}

func pick(list []uint32, i int) uint32 {
	if len(list) == 0 {
		return 0
	}
	if i < 0 {
		i = -i
	}
	return e.Hex(list[i%len(list)])
}

// PaintAppIcon paints the application icon: a thistle on a Warden's shield.
func PaintAppIcon(size int) *Img {
	m := e.NewImage(32, 32)
	// shield
	gold := e.Hex(0xe0b040)
	blue := e.Hex(0x2a4a8a)
	for y := 2; y < 30; y++ {
		half := 13
		if y > 18 {
			half = 13 - (y-18)*13/12
		}
		for x := 16 - half; x < 16+half; x++ {
			c := blue
			if x < 16 {
				c = e.Lighten(blue, 0.12)
			}
			m.Set(x, y, c)
		}
	}
	// thistle: stem, leaves, purple bloom
	m.ThickLine(16, 26, 16, 14, 2, e.Hex(0x3a8a3a))
	m.ThickLine(16, 21, 10, 17, 2, e.Hex(0x4aa04a))
	m.ThickLine(16, 19, 22, 15, 2, e.Hex(0x4aa04a))
	m.FillEllipse(12, 10, 9, 7, e.Hex(0x3a8a3a))
	for i := 0; i < 7; i++ {
		x := 11 + i
		m.VLine(x, 3+(i%2), 10, e.Hex(0xb060e0))
	}
	m.HLine(12, 18, 4, e.Hex(0xe0a0ff))
	m.Outline(e.Hex(0x14101c))
	for y := 2; y < 30; y++ {
		for x := 0; x < 32; x++ {
			if m.At(x, y) == e.Hex(0x14101c) && y > 1 {
				m.Set(x, y, gold)
			}
		}
	}
	m.Outline(e.Hex(0x14101c))
	if size == 32 {
		return m
	}
	out := e.NewImage(size, size)
	e.ScaleInto(out, m, 0, 0, 32, 32)
	return out
}
