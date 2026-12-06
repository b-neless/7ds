package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The moon waxes and wanes over sixteen days, two days in each of eight
// phases, so every season sees most of a cycle. A full moon lights the
// night a little (unless it's cloudy) and sets the wolves howling in the
// woods; a new moon leaves the nights properly dark. The phase is shown
// beside the clock and on the journal's calendar, and villagers remark on
// a full moon.

const moonCycle = 16

var moonNames = [8]string{"new moon", "waxing crescent", "first quarter", "waxing gibbous", "full moon", "waning gibbous", "last quarter", "waning crescent"}

func moonPhaseOf(dayIndex int) int { return ((dayIndex + 6) / 2) % 8 }

// MoonPhase: 0 new, 4 full. The small hours belong to the night before.
func (w *World) MoonPhase() int {
	d := w.dayIndex()
	if w.Hour() < 5 {
		d--
	}
	if d < 0 {
		d += moonCycle
	}
	return moonPhaseOf(d)
}

// redMoon: the full moon in shadow, copper-red, right now.
func (w *World) redMoon() bool {
	ev := w.RareEvent
	return ev != nil && ev.Kind == "redmoon" && w.Clock >= ev.At
}

// moonLight: how much light the moon gives tonight, 0..1.
func (w *World) moonLight() float64 {
	f := 1 - math.Abs(float64(w.MoonPhase()-4))/4
	if w.redMoon() {
		f *= 0.3 // in shadow, it gives little light
	}
	return f * (1 - 0.8*w.Weather.Cloud) * (1 - 0.6*w.Weather.Rain)
}

// moonTint scales the night's ambient light by the moon: brighter under a
// full moon, darker under a new one. Daylight drowns it out.
func (w *World) moonTint(r, g, b float64) (float64, float64, float64) {
	night := e.Clamp(1-w.Daylight()*2, 0, 1)
	if night <= 0 {
		return r, g, b
	}
	k := 1 + night*(w.moonLight()*0.22-0.09)
	if w.redMoon() {
		// a red moon casts a dim, rusty light
		return r * (k + night*0.06), g * (k - night*0.05), b * (k - night*0.08)
	}
	// moonlight is a cold light
	return r * k, g * k, b * (k + night*w.moonLight()*0.04)
}

// moonHowls: on a full-moon night, wolves on your map howl now and then.
func (w *World) moonHowls() {
	p := w.Player
	if p == nil || w.MoonPhase() != 4 || w.Daylight() > 0.2 || !w.amb().Chance(0.04) {
		return
	}
	for _, a := range w.Actors {
		if (a.Kind == KWolf || a.Kind == KAlpha) && !a.Removed && a.Map == p.Map && dist(a.X, a.Y, p.X, p.Y) < 40*TS {
			w.Sound("howl", a)
			return
		}
	}
}

// moonRemark: something a villager might say about tonight's moon.
func (w *World) moonRemark() string {
	if w.redMoon() {
		return pickAmb(w, "Have you seen the moon? Red as copper.", "A red moon. Something's coming, my gran would say.")
	}
	switch w.MoonPhase() {
	case 4:
		if w.IsNight() {
			return pickAmb(w, "Full moon tonight. Hear the wolves?", "Bright as day out there, with that moon.", "My gran said never to cut your hair under a full moon.")
		}
		return pickAmb(w, "Full moon tonight. The wolves'll be loud.", "Full moon tonight. Lock your door.")
	case 0:
		if w.IsNight() {
			return pickAmb(w, "No moon at all tonight. Carry a light.", "Dark as a cellar out there tonight.")
		}
	}
	return ""
}

// drawMoon draws a moon of radius r in a phase, centred on (cx, cy).
func drawMoon(fb *Img, cx, cy, r int, phase int) {
	drawMoonLit(fb, cx, cy, r, phase, 0xf4ecc8, 0xfffbe8)
}

// drawMoonLit: drawMoon in a given light (a red moon is copper).
func drawMoonLit(fb *Img, cx, cy, r int, phase int, litC, hiC uint32) {
	lit, dark := e.Hex(litC), e.Hex(0x3a3e52)
	rf := float64(r) + 0.5
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			nx, ny := (float64(x)+0.5)/rf, (float64(y)+0.5)/rf
			if nx*nx+ny*ny > 1 {
				continue
			}
			wdt := math.Sqrt(math.Max(0, 1-ny*ny))
			on := false
			if phase <= 4 {
				on = nx > math.Cos(math.Pi*float64(phase)/4)*wdt
			} else {
				on = -nx > math.Cos(math.Pi*float64(8-phase)/4)*wdt
			}
			c := dark
			if on {
				c = lit
				if nx+ny < -0.5 {
					c = e.Hex(hiC)
				}
			}
			fb.Set(cx+x, cy+y, c)
		}
	}
}

// carriesLight: out after dark, most grown-ups carry a light; on a bright
// moonlit night a few don't bother; on a moonless one everyone does.
func (w *World) carriesLight(a *Actor) bool {
	if a.Map != w.Over || !w.IsNight() || isChild(a) || w.BuildingAt(a.Map, a.X, a.Y) != nil {
		return false
	}
	if w.moonLight() > 0.6 {
		return a.ID%3 == 0
	}
	if w.moonLight() > 0.25 {
		return a.ID%3 != 2
	}
	return true
}
