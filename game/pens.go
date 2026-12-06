package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Pens. Fences go up anywhere outdoors, a panel at a time: wattle
// hurdles (cheap, low: a deer clears them, a fox or a rabbit gets under),
// or palisade stakes (high and sunk deep). A field gate opens and shuts.
// A trough holds feed and water; a hutch gives small animals somewhere
// to hide. Any patch of ground closed in on every side by fences, gates,
// walls, water or buildings is an enclosure: put an animal in it and it's
// a pen. Fences rot over the years (mend them with a length of wood) and a
// rotten one gives.

func init() {
	Items[IHurdle] = &ItemDef{Name: "Wattle hurdles", Cat: CatMaterial, Price: 2, Desc: "Woven hazel panels. Set one on a tile outdoors to make a low fence. A deer clears them; a fox or a rabbit gets under."}
	Items[IPalisade] = &ItemDef{Name: "Palisade stakes", Cat: CatMaterial, Price: 5, Desc: "Sharpened stakes sunk deep and lashed together. A high fence nothing digs under or jumps."}
	Items[IGateKit] = &ItemDef{Name: "Field gate", Cat: CatMaterial, Price: 8, Desc: "A hung wooden gate for a fence line. Open it to go through; mind you shut it."}
	Items[ITrough] = &ItemDef{Name: "Trough", Cat: CatMaterial, Price: 6, Desc: "A long wooden trough for a pen: put feed in it, and fill it with water from the well or the river."}
	Items[IHutch] = &ItemDef{Name: "Hutch", Cat: CatMaterial, Price: 6, Desc: "A little straw-lined shelter for a pen. Small animals need somewhere to hide."}
	finishItems(IHurdle, IPalisade, IGateKit, ITrough, IHutch)
	Recipes = append(Recipes,
		Recipe{IHurdle, 2, StBench, map[ItemID]int{IWood: 1}, 1},
		Recipe{IPalisade, 2, StBench, map[ItemID]int{IWood: 3, IRope: 1}, 2},
		Recipe{IGateKit, 1, StBench, map[ItemID]int{IWood: 3, IRope: 1}, 2},
		Recipe{ITrough, 1, StBench, map[ItemID]int{IWood: 2}, 1},
		Recipe{IHutch, 1, StBench, map[ItemID]int{IWood: 3, IWheat: 2}, 1},
	)
}

// outdoorKits: things set up outside rather than in a house.
var outdoorKits = []ItemID{IHurdle, IPalisade, IGateKit, ITrough, IHutch}

func isOutdoorKit(id ItemID) bool {
	for _, k := range outdoorKits {
		if k == id {
			return true
		}
	}
	return false
}

func paintPenIcon(m *Img, id ItemID) bool {
	switch id {
	case IHurdle:
		for y := 4; y < 13; y += 2 {
			m.HLine(1, 14, y, e.Hex(0x9a7a4a))
		}
		for _, x := range []int{2, 7, 12} {
			m.VLine(x, 2, 14, e.Hex(0x6a4a2a))
		}
	case IPalisade:
		for _, x := range []int{2, 6, 10} {
			m.FillRect(x, 3, 3, 12, e.Hex(0x8a6a3a))
			m.Set(x+1, 2, e.Hex(0x8a6a3a))
		}
		m.HLine(1, 13, 7, e.Hex(0xd8d0b0))
	case IGateKit:
		m.FillRect(1, 3, 2, 12, e.Hex(0x6a4a2a))
		m.FillRect(13, 3, 2, 12, e.Hex(0x6a4a2a))
		for _, y := range []int{5, 9, 13} {
			m.HLine(3, 12, y, e.Hex(0xa8844a))
		}
		m.Line(3, 13, 12, 5, e.Hex(0xa8844a))
	case ITrough:
		m.FillRect(1, 7, 14, 6, e.Hex(0x8a6a3a))
		m.FillRect(2, 7, 12, 2, e.Hex(0x3a6a9a))
	case IHutch:
		m.FillRect(2, 6, 12, 8, e.Hex(0x9a7a4a))
		m.FillRect(1, 4, 14, 3, e.Hex(0xc8a860))
		m.FillRect(6, 9, 4, 5, e.Hex(0x2a1a10))
	default:
		return false
	}
	return true
}

