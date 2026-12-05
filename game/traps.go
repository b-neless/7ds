package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Snares and beehives: things you set down outside and come back to.
//
// A snare (two from a rope and some wood at the workbench) is laid on open
// grass in front of you. Each night it may catch a rabbit, more likely out
// in the meadows where rabbits live than near the village; check it to
// take the catch and set it again, or take up an empty one. Now and then a
// snare breaks.
//
// A beehive (made at the workbench) stands on grass outside. Through spring
// to autumn the bees fill it, faster with flowers nearby, and every few
// days there's honey to take. Hold a torch and the smoke calms them;
// otherwise you may be stung.

func init() {
	Items[ISnare] = &ItemDef{Name: "Snare", Cat: CatTool, Price: 5, Desc: "A wire loop on a peg. Set it on open grass (use it facing the spot); check it in the morning."}
	Items[IBeehiveKit] = &ItemDef{Name: "Beehive", Cat: CatMisc, Price: 40, Desc: "A straw skep on a stand, with a colony. Set it on grass outside; take the honey every few days."}
	finishItems(ISnare, IBeehiveKit)
	Recipes = append(Recipes,
		Recipe{ISnare, 2, StBench, map[ItemID]int{IRope: 1, IWood: 1}, 1},
		Recipe{IBeehiveKit, 1, StBench, map[ItemID]int{IWood: 3, IWheat: 4, IHoney: 1}, 2},
	)
}

func paintTrapIcon(m *Img, id ItemID) bool {
	switch id {
	case ISnare:
		m.FillRect(7, 8, 2, 7, e.Hex(0x8a5a32))
		m.FillEllipse(3, 2, 10, 8, 0)
		for a := 0.0; a < 6.28; a += 0.3 {
			m.Set(8+int(math.Cos(a)*4), 6+int(math.Sin(a)*3), e.Hex(0xb8c0c8))
		}
	case IBeehiveKit:
		m.FillEllipse(3, 2, 10, 11, e.Hex(0xd8b060))
		for y := 4; y < 13; y += 3 {
			m.HLine(4, 11, y, e.Hex(0xa8803a))
		}
		m.FillRect(7, 10, 2, 2, e.Hex(0x2a2018))
		m.FillRect(2, 13, 12, 2, e.Hex(0x8a5a32))
	default:
		return false
	}
	return true
}

// grassAhead: the open grass square in front of the player, if any.
func (w *World) grassAhead(a *Actor) (int, int, bool) {
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	nx, ny := tx+int(fx), ty+int(fy)
	m := a.Map
	if m.Indoor || m.Under || !m.In(nx, ny) || m.At(nx, ny) != TGrass || !m.Walkable(nx, ny) || m.BldAt(nx, ny) >= 0 || w.objAt(m, nx, ny) || w.objAtTile(m, nx, ny) != nil {
		return 0, 0, false
	}
	return nx, ny, true
}

var snareArt, hiveArt [2]*Art

func snareImg(caught bool) *Art {
	i := 0
	if caught {
		i = 1
	}
	if snareArt[i] == nil {
		m := e.NewImage(14, 10)
		m.FillRect(6, 2, 2, 7, e.Hex(0x8a5a32))
		for a := 0.0; a < 6.28; a += 0.25 {
			m.Set(7+int(math.Cos(a)*5), 6+int(math.Sin(a)*2), e.Hex(0xb8c0c8))
		}
		if caught {
			m.FillEllipse(2, 3, 10, 6, e.Hex(0x8a7258))
			m.FillEllipse(3, 4, 6, 3, e.Hex(0xb09878))
			m.FillRect(10, 1, 2, 3, e.Hex(0x8a7258))
		}
		m.Outline(cOutline)
		snareArt[i] = single(m, 7, 9)
	}
	return snareArt[i]
}

func hiveImg(full bool) *Art {
	i := 0
	if full {
		i = 1
	}
	if hiveArt[i] == nil {
		m := e.NewImage(22, 30)
		wood := e.Hex(0x8a5a32)
		m.FillRect(3, 22, 16, 3, wood)
		m.FillRect(4, 25, 2, 5, wood)
		m.FillRect(16, 25, 2, 5, wood)
		straw := e.Hex(0xd8b060)
		m.FillEllipse(3, 3, 16, 20, straw)
		for y := 6; y < 22; y += 3 {
			m.HLine(4, 17, y, e.Hex(0xa8803a))
		}
		m.FillRect(9, 17, 4, 3, e.Hex(0x2a2018))
		if full {
			m.FillEllipse(14, 14, 5, 4, e.Hex(0xf0c040))
			m.Set(15, 15, e.Hex(0xfff0a0))
		}
		m.Outline(cOutline)
		hiveArt[i] = single(m, 11, 29)
	}
	return hiveArt[i]
}

// SetTrap: lay a snare or stand a hive on the grass ahead.
func (w *World) SetTrap(a *Actor, id ItemID) string {
	tx, ty, ok := w.grassAhead(a)
	if !ok {
		return "Face a patch of open grass outdoors."
	}
	if !a.Inv.Take(id, 1) {
		return ""
	}
	var o *Object
	if id == ISnare {
		o = w.put(a.Map, OSnare, tx, ty, 0, 0, snareImg(false))
		o.Flat = true
	} else {
		o = w.put(a.Map, OHive, tx, ty, 1, 1, hiveImg(false))
	}
	o.Owner, o.Placed, o.Kit = a, true, id
	w.Sound("pickup", a)
	if id == ISnare {
		return "You peg the snare down in the grass. Check it in the morning."
	}
	return "You set the hive down. The bees go about their business."
}

