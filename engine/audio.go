package engine

import (
	"math"
	"strings"
	"sync"
)

// SampleRate of all audio. Platforms output 16-bit stereo at this rate.
const SampleRate = 44100

// Sound is a mono sample buffer in [-1,1].
type Sound struct{ S []float32 }

type voice struct {
	s         *Sound
	pos, rate float64
	vol, pan  float32
}

type loopVoice struct {
	s           *Sound
	pos         int
	vol, target float32
}

// Mixer mixes sound effects, ambient loops and a music sequencer.
// It is safe to call from the game thread while the platform pulls audio.
type Mixer struct {
	mu                      sync.Mutex
	voices                  []*voice
	loops                   map[string]*loopVoice
	Master, Music, Sfx, Amb float32
	cur, next               *Sequencer
	fade                    float32
	MusicDuck               float32
}

func NewMixer() *Mixer {
	return &Mixer{loops: map[string]*loopVoice{}, Master: 0.8, Music: 0.6, Sfx: 0.8, Amb: 0.7, MusicDuck: 1}
}

// Play starts a one-shot sound. pan is -1 (left) .. 1 (right), pitch 1 = normal.
func (m *Mixer) Play(s *Sound, vol, pan, pitch float32) {
	if s == nil || vol <= 0.001 {
		return
	}
	m.mu.Lock()
	if len(m.voices) < 48 {
		m.voices = append(m.voices, &voice{s: s, rate: float64(pitch), vol: vol, pan: pan})
	}
	m.mu.Unlock()
}

// SetLoop fades an ambient loop towards a target volume (0 stops it).
func (m *Mixer) SetLoop(name string, s *Sound, target float32) {
	m.mu.Lock()
	l := m.loops[name]
	if l == nil {
		if target <= 0 || s == nil {
			m.mu.Unlock()
			return
		}
		l = &loopVoice{s: s}
		m.loops[name] = l
	}
	l.target = target
	m.mu.Unlock()
}

// PlayMusic crossfades to a new track (nil fades out).
func (m *Mixer) PlayMusic(t *Track) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cur != nil && t != nil && m.cur.track == t {
		m.next = nil
		return
	}
	if m.next != nil && m.next.track == t {
		return
	}
	if t == nil {
		m.next = nil
		m.fade = -1
		return
	}
	m.next = NewSequencer(t)
	if m.cur == nil {
		m.cur, m.next = m.next, nil
		m.fade = 0
	}
}

func (m *Mixer) CurrentTrack() *Track {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.next != nil {
		return m.next.track
	}
	if m.cur != nil {
		return m.cur.track
	}
	return nil
}

// Fill writes interleaved stereo int16 samples.
func (m *Mixer) Fill(out []int16) {
	m.mu.Lock()
	defer m.mu.Unlock()
	frames := len(out) / 2
	fadeStep := float32(1.0 / (SampleRate * 1.5))
	for f := 0; f < frames; f++ {
		var l, r float32
		// effects
		for _, v := range m.voices {
			i := int(v.pos)
			if i >= len(v.s.S) {
				continue
			}
			s := v.s.S[i] * v.vol * m.Sfx
			l += s * (1 - max32(v.pan, 0))
			r += s * (1 + min32(v.pan, 0))
			v.pos += v.rate
		}
		// ambient loops
		for _, lv := range m.loops {
			if lv.vol != lv.target {
				if lv.vol < lv.target {
					lv.vol = min32(lv.target, lv.vol+0.00003)
				} else {
					lv.vol = max32(lv.target, lv.vol-0.00003)
				}
			}
			if lv.vol <= 0 || len(lv.s.S) == 0 {
				continue
			}
			s := lv.s.S[lv.pos] * lv.vol * m.Amb
			lv.pos++
			if lv.pos >= len(lv.s.S) {
				lv.pos = 0
			}
			l += s
			r += s
		}
		// music with crossfade
		if m.cur != nil {
			gain := m.Music * m.MusicDuck
			if m.next != nil || m.fade < 0 {
				m.fade -= fadeStep
				if m.fade <= -1 {
					m.cur = m.next
					m.next = nil
					m.fade = 0
				}
			} else if m.fade < 0 {
				m.fade = 0
			}
			if m.cur != nil {
				fg := float32(1)
				if m.fade < 0 {
					fg = 1 + m.fade
				}
				ml, mr := m.cur.Sample()
				l += ml * gain * fg
				r += mr * gain * fg
			}
		} else if m.next != nil {
			m.cur, m.next = m.next, nil
		}
		l *= m.Master
		r *= m.Master
		out[2*f] = toI16(l)
		out[2*f+1] = toI16(r)
	}
	// drop finished voices
	n := 0
	for _, v := range m.voices {
		if int(v.pos) < len(v.s.S) {
			m.voices[n] = v
			n++
		}
	}
	m.voices = m.voices[:n]
	for k, lv := range m.loops {
		if lv.vol <= 0 && lv.target <= 0 {
			delete(m.loops, k)
		}
	}
}

