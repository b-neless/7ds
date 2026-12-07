package game

import e "github.com/b-neless/7ds/engine"

// Floors (FIXES §30): every building had one of two floors, the same honey
// boards or the same grey squares. Now each has the floor its use and its
// people would have: a tavern's dark, worn wide boards; a library's
// herringbone; a bakery's clay tiles; a chapel's cut stone with a border;
// a forge's rough flagstones; a cabin's packed earth; and houses one of
// several, by the house. Painted at the game's own scale, in clusters, lit
// from the upper left like everything else.

const (
	fsPlain     = iota // the tile's own floor
	fsDarkBoard        // wide, dark, worn boards
	fsParquet          // herringbone blocks
	fsRough            // rough planks, gaps between
	fsEarth            // packed earth, strewn with rushes
	fsFlags            // rough flagstones
	fsClay             // clay tiles
	fsDecor            // cut stone with a border
)

// floorStyleFor: the floor a building has, by what it is.
func floorStyleFor(k BKind, id int) uint8 {
	switch k {
	case BTavern:
		return fsDarkBoard
	case BLibrary:
		return fsParquet
	case BBakery, BHerbalist:
		return fsClay
	case BChapel:
		return fsDecor
	case BForge, BWarden:
		return fsFlags
	case BFarmhouse:
		return fsRough
	case BCabin:
		return fsEarth
	case BHouse:
		return []uint8{fsPlain, fsPlain, fsRough, fsEarth, fsClay, fsDarkBoard}[int(hash01(fmtInt("floor", id))*6)%6]
	}
	return fsPlain
}

func fmtInt(s string, n int) string {
	b := []byte(s)
	if n < 0 {
		b, n = append(b, '-'), -n
	}
	var d [20]byte
	i := len(d)
	for {
		i--
		d[i] = byte('0' + n%10)
		n /= 10
		if n == 0 {
			break
		}
	}
	return string(append(b, d[i:]...))
}

// floorPixel: one pixel of a floor of a style.
func floorPixel(st uint8, px, py int, sd uint32) uint32 {
	switch st {
	case fsDarkBoard:
		// long dark boards running up and down the room, 5px wide, their
		// ends staggered, a grain line along each, worn paler where people
		// walk
		col := px / 5
		seg := 28 + int(e.Rnd01(col, 0, sd+41)*24)
		off := int(e.Rnd01(col, 1, sd+41) * 40)
		if px%5 == 4 {
			return hx(0x3a2416) // the gap between boards
		}
		if (py+off)%seg == 0 {
			return hx(0x4a2e1c) // a board's end
		}
		c := uint32(0x7a4a2c)
		v := e.Rnd01(col, (py+off)/seg, sd+42)
		if v < 0.3 {
			c = 0x6c4026
		} else if v > 0.75 {
			c = 0x86543a
		}
		if px%5 == 0 {
			c = e.Mix(c, 0xb07a50, 0.3) // the lit edge
		}
		if px%5 == 2 && e.Rnd01(col, (py+off)/3, sd+43) < 0.35 {
			c = e.Mix(c, 0x3a2416, 0.3) // grain
		}
		return hx(c)
	case fsParquet:
		// herringbone: blocks 8x3 laid at right angles in turn
		bx, by := px/4, py/4
		lx, ly := px%4, py%4
		c := uint32(0xc08a52)
		if (bx+by)%2 == 0 {
			if ly == 3 {
				return hx(0xa06a3c)
			}
			if ly == 0 {
				c = 0xcc9660
			}
		} else {
			if lx == 3 {
				return hx(0xa06a3c)
			}
			c = e.Mix(c, 0xb47e4a, 0.5)
		}
		if e.Rnd01(bx, by, sd+44) < 0.3 {
			c = e.Mix(c, 0x9a6638, 0.3)
		}
		return hx(c)
	case fsRough:
		// rough planks running up and down the room, each its own width,
		// dark gaps between, adze marks
		edges := [...]int{0, 6, 11, 18, 23, 29}
		lx := px % 32
		k := 0
		for k < len(edges)-1 && lx >= edges[k+1] {
			k++
		}
		col := px/32*8 + k
		if lx == edges[k] && e.Rnd01(col, py/3, sd+45) < 0.9 {
			return hx(0x2e2014)
		}
		seg := 30 + int(e.Rnd01(col, 0, sd+46)*30)
		off := int(e.Rnd01(col, 1, sd+46) * 50)
		if (py+off)%seg == 0 {
			return hx(0x3a2818)
		}
		c := uint32(0x9a7a52)
		v := e.Rnd01(col, (py+off)/seg, sd+47)
		if v < 0.35 {
			c = 0x8a6a44
		} else if v > 0.8 {
			c = 0xa88a60
		}
		if lx == edges[k]+1 {
			c = e.Mix(c, 0xc8a878, 0.3)
		}
		if e.Rnd01(px, py/2, sd+48) < 0.05 {
			c = e.Mix(c, 0x4a3420, 0.35)
		}
		return hx(c)
	case fsEarth:
		// packed earth, trodden smooth, rushes strewn on it
		c := uint32(0x8a6a4a)
		v := e.Rnd01(px/3, py/3, sd+49)
		if v < 0.25 {
			c = 0x7e5e40
		} else if v > 0.8 {
			c = 0x967656
		}
		// a rush: a short pale stroke
		if r := e.Rnd01(px/6, py/2, sd+50); r < 0.08 && (px+py)%6 < 3 {
			c = 0xb8a060
		}
		return hx(c)
	case fsFlags:
		// irregular flagstones: cells offset row by row, dark mortar
		row := py / 7
		off := int(e.Rnd01(row, 3, sd+51) * 9)
		w := 8 + int(e.Rnd01((px+off)/10, row, sd+52)*4)
		if py%7 == 6 || (px+off)%w == 0 {
			return hx(0x4a443e)
		}
		c := uint32(0x8a8478)
		v := e.Rnd01((px+off)/w, row, sd+53)
		if v < 0.3 {
			c = 0x7c766c
		} else if v > 0.7 {
			c = 0x989286
		}
		if py%7 == 0 || (px+off)%w == 1 {
			c = e.Mix(c, 0xb8b2a6, 0.4) // the stone's lit edge
		}
		return hx(c)
	case fsClay:
		// square clay tiles, terracotta, each its own shade
		lx, ly := px%8, py%8
		if lx == 7 || ly == 7 {
			return hx(0x6a3424)
		}
		c := uint32(0xb05a38)
		v := e.Rnd01(px/8, py/8, sd+54)
		if v < 0.3 {
			c = 0xa04e30
		} else if v > 0.75 {
			c = 0xbe6a44
		}
		if lx == 0 || ly == 0 {
			c = e.Mix(c, 0xd88a60, 0.4)
		}
		return hx(c)
	case fsDecor:
		// cut stone, with a band of darker diamonds every few slabs
		lx, ly := px%16, py%16
		if lx == 0 || ly == 0 {
			return hx(0x7a7468)
		}
		c := uint32(0xc8c2b6)
		if e.Rnd01(px/16, py/16, sd+55) < 0.4 {
			c = 0xbcb6aa
		}
		dx, dy := lx-8, ly-8
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if (px/16+py/16)%2 == 0 {
			if dx+dy < 3 {
				c = 0x9a7a6a // an inlaid diamond, every other slab
			} else if dx+dy == 3 {
				c = 0xae9888
			}
		}
		if lx == 1 || ly == 1 {
			c = e.Mix(c, 0xe4ded2, 0.5)
		}
		return hx(c)
	}
	return hx(0xd09a5e)
}
