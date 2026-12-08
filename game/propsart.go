package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The yard's and the wild's smaller things at the one scale (FIXES §29):
// the drying rack and what hangs on it, a marker stake, the box trap open
// and shut, the haye net empty and full, the fish tub, the privy, the
// lean-to and the bonfire, drawn at their true size, in flat bands of their
// own ramps, outlined in their own darkest colour.

// paintDryRackN: two splayed poles, the cross-bar, and what's hanging.
func paintDryRackN(n int) *Img {
	m := e.NewImage(18, 18)
	wd := woodPlain
	cropLine(m, 2, 17, 5, 2, wd[rBase])
	cropLine(m, 15, 17, 12, 2, wd[rShade])
	m.HLine(3, 14, 3, wd[rLight])
	m.HLine(3, 14, 4, wd[rDark])
	fish := hueRamp(0x9a7a5a)
	for i := 0; i < min(n, 5); i++ {
		x := 4 + i*2
		m.Set(x, 5, e.Hex(0xc8b878)) // the string
		m.FillRect(x, 6, 1, 4, fish[rBase])
		m.Set(x, 6, fish[rLight])
		m.Set(x, 9, fish[rShade])
	}
	outlineOpaque(m, wd[rOut])
	return m
}

func dryRackArt(n int) *Art { return nativeArt(9, 17, paintDryRackN(n)) }

// paintStakeN: a marker stake with a rag tied on.
func paintStakeN() *Img {
	m := e.NewImage(4, 9)
	wd := woodPlain
	m.FillRect(1, 1, 2, 8, wd[rBase])
	m.VLine(1, 1, 8, wd[rLight])
	m.FillRect(0, 1, 4, 2, e.Hex(0xd04a3a))
	m.Set(3, 3, e.Hex(0xa03028))
	outlineOpaque(m, wd[rOut])
	return m
}

func markerStakeArt() *Art { return nativeArt(2, 8, paintStakeN()) }

// paintBoxTrapN: a slatted box, its door up on its string or shut.
func paintBoxTrapN(shut bool) *Img {
	m := e.NewImage(11, 8)
	wd := woodPlain
	m.FillRect(1, 3, 10, 5, wd[rBase])
	m.HLine(1, 10, 2, wd[rLight])
	for x := 3; x < 10; x += 2 {
		m.VLine(x, 4, 6, wd[rDark])
	}
	if shut {
		m.FillRect(0, 2, 1, 6, wd[rShade])
	} else {
		m.VLine(0, 0, 2, wd[rShade])
		m.Set(1, 0, wd[rShade])
	}
	outlineOpaque(m, wd[rOut])
	return m
}

func boxTrapArt(shut bool) *Art { return nativeArt(5, 7, paintBoxTrapN(shut)) }

// paintHayeNetN: a net strung between two poles, and what's in it.
func paintHayeNetN(full bool) *Img {
	m := e.NewImage(16, 11)
	wd := woodPlain
	m.VLine(0, 1, 10, wd[rBase])
	m.VLine(15, 1, 10, wd[rShade])
	net := e.Hex(0xd8d0b0)
	for x := 2; x < 15; x += 2 {
		m.VLine(x, 2, 10, net)
	}
	for y := 3; y < 11; y += 2 {
		m.HLine(1, 14, y, net)
	}
	if full {
		hide := hueRamp(0x8a5a32)
		for y := 4; y <= 9; y++ {
			for x := 4; x <= 11; x++ {
				dx, dy := (float64(x)-7.5)/4, (float64(y)-6.5)/3
				if dx*dx+dy*dy <= 1 {
					c := hide[rBase]
					if dy < -0.3 {
						c = hide[rLight]
					}
					m.Set(x, y, c)
				}
			}
		}
	}
	outlineOpaque(m, wd[rOut])
	return m
}

func hayeNetArt(full bool) *Art { return nativeArt(8, 10, paintHayeNetN(full)) }

