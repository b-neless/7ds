package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Crows and scarecrows. Crows come down on an unguarded garden at first
// light and peck at whatever's coming up, setting it back a day or so.
// You'll find them there in the morning, hopping between the rows; they
// clear off with a racket when you come near. A scarecrow (make one at a
// bench from wood, straw and rope) keeps them off every crop within six
// paces of it. Take it down again whenever you like.

const scarecrowReach = 6 * TS

func init() {
	Items[IScarecrow] = &ItemDef{Name: "Scarecrow", Cat: CatMisc, Price: 15, Desc: "A straw man on a pole in an old coat. Set it up by your crops (use it outdoors) and the crows keep away."}
	finishItems(IScarecrow)
	Recipes = append(Recipes, Recipe{IScarecrow, 1, StBench, map[ItemID]int{IWood: 2, IWheat: 3, IRope: 1}, 1})
}

func paintScarecrowIcon(m *Img, id ItemID) bool {
	if id != IScarecrow {
		return false
	}
	m.VLine(8, 3, 15, e.Hex(0x7a5232))
	m.HLine(2, 13, 6, e.Hex(0x7a5232))
	m.FillRect(5, 5, 6, 6, e.Hex(0x5a6a8a))
	m.FillEllipse(6, 1, 5, 5, e.Hex(0xd8c088))
	m.FillRect(4, 0, 9, 2, e.Hex(0x6a4a2a))
	return true
}

// ScarecrowSpot is a scarecrow you've put up.
type ScarecrowSpot struct {
	Map    string
	TX, TY int
}

// PutUpScarecrow plants it in front of you.
func (w *World) PutUpScarecrow(p *Actor) string {
	m := p.Map
	if m == nil || m.Indoor || m.Under {
		return "A scarecrow belongs outdoors."
	}
	tx, ty := p.TileXY()
	switch p.Dir {
	case DirLeft:
		tx--
	case DirRight:
		tx++
	case DirUp:
		ty--
	default:
		ty++
	}
	if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || w.objAt(m, tx, ty) || w.cropAt(m, tx, ty) != nil {
		return "Not there. Face a clear spot beside your crops."
	}
	if !p.Inv.Take(IScarecrow, 1) {
		return ""
	}
	w.placeScarecrow(m, tx, ty)
	p.P.Scarecrows = append(p.P.Scarecrows, ScarecrowSpot{Map: m.ID, TX: tx, TY: ty})
	return "You drive the pole in and straighten its hat. The crows won't like it."
}

func (w *World) placeScarecrow(m *Map, tx, ty int) *Object {
	o := w.put(m, OScarecrow, tx, ty, 1, 1, single(PaintScarecrow(), 14, 44))
	o.Owner = w.Player
	return o
}

// TakeDownScarecrow: back into your pack.
func (w *World) TakeDownScarecrow(p *Actor, o *Object) string {
	keep := p.P.Scarecrows[:0]
	for _, s := range p.P.Scarecrows {
		if !(s.Map == o.Map.ID && s.TX == o.TX && s.TY == o.TY) {
			keep = append(keep, s)
		}
	}
	p.P.Scarecrows = keep
	w.RemoveObject(o)
	p.Inv.Add(IScarecrow, 1)
	return "You pull up the scarecrow and tuck it under your arm."
}

// restoreScarecrows puts saved scarecrows back up.
func (w *World) restoreScarecrows() {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	for _, s := range p.P.Scarecrows {
		m := w.Maps[s.Map]
		if m == nil {
			continue
		}
		dup := false
		for _, o := range m.Objects {
			if o.Kind == OScarecrow && o.TX == s.TX && o.TY == s.TY {
				dup = true
			}
		}
		if !dup {
			w.placeScarecrow(m, s.TX, s.TY)
		}
	}
}

// guarded: a scarecrow stands near this crop.
func guarded(c *Object) bool {
	for _, o := range c.Map.Objects {
		if o.Kind == OScarecrow && !o.Hidden && dist(o.X, o.Y, c.X, c.Y) <= scarecrowReach {
			return true
		}
	}
	return false
}

