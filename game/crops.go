package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// More to grow. Besides the vegetable seeds, Oswin sells pumpkin seeds
// (sow in summer; slow to ripen, but a pumpkin is a prize), strawberry
// runners and bean seeds (both for spring and summer). Each has its
// season for sowing, its pace, and a dish to go with it.

type cropDef struct {
	Seed     ItemID
	Name     string  // "pumpkins"
	Sow      [4]bool // seasons it can be sown in
	Speed    float64 // growth multiplier
	Yield    ItemID  // INone: carrots or cabbages
	Min, Max int
}

// crop kinds (Object.Var for a planted crop): 0 is Gil's wheat.
var cropDefs = map[int]cropDef{
	1: {ISeeds, "vegetables", [4]bool{true, true, true, false}, 1, INone, 2, 3},
	2: {ISeedPumpkin, "pumpkins", [4]bool{false, true, false, false}, 0.6, IPumpkin, 1, 2},
	3: {ISeedStrawberry, "strawberries", [4]bool{true, true, false, false}, 1.2, IStrawberry, 3, 5},
	4: {ISeedBean, "beans", [4]bool{true, true, false, false}, 1, IBeans, 3, 4},
}

func cropKindForSeed(id ItemID) int {
	for k := 1; k <= 4; k++ {
		if cropDefs[k].Seed == id {
			return k
		}
	}
	return 0
}

func isSeed(id ItemID) bool { return cropKindForSeed(id) != 0 }

func cropSpeed(kind int) float64 {
	if d, ok := cropDefs[kind]; ok {
		return d.Speed
	}
	return 1
}

func init() {
	def := func(id ItemID, name string, cat ItemCat, price int, food float64, desc string) {
		d := &ItemDef{Name: name, Cat: cat, Price: price, Desc: desc}
		d.Food = food
		Items[id] = d
	}
	def(ISeedPumpkin, "Pumpkin seeds", CatMisc, 4, 0, "Sow in summer, in your garden or on the allotment. Slow, but worth it.")
	def(ISeedStrawberry, "Strawberry runners", CatMisc, 3, 0, "Sow in spring or summer. Quick to fruit.")
	def(ISeedBean, "Bean seeds", CatMisc, 2, 0, "Sow in spring or summer. A good crop.")
	def(IPumpkin, "Pumpkin", CatFood, 14, 18, "A fat orange pumpkin. Bake it into a pie.")
	def(IStrawberry, "Strawberries", CatFood, 3, 8, "Sweet and red. Eat them by the handful, or bake a tart.")
	def(IBeans, "Beans", CatFood, 2, 6, "A handful of green beans.")
	def(IPumpkinPie, "Pumpkin pie", CatFood, 26, 60, "Spiced pumpkin in a short crust. An autumn favourite.")
	def(IStrawberryTart, "Strawberry tart", CatFood, 18, 40, "Strawberries glazed with honey. Summer on a plate.")
	def(IBeanBroth, "Bean broth", CatFood, 10, 45, "Beans, carrot and silverleaf. Plain and filling.")
	finishItems(ISeedPumpkin, ISeedStrawberry, ISeedBean, IPumpkin, IStrawberry, IBeans, IPumpkinPie, IStrawberryTart, IBeanBroth)
	Recipes = append(Recipes,
		Recipe{IPumpkinPie, 2, StOven, map[ItemID]int{IPumpkin: 1, IFlour: 1, IEgg: 1}, 2},
		Recipe{IStrawberryTart, 1, StOven, map[ItemID]int{IStrawberry: 3, IFlour: 1, IHoney: 1}, 2},
		Recipe{IBeanBroth, 2, StStove, map[ItemID]int{IBeans: 2, ICarrot: 1, IHerb: 1}, 1},
	)
}

