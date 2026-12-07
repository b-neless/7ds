package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Survival needs for the player: hunger, thirst, energy and hygiene, from
// 100 (satisfied) down to 0. They fall over game time at a rate chosen in
// the settings (off, gentle, normal, harsh) and are restored by eating,
// drinking, sleeping and washing. Low needs have real effects: a starving
// character tires quickly and slowly loses health, a thirsty one struggles to
// focus magic, an exhausted one walks slower, and a grubby one gets remarks
// and a cooler welcome. Admin powers can switch needs off.

type Needs struct {
	Hunger, Thirst, Energy, Hygiene float64
	Warmth                          float64
}

func fullNeeds() Needs { return Needs{Hunger: 90, Thirst: 90, Energy: 95, Hygiene: 90, Warmth: 100} }

var SurvivalNames = []string{"Off", "Gentle", "Normal", "Harsh"}
var survivalRate = []float64{0, 0.5, 1, 1.6}

// needs decay per game hour at normal rate
const (
	hungerPerHour  = 3.0
	thirstPerHour  = 4.2
	energyPerHour  = 3.2
	hygienePerHour = 1.5
)

func (w *World) updatePlayerNeeds(a *Actor, dm float64) {
	p := a.P
	if p == nil || w.Admin.On(CheatNoNeeds) {
		return
	}
	if w.careAge(a) {
		return // a little one's needs are their carers' to meet (infancy.go)
	}
	r := survivalRate[min(max(w.Survival, 0), 3)]
	if r == 0 {
		return
	}
	h := dm / 60 * r
	n := &p.Needs
	n.Hunger = math.Max(0, n.Hunger-hungerPerHour*h)
	flux := 1.0
	if p.Sick != nil && p.Sick.Kind == 3 {
		flux = 2 // the flux dries you out
	}
	n.Thirst = math.Max(0, n.Thirst-thirstPerHour*h*(1+1.6*p.heatLoad)*flux)
	if a.Sleeping {
		n.Energy = math.Min(100, n.Energy+12*dm/60)
	} else {
		k := 1.0
		if a.Running {
			k = 1.6
		}
		if p.Sick != nil {
			k *= 1 + p.Sick.Sev // illness wears you out
		}
		k *= 1 + 0.6*p.heatLoad // the sun wears you down
		n.Energy = math.Max(0, n.Energy-energyPerHour*h*k)
	}
	w.reliefTick(a, h)
	w.bowelTick(a, h)
	w.wetTick(a, h)
	w.playerBody(a, h)
	hyg := hygienePerHour
	if a.Running || a.Cb.AtkT > 0 {
		hyg *= 2
	}
	if a.Swimming {
		n.Hygiene = math.Min(100, n.Hygiene+40*dm/60) // a dip in the river
		p.cleanClothes()
		p.washBlood(dm / 3)
	} else if w.Weather.Raining() && !a.Map.Indoor && w.BuildingAt(a.Map, a.X, a.Y) == nil {
		n.Hygiene = math.Min(100, n.Hygiene+6*dm/60)
		p.washBlood(dm / 90)
	} else {
		n.Hygiene = math.Max(0, n.Hygiene-hyg*h)
	}
	if p.Equip[SlotRing] == IRelicLoom {
		a.HP = math.Max(1, a.HP-dm/60)
	}
	// effects
	if n.Hunger < 25 {
		a.St = math.Min(a.St, a.MaxSt*(0.4+n.Hunger/25*0.4))
	}
	if n.Thirst < 25 {
		a.MP = math.Min(a.MP, a.MaxMP*(0.5+n.Thirst/25*0.4))
	}
	floor := 1.0
	if w.Survival >= 3 {
		floor = 0
	}
	if n.Hunger <= 0 {
		a.HP = math.Max(floor, a.HP-2*dm/60)
	}
	if n.Thirst <= 0 {
		a.HP = math.Max(floor, a.HP-3*dm/60)
	}
	// warnings, at most once per threshold crossing
	warn := func(v float64, flag *bool, msg string) {
		if v < 20 && !*flag {
			*flag = true
			w.Toast(msg, 0xffc080)
		} else if v > 35 {
			*flag = false
		}
	}
	warn(n.Hunger, &p.warnHunger, "You're hungry. Eat something soon.")
	warn(n.Thirst, &p.warnThirst, "Your mouth is dry. Find something to drink.")
	warn(n.Energy, &p.warnEnergy, "You're exhausted. You'll move slower until you sleep.")
	warn(n.Hygiene, &p.warnHygiene, "You could really use a wash.")
}

// NeedSpeed is the movement multiplier from tiredness.
func (p *PlayerData) NeedSpeed() float64 {
	if p.Needs.Energy < 20 {
		return 0.82 + p.Needs.Energy/20*0.18
	}
	return 1
}

// Grubby reports whether people will notice the player needs a wash.
func (p *PlayerData) Grubby() bool { return p.Needs.Hygiene < 25 }

// eat applies an item's nourishment.
func (p *PlayerData) eat(it *ItemDef) {
	p.Needs.Hunger = math.Min(100, p.Needs.Hunger+it.Food*0.9)
	p.Needs.Thirst = math.Min(100, p.Needs.Thirst+it.Drink)
}

// Injuries are lasting wounds with gameplay effects. Bleeding drains health
// until bandaged; a head wound blurs aim; a broken leg slows walking; a lost
// arm forbids two-handed weapons and shields on that side.
type Injuries struct {
	Bleed    float64 // seconds of bleeding left
	Head     float64 // game hours to heal
	Leg      float64
	Arm      float64
	Burn     float64
	Scars    int
	LostArmL bool
	LostArmR bool
}

var hotActions = []e.Action{e.AHot1, e.AHot2, e.AHot3, e.AHot4, e.AHot5, e.AHot6, e.AHot7, e.AHot8, e.AHot9, e.AHot10}

// selectHot picks a hotbar slot. Weapons and tools are equipped when
// selected; consumables are used when their number is pressed (as before)
// or with the Use key while highlighted.
func (g *Game) selectHot(i int, pressed bool) {
	a := g.W.Player
	p := a.P
	id := p.Hotbar[i]
	p.HotSel = i
	if k := hotMove(id); k > 0 {
		if pressed {
			g.castMoveAimed(k) // a move of your power (magic_ui.go)
		}
		return
	}
	if id == INone || a.Inv.Count(id) == 0 {
		return
	}
	it := Items[id]
	switch {
	case it.Weapon != nil:
		if p.Weapon != id {
			p.Weapon = id
			g.W.RefreshLook(a)
			g.W.Sound("pickup", a)
		}
	case it.Slot != SlotNone:
		if pressed {
			g.W.Toast(g.W.Equip(a, id), 0xe0e0e0)
		}
	default:
		if pressed {
			g.UseItem(id)
		}
	}
}
