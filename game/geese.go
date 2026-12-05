package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Geese on the move. In spring and autumn, by day, a skein of wild geese
// now and then crosses the sky over the valley in a ragged V, honking:
// north-west in spring, south-east in autumn. Pure ambience on the
// ambient dice.

// honkCall: a goose's nasal call, twice, with a fainter answer.
func honkCall(v int) *e.Sound {
	one := func(f, vol float64) *e.Sound {
		s := &e.Sound{S: make([]float32, int(0.16*e.SampleRate))}
		ph := 0.0
		for i := range s.S {
			t := float64(i) / float64(len(s.S))
			ph += f * (1 + 0.12*t) / e.SampleRate
			sq := 1.0
			if ph-math.Floor(ph) > 0.35 {
				sq = -1
			}
			env := math.Min(1, t*14) * math.Min(1, (1-t)*5)
			s.S[i] = float32((sq*0.5 + math.Sin(2*math.Pi*ph*3)*0.5) * env * vol)
		}
		return s
	}
	f := 380.0 + float64(v)*40
	return e.MixSounds([]*e.Sound{one(f, 0.07), one(f*1.05, 0.07), one(f*0.95, 0.035)}, []float64{0, 0.24, 0.55})
}

// geeseTick runs once a game minute.
func (w *World) geeseTick() {
	p := w.Player
	s := w.Season()
	if p == nil || p.Map == nil || p.Map.Indoor || p.Map.Under || s == 1 || s == 3 || w.IsNight() || w.Weather.Kind == WStorm {
		return
	}
	if !w.amb().Chance(0.012) {
		return
	}
	w.flySkein(p)
}

// flySkein sends a V of geese across the sky above the player.
func (w *World) flySkein(p *Actor) {
	r := w.amb()
	dx, dy := 1.0, 0.55 // autumn: away south-east
	if w.Season() == 0 {
		dx, dy = -1, -0.55 // spring: home north-west
	}
	l := math.Hypot(dx, dy)
	dx, dy = dx/l, dy/l
	speed := 52.0
	// start off the view, upwind, a little to one side
	sx := p.X - dx*13*TS + r.FRange(-3, 3)*TS
	sy := p.Y - dy*9*TS + r.FRange(-3, 3)*TS
	n := 7 + r.Intn(6)
	px, py := -dy, dx // perpendicular
	for i := 0; i < n; i++ {
		row := float64((i + 1) / 2)
		side := 1.0
		if i%2 == 0 {
			side = -1
		}
		x := sx - dx*row*16 + px*side*row*11 + r.FRange(-2, 2)
		y := sy - dy*row*16 + py*side*row*11 + r.FRange(-2, 2)
		pt := &Particle{Kind: PGoose, Map: p.Map, X: x, Y: y, Z: 110 + r.FRange(-4, 4), VX: dx * speed, VY: dy * speed, Max: 40, Life: 40, Size: float64(i % 2)}
		w.Parts = append(w.Parts, pt)
	}
	w.soundAt("honk", p.Map, p.X, p.Y-4*TS)
}
