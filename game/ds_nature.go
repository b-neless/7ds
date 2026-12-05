package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Seasons change how plants look: blossom in spring, full green in summer,
// orange and gold in autumn, and snow-laden in winter. Plant art keeps its
// summer painting and is recoloured per season (ramp colours are swapped,
// so shading and outlines stay intact). Flowers disappear under the snow.

// CurrentSeason is set by the calendar: 0 spring, 1 summer, 2 autumn, 3 winter.
var CurrentSeason = 1

const (
	plantNone = iota
	plantOak
	plantPine
	plantBirch
	plantApple
	plantMaple
	plantBush
	plantFlower
	plantGrass
)

func treePlant(kind int) int {
	return []int{plantOak, plantPine, plantBirch, plantApple, plantMaple}[kind%5]
}

var birchAutumn = [4]uint32{e.Hex(0x8a6a1a), e.Hex(0xc09a2a), e.Hex(0xe0c040), e.Hex(0xf8e070)}

// apple leaves hang on green-gold into the autumn, so the fruit shows red
var appleAutumn = [4]uint32{e.Hex(0x4a5a1c), e.Hex(0x6e7e28), e.Hex(0x96a03a), e.Hex(0xc4c45a)}
var snowRamp = [4]uint32{e.Hex(0x5a6a72), e.Hex(0x9aaab4), e.Hex(0xdce6f0), e.Hex(0xffffff)}

// seasonal returns the art to draw this season, in art pixels.
func (a *Art) seasonal() *Art {
	base := a.scaled()
	if a.Plant == plantNone || CurrentSeason == 1 {
		return base
	}
	s := CurrentSeason
	if a.seasons[s] != nil {
		return a.seasons[s]
	}
	var from, to [4]uint32
	switch a.Plant {
	case plantPine:
		from = pineRamp
	case plantBirch:
		from = birchRamp
	case plantMaple:
		from = autumnRamp
	case plantGrass:
		from = tallGrassRamp
	default:
		from = oakRamp
	}
	to = from
	switch s {
	case 2:
		switch a.Plant {
		case plantOak, plantBush:
			to = autumnRamp
		case plantBirch:
			to = birchAutumn
		case plantApple:
			to = appleAutumn
		case plantGrass:
			to = [4]uint32{e.Hex(0x7a6a2a), e.Hex(0xa89040), e.Hex(0xc8b050), e.Hex(0xe0c868)}
		}
	case 3:
		if a.Plant == plantPine {
			to = [4]uint32{pineRamp[0], pineRamp[1], snowRamp[2], snowRamp[3]}
		} else {
			to = snowRamp
		}
	}
	out := &Art{Native: true, OX: base.OX, OY: base.OY, Plant: a.Plant}
	for fi, f := range base.Frames {
		img := f.Clone()
		if s == 3 && a.Plant == plantFlower {
			img = e.NewImage(f.W, f.H)
		}
		for i, c := range img.Pix {
			if c>>24 == 0 {
				continue
			}
			for k := 0; k < 4; k++ {
				if c == from[k] {
					img.Pix[i] = to[k]
					break
				}
			}
			if s == 0 && (a.Plant == plantOak || a.Plant == plantApple || a.Plant == plantBush) && (c == from[3] || c == from[2]) {
				x, y := i%img.W, i/img.W
				if e.Rnd01(x/2, y/2, uint32(fi)+uint32(a.OX*7)) > 0.82 {
					img.Pix[i] = e.Hex(0xf6b4d0)
					if (x+y)%3 == 0 {
						img.Pix[i] = e.Hex(0xfff0f6)
					}
				}
			}
		}
		out.Frames = append(out.Frames, img)
	}
	a.seasons[s] = out
	return out
}

func withPlant(a *Art, k int) *Art { a.Plant = k; return a }
