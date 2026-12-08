package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Muck. Animals leave it where they live: goats, sheep, hens and horses
// all add a little each day to the ground they keep to, and it piles up
// in visible heaps. Gil mucks out round the farm of a morning and digs it
// into his fields, which grow the better for it. You can muck out a heap
// yourself with a spade or a shovel, and spread the manure round your own
// crops the same way as kitchen scraps.

const muckCell = 4 // tiles to a side of a patch of ground

func init() {
	Items[IManure] = &ItemDef{Name: "Manure", Cat: CatMaterial, Price: 1, Desc: "Well-rotted muck from the pens. Use it facing one of your crops to dig it in: it grows the faster for it."}
	finishItems(IManure)
}

// muckDay: a day's droppings, and the farmer's mucking out.
func (w *World) muckDay() {
	m := w.Over
	if m == nil {
		return
	}
	if w.Muck == nil {
		w.Muck = map[[2]int]float64{}
	}
	for _, a := range w.Actors {
		if a.Removed || a.Map != m {
			continue
		}
		amt := 0.0
		switch {
		case a.Horse != nil:
			amt = 0.6
		case a.Pet != nil && (a.Pet.Kind == PetGoat || a.Pet.Kind == PetSheep):
			amt = 0.4
		case a.Pet != nil && a.Pet.Kind == PetHen:
			amt = 0.15
		}
		if amt == 0 {
			continue
		}
		tx, ty := a.TileXY()
		w.Muck[[2]int{tx / muckCell, ty / muckCell}] += amt
	}
	// Gil keeps his yard: the heaps near the farm go on his fields
	if gil := w.ByName["Gil Barrow"]; gil != nil && gil.NPC != nil && !gil.NPC.Dead && !gil.Removed && (gil.NPC.Sick == nil || !gil.NPC.Sick.bedridden()) {
		if farm := gil.NPC.Home; farm != nil {
			fx, fy := farm.Center()
			spread := 0.0
			for c, v := range w.Muck {
				cx, cy := float64(c[0]*muckCell+muckCell/2)*TS, float64(c[1]*muckCell+muckCell/2)*TS
				if dist(cx, cy, fx, fy) < 30*TS && v >= 1 {
					spread += v
					delete(w.Muck, c)
				}
			}
			for _, o := range m.Objects {
				if spread < 1 {
					break
				}
				if o.Kind == OCrop && !o.Hidden && !o.Fed && o.Owner == gil && o.Stage < 3 {
					o.Fed = true
					spread--
				}
			}
		}
	}
	w.syncMuckHeaps()
}

// syncMuckHeaps: a heap shows where enough has built up.
func (w *World) syncMuckHeaps() {
	m := w.Over
	have := map[[2]int]*Object{}
	for _, o := range m.Objects {
		if o.Kind == OMuck && !o.Hidden {
			have[[2]int{o.TX / muckCell, o.TY / muckCell}] = o
		}
	}
	for c, o := range have {
		if w.Muck[c] < 1.5 {
			w.RemoveObject(o)
		}
	}
	for c, v := range w.Muck {
		if v < 1.5 {
			continue
		}
		size := min(3, int(v/3))
		if o := have[c]; o != nil {
			if o.Var != size {
				o.Var = size
				o.Art = nativeArt(5, 5, paintMuckN(size))
			}
			continue
		}
		// a clear spot in the patch
		for dy := 0; dy < muckCell; dy++ {
			placed := false
			for dx := 0; dx < muckCell; dx++ {
				tx, ty := c[0]*muckCell+dx, c[1]*muckCell+dy
				if !m.Walkable(tx, ty) || m.At(tx, ty).IsWater() || m.BldAt(tx, ty) >= 0 || w.objAtTile(m, tx, ty) != nil || w.objAt(m, tx, ty) {
					continue
				}
				o := w.put(m, OMuck, tx, ty, 0, 0, nativeArt(5, 5, paintMuckN(size)))
				o.Flat, o.Var = true, size
				placed = true
				break
			}
			if placed {
				break
			}
		}
	}
}

