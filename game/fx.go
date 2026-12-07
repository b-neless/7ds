package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// ---------------------------------------------------------------------------
// Weather

type WeatherKind int

const (
	WClear WeatherKind = iota
	WCloudy
	WRain
	WStorm
	WFog
)

var WeatherNames = []string{"Clear", "Cloudy", "Rain", "Storm", "Fog"}

type Weather struct {
	Kind      WeatherKind
	Rain      float64 // 0..1 current intensity
	Fog       float64
	Cloud     float64
	Wind      float64
	WindDir   float64 // radians: the way it blows towards (smell.go)
	Snow      float64 // 0..1 snowfall intensity
	ForceSnow bool    // snow regardless of season (admin weather)
	next      float64 // game minutes until next change
	boltT     float64
	Forced    bool
	Outlook   Outlook // today's run of weather
	Tomorrow  Outlook // already settled: what the forecast says
}

func NewWeather() *Weather { return &Weather{Kind: WClear, next: 240, Wind: 0.3} }

func (wt *Weather) Raining() bool { return wt.Rain > 0.3 }

// Update advances weather by dm game minutes.
func (w *World) updateWeather(dm float64) {
	wt := w.Weather
	wt.next -= dm
	if wt.next <= 0 && !wt.Forced {
		r := w.Rng.Float()
		prev := wt.Kind
		ot := outlookTable[OutChangeable]
		if int(wt.Outlook) < len(outlookTable) {
			ot = outlookTable[wt.Outlook]
		}
		switch {
		case r < ot[0]:
			wt.Kind = WClear
		case r < ot[1]:
			wt.Kind = WCloudy
		case r < ot[2]:
			wt.Kind = WRain
		case r < ot[3]:
			wt.Kind = WStorm
		default:
			wt.Kind = WFog
			if h := w.Hour(); h > 10 && h < 20 {
				wt.Kind = WCloudy
			}
		}
		wt.next = 120 + w.Rng.Float()*360
		if wt.Kind != prev {
			w.Say("Weather turns %s", WeatherNames[wt.Kind])
			if (wt.Kind == WRain || wt.Kind == WStorm) && prev != WRain && prev != WStorm {
				w.Broadcast(&Stimulus{Kind: StRainStart, Global: true})
			}
		}
	}
	target := map[WeatherKind][3]float64{WClear: {0, 0, 0.1}, WCloudy: {0, 0.05, 0.6}, WRain: {0.7, 0.1, 0.9}, WStorm: {1, 0.1, 1}, WFog: {0, 0.8, 0.5}}[wt.Kind]
	step := dm * 0.02
	wt.Rain = e.Approach(wt.Rain, target[0], step)
	wt.Fog = e.Approach(wt.Fog, target[1], step*0.5)
	wt.Cloud = e.Approach(wt.Cloud, target[2], step)
	wt.Wind = 0.3 + 0.5*wt.Rain + 0.2*math.Sin(w.Clock/37)
	if wt.Kind == WStorm {
		wt.boltT -= dm
		if wt.boltT <= 0 {
			wt.boltT = 4 + w.Rng.Float()*14
			if w.Rng.Chance(0.2) && w.lightningStrike() != nil {
				return // struck close by
			}
			w.Flash = 1
			// a distant flash: the thunder rolls in a few seconds later
			w.thunderIn = 1 + w.amb().Float()*3.5
		}
	}
}

// SetWeather forces a weather state (debug / tests / scripted events).
func (w *World) SetWeather(k WeatherKind) {
	prev := w.Weather.Kind
	w.Weather.Kind = k
	w.Weather.next = 240
	if (k == WRain || k == WStorm) && prev != WRain && prev != WStorm {
		w.Broadcast(&Stimulus{Kind: StRainStart, Global: true})
	}
}

// ---------------------------------------------------------------------------
// Particles

type PKind int

