package game

import (
	"math"
)

type ActorKind int

const (
	KPlayer ActorKind = iota
	KNPC
	KWolf
	KAlpha
	KBandit
	KKnight
	KHorse
	KPet
	KBoat
	KCart
	KWild
	KBug
)

type pt struct{ X, Y int }

// Actor is anything that moves: the player, villagers, wardens, wolves.
type Actor struct {
	ID     int
	Name   string
	Kind   ActorKind
	Map    *Map
	X, Y   float64
	VX, VY float64
	// where it stood at the start of this tick, so a frame drawn between
	// ticks shows it between the two (interp.go)
	rpx, rpy float64
	rpMap    *Map
	// walking frames follow distance travelled, so feet never slide
	stride, strideX, strideY float64
	folk                     *townFolkState // one of a town's people abroad (townfolk.go)
	strideOn                 bool
	Dir                      int
	AimX                     float64
	AimY                     float64
	Sheet                    *Sheet
	Wolf                     *WolfSheet
	Anim                     Anim
	AnimT                    float64
	Held                     Held
	AnimLock                 float64
	Speed                    float64
	Moving                   bool
	Running                  bool
	HP                       float64
	MaxHP                    float64
	St                       float64
	MaxSt                    float64
	MP                       float64
	MaxMP                    float64
	HurtT                    float64
	Iframe                   float64
	KO                       bool
	KOT                      float64
	Bubble                   string
	BubbleT                  float64
	Emote                    int
	EmoteT                   float64
	Inv                      *Inventory
	Coins                    int
	Seat                     *Object
	bedIn, bedOut            float64 // when they got into bed, and out of it (beds.go)
	holdT                    float64 // a moment standing still (stretching on waking)
	SeatSpot                 int
	Sleeping                 bool
	NPC                      *NPC
	Mon                      *Monster
	P                        *PlayerData
	Cb                       Combat
	Path                     []pt
	PathI                    int
	GoalX                    float64
	GoalY                    float64
	GoalMap                  *Map
	HasGoal                  bool
	stuckT                   float64
	repaths                  int
	Size                     float64
	Follow                   *Actor
	stepT                    float64
	footN                    int // footfalls heard so far (acoustics.go)
	Carry                    ItemID
	Toy                      Toy // a child's kite or hoop, while the game lasts
	// carrying and gripping
	Hauling        *Object // a prop held in both arms
	CarryingActor  *Actor  // a person over the shoulder
	CarriedBy      *Actor
	Cuddled        bool // in someone's arms willingly (a small animal or child: cuddle.go)
	Downed         bool // at 0 HP in a non-lethal fight: crawling, can be gripped
	DownT          float64
	Restrained     bool
	Invisible      float64             // >0: unseen (admin power or magic)
	Fx             map[string]*magicFx // what magic is doing to them (threads.go)
	markTarget     *Actor              // whom their seeking magic follows
	castAt         *[2]float64         // a point chosen for the next cast
	passTo         string              // a place chosen for Passage
	castFoe        *Actor              // whom a villager's magic is meant for (threads_ai.go)
	passWith       *Actor              // someone a Passage takes along, asked
	lastStruckBy   int                 // who last struck them, and when (threads_laws.go)
	castWind       *pendingCast        // a mastery move gathering (threads.go)
	castReady      bool
	lastStruckAt   float64
	Swimming       bool    // in the water up to the shoulders
	hopFX, hopFY   float64 // a leap (over the Midsummer fire): from
	hopTX, hopTY   float64 // to
	hopT, hopDur   float64 // how far through it, in real seconds
	jumpDrop       float64 // how far below the take-off the landing is (jump.go)
	InTree         int     // the tree they're up (climb.go)
	Sink           float64 // how deep in sinking mud, 0..1 (hazards.go)
	stuckTold      bool
	treeH          float64
	treeFX, treeFY float64
	Horse          *Horse    // this actor is a horse
	Pet            *Pet      // this actor is a stray or someone's pet
	Boat           *Boat     // this actor is a rowboat
	InBoat         *Actor    // the boat this actor is sitting in
	Cart           *Cart     // this actor is a handcart
	Pushing        *Actor    // the cart this actor is pushing
	Wild           *Wildlife // a wild creature (game for hunting)
	Bug            *Bug      // an insect
	Hawk           *Hawk     // the player's hawk (falconry.go)
	Riding         *Actor    // the horse the player sits on
	Pillion        *Actor    // someone riding behind you (ride_double.go)
	Behind         *Actor    // the rider you're up behind
	behindT        float64   // game minutes up behind them
	behindAsk      bool      // asked to be let down
	outX, outY     float64   // last outdoor spot (where a horse is left)
	printX         float64   // where the last footprint was left
	printY         float64
	printSide      int     // which foot
	wetFeet        int     // wet prints still to leave after wading
	mudBoots       float64 // mud on the boots, to be tracked indoors (0..1)
	breathT        float64 // seconds to the next visible breath
	drownWarned    bool
	Valor          float64
	Removed        bool
	Ghost          bool
	lastX          float64
	lastY          float64
	PathFail       bool
	Talking        *Actor
	Big            bool
	res            []*Spot
	ghostEnd       bool
}

