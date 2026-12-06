package game

import (
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// Longnight lanterns. On the longest night the square is hung with paper
// lanterns on poles round the bonfire, lit as the light goes. Through the
// evening the villagers send sky lanterns up from the fire, one for each
// of their dead and one for the year to come, and they drift away glowing
// on the wind. At the bonfire you can light one of your own, once a
// Longnight: for the friends you've buried, your forebears, or a wish.

const longnightDusk = 16.0

// longnightEvening: the lanterns part of the festival.
func (w *World) longnightEvening() bool {
	return w.FestivalToday() == 3 && w.Festival && w.Hour() >= longnightDusk
}

// festLanternArt: a red paper lantern on a pole, two frames of sway.
func festLanternArt() *Art {
	frame := func(sw int) *Img {
		m := e.NewImage(16, 50)
		m.FillRect(7, 12, 2, 38, e.Hex(0x6a4a2a)) // pole
		m.FillRect(7, 10, 6, 2, e.Hex(0x6a4a2a))  // arm
		x := 9 + sw
		m.VLine(x+2, 12, 15, e.Hex(0x3a2a1a)) // string
		m.FillEllipse(x-2, 15, 9, 11, e.Hex(0xd84030))
		m.FillEllipse(x, 17, 5, 7, e.Hex(0xffb050))
		m.HLine(x-1, x+5, 15, e.Hex(0x3a2418))
		m.HLine(x-1, x+5, 25, e.Hex(0x3a2418))
		m.Outline(cOutline)
		return m
	}
	return &Art{Frames: []*Img{frame(0), frame(1)}, OX: 8, OY: 48}
}

// hangLanterns: round the square for Longnight (taken down with the rest).
func (w *World) hangLanterns(add func(*Object)) {
	m := w.Over
	for _, p := range [][2]int{{56, 42}, {64, 42}, {56, 48}, {64, 48}, {60, 41}, {60, 49}, {52, 45}, {68, 45}} {
		if !m.Walkable(p[0], p[1]) || w.objAtTile(m, p[0], p[1]) != nil {
			continue
		}
		o := w.put(m, OProp, p[0], p[1], 0, 0, festLanternArt())
		o.Name = "Longnight lantern"
		o.AnimRate = 1.2
		o.Light, o.LightC = 70, 0xff9a50
		o.Lit = w.Hour() >= longnightDusk
		add(o)
	}
}

// skyLantern sends one up from a place.
func (w *World) skyLantern(m *Map, x, y float64) {
	r := w.amb()
	w.Parts = append(w.Parts, &Particle{Kind: PLantern, Map: m, X: x + r.FRange(-4, 4), Y: y, Z: 26,
		VX: w.Weather.Wind*14 + r.FRange(-3, 3), VY: r.FRange(-6, -2), VZ: r.FRange(9, 13),
		Life: 32, Max: 32, Col: 0xffb050, Glow: true, Size: r.FRange(0, 6)})
}

// longnightTick: lanterns lit at dusk; now and then someone at the fire
// lets one go.
func (w *World) longnightTick() {
	if w.FestivalToday() != 3 || !w.Festival {
		return
	}
	lit := w.Hour() >= longnightDusk
	for _, o := range w.festObjs {
		if o.Name == "Longnight lantern" {
			o.Lit = lit
		}
	}
	if !lit || !w.amb().Chance(0.35) {
		return
	}
	fire := w.longnightFire()
	if fire == nil {
		return
	}
	var near []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && !a.Sleeping && a.Map == fire.Map && dist(a.X, a.Y, fire.X, fire.Y) < 7*TS {
			near = append(near, a)
		}
	}
	if len(near) == 0 {
		return
	}
	a := near[w.amb().Intn(len(near))]
	// the holy-day dance: the Lantern round, slow, about the fire
	if s := danceByKey("lantern"); s != nil && knows(w.dancesOf(a), s.Key) && a.AnimLock <= 0 && w.amb().Chance(0.3) && w.Clock-w.lastDance > 20 {
		w.lastDance = w.Clock
		a.PlayAnim(s.An, HNone, 14)
		for _, b := range near {
			if b != a && b.AnimLock <= 0 && !isChild(b) && (knows(w.dancesOf(b), s.Key) || b.NPC.Tr.Social > 0.6) {
				b.FaceToward(fire.X, fire.Y)
				w.joinDance(b, s, a)
			}
		}
		if a.BubbleT <= 0 {
			a.Say(pickAmb(w, "The Lantern round, for those who've gone.", "Slowly now. For the long night.", "Round the fire, as our grandmothers did."), 3)
		}
		return
	}
	a.PlayAnim(AnWave, HNone, 1)
	w.skyLantern(a.Map, a.X, a.Y-10)
	if a.BubbleT <= 0 && w.amb().Chance(0.4) {
		a.Say(pickAmb(w, "For Harl.", "For the year to come.", "There it goes.", "For my mother. She'd have liked tonight.", "Look how high they go."), 2.5)
	}
}

func (w *World) longnightFire() *Object {
	for _, o := range w.festObjs {
		if o.Name == "Longnight bonfire" {
			return o
		}
	}
	return nil
}

// LightLantern: your own sky lantern, once a Longnight.
func (w *World) LightLantern(a *Actor) string {
	if !w.longnightEvening() {
		return ""
	}
	pd := a.P
	if pd.LanternDay == w.today1() {
		return "Your lantern's already up among the others. Watch it go."
	}
	pd.LanternDay = w.today1()
	var names []string
	for _, b := range w.Actors {
		if b.NPC != nil && b.NPC.Dead && b.NPC.R(a.ID).Aff >= 20 {
			names = append(names, firstName(b.Name))
		}
	}
	for _, an := range w.Ancestors {
		names = append(names, firstName(an.Name))
	}
	sort.Strings(names)
	a.PlayAnim(AnWave, HNone, 1.2)
	w.skyLantern(a.Map, a.X, a.Y-10)
	w.Sound("fire", a)
	if len(names) > 0 {
		if len(names) > 3 {
			names = names[:3]
		}
		return "You write " + andList(names) + " on the paper, light the wick, and let it go. It climbs slowly, turning, until it's one light among many."
	}
	return "You write a wish for the year to come on the paper, light the wick, and let it go. It climbs slowly over the square, one light among many."
}
