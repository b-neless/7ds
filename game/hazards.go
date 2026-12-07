package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Ground that fights you. Where the river has cut an inlet or a bend
// into soft bank, there are a few patches of sinking mud: rare, and only
// where such ground forms. The village knows them and has put a post up
// by each ("Sinking mud. Keep off."), the villagers' paths go round them,
// and anyone who sees you about to step in will say so.
//
// Walk in and you sink: slowly if you go carefully, faster if you
// struggle and fastest if you run; armour drags you down, and it's tiring
// work. Past the waist you're stuck. Holding still lets you float up out
// of it, a little at a time (though not in mail or plate), or call for
// help and whoever's near comes and pulls you out; with a rope and a post
// or tree within reach you can haul yourself free. Nobody drowns in the
// mud here, but it takes your breath and your dignity.
//
// After heavy rain the paths and fields go to mud too: slower going, and
// your clothes show it.

// mireSpots: the patches of sinking mud on a map (worked out once from its
// banks, the same in every world grown from that map).
func (m *Map) mireSpots() [][][2]int {
	if m.mires != nil && m.miresVer == m.ver {
		return m.mires
	}
	m.miresVer = m.ver
	m.mires = [][][2]int{}
	if m.Indoor || m.Under {
		return m.mires
	}
	wet := func(x, y int) int {
		n := 0
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if t := m.At(x+d[0], y+d[1]); t == TWater {
				n++
			}
		}
		return n
	}
	soft := func(x, y int) bool {
		t := m.At(x, y)
		return (t == TGrass || t == TSand) && m.BldAt(x, y) < 0 && m.Block[y*m.W+x] == 0
	}
	type cand struct {
		x, y int
		h    uint32
	}
	var cs []cand
	for y := 2; y < m.H-2; y++ {
		for x := 2; x < m.W-2; x++ {
			if soft(x, y) && wet(x, y) >= 2 {
				// not by a bridge or a path, where people cross
				ok := true
				for dy := -2; dy <= 2 && ok; dy++ {
					for dx := -2; dx <= 2 && ok; dx++ {
						if t := m.At(x+dx, y+dy); t == TBridge || t == TCobble || t == TDirt {
							ok = false
						}
					}
				}
				// and well away from the houses: wet ground by a door gets drained
				for dy := -6; dy <= 6 && ok; dy++ {
					for dx := -6; dx <= 6 && ok; dx++ {
						if m.BldAt(x+dx, y+dy) >= 0 {
							ok = false
						}
					}
				}
				if ok {
					cs = append(cs, cand{x, y, e.Hash2(x, y, 0x51ed)})
				}
			}
		}
	}
	// the few likeliest, well apart
	for k := 0; k < 3; k++ {
		best := -1
		for i, c := range cs {
			far := true
			for _, mp := range m.mires {
				if abs(mp[0][0]-c.x)+abs(mp[0][1]-c.y) < 24 {
					far = false
				}
			}
			if far && (best < 0 || c.h < cs[best].h) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		c := cs[best]
		patch := [][2]int{{c.x, c.y}}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if x, y := c.x+d[0], c.y+d[1]; soft(x, y) && wet(x, y) >= 1 && len(patch) < 4 {
				patch = append(patch, [2]int{x, y})
			}
		}
		m.mires = append(m.mires, patch)
	}
	return m.mires
}

// mireAt: is this tile sinking mud?
func (m *Map) mireAt(tx, ty int) bool {
	for _, p := range m.mireSpots() {
		for _, t := range p {
			if t[0] == tx && t[1] == ty {
				return true
			}
		}
	}
	return false
}

// mirePost: where the warning post stands by a patch: on firm ground
// beside it, on the landward side.
func (m *Map) mirePost(p [][2]int) (float64, float64) {
	c := p[0]
	for _, d := range [][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}, {-1, -1}, {1, -1}} {
		x, y := c[0]+d[0]*2, c[1]+d[1]*2
		if m.Walkable(x, y) && !m.mireAt(x, y) && !m.At(x, y).IsWater() {
			return tileCenter(x, y)
		}
	}
	return tileCenter(c[0], c[1]-2)
}

// knownHazard: ground a villager knows to keep off.
func (w *World) knownHazard(a *Actor, m *Map, tx, ty int) bool {
	return a != nil && a.NPC != nil && m == w.Over && m.mireAt(tx, ty)
}

// heavyArmour: mail or plate.
func heavyArmour(a *Actor) bool {
	if a.P == nil {
		return false
	}
	b := Items[a.P.Equip[SlotBody]]
	return a.P.Equip[SlotBody] != INone && b != nil && b.Armour >= 8
}

