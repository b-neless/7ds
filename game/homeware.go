package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Buckets, baskets and pots (FIXES §23): drawn with a household's pantry
// barrel, its stores corner: the water bucket, a basket with what it holds
// showing, and the big iron cooking pot on its three legs. Native 16-pixel art at the one
// scale, flat bands of their own ramps, outlined in their own darkest
// colour.

// paintHomeBucketN: a wooden bucket with its rope handle, water in it.
func paintHomeBucketN() *Img {
	m := e.NewImage(8, 9)
	wd := hueRamp(0x9a6a3a)
	m.FillRect(1, 3, 6, 6, wd[rBase])
	m.VLine(2, 4, 7, wd[rLight])
	m.VLine(6, 3, 8, wd[rShade])
	m.HLine(1, 6, 5, e.Hex(0x4a4a54)) // the hoop
	m.HLine(2, 5, 3, hueRamp(0x4a7ab0)[rBase])
	m.Set(1, 1, wd[rDark]) // the rope handle
	m.HLine(2, 5, 0, wd[rDark])
	m.Set(6, 1, wd[rDark])
	outlineOpaque(m, wd[rOut])
	return m
}

func homeBucketArt() *Art { return nativeArt(4, 8, paintHomeBucketN()) }

// paintHomeBasketN: a woven basket, and what's in it (apples, eggs, wool
// or kindling, the same for a house always).
func paintHomeBasketN(seed int) *Img {
	m := e.NewImage(9, 7)
	wk := hueRamp(0xb08a4a)
	m.FillRect(0, 2, 9, 5, wk[rBase])
	for x := 1; x < 9; x += 2 {
		m.VLine(x, 3, 5, wk[rDark]) // the weave
	}
	m.HLine(0, 8, 2, wk[rLight])
	var in []uint32
	switch seed % 4 {
	case 0:
		in = []uint32{0xc83a2a, 0xd84a2a, 0xa82a1a} // apples
	case 1:
		in = []uint32{0xf0e8d8, 0xe8dcc8, 0xf4ecdc} // eggs
	case 2:
		in = []uint32{0xe8e4dc, 0xdcd8d0, 0xd0ccc4} // wool
	default:
		in = []uint32{0x7a5a3a, 0x8a6a44, 0x6a4a2a} // kindling
	}
	for i, c := range in {
		m.FillRect(1+i*3, 0, 2, 2, e.Hex(c))
	}
	outlineOpaque(m, wk[rOut])
	return m
}

func homeBasketArt(seed int) *Art { return nativeArt(4, 6, paintHomeBasketN(seed)) }

// paintHomePotN: an iron cooking pot on three legs, its lid on.
func paintHomePotN() *Img {
	m := e.NewImage(9, 8)
	ir := hueRamp(0x3a3a40)
	m.FillEllipse(0, 1, 9, 6, ir[rBase])
	m.HLine(2, 6, 2, ir[rLight])
	m.HLine(1, 7, 1, ir[rShade]) // the lid's edge
	m.Set(4, 0, ir[rDark])       // its knob
	m.Set(1, 7, ir[rDark])       // the legs
	m.Set(4, 7, ir[rDark])
	m.Set(7, 7, ir[rDark])
	outlineOpaque(m, ir[rOut])
	return m
}

func homePotArt() *Art { return nativeArt(4, 7, paintHomePotN()) }

// pantryArt: a home's stores corner: the pantry barrel with the water
// bucket on one side, the cooking pot and a basket (its contents the
// house's own) on the other.
func pantryArt(seed int) *Art {
	barrel := paintBarrelN(false)
	bucket := paintHomeBucketN()
	basket := paintHomeBasketN(seed)
	pot := paintHomePotN()
	W := bucket.W + barrel.W + max(basket.W, pot.W) + 2
	H := barrel.H
	m := e.NewImage(W, H)
	m.Draw(bucket, 0, H-bucket.H)
	bx := bucket.W + 1
	m.Draw(barrel, bx, 0)
	rx := bx + barrel.W + 1
	m.Draw(pot, rx, H-pot.H-basket.H+2)
	m.Draw(basket, rx, H-basket.H)
	return nativeArt(bx+barrel.W/2, H-1, m)
}
