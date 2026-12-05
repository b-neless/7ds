package game

import e "github.com/b-neless/7ds/engine"

// Mist and dew. On still mornings from spring to autumn a low mist lies
// on the Wend at first light, drifting slowly over the water and thinning
// as the sun gets up; after rain it hangs a little longer. Summer
// mornings sparkle with dew on the grass the way frosty ones do in the
// cold.

// mistiness: how thick the river mist is right now (0..1).
func (w *World) mistiness() float64 {
	s := w.Season()
	if s == 3 || w.Weather.Wind > 0.35 || w.Weather.Kind == WStorm {
		return 0
	}
	h := w.Hour()
	rise, _ := w.sunTimes()
	if h < rise-1.5 || h > rise+2 {
		return 0
	}
	k := 1.0
	if h > rise {
		k = (rise + 2 - h) / 2
	}
	if w.Weather.Rain > 0.3 {
		k *= 0.5 // falling rain beats it down
	}
	return k
}

// dew: summer mornings, clear and still.
func (w *World) dew() float64 {
	if w.Season() != 1 || w.Weather.Cloud > 0.5 || w.Weather.Raining() {
		return 0
	}
	h := w.Hour()
	rise, _ := w.sunTimes()
	if h < rise || h > rise+2 {
		return 0
	}
	return (rise + 2 - h) / 2
}

// riverMist: now and then a bank of mist rises off the water near you.
func (w *World) riverMist(p *Actor, r *e.Rand) {
	k := w.mistiness()
	if k <= 0 || p.Map != w.Over || !r.Chance(0.5*k) {
		return
	}
	m := w.Over
	for tries := 0; tries < 6; tries++ {
		x, y := p.X+r.FRange(-320, 320), p.Y+r.FRange(-180, 180)
		if !m.At(int(x)/TS, int(y)/TS).IsWater() {
			continue
		}
		w.Parts = append(w.Parts, &Particle{Kind: PMist, Map: m, X: x, Y: y, Z: 3,
			VX: r.FRange(-5, 5) + w.Weather.Wind*10, VY: r.FRange(-1.5, 1.5),
			Life: 14, Max: 14, Size: r.FRange(26, 40)})
		return
	}
}
