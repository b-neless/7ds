package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Lockpicking. Houses are locked at night once everyone inside is asleep.
// With a lockpick (four from an iron ingot at the anvil) you can try the
// door: set each pin by pressing E as the pick passes over the sweet spot.
// A miss may snap the pick, and makes a noise that can wake whoever's
// asleep inside; if it does, they know someone tried their door, and the
// Wardens hear of it. Open, the door stays yours until morning. Practice
// widens the sweet spot. Walking in on someone awake is trespass, as ever,
// and anything you take from inside is theft.

func init() {
	Items[ILockpick] = &ItemDef{Name: "Lockpick", Cat: CatTool, Price: 4, Desc: "A bent iron pick. Use it at a locked door. Snaps easily."}
	finishItems(ILockpick)
	Recipes = append(Recipes, Recipe{ILockpick, 4, StAnvil, map[ItemID]int{IIronIngot: 1}, 1})
}

func paintLockIcon(m *Img, id ItemID) bool {
	if id != ILockpick {
		return false
	}
	m.Line(3, 12, 11, 4, e.Hex(0x9aa4ae))
	m.Line(4, 12, 12, 4, e.Hex(0xc8d0d8))
	m.Line(12, 4, 13, 6, e.Hex(0xc8d0d8))
	m.FillRect(2, 11, 3, 3, e.Hex(0x6a4a32))
	return true
}

// lockedDoorAhead: the locked door the player is facing, if any.
func (w *World) lockedDoorAhead(a *Actor) *Building {
	fx, fy := dirVec(a.Dir)
	tx, ty := int(a.X+fx*20)/TS, int(a.Y+fy*26-4)/TS
	m := a.Map
	if !m.In(tx, ty) {
		return nil
	}
	bi := m.BldAt(tx, ty)
	if bi < 0 {
		return nil
	}
	b := w.Buildings[bi]
	if !b.Locked || b.Map != m || ty != b.Y+b.H-1 || w.HasKey(a, b) {
		return nil
	}
	for i := range b.Doors {
		if dx, dy := b.DoorTile(i); dx == tx && dy == ty {
			return b
		}
	}
	return nil
}

// lockPins: how many pins a door has.
func lockPins(b *Building) int {
	switch b.Kind {
	case BCabin:
		return 2
	case BHouse, BFarmhouse:
		return 3
	}
	return 4
}

// pickedOpen: you've already picked this door tonight.
func (w *World) pickedOpen(a *Actor, b *Building) bool {
	return a.P != nil && a.P.PickedBld == b.ID+1 && w.Clock < a.P.PickedUntil
}

// lockNoise: a fumble at the door. Sleepers may wake, and if they do,
// they've heard someone at their lock.
func (w *World) lockNoise(p *Actor, b *Building) *Actor {
	for _, r := range b.Residents {
		if r.Removed || r.NPC == nil || r.NPC.Dead || !r.Sleeping {
			continue
		}
		if w.amb().Chance(0.25 * w.sneakFactor(r, p) * 2) {
			r.Sleeping = false
			w.StandUp(r)
			r.NPC.Act = nil
			r.Say(pickAmb(w, "Who's there?!", "Is someone at the door?", "I heard that! Who's out there?"), 3)
			r.NPC.Emo.Fear = math.Min(1, r.NPC.Emo.Fear+0.4)
			w.CrimeEvent(p, CrimeTrespass, nil, r)
			return r
		}
	}
	return nil
}

// LockMenu: the lock itself. A pick sweeps back and forth; press E when
// it's over the sweet spot to set the pin.
type LockMenu struct {
	Bld    *Building
	pins   int
	set    int
	pos    float64 // 0..1
	vel    float64
	spot   float64 // centre of the sweet spot
	result string
	done   bool
	t      float64
}

func (m *LockMenu) Name() string { return "lock" }

func (m *LockMenu) width(p *PlayerData) float64 {
	return 0.1 + math.Min(0.12, p.Skill("lockpicking")/400)
}