// fence kinds (Object.Var on an OFence)
const (
	fenceWorld    = 0 // the village's own fences
	fenceHurdle   = 1
	fencePalisade = 2
)

// PaintPalisade: a run of sharpened stakes.
func PaintPalisade() *Img {
	m := e.NewImage(32, 34)
	wc := e.Hex(0x8a6a3a)
	for i, x := range []int{0, 5, 10, 15, 20, 25, 28} {
		shadedRect(m, x, 4+i%2, 4, 30-i%2, wc)
		m.Set(x+1, 3+i%2, wc)
		m.Set(x+2, 3+i%2, wc)
	}
	m.HLine(0, 31, 12, e.Hex(0xc8b890))
	m.HLine(0, 31, 24, e.Hex(0xc8b890))
	m.Outline(cOutline)
	return m
}

// PaintHurdle: a woven hazel panel.
func PaintHurdle() *Img {
	m := e.NewImage(32, 20)
	wc := e.Hex(0xa8864e)
	for y := 6; y < 18; y += 2 {
		m.HLine(0, 31, y, wc)
		m.HLine(1, 30, y+1, e.Shade(wc, 0.78))
	}
	for _, x := range []int{1, 10, 20, 30} {
		m.VLine(x, 4, 19, e.Hex(0x6a4a2a))
	}
	m.Outline(cOutline)
	return m
}

// PaintGate: a field gate, shut or open.
func PaintGate(open bool) *Img {
	m := e.NewImage(16, 24)
	post := e.Hex(0x6a4a2a)
	m.FillRect(0, 2, 2, 22, post)
	if open {
		m.FillRect(1, 8, 3, 14, e.Hex(0xa8844a)) // swung back against the post
		m.Outline(cOutline)
		return m
	}
	m.FillRect(14, 2, 2, 22, post)
	for _, y := range []int{8, 13, 18} {
		m.HLine(2, 13, y, e.Hex(0xa8844a))
	}
	m.Line(2, 18, 13, 8, e.Hex(0xa8844a))
	m.Outline(cOutline)
	return m
}

func PaintTrough(water, feed bool) *Img {
	m := e.NewImage(26, 14)
	m.FillRect(1, 4, 24, 9, e.Hex(0x8a6a3a))
	m.FillRect(2, 4, 22, 2, e.Hex(0x5a3e24))
	if water {
		m.FillRect(2, 4, 11, 2, e.Hex(0x3a78b4))
	}
	if feed {
		m.FillRect(13, 4, 11, 2, e.Hex(0xc8a860))
	}
	m.Outline(cOutline)
	return m
}

func PaintHutch() *Img {
	m := e.NewImage(22, 22)
	m.FillRect(2, 8, 18, 13, e.Hex(0x9a7a4a))
	m.FillRect(0, 4, 22, 5, e.Hex(0xc8a860))
	m.FillRect(8, 12, 6, 9, e.Hex(0x1e140c))
	m.Outline(cOutline)
	return m
}

