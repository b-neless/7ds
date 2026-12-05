package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Wildlife. Rabbits graze the meadows and deer the forest edges, away from
// the village. They bolt when you come close (deer from much further off)
// and run until they feel safe. They can be hunted, with a bow from range
// or by getting close enough to strike: a rabbit gives meat, a deer
// venison and a hide. The valley's numbers recover a little each day.

type WildKind int

const (
	WildRabbit WildKind = iota
	WildDeer
	NumWildKinds
)

type wildSpecies struct {
	Noun        string
	HP          float64
	Walk, Run   float64
	Flee        float64 // how close you can get before it bolts
	Cap         int     // how many the valley holds
	Loot        []ItemID
	Coat        [7]uint32
	NeedsTrees  bool
	MinFromHome float64 // tiles from the square
}

var wildSpeciesList = [NumWildKinds]wildSpecies{
	WildRabbit: {Noun: "rabbit", HP: 8, Walk: 22, Run: 118, Flee: 70, Cap: 8, Loot: []ItemID{IRabbitMeat},
		Coat: [7]uint32{0x6a5440, 0x8a7258, 0xb09878, 0xd0bc9c, 0xf0e8dc, 0xc8beb0, 0x4a3a2a}, MinFromHome: 14},
	WildDeer: {Noun: "deer", HP: 36, Walk: 26, Run: 132, Flee: 130, Cap: 4, Loot: []ItemID{IVenison, IVenison, IDeerHide},
		Coat: [7]uint32{0x5a3418, 0x8a5a2e, 0xb07a42, 0xd8a868, 0xf2e6d0, 0xc8b898, 0x4a3424}, NeedsTrees: true, MinFromHome: 20},
}

type Wildlife struct {
	Kind         WildKind
	HomeX, HomeY float64
	fleeT, think float64
	tx, ty       float64
	graze        bool
}

func init() {
	def := func(id ItemID, name string, cat ItemCat, price int, desc string) *ItemDef {
		d := &ItemDef{Name: name, Cat: cat, Price: price, Desc: desc}
		Items[id] = d
		return d
	}
	def(IRabbitMeat, "Rabbit", CatFood, 4, "A brace of rabbit. Better in a stew.").Food = 6
	def(IVenison, "Venison", CatFood, 9, "Lean red meat from a forest deer. Roast it.").Food = 10
	def(IDeerHide, "Deer hide", CatMaterial, 14, "A supple hide, worth good coin to a leatherworker.")
	def(IRabbitStew, "Rabbit stew", CatFood, 15, "Rabbit and carrots, slow cooked.").Food = 55
	def(IRoastVenison, "Roast venison", CatFood, 18, "Seared over the fire. A hunter's supper.").Food = 50
	finishItems(IRabbitMeat, IVenison, IDeerHide, IRabbitStew, IRoastVenison)
}

func paintWildIcon(m *Img, id ItemID) bool {
	switch id {
	case IRabbitMeat:
		m.FillEllipse(3, 5, 10, 7, e.Hex(0xc87a6a))
		m.FillEllipse(4, 6, 6, 3, e.Hex(0xe8a898))
		m.FillRect(11, 4, 3, 2, e.Hex(0xf0e8dc))
	case IVenison:
		m.FillEllipse(2, 4, 12, 9, e.Hex(0x9a3a2a))
		m.FillEllipse(4, 5, 7, 4, e.Hex(0xc85a48))
		m.FillEllipse(2, 10, 12, 3, e.Hex(0xf0e0d0))
	case IDeerHide:
		m.FillEllipse(2, 3, 12, 11, e.Hex(0xb07a42))
		m.FillRect(1, 5, 2, 2, e.Hex(0xb07a42))
		m.FillRect(13, 5, 2, 2, e.Hex(0xb07a42))
		m.FillEllipse(5, 6, 6, 5, e.Hex(0xd8a868))
	case IRabbitStew:
		m.FillEllipse(1, 7, 14, 8, e.Hex(0x7a5a3a))
		m.FillEllipse(2, 5, 12, 5, e.Hex(0xb07a4a))
		m.Set(5, 6, e.Hex(0xe87a2a))
		m.Set(9, 7, e.Hex(0xe8c8b8))
	case IRoastVenison:
		m.FillEllipse(2, 5, 12, 8, e.Hex(0x7a3a1a))
		m.FillEllipse(4, 6, 7, 4, e.Hex(0xa85a30))
		m.Line(12, 3, 14, 1, e.Hex(0xf0e8dc))
	default:
		return false
	}
	return true
}