// mireStep: each tick, for the player: sinking, struggling, floating up.
func (w *World) mireStep(a *Actor, dt float64, moving, running bool) {
	m := a.Map
	if m == nil || a.Riding != nil || a.hopDur > 0 || a.InTree != 0 {
		return
	}
	tx, ty := a.TileXY()
	in := m.mireAt(tx, ty)
	if !in {
		if a.Sink > 0 {
			a.Sink = math.Max(0, a.Sink-dt*0.8) // out onto firm ground, shaking it off
		}
		w.mireWarn(a)
		return
	}
	if a.Sink == 0 && a == w.Player {
		w.Toast("Your foot goes in to the ankle, then the knee. The mud's sucking you down. Go slowly!", 0xd0b890)
		a.P.Needs.Hygiene = math.Max(0, a.P.Needs.Hygiene-30)
	}
	rate := 0.06
	switch {
	case running:
		rate = 0.45
	case moving:
		rate = 0.16
	}
	if heavyArmour(a) {
		rate += 0.08
	}
	if moving || running {
		a.Sink = math.Min(1, a.Sink+rate*dt)
		a.St = math.Max(0, a.St-dt*10)
	} else {
		// lying back and keeping still: it gives you up, slowly
		floor := 0.0
		if heavyArmour(a) {
			floor = 0.6
		}
		if a.Sink > floor {
			a.Sink = math.Max(floor, a.Sink-dt*0.05)
		}
	}
	a.Sink = math.Max(a.Sink, 0.05)
	if a.Sink >= 0.8 && !a.stuckTold && a == w.Player {
		a.stuckTold = true
		w.Toast("You're in to the waist and stuck fast. Keep still and lean back, or call for help.", 0xffb0a0)
	}
}

// mireSpeed: how much the mud slows you.
func (a *Actor) mireSpeed() float64 {
	if a.Sink <= 0 {
		return 1
	}
	if a.Sink >= 0.8 {
		return 0
	}
	return 1 - a.Sink
}

// mireWarn: a villager who sees you about to walk into it says so.
func (w *World) mireWarn(a *Actor) {
	if a != w.Player || w.Clock-w.mireWarned < 30 {
		return
	}
	m := a.Map
	tx, ty := a.TileXY()
	fx, fy := dirVec(a.Dir)
	nx, ny := tx+int(math.Round(fx)), ty+int(math.Round(fy))
	if !m.mireAt(nx, ny) && !m.mireAt(nx+int(math.Round(fx)), ny+int(math.Round(fy))) {
		return
	}
	for _, b := range w.Actors {
		if b.NPC != nil && !b.Removed && !b.Sleeping && b.Map == m && dist(b.X, b.Y, a.X, a.Y) < 10*TS {
			b.Say(pickAmb(w, "Mind the mud there! It'll have you!", "Not that way! That's sinking mud!", "Keep off the mud by the water!"), 3)
			w.mireWarned = w.Clock
			return
		}
	}
	// nobody about: the post says it
	for _, p := range m.mireSpots() {
		if x, y := m.mirePost(p); dist(x, y, a.X, a.Y) < 5*TS {
			w.Toast("A post by the water's edge: SINKING MUD. KEEP OFF.", 0xd0c0a0)
			w.mireWarned = w.Clock
			return
		}
	}
}

// CallForHelp: the nearest villager comes and pulls you out.
func (w *World) CallForHelp(a *Actor) string {
	var best *Actor
	bd := 22.0 * TS
	for _, b := range w.Actors {
		if b.NPC == nil || b.Removed || b.Sleeping || b.KO || b.Map != a.Map || b.NPC.Dead {
			continue
		}
		if d := dist(b.X, b.Y, a.X, a.Y); d < bd {
			bd, best = d, b
		}
	}
	if best == nil {
		return "You shout, and nobody comes. Keep still and lean back: the mud lets go of you slowly."
	}
	fx, fy := w.firmBeside(a)
	helper := best
	best.NPC.Act = newAct(ActRespond, "pulling someone out of the mud", goTo(a.Map, fx, fy), useTick(AnWork, HNone, 6, nil, func(w *World, b *Actor) bool {
		if a.Sink > 0 && dist(b.X, b.Y, a.X, a.Y) < 3*TS {
			a.Sink, a.stuckTold = 0, false
			w.Teleport(a, a.Map, fx, fy)
			b.Say(pickAmb(w, "Up you come! Heave!", "Got you. Mind where you tread.", "There. Everyone does it once."), 3)
			if a == w.Player {
				w.Toast(firstName(helper.Name)+" hauls you out onto firm ground, plastered to the waist.", 0xd0e0c0)
				helper.NPC.R(a.ID).Fam += 2
			}
		}
		return true
	}))
	best.Say(pickAmb(w, "Hold on! I'm coming!", "Stay still! I'll get you!"), 2.5)
	return "You shout for help. " + firstName(best.Name) + " has heard you and is coming."
}