// makePenPiece: the object an outdoor kit becomes.
func (w *World) makePenPiece(m *Map, id ItemID, tx, ty int) *Object {
	var o *Object
	switch id {
	case IHurdle, IPalisade, IRailFence, IPlankFence, IPicketFence, IStoneWall, IIronRailing:
		k := fenceKindFor(id)
		img := PaintFenceKind(k.Var)
		o = w.put(m, OFence, tx, ty, 1, 1, single(img, img.W/2, img.H-1))
		o.Var = k.Var
		o.Name = k.Name
	case IGateKit:
		o = w.put(m, OGate, tx, ty, 1, 1, single(PaintGate(false), 8, 23))
	case ITrough:
		o = w.put(m, OTrough, tx, ty, 1, 1, single(PaintTrough(false, false), 13, 13))
		o.Items = map[ItemID]int{}
	case IHutch:
		o = w.put(m, OHutch, tx, ty, 1, 1, single(PaintHutch(), 11, 21))
	case IParkSign:
		o = w.put(m, OParkSign, tx, ty, 1, 1, single(PaintParkSign(), 10, 29))
	case IFeedBin:
		o = w.put(m, OFeedBin, tx, ty, 1, 1, single(PaintFeedBin(), 10, 19))
		o.Items = map[ItemID]int{}
	case ITrainingPost:
		o = w.put(m, OTrainingPost, tx, ty, 1, 1, single(PaintTrainingPost(), 8, 33))
	case INestBox:
		o = w.put(m, ONestBox, tx, ty, 1, 1, single(PaintNestBox(), 6, 29))
	case IBirdTable:
		o = w.put(m, OBirdTable, tx, ty, 1, 1, single(PaintBirdTable(), 7, 29))
		o.Items = map[ItemID]int{}
	case IHangingFeeder:
		o = w.put(m, OHangingFeeder, tx, ty, 1, 1, single(PaintSeedFeeder(), 3, 31))
		o.Items = map[ItemID]int{}
	case IBirdBath:
		o = w.put(m, OBirdBath, tx, ty, 1, 1, single(PaintBirdBath(), 8, 17))
	case IMewsKit:
		o = w.put(m, OMews, tx, ty, 1, 1, single(PaintMews(), 17, 39))
	case ILeanTo:
		o = w.put(m, OLeanTo, tx, ty, 0, 0, single(PaintLeanTo(), 32, 48)) // you stand and sleep under it
	default:
		if o = w.makeCampPiece(m, id, tx, ty); o == nil {
			return nil
		}
	}
	o.Placed, o.Kit, o.Owner = true, id, w.Player
	o.HP, o.MaxHP = 100, 100
	return o
}

// PlacePenPiece: set a fence panel, gate, trough or hutch on the tile ahead.
func (w *World) PlacePenPiece(a *Actor, id ItemID) string {
	m := a.Map
	if m != w.Over {
		return "That goes up outdoors."
	}
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	nx, ny := tx+int(fx), ty+int(fy)
	if !m.In(nx, ny) || !m.Walkable(nx, ny) || m.At(nx, ny).IsWater() || m.BldAt(nx, ny) >= 0 || w.objAtTile(m, nx, ny) != nil || w.objAt(m, nx, ny) {
		return "Face a clear tile of open ground."
	}
	if !a.Inv.Take(id, 1) {
		return ""
	}
	o := w.makePenPiece(m, id, nx, ny)
	w.refreshPenPiece(o)
	if w.campPlaced(a, o) == "signtext" {
		w.pendingSign = o
	}
	if id == IParkSign {
		// one park: a second sign moves it
		for _, x := range m.Objects {
			if x.Kind == OParkSign && x != o && !x.Hidden && w.Park != nil && x.TX == w.Park.SignX && x.TY == w.Park.SignY {
				w.RemoveObject(x)
				a.Inv.Add(IParkSign, 1)
				break
			}
		}
		w.setParkSign(o)
		return "You plant the sign. The animals in your pens near it are on show; set the admission at the sign."
	}
	w.Sound("hammer", a)
	if k := fenceKindFor(id); k != nil {
		return k.Place
	}
	if msg := campPlaceLine[id]; msg != "" {
		return msg
	}
	return map[ItemID]string{
		IGateKit: "You hang the gate. It's shut.", ITrough: "You set the trough down.", IHutch: "You set the hutch down."}[id]
}