func paintCropIcon(m *Img, id ItemID) bool {
	switch id {
	case ISeedPumpkin, ISeedStrawberry, ISeedBean:
		m.FillRect(3, 4, 10, 10, e.Hex(0xd8c8a0))
		m.FillRect(3, 4, 10, 2, e.Hex(0xb8a880))
		c := map[ItemID]uint32{ISeedPumpkin: 0xe8862a, ISeedStrawberry: 0xd83a3a, ISeedBean: 0x5aa040}[id]
		m.FillEllipse(6, 8, 4, 4, e.Hex(c))
	case IPumpkin:
		m.FillEllipse(1, 4, 14, 11, e.Hex(0xe0782a))
		m.FillEllipse(5, 5, 6, 9, e.Hex(0xf0963a))
		m.FillRect(7, 1, 2, 4, e.Hex(0x4a7a2a))
	case IStrawberry:
		for _, p := range [][2]int{{3, 6}, {8, 4}, {8, 9}} {
			m.FillEllipse(p[0], p[1], 5, 6, e.Hex(0xd83a3a))
			m.Set(p[0]+2, p[1]+2, e.Hex(0xf8e0a0))
			m.FillRect(p[0]+1, p[1]-1, 3, 1, e.Hex(0x4a9a3a))
		}
	case IBeans:
		for i := 0; i < 3; i++ {
			m.Line(3+i*3, 13, 6+i*3, 3, e.Hex(0x5aa040))
			m.Line(4+i*3, 13, 7+i*3, 3, e.Hex(0x7ac050))
		}
	case IPumpkinPie:
		m.FillEllipse(1, 6, 14, 8, e.Hex(0xc8883a))
		m.FillEllipse(3, 6, 10, 5, e.Hex(0xd8782a))
	case IStrawberryTart:
		m.FillEllipse(1, 6, 14, 8, e.Hex(0xd8a860))
		m.FillEllipse(3, 6, 10, 5, e.Hex(0xc83a3a))
		m.Set(6, 7, e.Hex(0xf8e0a0))
		m.Set(10, 8, e.Hex(0xf8e0a0))
	case IBeanBroth:
		m.FillEllipse(1, 7, 14, 8, e.Hex(0x7a5a3a))
		m.FillEllipse(2, 5, 12, 5, e.Hex(0xc8b070))
		m.Set(6, 6, e.Hex(0x5aa040))
		m.Set(9, 7, e.Hex(0x5aa040))
	default:
		return false
	}
	return true
}

// paintNewCrop draws the garden crops beyond wheat and vegetables.
func paintNewCrop(m *Img, kind, stage int) bool {
	leaf, leaf2 := e.Hex(0x4a9a3a), e.Hex(0x7ac050)
	switch kind {
	case 2: // pumpkin: a sprawling vine, then the fruit
		if stage == 0 {
			m.FillRect(14, 26, 4, 4, leaf)
			return true
		}
		m.FillEllipse(4, 22, 24, 9, leaf)
		m.FillEllipse(8, 23, 8, 5, leaf2)
		if stage >= 2 {
			r := 4 + (stage-2)*4
			c := e.Hex(0x9ab040)
			if stage == 3 {
				c = e.Hex(0xe0782a)
			}
			m.FillEllipse(16-r, 31-r*2+4, r*2, r*2-2, c)
			m.FillRect(15, 31-r*2+2, 2, 3, e.Hex(0x4a7a2a))
		}
	case 3: // strawberries: a low leafy clump with red fruit
		if stage == 0 {
			m.FillRect(14, 27, 4, 3, leaf)
			return true
		}
		m.FillEllipse(8, 22, 16, 9, leaf)
		m.FillEllipse(11, 23, 8, 5, leaf2)
		if stage >= 2 {
			for _, p := range [][2]int{{9, 27}, {16, 28}, {21, 26}} {
				c := e.Hex(0xf0f0c0)
				if stage == 3 {
					c = e.Hex(0xd83a3a)
				}
				m.FillRect(p[0], p[1], 3, 3, c)
			}
		}
	case 4: // beans: poles with climbing vines and pods
		h := []int{6, 14, 22, 26}[stage]
		for _, x := range []int{9, 16, 23} {
			m.FillRect(x, 31-h, 1, h, e.Hex(0x8a6a3a))
			if stage > 0 {
				for y := 31 - h + 2; y < 31; y += 3 {
					m.Set(x-1, y, leaf)
					m.Set(x+1, y+1, leaf2)
				}
			}
			if stage == 3 {
				m.FillRect(x+1, 31-h+6, 1, 4, e.Hex(0x7ac050))
				m.FillRect(x-1, 31-h+12, 1, 4, e.Hex(0x7ac050))
			}
		}
	default:
		return false
	}
	return true
}

// harvestCrop: what one of your crops gives.
func (w *World) harvestCrop(a *Actor, kind int, poor bool) string {
	d, ok := cropDefs[kind]
	if !ok {
		d = cropDefs[1]
	}
	id := d.Yield
	if id == INone {
		id = []ItemID{ICarrot, ICabbage}[w.amb().Intn(2)]
	}
	n := d.Min + w.amb().Intn(d.Max-d.Min+1)
	if poor && n > 1 {
		n-- // tired ground (environment.go)
	}
	a.Inv.Add(id, n)
	if kind == 2 {
		a.P.GrowSkill("farming", 1)
		return fmt.Sprintf("You cut %s from the vine.", map[bool]string{true: "a fine pumpkin", false: fmt.Sprintf("%d pumpkins", n)}[n == 1])
	}
	a.P.GrowSkill("farming", 0.4)
	return fmt.Sprintf("You harvest %d %s.", n, strings.ToLower(Items[id].Name))
}

// sowWhen: why it can't be sown now, if it can't.
func (w *World) sowWhen(kind int) string {
	d := cropDefs[kind]
	if d.Sow[w.Season()] {
		return ""
	}
	var when []string
	for s, ok := range d.Sow {
		if ok {
			when = append(when, SeasonNames[s])
		}
	}
	return capFirst(d.Name) + " are sown in " + strings.ToLower(strings.Join(when, " or ")) + "."
}
