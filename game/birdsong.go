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

// birdVoice: how a kind of bird is heard. Song birds sing (the dawn chorus,
// the evenings, the robin all winter); the rest call, through the day.
type birdVoice struct {
	Sound    string
	Song     bool // a singer, loudest at dawn in spring and summer
	Winter   bool // heard in autumn and winter too
	Overhead bool // heard from the sky, not a tree
}

var birdVoices = map[string]birdVoice{
	"blackbird":  {Sound: "blackbird", Song: true},
	"robin":      {Sound: "robin", Song: true, Winter: true},
	"chaffinch":  {Sound: "finch", Song: true},
	"goldfinch":  {Sound: "twitter", Song: true, Winter: true},
	"bluetit":    {Sound: "twitter", Song: true, Winter: true},
	"starling":   {Sound: "twitter", Song: true, Winter: true},
	"swallow":    {Sound: "twitter", Song: true, Overhead: true},
	"sparrow":    {Sound: "bird", Winter: true},
	"woodpecker": {Sound: "drum"},
	"woodpigeon": {Sound: "coo"},
	"dove":       {Sound: "coo"},
	"pheasant":   {Sound: "kok", Winter: true},
	"partridge":  {Sound: "kok", Winter: true},
	"crow":       {Sound: "caw", Winter: true},
	"raven":      {Sound: "cronk", Winter: true, Overhead: true},
	"magpie":     {Sound: "chack", Winter: true},
	"jay":        {Sound: "chack", Winter: true},
	"kestrel":    {Sound: "kek", Winter: true, Overhead: true},
	"falcon":     {Sound: "kek", Winter: true, Overhead: true},
	"buzzard":    {Sound: "mew", Winter: true, Overhead: true},
	"eagle":      {Sound: "mew", Winter: true, Overhead: true},
	"heron":      {Sound: "cronk", Winter: true, Overhead: true},
	"kingfisher": {Sound: "kek", Winter: true},
	"goose":      {Sound: "honk", Winter: true, Overhead: true},
	"crane":      {Sound: "honk", Overhead: true},
	"gull":       {Sound: "gull", Winter: true, Overhead: true},
}

// birdsHeard: which of the birds about you would be singing or calling
// now, weighted by how many of them there are (a rare kind is still heard
// now and then). No birds, no song.
func (w *World) birdsHeard(p *Actor, dawn, eve bool) (keys []string, wts []float64) {
	if w.Eco == nil {
		return nil, nil
	}
	ri := w.ecoRegionAt(p.Map, p.X, p.Y)
	if ri < 0 {
		return nil, nil
	}
	rg := w.Eco.Regions[ri]
	s := w.Season()
	for bi, b := range Birds {
		v, ok := birdVoices[b.Key]
		if !ok || bi >= len(rg.Birds) {
			continue
		}
		n := rg.Birds[bi].count()
		if n < 0.5 {
			continue
		}
		k := 1.0
		switch {
		case s >= 2 && !v.Winter:
			continue
		case s >= 2 && b.Key == "robin":
			k = 3 // the winter's singer
		case s >= 2 && v.Song:
			k = 0.3 // a call, not the song
		case s >= 2:
			k = 0.6
		case v.Song && dawn:
			k = 3
		case v.Song && eve:
			k = 1
			if b.Key != "blackbird" && b.Key != "robin" {
				k = 0.2
			}
		case !v.Song && (dawn || eve):
			k = 0.4
		}
		keys = append(keys, b.Key)
		wts = append(wts, k*math.Sqrt(n))
	}
	return keys, wts
}

// birdsongTick runs once a game minute.
func (w *World) birdsongTick() {
	p := w.Player
	if p == nil || p.Map == nil || p.Map.Indoor || p.Map.Under || w.Weather.Rain > 0.3 || w.Weather.Kind == WStorm {
		return
	}
	h, s := w.Hour(), w.Season()
	rise, set := w.sunTimes()
	odds, dawn, eve := 0.0, false, false
	switch {
	case s <= 1 && h >= rise-1 && h < rise+2:
		odds, dawn = 0.4, true // the dawn chorus, from first light
	case s <= 1 && h >= set-1.5 && h < set+0.5:
		odds, eve = 0.15, true // the evening song
	case s <= 1 && h >= rise+2 && h < set-1.5:
		odds = 0.07
	case s >= 2 && h >= rise && h < set-0.5:
		odds = 0.05
	}
	if odds == 0 || !w.amb().Chance(odds) {
		return
	}
	keys, wts := w.birdsHeard(p, dawn, eve)
	if len(keys) == 0 {
		return
	}
	tot := 0.0
	for _, v := range wts {
		tot += v
	}
	x := w.amb().Float() * tot
	key := keys[len(keys)-1]
	for i, v := range wts {
		if x < v {
			key = keys[i]
			break
		}
		x -= v
	}
	v := birdVoices[key]
	if lb := w.liveBirdOf(key); lb != nil {
		// the very bird you can see
		w.soundAt(v.Sound, p.Map, lb.X, lb.Y-(lb.H-p.Map.GroundY(lb.X, lb.Y))/kV)
	} else if v.Overhead {
		a := w.amb().Float() * 2 * math.Pi
		w.soundAt(v.Sound, p.Map, p.X+math.Cos(a)*5*TS, p.Y+math.Sin(a)*5*TS-3*TS)
	} else if t := w.treeAround(p, 2*TS, 14*TS); t != nil {
		w.soundAt(v.Sound, t.Map, t.X, t.Y-40)
	} else {
		return
	}
	w.birdNoted(key, "heard")
}

