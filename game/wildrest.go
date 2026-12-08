package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Deer and boar keep resting hours (FIXES §81). A deer feeds at dawn and
// dusk and into the night, and beds down in the middle of the day (and for
// a spell in the dead of night) at its own lying-up place in cover near
// the middle of its range, folded down on its legs; a boar is a creature of
// the dark, out rooting from dusk to dawn, and lies up through the day at
// its wallow and bracken nest, or in the quiet heart of its range if it
// has none. Each keeps its own hours a little (its boldness). Lying down
// they still listen: anything that would startle one standing gets it up
// and away, and what's lying is drawn lying, side-on, its legs under it.

// wildResting: whether a deer or a boar is at its resting hours now.
func (w *World) wildResting(a *Actor) bool {
	if a.Wild == nil {
		return false
	}
	h := w.Hour()
	j := (wildBold(a) - 0.5) * 2
	switch a.Wild.Kind {
	case WildDeer:
		return h > 10.5+j && h < 15+j || h > 1+j && h < 3.5+j
	case WildBoar:
		return h > 8+j && h < 17.5+j
	}
	return false
}

// restSpot: where it lies up: a boar at its wallow, if it has one; else
// the quiet heart of its range.
func (w *World) restSpot(a *Actor) (float64, float64) {
	wl := a.Wild
	if wl.Kind == WildBoar && w.Eco != nil {
		if an := w.wildRec(a); an != nil && an.Home != 0 {
			if h := w.Eco.HomeOf(an.Home); h != nil && h.Kind == HomeWallow && h.TX >= 0 {
				return tileCenter(int(h.TX), int(h.TY))
			}
		}
	}
	return wl.HomeX, wl.HomeY
}

// wildRestTick: to its lying-up place, and down. Returns true while it's
// resting (or on its way to); false when it's up and about its feeding.
func (w *World) wildRestTick(a *Actor, sp *wildSpecies, dt float64) bool {
	wl := a.Wild
	if !w.wildResting(a) || wl.Kept != 0 || wl.Led || wl.fleeT > 0 {
		wl.lying = false
		return false
	}
	x, y := w.restSpot(a)
	d := dist(a.X, a.Y, x, y)
	if d > 10 && !wl.lying {
		step := math.Min(d, sp.Walk*dt)
		if w.moveBy(a, (x-a.X)/d*step, (y-a.Y)/d*step) {
			a.Moving = true
			a.Dir = dirFromVec(x-a.X, y-a.Y)
			wl.graze = false
			return true
		}
	}
	// down, side-on, its legs folded under it
	if !wl.lying {
		wl.lying = true
		if a.Dir == DirUp || a.Dir == DirDown {
			a.Dir = DirLeft
		}
	}
	a.Moving = false
	wl.graze = false
	return true
}

// wildLying: drawn lying down.
func wildLying(a *Actor) bool { return a.Wild != nil && a.Wild.lying && !a.Moving }

// lyingPose: a side-on standing frame folded down: the legs under the
// body, the body on the ground.
func lyingPose(base *Img) *Img {
	if base == nil {
		return nil
	}
	W, H := base.W, base.H
	// the legs: the rows from the bottom up where the body is no more
	// than thin columns
	legs := 0
	for y := H - 1; y > H/3; y-- {
		n := 0
		for x := 0; x < W; x++ {
			if base.At(x, y)>>24 != 0 {
				n++
			}
		}
		if n > W/2 {
			break
		}
		legs++
	}
	legs = max(1, min(legs, H/2))
	out := e.NewImage(W, H-legs+1)
	for x := 0; x < W; x++ {
		for y := 0; y < H-legs; y++ {
			if c := base.At(x, y); c>>24 != 0 {
				out.Set(x, y, c)
			}
		}
		// the folded legs: a line of the body's underside along the ground
		if c := base.At(x, H-legs-1); c>>24 != 0 {
			out.Set(x, H-legs, e.Shade(c, 0.7))
		}
	}
	return out
}

// winterCoat (FIXES §68): the coat an animal grows for the cold months: a
// deer's grey-brown and duller, a rabbit's greyer and paler, a boar's
// darker and shaggier. Ducks and hedgehogs keep theirs (a hedgehog's asleep
// in its nest all winter anyway).
func winterCoat(k WildKind, c [7]uint32) [7]uint32 {
	var tone uint32
	amt := 0.0
	switch k {
	case WildDeer:
		tone, amt = 0x6a665e, 0.45
	case WildRabbit:
		tone, amt = 0x9a948a, 0.35
	case WildBoar:
		tone, amt = 0x2e2824, 0.35
	default:
		return c
	}
	out := c
	for i := 0; i < 4; i++ { // the coat's own colours, not the eyes or the nose
		out[i] = e.Mix(e.Hex(c[i]), e.Hex(tone), amt) & 0xffffff
	}
	return out
}