func toI16(v float32) int16 {
	// soft clip
	if v > 1 || v < -1 {
		v = float32(math.Tanh(float64(v)))
	}
	return int16(v * 32000)
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// Sound synthesis helpers (all sounds in the game are generated, none sampled).

type Wave int

const (
	Sine Wave = iota
	Square
	Triangle
	Saw
	Noise
)

func osc(w Wave, phase float64, rnd *Rand) float64 {
	p := phase - math.Floor(phase)
	switch w {
	case Square:
		if p < 0.5 {
			return 1
		}
		return -1
	case Triangle:
		return 4*math.Abs(p-0.5) - 1
	case Saw:
		return 2*p - 1
	case Noise:
		return rnd.Float()*2 - 1
	}
	return math.Sin(2 * math.Pi * p)
}

// Tone synthesises a note with an exponential frequency sweep and an
// attack/decay envelope.
func Tone(w Wave, f0, f1, dur, attack, vol float64) *Sound {
	n := int(dur * SampleRate)
	s := &Sound{S: make([]float32, n)}
	rnd := NewRand(uint64(f0*1000) + 7)
	ph := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		f := f0 * math.Pow(f1/f0, t)
		ph += f / SampleRate
		env := 1.0
		at := float64(i) / SampleRate
		if at < attack {
			env = at / attack
		}
		env *= math.Pow(1-t, 2)
		s.S[i] = float32(osc(w, ph, rnd) * env * vol)
	}
	return s
}

// NoiseBurst synthesises filtered noise; cutoff in 0..1 (1 = bright).
func NoiseBurst(dur, attack, vol, cutoff0, cutoff1 float64, seed uint64) *Sound {
	n := int(dur * SampleRate)
	s := &Sound{S: make([]float32, n)}
	rnd := NewRand(seed)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		c := cutoff0 + (cutoff1-cutoff0)*t
		lp += (rnd.Float()*2 - 1 - lp) * c
		env := math.Pow(1-t, 2)
		if at := float64(i) / SampleRate; at < attack {
			env *= at / attack
		}
		s.S[i] = float32(lp * env * vol)
	}
	return s
}

// Bell synthesises an inharmonic metallic strike (anvils, chapel bell).
func Bell(f, dur float64, ratios []float64) *Sound {
	vol := 0.4
	n := int(dur * SampleRate)
	s := &Sound{S: make([]float32, n)}
	for i := 0; i < n; i++ {
		t := float64(i) / SampleRate
		v := 0.0
		for k, r := range ratios {
			v += math.Sin(2*math.Pi*f*r*t) * math.Exp(-t*(2.5+float64(k)*1.6)/dur*2) / float64(k+1)
		}
		s.S[i] = float32(v * vol)
	}
	return s
}

// MixSounds overlays sounds (with offsets in seconds).
func MixSounds(parts []*Sound, offsets []float64) *Sound {
	n := 0
	for i, p := range parts {
		n = max(n, int(offsets[i]*SampleRate)+len(p.S))
	}
	s := &Sound{S: make([]float32, n)}
	for i, p := range parts {
		o := int(offsets[i] * SampleRate)
		for j, v := range p.S {
			s.S[o+j] += v
		}
	}
	return s
}

