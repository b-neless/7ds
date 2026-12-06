package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// How places sound. Every sound in the world comes from somewhere and is
// heard from somewhere: an open field gives it back dry; a wood softens
// what comes from far off and rustles in the wind; a house or the Kettle
// gives a short room's ring and keeps the outside out (what comes through
// a wall comes through dull and quiet); a stone hall rings; a cave or the
// mine answers with an echo, and so do the crags; on a ship the timbers
// creak and the water slaps the hull.
//
// The music is the same. The jig at the Kettle is someone playing it: when
// the bard's on the stage you hear it, louder as you come near, and when
// no one's playing there's only the room's talk. The valley's own airs
// come and go, with long quiet between; deep in the woods far from
// anyone, and in a sleeping house at night, there's no music at all.

type Acoustic int

const (
	AcOpen Acoustic = iota
	AcForest
	AcHouse
	AcTavern
	AcCave
	AcHall
	AcShip
	AcPass
	numAcoustics
)

var acousticNames = [numAcoustics]string{"open fields", "forest", "house", "tavern", "cave", "hall", "ship", "mountain pass"}

// acousticAt: the kind of place a point is, for sound.
func (w *World) acousticAt(m *Map, x, y float64) Acoustic {
	if m == nil {
		return AcOpen
	}
	if m.Under {
		return AcCave
	}
	if b := w.BuildingAt(m, x, y); b != nil {
		switch b.Kind {
		case BTavern:
			return AcTavern
		case BChapel, BLibrary, BWarden:
			return AcHall
		}
		return AcHouse
	}
	if m.Indoor {
		if m.ID == "kettle_up" {
			return AcTavern
		}
		return AcHouse
	}
	tx, ty := int(x)/TS, int(y)/TS
	trees, rock := 0, 0
	for _, o := range m.Objects {
		if o.Kind == OTree && !o.Hidden && absInt(o.TX-tx) <= 4 && absInt(o.TY-ty) <= 4 {
			trees++
		}
	}
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			switch m.At(tx+dx, ty+dy) {
			case TCliff, TRock, TPlateau:
				rock++
			}
		}
	}
	switch {
	case trees >= 7:
		return AcForest
	case rock >= 18:
		return AcPass
	}
	return AcOpen
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type shapeKey struct {
	s       *e.Sound
	env     Acoustic
	muffled bool
	far     bool
}

var shaped = map[shapeKey]*e.Sound{}

// shapeSound: a sound as it reaches someone in a place.
func shapeSound(s *e.Sound, env Acoustic, muffled, far bool) *e.Sound {
	k := shapeKey{s, env, muffled, far}
	if out, ok := shaped[k]; ok {
		return out
	}
	out := s
	if muffled {
		out = e.LowPass(out, 700) // through a wall
	}
	switch env {
	case AcCave:
		out = e.Echo(out, 0.24, 0.38, 3)
	case AcPass:
		out = e.Echo(out, 0.42, 0.3, 2)
	case AcHall:
		out = e.Echo(out, 0.07, 0.45, 5)
	case AcTavern, AcHouse:
		out = e.Echo(out, 0.035, 0.22, 2)
	case AcForest:
		if far {
			out = e.LowPass(out, 2600)
		}
	case AcShip:
		out = e.Echo(out, 0.05, 0.2, 1)
	}
	if len(shaped) > 600 {
		shaped = map[shapeKey]*e.Sound{}
	}
	shaped[k] = out
	return out
}

// ---------------------------------------------------------------------------
// Music and quiet

// musicState: what the game's ear knows between frames.
type musicState struct {
	frames   int
	env      Acoustic
	playing  int // frames the score has been playing
	resting  int // frames of quiet left
	gain     float32
	lastPick string
	water    float32
	chatter  float32
}

const (
	scoreFrames = 60 * 150 // a session of the valley's airs, at 60 frames a second
	restMin     = 60 * 70
	restSpan    = 60 * 90
)

// musician: someone playing within earshot (and how near).
func (w *World) musician(p *Actor) (*Actor, float64) {
	var best *Actor
	bd := 14.0 * TS
	pb := w.BuildingAt(p.Map, p.X, p.Y)
	for _, a := range w.Actors {
		if a == p || a.Map != p.Map || a.Removed || a.Anim != AnPlay || a.Moving {
			continue
		}
		d := dist(a.X, a.Y, p.X, p.Y)
		if w.BuildingAt(a.Map, a.X, a.Y) != pb {
			d *= 2 // through a wall
		}
		if d < bd {
			best, bd = a, d
		}
	}
	return best, bd
}

