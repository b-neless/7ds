package game

import (
	"fmt"
	"math"
)

// Asking someone to use their power for you (THREADS §48-57). You have to
// know they have one: you've seen them use it, or they've told you once
// you know them. Then you can ask: to see to your wounds, light the fire,
// lay a move of theirs on you (haste for the road, breath for the water,
// a ward), read what magic you have, say what lives about here, bring on
// the crops, wake a sleeping gift, or take you home. They may say no:
// they don't like you, they've nothing left today, you still owe them.
// Strangers pay, and a rare power costs more; a friend may do it as a
// favour, and a favour is owed until you make it up to them.

// knowsPowerOf: whether you know someone works magic.
func (w *World) knowsPowerOf(npc *Actor) bool {
	p := w.Player
	return p != nil && p.P != nil && p.P.KnownMagic[npc.ID]
}

// learnPowerOf: you know now.
func (w *World) learnPowerOf(npc *Actor) {
	p := w.Player
	if p == nil || p.P == nil || npc.NPC == nil {
		return
	}
	if p.P.KnownMagic == nil {
		p.P.KnownMagic = map[int]bool{}
	}
	if !p.P.KnownMagic[npc.ID] {
		p.P.KnownMagic[npc.ID] = true
		if pw := powerByID[npc.NPC.Magic.Power]; pw != nil {
			p.P.Codex["power:"+pw.Name] = true
		}
	}
}

// sawCast: you were near enough to see someone use their power.
func (w *World) sawCast(a *Actor, mv *MoveDef) {
	p := w.Player
	if a.NPC == nil || p == nil || p.Map != a.Map || dist(p.X, p.Y, a.X, a.Y) > 9*TS || !w.LineOfSight(a.Map, a.X, a.Y-14, p.X, p.Y-14) {
		return
	}
	if !w.knowsPowerOf(a) {
		w.learnPowerOf(a)
		w.Toast(fmt.Sprintf("%s has magic: you saw %s.", firstName(a.Name), mv.Name), AffColor[Affinity(max(0, a.NPC.Magic.Affinity))%NumAff])
	}
}

// serviceFee: what they'd want for it: a common power's use is cheap, a
// rare one's dear.
func serviceFee(pw *PowerDef, mv *MoveDef) int {
	k := map[float64]float64{3: 1, 1: 2.5, 0.2: 6, 0: 10}[pw.Tier]
	if k == 0 {
		k = 2
	}
	return max(2, int(math.Round(mv.Cost*k)))
}

// magicTalk: the conversation's magic: asking whether they have any, and
// asking them to use it.
func (g *Game) magicTalk(npc *Actor) []wheelOpt {
	w := g.W
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	var o []wheelOpt
	if !w.knowsPowerOf(npc) {
		if r.Fam >= 30 && n.Role != RoleChild && !p.P.Codex[fmt.Sprintf("askedmagic:%d", npc.ID)] {
			o = append(o, wheelOpt{"Ask whether they've any magic", func() string {
				p.P.Codex[fmt.Sprintf("askedmagic:%d", npc.ID)] = true
				pw := powerByID[n.Magic.Power]
				switch {
				case n.Magic.Awake && pw != nil && (r.Trust >= 30 || r.Aff >= 40):
					w.learnPowerOf(npc)
					w.claim(npc, VHonest)
					return fmt.Sprintf("...I do, as it happens. %s: %s. I don't make a show of it.", pw.Name, lowerFirst(pw.Class))
				case n.Magic.Awake:
					w.claim(npc, VLie) // they keep it to themselves
					return pickStr(w, "Me? No. Whatever gave you that idea?", "Magic? I bake bread.", "No more than anyone.")
				case n.Magic.Potential >= 0.35 && n.Magic.Affinity >= 0:
					w.claim(npc, VMistaken) // there's something there they don't know of
					return "None that I know of. My grandmother used to say I'd a touch of something. Nonsense, I expect."
				}
				w.claim(npc, VHonest)
				return pickStr(w, "Me? No. Most of us haven't, you know.", "Not a scrap. I'm glad of it, mostly.")
			}})
		}
		return o
	}
	if !n.Magic.Awake || powerByID[n.Magic.Power] == nil {
		return nil
	}
	return append(o, wheelOpt{"Ask them to use their magic for you", func() string {
		opts := w.magicServices(npc)
		if len(opts) == 0 {
			return "There's nothing my magic could do for you just now, I think."
		}
		g.UI.open(&Wheel{NPC: npc, opts: append(opts, wheelOpt{"Never mind", nil}), sub: true, init: true})
		return ""
	}})
}

