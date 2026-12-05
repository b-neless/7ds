package game

import "math"

// Hedgehogs. From spring to autumn, as the light goes, the village's
// hedgehogs come out of the hedge bottoms and woodpiles and snuffle round
// the gardens for worms and beetles, slow and busy and loud for their
// size. Come close and they stop and roll up into a ball of spines until
// you've gone. By dawn they're back in their nests; in winter they sleep
// right through. They aren't game: nobody eats hedgehog in Thistledown.

const (
	hedgehogCap   = 3
	hedgehogCurl  = 6.0 // seconds rolled up after a fright
	hedgehogFlee  = 52  // how close before it curls
	hedgehogPause = 0.8 // seconds between snuffles
)

// hedgehogHours: out and about.
func (w *World) hedgehogHours() bool {
	if w.Season() == 3 {
		return false // asleep till spring
	}
	rise, set := w.sunTimes()
	h := w.Hour()
	return h >= set-0.4 || h < rise+0.2
}

// hedgehogSpot: a garden corner near the houses.
func (w *World) hedgehogSpot() (float64, float64, bool) {
	m := w.Over
	r := w.amb()
	p := w.Player
	for tries := 0; tries < 300; tries++ {
		b := w.Buildings[r.Intn(len(w.Buildings))]
		if b.Map != m || len(b.Doors) == 0 || len(b.Residents) == 0 {
			continue // somebody's garden
		}
		tx, ty := b.X-1+r.Intn(b.W+2), b.Y+b.H+r.Intn(3)
		if r.Chance(0.5) {
			tx, ty = b.X-1-r.Intn(2), b.Y+r.Intn(b.H+2) // round the side
		}
		if !m.In(tx, ty) || m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 {
			continue
		}
		x, y := tileCenter(tx, ty)
		if p != nil && p.Map == m && dist(p.X, p.Y, x, y) < 9*TS {
			continue // not under your nose: they come out from somewhere
		}
		return x, y, true
	}
	return 0, 0, false
}

// hedgehogTick runs each game minute: out at dusk, home by dawn.
func (w *World) hedgehogTick() {
	n := 0
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == WildHedgehog && !a.Removed {
			if !w.hedgehogHours() {
				a.Removed = true // back to the nest
				continue
			}
			n++
		}
	}
	p := w.Player
	if !w.hedgehogHours() || n >= hedgehogCap || p == nil || p.Map != w.Over || !w.amb().Chance(0.25) {
		return
	}
	if x, y, ok := w.hedgehogSpot(); ok {
		// one of the hedgehogs that really lives in this part of the valley
		if an := w.unshownRec("hedgehog", w.ecoRegionAt(w.Over, x, y)); an != nil {
			a := w.SpawnWild(w.Over, x, y, WildHedgehog)
			a.Wild.Rec, a.Wild.recRegion = an.ID, int(an.Region)
			w.recLook(a, an)
		}
	}
}

// updateHedgehog: snuffle about the garden; roll up if anyone comes near.
func (w *World) updateHedgehog(a *Actor, dt float64) {
	wl := a.Wild
	r := w.amb()
	if th := w.threatTo(a, hedgehogFlee); th != nil {
		if wl.fleeT <= 0 {
			w.EmitAmb(a.Map, PDust, a.X, a.Y-2, 2, 2, 0x8a7a68)
		}
		wl.fleeT = hedgehogCurl // stays rolled up while you're there
	}
	if wl.fleeT > 0 {
		return // a ball of spines
	}
	if p := w.Player; p != nil && p.P != nil && p.Map == a.Map && !p.P.Codex["creature:hedgehog"] && dist(p.X, p.Y, a.X, a.Y) < 6*TS {
		p.P.Codex["creature:hedgehog"] = true
		w.Toast("A hedgehog, out snuffling in the dusk.", 0xc8b898)
	}
	if wl.think <= 0 {
		wl.think = hedgehogPause + r.Float()*3
		wl.graze = r.Chance(0.55) // nose down in the grass
		wl.tx = wl.HomeX + r.FRange(-3, 3)*TS
		wl.ty = wl.HomeY + r.FRange(-2, 2)*TS
	}
	if wl.graze {
		return
	}
	dx, dy := wl.tx-a.X, wl.ty-a.Y
	if d := math.Hypot(dx, dy); d > 3 {
		step := math.Min(d, wildSpeciesList[WildHedgehog].Walk*dt)
		if !w.moveBy(a, dx/d*step, dy/d*step) {
			wl.think = 0
		}
		a.Moving = true
		a.Dir = dirFromVec(dx, dy)
	}
}
