package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Horses. Gil Barrow breeds them at the farm. Your horse grazes where you
// leave it, comes when you whistle (H), and carries you at nearly twice
// walking pace. Horses don't go indoors or underground: you get down at
// the door, and it waits outside.

const horsePrice = 150

type Horse struct {
	Name     string
	Coat     int
	Owner    int
	HomeX    float64
	HomeY    float64
	Bond     float64 // trust built by feeding, brushing and riding
	FedDay   int     // the day she last ate (grazing counts)
	BrushDay int
	TreatDay int // the day you last fed her by hand
	calledT  float64
	// (mounts.go)
	Kind                        int
	Trained, TrainDay           int
	Saddle, Bridle, Bags, Pack  bool
	Load                        map[ItemID]int
	Tire                        float64 // 0 fresh .. 1 blown
	Led, Stabled                bool
	Lent                        int // the real owner, while it's lent to Owner (lending_more.go)
	WaterDay, Lame, PoulticeDay int // last drink (+1), days lame left, last poultice (+1) (mount_care.go)
	balkT                       float64
	blownTold                   bool
	ForDay                      int // lent only for a contest on this day (+1), then led back (tilt.go)
}

var horseCoats = []struct {
	name       string
	body, mane uint32
}{
	{"bay", 0x8a4a2a, 0x2a1a14}, {"chestnut", 0xb0602a, 0x8a3a1a}, {"grey", 0xa8a8b0, 0x6a6a72},
	{"black", 0x3a3034, 0x1a1418}, {"palomino", 0xd8b060, 0xf0e8c8}, {"dun", 0xb89868, 0x4a3a2a},
}

var horseNames = []string{"Clover", "Bramble", "Juniper", "Smoke", "Pip", "Marigold", "Thistle", "Ember", "Rook", "Willow", "Sorrel", "Biscuit", "Ash", "Moth"}

// HorseSheet: side, front and back frames, walking.
type HorseSheet struct {
	frames [4][4]*Img
}

func (h *HorseSheet) frame(dir, f int) *Img { return h.frames[dir][f%4] }

var horseSheets = map[int]*HorseSheet{}

func horseSheet(coat int) *HorseSheet {
	if s := horseSheets[coat]; s != nil {
		return s
	}
	s := &HorseSheet{}
	c := horseCoats[coat%len(horseCoats)]
	for f := 0; f < 4; f++ {
		side := paintHorseSide(c.body, c.mane, f)
		s.frames[DirLeft][f] = side
		s.frames[DirRight][f] = side.FlippedX()
		s.frames[DirDown][f] = paintHorseFront(c.body, c.mane, f, false)
		s.frames[DirUp][f] = paintHorseFront(c.body, c.mane, f, true)
	}
	horseSheets[coat] = s
	return s
}

// paintHorseSide: facing left, 34x28.
func paintHorseSide(body, mane uint32, f int) *Img {
	m := e.NewImage(34, 28)
	b := e.Hex(body)
	dk := e.Shade(b, 0.78)
	lt := e.Lighten(b, 0.15)
	mn := e.Hex(mane)
	hoof := e.Hex(0x2a2224)
	// legs: four, alternating
	swing := []int{0, 1, 0, -1}[f]
	for i, lx := range []int{10, 13, 23, 26} {
		dy := swing
		if i%2 == 1 {
			dy = -swing
		}
		c := b
		if i == 1 || i == 3 {
			c = dk
		}
		m.FillRect(lx+dy, 18, 2, 7, c)
		m.FillRect(lx+dy, 25, 2, 1, hoof)
	}
	// barrel
	m.FillEllipse(8, 10, 22, 10, b)
	m.FillRect(10, 11, 18, 2, lt)
	m.FillRect(11, 18, 16, 1, dk)
	// neck and head
	for i := 0; i < 7; i++ {
		m.FillRect(5+i/2, 5+i, 6, 2, b)
	}
	m.FillRect(1, 4, 8, 4, b)
	m.FillRect(0, 6, 3, 3, b)
	m.Set(1, 8, dk)
	m.Set(4, 5, e.Hex(0x1a1418)) // eye
	m.FillRect(6, 2, 2, 2, b)    // ear
	// mane and tail
	for i := 0; i < 8; i++ {
		m.FillRect(8+i/2, 3+i, 2, 2, mn)
	}
	tailY := 11 + []int{0, 1, 0, 1}[f]
	m.FillRect(29, tailY, 3, 8, mn)
	m.FillRect(30, tailY+8, 2, 2, mn)
	chibiOutline(m)
	return m
}

