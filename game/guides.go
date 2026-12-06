package game

import (
	"fmt"
	"math"
	"sort"
)

// Guides (LIFE §81). Someone who knows the valley's out-of-the-way places
// (a Warden, the woodcutter, a fisher, the farmer) will walk you to one for
// a few coins: the old watchtower, the mine's mouth, the barrows, the
// woodcutter's cabin, the farm, the chapel. They lead on foot, wait for you
// if you fall behind, and are paid when you're there together. The place is
// yours to remember afterwards.

// guideSpot: a place someone might lead you to.
type guideSpot struct {
	Name string
	X, Y float64
}

// guideSpots: the valley's places worth a guide, as they really stand.
func (w *World) guideSpots() []guideSpot {
	var out []guideSpot
	for _, o := range w.Over.Objects {
		if o.Kind == ORuin && !o.Hidden {
			out = append(out, guideSpot{"the old watchtower", o.X, o.Y + 2*TS})
			break
		}
	}
	for _, pt := range w.Over.Portals {
		if pt.To == nil {
			continue
		}
		name := ""
		switch pt.To.ID {
		case "mine":
			name = "the mine's mouth"
		case "barrows":
			name = "the barrows"
		}
		if name != "" {
			x, y := tileCenter(pt.TX, pt.TY+1)
			out = append(out, guideSpot{name, x, y})
		}
	}
	for _, k := range []struct {
		kind BKind
		name string
	}{{BCabin, "the woodcutter's cabin"}, {BFarmhouse, "the farm"}, {BChapel, "the chapel"}} {
		if b := w.BuildingByKind(k.kind); b != nil && b.Map == w.Over && len(b.Doors) > 0 {
			dx, dy := b.DoorTile(0)
			x, y := tileCenter(dx, dy+1)
			out = append(out, guideSpot{k.name, x, y})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// canGuide: whether this villager would lead you anywhere.
func (w *World) canGuide(npc *Actor) bool {
	n := npc.NPC
	if n == nil || isChild(npc) || n.Act != nil && n.Act.Kind == ActWork && n.Role != RoleWarden {
		return false
	}
	switch n.Role {
	case RoleWarden, RoleWoodcutter, RoleFisher, RoleFarmer:
		return true
	}
	return false
}

// guideFee: what they'd ask.
func (w *World) guideFee(npc *Actor, to guideSpot) int {
	p := w.Player
	d := dist(p.X, p.Y, to.X, to.Y) / TS
	fee := 3 + int(d/12)
	if r := npc.NPC.R(p.ID); r.Aff >= 50 {
		fee = 0 // for a friend
	}
	return fee
}

// HireGuide: they set off for the place; you follow.
func (w *World) HireGuide(npc *Actor, to guideSpot) string {
	p := w.Player
	if !w.canGuide(npc) {
		return firstName(npc.Name) + " can't take you anywhere just now."
	}
	if p.Map != w.Over {
		return "\"Let's get outside first.\""
	}
	fee := w.guideFee(npc, to)
	if p.Coins < fee {
		return fmt.Sprintf("\"It's %d for my time. Come back when you have it.\"", fee)
	}
	n := npc.NPC
	act := newAct(ActVisit, "guiding you to "+to.Name, w.guideSteps(npc, to, fee)...)
	act.Interruptible = false
	act.Until = w.Clock + 240
	w.SetActivity(npc, act)
	n.R(p.ID).Fam = math.Min(100, n.R(p.ID).Fam+3)
	if fee == 0 {
		return fmt.Sprintf("\"%s? Come on, then. Keep up.\"", capFirst(to.Name))
	}
	return fmt.Sprintf("\"%s? %d coins when we're there. Keep up.\"", capFirst(to.Name), fee)
}

// guideSteps: lead in stretches, waiting whenever you fall behind.
func (w *World) guideSteps(npc *Actor, to guideSpot, fee int) []*Step {
	var steps []*Step
	sx, sy := npc.X, npc.Y
	legs := max(1, int(dist(sx, sy, to.X, to.Y)/(10*TS)))
	for i := 1; i <= legs; i++ {
		f := float64(i) / float64(legs)
		x, y := sx+(to.X-sx)*f, sy+(to.Y-sy)*f
		if i < legs {
			// the nearest walkable tile to a point along the way
			tx, ty := int(x)/TS, int(y)/TS
			for r := 0; r < 6 && !w.Over.Walkable(tx, ty); r++ {
				tx++
			}
			x, y = tileCenter(tx, ty)
		}
		steps = append(steps, goTo(w.Over, x, y))
		steps = append(steps, useTick(AnIdle, HNone, 6, func(w *World, a *Actor, dm float64) {
			p := w.Player
			a.FaceToward(p.X, p.Y)
			if dist(p.X, p.Y, a.X, a.Y) > 5*TS {
				if act := a.NPC.Act; act != nil {
					act.T = 0 // wait for you
				}
				if a.BubbleT <= 0 && w.amb().Chance(dm*0.05) {
					a.Say(pickAmb(w, "This way!", "Keep up!", "Over here."), 2)
				}
			}
		}, nil))
	}
	steps = append(steps, use(AnWave, HNone, 1, func(w *World, a *Actor) bool {
		p := w.Player
		if dist(p.X, p.Y, a.X, a.Y) > 6*TS {
			return false // you never came
		}
		paid := min(fee, p.Coins)
		p.Coins -= paid
		a.Coins += paid
		p.P.Codex["place:"+capFirst(to.Name)] = true
		a.Say(pickAmb(w, "Here we are: "+to.Name+".", "There it is. Mind how you go.", "That's it. You'll find your own way back?"), 3)
		a.NPC.Remember(w, MemHelped, p.ID, 0.3, "showed them the way to "+to.Name)
		return true
	}))
	return steps
}

// GuideMenu: where to be taken.
type GuideMenu struct {
	NPC   *Actor
	l     list
	spots []guideSpot
}

func (m *GuideMenu) Name() string { return "guide" }

func (m *GuideMenu) Update(g *Game) bool {
	w := g.W
	m.spots = w.guideSpots()
	m.l.items = m.l.items[:0]
	for _, s := range m.spots {
		fee := w.guideFee(m.NPC, s)
		if fee == 0 {
			m.l.items = append(m.l.items, capFirst(s.Name)+" (for a friend, nothing)")
		} else {
			m.l.items = append(m.l.items, fmt.Sprintf("%s (%d coins)", capFirst(s.Name), fee))
		}
	}
	m.l.items = append(m.l.items, "Never mind")
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = ScreenW/2-110, 120, 220, 14, 10
	c := m.l.update(g)
	if c == -2 || c == len(m.spots) {
		return true
	}
	if c >= 0 {
		w.Toast(firstName(m.NPC.Name)+": "+w.HireGuide(m.NPC, m.spots[c]), 0xe0e0d0)
		return true
	}
	return false
}

func (m *GuideMenu) Draw(g *Game, fb *Img) {
	panel(fb, ScreenW/2-120, 96, 240, 30+min(len(m.l.items), 10)*14)
	fb.Text(ScreenW/2-110, 104, "Have "+firstName(m.NPC.Name)+" show you the way to:", uiSel, 1)
	m.l.draw(fb, uiInk)
}