func (w *World) SpawnWild(m *Map, x, y float64, k WildKind) *Actor {
	sp := &wildSpeciesList[k]
	a := &Actor{ID: w.NewID(), Name: capFirst(sp.Noun), Kind: KWild, Map: m, X: x, Y: y, Speed: sp.Walk, Inv: NewInv(), Size: 5, Dir: DirLeft}
	a.MaxHP, a.HP = sp.HP, sp.HP
	if k == WildDeer {
		a.Size = 8
	}
	a.Wild = &Wildlife{Kind: k, HomeX: x, HomeY: y, tx: x, ty: y}
	w.Actors = append(w.Actors, a)
	return a
}

// wildSpot finds somewhere a creature of this kind would live.
func (w *World) wildSpot(k WildKind) (float64, float64, bool) {
	m := w.Over
	sp := &wildSpeciesList[k]
	r := w.amb()
	for tries := 0; tries < 600; tries++ {
		tx, ty := 3+r.Intn(m.W-6), 3+r.Intn(m.H-6)
		if m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 {
			continue
		}
		if math.Hypot(float64(tx)-60, float64(ty)-45.5) < sp.MinFromHome {
			continue
		}
		if p := w.Player; p != nil && p.Map == m && dist(p.X, p.Y, float64(tx*TS), float64(ty*TS)) < 12*TS {
			continue // nothing pops up under your nose
		}
		if sp.NeedsTrees {
			trees := 0
			for _, o := range m.Objects {
				if o.Kind == OTree && iabs(o.TX-tx) <= 4 && iabs(o.TY-ty) <= 4 {
					trees++
				}
			}
			if trees < 3 {
				continue
			}
		}
		x, y := tileCenter(tx, ty)
		return x, y, true
	}
	return 0, 0, false
}

func iabs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// wildlifeDay tops the valley's game back up, a little at a time.
func (w *World) wildlifeDay(initial bool) {
	count := [NumWildKinds]int{}
	for _, a := range w.Actors {
		if a.Wild != nil && !a.Removed {
			count[a.Wild.Kind]++
		}
	}
	for k := WildKind(0); k < NumWildKinds; k++ {
		add := 2
		if initial {
			add = wildSpeciesList[k].Cap
		}
		for i := 0; i < add && count[k] < wildSpeciesList[k].Cap; i++ {
			if x, y, ok := w.wildSpot(k); ok {
				w.SpawnWild(w.Over, x, y, k)
				count[k]++
			}
		}
	}
}