// paintHorseFront: facing the viewer (or away), 20x30.
func paintHorseFront(body, mane uint32, f int, back bool) *Img {
	m := e.NewImage(20, 30)
	b := e.Hex(body)
	dk := e.Shade(b, 0.78)
	mn := e.Hex(mane)
	hoof := e.Hex(0x2a2224)
	swing := []int{0, 1, 0, -1}[f]
	for i, lx := range []int{5, 8, 11, 14} {
		dy := swing
		if i%2 == 1 {
			dy = -swing
		}
		c := b
		if i == 1 || i == 2 {
			c = dk
		}
		m.FillRect(lx, 20+dy, 2, 7, c)
		m.FillRect(lx, 27+dy, 2, 1, hoof)
	}
	m.FillEllipse(2, 13, 16, 10, b)
	m.FillRect(4, 15, 12, 2, e.Lighten(b, 0.12))
	if back {
		m.FillRect(8, 15, 4, 9, mn) // tail
		m.FillRect(6, 6, 8, 8, b)   // the back of the head and neck
		m.FillRect(8, 5, 4, 8, mn)  // mane down the neck
		m.Set(6, 5, b)
		m.Set(13, 5, b)
	} else {
		m.FillRect(6, 9, 8, 6, b) // chest and neck
		m.FillRect(7, 3, 6, 9, b) // face
		m.FillRect(8, 2, 4, 2, mn)
		m.Set(6, 2, b) // ears
		m.Set(13, 2, b)
		m.Set(7, 6, e.Hex(0x1a1418))
		m.Set(12, 6, e.Hex(0x1a1418))
		m.FillRect(8, 10, 4, 2, e.Shade(b, 0.82)) // muzzle
		m.Set(8, 11, e.Hex(0x2a2224))
		m.Set(11, 11, e.Hex(0x2a2224))
	}
	chibiOutline(m)
	return m
}

// SpawnHorse creates a horse.
func (w *World) SpawnHorse(m *Map, x, y float64, coat int, name string, owner int) *Actor {
	a := &Actor{ID: w.NewID(), Name: name, Kind: KHorse, Map: m, X: x, Y: y, Speed: 40, Inv: NewInv(), Size: 7}
	a.MaxHP, a.HP = 80, 80
	a.Horse = &Horse{Name: name, Coat: coat, Owner: owner, HomeX: x, HomeY: y}
	w.Actors = append(w.Actors, a)
	return a
}

// BuyHorse: Gil sells one of his horses (mounts.go has the rest).
func (w *World) BuyHorse(seller *Actor) string { return w.BuyMount(seller, mHorse) }

func (w *World) myHorse() *Actor {
	p := w.Player
	var best *Actor
	for _, a := range w.Actors {
		if a.Horse != nil && a.Horse.Owner == p.ID && !a.Removed {
			if best == nil || (a.Map == p.Map && dist(a.X, a.Y, p.X, p.Y) < dist(best.X, best.Y, p.X, p.Y)) {
				best = a
			}
		}
	}
	return best
}

// Mount and Dismount.
func (w *World) Mount(p, h *Actor) string {
	if !w.can(p, CapRide) {
		return "You can't get up there on your own yet. A grown-up would have to lift you."
	}
	if p.Hauling != nil || p.CarryingActor != nil && !carryingLittle(p) || p.Swimming || p.InBoat != nil || p.Pushing != nil {
		return "You can't climb up with your hands full."
	}
	if h.Horse.Owner != p.ID {
		return "Not your horse. It shies away."
	}
	if why := w.rideWithLittle(p, h); why != "" {
		return why
	}
	if why := w.refusesRider(h); why != "" {
		return why
	}
	if why := w.canRide(h); why != "" {
		return why
	}
	p.Riding = h
	h.Horse.Led = false
	// a foot in the stirrup and up: a short spring from where you stand
	// into the saddle where she stands (LIFE WORLD §109)
	if dist(p.X, p.Y, h.X, h.Y) > 2 && w.horseCanStand(p.Map, h.X, h.Y) && h.Map == p.Map {
		p.hopFX, p.hopFY, p.hopTX, p.hopTY = p.X, p.Y, h.X, h.Y
		p.hopT, p.hopDur = 0, mountHop
		p.FaceToward(h.X, h.Y)
	} else {
		h.X, h.Y = p.X, p.Y
	}
	h.Dir = p.Dir
	w.Sound("pickup", p)
	return ""
}

const mountHop = 0.4 // seconds to get up into the saddle, or down from it

