package game

import (
	"fmt"
	"math"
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
	def(IBeans, "Beans", CatFood, 2, 6, "A handful from the bean poles. A small meal raw.")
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
	case 0:
		paintWheat(m, stage)
		return true
	case 1:
		if stage == 0 {
			return false
		}
		paintCabbage(m, stage)
		return true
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
	case 4: // beans: a tied tepee of poles with the vines climbing it
		paintBeans(m, stage)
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

// paintWheat: a stand of wheat: stalks of different heights leaning a
// little, leaves on the young ones, ears filling and then heavy and gold.
func paintWheat(m *Img, stage int) {
	r := e.NewRand(uint64(900 + stage))
	h := []int{4, 11, 18, 22}[stage]
	stalk := [][2]uint32{{0x5a9a3a, 0x7ab84a}, {0x4e8e36, 0x76b448}, {0x8aa844, 0xa8b850}, {0xb89038, 0xd8b450}}[stage]
	ear := [][2]uint32{{0, 0}, {0, 0}, {0x9ab84c, 0xc0d070}, {0xd8b048, 0xf0d470}}[stage]
	// a little shadow on the earth at the foot of the stand
	for x := 3; x < 29; x++ {
		m.Blend(x, 31, 0x40281808)
	}
	n := 12
	for row := 0; row < 2; row++ {
		for i := row; i < n; i += 2 {
			x0 := 3.0 + float64(i)*2.2 + r.FRange(-0.6, 0.6)
			hh := h + r.Intn(4) - 1 - (1-row)*2
			lean := r.FRange(-0.18, 0.18)
			shade := 1.0
			if row == 0 {
				shade = 0.72 // the back of the stand, in its own shade
			}
			c0, c1 := e.Shade(e.Hex(stalk[0]), shade), e.Shade(e.Hex(stalk[1]), shade)
			var tx, ty int
			for y := 0; y < hh; y++ {
				x := int(math.Round(x0 + lean*float64(y)))
				c := c0
				if y%3 == 1 {
					c = c1
				}
				m.Set(x, 30-y, c)
				tx, ty = x, 30-y
			}
			if stage >= 1 && stage <= 2 && hh > 5 {
				// a leaf off the stalk
				ly := 30 - hh/3
				dx := 1
				if i%4 < 2 {
					dx = -1
				}
				lx := int(math.Round(x0 + lean*float64(hh/3)))
				for k := 1; k <= 3; k++ {
					m.Set(lx+dx*k, ly-k/2+1, e.Shade(c1, 0.9))
				}
			}
			if stage >= 2 {
				// the ear: grains in two columns, drooping when ripe
				e0, e1 := e.Shade(e.Hex(ear[0]), shade), e.Shade(e.Hex(ear[1]), shade)
				droop := 0
				if stage == 3 {
					droop = 1
					if lean < 0 {
						droop = -1
					}
				}
				for k := 0; k < 5; k++ {
					ex := tx + droop*(k/3)
					ey := ty - 1 - k + (k/3)*droop*droop
					m.Set(ex, ey, e0)
					if k%2 == 0 {
						m.Set(ex+1, ey, e1)
					} else {
						m.Set(ex-1, ey, e1)
					}
				}
				if stage == 3 {
					m.Set(tx+droop, ty-6, e.Hex(0xf8e8a0)) // the awn catching the light
				}
			}
		}
	}
}

// paintCabbage: a head of cabbage in its spread of outer leaves.
func paintCabbage(m *Img, stage int) {
	r := float64(2 + stage*3)
	cy := 30 - r*0.5
	outer := []uint32{0x3e7a3a, 0x4a8a42}
	for k := 0; k < 5; k++ {
		a := float64(k)/5*math.Pi*2 + 0.3
		lx := 16 + math.Cos(a)*r*0.95
		ly := cy + math.Sin(a)*r*0.45
		m.FillEllipse(int(lx-r*0.55), int(ly-r*0.35), int(r*1.1)+1, int(r*0.7)+1, e.Hex(outer[k%2]))
	}
	blobShade(m, 16, cy-r*0.15, r*0.8, r*0.65, [4]uint32{e.Hex(0x4a8a4a), e.Hex(0x6ab05a), e.Hex(0x96d07a), e.Hex(0xc0e8a0)}, uint32(stage))
	// the veins of the wrapper leaves
	for k := -1; k <= 1; k++ {
		x := 16 + k*int(r*0.45)
		m.Line(x, int(cy-r*0.4), 16, int(cy+r*0.3), e.Hex(0xb8e098))
	}
	m.Outline(e.Hex(0x22401e))
}

// paintBeans: three poles tied at the top, the vines spiralling up them,
// flowers and then the pods hanging.
func paintBeans(m *Img, stage int) {
	h := []int{6, 14, 22, 27}[stage]
	top := 31 - h
	pole := e.Hex(0x8a6a3a)
	feet := [][2]int{{7, 31}, {25, 31}, {16, 31}}
	for _, f := range feet {
		m.Line(f[0], f[1], 16, top, pole)
	}
	if stage >= 1 {
		m.FillRect(15, top, 3, 1, e.Hex(0xc8b080)) // the tie
	}
	if stage == 0 {
		for _, f := range feet {
			m.Set(f[0], 30, e.Hex(0x6ab04a))
			m.Set(f[0], 29, e.Hex(0x7ac050))
		}
		return
	}
	leaf, leaf2 := e.Hex(0x3e8a36), e.Hex(0x6ab84c)
	for pi, f := range feet[:2] {
		steps := h - 2
		for s := 0; s < steps; s += 2 {
			t := float64(s) / float64(h)
			x := float64(f[0]) + (16-float64(f[0]))*t
			y := 31 - s
			side := 1
			if (s/2+pi)%2 == 0 {
				side = -1
			}
			xi := int(math.Round(x))
			m.Set(xi+side, y, leaf)
			m.Set(xi+side*2, y, leaf2)
			m.Set(xi+side, y-1, leaf2)
			if stage == 2 && s%6 == 4 {
				m.Set(xi-side, y, e.Hex(0xe85a4a)) // the scarlet flowers
			}
			if stage == 3 && s%5 == 3 {
				m.Line(xi-side, y+1, xi-side, y+4, e.Hex(0x7ac050)) // a pod
			}
		}
	}
}