// crowsDay: at first light, crows find the unguarded gardens.
func (w *World) crowsDay() {
	p := w.Player
	if p == nil || w.Season() == 3 {
		return
	}
	for _, m := range w.MapList {
		if m.Indoor || m.Under {
			continue
		}
		var crops []*Object
		for _, o := range m.Objects {
			if o.Kind == OCrop && o.Planted && o.Owner == p && !o.Hidden && o.Growth >= 1 && !guarded(o) {
				crops = append(crops, o)
			}
		}
		if len(crops) == 0 {
			continue
		}
		// only where there are crows: the more there are about, the likelier
		odds := 0.35
		if w.Eco != nil && m == w.Over {
			ri := w.ecoRegionAt(m, crops[0].X, crops[0].Y)
			if ri >= 0 {
				rg := w.Eco.Regions[ri]
				ci := birdIdx("crow")
				odds *= math.Min(1, rg.Birds[ci].count()/12)
			}
		}
		if !w.amb().Chance(odds) {
			continue
		}
		// a few of them come down on part of the garden
		hit := 1 + w.amb().Intn(min(3, len(crops)))
		for i := 0; i < hit; i++ {
			c := crops[w.amb().Intn(len(crops))]
			c.Growth = math.Max(1, c.Growth-0.8)
			if int(c.Growth) != c.Stage {
				c.Stage = int(c.Growth)
				c.Art = cropArt(c.Var, c.Stage)
			}
			w.placeCrow(m, c.X+w.amb().FRange(-10, 10), c.Y+w.amb().FRange(-6, 4))
		}
		p.P.CrowDay = w.today1()
	}
}

func (w *World) placeCrow(m *Map, x, y float64) *Object {
	o := &Object{Kind: OCrow, Map: m, X: x, Y: y, TX: int(x) / TS, TY: int(y) / TS, Bld: -1}
	o.Art = &Art{Frames: []*Img{PaintCrow(0), PaintCrow(1)}, OX: 6, OY: 9}
	o.AnimRate = 0.9
	return w.AddObject(o)
}

// updateCrows: they lift off when you come near, or by late morning.
func (w *World) updateCrows() {
	p := w.Player
	var gone []*Object
	told := false
	for _, m := range w.MapList {
		if m.Indoor || m.Under {
			continue
		}
		for _, o := range m.Objects {
			if o.Kind != OCrow {
				continue
			}
			near := p != nil && p.Map == m && dist(p.X, p.Y, o.X, o.Y) < 4*TS
			if near || w.Hour() >= 11 || w.Hour() < 4 {
				gone = append(gone, o)
				if near {
					w.EmitAmb(m, PBird, o.X, o.Y-4, 2, 1, 0)
					if !told {
						told = true
						w.Sound("caw", nil)
						if p.P.CrowDay == w.today1() {
							w.Toast("Crows! They've been at your crops. A scarecrow would keep them off.", 0xe0d0b0)
							p.P.CrowDay = -p.P.CrowDay // only the once
						}
					}
				}
			}
		}
	}
	for _, o := range gone {
		w.RemoveObject(o)
	}
}

// PaintCrow: a crow on the ground, pecking on the second frame.
func PaintCrow(frame int) *Img {
	m := e.NewImage(12, 10)
	black, sheen := e.Hex(0x1c1a22), e.Hex(0x3a3a52)
	m.FillEllipse(3, 3, 7, 5, black)
	m.Set(5, 4, sheen)
	m.Set(6, 4, sheen)
	if frame == 0 {
		m.FillEllipse(1, 1, 4, 4, black) // head up
		m.Set(0, 2, e.Hex(0x4a4a4a))
		m.Set(2, 2, e.Hex(0xe0e0e0))
	} else {
		m.FillEllipse(1, 4, 4, 4, black) // head down, pecking
		m.Set(0, 6, e.Hex(0x4a4a4a))
	}
	m.HLine(9, 11, 4, black) // tail
	m.Set(5, 8, e.Hex(0x3a3030))
	m.Set(7, 8, e.Hex(0x3a3030))
	m.Outline(cOutline)
	return m
}

// PaintScarecrow: a straw man in an old blue coat and a battered hat.
func PaintScarecrow() *Img {
	m := e.NewImage(28, 46)
	pole, straw := e.Hex(0x7a5232), e.Hex(0xd8c088)
	m.FillRect(13, 14, 2, 32, pole)
	m.FillRect(2, 16, 24, 2, pole)
	m.FillRect(8, 15, 12, 14, e.Hex(0x4a5a7a)) // coat
	m.FillRect(8, 15, 12, 2, e.Hex(0x5a6a8a))
	m.FillRect(10, 20, 2, 2, e.Hex(0xb84a3a)) // a patch
	for _, x := range []int{2, 3, 24, 25} {
		m.VLine(x, 17, 20, straw) // straw hands
	}
	m.FillRect(10, 28, 3, 4, straw)
	m.FillRect(15, 28, 3, 4, straw)
	m.FillEllipse(9, 5, 10, 10, e.Hex(0xe0d0a0)) // sack head
	m.Set(12, 9, e.Hex(0x2a2228))
	m.Set(16, 9, e.Hex(0x2a2228))
	m.HLine(12, 16, 12, e.Hex(0x8a6a4a))
	m.FillRect(7, 4, 14, 2, e.Hex(0x5a3e24)) // hat brim
	m.FillRect(10, 0, 8, 5, e.Hex(0x6a4a2a))
	m.Outline(cOutline)
	return m
}