const (
	PSmoke PKind = iota
	PSpark
	PDust
	PLeaf
	PFirefly
	PEmber
	PMagic
	PSplash
	PNote
	PHeart
	PSteam
	PBlood
	PStar
	PBird
	PDebris
	PRing
	PBreath
	PBolt
	PBat
	PGoose
	PLantern
	PMist
	PSwallow
)

type Particle struct {
	Kind   PKind
	Map    *Map
	X, Y   float64
	Z      float64
	VX, VY float64
	VZ     float64
	Life   float64
	Max    float64
	Col    uint32
	Size   float64
	Glow   bool
	// position at the start of the tick (interp.go)
	rpx, rpy, rpz float64
	rpOK          bool
}

func (w *World) Emit(m *Map, k PKind, x, y, z float64, n int, col uint32) {
	w.emitWith(w.Rng, m, k, x, y, z, n, col)
}

// EmitAmb: purely visual particles that mustn't disturb the world's own
// random sequence (breath, splashes from footsteps).
func (w *World) EmitAmb(m *Map, k PKind, x, y, z float64, n int, col uint32) {
	w.emitWith(w.amb(), m, k, x, y, z, n, col)
}

func (w *World) emitWith(r *e.Rand, m *Map, k PKind, x, y, z float64, n int, col uint32) {
	for i := 0; i < n; i++ {
		if len(w.Parts) > 1600 {
			return
		}
		p := &Particle{Kind: k, Map: m, X: x, Y: y, Z: z, Col: col}
		switch k {
		case PSmoke, PSteam:
			p.VX, p.VY, p.VZ = r.FRange(-4, 4)+w.Weather.Wind*8, r.FRange(-2, 2), r.FRange(10, 18)
			p.Max = r.FRange(2.5, 4)
			p.Size = r.FRange(2, 3.5)
		case PSpark, PEmber:
			a := r.Float() * math.Pi * 2
			s := r.FRange(30, 110)
			p.VX, p.VY, p.VZ = math.Cos(a)*s, math.Sin(a)*s*0.5, r.FRange(20, 80)
			p.Max = r.FRange(0.25, 0.6)
			p.Glow = true
			if k == PEmber {
				p.VZ = r.FRange(10, 30)
				p.VX *= 0.15
				p.VY *= 0.15
				p.Max = r.FRange(0.6, 1.4)
			}
		case PDust, PDebris:
			a := r.Float() * math.Pi * 2
			s := r.FRange(10, 40)
			p.VX, p.VY, p.VZ = math.Cos(a)*s, math.Sin(a)*s*0.5, r.FRange(5, 30)
			p.Max = r.FRange(0.3, 0.7)
			p.Size = 1
			if k == PDebris {
				p.VZ = r.FRange(40, 90)
				p.Max = r.FRange(0.5, 0.9)
			}
		case PLeaf:
			p.VX, p.VY, p.VZ = r.FRange(10, 25)*(0.5+w.Weather.Wind), r.FRange(-3, 3), -r.FRange(4, 10)
			p.Max = r.FRange(3, 6)
		case PFirefly:
			p.VX, p.VY = r.FRange(-6, 6), r.FRange(-6, 6)
			p.Max = r.FRange(3, 7)
			p.Glow = true
		case PMagic, PStar:
			a := r.Float() * math.Pi * 2
			s := r.FRange(5, 50)
			p.VX, p.VY, p.VZ = math.Cos(a)*s, math.Sin(a)*s, r.FRange(-10, 30)
			p.Max = r.FRange(0.3, 0.9)
			p.Glow = true
		case PSplash:
			a := r.Float() * math.Pi * 2
			p.VX, p.VY, p.VZ = math.Cos(a)*15, math.Sin(a)*8, r.FRange(15, 30)
			p.Max = 0.3
		case PNote, PHeart:
			p.VX, p.VY, p.VZ = r.FRange(-8, 8), 0, r.FRange(14, 22)
			p.Max = 1.6
		case PRing:
			p.Max = 0.5
			p.Size = 4
		case PBird:
			p.VX, p.VY, p.VZ = r.FRange(-60, 60), r.FRange(-30, -10), r.FRange(30, 50)
			p.Max = 3
		case PGoose:
			p.Max = 40 // set by the skein; long enough to cross the sky
		case PSwallow:
			sp := r.FRange(80, 120)
			if r.Chance(0.5) {
				sp = -sp
			}
			p.VX, p.VY, p.VZ = sp, r.FRange(-25, 25), 0
			p.Max = r.FRange(2.5, 4)
			p.Size = r.Float() * 6
		case PBat:
			p.VX, p.VY, p.VZ = r.FRange(-80, 80), r.FRange(-40, 40), 0
			p.Z = r.FRange(34, 60)
			p.Max = r.FRange(4, 7)
		case PBreath:
			p.VX, p.VY, p.VZ = r.FRange(-2, 2)+w.Weather.Wind*6, r.FRange(-1, 1), r.FRange(3, 6)
			p.Max = r.FRange(1.0, 1.4)
			p.Size = 3
		}
		p.Life = p.Max
		w.Parts = append(w.Parts, p)
	}
}

