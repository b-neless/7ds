package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Sleeping out. A bedroll (Oswin sells one; or make your own at a bench
// from a pelt, rope and straw) unrolls anywhere outdoors, so a long day
// in the hills needn't end with a long walk home. You won't sleep as well
// as in a bed; on a cold night, without a fire beside you, you wake stiff
// and chilled; and nobody beds down with wolves in sight. Roll it up in
// the morning and take it with you. A bedroll left out stays where it is,
// saved and all.

func init() {
	Items[IBedroll] = &ItemDef{Name: "Bedroll", Cat: CatTool, Price: 24, Desc: "A wool blanket round a straw pad. Use it outdoors to unroll it and sleep under the stars."}
	finishItems(IBedroll)
	Recipes = append(Recipes, Recipe{IBedroll, 1, StBench, map[ItemID]int{IPelt: 1, IRope: 1, IWheat: 2}, 1})
}

func paintBedrollIcon(m *Img, id ItemID) bool {
	if id != IBedroll {
		return false
	}
	m.FillEllipse(1, 5, 14, 8, e.Hex(0x7a4a3a))
	m.FillEllipse(2, 6, 4, 6, e.Hex(0xc8a070))
	m.FillEllipse(3, 7, 2, 4, e.Hex(0x9a7048))
	m.VLine(7, 5, 12, e.Hex(0x4a3020))
	m.VLine(11, 5, 12, e.Hex(0x4a3020))
	return true
}

// BedrollSpot is where your bedroll lies unrolled, if anywhere.
type BedrollSpot struct {
	Map  string
	X, Y float64
}

// UnrollBedroll lays it out at your feet.
func (w *World) UnrollBedroll(p *Actor) string {
	m := p.Map
	if m == nil || m.Indoor || m.Under || w.BuildingAt(m, p.X, p.Y) != nil {
		return "Find somewhere outdoors to unroll it."
	}
	if p.P.Bedroll != nil {
		return "Your bedroll's already laid out somewhere."
	}
	tx, ty := p.TileXY()
	t := m.At(tx, ty)
	if t.IsWater() || t == TIce || !m.Walkable(tx, ty) {
		return "Not here."
	}
	for _, o := range m.Objects {
		if !o.Hidden && dist(o.X, o.Y, p.X, p.Y) < 18 && o.Kind != OForage && o.Kind != OLeanTo {
			return "There's no room to lie down here."
		}
	}
	if !p.Inv.Take(IBedroll, 1) {
		return ""
	}
	w.placeBedroll(m, p.X, p.Y)
	p.P.Bedroll = &BedrollSpot{Map: m.ID, X: p.X, Y: p.Y}
	return "You shake out the bedroll on the ground."
}

func (w *World) placeBedroll(m *Map, x, y float64) *Object {
	o := &Object{Kind: OBedroll, Map: m, X: x, Y: y + 8, TX: int(x) / TS, TY: int(y) / TS, Bld: -1, Owner: w.Player}
	o.Art = single(PaintBedroll(), 14, 9)
	o.Flat = true
	o.addSpot(0, -8, DirDown, SpSleep)
	return w.AddObject(o)
}

// bedrollObj: your bedroll in the world, if it's unrolled.
func (w *World) bedrollObj() *Object {
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OBedroll && o.dwell == 0 {
				return o
			}
		}
	}
	return nil
}

// RollUp: back in your pack.
func (w *World) RollUp(p *Actor, o *Object) string {
	if p.Seat == o {
		w.StandUp(p)
	}
	w.RemoveObject(o)
	p.Inv.Add(IBedroll, 1)
	p.P.Bedroll = nil
	return "You roll up the bedroll and strap it to your pack."
}

// restoreBedroll puts a bedroll left out back where it was.
func (w *World) restoreBedroll() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Bedroll == nil || w.bedrollObj() != nil {
		return
	}
	b := p.P.Bedroll
	m := w.Maps[b.Map]
	if m == nil {
		// the map's gone: hand it back rather than lose it
		p.Inv.Add(IBedroll, 1)
		p.P.Bedroll = nil
		return
	}
	w.placeBedroll(m, b.X, b.Y)
}

// campDanger: why you can't settle down here, if you can't.
func (w *World) campDanger(p *Actor) string {
	for _, a := range w.Actors {
		if a.Mon == nil || a.Removed || a.Map != p.Map {
			continue
		}
		if dist(a.X, a.Y, p.X, p.Y) < 14*TS {
			return "Not with wolves this close."
		}
	}
	if w.Crime.Pursuing {
		return "Not with the Wardens after you."
	}
	return ""
}

// campfireNear: a fire within a few steps of where you sleep.
func (w *World) campfireNear(o *Object) bool {
	for _, c := range o.Map.Objects {
		if c.Kind == OCampfire && !c.Hidden && dist(c.X, c.Y, o.X, o.Y) < 4*TS {
			return true
		}
	}
	for _, f := range w.Fires {
		if f.Map == o.Map {
			fx, fy := tileCenter(f.TX, f.TY)
			if dist(fx, fy, o.X, o.Y) < 4*TS {
				return true
			}
		}
	}
	return false
}

// wakeOnBedroll: how a night on the ground left you. Returns a remark.
func (w *World) wakeOnBedroll(p *Actor, o *Object, night bool) string {
	pd := p.P
	pd.Needs.Energy = math.Min(pd.Needs.Energy, 82) // never as good as a bed
	pd.Needs.Hygiene = math.Max(0, pd.Needs.Hygiene-12)
	msg := "You wake on the hard ground, a little stiff."
	cold := []float64{0.5, 0, 1.5, 4}[w.Season()]
	if night {
		cold += 1.5
	}
	under := w.leanToNear(o.Map, o.X, o.Y)
	if blanketNight(p) {
		cold -= 1.5 // wrapped in good wool
	}
	if w.Weather.Raining() && !under {
		cold += 1.5
	}
	if under {
		cold -= 1.5
		pd.Needs.Energy = math.Min(100, pd.Needs.Energy+4)
		msg = "You wake under the lean-to, dry, a little stiff."
	}
	if w.campfireNear(o) {
		msg = "You wake by the embers, warm enough. The birds are louder out here."
		cold -= 3
	}
	if cold >= 2.5 {
		pd.Needs.Warmth = math.Max(0, pd.Needs.Warmth-12*cold)
		msg = "You wake stiff and chilled to the bone. A fire would have helped."
	} else if w.Weather.Raining() && !w.campfireNear(o) && !under {
		msg = "You wake damp through. Rain on a bedroll is no friend."
	}
	pd.SleptOut++
	return msg
}

// PaintBedroll: a blanket unrolled on a straw pad.
func PaintBedroll() *Img {
	m := e.NewImage(28, 14)
	m.FillEllipse(0, 2, 28, 11, e.Hex(0xc8a868)) // straw
	m.FillRect(4, 3, 20, 8, e.Hex(0x7a4a3a))     // blanket
	m.FillRect(4, 3, 20, 2, e.Hex(0x9a6250))
	m.FillEllipse(1, 4, 6, 6, e.Hex(0xe8dcc0)) // the rolled pillow end
	for x := 8; x < 24; x += 5 {
		m.VLine(x, 3, 10, e.Hex(0x5a3428))
	}
	m.Outline(cOutline)
	return m
}
