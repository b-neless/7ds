package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Rowboats. One is moored on the Wend below the village. Climb in from the
// bank and row anywhere the water goes (under the bridges too), quicker than
// walking and dry, which swimming is not. On open water you can fish from
// it (deep water bites better); by a bank you can step ashore, and the boat
// stays where you leave it.

type Boat struct {
	Raft bool // a hand-made raft: poled, slower
}

// boatSeatDrop: how far below the boat's centre the rower's feet go.
const boatSeatDrop = 5

// boatRim is the first row of each facing drawn in front of the rower.
var boatRim = map[string]int{"left": 8, "down": 14}

func (w *World) SpawnBoat(m *Map, x, y float64) *Actor {
	a := &Actor{ID: w.NewID(), Name: "Rowboat", Kind: KBoat, Map: m, X: x, Y: y, Inv: NewInv(), Size: 6, Dir: DirLeft}
	a.Boat = &Boat{}
	w.Actors = append(w.Actors, a)
	return a
}

// placeBoats moors a boat on open water near the village, by a bank.
func (w *World) placeBoats(m *Map) {
	best, bd := pt{-1, -1}, math.Inf(1)
	for ty := 2; ty < m.H-2; ty++ {
		for tx := 2; tx < m.W-2; tx++ {
			if !m.At(tx, ty).IsWater() {
				continue
			}
			water := 0
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if m.At(tx+dx, ty+dy).IsWater() {
						water++
					}
				}
			}
			x, y := tileCenter(tx, ty)
			if water < 12 || !w.boatCanFloat(m, x, y, DirLeft) && !w.boatCanFloat(m, x, y, DirDown) {
				continue
			}
			// moored a step off the bank
			bank := false
			for _, d := range [][2]int{{2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
				x, y := tx+d[0], ty+d[1]
				if m.Walkable(x, y) && m.At(x, y) != TBridge && m.BldAt(x, y) < 0 {
					bank = true
				}
			}
			if !bank {
				continue
			}
			if d := math.Hypot(float64(tx)-60, float64(ty)-45.5); d < bd {
				bd, best = d, pt{tx, ty}
			}
		}
	}
	if best.X >= 0 {
		x, y := tileCenter(best.X, best.Y)
		b := w.SpawnBoat(m, x, y)
		if !w.boatCanFloat(m, x, y, DirLeft) {
			b.Dir = DirDown
		}
	}
}

func (w *World) boats() []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		if a.Boat != nil && !a.Removed {
			out = append(out, a)
		}
	}
	return out
}

// boatCanFloat: the whole hull, lying the way it faces, over water (or
// under a bridge). Side on, the boat is long across the screen; end on, it
// is long up the screen.
func (w *World) boatCanFloat(m *Map, x, y float64, dir int) bool {
	x0, x1, y0, y1 := boatBox(x, y, dir)
	for _, c := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}, {x, y0}, {x, y1}, {x0, y}, {x1, y}} {
		tx, ty := int(math.Floor(c[0]/TS)), int(math.Floor(c[1]/TS))
		if !m.In(tx, ty) || m.Block[ty*m.W+tx] != 0 {
			return false
		}
		if t := m.At(tx, ty); !t.IsWater() && t != TBridge {
			return false
		}
	}
	return true
}

// boatBox is the hull's footprint: 40 px long side on, 20 wide and 27 deep
// end on.
func boatBox(x, y float64, dir int) (x0, x1, y0, y1 float64) {
	if dir == DirDown || dir == DirUp {
		return x - 18, x + 18, y - 30, y + 24
	}
	return x - 38, x + 38, y - 12, y + 8
}

// boatDist: how far a point is from the hull.
func boatDist(b *Actor, px, py float64) float64 {
	x0, x1, y0, y1 := boatBox(b.X, b.Y, b.Dir)
	cx, cy := e.Clamp(px, x0, x1), e.Clamp(py, y0, y1)
	return math.Hypot(px-cx, py-cy)
}

