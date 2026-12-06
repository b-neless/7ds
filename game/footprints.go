package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Footprints. In winter everyone and everything that walks leaves a trail
// in the snow: boots in pairs, hooves, the little dotted paws of dogs,
// cats, foxes and wolves. Trails soften and vanish over a few hours, and
// fresh snow fills them faster. After rain the dirt paths and fields turn
// to mud and take prints too, and anyone who wades out of a stream leaves
// wet prints on the stones for a little while. A deer's trail across the
// snow leads to the deer.

type printKind uint8

const (
	printBoot printKind = iota
	printHoof
	printPaw
)

type printGround uint8

const (
	inSnow printGround = iota
	inMud
	wetPrint
)

// Footprint is one mark on the ground. Footprints aren't saved: they'd
// have faded by the time you loaded anyway.
type Footprint struct {
	Map    *Map
	X, Y   float64
	DX, DY float32 // the way they were going
	Kind   printKind
	Ground printGround
	Born   float64 // game clock
}

const maxPrints = 900

// printLife: game minutes before a print has gone.
func (w *World) printLife(f *Footprint) float64 {
	switch f.Ground {
	case inMud:
		return 150
	case wetPrint:
		return 12
	}
	if w.Weather.Snow > 0.2 {
		return 70 // falling snow fills them in
	}
	return 300
}

// stride: how far between prints, in world units.
func stride(k printKind) float64 {
	switch k {
	case printHoof:
		return 13
	case printPaw:
		return 7
	}
	return 9
}

// printKindOf: what an actor leaves, or false for nothing (boats, bugs,
// carts, anyone sitting or swimming).
func printKindOf(a *Actor) (printKind, bool) {
	if a.Removed || a.InBoat != nil || a.Swimming || a.Seat != nil {
		return 0, false
	}
	switch a.Kind {
	case KPlayer:
		if a.Riding != nil {
			return printHoof, true
		}
		return printBoot, true
	case KNPC, KBandit, KKnight:
		return printBoot, true
	case KHorse:
		return printHoof, true
	case KPet, KWolf, KAlpha:
		return printPaw, true
	case KWild:
		if a.Wild != nil && (a.Wild.Kind == WildDeer || a.Wild.Kind == WildBoar) {
			return printHoof, true
		}
		return printPaw, true
	}
	return 0, false
}

// snowTakes: ground that holds a print in winter.
func snowTakes(t Tile) bool {
	switch t {
	case TGrass, TDirt, TCobble, TSand, TFarm, TPlateau, TBurnt:
		return true
	}
	return false
}

// groundFor: what kind of print the ground here takes, if any.
func (w *World) groundFor(a *Actor) (printGround, bool) {
	m := a.Map
	if m == nil || m.Indoor || m.Under {
		return 0, false
	}
	tx, ty := int(a.X)/TS, int(a.Y-2)/TS
	t := m.At(tx, ty)
	if b := m.BldAt(tx, ty); b >= 0 {
		if a.mudBoots > 0.15 {
			return inMud, true // tracked in on the floor
		}
		return 0, false // a floor
	}
	if w.Season() == 3 && snowTakes(t) {
		return inSnow, true
	}
	if w.groundWet > 0.35 && (t == TDirt || t == TFarm) {
		return inMud, true
	}
	if a.wetFeet > 0 && (t != TWater && t != TDeep && t != TIce) {
		return wetPrint, true
	}
	return 0, false
}

// updatePrints runs every tick: lay prints where people walk, let old
// ones go.
func (w *World) updatePrints(dm float64) {
	// the ground dries out over a few hours after rain
	if w.Weather.Raining() {
		w.groundWet = math.Min(1, w.groundWet+dm/40)
	} else {
		w.groundWet = math.Max(0, w.groundWet-dm/200)
	}
	if w.Over == nil {
		return
	}
	for _, a := range w.Actors {
		if a.Map == nil || a.Map.Indoor || a.Map.Under {
			a.printX, a.printY = 0, 0
			continue
		}
		k, ok := printKindOf(a)
		if a.Map.At(int(a.X)/TS, int(a.Y-2)/TS).IsWater() {
			a.wetFeet = 14 // the next dozen or so steps
			ok = false
		}
		if !ok {
			a.printX, a.printY = a.X, a.Y
			continue
		}
		if a.printX == 0 && a.printY == 0 {
			a.printX, a.printY = a.X, a.Y
			continue
		}
		dx, dy := a.X-a.printX, a.Y-a.printY
		d := math.Hypot(dx, dy)
		if d > 3*TS {
			a.printX, a.printY = a.X, a.Y // teleported
			continue
		}
		if d < stride(k) {
			continue
		}
		a.printX, a.printY = a.X, a.Y
		w.splashThrough(a)
		g, ok := w.groundFor(a)
		w.muddyStep(a, g, ok)
		if !ok {
			continue
		}
		if g == wetPrint {
			a.wetFeet--
		}
		ux, uy := dx/d, dy/d
		a.printSide = 1 - a.printSide
		side := float64(a.printSide*2 - 1)
		off := 2.5
		if k == printPaw {
			off = 1.2
		}
		f := Footprint{Map: a.Map, X: a.X - uy*side*off, Y: a.Y + ux*side*off, DX: float32(ux), DY: float32(uy), Kind: k, Ground: g, Born: w.Clock}
		if len(w.Prints) >= maxPrints {
			copy(w.Prints, w.Prints[1:])
			w.Prints = w.Prints[:maxPrints-1]
		}
		w.Prints = append(w.Prints, f)
	}
	// forget the faded ones (oldest first)
	n := 0
	for n < len(w.Prints) && w.Clock-w.Prints[n].Born > w.printLife(&w.Prints[n]) {
		n++
	}
	if n > 0 {
		w.Prints = append(w.Prints[:0], w.Prints[n:]...)
	}
}

