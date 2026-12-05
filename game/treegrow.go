package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Trees that differ and grow. Every tree has its own build, from its
// place in the world: some short and slight, some tall and broad, a few
// ancient giants with great trunks and crowns; each leans a little its
// own way; a few are ailing, thin in the crown with a dead limb. A tree
// felled leaves its stump; a season later a sapling stands there (a
// coppice shoot from an oak's stump, a seedling where a pine was), and it
// grows up over a year and a half. A young tree holds no nests, bears no
// apples and gives little wood; the woodcutters take only grown trees;
// and the birds' woodland is counted by the size of its trees.

// treeShape: how one tree is built.
type treeShape struct {
	Size    float64 // height and spread (1: an ordinary grown tree)
	Trunk   float64 // trunk girth
	Crown   float64 // crown spread against height
	Lean    float64 // radians, east (+) or west
	Ailing  bool
	Ancient bool
}

const (
	stumpDays   = 12 // a felled tree's stump stands this long before new growth shows
	growUpDays  = 60 // a sapling to a grown tree
	saplingSize = 0.12
)

// treeGrowth: how grown a tree is, 0..1 (trees never felled are grown).
func treeGrowth(o *Object) float64 {
	if o.Growth <= 0 {
		return 1
	}
	return math.Min(1, o.Growth)
}

// treeGrown: grown enough for nests, apples and the woodcutter.
func treeGrown(o *Object, k float64) bool { return treeGrowth(o) >= k }

func shapeOf(o *Object) treeShape {
	r := func(k int) float64 { return e.Rnd01(o.ID, k, 913) }
	s := treeShape{Size: 0.85 + 0.35*r(1), Trunk: 0.8 + 0.5*r(2), Crown: 0.85 + 0.3*r(3), Lean: (r(4) - 0.5) * 0.14}
	if r(5) < 0.04 {
		s.Ancient = true
		s.Size, s.Trunk, s.Crown = 1.45, 1.9, 1.15
	} else if r(6) < 0.06 {
		s.Ailing = true
		s.Crown *= 0.8
	}
	g := treeGrowth(o)
	s.Size *= 0.25 + 0.75*g
	s.Trunk *= 0.35 + 0.65*g
	s.Lean *= g
	return s
}

// treeDims: a tree's width (art pixels) and height (world units) as built.
func treeDims(o *Object) (plant int, width, height float64, sh treeShape) {
	base := o.Art.scaled()
	img := base.Frames[0]
	sh = shapeOf(o)
	width = float64(img.W) * 2 * 0.92 * sh.Size * sh.Crown
	height = float64(base.OY) * kV * sh.Size
	return o.Art.Plant, width, height, sh
}

// treesDay: saplings grow.
func (w *World) treesDay() {
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden && o.Growth > 0 && o.Growth < 1 {
			o.Growth = math.Min(1, o.Growth+(1-saplingSize)/growUpDays)
		}
	}
}

// treeRegrows: a sapling where the stump was.
func (w *World) treeRegrows(o *Object) {
	o.Growth = saplingSize
	o.HP = o.MaxHP
	w.ShowObject(o)
}

// timberOf: what a tree gives when felled: timber by its size, and its
// branches for firewood.
func timberOf(o *Object) (wood, firewood int) {
	sh := shapeOf(o)
	v := sh.Size * sh.Size * sh.Trunk
	wood = max(1, int(math.Round(3*v)))
	firewood = max(0, int(math.Round(2*sh.Size)))
	if treeGrowth(o) < 0.4 {
		wood, firewood = 0, 1 // a sapling: a bundle of sticks
	}
	return
}

// stumpMesh: what's left after the axe.
func stumpMesh(o *Object) *mesh3 {
	ms := &mesh3{}
	sh := shapeOf(&Object{ID: o.ID, Art: o.Art})
	r := 7 * sh.Trunk
	trunk3(ms, r, r*0.9, 9, barkTex(o.Art != nil && o.Art.Plant == plantBirch))
	disc(ms, r*0.9, r*0.9, 9, 6, stumpTopTex(), 1.1)
	return ms
}

func stumpTopTex() *Img {
	return cachedTex("stumptop", func() *Img {
		m := e.NewImage(32, 32)
		m.FillCircle(16, 16, 15, e.Hex(0xa8804c))
		m.FillCircle(16, 16, 12, e.Hex(0xc8a068))
		m.FillCircle(16, 16, 9, e.Hex(0xb08a54))
		m.FillCircle(16, 16, 7, e.Hex(0xc8a068))
		m.FillCircle(16, 16, 3, e.Hex(0x8a6438))
		return m
	})
}

func (g *Game) stumpOf(s *scene3, o *Object) *mesh3 {
	if s.stumps == nil {
		s.stumps = map[*Object]*mesh3{}
	}
	ms := s.stumps[o]
	if ms == nil {
		ms = stumpMesh(o)
		s.stumps[o] = ms
	}
	return ms
}
