package game

import (
	"fmt"
	"math"
)

// Jumping (Y). A jump the way you're facing: a standing jump carries you
// a yard or so, a running jump twice that. What you can clear is what's
// low: wattle hurdles, post-and-rail, garden paling, the village fences, a
// dry-stone wall, a field gate, a trough or a hutch, a stump, a narrow
// stream or ditch. Not a palisade, a plank fence or an iron railing, not a
// building, a tree or a boulder. You can't jump up onto a crag, but you can
// jump off one, and a long drop hurts (a bad one can hurt a leg). On ice
// you may land on your back.
//
// How far you get is down to you: how fresh you are, what you're wearing,
// a hurt leg (no running jump at all on a bad one), your people (Wildkin
// and Sylphs jump far, Stoneborn don't), and practice (athletics grows
// with every jump). A Gale-born can put a gust under it, for a little
// mana. Nobody jumps a river.

// solidAt: the solid things standing on a tile.
func solidAt(m *Map, tx, ty int) []*Object {
	var out []*Object
	for _, o := range m.Objects {
		if !o.Solid() {
			continue
		}
		if tx >= o.TX && tx < o.TX+o.TW && ty >= o.TY && ty < o.TY+max(o.TH, 1) {
			out = append(out, o)
		}
	}
	return out
}

// lowEnough: something a person can jump over.
func lowEnough(o *Object) bool {
	switch o.Kind {
	case OFence:
		return fenceKindOf(o.Var).DeerJump >= 0.15
	case OGate, OTrough, OHutch, OLiveTrap, OStump, OFeedBin, OBirdBath, OFishTrap, OWoodpile, OCrop:
		return true
	}
	return false
}

// jumpReach: how far you'd jump, in tiles, and why not if you can't.
func (w *World) jumpReach(a *Actor, running bool) (float64, string) {
	p := a.P
	switch {
	case a.Riding != nil:
		return 0, "Not from the saddle."
	case a.CarryingActor != nil || a.Hauling != nil || a.Pushing != nil:
		return 0, "Not with your arms full. Put it down first."
	case a.InBoat != nil:
		return 0, "Not in a boat."
	case a.Swimming:
		return 0, "You can't jump while you're swimming."
	case a.Seat != nil || a.Sleeping || a.KO:
		return 0, ""
	case a.St < 6:
		return 0, "You're too winded to jump."
	}
	d := 2.4 // tiles: a standing jump, a bit over a yard
	if running {
		d += 2.0
	}
	if p != nil {
		if p.Injury.Leg > 0 {
			if p.Injury.Leg > 12 {
				return 0, "Not on that leg."
			}
			d = 1.6 // a hop, no run-up worth the name
		}
		switch p.Race {
		case Wildkin:
			d *= 1.2
		case Sylph:
			d *= 1.15
		case Stoneborn:
			d *= 0.85
		}
		d *= 1 + math.Min(0.3, p.Skill("athletics")/200)
		// strength puts spring in the legs, and the years take it out
		d *= 0.9 + math.Min(0.25, p.Vigor/200)
		if age := w.AgeOf(a); age > 45 {
			d *= math.Max(0.6, 1-(age-45)*0.012)
		} else if age > 0 && age < 12 {
			d *= 0.7 // short legs
		}
		if b := Items[p.Equip[SlotBody]]; p.Equip[SlotBody] != INone && b != nil {
			d *= 1 - math.Min(0.3, b.Armour/40) // mail weighs you down
		}
		if wp := Items[baseItem(p.Weapon)]; p.Weapon != INone && wp != nil && wp.Weapon != nil {
			switch wp.Weapon.Style {
			case "Greatsword", "War hammer", "Crossbow":
				d *= 0.9 // and a heavy weapon in your hands
			}
		}
	}
	if a.Big {
		d *= 1.15
	}
	if a.St < 30 {
		d *= 0.85
	}
	return d, ""
}