// glide: one note sliding from f0 to f1, with a little vibrato.
func glide(f0, f1, dur, vib, vol float64, wave func(ph float64) float64) *e.Sound {
	s := &e.Sound{S: make([]float32, int(dur*e.SampleRate))}
	ph := 0.0
	for i := range s.S {
		t := float64(i) / float64(len(s.S))
		f := f0 + (f1-f0)*t
		f *= 1 + vib*math.Sin(t*math.Pi*18)
		ph += f / e.SampleRate
		env := math.Min(1, t*20) * math.Min(1, (1-t)*6)
		s.S[i] = float32(wave(ph) * env * vol)
	}
	return s
}

func sine(ph float64) float64 { return math.Sin(2 * math.Pi * ph) }

// harsh: a buzzy, croaking wave for crows and herons.
func harsh(ph float64) float64 {
	x := ph - math.Floor(ph)
	return (2*x - 1) * (0.7 + 0.3*math.Sin(2*math.Pi*ph*0.25))
}

// seq: notes one after another, with gaps.
func seq(notes []*e.Sound, gap float64) *e.Sound {
	var offs []float64
	t := 0.0
	for _, n := range notes {
		offs = append(offs, t)
		t += float64(len(n.S))/e.SampleRate + gap
	}
	return e.MixSounds(notes, offs)
}

// finchSong: a run of quick notes falling away into a flourish.
func finchSong(v int) *e.Sound {
	var ns []*e.Sound
	f := 4200.0 + float64(v)*150
	for i := 0; i < 9; i++ {
		ns = append(ns, glide(f, f*0.93, 0.045, 0, 0.05, sine))
		f *= 0.96
	}
	ns = append(ns, glide(f*1.2, f*0.7, 0.16, 0.02, 0.06, sine))
	return seq(ns, 0.02)
}

// twitter: thin, quick twittering, a little different each time.
func twitterCall(v int) *e.Sound {
	var ns []*e.Sound
	for i := 0; i < 6+v; i++ {
		f := 5000 + float64((i*7+v*3)%5)*350
		ns = append(ns, glide(f, f*(0.85+0.1*float64(i%3)), 0.035, 0.03, 0.04, sine))
	}
	return seq(ns, 0.025)
}

// drum: a woodpecker's roll on dead wood.
func drumRoll(v int) *e.Sound {
	var ns []*e.Sound
	for i := 0; i < 14+v*3; i++ {
		ns = append(ns, e.NoiseBurst(0.012, 0.001, 0.25, 0.35, 0.15, uint64(60+i)))
	}
	return seq(ns, 0.035)
}

// coo: the pigeon's soft five-note phrase.
func cooCall(v int) *e.Sound {
	f := 420.0 + float64(v)*30
	return seq([]*e.Sound{glide(f, f*0.95, 0.28, 0.01, 0.12, sine), glide(f*1.05, f, 0.4, 0.01, 0.13, sine), glide(f, f*0.95, 0.22, 0.01, 0.11, sine), glide(f*0.98, f*0.92, 0.22, 0.01, 0.1, sine), glide(f*0.95, f*0.85, 0.3, 0.01, 0.08, sine)}, 0.08)
}

// kok: a cock pheasant's loud double crow.
func kokCall(v int) *e.Sound {
	f := 900.0 + float64(v)*60
	return seq([]*e.Sound{glide(f, f*0.8, 0.12, 0, 0.12, harsh), glide(f*1.05, f*0.75, 0.16, 0, 0.12, harsh)}, 0.06)
}

// cronk: a deep croak (raven, heron).
func cronkCall(v int) *e.Sound {
	f := 240.0 + float64(v)*30
	return seq([]*e.Sound{glide(f, f*0.85, 0.2, 0.04, 0.14, harsh), glide(f*0.95, f*0.8, 0.22, 0.04, 0.12, harsh)}, 0.18)
}

// chack: a magpie's or jay's harsh chatter.
func chackCall(v int) *e.Sound {
	var ns []*e.Sound
	for i := 0; i < 5+v; i++ {
		ns = append(ns, e.MixSounds([]*e.Sound{glide(1400, 1100, 0.05, 0, 0.08, harsh), e.NoiseBurst(0.05, 0.002, 0.08, 0.6, 0.15, uint64(80+i))}, []float64{0, 0}))
	}
	return seq(ns, 0.04)
}

// kek: a falcon's sharp repeated cry.
func kekCall(v int) *e.Sound {
	var ns []*e.Sound
	for i := 0; i < 5+v; i++ {
		ns = append(ns, glide(2600, 2300, 0.07, 0, 0.07, sine))
	}
	return seq(ns, 0.06)
}

// mew: a buzzard's (or eagle's) long falling mew.
func mewCall(v int) *e.Sound {
	f := 1900.0 + float64(v)*120
	return glide(f, f*0.62, 0.9, 0.012, 0.09, sine)
}

// gull: a gull's laughing cry.
func gullCall(v int) *e.Sound {
	var ns []*e.Sound
	ns = append(ns, glide(1500, 2100, 0.3, 0.02, 0.09, harsh))
	for i := 0; i < 3+v; i++ {
		ns = append(ns, glide(1700, 1300, 0.11, 0, 0.08, harsh))
	}
	return seq(ns, 0.05)
}
