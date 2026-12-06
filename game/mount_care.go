package game

import (
	"fmt"
	"math"
)

// Water and lameness for mounts (WORLD §110). A mount needs water every
// day as well as feed: she drinks for herself when she's grazing within
// reach of the river or a trough, when she's stabled, or when you bring
// her to water and let her drink; a day without leaves her slower, two
// and she won't gallop, three and she won't carry you. And a mount can go
// lame: galloped through mud (the sure-footed kinds don't care), or run on
// when she's blown, she may stumble and come up lame, and a lame mount
// goes at a walk until it mends, faster in the stable, faster again with
// a poultice of silverleaf bound on her leg once a day.

// thirstyDays: how long since she last drank.
func (w *World) thirstyDays(hs *Horse) int {
	if hs.WaterDay == 0 {
		return 0 // a new horse comes watered
	}
	return w.today1() - hs.WaterDay
}

// mountWater: the river, a pond or a trough close enough to drink from.
func (w *World) mountWater(h *Actor, r int) bool {
	tx, ty := h.TileXY()
	if h.Map != nil && waterNear(h.Map, tx, ty, r) > 0 {
		return true
	}
	if h.Map == nil {
		return false
	}
	for _, o := range h.Map.Objects {
		if (o.Kind == OTrough || o.Name == "Horse trough" || o.Name == "Trough") && !o.Hidden && dist(o.X, o.Y, h.X, h.Y) < float64(r+1)*TS {
			return true
		}
	}
	return false
}

// LetHerDrink: at the water, she drinks.
func (w *World) LetHerDrink(h *Actor) string {
	hs := h.Horse
	if !w.mountWater(h, 2) {
		return "There's no water here. Bring her to the river, a pond or a trough."
	}
	if hs.WaterDay == w.today1() {
		return h.Name + " dips her nose and blows at the water. She's had her fill today."
	}
	hs.WaterDay = w.today1()
	w.EmitAmb(h.Map, PSplash, h.X, h.Y-6, 0, 4, 0xa0d0ff)
	return h.Name + " drinks long and deep, then lifts her dripping muzzle."
}

// drinkOnTheWay: a ridden or led mount drinks when she passes water.
func (w *World) drinkOnTheWay(h *Actor) {
	hs := h.Horse
	if hs.WaterDay == w.today1() || !w.mountWater(h, 1) {
		return
	}
	hs.WaterDay = w.today1()
	if owner := w.actorByID(hs.Owner); owner == w.Player && w.thirstyDays(hs) >= 0 {
		w.Toast(h.Name+" stops to drink at the water.", 0xa0d0ff)
	}
}

// lameChance: each minute galloping, the risk she stumbles.
func (w *World) lameChance(p, h *Actor) float64 {
	hs := h.Horse
	mk := mkOf(hs)
	c := 0.0
	tx, ty := p.TileXY()
	if !mk.SureFoot && p.Map.mireAt(tx, ty) {
		c += 0.03
	}
	if hs.Tire > 0.85 {
		c += 0.02
	}
	return c
}

// lameTick: galloping where she might stumble.
func (w *World) lameTick(p, h *Actor, dm float64, running bool) {
	hs := h.Horse
	if !running || !p.Moving || hs.Lame > 0 {
		return
	}
	if c := w.lameChance(p, h); c > 0 && w.amb().Chance(c*dm) {
		hs.Lame = 3 + int(hash01(fmt.Sprintf("lame%d:%d", w.dayIndex(), h.ID))*5)
		w.Toast(h.Name+" stumbles and comes up lame. She'll only walk till it mends.", 0xffb080)
	}
}

// PoulticeLeg: silverleaf bound on her leg; once a day it mends faster.
func (w *World) PoulticeLeg(p, h *Actor) string {
	hs := h.Horse
	if hs.Lame <= 0 {
		return h.Name + " stands square on all four. Nothing to bind."
	}
	if hs.PoulticeDay == w.today1() {
		return "Her leg's bound already today."
	}
	if !p.Inv.Take(IHerb, 1) {
		return "You've no silverleaf for a poultice."
	}
	hs.PoulticeDay = w.today1()
	hs.Lame = max(0, hs.Lame-2)
	p.PlayAnim(AnFarm, HNone, 1.2)
	if hs.Lame == 0 {
		return "You bind the poultice on. By evening she's putting her weight on it again."
	}
	return "You bind a poultice of silverleaf round the leg. She lets you, ears back."
}

// mountsCareDay: each morning, water and lameness.
func (w *World) mountsCareDay() {
	for _, h := range w.Actors {
		hs := h.Horse
		if hs == nil || h.Removed {
			continue
		}
		if hs.WaterDay == 0 {
			hs.WaterDay = w.today1()
		}
		if hs.Stabled || h.Map == w.Over && w.mountWater(h, 3) {
			hs.WaterDay = w.today1() // she drank where she was
		}
		if hs.Lame > 0 {
			hs.Lame--
			if hs.Stabled && hs.Lame > 0 {
				hs.Lame-- // rest in a stall mends it faster
			}
		}
		if w.thirstyDays(hs) >= 3 {
			hs.Bond = math.Max(0, hs.Bond-4)
		}
	}
}

// thirstPace: what thirst and lameness leave of her pace.
func (w *World) thirstPace(hs *Horse, running bool) (float64, bool) {
	f := 1.0
	if d := w.thirstyDays(hs); d >= 1 {
		f *= 0.9
		if d >= 2 {
			running = false // she won't gallop dry
		}
	}
	if hs.Lame > 0 {
		running = false
		f *= 0.8
	}
	return f, running
}

// waterText: for her card.
func (w *World) waterText(hs *Horse) string {
	s := ""
	switch d := w.thirstyDays(hs); {
	case d == 1:
		s = "thirsty"
	case d >= 2:
		s = "parched"
	}
	if hs.Lame > 0 {
		if s != "" {
			s += ", "
		}
		s += "lame"
	}
	return s
}
