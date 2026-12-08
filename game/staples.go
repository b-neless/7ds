package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Each country's everyday food (WORLD BIRTH §18). A household out in the
// realm eats what its country eats: flatbread in the hot south, smoked fish
// in the north, eel stew in the marshes and on the coasts, oatcakes in the
// hills, plantain cakes in the jungle, root bake in the ash country, bread
// on the temperate plains. It's what its market sells, what a family buys
// and keeps in the pantry, what's put in front of a child at supper and
// mashed soft for a little one.

func init() {
	def := func(id ItemID, name string, cat ItemCat, price int, desc string) *ItemDef {
		d := &ItemDef{Name: name, Cat: cat, Price: price, Desc: desc}
		Items[id] = d
		return d
	}
	def(IFlatbread, "Flatbread", CatFood, 4, "Thin rounds baked on a hot stone, as they're made in the hot south. A family's everyday food there. Restores hunger.").Food = 35
	def(IOatcakes, "Oatcakes", CatFood, 4, "Hard oat rounds off a hill-country griddle. They keep for days in a pocket. Restores hunger.").Food = 35
	def(ISmokedFish, "Smoked fish", CatFood, 5, "Fish hung in the smoke of a northern hearth and eaten all winter. Restores hunger.").Food = 38
	def(IEelStew, "Eel stew", CatFood, 5, "Eel and barley stewed together, the marshes' and the coasts' daily pot. Restores hunger.").Food = 40
	def(IPlantainCake, "Plantain cake", CatFood, 4, "Mashed plantain fried in a flat cake, the jungle's everyday food. Restores hunger.").Food = 35
	def(IRootBake, "Root bake", CatFood, 4, "Tubers baked in the warm ground of the ash country, skins and all. Restores hunger.").Food = 35
	Items[IFlatbread].Held, Items[IOatcakes].Held, Items[IPlantainCake].Held, Items[IRootBake].Held = HBread, HBread, HBread, HBread
	Items[IEelStew].Held = HBowl
	finishItems(IFlatbread, IOatcakes, ISmokedFish, IEelStew, IPlantainCake, IRootBake)
}

// stapleOf: what a live place's people eat day to day.
func (w *World) stapleOf(lp *LivePlace) ItemID {
	if lp == nil || lp.Facts == nil {
		return IBread
	}
	if st := w.cultureOf(lp.Facts.S.Kingdom).Staple; st != INone {
		return st
	}
	return IBread
}

// stapleprice: what a meal of the place's food costs there: by the price
// of its grain, as bread is, and what the food's worth against bread.
func (w *World) stapleprice(lp *LivePlace, id ItemID) int {
	p := float64(w.breadPrice(lp))
	if it, b := Items[id], Items[IBread]; it != nil && b != nil && b.Price > 0 {
		p *= float64(it.Price) / float64(b.Price)
	}
	return int(math.Max(2, math.Round(p)))
}

// paintStapleIcon: the staples' icons.
func paintStapleIcon(m *Img, id ItemID) {
	switch id {
	case IFlatbread:
		m.FillEllipse(1, 6, 14, 7, e.Hex(0xd8b070))
		m.FillEllipse(3, 7, 10, 4, e.Hex(0xe8c88a))
		for _, p := range [][2]int{{5, 8}, {9, 9}, {7, 7}, {11, 8}} {
			m.Set(p[0], p[1], e.Hex(0x8a5a2a)) // the stone's scorch marks
		}
	case IOatcakes:
		for i, x := range []int{2, 6} {
			m.FillEllipse(x, 4+i*4, 8, 7, e.Hex(0xb8945a))
			m.FillEllipse(x+1, 5+i*4, 6, 4, e.Hex(0xd0b07a))
			m.Set(x+3, 7+i*4, e.Hex(0x8a6a3a))
		}
	case ISmokedFish:
		m.FillEllipse(2, 6, 11, 5, e.Hex(0x9a6a3a))
		m.FillEllipse(3, 7, 8, 2, e.Hex(0xc89a5a))
		m.FillRect(12, 6, 3, 1, e.Hex(0x7a4a2a))
		m.FillRect(12, 10, 3, 1, e.Hex(0x7a4a2a))
		m.FillRect(13, 7, 1, 3, e.Hex(0x7a4a2a))
		m.Set(4, 7, e.Hex(0x1a1a1a))
		m.VLine(8, 0, 6, e.Hex(0x6a5a4a)) // the string it hung by
	case IEelStew:
		m.FillEllipse(1, 7, 14, 8, e.Hex(0x6a5a4a))
		m.FillEllipse(2, 5, 12, 5, e.Hex(0x9a8a5a))
		m.Line(4, 7, 10, 6, e.Hex(0x4a5a5a))
		m.Set(6, 8, e.Hex(0xd8c890))
		m.Set(10, 8, e.Hex(0xd8c890))
	case IPlantainCake:
		m.FillEllipse(2, 6, 12, 8, e.Hex(0xc8902a))
		m.FillEllipse(4, 7, 8, 5, e.Hex(0xe8b848))
		m.Set(6, 9, e.Hex(0x9a6a1a))
		m.Set(9, 8, e.Hex(0x9a6a1a))
	case IRootBake:
		for i, p := range [][2]int{{2, 6}, {7, 8}, {5, 3}} {
			m.FillEllipse(p[0], p[1], 7, 5, e.Hex(0x7a5a4a))
			m.FillEllipse(p[0]+1, p[1]+1, 4, 2, e.Hex(0xa8826a))
			m.Set(p[0]+2+i%2, p[1]+3, e.Hex(0x4a3a30))
		}
	}
	m.Outline(cOutline)
}
