package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Living off the land. With nothing but your hands you can still get by:
// dead sticks lie under the trees for kindling, flints wash out on the
// river shingle, loose stones tumble from the crags, reeds stand at the
// water's edge and nettles grow at the woods' margins (they sting). Each
// morning a little more of each turns up where it would, up to what the
// place can give. Some things you make by hand, wherever you are (open
// the bag and press K): twist nettle fibre into cord, bind a flint to a
// stick for an axe that fells trees but blunts fast, weave a reed fish
// trap or a rush mat bedroll, make a rush torch, or put together a
// lean-to of poles and reeds that keeps the rain off you by day and off
// your bedroll at night.

const StHand = StCampfire + 1

func init() {
	setStation(StHand, "hands", "Work it", "woodcraft")
	Items[IReed] = &ItemDef{Name: "Reeds", Cat: CatMaterial, Price: 1, Desc: "Cut reeds from the water's edge. Woven into traps, mats and the roof of a lean-to."}
	Items[IFibre] = &ItemDef{Name: "Nettle fibre", Cat: CatMaterial, Price: 1, Desc: "Stripped nettle stems. Twist three into a cord, or bind things with it."}
	Items[IFlint] = &ItemDef{Name: "Flint", Cat: CatMaterial, Price: 1, Desc: "A knapped nodule from the river shingle, sharp enough to cut. Bound to a stick, it makes an axe."}
	Items[IStoneAxe] = &ItemDef{Name: "Flint axe", Cat: CatTool, Price: 6, Desc: "A flint bound to a straight branch with cord. Equip it and strike a tree to fell it for timber, slowly; it blunts three times as fast as iron. Keep it on you to shape a shovel or a club."}
	Items[IStoneAxe].Weapon = &Weapon{Dmg: 9, Reach: 24, Speed: 0.75, Knock: 90, Held: HAxe, Style: "Axe"}
	Items[ILeanTo] = &ItemDef{Name: "Lean-to", Cat: CatMaterial, Price: 4, Desc: "Poles and a roof of reeds to set up against the weather. Stand or sleep under it and the rain keeps off you. Put it up in build mode."}
	finishItems(IReed, IFibre, IFlint, IStoneAxe, ILeanTo)
	outdoorKits = append(outdoorKits, ILeanTo)
	Recipes = append(Recipes,
		Recipe{IRope, 1, StHand, map[ItemID]int{IFibre: 3}, 2},
		Recipe{IStoneAxe, 1, StHand, map[ItemID]int{IFlint: 1, IStraightBranch: 1, ICord: 1}, 2},
		Recipe{ITorch, 2, StHand, map[ItemID]int{IReed: 2, IFirewood: 1}, 1},
		Recipe{IFishTrap, 1, StHand, map[ItemID]int{IReed: 5, IFibre: 1}, 3},
		Recipe{IBedroll, 1, StHand, map[ItemID]int{IReed: 6, IFibre: 2}, 3},
		Recipe{ILeanTo, 1, StHand, map[ItemID]int{IStraightBranch: 4, IReed: 6, ICord: 2}, 3},
	)
}

// toolWear: how much faster than iron a tool blunts.
func toolWear(id ItemID) float64 {
	switch id {
	case IStoneAxe, IStonePick:
		return 3
	case IBloomBlade:
		return 0.25 // fine steel keeps its edge
	}
	return 1
}

// atStation: where a recipe is made, as words.
func atStation(st Station) string {
	if st == StHand {
		return "by hand"
	}
	return "at the " + StationNames[st]
}

// ---- finds

type wildFind struct {
	Item  ItemID
	Name  string
	Most  int // on the map at once
	Daily int // turning up each morning
	Spot  func(w *World, m *Map, tx, ty int) bool
	Sting bool // nettles
}

// ownDice: finds added after the world's first seasons were settled roll
// their own dice, so the rest of the world's chances run as they did.
var ownDice = map[ItemID]bool{IAntler: true}

