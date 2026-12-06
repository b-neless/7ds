package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Archery and weapon handling. A bow or crossbow fires real arrows: hold
// attack to draw (a crossbow cranks slowly but hits hard), release to loose.
// An arrow flies until it hits someone, strikes something solid or falls at
// the end of its flight; arrows that land whole can be picked up again, the
// rest break. You need arrows: fletch them at a bench from wood and
// feathers, or buy them. Drawing slows you, as does swinging anything big;
// a dagger barely does.

// Arrow in flight.
type Arrow struct {
	Map          *Map
	X, Y, VX, VY float64
	Left         float64 // flight left (px)
	Dmg, Knock   float64
	By           *Actor
	Bolt         bool
	Contest      bool // loosed at the butt in the archery: over everyone's heads
	hitObj       bool
	trailT       float64
}

func init() {
	Items[IArrow] = &ItemDef{Name: "Arrows", Cat: CatMisc, Price: 1, Desc: "Ash shafts with goose fletching and iron heads. A bow or crossbow needs them. Those that land whole can be picked up again."}
	finishItems(IArrow)
	Recipes = append(Recipes, Recipe{IArrow, 6, StBench, map[ItemID]int{IWood: 1, IFeather: 2, IFlint: 1}, 2})
	if it := Items[IBow]; it != nil {
		it.Desc = "Ranged: hold attack to draw, release to loose an arrow where you're facing. Needs arrows."
	}
	if it := Items[ICrossbow]; it != nil {
		it.Desc = "Ranged: slow to crank, hits hard and far. Needs arrows (it takes them as bolts)."
	}
}

// moveFactor: how a weapon slows you while you use it.
func moveFactor(wp *Weapon, drawing bool) float64 {
	if wp == nil {
		return 1
	}
	switch {
	case wp.Ranged && drawing:
		return 0.55
	case wp.Speed <= 0.75:
		return 0.8 // greatswords, war hammers: you plant your feet
	case wp.Speed >= 1.4:
		return 1.05 // daggers: light on your feet
	case wp.Reach >= 40:
		return 0.9 // a spear's length to manage
	}
	return 0.95
}

// loose: release an arrow from a drawn bow.
func (w *World) loose(a *Actor, wp *Weapon, draw float64) string {
	if a.Inv.Count(IArrow) == 0 {
		return "You've no arrows."
	}
	a.Inv.Take(IArrow, 1)
	ax, ay := a.AimX, a.AimY
	if ax == 0 && ay == 0 {
		ax, ay = dirVec(a.Dir)
	}
	l := math.Hypot(ax, ay)
	ax, ay = ax/l, ay/l
	power := math.Min(1, 0.35+draw/0.9)
	speed := 360 + 160*power
	if wp.Speed < 0.7 {
		speed += 120 // a crossbow bolt
	}
	dmg := wp.Dmg * (0.4 + 0.6*power)
	if a.P != nil {
		dmg *= 1 + a.P.Vigor/90
	}
	ar := &Arrow{Map: a.Map, X: a.X + ax*12, Y: a.Y - 14 + ay*12, VX: ax * speed, VY: ay * speed,
		Left: wp.Reach * (2 + 2*power), Dmg: dmg, Knock: wp.Knock, By: a, Bolt: wp.Speed < 0.7}
	if t := w.judgedTurn(a, "archery"); t != nil {
		if w.atVenue(t, a) && t.Shots < archeryShots {
			ar.Contest = true // your turn at the butts
			t.Shots++
		} else if !w.atVenue(t, a) {
			w.Toast("Take the line first: it doesn't count from there.", 0xffc0a0)
		}
	}
	w.Arrows = append(w.Arrows, ar)
	a.PlayAnim(AnAttack, HStaff, 0.25)
	w.Sound("whoosh", a)
	w.Broadcast(&Stimulus{Kind: StCombat, Map: a.Map, X: a.X, Y: a.Y, Radius: 5 * TS, Actor: a, Severity: 0.2})
	return ""
}

// arrowsTick: everything in flight moves, strikes or falls.
func (w *World) arrowsTick(dt float64) {
	keep := w.Arrows[:0]
	for _, ar := range w.Arrows {
		if w.arrowStep(ar, dt) {
			keep = append(keep, ar)
		}
	}
	w.Arrows = keep
}

// arrowStep: one tick of flight; false when it's done.
func (w *World) arrowStep(ar *Arrow, dt float64) bool {
	steps := 4
	for i := 0; i < steps; i++ {
		sx, sy := ar.VX*dt/float64(steps), ar.VY*dt/float64(steps)
		ar.X += sx
		ar.Y += sy
		ar.Left -= math.Hypot(sx, sy)
		// the archery butt
		if w.arrowAtButt(ar) {
			return false
		}
		// someone in the way
		for _, t := range w.Actors {
			if ar.Contest {
				break // the marshal keeps the lane clear
			}
			if t == ar.By || t.Map != ar.Map || t.Removed || t.KO || !t.Alive() || t.Riding != nil && t == ar.By.Riding {
				continue
			}
			if dist(t.X, t.Y-12, ar.X, ar.Y) < float64(t.Size)+8 {
				l := math.Hypot(ar.VX, ar.VY)
				if ar.By == w.Player && t.NPC != nil && t.Cb.Spar != ar.By && t.Kind != KKnight {
					// loosing at a villager is assault, as much as a blade
				}
				w.Damage(ar.By, t, ar.Dmg, ar.VX/l, ar.VY/l, ar.Knock, false)
				w.Emit(ar.Map, PSpark, ar.X, ar.Y, 6, 4, 0xfff0d0)
				return false
			}
		}
		// something solid
		tx, ty := int(ar.X)/TS, int(ar.Y+14)/TS
		if !ar.Map.In(tx, ty) || !ar.Map.Walkable(tx, ty) && ar.Map.At(tx, ty) != TWater && ar.Map.At(tx, ty) != TDeep {
			w.arrowLands(ar, true)
			return false
		}
		if ar.Left <= 0 {
			w.arrowLands(ar, false)
			return false
		}
	}
	// a streak to see it by
	ar.trailT -= dt
	if ar.trailT <= 0 {
		ar.trailT = 0.02
		w.EmitAmb(ar.Map, PDust, ar.X, ar.Y, 0, 1, 0xe8e0c8)
	}
	return true
}

