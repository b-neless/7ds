package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The Summer Archery (LIFE §52). Six arrows each from the line in the
// Warden Post yard at a straw butt ten paces off. Every arrow really
// flies, and is scored where it really strikes: ten for the middle, then
// eight, six, four and two for the rings out, nothing for a miss. You
// shoot your own six with your own bow (a bow and arrows are lent at the
// line if you've none), villagers theirs with the steadiness their life
// has given them: the Wardens drill with bows, foresters hunt with them.
// Arrows loosed at the butt in the contest fly over the heads of anyone
// in the way, as the marshal sees to it the lane is clear.

const (
	archeryShots = 6
	buttRadius   = 15.0 // px from the middle that still strikes straw
)

func init() {
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "archery", Name: "the Summer Archery", What: "the archery", Kind: "archery contest", Judged: "archery", Season: 1, Day: 12, Hour: 10, Fee: 2, Max: 8, MaxGold: 15,
			Venue: "butts", Where: "the Warden Post yard, at the butts",
			Rules:    "Six arrows each from the line at a straw butt ten paces off: ten for the middle, then eight, six, four and two for the rings out, nothing for a miss. A bow and six arrows are lent at the line if you've none. Loose only when you're called, and only at the butt.",
			Eligible: "Anyone sixteen or older.",
			orgRole:  RoleWarden,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BStore)
				if b != nil && b.Stock[IArrow] >= 12 {
					return IArrow, 12, b
				}
				return INone, 0, b
			}})
}

// buttSpot and lineSpot: the butt and the shooting line, in the yard.
func buttSpot() (float64, float64) { return tileCenter(93, 46) }
func lineSpot() (float64, float64) { return tileCenter(83, 46) }

// butt: the straw butt, while the archery's set up.
func (w *World) butt() *Object {
	if w.tring == nil || w.tring.key != "archery" {
		return nil
	}
	return w.tring.ring
}

// buttUp: the butt set up in the yard.
func (w *World) buttUp(r *tourneyRing) {
	x, y := buttSpot()
	o := w.put(w.Over, OProp, int(x)/TS, int(y)/TS, 0, 0, buttArt())
	o.Name = "Archery butt"
	r.ring = o
}

// buttArt: a straw boss on a trestle, the rings painted on its face.
func buttArt() *Art {
	m := e.NewImage(30, 36)
	wood := e.Hex(0x7a5a36)
	m.ThickLine(6, 35, 10, 22, 2, wood)
	m.ThickLine(24, 35, 20, 22, 2, wood)
	m.FillEllipse(2, 2, 26, 24, e.Hex(0xc8a85a)) // straw
	for i, c := range []uint32{0xe8e0d0, 0x3a6ab8, 0xc83a32, 0xe8c040} {
		r := 11 - i*3
		m.FillEllipse(15-r, 14-r, 2*r, 2*r, e.Hex(c))
	}
	m.Set(15, 14, e.Hex(0x1a1a1a))
	return single(m, 15, 34)
}

// ringScore: what an arrow scores by how far from the middle it struck.
func ringScore(d float64) int {
	switch {
	case d < 3:
		return 10
	case d < 6:
		return 8
	case d < 9:
		return 6
	case d < 12:
		return 4
	case d < buttRadius:
		return 2
	}
	return 0
}

// arrowAtButt: an arrow reaching the butt sticks in it and scores (in the
// contest, for whoever's shooting).
func (w *World) arrowAtButt(ar *Arrow) bool {
	b := w.butt()
	if b == nil || ar.Map != b.Map {
		return false
	}
	d := dist(ar.X, ar.Y, b.X, b.Y-14)
	if d >= buttRadius {
		return false
	}
	pts := ringScore(d)
	w.Emit(ar.Map, PDebris, ar.X, ar.Y, 2, 3, 0xd8c070)
	w.Sound("hit", nil)
	if t := w.tourneyToday(); t != nil && t.Key == "archery" && ar.Contest {
		if m := t.match(); m != nil && m.A == ar.By.ID {
			t.Pts += float64(pts)
			if ar.By == w.Player {
				w.Float(b.Map, b.X, b.Y-40, fmt.Sprintf("%d", pts), 0xffe060)
			}
		}
	}
	return true
}