// MuckOut: a heap shovelled up into manure.
func (w *World) MuckOut(a *Actor, o *Object) string {
	if !hasDigger(a) && a.P.Weapon != IPickaxe {
		return "You'll want a spade or a shovel for that."
	}
	c := [2]int{o.TX / muckCell, o.TY / muckCell}
	n := max(1, int(math.Round(w.Muck[c]/2)))
	delete(w.Muck, c)
	w.RemoveObject(o)
	a.Inv.Add(IManure, n)
	a.PlayAnim(AnFarm, HNone, 1.5)
	if a.P != nil {
		a.P.Needs.Hygiene = math.Max(0, a.P.Needs.Hygiene-8)
	}
	a.mudBoots = math.Min(1, a.mudBoots+0.4)
	return fmt.Sprintf("You muck out the heap: %s for the garden. You'll want a wash.", itemCount(IManure, n))
}

// Manure: dug in round one of your crops.
func (w *World) Manure(a *Actor) string {
	fx, fy := dirVec(a.Dir)
	px, py := a.X+fx*20, a.Y+fy*16
	var crop *Object
	bd := 30.0
	for _, o := range a.Map.Objects {
		if o.Kind == OCrop && o.Planted && o.Owner == a && !o.Hidden {
			if d := dist(px, py, o.X, o.Y-8); d < bd {
				crop, bd = o, d
			}
		}
	}
	switch {
	case crop == nil:
		return "Face one of your crops to dig it in."
	case crop.Fed:
		return "That bed's been fed already."
	case crop.Stage >= 3:
		return "That's ready to lift. Feed the next sowing."
	}
	a.Inv.Take(IManure, 1)
	crop.Fed = true
	a.SetAnim(AnFarm, HNone)
	return "You dig the manure in round the roots. It'll grow the faster for it."
}

func paintMuck(size int) *Img {
	m := e.NewImage(20, 12)
	w := 10 + size*3
	m.FillEllipse((20-w)/2, 3, w, 8, e.Hex(0x4a3a24))
	m.FillEllipse((20-w)/2+2, 4, w-6, 3, e.Hex(0x6a5232))
	m.Outline(cOutline)
	return m
}

func paintManureIcon(m *Img, id ItemID) bool {
	switch id {
	case IManure:
		m.FillEllipse(2, 6, 12, 8, e.Hex(0x4a3a24))
		m.FillEllipse(4, 7, 6, 3, e.Hex(0x6a5232))
	case IKeepsake:
		m.Line(8, 1, 8, 5, e.Hex(0xc8b878))
		m.FillEllipse(4, 5, 8, 9, e.Hex(0xb08a4a))
		m.FillEllipse(6, 7, 4, 4, e.Hex(0xe0c880))
	case IJournal: // a small bound book with a clasp
		m.FillRect(3, 2, 10, 12, e.Hex(0x6a3a22))
		m.FillRect(4, 3, 8, 10, e.Hex(0x8a4e2c))
		m.FillRect(12, 3, 1, 10, e.Hex(0xe8dcc0))
		m.FillRect(11, 7, 3, 2, e.Hex(0xc8a050))
	case IPracticeSword: // a wooden blade
		m.ThickLine(3, 13, 12, 3, 2, e.Hex(0xb08a5a))
		m.Line(4, 13, 13, 3, e.Hex(0xd0aa78))
		m.Line(3, 9, 7, 13, e.Hex(0x6a4428))
		m.Line(2, 14, 3, 13, e.Hex(0x4a3020))
	case IGoldCoin:
		m.FillEllipse(2, 5, 12, 9, e.Hex(0x7a5a3a))
		m.FillEllipse(5, 3, 6, 4, e.Hex(0xf0d060))
		m.Set(7, 4, e.Hex(0xfff0a0))
	default:
		return false
	}
	return true
}

// MuckSave: what's built up, for the save.
type MuckSave struct {
	X, Y int
	N    float64
}
