package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// All sound in the game is synthesised at startup and all music is original,
// written below as note patterns for the built-in sequencer.

var sfx map[string][]*e.Sound
var loops map[string]*e.Sound
var Tracks map[string]*e.Track

func initAudio() {
	if sfx != nil {
		return
	}
	sfx = map[string][]*e.Sound{}
	add := func(name string, s ...*e.Sound) { sfx[name] = append(sfx[name], s...) }
	mix := func(p ...*e.Sound) *e.Sound {
		off := make([]float64, len(p))
		return e.MixSounds(p, off)
	}
	add("swing", e.NoiseBurst(0.14, 0.02, 0.35, 0.9, 0.2, 1), e.NoiseBurst(0.16, 0.03, 0.32, 0.8, 0.15, 2))
	add("hit", mix(e.Tone(e.Sine, 160, 50, 0.14, 0.002, 0.8), e.NoiseBurst(0.07, 0.001, 0.5, 0.7, 0.2, 3)))
	add("clang", e.Bell(880, 0.5, []float64{1, 2.76, 5.4, 8.93}), e.Bell(830, 0.5, []float64{1, 2.71, 5.2, 8.6}))
	add("thwack", mix(e.Tone(e.Sine, 110, 60, 0.12, 0.002, 0.6), e.NoiseBurst(0.08, 0.001, 0.4, 0.3, 0.1, 4)))
	add("chop", mix(e.Tone(e.Triangle, 220, 90, 0.1, 0.001, 0.6), e.NoiseBurst(0.09, 0.001, 0.45, 0.5, 0.2, 5)))
	add("clink", e.Bell(1900, 0.18, []float64{1, 2.4, 4.1}))
	add("coin", e.MixSounds([]*e.Sound{e.Tone(e.Square, 1320, 1320, 0.07, 0.002, 0.18), e.Tone(e.Square, 1760, 1760, 0.12, 0.002, 0.18)}, []float64{0, 0.06}))
	add("pickup", e.Tone(e.Triangle, 520, 980, 0.1, 0.003, 0.35))
	// a baby's cry: soft and short, so it never grates (infancy.go)
	add("cry", e.MixSounds([]*e.Sound{e.Tone(e.Triangle, 620, 520, 0.32, 0.04, 0.09), e.Tone(e.Triangle, 560, 470, 0.36, 0.05, 0.08)}, []float64{0, 0.36}))
	add("coo", e.Tone(e.Sine, 440, 620, 0.22, 0.03, 0.08))
	add("whoosh", e.NoiseBurst(0.25, 0.04, 0.35, 0.15, 0.6, 6))
	add("parry", mix(e.Bell(2400, 0.4, []float64{1, 2.2, 3.7}), e.NoiseBurst(0.06, 0.001, 0.4, 0.9, 0.5, 7)))
	add("block", mix(e.Tone(e.Sine, 140, 90, 0.1, 0.001, 0.5), e.Bell(1400, 0.15, []float64{1, 2.5})))
	add("fire", e.NoiseBurst(0.45, 0.02, 0.45, 0.25, 0.05, 8))
	add("ice", e.Bell(2600, 0.3, []float64{1, 1.5, 2.25, 3.1}))
	add("zap", mix(e.Tone(e.Square, 1400, 180, 0.18, 0.001, 0.25), e.NoiseBurst(0.15, 0.001, 0.3, 0.9, 0.9, 9)))
	add("light", mix(e.Tone(e.Sine, 880, 1320, 0.4, 0.01, 0.3), e.Tone(e.Sine, 1320, 1760, 0.4, 0.02, 0.2)))
	add("rumble", e.NoiseBurst(0.6, 0.01, 0.8, 0.05, 0.02, 10))
	add("levelup", e.MixSounds([]*e.Sound{e.Tone(e.Triangle, 523, 523, 0.15, 0.002, 0.3), e.Tone(e.Triangle, 659, 659, 0.15, 0.002, 0.3), e.Tone(e.Triangle, 784, 784, 0.15, 0.002, 0.3), e.Tone(e.Triangle, 1046, 1046, 0.35, 0.002, 0.3)}, []float64{0, 0.08, 0.16, 0.24}))
	add("bell", e.Bell(196, 4.0, []float64{1, 2, 2.4, 3, 4.2, 5.4}))
	add("thunder", e.NoiseBurst(2.4, 0.05, 1.0, 0.03, 0.008, 11))
	// SIN: a deep, dissonant bell chord under a rising breath of noise
	add("sin", e.MixSounds([]*e.Sound{e.Bell(73.4, 3.0, []float64{1, 2.01, 2.97, 4.2}), e.Bell(103.8, 3.0, []float64{1, 2.4, 3.1}), e.Tone(e.Sine, 55, 41, 2.5, 0.2, 0.5), e.NoiseBurst(1.6, 0.9, 0.5, 0.04, 0.3, 12)}, []float64{0, 0.12, 0, 0.3}))
	howl := &e.Sound{S: make([]float32, int(1.3*e.SampleRate))}
	ph := 0.0
	for i := range howl.S {
		t := float64(i) / float64(len(howl.S))
		f := 320 + 220*math.Sin(t*math.Pi) + 6*math.Sin(float64(i)/e.SampleRate*2*math.Pi*6)
		ph += f / e.SampleRate
		howl.S[i] = float32(math.Sin(2*math.Pi*ph) * math.Sin(t*math.Pi) * 0.3)
	}
	add("howl", howl)
	add("growl", mix(e.NoiseBurst(0.35, 0.05, 0.4, 0.04, 0.03, 12), e.Tone(e.Saw, 70, 60, 0.35, 0.05, 0.2)))
	add("bark", e.MixSounds([]*e.Sound{mix(e.Tone(e.Saw, 420, 230, 0.11, 0.004, 0.32), e.NoiseBurst(0.09, 0.002, 0.3, 0.45, 0.2, 17)),
		mix(e.Tone(e.Saw, 400, 220, 0.11, 0.004, 0.3), e.NoiseBurst(0.09, 0.002, 0.3, 0.45, 0.2, 18))}, []float64{0, 0.17}))
	add("yip", e.MixSounds([]*e.Sound{e.Tone(e.Triangle, 900, 1450, 0.07, 0.002, 0.3), e.Tone(e.Triangle, 950, 1500, 0.07, 0.002, 0.28)}, []float64{0, 0.12}))
	meow := &e.Sound{S: make([]float32, int(0.5*e.SampleRate))}
	mph := 0.0
	for i := range meow.S {
		t := float64(i) / float64(len(meow.S))
		f := 520 + 360*math.Sin(t*math.Pi*0.9) - 120*t
		mph += f / e.SampleRate
		env := math.Sin(t*math.Pi) * (0.7 + 0.3*math.Sin(t*math.Pi*2))
		meow.S[i] = float32((math.Sin(2*math.Pi*mph) + 0.35*math.Sin(4*math.Pi*mph) + 0.15*math.Sin(6*math.Pi*mph)) * env * 0.18)
	}
	add("meow", meow)
	add("caw", e.MixSounds([]*e.Sound{e.Tone(e.Saw, 520, 380, 0.16, 0.005, 0.14), e.Tone(e.Noise, 900, 600, 0.12, 0.002, 0.05), e.Tone(e.Saw, 500, 360, 0.18, 0.005, 0.13)}, []float64{0, 0.02, 0.26}))
	add("bleat", e.MixSounds([]*e.Sound{e.Tone(e.Saw, 330, 300, 0.12, 0.01, 0.12), e.Tone(e.Saw, 360, 310, 0.12, 0.005, 0.12), e.Tone(e.Saw, 340, 260, 0.22, 0.005, 0.12)}, []float64{0, 0.1, 0.2}))
	add("cluck", e.MixSounds([]*e.Sound{e.Tone(e.Square, 620, 480, 0.05, 0.002, 0.18), e.Tone(e.Square, 640, 500, 0.05, 0.002, 0.16), e.Tone(e.Square, 700, 420, 0.09, 0.002, 0.2)}, []float64{0, 0.09, 0.2}))
	add("hiss", e.NoiseBurst(0.6, 0.02, 0.3, 0.9, 0.6, 13))
	// a snore: a low rattling breath in, soft (snoring.go)
	add("snore", mix(e.Tone(e.Saw, 72, 58, 1.1, 0.35, 0.05), e.NoiseBurst(1.1, 0.4, 0.6, 0.05, 0.02, 41)), mix(e.Tone(e.Saw, 64, 52, 1.3, 0.4, 0.05), e.NoiseBurst(1.3, 0.45, 0.6, 0.04, 0.02, 42)))
	add("fall", mix(e.Tone(e.Sine, 90, 30, 0.6, 0.005, 0.8), e.NoiseBurst(0.5, 0.01, 0.4, 0.08, 0.02, 14)))
	chirp := func(seed uint64) *e.Sound {
		var p []*e.Sound
		var o []float64
		for i := 0; i < 3; i++ {
			p = append(p, e.Tone(e.Sine, 2600+float64(i)*200, 3400, 0.06, 0.005, 0.12))
			o = append(o, float64(i)*0.09+float64(seed%3)*0.02)
		}
		return e.MixSounds(p, o)
	}
	add("bird", chirp(1), chirp(2))
	add("owl", owlCall(0), owlCall(1))
	add("frog", frogCroak(0), frogCroak(1), frogCroak(2))
	add("cricket", cricketChirp(0), cricketChirp(1))
	add("handbell", handbell())
	add("baa", baa(0), baa(1), baa(2))
	add("honk", honkCall(0), honkCall(1))
	add("blackbird", blackbirdSong(0), blackbirdSong(1), blackbirdSong(2))
	add("robin", robinSong(0), robinSong(1))
	add("finch", finchSong(0), finchSong(1))
	add("twitter", twitterCall(0), twitterCall(1), twitterCall(2))
	add("drum", drumRoll(0), drumRoll(1))
	add("coo", cooCall(0), cooCall(1))
	add("kok", kokCall(0), kokCall(1))
	add("cronk", cronkCall(0), cronkCall(1))
	add("chack", chackCall(0), chackCall(1))
	add("kek", kekCall(0), kekCall(1))
	add("mew", mewCall(0), mewCall(1))
	add("gull", gullCall(0), gullCall(1))
	add("step", e.NoiseBurst(0.04, 0.002, 0.12, 0.3, 0.05, 15), e.NoiseBurst(0.04, 0.002, 0.12, 0.25, 0.05, 16))
	addStepSounds(add)
	add("ui", e.Tone(e.Square, 880, 880, 0.04, 0.001, 0.12))
	add("ui2", e.Tone(e.Triangle, 660, 990, 0.07, 0.002, 0.25))
	add("door", e.NoiseBurst(0.22, 0.01, 0.2, 0.2, 0.05, 17))
	add("charge", e.Tone(e.Sine, 280, 640, 0.4, 0.05, 0.2))
	add("splash", e.NoiseBurst(0.3, 0.005, 0.4, 0.8, 0.2, 18))
	add("plop", mix(e.Tone(e.Sine, 520, 180, 0.08, 0.002, 0.12), e.NoiseBurst(0.08, 0.002, 0.08, 0.5, 0.2, 44)))
	add("talk", e.Tone(e.Square, 420, 420, 0.03, 0.001, 0.06), e.Tone(e.Square, 480, 480, 0.03, 0.001, 0.06), e.Tone(e.Square, 380, 380, 0.03, 0.001, 0.06))
	loops = map[string]*e.Sound{
		"rain":  e.LoopNoise(4, 0.35, 0.45, 2, 21),
		"wind":  e.LoopNoise(6, 0.25, 0.03, 1, 22),
		"crowd": e.LoopNoise(5, 0.25, 0.08, 4, 23),
		"fire":  e.LoopNoise(3, 0.12, 0.6, 9, 24),
	}
	addPlaceSounds(add)
	addPlaceLoops(loops)
	Tracks = map[string]*e.Track{
		"title": e.NewTrack("Everwoven", 76, 2,
			e.Channel{Inst: e.Flute, Vol: 0.5, Notes: e.Pattern("D5 - - A4 D5 - E5 - F#5 - - E5 D5 - - - G5 - - F#5 E5 - D5 - E5 - - - - - - - D5 - - A4 D5 - E5 - F#5 - A5 - B5 - A5 - G5 - F#5 - E5 - C#5 - D5 - - - - - - -")},
			e.Channel{Inst: e.Pluck, Vol: 0.35, Pan: -0.3, Notes: e.Pattern("D3 A3 D4 F#4 A4 F#4 D4 A3 G2 D3 G3 B3 D4 B3 G3 D3 D3 A3 D4 F#4 A4 F#4 D4 A3 A2 E3 A3 C#4 E4 C#4 A3 E3")},
			e.Channel{Inst: e.Pad, Vol: 0.18, Pan: 0.3, Notes: e.Pattern("D3 - - - - - - - G3 - - - - - - - D3 - - - - - - - A3 - - - - - - -")},
		),
		"village": e.NewTrack("Thistledown Morning", 100, 2,
			e.Channel{Inst: e.Flute, Vol: 0.42, Notes: e.Pattern("D5 - F#5 A5 B5 - A5 F#5 G5 - E5 - D5 E5 F#5 - D5 - F#5 A5 D6 - B5 A5 G5 F#5 E5 - D5 - - - A5 - B5 A5 F#5 - D5 - G5 - B5 - A5 - F#5 - E5 - F#5 G5 A5 - F#5 D5 E5 - - C#5 D5 - - -")},
			e.Channel{Inst: e.Pluck, Vol: 0.32, Pan: -0.35, Notes: e.Pattern("D3 A3 D4 F#4 A4 F#4 D4 A3 G2 D3 G3 B3 D4 B3 G3 D3 B2 F#3 B3 D4 F#4 D4 B3 F#3 A2 E3 A3 C#4 E4 C#4 A3 E3")},
			e.Channel{Inst: e.Bass, Vol: 0.4, Pan: 0.2, Notes: e.Pattern("D2 - - - D2 - A2 - G2 - - - G2 - D2 - B1 - - - B1 - F#2 - A1 - - - A1 - E2 -")},
		),
		"night": e.NewTrack("Lanterns over the Wend", 66, 2,
			e.Channel{Inst: e.Pluck, Vol: 0.3, Pan: -0.2, Notes: e.Pattern("A2 E3 A3 C4 E4 C4 A3 E3 F2 C3 F3 A3 C4 A3 F3 C3 C3 G3 C4 E4 G4 E4 C4 G3 G2 D3 G3 B3 D4 B3 G3 D3")},
			e.Channel{Inst: e.Pad, Vol: 0.16, Pan: 0.2, Notes: e.Pattern("A3 - - - - - - - F3 - - - - - - - C4 - - - - - - - G3 - - - - - - -")},
			e.Channel{Inst: e.Flute, Vol: 0.28, Notes: e.Pattern(". . . . E5 - D5 C5 B4 - - - . . . . . . . . C5 - D5 E5 D5 - - - . . . . A5 - G5 E5 F5 - E5 D5 C5 - - - . . . . B4 - C5 D5 E5 - - - A4 - - - . . . .")},
		),
		"tavern": e.NewTrack("The Gilded Kettle Jig", 132, 3,
			e.Channel{Inst: e.Lead, Vol: 0.36, Notes: e.Pattern("G4 B4 D5 G5 D5 B4 C5 E5 G5 E5 C5 A4 B4 D5 G5 D5 B4 G4 A4 C5 E5 D5 C5 A4 G4 B4 D5 G5 F#5 G5 E5 C5 A4 F#4 A4 D5 B4 G4 B4 A4 F#4 D4 G4 - - G4 - .")},
			e.Channel{Inst: e.Pluck, Vol: 0.4, Pan: -0.3, Notes: e.Pattern("G2 . . D3 . . C3 . . G2 . . G2 . . D3 . . D3 . . A2 . . G2 . . D3 . . C3 . . A2 . . D3 . . D2 . . G2 . . G2 . .")},
			e.Channel{Inst: e.Kick, Vol: 0.45, Notes: e.Pattern("C2 . . . . . C2 . . . . . C2 . . . . . C2 . . . . .")},
			e.Channel{Inst: e.Hat, Vol: 0.25, Pan: 0.3, Notes: e.Pattern(". . . C6 . C6 . . . C6 . . . . . C6 . C6 . . . C6 . .")},
		),
		"battle": e.NewTrack("Steel and Fang", 150, 2,
			e.Channel{Inst: e.Bass, Vol: 0.5, Notes: e.Pattern("E2 E2 E3 E2 E2 E3 E2 D3 C2 C2 C3 C2 C2 C3 C2 B2 A1 A1 A2 A1 A1 A2 A1 G2 B1 B1 B2 B1 B1 B2 D3 D#3")},
			e.Channel{Inst: e.Lead, Vol: 0.32, Pan: 0.15, Notes: e.Pattern("E5 - - B4 E5 - G5 - F#5 - E5 D5 E5 - - - C5 - - E5 A5 - G5 - F#5 - D#5 - B4 - - -")},
			e.Channel{Inst: e.Kick, Vol: 0.5, Notes: e.Pattern("C2 . . . C2 . . .")},
			e.Channel{Inst: e.Snare, Vol: 0.32, Notes: e.Pattern(". . C3 . . . C3 .")},
			e.Channel{Inst: e.Hat, Vol: 0.15, Pan: -0.3, Notes: e.Pattern("C6 C6 C6 C6 C6 C6 C6 C6")},
		),
		"mine": e.NewTrack("Singing Stones", 50, 2,
			e.Channel{Inst: e.Pad, Vol: 0.2, Notes: e.Pattern("E3 - - - - - - - - - - - - - - - C3 - - - - - - - - - - - - - - -")},
			e.Channel{Inst: e.Pluck, Vol: 0.25, Pan: 0.3, Notes: e.Pattern(". . . . B4 . . . . . . . . . G4 . . . . . . E5 . . . . . . . . D#5 .")},
			e.Channel{Inst: e.Bass, Vol: 0.3, Notes: e.Pattern("E2 - - - - - - - - - - - - - - - C2 - - - - - - - - - - - - - - -")},
		),
	}
}