// printShade: the tint a print presses into the ground, and how strongly,
// fading with age.
func (w *World) printShade(f *Footprint) (uint32, float64) {
	age := (w.Clock - f.Born) / w.printLife(f)
	if age >= 1 || age < 0 {
		return 0, 0
	}
	fade := 1 - age*age
	switch f.Ground {
	case inMud:
		return 0x2e2014, 0.7 * fade
	case wetPrint:
		return 0x20262e, 0.5 * fade
	}
	return 0x4a5a80, 0.8 * fade // a blue shadow in the snow
}

// press darkens one pixel toward the print's tint.
func press(img *Img, x, y int, col uint32, a float64) {
	if x < 0 || y < 0 || x >= img.W || y >= img.H {
		return
	}
	i := y*img.W + x
	under := img.Pix[i]
	dark := e.Mix(e.Shade(under, 0.5), e.Hex(col), 0.3)
	img.Pix[i] = e.Mix(under, dark, a)
}

// lift lightens one pixel: the snow pushed up at a print's edge.
func lift(img *Img, x, y int, a float64) {
	if x < 0 || y < 0 || x >= img.W || y >= img.H {
		return
	}
	i := y*img.W + x
	img.Pix[i] = e.Mix(img.Pix[i], e.Lighten(img.Pix[i], 0.25), a)
}

// drawPrint puts one print into an image at (x, y), already projected.
func drawPrint(img *Img, x, y int, f *Footprint, col uint32, a float64) {
	if f.Ground == inSnow && f.Kind != printPaw {
		lift(img, x, y+2, a*0.6)
	}
	switch f.Kind {
	case printHoof: // a little horseshoe
		press(img, x, y, col, a)
		press(img, x+1, y, col, a)
		press(img, x, y+1, col, a*0.6)
		press(img, x+1, y+1, col, a*0.6)
	case printPaw:
		press(img, x, y, col, a)
	default: // a boot: two pixels long, toe and heel
		press(img, x, y, col, a)
		if math.Abs(float64(f.DY)) > math.Abs(float64(f.DX)) {
			press(img, x, y+1, col, a*0.75) // walking up or down the screen
		} else {
			press(img, x+1, y, col, a*0.75)
		}
	}
}

// drawPrints3D: prints on the ground, hidden by anything in front.
func (g *Game) drawPrints3D(s *scene3, m *Map, x0, z0, x1, z1 int) {
	w := g.W
	if len(w.Prints) == 0 {
		return
	}
	r := s.r
	X0, X1 := float64((x0-1)*TS), float64((x1+2)*TS)
	Z0, Z1 := float64((z0-1)*TS), float64((z1+2)*TS)
	for i := range w.Prints {
		f := &w.Prints[i]
		if f.Map != m || f.X < X0 || f.X > X1 || f.Y < Z0 || f.Y > Z1 {
			continue
		}
		col, a := w.printShade(f)
		if a <= 0.02 {
			continue
		}
		fx, fy, d := s.cam.Project(f.X, m.GroundY(f.X, f.Y)+0.3, f.Y)
		x, y := int(fx), int(fy)
		if x < 0 || y < 0 || x >= r.W-1 || y >= r.H-1 {
			continue
		}
		if z := r.Z[y*r.W+x]; z > float32(1/d)*1.04 {
			continue // behind a ledge
		}
		drawPrint(r.Color, x, y, f, col, a)
	}
}

// drawPrints2D: the classic flat view.
func (g *Game) drawPrints2D(view *Img, m *Map, vx0, vy0 int) {
	w := g.W
	for i := range w.Prints {
		f := &w.Prints[i]
		if f.Map != m {
			continue
		}
		x, y := int(f.X/RS)-vx0, int(f.Y/RS)-vy0
		if x < 0 || y < 0 || x >= view.W-1 || y >= view.H-1 {
			continue
		}
		col, a := w.printShade(f)
		if a > 0.02 {
			drawPrint(view, x, y, f, col, a)
		}
	}
}
