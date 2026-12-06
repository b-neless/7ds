package game

// Shields in the off hand really block (LEGACY §11, WORLD §107's kin): a
// guard raised behind a wooden shield lets less of a blow through and
// costs less wind than a guard with the blade alone, an iron one more so;
// a Lantern Guard's guard behind a shield holds best of all. A villager
// carrying a shield (the Wardens do) turns blows on it now and then even
// without a style.

// shieldOf: what's in someone's off hand.
func (w *World) shieldOf(a *Actor) ItemID {
	if a.P != nil {
		if s := a.P.Equip[SlotOff]; s == IWoodShield || s == IIronShield {
			return s
		}
		return INone
	}
	if g := w.gearOf(a); g != nil {
		if s := g[SlotOff]; s == IWoodShield || s == IIronShield {
			return s
		}
	}
	return INone
}

// shieldBlock: what a shield does to a guarded blow: how much gets through
// and how much wind it costs, as factors.
func (w *World) shieldBlock(a *Actor) (through, stamina float64) {
	switch w.shieldOf(a) {
	case IWoodShield:
		through, stamina = 0.6, 0.7
	case IIronShield:
		through, stamina = 0.45, 0.6
	default:
		return 1, 1
	}
	if s := w.activeStyle(a); s != nil && s.Key == "lantern" {
		through *= 0.8 // the Lantern Guard is a shield-bearer's art
	}
	return
}

// npcShieldTurn: a villager with a shield turns a blow on it now and then.
func (w *World) npcShieldTurn(t *Actor, dmg float64) (float64, bool) {
	if w.shieldOf(t) == INone || t.KO || t.Sleeping {
		return dmg, false
	}
	chance := 0.2
	if w.shieldOf(t) == IIronShield {
		chance = 0.25
	}
	if !w.amb().Chance(chance) {
		return dmg, false
	}
	through, _ := w.shieldBlock(t)
	w.Sound("block", t)
	w.Float(t.Map, t.X, t.Y-36, "on the shield", 0xc0e0ff)
	return dmg * through * 0.5, true // half again turned by the rim
}