// contestArrowsFlying: arrows of the contest still in the air.
func (w *World) contestArrowsFlying() bool {
	for _, ar := range w.Arrows {
		if ar.Contest {
			return true
		}
	}
	return false
}

// archerySkill: how steady someone is with a bow (0..1), from their life.
func archerySkill(t *Tourney, a *Actor) float64 {
	n := a.NPC
	s := 0.3
	switch n.Role {
	case RoleWarden:
		s = 0.72
	case RoleWoodcutter:
		s = 0.58
	case RoleFarmer, RoleFisher:
		s = 0.42
	}
	s += 0.12*n.Tr.Brave + 0.1*(hash01(fmt.Sprintf("bow%d:%d", t.Day, a.ID))-0.5)
	if n.Age > 65 {
		s -= 0.15
	}
	return math.Max(0.05, math.Min(0.95, s))
}

// npcLoose: a villager's arrow at the butt, aimed as steadily as they can.
func (w *World) npcLoose(t *Tourney, a *Actor, shot int) {
	bx, by := buttSpot()
	by -= 14
	sigma := 3 + (1-archerySkill(t, a))*22
	dy := (hash01(fmt.Sprintf("aim%d:%d:%d", t.Day, a.ID, shot))*2 - 1) * sigma
	sx, sy := a.X+12, a.Y-14
	ax, ay := bx-sx, by+dy-sy
	l := math.Hypot(ax, ay)
	ar := &Arrow{Map: a.Map, X: sx, Y: sy, VX: ax / l * 440, VY: ay / l * 440, Left: l + 60, By: a, Contest: true}
	w.Arrows = append(w.Arrows, ar)
	a.FaceToward(bx, by)
	a.PlayAnim(AnAttack, HStaff, 0.3)
	w.Sound("whoosh", a)
	t.Shots++
}

// planShoot: a villager's six at the butt.
func (w *World) planShoot(t *Tourney, a *Actor) *Activity {
	shot := 0
	act := newAct(ActFestival, "shooting at the butt", useTick(AnIdle, HStaff, 8, func(w *World, a *Actor, dm float64) {
		if shot < archeryShots && w.Clock-t.FightAt >= float64(shot)*1.0+0.5 {
			w.npcLoose(t, a, shot)
			shot++
		}
	}, nil))
	act.Interruptible = false
	act.Until = w.Clock + 10
	return act
}

// lendBow: a bow and six arrows lent at the line, if you've none.
func (w *World) lendBow(t *Tourney, p *Actor) {
	if p.Inv.Count(IBow) == 0 && p.Inv.Count(ICrossbow) == 0 && p.P.Weapon != IBow && p.P.Weapon != ICrossbow {
		p.Inv.Add(IBow, 1)
		t.LentBow = true
		w.Toast("The marshal lends you a bow for your turn.", 0xe0d0a0)
	}
	if p.Inv.Count(IArrow) < archeryShots {
		need := archeryShots - p.Inv.Count(IArrow)
		p.Inv.Add(IArrow, need)
		t.LentArrows = need
	}
}

// returnBow: the lent bow back, and any of the lent arrows not loosed.
func (w *World) returnBow(t *Tourney, p *Actor) {
	if t.LentBow {
		if p.P.Weapon == IBow && p.Inv.Count(IBow) <= 1 {
			p.P.Weapon = INone
		}
		p.Inv.Take(IBow, 1)
		t.LentBow = false
	}
	if t.LentArrows > 0 {
		p.Inv.Take(IArrow, min(t.LentArrows, p.Inv.Count(IArrow)))
		t.LentArrows = 0
	}
}

// archeryTurn: during a turn at the butts, how the turn goes on; true if
// this handled it.
func (w *World) archeryTurn(t *Tourney, m *TMatch, a *Actor) bool {
	if t.def().Judged != "archery" {
		return false
	}
	if t.Shots >= archeryShots && !w.contestArrowsFlying() {
		score := t.Pts / float64(archeryShots*10) * 100
		what := fmt.Sprintf("%d from six arrows", int(t.Pts))
		if a == w.Player {
			w.returnBow(t, a)
		}
		t.Shots, t.Pts = 0, 0
		w.markEntry(t, m, a, score, what)
		if org := w.tOrg(t); org != nil && org != a {
			org.Say(fmt.Sprintf("%s: %s.", firstName(a.Name), what), 4)
		}
		return true
	}
	return false
}
