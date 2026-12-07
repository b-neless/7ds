package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The valley after dark. Owls call from the trees all year (more in the
// autumn, when the young ones are claiming ground); frogs croak along the
// water on spring and summer evenings; crickets chirp in the warm grass on
// summer nights; and at dusk from spring to autumn bats come out to jink
// after moths round the trees and eaves. None of it in the rain, and none
// of it indoors. All of it is ambience: the ambient RNG only.

// owlCall: a tawny owl's "hoo ... hoo-hoo-hooo".
func owlCall(v int) *e.Sound {
	note := func(dur, f float64, trem float64) *e.Sound {
		s := &e.Sound{S: make([]float32, int(dur*e.SampleRate))}
		ph := 0.0
		for i := range s.S {
			t := float64(i) / float64(len(s.S))
			fr := f * (1 + 0.04*math.Sin(t*math.Pi) - 0.05*t)
			ph += fr / e.SampleRate
			env := math.Min(1, t*8) * math.Min(1, (1-t)*4)
			am := 1 + trem*math.Sin(float64(i)/e.SampleRate*2*math.Pi*22)
			s.S[i] = float32(math.Sin(2*math.Pi*ph) * env * am * 0.16)
		}
		return s
	}
	f := 390.0 + float64(v)*25
	return e.MixSounds([]*e.Sound{note(0.5, f, 0), note(0.14, f*0.97, 0), note(0.12, f, 0), note(0.7, f*1.02, 0.35)},
		[]float64{0, 1.05, 1.28, 1.48})
}

// frogCroak: a rattling, pulsed croak, twice.
func frogCroak(v int) *e.Sound {
	one := func(f float64) *e.Sound {
		s := &e.Sound{S: make([]float32, int(0.26*e.SampleRate))}
		ph := 0.0
		for i := range s.S {
			t := float64(i) / float64(len(s.S))
			ph += f * (1 - 0.15*t) / e.SampleRate
			pulse := 0.5 + 0.5*math.Sin(float64(i)/e.SampleRate*2*math.Pi*28)
			saw := 2*(ph-math.Floor(ph)) - 1
			env := math.Sin(t * math.Pi)
			s.S[i] = float32(saw * pulse * env * 0.1)
		}
		return s
	}
	f := 150.0 + float64(v)*22
	return e.MixSounds([]*e.Sound{one(f), one(f * 1.06)}, []float64{0, 0.34})
}

// cricketChirp: three quick high pulses.
func cricketChirp(v int) *e.Sound {
	var p []*e.Sound
	var o []float64
	for i := 0; i < 3; i++ {
		p = append(p, e.Tone(e.Sine, 4300+float64(v)*240, 4300+float64(v)*240, 0.035, 0.004, 0.05))
		o = append(o, float64(i)*0.06)
	}
	return e.MixSounds(p, o)
}

// soundAt plays a sound from a place, with its caption if you're near.
func (w *World) soundAt(name string, m *Map, x, y float64) {
	p := w.Player
	if p == nil || m != p.Map {
		return
	}
	if w.CaptionsOn && dist(x, y, p.X, p.Y) <= 16*TS {
		if t, ok := captionText[name]; ok {
			w.addCaption(t)
		}
	}
	if w.Sfx != nil {
		w.Sfx(name, x, y, m, 1)
	}
}

// nightOut: you're outdoors and it's quiet enough to hear the night.
func (w *World) nightOut() bool {
	p := w.Player
	return p != nil && p.Map != nil && !p.Map.Indoor && !p.Map.Under && w.Weather.Rain < 0.2 && w.Weather.Wind < 0.7
}

// nightSounds runs once a game minute.
func (w *World) nightSounds() {
	if !w.nightOut() {
		return
	}
	p, r, s, h := w.Player, w.amb(), w.Season(), w.Hour()
	dark := w.Daylight() < 0.25
	if dark {
		odds := 0.07
		if s == 2 {
			odds = 0.1 // autumn: the young owls are claiming ground
		}
		if owl := w.owlHere(p); owl != "" && r.Chance(odds) {
			if ob := w.owlBird; ob != nil {
				w.soundAt("owl", w.Over, ob.X, ob.Y-40) // from the owl itself
				w.birdNoted(owl, "heard")
			} else if t := w.treeAround(p, 5*TS, 15*TS); t != nil {
				w.soundAt("owl", t.Map, t.X, t.Y-40)
				w.birdNoted(owl, "heard")
			}
		}
	}
	_, set := w.sunTimes()
	evening := h >= set-0.5 || h < 3
	if evening && (s == 0 || s == 1) && r.Chance(0.25) {
		if x, y, ok := w.waterAround(p, 12*TS); ok {
			w.soundAt("frog", p.Map, x, y)
		}
	}
	if s == 1 && dark && r.Chance(0.35) {
		x, y := p.X+r.FRange(-6, 6)*TS, p.Y+r.FRange(-5, 5)*TS
		w.soundAt("cricket", p.Map, x, y)
	}
	// bats at dusk, spring to autumn
	if s < 3 && h >= set-0.25 && h < set+2.5 && w.Daylight() < 0.55 && r.Chance(0.5) {
		for i, n := 0, 1+r.Intn(3); i < n; i++ {
			x, y := p.X+r.FRange(-9, 9)*TS, p.Y+r.FRange(-6, 5)*TS
			if t := w.treeAround(p, 2*TS, 10*TS); t != nil && r.Chance(0.6) {
				x, y = t.X+r.FRange(-40, 40), t.Y+r.FRange(-30, 10)
			}
			w.EmitAmb(p.Map, PBat, x, y, 0, 1, 0)
		}
	}
}

// treeAround: a tree somewhere between near and far from you.
func (w *World) treeAround(p *Actor, near, far float64) *Object {
	var in []*Object
	for _, o := range w.treesOf(p.Map) {
		if o.Hidden {
			continue // felled
		}
		if d := dist(o.X, o.Y, p.X, p.Y); d >= near && d <= far {
			in = append(in, o)
		}
	}
	if len(in) == 0 {
		return nil
	}
	return in[w.amb().Intn(len(in))]
}

// treesOf: the trees of a map, gathered once.
func (w *World) treesOf(m *Map) []*Object {
	if w.trees == nil {
		w.trees = map[*Map][]*Object{}
	}
	ts, ok := w.trees[m]
	if !ok {
		for _, o := range m.Objects {
			if o.Kind == OTree {
				ts = append(ts, o)
			}
		}
		w.trees[m] = ts
	}
	return ts
}

// waterAround: the open water nearest you, if any is in earshot.
func (w *World) waterAround(p *Actor, far float64) (float64, float64, bool) {
	m := p.Map
	tx, ty := p.TileXY()
	rr := int(far / TS)
	best, bx, by := 1e18, 0.0, 0.0
	for y := ty - rr; y <= ty+rr; y++ {
		for x := tx - rr; x <= tx+rr; x++ {
			if !m.In(x, y) || m.At(x, y) != TWater {
				continue
			}
			cx, cy := tileCenter(x, y)
			if d := dist(cx, cy, p.X, p.Y); d < best && d <= far {
				best, bx, by = d, cx, cy
			}
		}
	}
	return bx, by, best < 1e18
}

// owlHere: an owl that lives in this part of the valley, to hoot (the
// tawny owl hoots; a barn owl only where there's no tawny). None, no hoot.
func (w *World) owlHere(p *Actor) string {
	if w.Eco == nil {
		return "tawnyowl"
	}
	// a real owl within earshot (an owl's call carries a long way)
	best, bd := "", 36.0*TS
	w.owlBird = nil
	for _, b := range w.Birdfolk {
		k := Birds[b.Sp].Key
		if k != "tawnyowl" && k != "barnowl" {
			continue
		}
		if d := dist(b.X, b.Y, p.X, p.Y); d < bd || d < bd+8*TS && k == "tawnyowl" && best == "barnowl" {
			best, bd, w.owlBird = k, d, b
		}
	}
	return best
}