// Sound plays a positional effect (a == nil for global sounds).
func (w *World) Sound(name string, a *Actor) {
	w.caption(name, a)
	if w.Sfx == nil {
		return
	}
	if a == nil {
		w.Sfx(name, 0, 0, nil, 1)
		return
	}
	w.Sfx(name, a.X, a.Y, a.Map, 1)
}

func (g *Game) playSfx(name string, x, y float64, m *Map, vol float32) {
	if g.Mix == nil {
		return
	}
	list := sfx[name]
	if len(list) == 0 {
		return
	}
	if g.sfxRng == nil {
		g.sfxRng = e.NewRand(0x50f7d1ce)
	}
	s := list[g.sfxRng.Intn(len(list))]
	pan := float32(0)
	p := g.W.Player
	if m != nil && p != nil {
		if m != p.Map {
			return
		}
		d := dist(x, y, p.X, p.Y)
		att := 1 - d/(16*TS)
		if att <= 0 {
			return
		}
		// muffle sounds from inside other buildings
		muffled := g.W.BuildingAt(m, x, y) != g.W.BuildingAt(p.Map, p.X, p.Y)
		if muffled {
			att *= 0.45
		}
		vol *= float32(att * att)
		pan = float32(e.Clamp((x-p.X)/(10*TS), -0.8, 0.8))
		// the place you're in shapes what you hear (acoustics.go)
		s = shapeSound(s, g.ms.env, muffled, d > 7*TS)
	}
	pitch := float32(0.94 + g.sfxRng.Float()*0.12)
	g.Mix.Play(s, vol, pan, pitch)
}