// arrowLands: whole (lying where it fell) or broken.
func (w *World) arrowLands(ar *Arrow, struck bool) {
	if ar.Contest {
		return // the yard's boy gathers the misses after
	}
	tx, ty := int(ar.X)/TS, int(ar.Y+14)/TS
	t := ar.Map.At(tx, ty)
	if t == TWater || t == TDeep {
		w.Emit(ar.Map, PSplash, ar.X, ar.Y, 0, 3, 0xa0d0ff)
		return // gone in the water
	}
	whole := hash01(fmt.Sprintf("arrow:%.0f:%.0f:%.0f", ar.X, ar.Y, w.Clock)) < 0.6
	if struck {
		whole = hash01(fmt.Sprintf("arrow:%.0f:%.0f:%.0f", ar.X, ar.Y, w.Clock)) < 0.35
		w.Emit(ar.Map, PDebris, ar.X, ar.Y, 6, 3, 0xb08a5a)
	}
	if !whole {
		return
	}
	// back up out of the wall to open ground
	x, y := ar.X, ar.Y+14
	for i := 0; i < 8; i++ {
		if bx, by := int(x)/TS, int(y)/TS; ar.Map.In(bx, by) && ar.Map.Walkable(bx, by) {
			break
		}
		l := math.Hypot(ar.VX, ar.VY)
		x -= ar.VX / l * 8
		y -= ar.VY / l * 8
	}
	w.putDown(ar.Map, x, y, IArrow, 1)
}

// drawingBow: you're holding a draw.
func drawingBow(a *Actor, wp *Weapon) bool {
	return wp != nil && wp.Ranged && a.Cb.Charge > 0
}

// arrowIcon paints the arrows.
func paintArrowIcon(m *Img, id ItemID) bool {
	if id != IArrow {
		return false
	}
	for i := 0; i < 3; i++ {
		x := 4 + i*3
		m.Line(x, 14, x+5, 2, e.Hex(0x9a7a4a))
		m.Set(x+5, 2, e.Hex(0xa0a8b0))
		m.Set(x+6, 1, e.Hex(0xc0c8d0))
		m.Set(x, 13, e.Hex(0xf0f0f0))
		m.Set(x-1, 14, e.Hex(0xd8d8d8))
	}
	return true
}

// selfPreservation: someone in a fight who's had enough. Villagers fighting
// you surrender; anyone badly hurt by a beast backs off; even a Warden
// falls back when close to dropping. Returns the steps to take instead, or
// nil to fight on.
func (w *World) selfPreservation(a, foe *Actor) []*Step {
	n := a.NPC
	if n == nil || a.MaxHP <= 0 || a.Cb.Spar != nil {
		return nil
	}
	f := a.HP / a.MaxHP
	warden := n.Role == RoleWarden
	switch {
	case foe == w.Player && !warden && f < 0.25:
		n.yielded = w.Clock + 60
		a.Say(pickAmb(w, "Enough! I yield! I yield!", "Stop! Please, I've had enough!", "All right! You win! Leave me be!"), 3.5)
		a.PlayAnim(AnFear, HNone, 2)
		return []*Step{use(AnFear, HNone, 3, nil), fxS(func(w *World, a *Actor) bool { a.NPC.Act.Done = true; return true })}
	case foe.Mon != nil && (f < 0.3 && !warden || f < 0.15):
		a.Say(pickAmb(w, "I can't hold it! Run!", "Fall back! Fall back!", "I'm hurt, I'm hurt!"), 3)
		n.Injured = f < 0.3
		return w.planFlee(a, foe.X, foe.Y).Steps
	case warden && f < 0.15:
		a.Say("Fall back! Someone fetch the Captain!", 3)
		return w.planFlee(a, foe.X, foe.Y).Steps
	}
	return nil
}

// struckYielded: the player hits someone who'd given up. It's remembered.
func (w *World) struckYielded(src, t *Actor) {
	if src != w.Player || t.NPC == nil || t.NPC.yielded <= w.Clock {
		return
	}
	t.NPC.Remember(w, MemAssault, src.ID, 1, "beat me after I'd yielded")
	for _, b := range w.Actors {
		if b.NPC == nil || b == t || b.Map != t.Map || b.Sleeping || dist(b.X, b.Y, t.X, t.Y) > 10*TS {
			continue
		}
		r := b.NPC.R(src.ID)
		r.Aff = math.Max(-100, r.Aff-15)
		r.Fear = math.Min(100, r.Fear+20)
		if b.BubbleT <= 0 {
			b.Say(pickAmb(w, "They'd given up! Stop it!", "That's not a fight, that's cruelty!"), 3)
		}
	}
}
