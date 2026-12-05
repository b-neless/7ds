package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Washday. Every village house has a washing line strung between two posts
// in its yard. On Moonday mornings, when it's dry, someone from the house
// carries the wash out and pegs it up: linen, shirts and the household's
// own colours, flapping when the wind gets up. In the afternoon (or once
// the work's done) it comes in again, and if the rain catches it out,
// whoever's nearest drops everything and runs for the washing. Lines carry
// no state worth saving: a loaded game has the washing in.

const (
	washDay      = 0 // Moonday
	lineHangFrom = 6.5
	lineHangTo   = 11
	lineInFrom   = 15
)

// lineSpot: three clear tiles in a row near a house: beside it, or out in
// front away from the door (behind it the roof would hide it).
func (w *World) lineSpot(m *Map, b *Building) (int, int, bool) {
	ox, oy := b.Outside()
	clear := func(x, y int) bool {
		for i := 0; i < 3; i++ {
			tx := x + i
			t := m.At(tx, y)
			if !m.In(tx, y) || !m.Walkable(tx, y) || m.Block[y*m.W+tx] > 0 || m.BldAt(tx, y) >= 0 || w.objAtTile(m, tx, y) != nil || m.PortalAt(tx, y) != nil {
				return false
			}
			if t != TGrass && t != TDirt {
				return false
			}
			if abs(tx-ox) <= 2 && abs(y-oy) <= 2 {
				return false // not in front of the door
			}
		}
		// room to walk up to it from below
		mx := x + 1
		return m.Walkable(mx, y+1) && m.Block[(y+1)*m.W+mx] == 0 && m.BldAt(mx, y+1) < 0
	}
	// rings outward from the building's edge: the sides (low down, where
	// the eaves don't hide them), then the front, then behind
	for r := 1; r <= 5; r++ {
		cands := [][2]int{}
		for y := b.Y + b.H; y >= b.Y+2; y-- {
			cands = append(cands, [2]int{b.X - 2 - r, y}, [2]int{b.X + b.W + r - 1, y})
		}
		for x := b.X - 3; x <= b.X+b.W; x++ {
			cands = append(cands, [2]int{x, b.Y + b.H + r})
		}
		for _, c := range cands {
			if clear(c[0], c[1]) {
				return c[0], c[1], true
			}
		}
	}
	for r := 1; r <= 4; r++ {
		for x := b.X - 3; x <= b.X+b.W; x++ {
			if clear(x, b.Y-r) {
				return x, b.Y - r, true
			}
		}
	}
	return 0, 0, false
}

// placeWashingLines strings a line in the yard of every village house.
func (w *World) placeWashingLines(m *Map) {
	for _, b := range w.Buildings {
		if b.Map != m || len(b.Doors) == 0 || !(b.Kind == BHouse || b.Kind == BFarmhouse || b.Kind == BCabin) {
			continue
		}
		x, y, ok := w.lineSpot(m, b)
		if !ok {
			continue
		}
		o := w.put(m, OWashLine, x, y, 0, 0, washingArt(false, b.ID))
		o.X = float64(x*TS) + 1.5*TS
		o.Name = b.Name
		o.addSpot(0, 12, DirUp, SpUse)
		o.Bld = -1
		o.Var = b.ID // whose line it is
	}
}

// washingArt: the bare line, or hung with a household's wash (two frames,
// to flap in the wind).
func washingArt(full bool, seed int) *Art {
	frame := func(sway int) *Img {
		m := e.NewImage(96, 48)
		wood, dark := e.Hex(0x8a6a44), e.Hex(0x5a4228)
		for _, x := range []int{3, 90} {
			m.FillRect(x, 6, 3, 42, wood)
			m.VLine(x, 6, 47, dark)
			m.FillRect(x-1, 5, 5, 2, dark)
		}
		rope := e.Hex(0xd8ccb0)
		ry := func(x int) int { return 8 + int(math.Round(3*math.Sin(float64(x-5)/86*math.Pi))) }
		for x := 6; x < 90; x++ {
			m.Set(x, ry(x), rope)
		}
		if full {
			pal := []uint32{0xeee8dc, 0xc8d8e8, 0xd8b890, 0xa83c3c, 0x5a7ab0, 0x7a9a5a, 0xe0d070}
			col := func(i int) uint32 { return pal[(seed*3+i*5)%len(pal)] }
			x := 11
			for i := 0; x < 84; i++ {
				c := e.Hex(col(i))
				sh := e.Shade(c, 0.78)
				top := ry(x) + 1
				dx := sway * (i%2*2 - 1)
				switch i % 3 {
				case 0: // a sheet
					m.FillRect(x+dx, top, 18, 17, c)
					m.VLine(x+dx+17, top, top+16, sh)
					m.HLine(x+dx, x+dx+17, top+16, sh)
					x += 22
				case 1: // a shirt, arms out
					m.FillRect(x+dx, top, 14, 3, c)
					m.FillRect(x+dx+3, top, 8, 12, c)
					m.VLine(x+dx+7, top+2, top+11, sh)
					x += 18
				default: // breeches
					m.FillRect(x+dx, top, 9, 4, c)
					m.FillRect(x+dx, top+3, 4, 10, c)
					m.FillRect(x+dx+5, top+3, 4, 10, c)
					m.VLine(x+dx+4, top+3, top+12, sh)
					x += 13
				}
			}
			for px := 8; px < 88; px += 9 {
				m.Set(px, ry(px), e.Hex(0x6a5030)) // pegs
			}
		}
		m.Outline(cOutline)
		return m
	}
	if !full {
		return &Art{Frames: []*Img{frame(0)}, OX: 48, OY: 46}
	}
	return &Art{Frames: []*Img{frame(0), frame(1)}, OX: 48, OY: 46}
}