// trapsDay: snares catch in the night; hives fill.
func (w *World) trapsDay() {
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Hidden {
				continue
			}
			switch o.Kind {
			case OSnare:
				if o.Stage > 0 {
					continue
				}
				x, y := float64(o.TX), float64(o.TY)
				chance := 0.35
				if math.Hypot(x-60, y-45.5) < 16 {
					chance = 0.05 // too near the village
				}
				for _, r := range w.Actors {
					if r.Wild != nil && !r.Removed && r.Wild.Kind == WildRabbit && r.Map == m && dist(r.X, r.Y, o.X, o.Y) < 10*TS {
						chance += 0.15
					}
				}
				if w.amb().Chance(math.Min(0.8, chance)) {
					o.Stage = 1
					o.Art = snareImg(true)
				}
			case OFishTrap:
				w.fishTrapDay(o)
			case OHive:
				if w.Season() == 3 || o.Stage >= 3 {
					continue
				}
				o.Stage++
				if o.Stage >= 3 {
					o.Art = hiveImg(true)
				}
			}
		}
	}
}

// UseTrap: check a snare, or take the honey.
func (w *World) UseTrap(a *Actor, o *Object) string {
	switch o.Kind {
	case OSnare:
		if o.Stage == 0 {
			w.RemoveObject(o)
			a.Inv.Add(ISnare, 1)
			return "Nothing yet. You take the snare up."
		}
		o.Stage = 0
		o.Art = snareImg(false)
		a.Inv.Add(IRabbitMeat, 1)
		logCatch(a, IRabbitMeat, 1)
		a.P.GrowSkill("trapping", 0.8)
		msg := "A rabbit in the snare. You take it and set the loop again."
		if w.amb().Chance(0.12) {
			w.RemoveObject(o)
			msg = "A rabbit in the snare, but the wire's snapped. That snare's done."
		}
		return msg
	case OHive:
		if o.Stage < 3 {
			days := 3 - o.Stage
			if w.Season() == 3 {
				return "The bees are huddled up for winter."
			}
			return fmt.Sprintf("The bees are busy. Honey in %d day%s or so.", days, map[bool]string{true: "", false: "s"}[days == 1])
		}
		n := 2
		if w.nearFlowers(o) {
			n = 3
		}
		o.Stage = 0
		o.Art = hiveImg(false)
		a.Inv.Add(IHoney, n)
		smoke := a.Held == HTorch
		a.PlayAnim(AnFarm, a.Held, 1.2)
		msg := fmt.Sprintf("You lift out the comb: %d jars of honey.", n)
		if !smoke && a.P.Equip[SlotHead] == INone && w.amb().Chance(0.35) {
			a.HP = math.Max(1, a.HP-6)
			a.HurtT = 0.2
			msg += " A bee stings you. (Hold a torch next time: the smoke calms them.)"
		}
		return msg
	}
	return ""
}

func (w *World) nearFlowers(o *Object) bool {
	for _, f := range o.Map.Objects {
		if f.Kind == OFlowers && iabs(f.TX-o.TX) <= 4 && iabs(f.TY-o.TY) <= 4 {
			return true
		}
	}
	return false
}

// TrapSave persists snares and hives.
type TrapSave struct {
	Map    string
	Kind   ObjKind
	TX, TY int
	Stage  int    `json:",omitempty"`
	Name   string `json:",omitempty"`
}

func (w *World) saveTraps() []TrapSave {
	var out []TrapSave
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if (o.Kind == OSnare || o.Kind == OHive || o.Kind == OFishTrap) && !o.Hidden {
				out = append(out, TrapSave{Map: m.ID, Kind: o.Kind, TX: o.TX, TY: o.TY, Stage: o.Stage})
			}
			if o.Kind == OSnowman && !o.Hidden {
				out = append(out, TrapSave{Map: m.ID, Kind: o.Kind, TX: o.TX, TY: o.TY, Stage: o.Var, Name: o.Name})
			}
		}
	}
	return out
}

func (w *World) loadTraps(ts []TrapSave, p *Actor) {
	for _, s := range ts {
		m := w.Maps[s.Map]
		if m == nil {
			continue
		}
		if s.Kind == OSnowman {
			o := w.put(m, OSnowman, s.TX, s.TY, 1, 1, snowmanImg(s.Stage))
			o.Var, o.Name = s.Stage, s.Name
			continue
		}
		if s.Kind == OFishTrap {
			w.placeFishTrap(m, s.TX, s.TY, ItemID(s.Stage)).Owner = p
			continue
		}
		var o *Object
		if s.Kind == OSnare {
			o = w.put(m, OSnare, s.TX, s.TY, 0, 0, snareImg(s.Stage > 0))
			o.Flat, o.Kit = true, ISnare
		} else {
			o = w.put(m, OHive, s.TX, s.TY, 1, 1, hiveImg(s.Stage >= 3))
			o.Kit = IBeehiveKit
		}
		o.Stage, o.Owner, o.Placed = s.Stage, p, true
	}
}
