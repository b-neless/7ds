package game

import (
	"fmt"
	"math"
	"sort"
)

// Buildings weather (LIFE §175). Every building in the valley wears a
// little each day, more in rain, storms, snow and a hard winter, less when
// it's lived in and its fire kept. Past a third worn it wants mending; past
// half the roof lets in the rain (muddy floors, poorer comfort for those
// inside); badly worn it's draughty and holds less warmth. Owners mend
// their own: they buy timber from the woodcutter's stock with their own
// coin and spend an hour or so at it. You can mend your own home (or do a
// friend a kindness) with a hammer and timber. Nothing mends itself.

// upkeepDay: a day's weather on every building.
func (w *World) upkeepDay() {
	wt := w.Weather
	for _, b := range w.Buildings {
		if b.Map == nil {
			continue
		}
		d := 0.0006
		switch {
		case wt.Kind == WStorm:
			d += 0.004
		case wt.Raining():
			d += 0.0008
		}
		if wt.Snow > 0.3 {
			d += 0.0006
		}
		if w.hardWinter() {
			d += 0.001
		}
		if len(b.Residents) > 0 || b.HearthLit {
			d *= 0.6 // lived in and kept warm
		}
		b.Wear = math.Min(1, b.Wear+d)
		// a leaking roof lets the weather in
		if b.Wear > 0.5 && wt.Raining() {
			b.Dirt = math.Min(1, b.Dirt+0.05)
		}
	}
	w.ownersMendDay()
}

// leaky: the roof lets in the rain.
func (b *Building) leaky() bool { return b.Wear > 0.5 }

// draughtLoss: warmth lost to a building's state (0 sound .. 3 falling apart).
func (b *Building) draughtLoss() float64 {
	if b == nil || b.Wear < 0.7 {
		return 0
	}
	return (b.Wear - 0.7) * 10
}

// mendTimber: timber a mending of this much wear takes.
func mendTimber(wear float64) int { return max(1, int(math.Ceil(wear*4))) }

// ownersMendDay: an owner with a worn place sets about mending it, buying
// the timber from the woodcutter's crate if they've none of their own.
func (w *World) ownersMendDay() {
	crate := w.objNamedKind(w.Over, OCrate, 34, 15) // the woodcutter's
	var cutter *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWoodcutter && !a.NPC.Dead && !a.Removed {
			cutter = a
		}
	}
	var worn []*Building
	for _, b := range w.Buildings {
		if b.Wear >= 0.35 && w.mender(b) != nil {
			worn = append(worn, b)
		}
	}
	sort.Slice(worn, func(i, j int) bool { return worn[i].ID < worn[j].ID })
	for _, b := range worn {
		a := w.mender(b)
		if a.NPC.MendFor == b.ID || !w.amb().Chance(0.4) {
			continue
		}
		need := mendTimber(b.Wear)
		have := a.Inv.Count(IWood)
		if have < need && crate != nil && cutter != nil {
			buy := need - have
			price := buy * max(1, Items[IWood].Price)
			if crate.Items[IWood] < buy || a.Coins < price && a != cutter {
				continue // no timber to be had, or no money: it waits
			}
			crate.Items[IWood] -= buy
			if a != cutter {
				a.Coins -= price
				cutter.Coins += price
			}
			a.Inv.Add(IWood, buy)
		}
		if a.Inv.Count(IWood) >= need {
			a.NPC.MendFor = b.ID // they'll see to it when they've a free hour
		}
	}
}

// mender: who sees to a building: its owner, or the eldest grown-up who
// lives there.
func (w *World) mender(b *Building) *Actor {
	if o := b.Owner; o != nil && o.NPC != nil && !o.NPC.Dead && !o.Removed {
		return o
	}
	var best *Actor
	for _, r := range b.Residents {
		if r.NPC != nil && !r.NPC.Dead && !r.Removed && !isChild(r) && (best == nil || r.NPC.Born < best.NPC.Born) {
			best = r
		}
	}
	return best
}

// planMend: an hour or two at the roof and the shutters.
func (w *World) planMend(a *Actor) *Activity {
	n := a.NPC
	var b *Building
	for _, x := range w.Buildings {
		if x.ID == n.MendFor {
			b = x
		}
	}
	if b == nil || b.Map == nil {
		n.MendFor = 0
		return nil
	}
	x, y := b.Center()
	if len(b.Doors) > 0 {
		dx, dy := b.DoorTile(0)
		x, y = tileCenter(dx, dy+1)
	}
	return newAct(ActWork, "mending "+b.Name, goTo(b.Map, x, y), useTick(AnWork, HHammer, 90, func(w *World, a *Actor, dm float64) {
		if w.amb().Chance(dm * 0.1) {
			w.Sound("hammer", a)
		}
	}, func(w *World, a *Actor) bool {
		w.mendBuilding(a, b)
		n.MendFor = 0
		return true
	}))
}

// mendBuilding: timber into the building's fabric.
func (w *World) mendBuilding(a *Actor, b *Building) int {
	need := mendTimber(b.Wear)
	used := min(need, a.Inv.Count(IWood))
	if used <= 0 {
		return 0
	}
	a.Inv.Take(IWood, used)
	b.Wear = math.Max(0, b.Wear-0.25*float64(used))
	return used
}

// wornHere: a building needing mending, where you stand or just outside.
func (w *World) wornHere(a *Actor) *Building {
	b := w.BuildingAt(a.Map, a.X, a.Y)
	if b == nil {
		for _, x := range w.Buildings {
			if x.Map == a.Map {
				cx, cy := x.Center()
				if dist(cx, cy, a.X, a.Y) < float64(max(x.W, x.H))*TS {
					b = x
				}
			}
		}
	}
	if b == nil || b.Wear < 0.1 {
		return nil
	}
	return b
}

// MendHere: you, with a hammer and timber, at a worn building.
func (w *World) MendHere(a *Actor) string {
	b := w.wornHere(a)
	if b == nil {
		return "There's nothing here to mend."
	}
	if a.Inv.Count(IWood) == 0 {
		return fmt.Sprintf("You'd need timber: %d for what's wrong with %s.", mendTimber(b.Wear), b.Name)
	}
	used := w.mendBuilding(a, b)
	a.PlayAnim(AnWork, HHammer, 2)
	w.Sound("hammer", a)
	if b.Owner != nil && b.Owner.NPC != nil && b.Owner != a {
		r := b.Owner.NPC.R(a.ID)
		r.Aff = math.Min(100, r.Aff+3*float64(used))
		b.Owner.NPC.Remember(w, MemHelped, a.ID, 0.6, "mended "+b.Name+" for nothing")
	}
	if b.Wear > 0.1 {
		return fmt.Sprintf("You put %d timber into %s. It wants more yet.", used, b.Name)
	}
	return fmt.Sprintf("You put %d timber into %s. It's sound again.", used, b.Name)
}

// wearWords: how a building looks, for describing it.
func (b *Building) wearWords() string {
	switch {
	case b.Wear > 0.8:
		return "falling into disrepair"
	case b.Wear > 0.5:
		return "the roof lets in the rain"
	case b.Wear > 0.35:
		return "weathered, wanting mending"
	}
	return ""
}