func (w *World) Dismount(p *Actor) {
	h := p.Riding
	if h == nil {
		return
	}
	w.LetDown(p, false) // whoever was up behind you gets down too (ride_double.go)
	p.Riding = nil
	h.X, h.Y = p.outX, p.outY
	if h.X == 0 && h.Y == 0 {
		h.X, h.Y = p.X, p.Y
	}
	if dist(h.X, h.Y, p.X, p.Y) < 2 && p.hopDur == 0 {
		// down from the saddle onto the ground beside her
		dx, dy := dirVec(p.Dir)
		for _, side := range []float64{1, -1} {
			tx, ty := p.X-dy*20*side, p.Y+dx*14*side
			if p.Map.Walkable(int(tx)/TS, int(ty)/TS) {
				p.hopFX, p.hopFY, p.hopTX, p.hopTY = p.X, p.Y, tx, ty
				p.hopT, p.hopDur = 0, mountHop
				break
			}
		}
	}
	h.Map = w.Over
	h.Horse.HomeX, h.Horse.HomeY = h.X, h.Y
	h.Moving = false
}

// Whistle calls your horse.
func (w *World) Whistle(p *Actor) string {
	h := w.myHorse()
	if h == nil {
		return "You whistle. Nothing comes. (Gil at the farm sells horses.)"
	}
	if p.Map.Indoor || p.Map.Under {
		return "Your horse can't hear you in here."
	}
	h.Horse.calledT = 40
	w.Sound("bird", p)
	return h.Name + " pricks up her ears and comes trotting."
}

// updateHorses: grazing, coming when called, carrying riders.
func (w *World) updateHorses(dt float64) {
	p := w.Player
	for _, h := range w.Actors {
		if h.Horse == nil || h.Removed {
			continue
		}
		if w.raceRidden(h) || w.tiltRidden(h) {
			h.AnimT += dt
			continue // under a rider in the gallop (horserace.go)
		}
		h.AnimT += dt
		w.horseSounds(h, dt)
		if p != nil && p.Riding == h && p.hopDur > 0 {
			continue // she stands while you swing up into the saddle
		}
		if p != nil && p.Riding == h || h.Horse.Led {
			w.drinkOnTheWay(h) // passing the river or a trough (mount_care.go)
		}
		if p != nil && p.Riding == h {
			h.Map, h.X, h.Y, h.Dir, h.Moving = p.Map, p.X, p.Y, p.Dir, p.Moving
			if p.Moving {
				w.rideBond(h, w.gameMinutes(dt))
			}
			continue
		}
		if w.npcRider(h) != nil {
			continue // under a villager (ride_family.go)
		}
		hs := h.Horse
		tx, ty := hs.HomeX, hs.HomeY
		speed := 30.0
		owner := w.actorByID(hs.Owner)
		if owner != nil && owner.NPC != nil && owner.Removed || owner == nil && (p == nil || hs.Owner != p.ID) {
			h.Removed = true // off down the road with its master
			continue
		}
		if hs.Led && !hs.Stabled && owner != nil && owner.Map == h.Map && !owner.Removed {
			// on the lead: a pace behind
			bx, by := dirVec(owner.Dir)
			tx, ty = owner.X-bx*22, owner.Y-by*14+4
			speed = 30 + owner.Speed*1.2
			if owner.Map != w.Over {
				speed = 0
			}
		} else if hs.calledT > 0 && p != nil && p.Map == h.Map {
			hs.calledT -= dt
			tx, ty = p.X+18, p.Y+4
			speed = 80 + hs.Bond*0.6 // a trusting horse comes at a gallop
			if dist(h.X, h.Y, p.X, p.Y) < 30 {
				hs.calledT = 0
				hs.HomeX, hs.HomeY = h.X, h.Y
			}
		} else if w.Rng.Chance(0.004) {
			// graze about
			hs.HomeX += w.Rng.FRange(-20, 20)
			hs.HomeY += w.Rng.FRange(-20, 20)
		}
		d := dist(h.X, h.Y, tx, ty)
		if d > 4 {
			dx, dy := (tx-h.X)/d, (ty-h.Y)/d
			step := math.Min(d, speed*dt)
			nx, ny := h.X+dx*step, h.Y+dy*step
			if w.horseCanStand(h.Map, nx, ny) {
				h.X, h.Y = nx, ny
				h.Moving = true
				h.Dir = dirFromVec(dx, dy)
			} else {
				hs.HomeX, hs.HomeY = h.X, h.Y
				h.Moving = false
			}
		} else {
			h.Moving = false
		}
	}
}

func (w *World) horseCanStand(m *Map, x, y float64) bool {
	tx, ty := int(x)/TS, int(y)/TS
	return m.Walkable(tx, ty) && m.BldAt(tx, ty) < 0 && !m.At(tx, ty).IsWater() && !m.mireAt(tx, ty) // (she won't step on soft ground)
}