func (w *World) updateWildlife(dt float64) {
	p := w.Player
	for _, a := range w.Actors {
		if a.Wild == nil || a.Removed {
			continue
		}
		if p != nil && a.Map != p.Map && (w.Tick+a.ID)%6 != 0 {
			continue
		}
		wl := a.Wild
		sp := &wildSpeciesList[wl.Kind]
		a.AnimT += dt
		if a.HurtT > 0 {
			a.HurtT -= dt
		}
		w.applyKnockback(a, dt)
		wl.fleeT -= dt
		wl.think -= dt
		a.Moving = false
		// bolt from anyone close (riding horses spook them too)
		if p != nil && p.Map == a.Map && !p.Removed && dist(a.X, a.Y, p.X, p.Y) < sp.Flee {
			wl.fleeT = 2.5
		}
		if wl.fleeT > 0 && p != nil {
			dx, dy := a.X-p.X, a.Y-p.Y
			d := math.Max(1, math.Hypot(dx, dy))
			step := sp.Run * dt
			ox, oy := a.X, a.Y
			w.moveBy(a, dx/d*step, dy/d*step)
			if math.Hypot(a.X-ox, a.Y-oy) < step*0.3 {
				// cornered: dart sideways
				w.moveBy(a, -dy/d*step, dx/d*step)
			}
			a.Moving = true
			a.Dir = dirFromVec(dx, dy)
			wl.graze = false
			wl.HomeX, wl.HomeY = a.X, a.Y // settle wherever it ends up
			continue
		}
		// amble and graze
		if wl.think <= 0 {
			wl.think = 2 + w.amb().Float()*5
			wl.graze = w.amb().Chance(0.5)
			wl.tx = wl.HomeX + w.amb().FRange(-3, 3)*TS
			wl.ty = wl.HomeY + w.amb().FRange(-2, 2)*TS
		}
		if !wl.graze {
			dx, dy := wl.tx-a.X, wl.ty-a.Y
			if d := math.Hypot(dx, dy); d > 3 {
				step := math.Min(d, sp.Walk*dt)
				if !w.moveBy(a, dx/d*step, dy/d*step) {
					wl.think = 0
				}
				a.Moving = true
				a.Dir = dirFromVec(dx, dy)
			}
		}
	}
}

// killWild: a hunted creature falls; the hunter takes what it gives.
func (w *World) killWild(src, t *Actor) {
	t.Removed = true
	w.Emit(t.Map, PDust, t.X, t.Y, 4, 10, 0x9a8a7a)
	if src == nil || src != w.Player {
		return
	}
	sp := &wildSpeciesList[t.Wild.Kind]
	got := map[ItemID]int{}
	for _, id := range sp.Loot {
		got[id]++
	}
	msg := ""
	for _, id := range sp.Loot {
		if n := got[id]; n > 0 {
			src.Inv.Add(id, n)
			logCatch(src, id, n)
			if msg != "" {
				msg += ", "
			}
			msg += itemCount(id, n)
			got[id] = 0
		}
	}
	w.Float(t.Map, t.X, t.Y-24, "+"+msg, 0xe0c090)
	w.Toast(fmt.Sprintf("You bring down a %s: %s.", sp.Noun, msg), 0xe0d0a0)
}

var wildCache = map[string]*Img{}

func wildFrame(a *Actor) *Img {
	wl := a.Wild
	sp := &wildSpeciesList[wl.Kind]
	dn, flip := "left", false
	switch a.Dir {
	case DirDown:
		dn = "down"
	case DirUp:
		dn = "up"
	case DirRight:
		flip = true
	}
	f := 0
	if a.Moving {
		speed := 8.0
		if wl.fleeT > 0 {
			speed = 14
		}
		f = [4]int{0, 1, 0, 2}[int(a.AnimT*speed)%4]
	} else if wl.graze && dn == "left" && wl.Kind == WildDeer {
		f = 3
	}
	key := fmt.Sprintf("%s/%s/%d/%v", sp.Noun, dn, f, flip)
	if img, ok := wildCache[key]; ok {
		return img
	}
	spr := pxl(fmt.Sprintf("wild_%s_%s_%d", sp.Noun, dn, f))
	if spr == nil {
		spr = pxl(fmt.Sprintf("wild_%s_%s_0", sp.Noun, dn))
	}
	var img *Img
	if spr != nil {
		c := sp.Coat
		pal := pxlPalette{'1': e.Hex(c[0]), '2': e.Hex(c[1]), '3': e.Hex(c[2]), '4': e.Hex(c[3]), 'c': e.Hex(c[4]), 'C': e.Hex(c[5]), 'b': e.Hex(c[6]),
			'e': e.Hex(0x1c1626), 'n': e.Hex(0x2a2228), 'p': e.Hex(0xe08a8a)}
		img = e.NewImage(spr.w, spr.h)
		drawPxl(img, spr, 0, 0, pal, false, flip)
	} else {
		img = e.NewImage(10, 8)
		img.FillEllipse(0, 0, 10, 8, e.Hex(sp.Coat[2]))
		img.Outline(cOutline)
	}
	wildCache[key] = img
	return img
}