// rowBoat moves the rower and the boat together.
func (w *World) rowBoat(a *Actor, dx, dy float64) {
	b := a.InBoat
	dx, dy = dx*1.25, dy*1.25
	if b.Boat.Raft {
		dx, dy = dx*0.65, dy*0.65 // poling a raft is slow going
	}
	dir := b.Dir
	if w.boatCanFloat(a.Map, a.X, a.Y, a.Dir) {
		dir = a.Dir // room to turn
	}
	ox, oy := a.X, a.Y
	if w.boatCanFloat(a.Map, a.X+dx, a.Y, dir) {
		a.X += dx
	}
	if w.boatCanFloat(a.Map, a.X, a.Y+dy, dir) {
		a.Y += dy
	}
	a.Swimming = false
	a.Dir = dir
	b.Map, b.X, b.Y, b.Dir, b.Moving = a.Map, a.X, a.Y, dir, a.X != ox || a.Y != oy
	if b.Moving && w.amb().Chance(0.08) {
		// oars dipping either side
		w.Emit(a.Map, PSplash, a.X-8, a.Y, 0, 1, 0xc0e0ff)
		w.Emit(a.Map, PSplash, a.X+8, a.Y, 0, 1, 0xc0e0ff)
	}
}

// landAhead is the bank square the rower could step onto, if any.
func (w *World) landAhead(a *Actor) (float64, float64, bool) {
	fx, fy := dirVec(a.Dir)
	m := a.Map
	// from the hull's end in the facing direction, and either side of it
	var tries [][2]float64
	for _, r := range []float64{20, 34, 48, 58} {
		tries = append(tries, [2]float64{fx * r, fy * r}, [2]float64{fx*r + fy*16, fy*r + fx*16}, [2]float64{fx*r - fy*16, fy*r - fx*16})
	}
	for _, t := range tries {
		tx, ty := int(math.Floor((a.X+t[0])/TS)), int(math.Floor((a.Y+t[1])/TS))
		if m.Walkable(tx, ty) && !m.At(tx, ty).IsWater() && m.BldAt(tx, ty) < 0 {
			x, y := tileCenter(tx, ty)
			return x, y, true
		}
	}
	return 0, 0, false
}

// Board puts the player in a boat.
func (w *World) Board(p, b *Actor) string {
	switch {
	case w.frozenIn(b):
		return "The boat's frozen fast in the ice. It'll keep till the thaw."
	case p.Riding != nil:
		return "Leave your horse on the bank first."
	case p.Hauling != nil || p.CarryingActor != nil || p.Pushing != nil:
		return "You can't climb in with your arms full."
	}
	for _, o := range w.Actors {
		if o != p && o.InBoat == b {
			return "Someone's already in it."
		}
	}
	if p.Seat != nil {
		w.StandUp(p)
	}
	p.InBoat = b
	p.Map, p.X, p.Y, p.Dir = b.Map, b.X, b.Y, b.Dir
	p.Swimming = false
	p.Path, p.HasGoal = nil, false
	w.Sound("splash", p)
	w.Emit(p.Map, PSplash, b.X, b.Y, 0, 6, 0xc0e0ff)
	if b.Boat.Raft {
		return "You step onto the raft. Pole along the water; by a bank, E steps ashore; on open water, E fishes."
	}
	return "You climb into the rowboat. Row along the water; by a bank, E steps ashore; on open water, E fishes."
}

// raftImg: logs lashed side by side.
func raftImg() *Img {
	if img, ok := boatCache["raft"]; ok {
		return img
	}
	img := e.NewImage(30, 14)
	for i := 0; i < 5; i++ {
		y := 1 + i*2
		img.FillRect(0, y, 30, 3, e.Hex(0x8a6038))
		img.HLine(0, 29, y, e.Hex(0xa87848))
		img.FillEllipse(27, y, 3, 3, e.Hex(0xc8a070))
	}
	for _, x := range []int{5, 24} {
		img.VLine(x, 1, 12, e.Hex(0xc8b878))
	}
	img.Outline(cOutline)
	boatCache["raft"] = img
	return img
}