func (w *World) updateParticles(dt float64) {
	n := 0
	for _, p := range w.Parts {
		p.Life -= dt
		if p.Life <= 0 {
			continue
		}
		p.X += p.VX * dt
		p.Y += p.VY * dt
		p.Z += p.VZ * dt
		switch p.Kind {
		case PSpark, PDebris, PSplash, PDust:
			p.VZ -= 220 * dt
			if p.Z < 0 {
				p.Z = 0
				p.VZ *= -0.3
				p.VX *= 0.6
				p.VY *= 0.6
			}
		case PLeaf:
			p.VX += math.Sin(p.Life*4) * 10 * dt
			if p.Z < 0 {
				p.Z = 0
				p.VX, p.VY, p.VZ = 0, 0, 0
			}
		case PMist:
			p.Size += dt * 2 // spreading as it drifts
		case PLantern:
			p.VX += (w.Weather.Wind*14 - p.VX) * 0.2 * dt
			p.X += math.Sin(p.Life*0.8+p.Size) * 4 * dt
		case PSwallow:
			// long swooping arcs after flies, banking side to side
			p.VY = math.Sin(p.Life*4+p.Size) * 45
			if w.amb().Chance(dt * 0.8) {
				p.VX = -p.VX * 0.9 // a sharp turn back
			}
		case PBat:
			// jinking after moths: sudden turns, never a straight line for long
			if r := w.amb(); r.Chance(dt * 2.5) {
				p.VX, p.VY = r.FRange(-90, 90), r.FRange(-45, 45)
			}
			p.Z = math.Max(24, p.Z+math.Sin(p.Life*7)*14*dt)
		case PFirefly:
			p.VX += (w.amb().Float() - 0.5) * 40 * dt
			p.VY += (w.amb().Float() - 0.5) * 40 * dt
			p.Z = 10 + math.Sin(p.Life*2)*4
		case PBreath:
			p.Size += dt * 3
			p.VX *= 1 - dt
		case PSmoke, PSteam:
			p.Size += dt * 1.5
			p.VX += w.Weather.Wind * 6 * dt
		case PRing:
			p.Size += dt * 120
		}
		w.Parts[n] = p
		n++
	}
	for i := n; i < len(w.Parts); i++ {
		w.Parts[i] = nil
	}
	w.Parts = w.Parts[:n]
}

// Floater is floating combat/feedback text.
type Floater struct {
	Map  *Map
	X, Y float64
	Text string
	Col  uint32
	Life float64
}

func (w *World) Float(m *Map, x, y float64, s string, col uint32) {
	w.Floaters = append(w.Floaters, &Floater{Map: m, X: x + w.amb().FRange(-4, 4), Y: y, Text: s, Col: col, Life: 1.1})
}

// FireCell is burning vegetation spreading across grass.
type FireCell struct {
	Map    *Map
	TX, TY int
	Life   float64
	spread float64
}

