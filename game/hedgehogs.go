package game

import (
	"fmt"
	"math"
)

// Hedgehogs. From spring to autumn, as the light goes, the village's
// hedgehogs come out of the hedge bottoms and woodpiles and snuffle round
// the gardens for worms and beetles, slow and busy and loud for their
// size. Come close and they stop and roll up into a ball of spines until
// you've gone. By dawn they're back in their nests; in winter they sleep
// right through. They aren't game: nobody eats hedgehog in Thistledown.

const (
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

// hedgehogTick runs each game minute: as the light goes, each of the
// valley's hedgehogs comes out of its own nest (one after another, not all
// at once); at first light each makes its way back to it and goes in
// (FIXES §62, §70: every one the country counts, none made up, none
// vanishing). In winter they sleep through.
func (w *World) hedgehogTick() {
	ec := w.Eco
	out := w.hedgehogHours()
	shown := map[int32]bool{}
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == WildHedgehog && !a.Removed && a.Wild.Kept == 0 && !a.Wild.Led {
			shown[a.Wild.Rec] = true
			if !out {
				a.Wild.hogHome = true // back to the nest
			}
		}
	}
	if !out || ec == nil || w.Over == nil {
		return
	}
	hi := spIdx("hedgehog")
	_, set := w.sunTimes()
	h := w.Hour()
	if h < set {
		h += 24 // (after midnight: still the same night out)
	}
	for _, an := range ec.Animals {
		if !an.alive() || int(an.Sp) != hi || shown[an.ID] || ec.youngAtHome(an) || int(an.Region) >= 9 || !ec.Regions[an.Region].Valley {
			continue
		}
		// each has its own hour for coming out
		if h < set-0.4+hash01(fmt.Sprint("hogout", an.ID, ec.Day))*1.2 {
			continue
		}
		x, y, ok := w.hogNest(an)
		if !ok {
			continue
		}
		a := w.SpawnWild(w.Over, x, y, WildHedgehog)
		a.Wild.Rec, a.Wild.recRegion = an.ID, int(an.Region)
		w.recLook(a, an)
	}
}

// hogNest: where a hedgehog's nest is: its home on record, or (with none
// yet) under a hedge in a garden of its part of the valley.
func (w *World) hogNest(an *Animal) (float64, float64, bool) {
	m := w.Over
	if an.Home != 0 {
		if hm := w.Eco.HomeOf(an.Home); hm != nil && hm.TX >= 0 {
			x, y := tileCenter(int(hm.TX), int(hm.TY))
			return x, y, true
		}
	}
	rg := w.Eco.Regions[an.Region]
	var gardens []*Building
	for _, b := range w.Buildings {
		if b.Map == m && b.Kind == BHouse && b.X >= rg.X0 && b.X < rg.X1 && b.Y >= rg.Y0 && b.Y < rg.Y1 {
			gardens = append(gardens, b)
		}
	}
	for t := 0; t < 20 && len(gardens) > 0; t++ {
		k := hash01(fmt.Sprint("hognest", an.ID, t))
		b := gardens[int(k*float64(len(gardens)))%len(gardens)]
		tx, ty := b.X-1+int(k*997)%(b.W+2), b.Y+b.H+int(k*631)%3
		if m.In(tx, ty) && m.At(tx, ty) == TGrass && m.Walkable(tx, ty) && m.BldAt(tx, ty) < 0 && w.byGarden(tx, ty) {
			x, y := tileCenter(tx, ty)
			return x, y, true
		}
	}
	return 0, 0, false
}

// updateHedgehog: snuffle about the garden; roll up if anyone comes near.
func (w *World) updateHedgehog(a *Actor, dt float64) {
	wl := a.Wild
	r := w.amb()
	sp := &wildSpeciesList[WildHedgehog]
	// anyone coming close (not only you): it stops dead, then rolls up
	th, mood := w.wildSense(a, sp, dt)
	if th != nil && mood == wsFlee {
		if wl.fleeT <= 0 {
			w.EmitAmb(a.Map, PDust, a.X, a.Y-2, 2, 2, 0x8a7a68)
		}
		wl.fleeT = hedgehogCurl // stays rolled up while they're there
	}
	if wl.fleeT > 0 {
		return // a ball of spines
	}
	if th != nil && mood == wsAlert {
		a.FaceToward(th.X, th.Y)
		return // frozen, listening
	}
	if wl.hogHome {
		// first light: back to the nest, and in
		wl.hogHomeT += dt
		d := dist(a.X, a.Y, wl.HomeX, wl.HomeY)
		p := w.Player
		seen := p != nil && p.Map == a.Map && math.Abs(p.X-a.X) < 14*TS && math.Abs(p.Y-a.Y) < 10*TS
		if d < 6 || !seen && wl.hogHomeT > 20 {
			a.Removed = true // in under the hedge
			return
		}
		step := math.Min(d, sp.Walk*1.4*dt)
		if !w.moveBy(a, (wl.HomeX-a.X)/d*step, (wl.HomeY-a.Y)/d*step) && !seen {
			a.Removed = true
			return
		}
		a.Moving = true
		a.Dir = dirFromVec(wl.HomeX-a.X, wl.HomeY-a.Y)
		return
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
