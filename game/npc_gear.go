package game

import (
	"math"
	"sort"
)

// What villagers wear and carry, as things (LIFE §31–32). A villager's
// cap, hood, helm, circlet, jerkin, mail, cloak and shield, and a Warden's
// spear, are real items in their keeping, not just how they're drawn. They
// give the armour they give you. When someone dies they lie with what they
// wore, and taking it is taking it: from their pack or from their back,
// one item moves, never copied, with the same consequences as anything
// else taken from the dead. Read from how they look the first time it's
// asked (so villagers from older saves have theirs too).

// gearFromLook: what someone's look says they wear.
func gearFromLook(a *Actor) map[EquipSlot]ItemID {
	g := map[EquipSlot]ItemID{}
	if a.Sheet == nil {
		return g
	}
	l := a.Sheet.Look
	switch l.Hat {
	case HatCap:
		g[SlotHead] = ILeatherCap
	case HatHelm:
		g[SlotHead] = IIronHelm
	case HatHood:
		g[SlotHead] = IHoodItem
	case HatCirclet:
		g[SlotHead] = ICirclet
	}
	switch l.Top {
	case TopJerkin:
		g[SlotBody] = ILeatherJerkin
	case TopArmor:
		g[SlotBody] = IChainShirt
	}
	if l.Cape {
		g[SlotCloak] = ITravelCloak
		if a.NPC != nil && a.NPC.Role == RoleWarden {
			g[SlotCloak] = IWardenCloak
		}
	}
	if l.Shield {
		g[SlotOff] = IWoodShield
		if l.ShieldC == 0x8a93a0 {
			g[SlotOff] = IIronShield
		}
	}
	return g
}

// gearOf: what a villager wears and carries on them.
func (w *World) gearOf(a *Actor) map[EquipSlot]ItemID {
	n := a.NPC
	if n == nil {
		return nil
	}
	if n.Worn == nil {
		n.Worn = gearFromLook(a)
		if n.Role == RoleWarden && n.Weapon == INone {
			n.Weapon = ISpear
		}
	}
	return n.Worn
}

// npcArmour: the protection of what they wear (as yours protects you).
func (w *World) npcArmour(a *Actor) float64 {
	v := 0.0
	for _, id := range w.gearOf(a) {
		if it := Items[id]; it != nil {
			v += it.Armour
		}
	}
	return v
}

// stripGear: everything worn or carried, off them (onto their remains).
func (w *World) stripGear(a *Actor) map[ItemID]int {
	out := map[ItemID]int{}
	n := a.NPC
	if n == nil {
		return out
	}
	gear := w.gearOf(a)
	var slots []int
	for s := range gear {
		slots = append(slots, int(s))
	}
	sort.Ints(slots)
	for _, s := range slots {
		if id := gear[EquipSlot(s)]; id != INone {
			out[id]++
		}
	}
	if n.Weapon != INone {
		out[n.Weapon]++
		n.Weapon = INone
	}
	n.Worn = map[EquipSlot]ItemID{}
	return out
}

// damageAfterArmour: a villager's armour takes some of a blow, up to the
// same limit as yours.
func (w *World) damageAfterArmour(t *Actor, dmg float64) float64 {
	if t.NPC == nil || t.P != nil {
		return dmg
	}
	return dmg * (1 - math.Min(0.6, w.npcArmour(t)/100))
}