// paintFishTubN: a hooped tub of water, and the backs of what's in it.
func paintFishTubN(fish int) *Img {
	m := e.NewImage(11, 10)
	wd := woodPlain
	m.FillRect(1, 3, 9, 7, wd[rBase])
	m.FillRect(7, 3, 3, 7, wd[rShade])
	m.HLine(1, 9, 5, e.Hex(0x6a6a72)) // the hoops
	m.HLine(1, 9, 8, e.Hex(0x6a6a72))
	water := hueRamp(0x4a7ab0)
	m.FillRect(1, 1, 9, 2, water[rBase])
	m.HLine(2, 8, 1, water[rLight])
	for i := 0; i < min(fish, 3); i++ {
		m.HLine(2+i*3, 3+i*3, 2, e.Hex(0x8a9aa8)) // a back breaking the water
	}
	outlineOpaque(m, wd[rOut])
	return m
}

func fishTubArt(fish int) *Art { return nativeArt(5, 9, paintFishTubN(fish)) }

// paintPrivyN: a little plank hut with a pitched roof and a moon cut in its
// door.
func paintPrivyN() *Img {
	m := e.NewImage(14, 28)
	wd := woodPlain
	m.FillRect(1, 8, 12, 20, wd[rBase])
	m.FillRect(9, 8, 4, 20, wd[rShade])
	for x := 3; x < 12; x += 3 {
		m.VLine(x, 9, 27, wd[rDark]) // the planks
	}
	rf := woodDark
	for y := 0; y < 8; y++ {
		m.HLine(6-y*7/8, 7+y*7/8, y+1, rf[rBase])
	}
	m.HLine(0, 13, 8, rf[rDark])
	m.FillRect(4, 14, 5, 13, wd[rLight]) // the door
	m.Set(6, 16, rf[rOut])               // the moon in it
	m.Set(7, 17, rf[rOut])
	m.Set(6, 18, rf[rOut])
	outlineOpaque(m, rf[rOut])
	return m
}

func privyArt() *Art { return nativeArt(7, 27, paintPrivyN()) }

// paintLeanToN: poles and a sloping roof of boughs and bark, open at the
// front to sit or sleep under.
func paintLeanToN() *Img {
	m := e.NewImage(32, 24)
	wd := woodPlain
	m.VLine(2, 8, 23, wd[rBase])
	m.VLine(29, 8, 23, wd[rShade])
	leaf := hueRamp(0x5a7a3a)
	for y := 0; y < 10; y++ {
		x0, x1 := 1, 30
		row := 2 + y
		for x := x0; x <= x1; x++ {
			c := leaf[rBase]
			switch {
			case y < 2:
				c = leaf[rLight]
			case y > 7:
				c = leaf[rShade]
			case (x+y)%5 == 0:
				c = leaf[rDark]
			}
			m.Set(x, row, c)
		}
	}
	m.HLine(1, 30, 12, wd[rDark]) // the eave's pole
	outlineOpaque(m, leaf[rOut])
	return m
}

func leanToArt() *Art { return nativeArt(16, 23, paintLeanToN()) }

// paintBonfireN: stones in a ring, logs leaning in, the flames: four
// frames of their leaping.
func paintBonfireN(frame int) *Img {
	m := e.NewImage(22, 28)
	stone := hueRamp(0x8a847a)
	for i := 0; i < 9; i++ {
		a := float64(i) / 9 * math.Pi * 2
		x, y := 11+int(math.Cos(a)*8), 24+int(math.Sin(a)*2.5)
		m.FillRect(x-1, y-1, 2, 2, stone[rBase])
		m.Set(x-1, y-1, stone[rLight])
	}
	wd := woodDark
	for i := 0; i < 5; i++ {
		cropLine(m, 5+i*3, 25, 11, 11, wd[rBase+i%2-1])
	}
	ph := float64(frame) * 1.7
	for i := 0; i < 5; i++ {
		fx := 7 + i*2
		h := 7 + int(4*math.Abs(math.Sin(ph+float64(i)*1.3)))
		for y := 0; y < h; y++ {
			w := max(1, 2-y*2/h)
			c := e.Hex(0xe05020)
			switch {
			case y < h/3:
				c = e.Hex(0xfff0a0)
			case y < 2*h/3:
				c = e.Hex(0xf0a030)
			}
			m.HLine(fx-w/2, fx+w/2, 22-y, c)
		}
	}
	outlineOpaque(m, wd[rOut])
	return m
}

func bonfireArt() *Art {
	return nativeArt(11, 26, paintBonfireN(0), paintBonfireN(1), paintBonfireN(2), paintBonfireN(3))
}
