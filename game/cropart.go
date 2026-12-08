package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Crops at the one scale (FIXES §29): each of the four stages of each crop
// drawn at its true size, a pixel to a pixel, standing on its row's soil:
// a sprout; then wheat from green blades to gold ears; a cabbage's rosette
// closing to a pale head; a pumpkin vine's leaves, then a green fruit
// turning orange; a strawberry clump, its white flowers, its red berries;
// beans climbing a tied tepee of poles to hang their pods. Leafy clumps are
// outlined in their own darkest green; thin blades and poles carry their
// own dark edge.

const cropW, cropH = 16, 17

var (
	cropLeaf  = hueRamp(0x4a9a3a)
	cropLeaf2 = hueRamp(0x7ac050)
	cropGold  = hueRamp(0xd0b048)
	cropStick = hueRamp(0x9a7448)
)

// paintCropN: a crop at a stage, native.
func paintCropN(kind, stage int) *Img {
	m := e.NewImage(cropW, cropH)
	if stage <= 0 && kind != 0 {
		cropSprout(m, 8)
		return m
	}
	switch kind {
	case 0:
		wheatN(m, stage)
	case 1:
		cabbageN(m, stage)
	case 2:
		pumpkinN(m, stage)
	case 3:
		strawberryN(m, stage)
	case 4:
		beansN(m, stage)
	default:
		cropSprout(m, 8)
	}
	return m
}

// cropSprout: a seedling's two leaves on a short stem.
func cropSprout(m *Img, x int) {
	m.VLine(x, 13, 16, cropLeaf[rShade])
	m.FillRect(x-2, 13, 2, 1, cropLeaf[rLight])
	m.FillRect(x+1, 12, 2, 1, cropLeaf[rBase])
	m.Set(x-2, 12, cropLeaf[rHi])
	m.Set(x+2, 11, cropLeaf[rLight])
}

// wheatN: blades in a row, taller and yellower by the stage, gold ears at
// the last, the stalks leaning a little.
func wheatN(m *Img, stage int) {
	h := []int{3, 6, 10, 13}[stage]
	col := []ramp6{cropLeaf, cropLeaf2, hueRamp(0xa8b048), cropGold}[stage]
	for i, x := range []int{2, 5, 8, 11, 14} {
		hh := h - (i%2)*2
		lean := 0
		if stage == 3 && i%2 == 0 {
			lean = 1
		}
		for y := 0; y < hh; y++ {
			xx := x
			if y > hh/2 {
				xx += lean
			}
			c := col[rBase]
			if y < hh/3 {
				c = col[rShade]
			}
			m.Set(xx, 16-y, c)
			if y == hh/2 && stage >= 1 {
				m.Set(xx-1, 16-y, col[rLight]) // a leaf off the stalk
			}
		}
		if stage == 3 {
			// the ear, plump grains up the top
			tx, ty := x+lean, 16-hh
			m.FillRect(tx-1, ty-2, 2, 4, col[rLight])
			m.Set(tx, ty-3, col[rHi])
			m.VLine(tx-1, ty-2, ty+1, col[rShade])
			m.Set(tx+1, ty-4, col[rDark]) // an awn
		}
	}
}

// cabbageN: a rosette of leaves round a head that closes and pales.
func cabbageN(m *Img, stage int) {
	rx := []float64{0, 3.5, 5.5, 7}[stage]
	ry := []float64{0, 2.2, 3.2, 4}[stage]
	cy := 16 - ry
	cropBlob(m, 8, cy, rx, ry, cropLeaf)
	if stage >= 2 {
		hr := []float64{0, 0, 2.6, 3.8}[stage]
		head := hueRamp(0x9ad070)
		cropBlob(m, 8, cy-1, hr, hr*0.8, head)
		m.VLine(8, int(cy-1-hr*0.8)+1, int(cy-1+hr*0.8)-1, head[rShade]) // its veins
		if stage == 3 {
			m.Set(6, int(cy-2), head[rShade])
			m.Set(10, int(cy-2), head[rShade])
		}
	}
	outlineOpaque(m, cropLeaf[rOut])
}

