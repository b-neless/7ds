package game

import (
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// The wild's standing things at the one scale (FIXES §29): boulders, cave
// rock, ore veins and stumps native, a vein showing its ore, each
// outlined in its own darkest colour, in flat bands (a handful of colours,
// not a gradient).
func TestRocksAndStumpsNative(t *testing.T) {
	w := newTestWorld(t)
	for _, c := range []struct {
		o    *Object
		tint uint32
	}{
		{&Object{Kind: ORock, TX: 3, TY: 4, Art: single(PaintRock(1, 0, false), 16, 25)}, 0},
		{&Object{Kind: OOre, TX: 5, TY: 9, Items: map[ItemID]int{ICopperOre: 1}, Art: single(PaintRock(2, 0x4ab08a, true), 16, 25)}, 0x4ab08a},
		{&Object{Kind: OStump, Art: single(paintStump(), 11, 15)}, 0},
	} {
		a, _ := w.furnLook(c.o)
		if a == nil || !a.Native || a.Frames[0].W > 16 {
			t.Fatalf("%s isn't drawn native", objNames[c.o.Kind])
		}
		img := a.Frames[0]
		cols := map[uint32]bool{}
		tint := false
		for _, px := range img.Pix {
			if px>>24 != 0 {
				cols[px] = true
				tint = tint || c.tint != 0 && px == e.Hex(c.tint)
			}
		}
		if len(cols) > 14 {
			t.Fatalf("%s has %d colours: a gradient", objNames[c.o.Kind], len(cols))
		}
		if c.tint != 0 && !tint {
			t.Fatal("the vein shows no ore")
		}
	}
}

// Crops at the one scale (FIXES §29): every crop at every stage native,
// filling out as it grows, in a handful of flat colours.
func TestCropsNative(t *testing.T) {
	for kind := 0; kind <= 4; kind++ {
		prev := 0
		for stage := 0; stage <= 3; stage++ {
			a := cropArt(kind, stage)
			if a == nil || !a.Native || a.Frames[0].W != cropW || a.OY != cropH-1 {
				t.Fatalf("crop %d stage %d isn't native", kind, stage)
			}
			n := opaque(a.Frames[0])
			if n == 0 || stage > 0 && n < prev {
				t.Fatalf("crop %d shrinks at stage %d (%d after %d)", kind, stage, n, prev)
			}
			prev = n
			cols := map[uint32]bool{}
			for _, px := range a.Frames[0].Pix {
				if px>>24 != 0 {
					cols[px] = true
				}
			}
			if len(cols) > 16 {
				t.Fatalf("crop %d stage %d: %d colours", kind, stage, len(cols))
			}
		}
	}
}

// Flowers and banners at the one scale (FIXES §29): native, the flowers'
// two frames of nodding and the banner's four of waving, a banner
// outlined in its cloth's darkest colour.
func TestFlowersAndBannersNative(t *testing.T) {
	f := flowerArt(0xe05a7a, 3)
	if !f.Native || len(f.Frames) != 2 || f.Frames[0].W > 16 || opaque(f.Frames[0]) == 0 {
		t.Fatal("flowers aren't native")
	}
	b := bannerArt(0x3a6ad0)
	if !b.Native || len(b.Frames) != 4 || b.Frames[0].H > 3*16 || b.Frames[0].W > 16 {
		t.Fatal("a banner isn't native")
	}
	same := true
	for i := range b.Frames[0].Pix {
		same = same && b.Frames[0].Pix[i] == b.Frames[1].Pix[i]
	}
	if same {
		t.Fatal("the banner doesn't wave")
	}
	w := newTestWorld(t)
	n := 0
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if (o.Kind == OFlowers || o.Kind == OBanner) && o.Art != nil {
				n++
				if !o.Art.Native {
					t.Fatalf("%s in %s drawn from a halved painting", o.Label(), m.ID)
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no flowers or banners in the world")
	}
}
