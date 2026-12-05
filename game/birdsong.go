package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Birdsong. Spring and summer mornings open with the dawn chorus, thick
// with blackbirds and thrushes from first light till eight; through the
// day there's a song now and then, and the blackbirds start up again in
// the long summer evenings. In autumn and winter it's the robin, singing
// thin and sweet from a bare branch. Quiet in the rain and indoors.

// blackbirdSong: a fluting phrase of a few gliding notes.
func blackbirdSong(v int) *e.Sound {
	phrases := [][]float64{{1800, 2200, 1650, 2400, 2000}, {2100, 1700, 2600, 2300, 1900, 2500}, {1600, 2000, 2400, 2200}}
	ph := phrases[v%len(phrases)]
	var parts []*e.Sound
	var offs []float64
	t := 0.0
	for i, f := range ph {
		d := 0.09 + 0.05*float64(i%2)
		parts = append(parts, e.Tone(e.Sine, f, f*(1.06-0.12*float64(i%2)), d, 0.006, 0.05))
		offs = append(offs, t)
		t += d + 0.03
	}
	return e.MixSounds(parts, offs)
}

// robinSong: a thin, high, wavering trill.
func robinSong(v int) *e.Sound {
	s := &e.Sound{S: make([]float32, int(0.9*e.SampleRate))}
	ph := 0.0
	base := 3600.0 + float64(v)*300
	for i := range s.S {
		t := float64(i) / float64(len(s.S))
		f := base + 700*math.Sin(t*math.Pi*7+float64(v)) + 300*math.Sin(t*math.Pi*31)
		ph += f / e.SampleRate
		env := math.Min(1, t*12) * math.Min(1, (1-t)*4) * (0.6 + 0.4*math.Sin(t*math.Pi*9))
		s.S[i] = float32(math.Sin(2*math.Pi*ph) * env * 0.035)
	}
	return s
}

// birdsongTick runs once a game minute.
func (w *World) birdsongTick() {
	p := w.Player
	if p == nil || p.Map == nil || p.Map.Indoor || p.Map.Under || w.Weather.Rain > 0.3 || w.Weather.Kind == WStorm {
		return
	}
	h, s := w.Hour(), w.Season()
	rise, set := w.sunTimes()
	odds, song := 0.0, "blackbird"
	switch {
	case s <= 1 && h >= rise-1 && h < rise+2:
		odds = 0.4 // the dawn chorus, from first light
	case s <= 1 && h >= set-1.5 && h < set+0.5:
		odds = 0.15 // the evening song
	case s <= 1 && h >= rise+2 && h < set-1.5:
		odds = 0.06
	case s >= 2 && h >= rise && h < set-0.5:
		odds, song = 0.05, "robin"
	}
	if odds == 0 || !w.amb().Chance(odds) {
		return
	}
	if t := w.treeAround(p, 2*TS, 14*TS); t != nil {
		w.soundAt(song, t.Map, t.X, t.Y-40)
	}
}