func (m *LockMenu) newPin(g *Game) {
	m.spot = 0.15 + g.W.amb().Float()*0.7
	m.vel = 0.9 + 0.15*float64(m.set)
}

// strike tries to set the current pin. Returns a message, if any.
func (m *LockMenu) strike(g *Game) {
	w := g.W
	p := w.Player
	pd := p.P
	if math.Abs(m.pos-m.spot) <= m.width(pd)/2 {
		m.set++
		w.Sound("ui2", nil)
		pd.GrowSkill("lockpicking", 0.6)
		if m.set >= m.pins {
			pd.PickedBld, pd.PickedUntil = m.Bld.ID+1, w.Clock+8*60
			pd.GrowSkill("lockpicking", 1.5)
			m.result, m.done = "Click. The door swings in.", true
			return
		}
		m.newPin(g)
		return
	}
	// a miss: the pick may snap, and the noise may carry
	w.Sound("hit", nil)
	if w.amb().Chance(0.4) {
		p.Inv.Take(ILockpick, 1)
		m.result = "Snap! The pick breaks."
		if p.Inv.Count(ILockpick) == 0 {
			m.done = true
			m.result = "Snap! That was your last pick."
		}
	} else {
		m.result = "The pick slips."
	}
	if who := w.lockNoise(p, m.Bld); who != nil {
		m.result = firstName(who.Name) + " heard you!"
		m.done = true
	}
}

func (m *LockMenu) Update(g *Game) bool {
	in := g.In
	if m.pins == 0 {
		m.pins = lockPins(m.Bld)
		m.newPin(g)
		in.Consume(e.AInteract)
		in.Consume(e.AConfirm)
		return false
	}
	dt := 1.0 / 60
	m.t += dt
	if m.done {
		if m.t > 1.2 || in.Pressed(e.ACancel) || in.Pressed(e.AInteract) || in.Pressed(e.AConfirm) {
			in.Consume(e.ACancel)
			in.Consume(e.AInteract)
			in.Consume(e.AConfirm)
			if m.result != "" {
				g.W.Toast(m.result, 0xe0d0b0)
			}
			return true
		}
		return false
	}
	m.pos += m.vel * dt
	if m.pos > 1 {
		m.pos, m.vel = 1, -m.vel
	}
	if m.pos < 0 {
		m.pos, m.vel = 0, -m.vel
	}
	if in.Pressed(e.ACancel) {
		in.Consume(e.ACancel)
		return true
	}
	if in.Pressed(e.AInteract) || in.Pressed(e.AConfirm) || in.MouseClicked(0) {
		in.Consume(e.AInteract)
		in.Consume(e.AConfirm)
		in.ConsumeMouse(0)
		m.t = 0
		m.strike(g)
	}
	return false
}

func (m *LockMenu) Draw(g *Game, fb *Img) {
	pd := g.W.Player.P
	x0, y0, W, H := ScreenW/2-150, 120, 300, 120
	panel(fb, x0, y0, W, H)
	fb.Text(x0+14, y0+10, "Picking the lock: "+m.Bld.Display(), uiSel, 1)
	// the pins
	for i := 0; i < m.pins; i++ {
		c := uiInk2
		if i < m.set {
			c = e.Hex(0x7ad07a)
		}
		fb.FillRect(x0+14+i*14, y0+28, 10, 14, c)
	}
	// the sweep
	bx, bw := x0+20, W-40
	by := y0 + 60
	fb.FillRect(bx, by, bw, 10, e.Hex(0x161b24))
	sw := int(m.width(pd) * float64(bw))
	sx := bx + int(m.spot*float64(bw)) - sw/2
	fb.FillRect(sx, by, sw, 10, e.Hex(0xb8964e))
	px := bx + int(m.pos*float64(bw))
	fb.FillRect(px-1, by-4, 3, 18, e.Hex(0xe8ecf0))
	msg := fmt.Sprintf("E to set the pin. %d pick(s) left. Esc to stop.", g.W.Player.Inv.Count(ILockpick))
	if m.result != "" {
		msg = m.result
	}
	fb.Text(x0+14, y0+88, msg, uiInk, 1)
}