// magicServices: what they could do for you, here and now.
func (w *World) magicServices(npc *Actor) []wheelOpt {
	p := w.Player
	n := npc.NPC
	pw := powerByID[n.Magic.Power]
	var o []wheelOpt
	add := func(k int, label string, apply func() string) {
		mv := &pw.Moves[k-1]
		fee := serviceFee(pw, mv)
		o = append(o, wheelOpt{fmt.Sprintf("%s (%s, %d gold)", label, mv.Name, fee), func() string {
			return w.askService(npc, k, fee, false, apply)
		}})
		if n.R(p.ID).Aff >= 35 {
			o = append(o, wheelOpt{fmt.Sprintf("%s, as a favour", label), func() string {
				return w.askService(npc, k, 0, true, apply)
			}})
		}
	}
	hurt := p.HP < p.MaxHP*0.9 || p.P.Injury.Bleed > 0 || p.P.Injury.Leg > 0 || p.P.Injury.Arm > 0
	for k := 1; k <= w.moveStage(npc); k++ {
		mv := &pw.Moves[k-1]
		switch mv.Kit {
		case "heal":
			if hurt {
				add(k, "See to your wounds", nil)
				hurt = false
			}
		case "allybuff":
			add(k, "Lay "+mv.Name+" on you", nil)
		case "ignite":
			b := w.BuildingAt(p.Map, p.X, p.Y)
			if b != nil && !b.HearthLit && p.Map.Indoor {
				add(k, "Light the fire", nil)
			}
		case "assess":
			if mv.St == "ability" || mv.St == "deep" || mv.St == "potential" {
				add(k, "Read what magic you have", nil)
			}
		case "detect":
			add(k, "Say what lives about here", nil)
		case "freeze":
			add(k, "Keep your food cold a few days", nil)
		case "enchant":
			if p.P.Weapon != INone && p.Inv.Count(p.P.Weapon) > 0 {
				add(k, "Enchant your "+lower(Items[p.P.Weapon].Name), nil)
			}
		case "water", "grow":
			for _, ob := range p.Map.Objects {
				if ob.Kind == OCrop && !ob.Hidden && dist(ob.X, ob.Y, npc.X, npc.Y) < 3*TS {
					add(k, "See to the crops here", nil)
					break
				}
			}
		case "awaken":
			if p.P.Gift != giftNone && !p.P.awake() {
				add(k, "Wake your gift", nil)
			}
		case "passage":
			if home := w.playerHouse(); home != nil {
				hn := home.Name
				add(k, "Take you home", func() string {
					npc.passTo, npc.passWith = hn, p
					return ""
				})
			}
		}
	}
	return o
}