var wildFinds = []wildFind{
	{IFirewood, "Dead sticks", 8, 3, func(w *World, m *Map, tx, ty int) bool {
		return m.At(tx, ty) == TGrass && treesNear(w, m, tx, ty, 3) >= 3
	}, false},
	{IFlint, "Flints in the shingle", 4, 1, func(w *World, m *Map, tx, ty int) bool {
		t := m.At(tx, ty)
		return (t == TSand || t == TGrass) && waterNear(m, tx, ty, 1) >= 1
	}, false},
	{IStone, "Loose stones", 4, 1, func(w *World, m *Map, tx, ty int) bool {
		t := m.At(tx, ty)
		return (t == TGrass || t == TDirt || t == TSand) && cliffNear(m, tx, ty)
	}, false},
	{IReed, "Reeds", 6, 2, func(w *World, m *Map, tx, ty int) bool {
		t := m.At(tx, ty)
		return (t == TGrass || t == TSand) && waterNear(m, tx, ty, 1) >= 3
	}, false},
	{IFibre, "Nettles", 5, 2, func(w *World, m *Map, tx, ty int) bool {
		if w.Season() == 3 {
			return false // died back
		}
		n := treesNear(w, m, tx, ty, 3)
		return m.At(tx, ty) == TGrass && n >= 1 && n <= 3
	}, true},
}

// treeSums: a running count of trees over a map, so many spots can be
// weighed quickly (made fresh for each morning's finds).
type treeSums struct {
	m    *Map
	w, h int
	s    []int32 // (w+1)*(h+1) prefix sums
}

func newTreeSums(m *Map) *treeSums {
	t := &treeSums{m: m, w: m.W, h: m.H, s: make([]int32, (m.W+1)*(m.H+1))}
	for _, o := range m.Objects {
		if o.Kind == OTree && !o.Hidden && o.TX >= 0 && o.TY >= 0 && o.TX < m.W && o.TY < m.H {
			t.s[(o.TY+1)*(t.w+1)+o.TX+1]++
		}
	}
	for y := 1; y <= t.h; y++ {
		for x := 1; x <= t.w; x++ {
			i := y*(t.w+1) + x
			t.s[i] += t.s[i-1] + t.s[i-(t.w+1)] - t.s[i-(t.w+1)-1]
		}
	}
	return t
}

func (t *treeSums) count(x0, y0, x1, y1 int) int {
	x0, y0 = max(0, x0), max(0, y0)
	x1, y1 = min(t.w-1, x1), min(t.h-1, y1)
	if x1 < x0 || y1 < y0 {
		return 0
	}
	W := t.w + 1
	return int(t.s[(y1+1)*W+x1+1] - t.s[y0*W+x1+1] - t.s[(y1+1)*W+x0] + t.s[y0*W+x0])
}

func treesNear(w *World, m *Map, tx, ty, r int) int {
	if t := w.treeSum; t != nil && t.m == m {
		return t.count(tx-r, ty-r, tx+r, ty+r)
	}
	n := 0
	for _, o := range m.Objects {
		if o.Kind == OTree && !o.Hidden && abs(o.TX-tx) <= r && abs(o.TY-ty) <= r {
			n++
		}
	}
	return n
}

func waterNear(m *Map, tx, ty, r int) int {
	n := 0
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if m.At(tx+dx, ty+dy).IsWater() {
				n++
			}
		}
	}
	return n
}

func cliffNear(m *Map, tx, ty int) bool {
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if m.At(tx+d[0], ty+d[1]) == TCliff {
			return true
		}
	}
	return false
}

// isWildFind: one of these, which lies until it's picked.
func isWildFind(o *Object) bool {
	if o.Kind != OForage {
		return false
	}
	for _, f := range wildFinds {
		if o.Name == f.Name {
			return true
		}
	}
	return false
}