// updateMusic picks the score for the current situation.
func (g *Game) updateMusic() {
	if g.Mix == nil {
		return
	}
	w := g.W
	p := w.Player
	inside := g.playerBuilding()
	g.earTick()
	track, gain := g.pickMusic()
	g.ms.gain = gain
	if track == "" {
		g.Mix.PlayMusic(nil) // quiet (acoustics.go)
	} else {
		g.Mix.PlayMusic(Tracks[track])
	}
	// ambience
	rain := float32(0)
	if p.Map == w.Over {
		rain = float32(w.Weather.Rain)
		if inside != nil {
			rain *= 0.35
		}
	}
	g.Mix.SetLoop("rain", loops["rain"], rain*0.9)
	wind := float32(0)
	if p.Map == w.Over && inside == nil {
		wind = float32(w.Weather.Wind * 0.5)
	}
	g.Mix.SetLoop("wind", loops["wind"], wind)
	crowd := float32(0)
	if inside != nil && inside.Kind == BTavern {
		n := 0
		for _, a := range w.Actors {
			if a.Seat != nil && a.Seat.Bld == inside.ID {
				n++
			}
		}
		crowd = float32(math.Min(1, float64(n)/6)) * 0.6
	}
	g.Mix.SetLoop("crowd", loops["crowd"], crowd)
	fire := float32(0)
	for _, f := range w.Fires {
		if f.Map == p.Map {
			x, y := tileCenter(f.TX, f.TY)
			fire = float32(math.Max(float64(fire), 1-dist(x, y, p.X, p.Y)/(8*TS)))
		}
	}
	g.Mix.SetLoop("fire", loops["fire"], fire)
	// the water, the market, the wood in the wind, the sea
	g.Mix.SetLoop("water", loops["water"], g.ms.water)
	g.Mix.SetLoop("chatter", loops["chatter"], g.ms.chatter)
	leaves := float32(0)
	if g.ms.env == AcForest && inside == nil {
		leaves = float32(0.15 + w.Weather.Wind*0.5)
	}
	g.Mix.SetLoop("leaves", loops["leaves"], leaves)
	waves := float32(0)
	if g.ms.env == AcShip {
		waves = 0.6
		if g.ms.frames%240 == 0 {
			g.Mix.Play(sfx["creak"][0], 0.5, 0, 0.9+float32(g.ms.frames%7)*0.03)
		}
	}
	g.Mix.SetLoop("waves", loops["waves"], waves)
}