// householdAsleep: a house at night with its people asleep.
func (w *World) householdAsleep(p *Actor) bool {
	h := w.Hour()
	if h > 5.5 && h < 22 {
		return false
	}
	b := w.BuildingAt(p.Map, p.X, p.Y)
	if b == nil && !p.Map.Indoor || b != nil && b.Kind != BHouse && b.Kind != BCabin && b.Kind != BFarmhouse {
		return false
	}
	awake := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == p.Map && !a.Sleeping && dist(a.X, a.Y, p.X, p.Y) < 8*TS && (b == nil || w.BuildingAt(a.Map, a.X, a.Y) == b) {
			awake++
		}
	}
	return awake == 0
}

// remoteWild: deep in the country, nobody near.
func (w *World) remoteWild(p *Actor, env Acoustic) bool {
	if p.Map != w.Over || env != AcForest && env != AcPass {
		return false
	}
	cx, cy := tileCenter(58, 45)
	if dist(p.X, p.Y, cx, cy) < 34*TS {
		return false
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == p.Map && !a.Removed && dist(a.X, a.Y, p.X, p.Y) < 20*TS {
			return false
		}
	}
	return true
}

// pickMusic: what's playing now, if anything, and how loud.
func (g *Game) pickMusic() (string, float32) {
	w := g.W
	p := w.Player
	ms := &g.ms
	switch {
	case p.Sleeping || g.UI.TopIs("perform"):
		return "", 0 // asleep, or you're the one playing
	case w.inCombat():
		return "battle", 1
	}
	// someone actually playing: their tune, as near as they are
	if a, d := w.musician(p); a != nil {
		gain := float32(math.Max(0.15, 1-d/(14*TS)))
		return "tavern", gain
	}
	switch {
	case ms.env == AcTavern:
		return "", 0 // just the room's talk
	case w.householdAsleep(p):
		return "", 0
	case w.remoteWild(p, ms.env):
		return "", 0
	}
	// the valley's airs, with long quiet between
	if ms.resting > 0 {
		ms.resting--
		return "", 0
	}
	ms.playing++
	if ms.playing > scoreFrames {
		ms.playing = 0
		ms.resting = restMin + int(hash01(itoa(w.dayIndex())+":"+itoa(int(w.Hour())))*restSpan)
		return "", 0
	}
	switch {
	case p.Map.Under:
		return "mine", 1
	case w.IsNight():
		return "night", 1
	}
	return "village", 1
}

// earTick: every half second, where you are, for sound.
func (g *Game) earTick() {
	w := g.W
	p := w.Player
	ms := &g.ms
	ms.frames++
	if ms.frames%30 != 1 {
		return
	}
	ms.env = w.acousticAt(p.Map, p.X, p.Y)
	if j := p.P.Journey; j != nil && w.journeyByWater(j) {
		ms.env = AcShip
	}
	// running water near
	ms.water = 0
	if !p.Map.Indoor && !p.Map.Under {
		tx, ty := p.TileXY()
		n := 0
		for dy := -5; dy <= 5; dy++ {
			for dx := -5; dx <= 5; dx++ {
				if t := p.Map.At(tx+dx, ty+dy); t == TWater || t == TDeep {
					n++
				}
			}
		}
		ms.water = float32(math.Min(1, float64(n)/30)) * 0.5
	}
	// a market's or a gathering's talk, outdoors
	ms.chatter = 0
	if !p.Map.Indoor && !p.Map.Under && ms.env != AcTavern {
		n := 0
		for _, a := range w.Actors {
			if a.NPC != nil && a.Map == p.Map && !a.Sleeping && !a.Removed && dist(a.X, a.Y, p.X, p.Y) < 8*TS {
				n++
			}
		}
		if n >= 4 {
			ms.chatter = float32(math.Min(1, float64(n-3)/8)) * 0.45
		}
	}
	// a cave drips
	if ms.env == AcCave && w.amb().Chance(0.12) {
		w.Sfx("drip", p.X+w.amb().FRange(-80, 80), p.Y+w.amb().FRange(-60, 60), p.Map, 0.6)
	}
}

