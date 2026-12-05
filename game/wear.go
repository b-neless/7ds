package game

import (
	"fmt"
	"math"
)

// Wear and mending. Every blade, axe and pick you swing at something wears
// a little; past the halfway mark it starts to bite less, and a worn-out
// tool does barely half its work. The smith mends anything for a price that
// follows how far gone it is, and the coin goes through the forge's books.

const wearPerHit = 0.004 // ~250 solid hits from new to worn out

func (p *PlayerData) wearOf(id ItemID) float64 {
	if p == nil || p.Wear == nil {
		return 0
	}
	return p.Wear[id]
}

// wearHit wears the tool in hand a little.
func (w *World) wearHit(a *Actor, heavy bool) {
	p := a.P
	if p == nil || p.Weapon == INone || Items[p.Weapon] == nil || Items[p.Weapon].Weapon == nil {
		return
	}
	if p.Wear == nil {
		p.Wear = map[ItemID]float64{}
	}
	before := p.Wear[p.Weapon]
	d := wearPerHit * toolWear(p.Weapon)
	if heavy {
		d *= 2
	}
	p.Wear[p.Weapon] = math.Min(1, before+d)
	name := Items[p.Weapon].Name
	switch {
	case before < 0.6 && p.Wear[p.Weapon] >= 0.6:
		w.Toast("Your "+lower(name)+" is getting blunt. A smith could mend it.", 0xe0c0a0)
	case before < 1 && p.Wear[p.Weapon] >= 1:
		w.Toast("Your "+lower(name)+" is worn out: it barely bites. Take it to a smith.", 0xff9a7a)
	}
}

// wearFactor: how well the tool in hand still works (1 when sound).
func wearFactor(a *Actor) float64 {
	if a.P == nil {
		return 1
	}
	wr := a.P.wearOf(a.P.Weapon)
	if wr <= 0.5 {
		return 1
	}
	return 1 - 0.45*math.Min(1, (wr-0.5)/0.5)
}

func conditionWord(wr float64) string {
	switch {
	case wr < 0.25:
		return "sound"
	case wr < 0.5:
		return "used"
	case wr < 0.8:
		return "blunt"
	case wr < 1:
		return "badly worn"
	}
	return "worn out"
}

// mendPrice: what the smith asks to put everything right.
func (w *World) mendPrice(a *Actor) (int, []ItemID) {
	if a.P == nil {
		return 0, nil
	}
	total := 0.0
	var ids []ItemID
	for id, wr := range a.P.Wear {
		if wr < 0.05 || a.Inv.Count(id) == 0 && a.P.Weapon != id {
			continue
		}
		total += float64(max(8, Items[id].Price)) * 0.35 * wr
		ids = append(ids, id)
	}
	return int(math.Ceil(total)), ids
}

// Mend has the smith mend all the player's gear.
func (w *World) Mend(a, smith *Actor) string {
	price, ids := w.mendPrice(a)
	if len(ids) == 0 {
		return "Your gear's in good order. Come back when you've dulled something."
	}
	if a.Coins < price {
		return fmt.Sprintf("That'll be %d coins to set right. Come back when you've got it.", price)
	}
	a.Coins -= price
	for _, id := range ids {
		a.P.Wear[id] = 0
	}
	if b := smith.NPC.Work; b != nil {
		w.payOwner(b, price)
	} else {
		smith.Coins += price
	}
	smith.NPC.R(a.ID).Aff = math.Min(100, smith.NPC.R(a.ID).Aff+2)
	w.Sound("clang", smith)
	return fmt.Sprintf("There. Good as new, the lot of it. %d coins.", price)
}
