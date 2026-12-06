package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Your own campfire. Use a bundle of firewood outdoors to build a fire
// where you stand. It burns until morning (less in the rain), warms
// anyone near it, lights the dark, keeps you warm on your bedroll, and
// you can cook on it: grill a fish, spit-roast a rabbit, roast venison or
// boar. Sit by it, wait by it, or kick it out when you're done.

const campfireHours = 8

func init() {
	Items[IGrilledFish] = &ItemDef{Name: "Grilled trout", Cat: CatFood, Price: 9, Food: 34, Desc: "A trout cooked on a stick over an open fire. Smoky and good."}
	Items[IRoastRabbit] = &ItemDef{Name: "Spit-roast rabbit", Cat: CatFood, Price: 12, Food: 42, Desc: "A rabbit turned over the fire until the skin crackles."}
	finishItems(IGrilledFish, IRoastRabbit)
	Recipes = append(Recipes,
		Recipe{IGrilledFish, 1, StCampfire, map[ItemID]int{IFish: 1}, 1},
		Recipe{IRoastRabbit, 1, StCampfire, map[ItemID]int{IRabbitMeat: 1}, 1},
		Recipe{IRoastVenison, 1, StCampfire, map[ItemID]int{IVenison: 1}, 1},
		Recipe{IRoastBoar, 1, StCampfire, map[ItemID]int{IBoarMeat: 1}, 1},
	)
}

func paintCampfireIcon(m *Img, id ItemID) bool {
	switch id {
	case IGrilledFish:
		m.Line(1, 14, 14, 1, e.Hex(0x8a6a4a))
		m.FillEllipse(3, 5, 10, 6, e.Hex(0xb8743a))
		m.FillEllipse(4, 6, 6, 3, e.Hex(0xd89a5a))
		m.Set(11, 6, e.Hex(0x3a2418))
	case IRoastRabbit:
		m.Line(0, 9, 15, 9, e.Hex(0x8a6a4a))
		m.FillEllipse(3, 5, 10, 8, e.Hex(0x9a5a2a))
		m.FillEllipse(5, 6, 5, 3, e.Hex(0xc88048))
	default:
		return false
	}
	return true
}

// BuildCampfire: a bundle of firewood, here.
func (w *World) BuildCampfire(p *Actor) string {
	if msg := w.StokeHomeFire(p); msg != "" {
		return msg // at home: it goes in the stove
	}
	m := p.Map
	if m == nil || m.Indoor || m.Under || w.BuildingAt(m, p.X, p.Y) != nil {
		return "Not indoors! Build it outside."
	}
	if m.Transient && m.Town != "road" {
		return "Not in a town's street: the watch would have it out in a moment."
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
	t := m.At(tx, ty)
	if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || w.objAt(m, tx, ty) || w.cropAt(m, tx, ty) != nil || t.IsWater() || t == TIce || t == TBridge || t == TFloorWood {
		return "Not there. Face a clear patch of ground."
	}
	if w.Weather.Raining() && w.Weather.Rain > 0.7 {
		if p.Inv.Count(ITinder) == 0 {
			return "It's pouring. The kindling won't catch. (A dry fuel bundle would.)"
		}
		if p.Inv.Count(IFirewood) > 0 {
			p.Inv.Take(ITinder, 1) // the dry twist catches under your coat
		}
	}
	if !p.Inv.Take(IFirewood, 1) {
		return ""
	}
	w.placeCampfire(m, tx, ty, campfireHours*60)
	p.PlayAnim(AnFarm, HNone, 1.2)
	w.Sound("fire", p)
	return "You stack the wood and strike a spark. The fire catches."
}

func (w *World) placeCampfire(m *Map, tx, ty int, life float64) *Object {
	o := w.put(m, OCampfire, tx, ty, 1, 1, &Art{Frames: []*Img{PaintCampfire(0), PaintCampfire(1), PaintCampfire(2), PaintCampfire(3)}, OX: 15, OY: 26})
	o.AnimRate, o.Light, o.LightC, o.Lit = 8, 110, 0xff8a30, true
	o.addSpot(0, 18, DirUp, SpSit).addSpot(-24, 0, DirRight, SpSit)
	o.Owner = w.Player
	o.Life = life
	return o
}

// CampfireSave: a fire of yours still burning when you saved.
type CampfireSave struct {
	Map    string
	TX, TY int
	Life   float64
}

func (w *World) saveCampfires() []CampfireSave {
	var out []CampfireSave
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OCampfire && o.Owner != nil && o.Owner == w.Player {
				out = append(out, CampfireSave{Map: m.ID, TX: o.TX, TY: o.TY, Life: o.Life})
			}
		}
	}
	return out
}