// wildFindsDay: each morning, a little more of each where it would be.
func (w *World) wildFindsDay() {
	m := w.Over
	if m == nil {
		return
	}
	r := w.amb()
	w.treeSum = newTreeSums(m)
	defer func() { w.treeSum = nil }()
	for _, f := range wildFinds {
		have := 0
		for _, o := range m.Objects {
			if o.Kind == OForage && !o.Hidden && o.Name == f.Name {
				have++
			}
		}
		if f.Sting && w.Season() == 3 {
			// the nettles die back
			keep := m.Objects[:0]
			for _, o := range m.Objects {
				if o.Kind == OForage && o.Name == f.Name {
					continue
				}
				keep = append(keep, o)
			}
			m.Objects = keep
			continue
		}
		want := min(f.Daily, f.Most-have)
		r := r
		if ownDice[f.Item] {
			r = e.NewRand(uint64(w.dayIndex())*2654435761 ^ uint64(f.Item)*97)
		}
		for tries := 0; tries < 2500 && want > 0; tries++ {
			tx, ty := 2+r.Intn(m.W-4), 2+r.Intn(m.H-4)
			if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || w.objAt(m, tx, ty) || w.objAtTile(m, tx, ty) != nil || behindRoof(m, tx, ty) || m.At(tx, ty) == TCobble || m.At(tx, ty) == TBridge || m.At(tx, ty) == TFarm {
				continue
			}
			if !f.Spot(w, m, tx, ty) {
				continue
			}
			var art *Art
			if f.Item == IFirewood {
				art = branchArt(tx*13 + ty)
			} else {
				art = forageSprite(f.Item)
			}
			o := w.put(m, OForage, tx, ty, 0, 0, art)
			o.Var = int(f.Item)
			o.Name = f.Name
			want--
		}
	}
}

// pickedWild: what happens as you gather a wild find.
func (w *World) pickedWild(a *Actor, o *Object) string {
	for _, f := range wildFinds {
		if o.Name == f.Name && f.Sting {
			a.HP = math.Max(1, a.HP-2)
			return " The nettles sting your hands through your sleeve."
		}
	}
	return ""
}

// paintWildFind: the finds on the ground.
func paintWildFind(m *Img, id ItemID) bool {
	switch id {
	case IReed:
		for i := 0; i < 7; i++ {
			x := 3 + i*3
			h := 14 + (i*5)%6
			m.VLine(x, 21-h, 21, e.Hex(0x8a9a4a))
			m.VLine(x+1, 21-h+2, 21, e.Hex(0x6a7a32))
			if i%2 == 0 {
				m.FillEllipse(x-1, 21-h-4, 3, 6, e.Hex(0x7a5a32)) // the brown heads
			}
		}
	case IFibre:
		for i := 0; i < 5; i++ {
			x := 3 + i*5
			m.VLine(x+1, 6+(i%2)*3, 21, e.Hex(0x3a6a2a))
			for j := 0; j < 3; j++ {
				y := 8 + (i%2)*3 + j*4
				m.FillEllipse(x-2, y, 4, 3, e.Hex(0x4a8a3a))
				m.FillEllipse(x+1, y+1, 4, 3, e.Hex(0x3a7a2a))
			}
		}
	case IFlint:
		for _, p := range [][3]int{{4, 14, 7}, {12, 15, 6}, {18, 13, 7}, {9, 17, 5}} {
			m.FillEllipse(p[0], p[1], p[2], 5, e.Hex(0xa8a090))
			m.FillEllipse(p[0]+1, p[1]+1, p[2]-3, 2, e.Hex(0x4a4a52)) // the dark broken face
		}
	case IStone:
		for _, p := range [][3]int{{3, 13, 8}, {11, 14, 9}, {19, 12, 7}, {8, 17, 6}} {
			m.FillEllipse(p[0], p[1], p[2], 6, e.Hex(0x8a8a82))
			m.FillEllipse(p[0]+1, p[1], p[2]-3, 2, e.Hex(0xb0b0a8))
		}
	default:
		return paintHandFind(m, id)
	}
	return true
}

