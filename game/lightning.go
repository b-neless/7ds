package game

import "math"

// Lightning strikes. In a thunderstorm, now and then a bolt comes down on
// a tree in sight: a white flash from the sky to the crown, a crack loud
// enough to shake the ground, the tree split and down, and the grass at
// its foot alight until the rain puts it out (or the villagers do). The
// stump grows back in a few days like any felled tree. People nearby
// jump out of their skins.

// lightningStrike picks a tree in view and brings the bolt down on it.
// Returns the tree, or nil if there was nothing to strike.
func (w *World) lightningStrike() *Object {
	p := w.Player
	if p == nil || p.Map == nil || p.Map.Indoor || p.Map.Under {
		return nil
	}
	m := p.Map
	var trees []*Object
	for _, o := range m.Objects {
		if o.Kind != OTree || o.Hidden {
			continue
		}
		if d := dist(o.X, o.Y, p.X, p.Y); d > 5*TS && d < 16*TS {
			trees = append(trees, o)
		}
	}
	if len(trees) == 0 {
		return nil
	}
	t := trees[w.Rng.Intn(len(trees))]
	w.lightningBolt(m, t.X, t.Y-30)
	w.FellTree(t)
	w.Ignite(m, t.TX, t.TY+1)
	w.Ignite(m, t.TX, t.TY)
	w.Flash = 1
	w.Shake = math.Max(w.Shake, 5)
	if w.Sfx != nil {
		w.Sfx("thunder", 0, 0, nil, 1)
	}
	for _, a := range w.Actors {
		if a.NPC == nil || a.Map != m || a.Sleeping || dist(a.X, a.Y, t.X, t.Y) > 14*TS {
			continue
		}
		a.FaceToward(t.X, t.Y)
		if a.BubbleT <= 0 {
			a.Say(pickAmb(w, "Gods above!", "Did you see that?!", "That was close. Too close.", "The old oak! Lightning took it!", "Get indoors, quick!"), 3)
		}
	}
	return t
}

// lightningBolt: a jagged white line from the sky down to (x, y).
func (w *World) lightningBolt(m *Map, x, y float64) {
	r := w.amb()
	bx := x
	i := 0
	for z := 320.0; z >= 0; z -= 4 {
		bx += r.FRange(-3.5, 3.5)
		bx += (x - bx) * 0.08 // wander, but land on the mark
		w.Parts = append(w.Parts, &Particle{Kind: PBolt, Map: m, X: bx, Y: y, Z: z, Life: 0.35, Max: 0.35, Col: 0xffffff, Glow: i%10 == 0})
		i++
		if r.Chance(0.05) {
			// a short fork
			fx := bx
			for k := 1; k <= 6; k++ {
				fx += r.FRange(-5, 5)
				w.Parts = append(w.Parts, &Particle{Kind: PBolt, Map: m, X: fx, Y: y, Z: z - float64(k)*4, Life: 0.25, Max: 0.25, Col: 0xd8d4ff})
			}
		}
	}
}