// horseRules keeps riders out of doors, caves and rivers.
func (w *World) horseRules(p *Actor) {
	h := p.Riding
	if h == nil {
		if !p.Map.Indoor && !p.Map.Under && w.BuildingAt(p.Map, p.X, p.Y) == nil {
			p.outX, p.outY = p.X, p.Y
		}
		return
	}
	if p.Map.Indoor || p.Map.Under || w.BuildingAt(p.Map, p.X, p.Y) != nil || p.Swimming {
		w.Dismount(p)
		w.Toast("You get down; "+h.Name+" waits outside.", 0xe0e0e0)
		return
	}
	p.outX, p.outY = p.X, p.Y
}

// HorseSave persists a horse.
type HorseSave struct {
	Name     string
	Coat     int
	Owner    int
	Map      string
	X, Y     float64
	Riding   bool
	Bond     float64 `json:",omitempty"`
	FedDay   int     `json:",omitempty"`
	BrushDay int     `json:",omitempty"`
	TreatDay int     `json:",omitempty"`
	// (mounts: V is 2 from when they came in; older horses were broken and tacked)
	V                          int            `json:",omitempty"`
	Kind, Trained, TrainDay    int            `json:",omitempty"`
	Saddle, Bridle, Bags, Pack bool           `json:",omitempty"`
	Load                       map[ItemID]int `json:",omitempty"`
	Tire                       float64        `json:",omitempty"`
	Led, Stabled               bool           `json:",omitempty"`
	HomeX, HomeY               float64        `json:",omitempty"`
	Lent                       int            `json:",omitempty"`
	WaterDay, Lame, Poultice   int            `json:",omitempty"`
	ForDay                     int            `json:",omitempty"`
}

func (w *World) saveHorses() []HorseSave {
	var out []HorseSave
	for _, a := range w.Actors {
		if a.Horse != nil && !a.Removed {
			out = append(out, HorseSave{Name: a.Name, Coat: a.Horse.Coat, Owner: a.Horse.Owner, Map: a.Map.ID, X: a.X, Y: a.Y, Riding: w.Player != nil && w.Player.Riding == a,
				Bond: a.Horse.Bond, FedDay: a.Horse.FedDay, BrushDay: a.Horse.BrushDay, TreatDay: a.Horse.TreatDay,
				V: 2, Kind: a.Horse.Kind, Trained: a.Horse.Trained, TrainDay: a.Horse.TrainDay, Saddle: a.Horse.Saddle, Bridle: a.Horse.Bridle, Bags: a.Horse.Bags, Pack: a.Horse.Pack,
				Load: a.Horse.Load, Tire: a.Horse.Tire, Led: a.Horse.Led, Stabled: a.Horse.Stabled, HomeX: a.Horse.HomeX, HomeY: a.Horse.HomeY, Lent: a.Horse.Lent,
				WaterDay: a.Horse.WaterDay, Lame: a.Horse.Lame, Poultice: a.Horse.PoulticeDay, ForDay: a.Horse.ForDay})
		}
	}
	return out
}

func (w *World) loadHorses(hs []HorseSave) {
	for _, s := range hs {
		m := w.Maps[s.Map]
		if m == nil {
			m = w.Over
		}
		h := w.SpawnHorse(m, s.X, s.Y, s.Coat, s.Name, s.Owner)
		h.Horse.Bond, h.Horse.FedDay, h.Horse.BrushDay, h.Horse.TreatDay = s.Bond, s.FedDay, s.BrushDay, s.TreatDay
		hs := h.Horse
		if s.V < 2 {
			hs.Trained, hs.Saddle, hs.Bridle = 3, true, true // a horse from before: broken and in her tack
		} else {
			hs.Kind, hs.Trained, hs.TrainDay = s.Kind, s.Trained, s.TrainDay
			hs.Saddle, hs.Bridle, hs.Bags, hs.Pack = s.Saddle, s.Bridle, s.Bags, s.Pack
			hs.Load, hs.Tire, hs.Led, hs.Stabled = s.Load, s.Tire, s.Led, s.Stabled
			hs.Lent = s.Lent
			hs.WaterDay, hs.Lame, hs.PoulticeDay = s.WaterDay, s.Lame, s.Poultice
			hs.ForDay = s.ForDay
			if s.HomeX != 0 || s.HomeY != 0 {
				hs.HomeX, hs.HomeY = s.HomeX, s.HomeY
			}
		}
		if s.Riding && w.Player != nil {
			w.Player.Riding = h
		}
	}
}