// refreshPenPiece: its look follows its state.
func (w *World) refreshPenPiece(o *Object) {
	switch o.Kind {
	case OGate:
		o.Art = single(PaintGate(o.Stage == 1), 8, 23)
	case OTrough:
		o.Art = single(PaintTrough(o.Stage > 0, len(o.Items) > 0), 13, 13)
	case OFence:
		if o.Var != fenceWorld && o.MaxHP > 0 && o.HP < o.MaxHP*0.3 {
			img := PaintFenceKind(o.Var)
			for y := 0; y < img.H; y++ {
				for x := 0; x < img.W; x++ {
					if c := img.At(x, y); c>>24 != 0 && (x+y)%3 == 0 {
						img.Set(x, y, e.Mix(c, e.Hex(0x4a4a3a), 0.6)) // rot
					}
				}
			}
			o.Art = single(img, img.W/2, img.H-1)
		}
	}
}

// ToggleGate: open or shut.
func (w *World) ToggleGate(a *Actor, o *Object) string {
	if o.Stage == 0 {
		o.Stage = 1
		w.setBlock(o, -1)
		w.refreshPenPiece(o)
		return "You open the gate."
	}
	// not on anyone standing in it
	for _, b := range w.Actors {
		if b.Map == o.Map && !b.Removed && int(b.X)/TS == o.TX && int(b.Y)/TS == o.TY {
			return "Something's in the way."
		}
	}
	o.Stage = 0
	w.setBlock(o, 1)
	w.refreshPenPiece(o)
	return "You shut the gate."
}

// MendFence: a length of wood for a rotten panel.
func (w *World) MendFence(a *Actor, o *Object) string {
	if o.HP >= o.MaxHP*0.95 {
		return "It's sound."
	}
	k := fenceKindOf(o.Var)
	if !a.Inv.Take(k.Mend, 1) {
		return "You'll need " + aOrAn(lower(Items[k.Mend].Name)) + " to mend it."
	}
	o.HP = o.MaxHP
	w.restorePieceArt(o)
	w.Sound("hammer", a)
	return k.MendText
}

func (w *World) restorePieceArt(o *Object) {
	if o.Kind == OFence && o.Var != fenceWorld {
		img := PaintFenceKind(o.Var)
		o.Art = single(img, img.W/2, img.H-1)
	}
	w.refreshPenPiece(o)
}

// FillTrough: water carried from the well or the river.
func (w *World) FillTrough(a *Actor, o *Object) string {
	m := o.Map
	near := false
	for _, x := range m.Objects {
		if x.Kind == OWell && !x.Hidden && math.Hypot(float64(x.TX-o.TX), float64(x.TY-o.TY)) < 16 {
			near = true
		}
	}
	for y := o.TY - 12; y <= o.TY+12 && !near; y++ {
		for x := o.TX - 12; x <= o.TX+12 && !near; x++ {
			near = m.In(x, y) && m.At(x, y).IsWater()
		}
	}
	if !near {
		return "No well or river near enough to carry water from."
	}
	if a.St < 10 {
		return "You're too tired to carry water."
	}
	a.St -= 10
	o.Stage = 8 // days of water for one animal
	w.refreshPenPiece(o)
	return "You carry buckets until the trough's full."
}

// fencesDay: wood rots, and the weather speeds it.
func (w *World) fencesDay() {
	m := w.Over
	if m == nil {
		return
	}
	for _, o := range m.Objects {
		if o.Kind != OFence || o.Var == fenceWorld || o.Hidden || o.MaxHP == 0 {
			continue
		}
		rot := fenceKindOf(o.Var).Rot
		if rot == 0 {
			continue // stone doesn't rot
		}
		if w.groundWet > 0.5 {
			rot *= 1.5
		}
		was := o.HP
		o.HP = math.Max(0, o.HP-rot)
		if was >= o.MaxHP*0.3 && o.HP < o.MaxHP*0.3 {
			w.refreshPenPiece(o)
		}
	}
}

// --------------------------------------------------------------------------
// Enclosures