func (w *World) Ignite(m *Map, tx, ty int) bool {
	t := m.At(tx, ty)
	if t != TGrass && t != TPlateau && t != TFarm {
		return false
	}
	if m.BldAt(tx, ty) >= 0 {
		return false
	}
	for _, f := range w.Fires {
		if f.Map == m && f.TX == tx && f.TY == ty {
			return false
		}
	}
	if len(w.Fires) > 60 {
		return false
	}
	w.Fires = append(w.Fires, &FireCell{Map: m, TX: tx, TY: ty, Life: 6 + w.Rng.Float()*4, spread: 1.5})
	x, y := tileCenter(tx, ty)
	w.Broadcast(&Stimulus{Kind: StFire, Map: m, X: x, Y: y, Radius: 12 * TS, Severity: 0.6})
	return true
}

func (w *World) updateFires(dt float64) {
	n := 0
	for _, f := range w.Fires {
		f.Life -= dt * (1 + w.Weather.Rain*4)
		x, y := tileCenter(f.TX, f.TY)
		if w.amb().Chance(dt * 10) { // embers are scenery
			w.EmitAmb(f.Map, PEmber, x+w.amb().FRange(-12, 12), y, 4, 1, 0xffa030)
		}
		if w.amb().Chance(dt * 3) {
			w.EmitAmb(f.Map, PSmoke, x, y-6, 18, 1, 0x505058)
		}
		f.spread -= dt
		if f.spread <= 0 && f.Life > 2 {
			f.spread = 1.2 + w.Rng.Float()
			d := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}[w.Rng.Intn(4)]
			if !w.NoSpread && w.Rng.Chance(0.55-w.Weather.Rain*0.5) {
				w.Ignite(f.Map, f.TX+d[0], f.TY+d[1])
			}
		}
		// burn crops, bushes and grass tufts on the tile
		for _, o := range f.Map.Objects {
			if o.Hidden || int(o.X)/TS != f.TX || int(o.Y-1)/TS != f.TY {
				continue
			}
			switch o.Kind {
			case OGrass, OFlowers, OBush, OCrop:
				w.HideObject(o)
				o.Respawn = 60 * 24 * 2
				if o.Kind == OCrop {
					w.CrimeEvent(w.Player, CrimeVandal, o, nil)
				}
			}
		}
		if f.Life <= 0 {
			w.SetTile(f.Map, f.TX, f.TY, TBurnt)
			continue
		}
		w.Fires[n] = f
		n++
	}
	w.Fires = w.Fires[:n]
}

// Projectile is a magic bolt or thrown object.
type Projectile struct {
	Map      *Map
	X, Y     float64
	rpx, rpy float64 // at the start of the tick (interp.go)
	rpOK     bool
	VX, VY   float64
	Owner    *Actor
	Kind     int
	Dmg      float64
	Life     float64
	Radius   float64
	Col      uint32
	Pierce   int
	hit      map[*Actor]bool
	St       string // a status it leaves on whoever it hits (threads.go)
	StDur    float64
	Seek     bool // turns after a marked target (Homing)
}

// Stimulus is something NPCs can perceive: crimes, fires, monsters, magic.
type StimKind int

const (
	StCrime StimKind = iota
	StCombat
	StMonster
	StFire
	StSpell
	StShout
	StBell
	StRainStart
	StFestival
	StTransform
	StDeath
)

type Stimulus struct {
	Kind     StimKind
	Map      *Map
	X, Y     float64
	Radius   float64
	Actor    *Actor // who caused it
	Victim   *Actor
	Severity float64
	Global   bool
	NeedLOS  bool
	Event    *Event
	Crime    CrimeKind
	TX, TY   float64 // where the trouble is, if different from the source
}

func (s *Stimulus) Target() (float64, float64) {
	if s.TX != 0 || s.TY != 0 {
		return s.TX, s.TY
	}
	return s.X, s.Y
}