// askService: they're asked; they agree or they don't, and if they do they
// really do it.
func (w *World) askService(npc *Actor, k, fee int, favour bool, prep func() string) string {
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	pw := powerByID[n.Magic.Power]
	mv := &pw.Moves[k-1]
	switch {
	case r.Aff < 0:
		return pickStr(w, "No. Not for you.", "I don't think so.")
	case npc.Cb.MoveCD[k-1] > 0:
		return "Give me a moment: it takes a little while to come back."
	case npc.MP < mv.Cost+npc.MaxMP*0.1:
		return "I've nothing left in me for that today. Ask me tomorrow."
	case favour && r.Owed >= 2:
		return "You've two favours of mine owing already. Square those first."
	case favour && r.Aff < 35:
		return "A favour? We don't know each other that well."
	case !favour && p.Coins < fee:
		return fmt.Sprintf("It's %d gold. You haven't got it.", fee)
	}
	if prep != nil {
		prep()
	}
	// they do it, to you: you're the one it's meant for
	npc.castFoe = p
	npc.castAt = &[2]float64{p.X, p.Y}
	before := npc.Cb.MoveCD[k-1]
	npc.castReady = true // a service, done calmly and at once
	msg := w.CastMove(npc, k, p.X-npc.X, p.Y-npc.Y)
	npc.castReady = false
	npc.castFoe, npc.castAt, npc.passTo, npc.passWith = nil, nil, "", nil
	if npc.Cb.MoveCD[k-1] <= before {
		if msg == "" {
			msg = "It won't come, here. I'm sorry."
		}
		return msg
	}
	if favour {
		r.Owed++
		r.Aff = math.Max(-100, r.Aff-1)
	} else if fee > 0 && !npc.hasFx("content") {
		p.Coins -= fee
		npc.Coins += fee
		w.lawEvent("acquire", npc, p) // selling their magic (threads_laws.go)
	}
	n.magicUsed = w.Clock
	if msg != "" {
		return msg
	}
	return pickStr(w, "There. Done.", "That's it. You'll feel it.", "There you are.")
}

// seenCasting: awakened villagers who see you use your power take note,
// and may come over to talk about it, one practitioner to another.
func (w *World) seenCasting(p *Actor) {
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || !n.Magic.Awake || n.Magic.SawYourMagic || a.Map != p.Map || a.Sleeping || dist(a.X, a.Y, p.X, p.Y) > 9*TS {
			continue
		}
		if w.LineOfSight(a.Map, a.X, a.Y-14, p.X, p.Y-14) {
			n.Magic.SawYourMagic = true
		}
	}
}

// fellowPractitioner: what someone with a power of their own says, having
// seen yours; they own to theirs.
func (w *World) fellowPractitioner(a *Actor) string {
	n := a.NPC
	p := w.Player
	n.Magic.SpokeOfMagic = true
	r := n.R(p.ID)
	r.Fam = math.Min(100, r.Fam+5)
	r.Respect = math.Min(100, r.Respect+5)
	pw := powerByID[n.Magic.Power]
	mine := ""
	if pp := w.knownPower(p); pp != nil {
		mine = " That was " + pp.Name + ", wasn't it?"
	}
	if pw == nil {
		return "I saw what you did." + mine + " Not many can."
	}
	w.learnPowerOf(a)
	return fmt.Sprintf("I saw what you did back there.%s There aren't many of us. Mine's %s, since you've shown me yours. If you ever want to talk about it, you know where I am.", mine, pw.Name)
}

// scheduleService: "Meet me at the well tomorrow at noon and heal me": a
// real meeting, kept like any other, where they'll do it. They may be
// held up, or unable, as with any meeting (meetings.go).
func (w *World) scheduleService(npc *Actor, u *utter) string {
	n := npc.NPC
	pw := powerByID[n.Magic.Power]
	if pw == nil || !n.Magic.Awake {
		return "I've nothing to bring you."
	}
	k := 0
	for i := 1; i <= w.moveStage(npc); i++ {
		mv := &pw.Moves[i-1]
		switch {
		case u.any("heal", "wounds") && mv.Kit == "heal",
			u.any("light the fire") && mv.Kit == "ignite",
			u.any("crops") && (mv.Kit == "water" || mv.Kit == "grow"):
			k = i
		}
		if k == 0 && u.any("magic", "power") && (mv.Kit == "allybuff" || mv.Kit == "heal") {
			k = i
		}
		if k != 0 {
			break
		}
	}
	if k == 0 {
		return "My power can't do that, I'm afraid."
	}
	before := len(w.Meetings)
	reply := w.ArrangeMeeting(npc, u)
	if len(w.Meetings) == before {
		return reply // no meeting made: why not
	}
	m := w.Meetings[len(w.Meetings)-1]
	m.Service = k
	if n.R(w.Player.ID).Aff < 35 {
		m.Fee = serviceFee(pw, &pw.Moves[k-1])
		return reply + fmt.Sprintf(" Bring %d for the %s.", m.Fee, pw.Moves[k-1].Name)
	}
	return reply + " And I'll bring my " + pw.Name + "."
}
