package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Sheep. Gil keeps a small flock on the meadow by his farmhouse: white
// ewes, a cream one and the black sheep of the family. They graze
// together and bleat now and then. From the seventh of Bloomtide Gil
// spends his mornings shearing: he catches each in turn and she trots off
// thin and leggy, her fleece in his sack, which goes to Oswin's to sell.
// Through the summer they're shorn; the wool has grown back by autumn. At
// the bench three fleeces and a rope make a warm travelling cloak, and in
// shearing time Gil will pay you to help (a fleece of your own thrown in).

const (
	shearFrom = 7 // the spring day the shearing starts
	flockSize = 6
)

func init() {
	Items[IFleece] = &ItemDef{Name: "Fleece", Cat: CatMaterial, Price: 8,
		Desc: "A rolled fleece, greasy with lanolin and smelling of sheep. Spun and woven, it's a warm cloak."}
	finishItems(IFleece)
	Recipes = append(Recipes, Recipe{ITravelCloak, 1, StBench, map[ItemID]int{IFleece: 3, IRope: 1}, 1})
}

func paintFleeceIcon(m *Img, id ItemID) bool {
	if id != IFleece {
		return false
	}
	c, l, d := e.Hex(0xece4d0), e.Hex(0xfaf6ec), e.Hex(0xb8ac94)
	for _, p := range [][3]int{{4, 9, 4}, {8, 8, 4}, {11, 9, 4}, {6, 11, 4}, {10, 11, 3}} {
		m.FillCircle(p[0], p[1], p[2], c)
	}
	for _, p := range [][2]int{{5, 7}, {8, 6}, {11, 7}, {7, 10}} {
		m.Set(p[0], p[1], l)
	}
	for _, p := range [][2]int{{4, 12}, {9, 13}, {12, 11}} {
		m.Set(p[0], p[1], d)
	}
	return true
}

// baa: a quavering sheep's bleat.
func baa(v int) *e.Sound {
	s := &e.Sound{S: make([]float32, int(0.62*e.SampleRate))}
	ph := 0.0
	f0 := 290.0 + float64(v)*35
	for i := range s.S {
		t := float64(i) / float64(len(s.S))
		f := f0 * (1.08 - 0.18*t)
		ph += f / e.SampleRate
		saw := 2*(ph-math.Floor(ph)) - 1
		trem := 0.6 + 0.4*math.Sin(float64(i)/e.SampleRate*2*math.Pi*7.5)
		env := math.Min(1, t*10) * math.Min(1, (1-t)*3)
		s.S[i] = float32((saw*0.6 + math.Sin(2*math.Pi*ph*2)*0.4) * trem * env * 0.1)
	}
	return s
}

// shearingTime: Gil's sheep are due for shearing.
func (w *World) shearingTime() bool {
	return w.Season() == 0 && w.SeasonDay() >= shearFrom
}

// flock: Gil's sheep.
func (w *World) flock() []*Actor {
	var out []*Actor
	for _, a := range w.pets() {
		if a.Pet.Kind == PetSheep && !a.Removed {
			out = append(out, a)
		}
	}
	return out
}

// pastureSpot: open meadow near the farmhouse for the flock to graze.
func (w *World) pastureSpot(m *Map, farm *Building) (float64, float64, bool) {
	fx, fy := farm.X+farm.W/2, farm.Y+farm.H/2
	best, bx, by := math.Inf(1), 0, 0
	taken := takenTiles(m, nil)
	for y := fy - 16; y <= fy+16; y++ {
		for x := fx - 18; x <= fx+18; x++ {
			ok := true
			for dy := -2; dy <= 2 && ok; dy++ {
				for dx := -3; dx <= 3 && ok; dx++ {
					tx, ty := x+dx, y+dy
					ok = m.In(tx, ty) && m.At(tx, ty) == TGrass && m.Walkable(tx, ty) && m.BldAt(tx, ty) < 0 && !taken[ty*m.W+tx]
				}
			}
			if !ok {
				continue
			}
			d := math.Hypot(float64(x-fx), float64(y-fy))
			if d < 7 {
				continue // not right on the doorstep
			}
			if d < best {
				best, bx, by = d, x, y
			}
		}
	}
	if math.IsInf(best, 1) {
		return 0, 0, false
	}
	x, y := tileCenter(bx, by)
	return x, y, true
}

// placeFarmSheep lets Gil's flock out on the meadow.
func (w *World) placeFarmSheep(m *Map) {
	var farm *Building
	for _, b := range w.Buildings {
		if b.Kind == BFarmhouse && b.Map == m {
			farm = b
		}
	}
	if farm == nil {
		return
	}
	hx, hy, ok := w.pastureSpot(m, farm)
	if !ok {
		return
	}
	coats := []int{0, 0, 1, 0, 2, 0} // mostly white, a cream, a black sheep
	r := w.amb()
	for i := 0; i < flockSize; i++ {
		x, y := hx+r.FRange(-2.5, 2.5)*TS, hy+r.FRange(-1.5, 1.5)*TS
		a := w.SpawnPet(m, x, y, PetSheep, coats[i])
		p := a.Pet
		p.HomeX, p.HomeY, p.HomeMap = hx, hy, m
		p.PetName = petSpeciesList[PetSheep].Names[i]
		p.Shorn = w.Season() == 1 // the farm's (Owner 0): Gil keeps them
		if i == 5 {
			p.Sex = 1 // Sooty, the black sheep, is the flock's ram
		}
	}
}

