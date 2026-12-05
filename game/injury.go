package game

import (
	"math"
)

// Wounds by body location. A heavy blow can land somewhere that matters:
// a head wound weakens spellwork, a torso wound bleeds until bandaged, a
// hurt arm weakens your swing, a hurt leg slows you. Armour on that part of
// the body makes it less likely. Bad wounds leave scars. On Harsh survival,
// a corrupted beast can take an arm; the smith can forge an iron one.

type BodyPart int

const (
	PartHead BodyPart = iota
	PartTorso
	PartArm
	PartLeg
)

var PartNames = []string{"head", "body", "arm", "leg"}

// woundPlayer may leave a lasting injury after a hit.
func (w *World) woundPlayer(t, src *Actor, dmg float64, magic bool) {
	p := t.P
	if p == nil || w.Survival == 0 || w.Admin.On(CheatGod) || dmg <= 0 {
		return
	}
	sev := dmg / math.Max(1, t.MaxHP)
	chance := math.Min(0.8, (sev-0.1)*3)
	if w.Survival == 1 {
		chance *= 0.5
	}
	if chance <= 0 || !w.Rng.Chance(chance) {
		return
	}
	// where it lands, with armour turning some blows
	weights := []float64{15, 40, 20, 25}
	if h := Items[p.Equip[SlotHead]]; p.Equip[SlotHead] != INone && h != nil {
		weights[PartHead] *= math.Max(0.2, 1-h.Armour/12)
	}
	if b := Items[p.Equip[SlotBody]]; p.Equip[SlotBody] != INone && b != nil {
		weights[PartTorso] *= math.Max(0.2, 1-b.Armour/24)
	}
	if p.Equip[SlotFeet] != INone {
		weights[PartLeg] *= 0.8
	}
	tot := 0.0
	for _, v := range weights {
		tot += v
	}
	roll := w.Rng.Float() * tot
	part := PartHead
	for i, v := range weights {
		if roll < v {
			part = BodyPart(i)
			break
		}
		roll -= v
	}
	hours := 6 + sev*60*w.Rng.FRange(0.6, 1.2)
	inj := &p.Injury
	msg := ""
	switch part {
	case PartHead:
		inj.Head += hours
		msg = "A blow to the head! Your thoughts swim. (weaker spells)"
	case PartTorso:
		inj.Bleed += 15 + sev*120
		msg = "You're bleeding! Bandage it or rest."
	case PartArm:
		inj.Arm += hours
		msg = "Your arm is hurt. (weaker swings)"
	case PartLeg:
		inj.Leg += hours
		msg = "Your leg is hurt. (slower)"
	}
	if hours > 16 && part != PartTorso {
		inj.Scars++
		msg += " That will scar."
	}
	// a Hollow beast can take an arm, on Harsh
	if w.Survival >= 3 && src != nil && src.Mon != nil && src.Mon.Corrupt && sev > 0.25 && w.Rng.Chance(0.05) && !(inj.LostArmL && inj.LostArmR) {
		if !inj.LostArmL && (inj.LostArmR || w.Rng.Chance(0.5)) {
			inj.LostArmL = true
		} else {
			inj.LostArmR = true
		}
		inj.Scars++
		msg = "The beast's jaws close on your arm... and it's gone."
		w.ChronicleKind(HPlayer, 3, t.Name+" lost an arm to "+src.Name+".", t.ID)
	}
	w.Toast(msg, 0xff9090)
	w.Float(t.Map, t.X, t.Y-52, PartNames[part]+"!", 0xff6060)
	w.RefreshLook(t)
}

// updateInjuries: bleeding drains health; wounds heal with time.
func (w *World) updateInjuries(a *Actor, dt, dm float64) {
	p := a.P
	if p == nil {
		return
	}
	inj := &p.Injury
	changed := false
	if inj.Bleed > 0 {
		inj.Bleed -= dt
		if !w.Admin.On(CheatGod) {
			a.HP = math.Max(1, a.HP-0.7*dt)
		}
		if w.Tick%20 == 0 {
			w.Emit(a.Map, PSpark, a.X, a.Y-10, 2, 3, 0xb02020)
		}
		if inj.Bleed <= 0 {
			inj.Bleed = 0
			w.Toast("The bleeding has stopped.", 0xa0ffa0)
		}
	}
	hrs := dm / 60
	if a.Sleeping {
		hrs *= 2 // rest heals
	}
	if a.P != nil && a.P.hasGift("secondbreath") {
		hrs *= 3 // and some heal unnaturally fast
	}
	for _, v := range []*float64{&inj.Head, &inj.Arm, &inj.Leg, &inj.Burn} {
		if *v > 0 {
			*v -= hrs
			if *v <= 0 {
				*v = 0
				changed = true
			}
		}
	}
	if changed {
		w.RefreshLook(a) // the head bandage comes off
	}
}

// ArmFactor scales melee damage by the state of your arms.
func (p *PlayerData) ArmFactor() float64 {
	f := 1.0
	if p.Injury.Arm > 0 {
		f *= 0.75
	}
	if p.Injury.LostArmL || p.Injury.LostArmR {
		if p.Prosthetic {
			f *= 0.9
		} else {
			f *= 0.6
		}
	}
	return f
}

// Bandage stops bleeding and eases limb wounds.
func (w *World) Bandage(a *Actor) string {
	p := a.P
	inj := &p.Injury
	if inj.Bleed <= 0 && inj.Arm <= 0 && inj.Leg <= 0 && inj.Head <= 0 {
		return ""
	}
	inj.Bleed = 0
	for _, v := range []*float64{&inj.Arm, &inj.Leg, &inj.Head} {
		if *v > 0 {
			*v = math.Max(0, *v-4)
		}
	}
	w.RefreshLook(a)
	return "You bind your wounds. The bleeding stops."
}

// FitIronArm fits a forged arm where one was lost.
func (w *World) FitIronArm(a *Actor) string {
	p := a.P
	if !p.Injury.LostArmL && !p.Injury.LostArmR {
		return "You have both your arms. Best keep it that way."
	}
	if p.Prosthetic {
		return "You already wear an iron arm."
	}
	if !a.Inv.Take(IIronArm, 1) {
		return ""
	}
	p.Prosthetic = true
	w.RefreshLook(a)
	w.ChronicleKind(HPlayer, 1, a.Name+" was fitted with an iron arm.", a.ID)
	return "The straps bite, then settle. The iron fingers close when you will them to."
}
