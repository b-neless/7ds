package game

import (
	"fmt"
	"math"
)

// Growing your own. Seed packets now do something: sow them on the village
// allotment by Gil's field (anyone may), or in the garden round a house you
// own (the turf is turned for you). A sown square grows a little each day,
// three times as fast watered (rain counts), not at all under the snow;
// harvest it when it's ready. Your crops are yours: no theft, and Gil's
// field stays Gil's.

const allotW, allotH = 4, 3

// placeAllotment lays the village allotment beside the farm.
func (w *World) placeAllotment(m *Map) {
	best, bd := pt{-1, -1}, math.Inf(1)
	for ty := 55; ty < 76; ty++ {
		for tx := 22; tx < 58; tx++ {
			ok := true
			for y := ty; y < ty+allotH && ok; y++ {
				for x := tx; x < tx+allotW && ok; x++ {
					t := m.At(x, y)
					ok = m.Walkable(x, y) && m.BldAt(x, y) < 0 && (t == TGrass || t == TDirt) && !w.objAt(m, x, y)
				}
			}
			// a path square on each side keeps it reachable
			if !ok {
				continue
			}
			if d := math.Hypot(float64(tx)-50, float64(ty)-63); d < bd {
				bd, best = d, pt{tx, ty}
			}
		}
	}
	if best.X < 0 {
		return
	}
	for y := best.Y; y < best.Y+allotH; y++ {
		for x := best.X; x < best.X+allotW; x++ {
			m.Set(x, y, TFarm)
		}
	}
	w.Allotment = [4]int{best.X, best.Y, allotW, allotH}
	sx, sy := best.X-1, best.Y
	if m.Walkable(sx, sy) && !w.objAt(m, sx, sy) {
		s := w.put(m, OSign, sx, sy, 1, 1, single(PaintSign(), 12, 30))
		s.Name = "Village allotment: sow what you like"
	}
}

func (w *World) objAt(m *Map, tx, ty int) bool {
	for _, o := range m.Objects {
		if o.Hidden || o.Flat || o.Kind == OCrop {
			continue
		}
		if tx >= o.TX && tx < o.TX+max(1, o.TW) && ty >= o.TY && ty < o.TY+max(1, o.TH) {
			return true
		}
	}
	return false
}

func (w *World) inAllotment(m *Map, tx, ty int) bool {
	a := w.Allotment
	return m == w.Over && a[2] > 0 && tx >= a[0] && tx < a[0]+a[2] && ty >= a[1] && ty < a[1]+a[3]
}

// gardenOf: whether a square is in the garden of a house the player owns.
func (w *World) inOwnGarden(p *Actor, m *Map, tx, ty int) bool {
	if m.Indoor || m.BldAt(tx, ty) >= 0 {
		return false
	}
	for _, b := range w.Buildings {
		if b.Owner != p || b.Map != m || b.Kind == BTavern {
			continue
		}
		if tx >= b.X-3 && tx < b.X+b.W+3 && ty >= b.Y && ty < b.Y+b.H+3 {
			return true
		}
	}
	return false
}

func (w *World) cropAt(m *Map, tx, ty int) *Object {
	for _, o := range m.Objects {
		if o.Kind == OCrop && !o.Hidden && o.TX == tx && o.TY == ty {
			return o
		}
	}
	return nil
}

// facingSquare is the square in front of someone.
func facingSquare(a *Actor) (int, int) {
	fx, fy := dirVec(a.Dir)
	tx, ty := int(math.Floor(a.X/TS)), int(math.Floor((a.Y-6)/TS))
	return tx + int(fx), ty + int(fy)
}