// LoopNoise makes a seamless ambient noise loop (rain, wind, crowd murmur).
func LoopNoise(dur, vol, cutoff float64, modRate float64, seed uint64) *Sound {
	n := int(dur * SampleRate)
	s := &Sound{S: make([]float32, n)}
	rnd := NewRand(seed)
	lp, lp2 := 0.0, 0.0
	for i := 0; i < n; i++ {
		lp += (rnd.Float()*2 - 1 - lp) * cutoff
		lp2 += (lp - lp2) * cutoff
		mod := 0.75 + 0.25*math.Sin(2*math.Pi*modRate*float64(i)/float64(n))
		s.S[i] = float32(lp2 * vol * mod * 3)
	}
	// crossfade the ends
	fade := SampleRate / 4
	for i := 0; i < fade && i < n/2; i++ {
		t := float32(i) / float32(fade)
		a, b := s.S[i], s.S[n-fade+i]
		s.S[n-fade+i] = b*(1-t) + a*t
	}
	s.S = s.S[fade:]
	return s
}

// ---------------------------------------------------------------------------
// Music sequencer. Tracks are original compositions written as note text.

type Inst int

const (
	Pluck Inst = iota // Karplus-Strong lute/harp
	Flute
	Bass
	Lead
	Pad
	Kick
	Hat
	Snare
)

type Channel struct {
	Inst  Inst
	Vol   float64
	Pan   float64
	Notes []int // midi note, -1 rest, -2 hold
}

type Track struct {
	Name         string
	BPM          float64
	StepsPerBeat int
	Channels     []Channel
	Steps        int
}

// NoteNum parses "C4", "F#3", "Bb2"; "." rest; "-" hold.
func NoteNum(tok string) int {
	if tok == "." || tok == "" {
		return -1
	}
	if tok == "-" {
		return -2
	}
	base := map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}[tok[0]]
	i := 1
	if i < len(tok) && tok[i] == '#' {
		base++
		i++
	} else if i < len(tok) && tok[i] == 'b' {
		base--
		i++
	}
	oct := 4
	if i < len(tok) {
		oct = int(tok[i] - '0')
	}
	return 12*(oct+1) + base
}

// Pattern converts a space-separated note string to a note slice.
func Pattern(s string) []int {
	var out []int
	for _, tok := range strings.Fields(s) {
		out = append(out, NoteNum(tok))
	}
	return out
}

func NewTrack(name string, bpm float64, spb int, chans ...Channel) *Track {
	t := &Track{Name: name, BPM: bpm, StepsPerBeat: spb, Channels: chans}
	for _, c := range chans {
		t.Steps = max(t.Steps, len(c.Notes))
	}
	return t
}

type mvoice struct {
	inst  Inst
	freq  float64
	t     float64
	gate  float64
	ph    float64
	ks    []float32
	ksi   int
	vol   float64
	pan   float64
	alive bool
	lp    float64
}

type Sequencer struct {
	track    *Track
	step     int
	sample   int
	perStep  int
	voices   []*mvoice
	chanLast []*mvoice
	rnd      *Rand
}

func NewSequencer(t *Track) *Sequencer {
	return &Sequencer{track: t, perStep: int(SampleRate * 60 / (t.BPM * float64(t.StepsPerBeat))),
		chanLast: make([]*mvoice, len(t.Channels)), rnd: NewRand(42), sample: -1}
}

func midiFreq(n int) float64 { return 440 * math.Pow(2, float64(n-69)/12) }

func (s *Sequencer) trigger() {
	t := s.track
	for ci, ch := range t.Channels {
		if len(ch.Notes) == 0 {
			continue
		}
		n := ch.Notes[s.step%len(ch.Notes)]
		if n == -2 {
			if v := s.chanLast[ci]; v != nil {
				v.gate += float64(s.perStep) / SampleRate
			}
			continue
		}
		if n < 0 {
			continue
		}
		v := &mvoice{inst: ch.Inst, freq: midiFreq(n), gate: float64(s.perStep) / SampleRate * 0.9, vol: ch.Vol, pan: ch.Pan, alive: true}
		if ch.Inst == Pluck {
			l := int(SampleRate / v.freq)
			v.ks = make([]float32, max(l, 2))
			for i := range v.ks {
				v.ks[i] = float32(s.rnd.Float()*2 - 1)
			}
		}
		s.chanLast[ci] = v
		s.voices = append(s.voices, v)
	}
	if len(s.voices) > 24 {
		s.voices = s.voices[len(s.voices)-24:]
	}
}