func (a *Actor) Pos() (float64, float64) { return a.X, a.Y }

func (a *Actor) TileXY() (int, int) { return int(a.X) / TS, int(a.Y) / TS }

func (a *Actor) Humanoid() bool { return a.Sheet != nil }

func (a *Actor) Alive() bool { return !a.KO && !a.Removed }

// FaceToward turns an actor to look at a point.
func (a *Actor) FaceToward(x, y float64) {
	dx, dy := x-a.X, y-a.Y
	if math.Abs(dx) < 0.01 && math.Abs(dy) < 0.01 {
		return
	}
	a.Dir = dirFromVec(dx, dy)
	l := math.Hypot(dx, dy)
	a.AimX, a.AimY = dx/l, dy/l
}

func dirFromVec(dx, dy float64) int {
	if math.Abs(dx) > math.Abs(dy)*1.05 {
		if dx < 0 {
			return DirLeft
		}
		return DirRight
	}
	if dy < 0 {
		return DirUp
	}
	return DirDown
}

func dirVec(d int) (float64, float64) {
	switch d {
	case DirLeft:
		return -1, 0
	case DirRight:
		return 1, 0
	case DirUp:
		return 0, -1
	}
	return 0, 1
}

func (a *Actor) Say(s string, secs float64) {
	if a.hasFx("mute") && len(s) > 0 && s[0] != '*' {
		s = "*mouths the words, but no sound comes*" // the Law of Silence
	}
	a.Bubble = s
	a.BubbleT = secs
}

// SetAnim switches animation, restarting the timer if it changed.
func (a *Actor) SetAnim(an Anim, held Held) {
	if a.AnimLock > 0 {
		return
	}
	if a.Anim != an || a.Held != held {
		a.Anim = an
		a.Held = held
		a.AnimT = 0
	}
}

// PlayAnim forces an animation for a duration (attacks, hurt).
func (a *Actor) PlayAnim(an Anim, held Held, dur float64) {
	a.Anim = an
	a.Held = held
	a.AnimT = 0
	a.AnimLock = dur
}

// Frame is the animation frame to show. Walking and running advance one
// frame per half map square travelled (a footfall every square, as on the
// handheld), so the feet keep pace with the ground at any speed; everything
// else runs on time.
func (a *Actor) Frame() int {
	if a.strideOn && (a.Anim == AnWalk || a.Anim == AnRun) {
		return int(a.stride / (TS * 0.5))
	}
	return int(a.AnimT * AnimFPS[a.Anim])
}

// trackStride accumulates the distance walked since the last update.
func (a *Actor) trackStride() {
	d := math.Hypot(a.X-a.strideX, a.Y-a.strideY)
	if d > 0 && d < TS {
		a.stride += d
		a.strideOn = true
	}
	a.strideX, a.strideY = a.X, a.Y
}

// canEnter reports whether this actor may stand on a tile (terrain, solid
// props and locked doors).
func (w *World) canEnter(a *Actor, m *Map, tx, ty int) bool {
	if !m.Walkable(tx, ty) {
		return false
	}
	if a == nil {
		return true
	}
	bi := m.BldAt(tx, ty)
	if bi >= 0 {
		b := w.Buildings[bi]
		if b.Locked && b.Map == m && ty == b.Y+b.H-1 && !w.HasKey(a, b) && w.BuildingAt(a.Map, a.X, a.Y) != b {
			return false // (anyone already inside can always let themselves out)
		}
	}
	if a.Big {
		// giants cannot squeeze through low doorways: doors are fine, but not beds/benches gaps
		return true
	}
	return true
}

// HasKey: residents, owners and wardens can pass locked doors.
func (w *World) HasKey(a *Actor, b *Building) bool {
	if a.NPC != nil {
		if b.Owner == a || a.NPC.Home == b || a.NPC.Work == b {
			return true
		}
		if a.NPC.Role == RoleWarden && w.Crime != nil && w.Crime.Pursuing {
			return true
		}
	}
	if a.P != nil && b.Kind == BTavern && a.P.RentDays > 0 {
		return true
	}
	if w.taxBarred(a, b) {
		return false
	}
	if w.pickedOpen(a, b) {
		return true
	}
	if a.P != nil && (b.Owner == a || w.homeOfSpouse(a) == b) {
		return true
	}
	return false
}