// Jump: a jump from where you stand, the way you're facing.
func (w *World) Jump(a *Actor, running bool) string {
	if carryingLittle(a) {
		return "Not with someone in your arms."
	}
	if a.hopDur > 0 || a.InTree != 0 {
		return ""
	}
	reach, why := w.jumpReach(a, running)
	if reach <= 0 {
		return why
	}
	m := a.Map
	gust := false
	if a.P != nil && a.P.Aff == AffGale && a.MP >= 8 && !m.Indoor {
		reach *= 1.35
		gust = true
	}
	fx, fy := dirVec(a.Dir)
	hs := m.GroundY(a.X, a.Y)
	// where you'd land: as far as you can, short of something you can't
	// land on
	land := -1.0
	var lx, ly float64
	for d := reach * TS; d >= 0.55*TS; d -= 4 {
		x, y := a.X+fx*d, a.Y+fy*d
		tx, ty := int(math.Floor(x/TS)), int(math.Floor(y/TS))
		if !w.canEnter(a, m, tx, ty) || m.BldAt(tx, ty) >= 0 {
			continue
		}
		land, lx, ly = d, x, y
		break
	}
	if land < 0 {
		return "There's nowhere to land."
	}
	// on the way: only low things, a little water, or the edge of a drop
	water := 0.0
	cleared := ""
	for s := 6.0; s < land; s += 6 {
		x, y := a.X+fx*s, a.Y+fy*s
		tx, ty := int(math.Floor(x/TS)), int(math.Floor(y/TS))
		if w.canEnter(a, m, tx, ty) {
			continue
		}
		t := m.At(tx, ty)
		switch {
		case t.IsWater():
			water += 6
		case t == TCliff:
			if m.GroundY(lx, ly) > hs-20 {
				return "That's too high to jump up."
			}
		default:
			if m.BldAt(tx, ty) >= 0 {
				return "You can't jump that."
			}
			for _, o := range solidAt(m, tx, ty) {
				if !lowEnough(o) {
					return fmt.Sprintf("You'd never clear the %s.", lower(objName(o)))
				}
				cleared = lower(objName(o))
			}
		}
	}
	if water > 3.2*TS {
		return "Too wide to jump. You'd have to swim it."
	}
	hl := m.GroundY(lx, ly)
	if hl > hs+14 {
		return "That's too high to jump up."
	}
	cost := 6.0
	if running {
		cost = 10
	}
	a.St = math.Max(0, a.St-cost)
	if gust {
		a.MP -= 8
		w.EmitAmb(m, PSmoke, a.X, a.Y-4, 0, 4, 0)
	}
	w.startHop(a, lx, ly, 0.3+0.1*land/TS)
	a.jumpDrop = hs - hl
	if a.P != nil {
		a.P.GrowSkill("athletics", 1)
	}
	switch {
	case gust:
		return "A gust lifts you and you sail across."
	case cleared != "":
		return "Over the " + cleared + "."
	case water > 0:
		return "You clear the water."
	}
	return ""
}

// landJump: down again. A long drop hurts; ice can take your feet away.
func (w *World) landJump(a *Actor) {
	drop := a.jumpDrop
	a.jumpDrop = 0
	w.landFrom(a, drop)
}

// landFrom: landing after a drop of so far (world units; a man is about
// 128 tall).
func (w *World) landFrom(a *Actor, drop float64) {
	m := a.Map
	if t := m.At(a.TileXY()); t == TIce && w.Rng.Chance(0.3) {
		a.Cb.Stun = math.Max(a.Cb.Stun, 0.8)
		if a == w.Player {
			w.Toast("Your feet go from under you on the ice.", 0xd0e0f0)
		}
	}
	if drop <= 48 {
		return
	}
	if a.hasFx("featherstep") || a.hasFx("skywalk") {
		w.Emit(m, PDust, a.X, a.Y, 2, 6, 0xe0f0e8) // the wind sets you down (threads.go)
		return
	}
	dmg := (drop - 48) * 0.18
	if w.Survival == 0 || w.Admin.On(CheatGod) {
		dmg = 0
	}
	a.HP = math.Max(1, a.HP-dmg)
	if dmg > 0 {
		w.Float(m, a.X, a.Y-36, itoa(int(math.Ceil(dmg))), 0xff6060)
	}
	msg := "You land hard."
	if drop > 140 && a.P != nil && w.Survival > 0 && w.Rng.Chance(math.Min(0.7, (drop-140)/200+0.25)) {
		a.P.Injury.Leg += 8 + (drop-140)/10
		msg = "You land badly and something goes in your leg. (slower)"
	}
	if a == w.Player {
		w.Toast(msg, 0xffb0a0)
	}
}

// objName: what an object's called.
func objName(o *Object) string {
	if o.Kind == OFence {
		return fenceKindOf(o.Var).Name
	}
	return o.Label()
}