// Sample returns the next stereo music sample.
func (s *Sequencer) Sample() (float32, float32) {
	s.sample++
	if s.sample%s.perStep == 0 {
		s.trigger()
		s.step++
		if s.step >= s.track.Steps {
			s.step = 0
		}
	}
	var l, r float64
	dt := 1.0 / SampleRate
	alive := 0
	for _, v := range s.voices {
		if !v.alive {
			continue
		}
		var out float64
		switch v.inst {
		case Pluck:
			i := v.ksi
			j := (i + 1) % len(v.ks)
			o := v.ks[i]
			v.ks[i] = (v.ks[i] + v.ks[j]) * 0.4985
			v.ksi = j
			out = float64(o) * 0.9
			if v.t > 3 {
				v.alive = false
			}
		case Flute:
			vib := 1 + 0.006*math.Sin(2*math.Pi*5.2*v.t)
			v.ph += v.freq * vib * dt
			env := math.Min(1, v.t/0.06)
			if v.t > v.gate {
				env *= math.Max(0, 1-(v.t-v.gate)/0.12)
				if v.t > v.gate+0.12 {
					v.alive = false
				}
			}
			out = (math.Sin(2*math.Pi*v.ph) + 0.18*math.Sin(4*math.Pi*v.ph)) * env * 0.6
		case Bass:
			v.ph += v.freq * dt
			env := math.Exp(-v.t * 2.2)
			if v.t > v.gate+0.05 {
				v.alive = false
			}
			out = osc(Triangle, v.ph, s.rnd) * env
		case Lead:
			v.ph += v.freq * dt
			p := v.ph - math.Floor(v.ph)
			sq := -1.0
			if p < 0.25 {
				sq = 1
			}
			env := math.Min(1, v.t/0.01) * math.Exp(-v.t*1.5)
			if v.t > v.gate {
				env *= math.Max(0, 1-(v.t-v.gate)/0.05)
				if v.t > v.gate+0.05 {
					v.alive = false
				}
			}
			v.lp += (sq - v.lp) * 0.25
			out = v.lp * env * 0.35
		case Pad:
			v.ph += v.freq * dt
			env := math.Min(1, v.t/0.4)
			if v.t > v.gate {
				env *= math.Max(0, 1-(v.t-v.gate)/0.6)
				if v.t > v.gate+0.6 {
					v.alive = false
				}
			}
			out = (osc(Triangle, v.ph, s.rnd) + osc(Triangle, v.ph*1.004, s.rnd)) * 0.4 * env
		case Kick:
			f := 50 + 110*math.Exp(-v.t*30)
			v.ph += f * dt
			out = math.Sin(2*math.Pi*v.ph) * math.Exp(-v.t*9)
			if v.t > 0.4 {
				v.alive = false
			}
		case Hat:
			out = (s.rnd.Float()*2 - 1) * math.Exp(-v.t*60) * 0.4
			if v.t > 0.1 {
				v.alive = false
			}
		case Snare:
			v.ph += 180 * dt
			out = ((s.rnd.Float()*2-1)*0.7 + 0.3*math.Sin(2*math.Pi*v.ph)) * math.Exp(-v.t*18)
			if v.t > 0.25 {
				v.alive = false
			}
		}
		v.t += dt
		out *= v.vol
		l += out * (1 - math.Max(v.pan, 0))
		r += out * (1 + math.Min(v.pan, 0))
		alive++
	}
	if alive == 0 && len(s.voices) > 0 {
		s.voices = s.voices[:0]
	}
	return float32(l * 0.5), float32(r * 0.5)
}

// Echo returns the sound with n repeats, each delay seconds after the last
// and gain times as loud: a cave's or a pass's answer.
func Echo(s *Sound, delay, gain float64, n int) *Sound {
	if s == nil {
		return nil
	}
	d := int(delay * SampleRate)
	out := make([]float32, len(s.S)+d*n)
	g := float32(1)
	for k := 0; k <= n; k++ {
		off := k * d
		for i, v := range s.S {
			out[off+i] += v * g
		}
		g *= float32(gain)
	}
	return &Sound{S: out}
}

// LowPass returns the sound through a one-pole filter: what comes through a
// wall, or from deep in the trees.
func LowPass(s *Sound, cutoff float64) *Sound {
	if s == nil {
		return nil
	}
	a := float32(1 - math.Exp(-2*math.Pi*cutoff/SampleRate))
	out := make([]float32, len(s.S))
	var y float32
	for i, v := range s.S {
		y += a * (v - y)
		out[i] = y
	}
	return &Sound{S: out}
}