// pumpkinN: the vine's leaves low along the ground, a fruit green and
// small, then big, ribbed and orange.
func pumpkinN(m *Img, stage int) {
	cropBlob(m, 5, 14.5, 4, 2, cropLeaf)
	cropBlob(m, 11, 14.5, 4, 2, cropLeaf)
	m.HLine(1, 14, 16, cropLeaf[rShade]) // the vine
	if stage >= 2 {
		r := []float64{0, 0, 2.2, 4}[stage]
		fr := hueRamp(0x9ab040)
		if stage == 3 {
			fr = hueRamp(0xe0782a)
		}
		cropBlob(m, 8, 16-r*0.8, r+0.6, r*0.8, fr)
		if stage == 3 {
			for _, x := range []int{6, 10} {
				m.VLine(x, int(16-r*1.4)+1, 15, fr[rShade]) // ribs
			}
			m.FillRect(8, int(16-r*1.6)-1, 1, 2, cropStick[rDark]) // the stalk
		}
	}
	outlineOpaque(m, cropLeaf[rOut])
}

// strawberryN: a low clump, then its white flowers, then red berries.
func strawberryN(m *Img, stage int) {
	cropBlob(m, 8, 14, []float64{0, 4, 5, 6}[stage], []float64{0, 2.5, 3, 3.2}[stage], cropLeaf)
	cropBlob(m, 7, 13, 2, 1.5, cropLeaf2)
	for _, p := range [][2]int{{4, 14}, {10, 15}, {12, 13}} {
		switch stage {
		case 2:
			m.Set(p[0], p[1], e.Hex(0xf4f0e0))
			m.Set(p[0]+1, p[1], e.Hex(0xf0d040))
		case 3:
			m.FillRect(p[0], p[1], 2, 2, e.Hex(0xd83a3a))
			m.Set(p[0], p[1], e.Hex(0xf07070))
			m.Set(p[0]+1, p[1]+1, e.Hex(0x9a1e24))
		}
	}
	outlineOpaque(m, cropLeaf[rOut])
}

// beansN: three poles tied at the top, the vines up them as they grow,
// pods hanging at the last.
func beansN(m *Img, stage int) {
	poles := [][4]int{{3, 16, 8, 1}, {13, 16, 8, 1}, {8, 16, 8, 1}}
	for _, p := range poles {
		cropLine(m, p[0], p[1], p[2], p[3], cropStick[rBase])
	}
	m.Set(8, 0, cropStick[rDark]) // the tie
	m.Set(7, 2, cropStick[rShade])
	up := []int{0, 5, 10, 14}[stage]
	for _, p := range poles {
		for i := 0; i < up; i++ {
			t := float64(i) / 15
			x := int(float64(p[0]) + float64(p[2]-p[0])*t)
			y := 16 - i
			if i%2 == 0 {
				m.Set(x+1, y, cropLeaf[rBase])
			} else {
				m.Set(x-1, y, cropLeaf[rLight])
			}
			if i%4 == 1 {
				m.Set(x+1, y-1, cropLeaf2[rLight])
			}
			if stage == 3 && i%5 == 3 {
				m.VLine(x+2, y, y+2, cropLeaf2[rShade]) // a pod
			}
		}
	}
}

// cropBlob: a leafy mass in flat bands of a ramp, lit from the top left.
func cropBlob(m *Img, cx, cy, rx, ry float64, rp ramp6) {
	if rx <= 0 || ry <= 0 {
		return
	}
	for y := int(cy - ry - 1); y <= int(cy+ry+1); y++ {
		for x := int(cx - rx - 1); x <= int(cx+rx+1); x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			if dx*dx+dy*dy > 1 || !m.In(x, y) {
				continue
			}
			l := -(dx*0.6 + dy*0.8)
			c := rp[rBase]
			switch {
			case l > 0.45:
				c = rp[rLight]
			case l < -0.35:
				c = rp[rShade]
			}
			m.Set(x, y, c)
		}
	}
}

// cropLine: a one-pixel line.
func cropLine(m *Img, x0, y0, x1, y1 int, c uint32) {
	n := max(abs(x1-x0), abs(y1-y0))
	for i := 0; i <= n; i++ {
		m.Set(x0+(x1-x0)*i/max(n, 1), y0+(y1-y0)*i/max(n, 1), c)
	}
}