// sheepTick: now and then one of them bleats, if you're near.
func (w *World) sheepTick() {
	p := w.Player
	if p == nil || !w.amb().Chance(0.12) {
		return
	}
	var near []*Actor
	for _, a := range w.flock() {
		if a.Map == p.Map && dist(a.X, a.Y, p.X, p.Y) < 15*TS {
			near = append(near, a)
		}
	}
	if len(near) > 0 {
		w.Sound("baa", near[w.amb().Intn(len(near))])
	}
}

// sheepDay: the fleece grows back by autumn; any sheep the shearing missed
// in spring is done before summer; Gil's wool goes to Oswin's.
func (w *World) sheepDay(a *Actor) {
	p := a.Pet
	switch w.Season() {
	case 1:
		if !p.Shorn {
			p.Shorn = true // done before the heat: Gil saw to it
		}
	case 2, 3:
		p.Shorn = false
	}
}

// wool to the store: Gil sells what he's sheared.
func (w *World) sellWool() {
	gil := w.ByName["Gil Barrow"]
	store := w.BuildingByKind(BStore)
	if gil == nil || store == nil {
		return
	}
	if n := gil.Inv.Count(IFleece); n > 0 {
		gil.Inv.Take(IFleece, n)
		store.Stock[IFleece] += n
		gil.Coins += n * 4
	}
}

// shearSteps: in shearing time, Gil catches the next sheep and shears her.
func (w *World) shearSteps(a *Actor) []*Step {
	if !w.shearingTime() || w.Hour() >= 13 {
		return nil
	}
	var next *Actor
	bd := math.Inf(1)
	for _, s := range w.flock() {
		if !s.Pet.Shorn && s.Pet.Owner == 0 && s.Map == a.Map {
			if d := dist(a.X, a.Y, s.X, s.Y); d < bd {
				next, bd = s, d
			}
		}
	}
	if next == nil {
		return nil
	}
	s := next
	return []*Step{
		{Kind: SFollow, Who: s, Dur: 40, Fx: func(w *World, a *Actor) bool {
			s.HasGoal, s.Moving = false, false
			s.Pet.thinkT = 6 // she's caught: holds still
			s.FaceToward(a.X, a.Y)
			return true
		}},
		useTick(AnFarm, HNone, 4, func(w *World, a *Actor, dm float64) {
			s.HasGoal, s.Moving = false, false
			s.Pet.thinkT = 2
			if w.amb().Chance(dm * 0.4) {
				w.EmitAmb(s.Map, PDust, s.X, s.Y-6, 6, 2, 0xece4d0)
			}
		}, func(w *World, a *Actor) bool {
			if !s.Pet.Shorn {
				w.shear(s)
				a.Inv.Add(IFleece, fleeceOf(s.Pet))
			}
			return true
		}),
	}
}

// fleeceOf: a heavy-fleeced sheep gives two.
func fleeceOf(p *Pet) int {
	if p.Genes.Coat > 0.75 {
		return 2
	}
	return 1
}

// shear takes a sheep's fleece.
func (w *World) shear(s *Actor) {
	s.Pet.Shorn = true
	w.Sound("baa", s)
	w.EmitAmb(s.Map, PDust, s.X, s.Y-8, 10, 6, 0xf4eee0)
}

// shearAll: the rest of the flock, done in a morning's hard work (yours).
func (w *World) shearAll(by *Actor) int {
	n := 0
	for _, s := range w.flock() {
		if !s.Pet.Shorn && s.Pet.Owner == 0 {
			w.shear(s)
			n += fleeceOf(s.Pet)
		}
	}
	by.Inv.Add(IFleece, n)
	return n
}

// sheepRemark: what you get for bothering one of Gil's sheep.
func (w *World) sheepRemark(a *Actor) string {
	if a.Pet.Shorn {
		return pickAmb(w, "Freshly shorn, and indignant about it.", "She's all legs without her fleece. She knows it, too.", "Baa. (She's "+w.keeperName(a.Pet)+"'s.)")
	}
	if a.Pet.Coat == 2 {
		return pickAmb(w, "The black sheep of the flock stares you down.", "Baa. (She's "+w.keeperName(a.Pet)+"'s.)")
	}
	return pickAmb(w, "The ewe gives you a long, flat look and goes back to the grass.", "Baa. (She's "+w.keeperName(a.Pet)+"'s.)", "Warm, greasy wool under your hand. She tolerates it.")
}