func (w *World) inCombat() bool {
	p := w.Player
	for _, a := range w.Actors {
		if a.Mon != nil && !a.Removed && a.Map == p.Map && a.Mon.Target == p && dist(a.X, a.Y, p.X, p.Y) < 9*TS {
			return true
		}
		if a.NPC != nil && a.Map == p.Map && a.NPC.Act != nil && (a.NPC.Act.Kind == ActPursue || (a.NPC.Act.Kind == ActRespond && a.NPC.Act.Target == p)) && dist(a.X, a.Y, p.X, p.Y) < 10*TS {
			return true
		}
	}
	return false
}

// Captions: what a sound is, for players who can't hear it.
type Caption struct {
	Text string
	T    float64
}

var captionText = map[string]string{
	"howl": "a wolf howls", "growl": "growling", "bark": "a dog barks", "meow": "a cat mews", "yip": "a fox yips", "cluck": "a hen clucks", "bleat": "a goat bleats", "caw": "crows caw", "hiss": "hissing", "thunder": "thunder", "bell": "a bell rings",
	"fire": "fire crackles", "splash": "splash", "door": "a door opens", "sin": "a deep resonance", "zap": "lightning crackles",
	"rumble": "stone rumbles", "snore": "someone snores", "clang": "hammer on anvil", "chop": "chopping wood", "fall": "something falls",
	"charge": "a charging roar", "levelup": "a bright chime", "parry": "steel rings", "ice": "ice cracks", "owl": "an owl hoots", "frog": "frogs croak", "cricket": "crickets chirp", "handbell": "a handbell rings", "baa": "a sheep bleats", "honk": "geese honk overhead", "blackbird": "a blackbird sings", "robin": "a robin sings",
	"finch": "a finch sings", "twitter": "small birds twitter", "drum": "a woodpecker drums", "coo": "a pigeon coos", "kok": "a pheasant calls", "cronk": "a deep croak overhead",
	"chack": "a magpie chatters", "kek": "a falcon cries", "mew": "a buzzard mews high up", "gull": "a gull cries",
	"hoof": "hooves", "neigh": "a horse whinnies", "saw": "sawing", "plane": "a plane on wood", "build": "hammering",
	"sizzle": "something sizzles", "cry": "a baby crying", "drip": "water drips", "creak": "timbers creak",
}

func (w *World) caption(name string, a *Actor) {
	if !w.CaptionsOn {
		return
	}
	t, ok := captionText[name]
	if !ok {
		return
	}
	if a != nil && w.Player != nil && (a.Map != w.Player.Map || dist(a.X, a.Y, w.Player.X, w.Player.Y) > 16*TS) {
		return
	}
	w.addCaption(t)
}

// addCaption shows (or refreshes) a sound caption.
func (w *World) addCaption(t string) {
	for i := range w.Captions {
		if w.Captions[i].Text == t {
			w.Captions[i].T = 2.5
			return
		}
	}
	w.Captions = append(w.Captions, Caption{Text: t, T: 2.5})
	if len(w.Captions) > 4 {
		w.Captions = w.Captions[1:]
	}
}
