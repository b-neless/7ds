package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Washing at home. A washstand (a jug and basin on a stand, made at the
// bench) lets you wash your face and hands without going out to the well;
// a copper bathtub (beaten out at the anvil) gives you a proper hot soak
// in your own home, like the Kettle's bath without paying Marta.

const homeBathMinutes = 40

func init() {
	Items[IWashstandKit] = &ItemDef{Name: "Washstand kit", Cat: CatMisc, Price: 16, Desc: "A jug and basin on a little wooden stand. Set it up at home to wash without going out to the well."}
	Items[IBathtubKit] = &ItemDef{Name: "Bathtub kit", Cat: CatMisc, Price: 70, Desc: "A copper tub. Set it up at home for a hot bath whenever you like."}
	finishItems(IWashstandKit, IBathtubKit)
	furnitureKits = append(furnitureKits, IWashstandKit, IBathtubKit)
	Recipes = append(Recipes,
		Recipe{IWashstandKit, 1, StBench, map[ItemID]int{IWood: 2, IStone: 1}, 1},
		Recipe{IBathtubKit, 1, StAnvil, map[ItemID]int{IIronIngot: 1, ICopperOre: 3}, 3},
	)
}

func paintWashIcon(m *Img, id ItemID) bool {
	switch id {
	case IWashstandKit:
		m.FillRect(4, 8, 2, 7, e.Hex(0x8a5a32))
		m.FillRect(10, 8, 2, 7, e.Hex(0x8a5a32))
		m.FillRect(3, 7, 10, 2, e.Hex(0xa87444))
		m.FillEllipse(3, 4, 10, 4, e.Hex(0xe8e0d0))
		m.FillEllipse(5, 4, 6, 2, e.Hex(0x7ab0d8))
	case IBathtubKit:
		m.FillEllipse(1, 5, 14, 9, e.Hex(0xc07a3a))
		m.FillEllipse(2, 5, 12, 4, e.Hex(0x8ac0e0))
		m.FillRect(2, 12, 2, 2, e.Hex(0x7a4a24))
		m.FillRect(12, 12, 2, 2, e.Hex(0x7a4a24))
	default:
		return false
	}
	return true
}

// WashUp: at your own washstand.
func (w *World) WashUp(a *Actor) string {
	pd := a.P
	pd.Needs.Hygiene = math.Min(100, pd.Needs.Hygiene+45)
	pd.cleanClothes()
	pd.washBlood(0.6)
	a.PlayAnim(AnFarm, HNone, 1.2)
	w.Sound("splash", a)
	w.coolOff(a)
	return "You splash your face and scrub your hands. Better."
}

// HomeBath: a long soak in your own tub.
func (g *Game) HomeBath() string {
	w := g.W
	p := w.Player
	g.SkipTime(w.Clock+homeBathMinutes, "You heat the water and soak...", func() {
		pd := p.P
		pd.Needs.Hygiene = 100
		pd.cleanClothes()
		pd.Needs.Warmth = 100
		pd.Blood = 0
		pd.Hangover = math.Max(0, pd.Hangover-60)
		p.St = p.MaxSt
		w.Toast("Clean and warm, in your own home. (Hygiene restored)", 0xa0e0ff)
	})
	return ""
}

// PaintWashstand: a jug and basin on a little stand.
func PaintWashstand() *Img {
	m := e.NewImage(22, 34)
	wood := e.Hex(0x8a5a32)
	m.FillRect(3, 16, 3, 18, wood)
	m.FillRect(16, 16, 3, 18, wood)
	shadedRect(m, 1, 14, 20, 4, e.Hex(0xa87444))
	m.FillRect(4, 26, 14, 2, wood) // a shelf with a towel
	m.FillRect(5, 22, 10, 4, e.Hex(0xe8dcc0))
	m.FillEllipse(1, 8, 20, 8, e.Hex(0xe8e0d0)) // the basin
	m.FillEllipse(3, 9, 16, 4, e.Hex(0x7ab0d8))
	m.FillEllipse(13, 0, 6, 10, e.Hex(0xd8d0c0)) // the jug
	m.Set(12, 3, e.Hex(0xd8d0c0))
	m.Outline(cOutline)
	return m
}

// PaintBathtub: a copper tub on little feet.
func PaintBathtub() *Img {
	m := e.NewImage(46, 26)
	cu := e.Hex(0xc07a3a)
	m.FillEllipse(1, 4, 44, 20, cu)
	m.FillEllipse(4, 4, 38, 9, e.Hex(0x7a4a24))
	m.FillEllipse(5, 5, 36, 7, e.Hex(0x8ac0e0))
	m.HLine(8, 20, 6, e.Hex(0xc8e4f4))
	for x := 8; x < 40; x += 8 {
		m.Set(x, 16, e.Lighten(cu, 0.3)) // a few highlights
	}
	m.FillRect(5, 22, 3, 4, e.Hex(0x7a4a24))
	m.FillRect(38, 22, 3, 4, e.Hex(0x7a4a24))
	m.Outline(cOutline)
	return m
}