// HaulOut: a rope round a post or tree within reach.
func (w *World) HaulOut(a *Actor) string {
	if a.Inv.Count(IRope) == 0 {
		return ""
	}
	o := w.ropeAnchor(a)
	if o == nil {
		return ""
	}
	fx, fy := w.firmBeside(a)
	a.Sink, a.stuckTold = 0, false
	a.St = math.Max(0, a.St-25)
	w.Teleport(a, a.Map, fx, fy)
	return "You throw a loop of rope round the " + lower(objName(o)) + " and haul yourself out, hand over hand."
}

// ropeAnchor: something solid within a rope's throw.
func (w *World) ropeAnchor(a *Actor) *Object {
	for _, o := range a.Map.Objects {
		if o.Hidden || dist(o.X, o.Y, a.X, a.Y) > 3.5*TS {
			continue
		}
		if o.Kind == OTree || o.Kind == OFence || o.Kind == OGate || o.Kind == OSign || o.Kind == OLamp {
			return o
		}
	}
	return nil
}

// firmBeside: the nearest firm, dry ground.
func (w *World) firmBeside(a *Actor) (float64, float64) {
	m := a.Map
	tx, ty := a.TileXY()
	for r := 1; r < 6; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				x, y := tx+dx, ty+dy
				if m.Walkable(x, y) && !m.mireAt(x, y) && !m.At(x, y).IsWater() {
					return tileCenter(x, y)
				}
			}
		}
	}
	return a.X, a.Y
}

// mudSpeed: after heavy rain the paths and fields are mud.
func (w *World) mudSpeed(a *Actor) float64 {
	if a.Map == nil || a.Map.Indoor || a.Riding != nil {
		return 1
	}
	if wet := w.puddleWet(); wet > 0.5 {
		switch a.Map.At(a.TileXY()) {
		case TDirt, TFarm:
			return 1 - 0.25*(wet-0.5)*2
		}
	}
	return 1
}

// drawMires3D: the patches (dark, wet, a bubble now and then) and their
// posts.
func (g *Game) drawMires3D(s *scene3, m *Map) {
	r := s.r
	for _, p := range m.mireSpots() {
		for _, t := range p {
			x, y := tileCenter(t[0], t[1])
			gy := m.GroundY(x, y) + 0.3
			cx, cy, d := s.cam.Project(x, gy, y)
			ex, _, _ := s.cam.Project(x+TS*0.62, gy, y)
			_, ey, _ := s.cam.Project(x, gy, y+TS*0.5)
			rx, ry := math.Abs(ex-cx), math.Abs(ey-cy)
			pn, ix, iy := r.PenAt(cx, cy) // art pixels, at the patch's true place
			if ix < -20 || iy < -20 || ix > r.LW+20 || iy > r.LH+20 {
				continue
			}
			if ix >= 0 && iy >= 0 && ix < r.LW && iy < r.LH && pn.Behind(ix, iy, float32(1/d), 1.04) {
				continue
			}
			for yy := -int(ry); yy <= int(ry); yy++ {
				for xx := -int(rx); xx <= int(rx); xx++ {
					f := float64(xx*xx)/(rx*rx+0.01) + float64(yy*yy)/(ry*ry+0.01)
					if f > 1 {
						continue
					}
					c := e.Hex(0x4a3a24)
					if f > 0.7 {
						c = e.Hex(0x5a4a30)
					}
					if e.Hash2(t[0]*31+xx, t[1]*17+yy, 7)%23 == 0 {
						c = e.Hex(0x7a6a50) // a wet gleam
					}
					pn.Set(ix+xx, iy+yy, c)
				}
			}
			// a bubble, now and then
			if bt := math.Mod(g.Time*0.6+float64(t[0]*7+t[1]*3)*0.37, 3); bt < 0.4 {
				bx := ix + int(e.Hash2(t[0], t[1], 3)%uint32(max(1, int(rx))))
				pn.Set(bx, iy-1, e.Hex(0x8a7a60))
				pn.Set(bx+1, iy-1, e.Hex(0x8a7a60))
			}
		}
		// the post
		px, py := m.mirePost(p)
		g.sprite3(s, m, mirePostArt(), px, py, 0, 6, 26, e.SpriteOpt{})
	}
}

func mirePostArt() *Img {
	return cachedTex("mirepost", func() *Img {
		m := e.NewImage(13, 27)
		m.FillRect(5, 8, 3, 19, e.Hex(0x6a4a2a))
		m.FillRect(0, 1, 13, 8, e.Hex(0x9a7a4a))
		m.HLine(2, 10, 3, e.Hex(0x3a2a1a))
		m.HLine(2, 8, 5, e.Hex(0x3a2a1a))
		m.Set(6, 0, e.Hex(0x6a4a2a))
		m.Outline(cOutline)
		return m
	})
}
