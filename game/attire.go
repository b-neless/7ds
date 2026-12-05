package game

import "math"

// What you wear says something. People who don't know you yet read your
// clothes: a Warden's cloak earns respect (and children's awe); armour
// and a helm in a peaceful village make strangers wary; a circlet or a
// silver ring marks you as someone of means, which charms people and
// makes shopkeepers quote a little higher; and a hood up after dark looks
// shifty, which Wardens will mention. Strangers remark on it once a day.

type attireRead struct {
	charm, price float64
	respect      float64
	remark       string // what a stranger might say
	child        string // what a child might say
	warden       string // what a Warden might say
}

func (w *World) attire(p *Actor) attireRead {
	pd := p.P
	r := attireRead{charm: w.mealCharm(p) * w.bloodCharm(p), price: 1}
	eq := pd.Equip
	if eq[SlotCloak] == IWardenCloak {
		r.respect = 1
		r.remark = "Warden. Good to have you about."
		r.child = "Are you a real Warden? Can I see your sword?"
	}
	armoured := eq[SlotBody] == IPlateArmour || eq[SlotBody] == IChainShirt
	if armoured && eq[SlotHead] == IIronHelm && !w.Festival {
		r.charm *= 0.8
		r.remark = "All that iron. Expecting trouble?"
		r.child = "Whoa. Are you going to fight a dragon?"
	}
	if eq[SlotHead] == ICirclet || eq[SlotRing] == ISilverRing || eq[SlotRing] == ISealRing {
		r.charm *= 1.15
		r.price *= 1.05
		if r.remark == "" {
			r.remark = "That's a fine piece you're wearing. You're not from round here, are you?"
			r.child = "Ooh, shiny."
		}
	}
	if eq[SlotHead] == IHoodItem && w.IsNight() && !w.Weather.Raining() {
		r.charm *= 0.85
		r.warden = "Lower that hood, friend. Folk get nervous."
		if r.remark == "" {
			r.remark = "Who's that under the hood? Oh. Evening."
		}
	}
	return r
}

// attireRemark: a stranger's first impression, once a day each.
func (w *World) attireRemark(npc *Actor) string {
	p := w.Player
	n := npc.NPC
	at := w.attire(p)
	line := at.remark
	switch {
	case n.Role == RoleWarden && at.warden != "":
		line = at.warden
	case isChild(npc) && at.child != "":
		line = at.child
	}
	if line == "" || n.R(p.ID).Fam >= 20 && at.warden == "" || n.AttireNoted == w.today1() {
		return ""
	}
	n.AttireNoted = w.today1()
	if at.respect > 0 {
		n.R(p.ID).Respect = math.Min(100, n.R(p.ID).Respect+at.respect*2)
	}
	return line
}