func (w *World) loadCampfires(cs []CampfireSave) {
	for _, c := range cs {
		if m := w.Maps[c.Map]; m != nil && c.Life > 0 {
			w.placeCampfire(m, c.TX, c.TY, c.Life)
		}
	}
}

// updateCampfires: your fires burn down (faster in rain) and go out.
func (w *World) updateCampfires(dm float64) {
	p := w.Player
	var out []*Object
	for _, m := range w.MapList {
		if m.Indoor || m.Under {
			continue
		}
		for _, o := range m.Objects {
			if o.Kind != OCampfire || o.Owner == nil || o.Owner != p {
				continue
			}
			burn := dm
			if w.Weather.Raining() {
				burn *= 1 + 3*w.Weather.Rain
			}
			o.Life -= burn
			if o.Life <= 0 {
				out = append(out, o)
			}
		}
	}
	for _, o := range out {
		for _, a := range w.Actors {
			if a.Seat == o {
				w.StandUp(a)
			}
		}
		w.EmitAmb(o.Map, PSmoke, o.X, o.Y-6, 10, 3, 0x6a6a72)
		w.RemoveObject(o)
		if p != nil && p.Map == o.Map && dist(p.X, p.Y, o.X, o.Y) < 10*TS {
			w.Toast("Your fire has burned down to ash.", 0xd0c0b0)
		}
	}
}

// PutOut: kick dirt over your fire.
func (w *World) PutOut(p *Actor, o *Object) string {
	if o.Owner != p {
		return "That's not your fire to put out."
	}
	for _, a := range w.Actors {
		if a.Seat == o {
			w.StandUp(a)
		}
	}
	w.EmitAmb(o.Map, PSmoke, o.X, o.Y-6, 10, 4, 0x6a6a72)
	w.RemoveObject(o)
	return "You kick earth over the embers until the last of them dies."
}

// CampfireMenu: sit, cook, or put it out.
type CampfireMenu struct {
	Fire *Object
	l    list
}

func (m *CampfireMenu) Name() string { return "campfire" }

func (m *CampfireMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	o := m.Fire
	mine := o.Owner == p
	m.l.items = []string{"Sit by the fire", "Cook over the fire"}
	if mine {
		m.l.items = append(m.l.items, "Put the fire out", "Put more wood on")
	}
	m.l.items = append(m.l.items, "Never mind")
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-80, 160, 180, 16
	c := m.l.update(g)
	switch {
	case c == 0:
		if i := o.FreeSpot(SpSit, p); i >= 0 {
			w.SitOn(p, o, i)
		}
		p.HP = math.Min(p.MaxHP, p.HP+10)
		return true
	case c == 1:
		g.UI.close(m)
		g.UI.open(&CraftMenu{Obj: o, St: StCampfire})
		return false
	case c == 2 && mine:
		w.Toast(w.PutOut(p, o), 0xd0c0b0)
		return true
	case c == 3 && mine:
		w.Toast(w.FeedFire(p, o), 0xf0c080)
		return false
	case c == -2 || c == len(m.l.items)-1:
		return true
	}
	return false
}

func (m *CampfireMenu) Draw(g *Game, fb *Img) {
	panel(fb, ScreenW/2-96, 130, 200, 32+16*len(m.l.items))
	title := "A campfire."
	if m.Fire.Owner == g.W.Player {
		title = fmt.Sprintf("Your fire. About %d hours left in it.", int(m.Fire.Life/60)+1)
	}
	fb.Text(ScreenW/2-84, 140, title, uiInk, 1)
	m.l.draw(fb, uiInk)
}

// FeedFire: another stick or two on your fire keeps it going longer, up
// to what the hearth of stones can hold.
func (w *World) FeedFire(p *Actor, o *Object) string {
	if o.Owner != p {
		return "That's not your fire."
	}
	most := float64(campfireHours * 60 * 2)
	if o.Life > most-60 {
		return "It's banked as high as it'll go."
	}
	if !p.Inv.Take(IFirewood, 1) {
		if !p.Inv.Take(ITinder, 1) {
			return "You've no firewood. Dead sticks lie under the trees."
		}
		o.Life = math.Min(most, o.Life+campfireHours*15) // it flares and dies down
		w.EmitAmb(o.Map, PSpark, o.X, o.Y-10, 8, 6, 0xffb060)
		return "The dry bundle flares up and settles. Not long, but it'll do."
	}
	o.Life = math.Min(most, o.Life+campfireHours*60)
	w.EmitAmb(o.Map, PSpark, o.X, o.Y-10, 8, 6, 0xffb060)
	w.Sound("fire", p)
	return fmt.Sprintf("You put more wood on. About %d hours left in it.", int(o.Life/60)+1)
}