func paintWildIcon2(m *Img, id ItemID) bool {
	switch id {
	case IReed:
		for i := 0; i < 4; i++ {
			m.Line(4+i*2, 15, 6+i*2, 2, e.Hex(0x9aaa5a))
		}
		m.FillEllipse(5, 1, 3, 4, e.Hex(0x7a5a32))
		m.FillEllipse(9, 2, 3, 4, e.Hex(0x7a5a32))
		m.HLine(3, 12, 10, e.Hex(0x5a4a2a))
	case IFibre:
		for i := 0; i < 3; i++ {
			m.Line(3, 4+i*3, 13, 6+i*3, e.Hex(0x8aa060))
		}
		m.Line(3, 13, 13, 12, e.Hex(0x6a7a42))
	case IFlint:
		m.FillEllipse(3, 4, 10, 9, e.Hex(0xb0a898))
		m.FillEllipse(5, 6, 6, 4, e.Hex(0x3a3a44))
		m.Set(6, 6, e.Hex(0x8a8aa0))
	case IStoneAxe:
		m.Line(4, 14, 11, 3, e.Hex(0x7a5634))
		m.Line(5, 14, 12, 3, e.Hex(0x5a3c22))
		m.FillEllipse(8, 1, 7, 6, e.Hex(0x9a9488))
		m.FillEllipse(9, 2, 4, 3, e.Hex(0x3a3a44))
		m.HLine(9, 12, 6, e.Hex(0x8aa060))
	case ILeanTo:
		m.Line(2, 14, 8, 3, e.Hex(0x7a5634))
		m.Line(14, 14, 8, 3, e.Hex(0x7a5634))
		for i := 0; i < 5; i++ {
			m.Line(8, 3+i, 14, 13+i/2, e.Hex(0x9aaa5a))
		}
	default:
		return false
	}
	return true
}

// ---- the lean-to

// PaintLeanTo: the open side toward you: two forked poles and a ridge,
// the reed roof sloping away behind and down to the ground, shadow under
// it and a bed of bracken.
func PaintLeanTo() *Img {
	m := e.NewImage(64, 50)
	pole, poleD := e.Hex(0x7a5634), e.Hex(0x4e3420)
	// the roof, running back from the ridge to the ground behind
	for y := 0; y < 16; y++ {
		x0, x1 := 6+y/4, 57-y/4
		c := e.Hex(0x9aa058)
		if (y/3)%2 == 1 {
			c = e.Hex(0x8a9048)
		}
		m.HLine(x0, x1, 15-y, c)
	}
	for x := 8; x < 56; x += 4 {
		m.Line(x, 15, x+1, 1, e.Hex(0x6a7032))
	}
	// shadow underneath and bracken on the ground
	m.FillRect(7, 16, 50, 30, e.Hex(0x2a2a1c))
	m.FillRect(7, 16, 50, 5, e.Hex(0x1c1c12))
	m.FillEllipse(10, 38, 44, 10, e.Hex(0x8a6a32))
	for x := 12; x < 52; x += 3 {
		m.Line(x, 42, x+2, 39, e.Hex(0xa8843a))
	}
	// the poles and the ridge
	for _, x := range []int{5, 56} {
		m.FillRect(x, 12, 3, 37, pole)
		m.VLine(x+2, 12, 48, poleD)
		m.Line(x, 12, x-2, 8, pole)
		m.Line(x+2, 12, x+4, 8, pole)
	}
	m.FillRect(2, 13, 60, 3, pole)
	m.HLine(2, 61, 15, poleD)
	// lashings of fibre
	for _, x := range []int{6, 57} {
		m.FillRect(x-1, 13, 4, 2, e.Hex(0xb0b878))
	}
	m.Outline(cOutline)
	return m
}

// leanToNear: a lean-to over this spot.
func (w *World) leanToNear(m *Map, x, y float64) bool {
	for _, o := range m.Objects {
		if o.Kind == OLeanTo && !o.Hidden && dist(o.X, o.Y, x, y) < 1.3*TS {
			return true
		}
	}
	return false
}