// moveBy moves an actor with axis-separated collision against the tile grid.
func (w *World) moveBy(a *Actor, dx, dy float64) bool {
	if len(a.Fx) > 0 && a.P == nil {
		k := fxSpeed(a) // magic on them: haste, roots, weight (threads.go)
		dx, dy = dx*k, dy*k
	}
	moved := false
	hw := a.Size
	if hw == 0 {
		hw = 5
	}
	free := func(x, y float64) bool {
		if a.Ghost {
			return true
		}
		for _, c := range [][2]float64{{x - hw, y - 3}, {x + hw, y - 3}, {x - hw, y + 1}, {x + hw, y + 1}} {
			tx, ty := int(math.Floor(c[0]/TS)), int(math.Floor(c[1]/TS))
			if !w.canEnter(a, a.Map, tx, ty) {
				return false
			}
		}
		return true
	}
	if !a.Ghost && !free(a.X, a.Y) {
		// already overlapping something solid: let them walk out
		a.X += dx
		a.Y += dy
		return true
	}
	if dx != 0 {
		if free(a.X+dx, a.Y) {
			a.X += dx
			moved = true
		} else {
			// slide around corners
			for _, s := range []float64{-1, 1} {
				if free(a.X+dx, a.Y+s*1.5) && free(a.X, a.Y+s) && math.Abs(dy) < 0.01 {
					a.Y += s * 1.0
					break
				}
			}
		}
	}
	if dy != 0 {
		if free(a.X, a.Y+dy) {
			a.Y += dy
			moved = true
		} else {
			for _, s := range []float64{-1, 1} {
				if free(a.X+s*1.5, a.Y+dy) && free(a.X+s, a.Y) && math.Abs(dx) < 0.01 {
					a.X += s * 1.0
					break
				}
			}
		}
	}
	return moved
}

// Teleport places an actor on a map (used for portals, spawning, loading).
func (w *World) Teleport(a *Actor, m *Map, x, y float64) {
	if a.Seat != nil {
		w.StandUp(a)
	}
	a.InBoat = nil  // wherever they're going, the boat stays
	a.Pushing = nil // and so does the cart
	a.Map = m
	a.X, a.Y = x, y
	a.Path = nil
	a.HasGoal = false
	if a == w.Player {
		w.revealAround(a)
	}
}

func (w *World) reserve(a *Actor, s *Spot) {
	s.Res = a
	for _, x := range a.res {
		if x == s {
			return
		}
	}
	a.res = append(a.res, s)
}

// SitOn seats an actor at an object's spot.
func (w *World) SitOn(a *Actor, o *Object, spot int) {
	s := o.Spots[spot]
	w.reserve(a, s)
	if o.Kind == OBed && a.Seat != o {
		a.bedIn = w.Clock // sits on the edge, then lies down (beds.go)
	}
	a.Seat = o
	a.SeatSpot = spot
	a.X, a.Y = o.SpotPos(spot)
	a.Dir = s.Dir
	a.Sleeping = s.Kind == SpSleep
	a.Path = nil
}

func (w *World) StandUp(a *Actor) {
	if a.Seat == nil {
		return
	}
	o := a.Seat
	s := o.Spots[a.SeatSpot]
	if s.Res == a {
		s.Res = nil
	}
	a.Seat = nil
	if o.Kind == OBed {
		a.bedOut = w.Clock // up, and a stretch before going anywhere
		a.bedIn = 0
		a.holdT = bedStretT
	}
	a.Sleeping = false
	defer w.standFromGround(o)
	// step off the furniture to a free tile nearby
	tx, ty := a.TileXY()
	if !w.canEnter(a, a.Map, tx, ty) || o.Kind == OBed || o.Kind == OPew || o.Kind == OBench {
		best, bd := pt{-1, -1}, 1e9
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				x, y := tx+dx, ty+dy
				if w.canEnter(a, a.Map, x, y) {
					cx, cy := tileCenter(x, y)
					d := dist(cx, cy, a.X, a.Y)
					if dy > 0 {
						d -= 4
					}
					if d < bd {
						bd, best = d, pt{x, y}
					}
				}
			}
		}
		if best.X >= 0 {
			a.X, a.Y = tileCenter(best.X, best.Y)
		}
	}
	w.Unstick(a)
}

// Unstick moves an actor standing inside something solid to the nearest
// free tile (preferring the same building).
func (w *World) Unstick(a *Actor) {
	m := a.Map
	tx, ty := a.TileXY()
	if w.canEnter(a, m, tx, ty) || a.Seat != nil {
		return
	}
	gb := m.BldAt(tx, ty)
	best, bd := pt{-1, -1}, 1e9
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			x, y := tx+dx, ty+dy
			if !w.canEnter(a, m, x, y) {
				continue
			}
			d := float64(dx*dx + dy*dy)
			if m.BldAt(x, y) != gb {
				d += 50
			}
			if d < bd {
				bd, best = d, pt{x, y}
			}
		}
	}
	if best.X >= 0 {
		a.X, a.Y = tileCenter(best.X, best.Y)
	}
}

// revealAround updates the fog of war for the map screen.
func (w *World) revealAround(a *Actor) { w.revealNear(a, 12) }

// revealNear: the tiles within r of someone become known to them.
func (w *World) revealNear(a *Actor, r int) {
	m := a.Map
	tx, ty := a.TileXY()
	for y := ty - r; y <= ty+r; y++ {
		for x := tx - r; x <= tx+r; x++ {
			if m.In(x, y) && (x-tx)*(x-tx)+(y-ty)*(y-ty) <= r*r {
				m.Explored[y*m.W+x] = true
			}
		}
	}
}