// hangOut / takeIn change a line.
func (w *World) hangOut(o *Object) {
	o.Stage = 1
	o.Art = washingArt(true, o.Var)
	o.AnimRate = 1.5 + 3*w.Weather.Wind
}

func (w *World) takeIn(o *Object) {
	o.Stage = 0
	o.Art = washingArt(false, o.Var)
	o.AnimRate = 0
}

// homeLine: the washing line of someone's house.
func (w *World) homeLine(a *Actor) *Object {
	n := a.NPC
	if n == nil || n.Home == nil {
		return nil
	}
	for _, o := range n.Home.Map.Objects {
		if o.Kind == OWashLine && o.Var == n.Home.ID && !o.Hidden {
			return o
		}
	}
	return nil
}

// washChores: the washing to hang out or bring in, for a grown-up of the
// house who's free.
func (w *World) washChores(a *Actor, blk ActKind) *Activity {
	n := a.NPC
	if isChild(a) || blk == ActSleep || blk == ActWork && !w.IsRestDay() || n.Dead || n.Companion {
		return nil
	}
	o := w.homeLine(a)
	if o == nil || o.Spots[0].Res != nil || a.Map != o.Map {
		return nil
	}
	h := w.Hour()
	wet := w.Weather.Raining() || w.Weather.Snow > 0.2
	switch {
	case o.Stage == 0 && w.WeekDay() == washDay && h >= lineHangFrom && h < lineHangTo && !wet && o.Growth != float64(w.today1()):
		return w.planHangWashing(a, o)
	case o.Stage == 1 && (wet || h >= lineInFrom || h < lineHangFrom || w.WeekDay() != washDay):
		return w.planTakeIn(a, o, wet)
	}
	return nil
}

func (w *World) planHangWashing(a *Actor, o *Object) *Activity {
	act := newAct(ActMorning, "hanging out the washing", goObj(o, SpUse), useTick(AnWork, HNone, 18, func(w *World, a *Actor, dm float64) {
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.03) {
			a.Say(pickAmb(w, "Good drying day.", "There. Let the wind do the rest.", "Washday again, already."), 2.5)
		}
	}, func(w *World, a *Actor) bool {
		if o.Stage == 0 {
			w.hangOut(o)
			o.Growth = float64(w.today1()) // hung today: once a washday
		}
		return true
	}))
	return act
}

func (w *World) planTakeIn(a *Actor, o *Object, hurry bool) *Activity {
	g := goObj(o, SpUse)
	g.Run = hurry
	act := newAct(ActMorning, "bringing in the washing", g, use(AnWork, HNone, 10, func(w *World, a *Actor) bool {
		w.takeIn(o)
		return true
	}))
	if hurry {
		a.Say(pickAmb(w, "The washing!", "Oh, not on the washing!", "Rain! The sheets!"), 2.5)
	}
	return act
}

// washRain: when the rain catches the washing out, someone runs for it.
func (w *World) washRain(a *Actor) bool {
	cur := a.NPC.Act
	if cur == nil || !cur.Interruptible || cur.Label == "bringing in the washing" || !w.Weather.Raining() {
		return false
	}
	switch cur.Kind {
	case ActCeremony, ActFlee, ActRespond, ActSleep, ActDouse, ActPursue, ActCompanion,
		ActWork, ActPatrol, ActInvestigate, ActReport, ActLesson, ActApprentice:
		return false // not from work: it waits, or someone else runs
	}
	o := w.homeLine(a)
	if o == nil || o.Stage != 1 || o.Spots[0].Res != nil || isChild(a) || a.Map != o.Map || dist(a.X, a.Y, o.X, o.Y) > 30*TS {
		return false
	}
	w.SetActivity(a, w.planTakeIn(a, o, true))
	return true
}

// Winter mornings: after a fall of snow someone from each house goes out
// with the broom and clears the doorstep, once a morning.
func (w *World) snowChores(a *Actor, blk ActKind) *Activity {
	n := a.NPC
	h := w.Hour()
	if w.Season() != 3 || h < 7 || h >= 10.5 || isChild(a) || blk == ActSleep || blk == ActWork && !w.IsRestDay() || n.Home == nil || n.Companion {
		return nil
	}
	b := n.Home
	if len(b.Doors) == 0 || b.Map != w.Over || a.Map != w.Over || b.swept == w.today1() || w.Weather.Snow > 0.6 {
		return nil
	}
	b.swept = w.today1()
	ox, oy := b.Outside()
	x, y := tileCenter(ox, oy)
	return newAct(ActMorning, "clearing the snow from the step", goTo(b.Map, x, y), &Step{Kind: SFace, X: x, Y: y - 20},
		useTick(AnSweep, HBroom, 10, func(w *World, a *Actor, dm float64) {
			if w.amb().Chance(dm * 1.5) {
				w.EmitAmb(a.Map, PDust, a.X+w.amb().FRange(-10, 10), a.Y, 2, 2, 0xf4f8fc)
			}
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.03) {
				a.Say(pickAmb(w, "More of it every morning.", "Mind the step, it's slippery.", "Cold enough for you?"), 2.2)
			}
		}, nil))
}
