package game

import "testing"

// Buckets, baskets and pots (FIXES §23): a home's stores, by the pantry
// barrel: the water bucket, a basket with something in it and the cooking
// pot, drawn at the one scale.
func TestHomeware(t *testing.T) {
	w := newTestWorld(t)
	n := 0
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind != OPantry || o.Hidden {
				continue
			}
			a := w.furnArt(o)
			if a == nil || !a.Native || a.Frames[0].W <= paintBarrelN(false).W+8 {
				t.Fatal("a pantry without its bucket, basket and pot beside the barrel")
			}
			n++
		}
	}
	if n == 0 {
		t.Skip("no pantries")
	}
	a, b := homeBasketArt(0), homeBasketArt(1)
	same := true
	for i := range a.Frames[0].Pix {
		same = same && a.Frames[0].Pix[i] == b.Frames[0].Pix[i]
	}
	if same {
		t.Fatal("every basket holds the same")
	}
}