const maxPen = 500 // tiles: anything bigger is open country

// enclosure: the patch of open ground closed in around a tile, or nil if
// it's open to the country. Fences, shut gates, walls, water and
// buildings close it in.
func (w *World) enclosure(m *Map, tx, ty int) []int {
	if m != w.Over || !m.In(tx, ty) || !w.penGround(m, tx, ty) {
		return nil
	}
	seen := map[int]bool{ty*m.W + tx: true}
	q := []int{ty*m.W + tx}
	for len(q) > 0 {
		i := q[0]
		q = q[1:]
		x, y := i%m.W, i/m.W
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if !m.In(nx, ny) {
				return nil // out to the edge of the world
			}
			j := ny*m.W + nx
			if seen[j] || !w.penGround(m, nx, ny) {
				continue
			}
			seen[j] = true
			if len(seen) > maxPen {
				return nil
			}
			q = append(q, j)
		}
	}
	out := make([]int, 0, len(seen))
	for i := range seen {
		out = append(out, i)
	}
	sortInts(out)
	return out
}

// penGround: open ground an animal could walk on (troughs and hutches
// stand in a pen; fences and shut gates close it).
func (w *World) penGround(m *Map, x, y int) bool {
	if m.At(x, y).IsWater() || m.BldAt(x, y) >= 0 {
		return false
	}
	if m.Block[y*m.W+x] == 0 {
		return m.Walkable(x, y)
	}
	o := w.objAtTile(m, x, y)
	return o != nil && (o.Kind == OTrough || o.Kind == OHutch)
}

func sortInts(xs []int) {
	for i := 1; i < len(xs); i++ {
		for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
			xs[j], xs[j-1] = xs[j-1], xs[j]
		}
	}
}

// penFences: the fence panels round an enclosure, and what they let through.
func (w *World) penFences(m *Map, tiles []int) (fences []*Object, weak penWeak) {
	in := map[int]bool{}
	for _, i := range tiles {
		in[i] = true
	}
	seen := map[*Object]bool{}
	for _, i := range tiles {
		x, y := i%m.W, i/m.W
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			j := (y+d[1])*m.W + x + d[0]
			if in[j] {
				continue
			}
			o := w.objAtTile(m, x+d[0], y+d[1])
			if o == nil || seen[o] || (o.Kind != OFence && o.Kind != OGate) {
				continue
			}
			seen[o] = true
			fences = append(fences, o)
			if o.Kind == OFence {
				k := fenceKindOf(o.Var)
				weak.dig = weak.dig || k.Dig
				weak.gaps = weak.gaps || k.Gaps
				weak.boar = weak.boar || k.BoarBreaks
				if k.DeerJump > weak.jump {
					weak.jump = k.DeerJump
				}
			}
			if o.Kind == OFence && o.MaxHP > 0 && o.HP < o.MaxHP*0.3 {
				weak.rotten++
			}
		}
	}
	return
}

// penPieces: troughs and hutches inside an enclosure.
func (w *World) penPieces(m *Map, tiles []int, k ObjKind) []*Object {
	var out []*Object
	for _, i := range tiles {
		if o := w.objAtTile(m, i%m.W, i/m.W); o != nil && o.Kind == k && !o.Hidden {
			out = append(out, o)
		}
	}
	return out
}

// penWater: water at the edge of the pen to drink from.
func (w *World) penWater(m *Map, tiles []int) bool {
	for _, i := range tiles {
		x, y := i%m.W, i/m.W
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if m.At(x+d[0], y+d[1]).IsWater() {
				return true
			}
		}
	}
	return false
}

// grassIn: grazing in the pen.
func grassIn(m *Map, tiles []int) int {
	n := 0
	for _, i := range tiles {
		if m.T[i] == TGrass {
			n++
		}
	}
	return n
}

func penDesc(n int) string {
	return fmt.Sprintf("%d tiles", n)
}