// byWater: a journey by ship or ferry.
func (w *World) journeyByWater(j *Journey) bool {
	for _, s := range w.services() {
		if s.ID == j.Passage {
			return s.Kind == "ship" || s.Kind == "ferry"
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Sounds from what's being done

// npcFootfall: someone walking near you is heard walking.
func (w *World) npcFootfall(a *Actor) {
	p := w.Player
	if p == nil || a.Map != p.Map || w.Sfx == nil || !a.Moving || a.Riding != nil {
		return
	}
	n := int(a.stride / TS)
	if n == a.footN {
		return
	}
	a.footN = n
	if dist(a.X, a.Y, p.X, p.Y) > 10*TS {
		return
	}
	vol := float32(0.45)
	if a.Running {
		vol = 0.6
	}
	w.Sfx(w.stepSound(a), a.X, a.Y, a.Map, vol)
}

// horseSounds: hooves when a horse walks, and now and then a whinny.
func (w *World) horseSounds(h *Actor, dt float64) {
	if w.Sfx == nil || w.Player == nil || h.Map != w.Player.Map {
		return
	}
	if h.Moving && w.Player.Riding != h {
		h.stepT -= dt
		if h.stepT <= 0 {
			h.stepT = 0.3
			w.Sfx("hoof", h.X, h.Y, h.Map, 0.6)
		}
	}
	if w.amb().Chance(dt * 0.004) {
		w.Sfx("neigh", h.X, h.Y, h.Map, 0.7)
		w.caption("neigh", h)
	}
}

// addPlaceSounds: the sounds of work and places.
func addPlaceSounds(add func(string, ...*e.Sound)) {
	mix := func(p ...*e.Sound) *e.Sound { return e.MixSounds(p, make([]float64, len(p))) }
	add("hoof", mix(e.Tone(e.Sine, 120, 70, 0.06, 0.001, 0.3), e.NoiseBurst(0.04, 0.001, 0.16, 0.5, 0.2, 51)),
		mix(e.Tone(e.Sine, 110, 65, 0.06, 0.001, 0.28), e.NoiseBurst(0.04, 0.001, 0.15, 0.45, 0.2, 52)))
	neigh := &e.Sound{S: make([]float32, int(0.9*e.SampleRate))}
	ph := 0.0
	for i := range neigh.S {
		t := float64(i) / float64(len(neigh.S))
		f := 520 - 260*t + 40*math.Sin(float64(i)/e.SampleRate*2*math.Pi*28)
		ph += f / e.SampleRate
		v := math.Sin(2*math.Pi*ph) + 0.4*math.Sin(4*math.Pi*ph)
		neigh.S[i] = float32(v * math.Sin(t*math.Pi) * 0.16)
	}
	add("neigh", neigh)
	add("saw", e.MixSounds([]*e.Sound{e.NoiseBurst(0.16, 0.02, 0.22, 0.35, 0.5, 53), e.NoiseBurst(0.16, 0.02, 0.2, 0.5, 0.3, 54)}, []float64{0, 0.2}))
	add("plane", e.NoiseBurst(0.3, 0.03, 0.16, 0.8, 0.4, 55))
	add("build", e.MixSounds([]*e.Sound{mix(e.Tone(e.Sine, 260, 140, 0.05, 0.001, 0.3), e.NoiseBurst(0.03, 0.001, 0.2, 0.5, 0.2, 56)),
		mix(e.Tone(e.Sine, 250, 130, 0.05, 0.001, 0.28), e.NoiseBurst(0.03, 0.001, 0.18, 0.5, 0.2, 57))}, []float64{0, 0.28}))
	add("sizzle", e.NoiseBurst(0.6, 0.05, 0.1, 0.9, 0.7, 58))
	add("drip", e.Tone(e.Sine, 1500, 900, 0.07, 0.001, 0.14), e.Tone(e.Sine, 1300, 800, 0.07, 0.001, 0.12))
	creak := &e.Sound{S: make([]float32, int(0.8*e.SampleRate))}
	ph = 0
	for i := range creak.S {
		t := float64(i) / float64(len(creak.S))
		f := 90 + 30*math.Sin(t*math.Pi*2)
		ph += f / e.SampleRate
		saw := 2*(ph-math.Floor(ph)) - 1
		creak.S[i] = float32(saw * math.Sin(t*math.Pi) * 0.08)
	}
	add("creak", creak)
}

func addPlaceLoops(loops map[string]*e.Sound) {
	loops["water"] = e.LoopNoise(5, 0.3, 0.2, 3, 61)
	loops["chatter"] = e.LoopNoise(5, 0.22, 0.12, 6, 62)
	loops["waves"] = e.LoopNoise(7, 0.4, 0.05, 0.4, 63)
	loops["leaves"] = e.LoopNoise(6, 0.12, 0.5, 1.5, 64)
}

// stationStrikeSound: what a good stroke at a station sounds like.
func stationStrikeSound(st Station, n int) string {
	switch st {
	case StBench:
		return []string{"saw", "plane"}[n%2]
	case StStove, StCampfire, StOven:
		return "sizzle"
	case StHand, StLoom:
		return "pickup"
	}
	return "clang"
}
