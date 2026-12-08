package game

import e "github.com/b-neless/7ds/engine"

// wildPose: a wild animal's side-on frame changed to show what it makes of
// you (FIXES §79-80). Alert: the front of it raised, the head up as high as
// the neck goes, standing tall; curious: the head pushed forward and low,
// a step toward you; a deer bounding off: its white tail flagged up.
func wildPose(base *Img, pose int, flip bool, sp *wildSpecies) *Img {
	if base == nil {
		return nil
	}
	W, H := base.W, base.H
	head := func(x int) bool {
		if flip {
			return x >= W-W/3-1
		}
		return x <= W/3
	}
	switch pose {
	case 1:
		lift := 2
		if H >= 16 {
			lift = 3
		}
		cut := H * 3 / 5
		out := e.NewImage(W, H+lift)
		for x := 0; x < W; x++ {
			for y := 0; y < H; y++ {
				c := base.At(x, y)
				if c>>24 == 0 {
					continue
				}
				if head(x) && y < cut {
					out.Set(x, y, c) // the head up where it was, the body sunk below it
				} else {
					out.Set(x, y+lift, c)
				}
			}
			if head(x) {
				// the neck stretched to fill the gap
				if c := base.At(x, cut); c>>24 != 0 {
					for y := cut; y < cut+lift; y++ {
						out.Set(x, y, c)
					}
				}
			}
		}
		return out
	case 2:
		// the head pushed out in front and a little low, the neck drawn out
		// to it (the column behind the head doubled)
		out := e.NewImage(W+1, H+1)
		neck := W / 3
		if flip {
			neck = W - W/3 - 1
		}
		for x := 0; x < W; x++ {
			for y := 0; y < H; y++ {
				c := base.At(x, y)
				if c>>24 == 0 {
					continue
				}
				switch {
				case !flip && x <= neck && y < H*2/3:
					out.Set(x, y+1, c) // the head: out front (the body's moved back)
				case !flip:
					out.Set(x+1, y, c)
				case flip && x >= neck && y < H*2/3:
					out.Set(x+1, y+1, c)
				default:
					out.Set(x, y, c)
				}
			}
		}
		// fill the stretch of neck between
		gx, src := neck+1, neck+1
		if flip {
			gx, src = neck, neck
		}
		for y := 0; y < H; y++ {
			if out.At(gx, y)>>24 != 0 {
				continue
			}
			l, r := out.At(gx-1, y), out.At(gx+1, y)
			if l>>24 != 0 && r>>24 != 0 {
				c := base.At(src, y)
				if c>>24 == 0 {
					c = l
				}
				out.Set(gx, y, c)
			}
		}
		return out
	case 4:
		return lyingPose(base) // bedded down (wildrest.go)
	case 3:
		out := base.Clone()
		// the tail end: a flash of white
		tx := W - 2
		if flip {
			tx = 1
		}
		for y := 1; y < H/2; y++ {
			if base.At(tx, y)>>24 != 0 || base.At(tx, y+1)>>24 != 0 {
				out.Set(tx, y, e.Hex(0xf4f0e8))
				out.Set(tx, y-1, e.Hex(0xf4f0e8))
				break
			}
		}
		return out
	}
	return base
}