// Sow plants a seed packet in the square ahead.
func (w *World) Sow(p *Actor, seed ItemID) string {
	kind := cropKindForSeed(seed)
	if kind == 0 || p.Inv.Count(seed) == 0 {
		return "You've no seeds."
	}
	m := p.Map
	tx, ty := facingSquare(p)
	if w.Season() == 3 {
		return "The ground's frozen hard. Sow in spring."
	}
	if why := w.sowWhen(kind); why != "" {
		return why
	}
	if w.cropAt(m, tx, ty) != nil {
		return "Something's already growing there."
	}
	t := m.At(tx, ty)
	switch {
	case w.inAllotment(m, tx, ty):
	case w.inOwnGarden(p, m, tx, ty) && (t == TGrass || t == TDirt || t == TFarm) && m.Walkable(tx, ty) && !w.objAt(m, tx, ty):
		if t != TFarm {
			m.Set(tx, ty, TFarm) // turn the turf
			m.ver++
			m.MarkDirty(tx, ty, 1, 1)
		}
	case t == TFarm:
		return "That's Gil's field. Sow on the village allotment, or in your own garden."
	default:
		return "You can sow on the village allotment by the farm, or in the garden of a house you own."
	}
	p.Inv.Take(seed, 1)
	c := w.put(m, OCrop, tx, ty, 0, 0, nil)
	c.Var = kind
	c.Owner = p
	c.Planted = true
	c.Art = cropArt(c.Var, 0)
	c.addSpot(0, -4, DirDown, SpUse)
	p.SetAnim(AnFarm, HNone)
	w.Sound("chop", p)
	if kind != 1 {
		return "You sow the " + cropDefs[kind].Name + ". Water them and they'll grow three times as fast."
	}
	return "You sow a row of seeds. Water it and it'll grow three times as fast."
}

// cropAction is the label for a crop the player is facing.
func (w *World) cropAction(p *Actor, o *Object) string {
	if o.Stage >= 3 {
		return "Harvest"
	}
	if o.Owner == p && o.Weeds >= 0.4 {
		if p.Inv.Count(IHoe) > 0 {
			return "Hoe the weeds (" + weedWord(o) + ")"
		}
		return "Pull the weeds (" + weedWord(o) + ")"
	}
	if o.Owner == p {
		if o.Lit || w.Weather.Raining() {
			return "Your crop (watered)"
		}
		return "Water your crop"
	}
	return ""
}

// WaterCrop waters one of the player's crops for the day.
func (w *World) WaterCrop(p *Actor, o *Object) string {
	if o.Owner != p {
		return ""
	}
	if o.Lit || w.Weather.Raining() {
		return fmt.Sprintf("Already watered. Stage %d of 3; it grows overnight.", o.Stage)
	}
	if p.P != nil && p.P.CanUsed >= canHolds {
		return "The watering can's empty. Fill it at a well, the river or a pond."
	}
	o.Lit = true
	w.hobby("garden", 0.3)
	if p.P != nil {
		p.P.CanUsed++
	}
	p.SetAnim(AnFarm, HCan)
	w.Emit(o.Map, PSplash, o.X, o.Y-4, 0, 4, 0xc0e0ff)
	w.Sound("splash", p)
	return "You water the seedlings."
}

// ---- saving: crops the player sowed

type PlotSave struct {
	Map    string
	TX, TY int
	Var    int
	Stage  int
	Growth float64
	Lit    bool    `json:",omitempty"`
	Fed    bool    `json:",omitempty"`
	Weeds  float64 `json:",omitempty"`
}

func (w *World) savePlots() []PlotSave {
	var out []PlotSave
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OCrop && o.Planted && !o.Hidden {
				out = append(out, PlotSave{Map: m.ID, TX: o.TX, TY: o.TY, Var: o.Var, Stage: o.Stage, Growth: o.Growth, Lit: o.Lit, Fed: o.Fed, Weeds: o.Weeds})
			}
		}
	}
	return out
}

func (w *World) loadPlots(ps []PlotSave, p *Actor) {
	for _, s := range ps {
		m := w.Maps[s.Map]
		if m == nil || w.cropAt(m, s.TX, s.TY) != nil {
			continue
		}
		if m.At(s.TX, s.TY) != TFarm {
			m.Set(s.TX, s.TY, TFarm)
		}
		c := w.put(m, OCrop, s.TX, s.TY, 0, 0, nil)
		c.Var, c.Stage, c.Growth, c.Lit, c.Fed, c.Weeds = s.Var, s.Stage, s.Growth, s.Lit, s.Fed, s.Weeds
		c.Owner, c.Planted = p, true
		c.Art = cropArt(c.Var, c.Stage)
		c.addSpot(0, -4, DirDown, SpUse)
	}
}
