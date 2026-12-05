package game

import "math"

// Blood on your clothes. Fighting is messy: land a blow with a blade or a
// fist, or take one, and some of it ends up on you. A little goes
// unnoticed; a lot doesn't. Strangers recoil, children squeal, Wardens
// want to know whose it is, and people like you less while you're
// wearing it. A bath, a swim, a wash at the well or a good soaking in
// the rain gets it out.

// bloody: how bloodied you are, 0..1.
func (pd *PlayerData) bloodied() bool { return pd.Blood >= 0.3 }

// stain: a hit lands, by you or on you.
func (w *World) stain(a *Actor, k float64) {
	if a == nil || a.P == nil {
		return
	}
	a.P.Blood = math.Min(1, a.P.Blood+k)
}

// washBlood: water takes some of it out.
func (pd *PlayerData) washBlood(k float64) {
	pd.Blood = math.Max(0, pd.Blood-k)
}

// bloodCharm: people don't warm to someone covered in it.
func (w *World) bloodCharm(p *Actor) float64 {
	if p == nil || p.P == nil || !p.P.bloodied() {
		return 1
	}
	return 1 - 0.35*p.P.Blood
}

// bloodRemark: what someone says on seeing it, once a day each.
func (w *World) bloodRemark(npc *Actor) string {
	p := w.Player
	if p == nil || p.P == nil || !p.P.bloodied() || npc.NPC == nil {
		return ""
	}
	n := npc.NPC
	if n.SawBlood == w.today1() {
		return ""
	}
	n.SawBlood = w.today1()
	switch {
	case isChild(npc):
		return pickAmb(w, "Eww! You're all bloody!", "Is that blood? Did you kill something? Can I see?")
	case n.Role == RoleWarden:
		r := n.R(p.ID)
		r.Respect = math.Max(-100, r.Respect-2)
		return pickAmb(w, "That's a lot of blood, friend. Whose is it?", "Wash that off before you frighten the whole village. And tell me where it came from.")
	case n.Role == RoleHerbalist || n.Role == RolePriest:
		return pickAmb(w, "Are you hurt? Sit down, let me look at you.", "Gods, is any of that yours?")
	}
	return pickAmb(w, "Is that... blood? On you?", "Stay back, you're dripping.", "What have you been doing?!", "You might want to wash before you come any closer.")
}