// GoAshore steps out onto the bank.
func (w *World) GoAshore(p *Actor) bool {
	if p.InBoat == nil {
		return false
	}
	x, y, ok := w.landAhead(p)
	if !ok {
		return false
	}
	b := p.InBoat
	p.InBoat = nil
	b.Moving = false
	w.Teleport(p, p.Map, x, y)
	w.Sound("step", p)
	return true
}

// boatFrame: the whole hull for a facing.
func boatFrame(a *Actor) *Img {
	if a.Boat != nil && a.Boat.Raft {
		return raftImg()
	}
	name, flip := boatSprite(a.Dir)
	key := name
	if flip {
		key += "/f"
	}
	if img, ok := boatCache[key]; ok {
		return img
	}
	sp := pxl(name)
	var img *Img
	if sp != nil {
		img = e.NewImage(sp.w, sp.h)
		drawPxl(img, sp, 0, 0, pxlPalette(keyPalRGB["boat"]), false, flip)
	} else {
		img = e.NewImage(30, 12)
		img.FillEllipse(0, 0, 30, 12, e.Hex(0x9a6a3e))
		img.Outline(cOutline)
	}
	boatCache[key] = img
	return img
}

var boatCache = map[string]*Img{}

func boatSprite(dir int) (string, bool) {
	switch dir {
	case DirDown, DirUp:
		return "boat_down", false
	case DirRight:
		return "boat_left", true
	}
	return "boat_left", false
}

// boatRimImg: the part of the hull in front of the rower.
func boatRimImg(a *Actor) (*Img, int) {
	img := boatFrame(a)
	if a.Boat != nil && a.Boat.Raft {
		if r, ok := boatCache["raft/rim"]; ok {
			return r, img.H - 3
		}
		r := e.NewImage(img.W, img.H)
		for y := img.H - 3; y < img.H; y++ {
			copy(r.Pix[y*img.W:(y+1)*img.W], img.Pix[y*img.W:(y+1)*img.W])
		}
		boatCache["raft/rim"] = r
		return r, img.H - 3
	}
	name, _ := boatSprite(a.Dir)
	row := boatRim["left"]
	if name == "boat_down" {
		row = boatRim["down"]
	}
	row = min(row, img.H-1)
	key := name + "/rim"
	if a.Dir == DirRight {
		key += "/f"
	}
	if r, ok := boatCache[key]; ok {
		return r, row
	}
	r := e.NewImage(img.W, img.H)
	for y := row; y < img.H; y++ {
		copy(r.Pix[y*img.W:(y+1)*img.W], img.Pix[y*img.W:(y+1)*img.W])
	}
	boatCache[key] = r
	return r, row
}

// ---- saving

type BoatSave struct {
	Map    string
	X, Y   float64
	Dir    int
	Aboard bool `json:",omitempty"`
	Raft   bool `json:",omitempty"`
}

func (w *World) saveBoats() []BoatSave {
	out := []BoatSave{}
	for _, b := range w.boats() {
		out = append(out, BoatSave{Map: b.Map.ID, X: b.X, Y: b.Y, Dir: b.Dir, Aboard: w.Player != nil && w.Player.InBoat == b, Raft: b.Boat.Raft})
	}
	return out
}

func (w *World) loadBoats(bs []BoatSave) {
	keep := w.Actors[:0]
	for _, a := range w.Actors {
		if a.Boat == nil {
			keep = append(keep, a)
		}
	}
	w.Actors = keep
	for _, s := range bs {
		m := w.Maps[s.Map]
		if m == nil {
			m = w.Over
		}
		b := w.SpawnBoat(m, s.X, s.Y)
		b.Dir = s.Dir
		if s.Raft {
			b.Name, b.Boat.Raft = "Raft", true
		}
		if s.Aboard && w.Player != nil {
			w.Player.InBoat = b
			w.Player.Map, w.Player.X, w.Player.Y = m, s.X, s.Y
		}
	}
}
