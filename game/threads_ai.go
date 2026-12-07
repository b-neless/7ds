package game

import (
	"fmt"
	"math"
)

// Villagers and their powers (THREADS §39-47, 64-67). Someone whose gift
// is awake knows what their power does and uses it as they'd choose, by
// the same cast as yours (CastMove): in a fight, to defend themselves and
// whoever they stand with; at home and at work, for what it's good for.
// Not for show: an ordinary use comes at most once an hour, and nobody
// spends their last reserve on a chore.

// moveRange: how far a move reaches, in tiles (0: it's about yourself).
func moveRange(mv *MoveDef) float64 {
	switch mv.Kit {
	case "bolt", "fan", "legacy":
		return 7
	case "blast", "cloud", "storm", "swarm", "pull":
		return 6
	case "cone", "beam", "nova", "orbit", "drain", "debuff", "mark", "mind", "push":
		return math.Max(mv.B, 1.5)
	case "legacy2":
		return 3
	case "touch", "flurry", "freeze":
		return 1.5
	case "ignite":
		return mv.B*0.6 + 0.4 // a held flame: only close
	}
	return 0
}

// harmful kits: those that strike someone
var strikeKits = map[string]bool{"bolt": true, "fan": true, "cone": true, "nova": true, "orbit": true, "blast": true, "cloud": true, "storm": true, "beam": true, "touch": true, "swarm": true, "pull": true, "push": true, "flurry": true, "legacy": true, "legacy2": true, "ignite": true, "freeze": true}

// spares: whether a villager's magic leaves someone untouched: people on
// their side, but never the one they're fighting.
func (w *World) spares(a, t *Actor) bool {
	return a.P == nil && t != a.castFoe && allyOf(a, t)
}

// magicFoe: whom a villager is fighting, or who's coming for them or the
// person they're with.
func (w *World) magicFoe(a *Actor) *Actor {
	n := a.NPC
	if n.Act != nil && n.Act.Target != nil && (n.Act.Kind == ActRespond || n.Act.Kind == ActPursue) {
		if t := n.Act.Target; !t.Removed && !t.KO && t.Map == a.Map {
			return t
		}
	}
	var best *Actor
	bd := 6.0 * TS
	for _, t := range w.Actors {
		if t.Map != a.Map || t.Removed || t.KO {
			continue
		}
		hostile := t.Mon != nil && (t.Mon.Target == a || n.Companion && w.Player != nil && t.Mon.Target == w.Player)
		if t.Wild != nil && t.Wild.chargeT > 0 && dist(t.X, t.Y, a.X, a.Y) < 3*TS {
			hostile = true // a boar coming on
		}
		if !hostile {
			continue
		}
		if d := dist(t.X, t.Y, a.X, a.Y); d < bd {
			best, bd = t, d
		}
	}
	return best
}

// npcMagic: an awakened villager's thought about their power, about once a
// second.
func (w *World) npcMagic(a *Actor, dt float64) {
	n := a.NPC
	n.magicT -= dt
	if n.magicT > 0 || a.Sleeping || a.KO || a.Talking != nil || a.CarriedBy != nil {
		return
	}
	n.magicT = 0.8 + 0.4*hash01(fmt.Sprintf("mt:%d:%d", a.ID, w.Tick))
	pw := powerByID[n.Magic.Power]
	if pw == nil || a.hasFx("nulled") || a.hasFx("silence") || a.hasFx("sealed") {
		n.magicWhy = "can't: no power, or it's stilled"
		return
	}
	if foe := w.magicFoe(a); foe != nil {
		w.npcFightMagic(a, pw, foe)
		return
	}
	switch {
	case w.Clock-n.magicUsed < 60:
		n.magicWhy = fmt.Sprintf("used it %.0f minutes ago: not again within the hour", w.Clock-n.magicUsed)
		return
	case a.MP < a.MaxMP*0.3:
		n.magicWhy = fmt.Sprintf("reserve %.0f of %.0f: keeping it", a.MP, a.MaxMP)
		return
	}
	if w.npcEverydayMagic(a, pw) {
		n.magicUsed = w.Clock
	} else {
		n.magicWhy = "nothing here their power is good for"
	}
}

// npcFightMagic: the best move for the moment, by what each would do now.
func (w *World) npcFightMagic(a *Actor, pw *PowerDef, foe *Actor) {
	d := dist(a.X, a.Y, foe.X, foe.Y) / TS
	hurt := 1.0
	if a.MaxHP > 0 {
		hurt = a.HP / a.MaxHP
	}
	// those fighting alongside: whoever they're with (you, if they're your
	// companion), and anyone on their side close by and hurt
	var hurtAlly *Actor
	allies := 0
	for _, t := range w.targetsIn(a, a.X, a.Y, 4*TS) {
		if t == foe || !allyOf(a, t) || t.Mon != nil || t.Wild != nil {
			continue
		}
		allies++
		if t.MaxHP > 0 && t.HP < t.MaxHP*0.5 && (hurtAlly == nil || t.HP/t.MaxHP < hurtAlly.HP/hurtAlly.MaxHP) {
			hurtAlly = t
		}
	}
	best, bs := 0, 0.0
	var for_ *Actor
	for k := 1; k <= w.moveStage(a); k++ {
		mv := &pw.Moves[k-1]
		if a.Cb.MoveCD[k-1] > 0 || a.MP < mv.Cost {
			continue
		}
		s := 0.0
		var who *Actor
		switch {
		case mv.Kit == "heal" && hurtAlly != nil && hurtAlly.HP/hurtAlly.MaxHP < hurt && dist(hurtAlly.X, hurtAlly.Y, a.X, a.Y) < 2.4*TS:
			// teamwork: the companion worse off than they are comes first
			s, who = 3.5, hurtAlly
		case mv.Kit == "allybuff" && allies > 0 && !fxHarmful(mv.St):
			s = 1.5 + 0.4*float64(min(allies, 3)) // a ward, haste or breath for the group
			for _, t := range w.targetsIn(a, a.X, a.Y, math.Max(mv.B, 2)*TS) {
				if allyOf(a, t) && t.hasFx(mv.St) {
					s = 0 // they have it already
					break
				}
			}
		case mv.Kit == "blink" && hurt < 0.3 && d < 3, mv.Kit == "passage" && allies > 0 && hurt < 0.25:
			s = 3 // a retreat (a Passage takes the group with them)
		case strikeKits[mv.Kit]:
			if r := moveRange(mv); d <= r {
				s = 2 + mv.A/10
				if mv.St != "" {
					s += 0.5
				}
			}
		case mv.Kit == "heal" || mv.Kit == "regen":
			if hurt < 0.5 {
				s = 4 * (1 - hurt)
			}
		case mv.Kit == "buff" || mv.Kit == "allybuff" || mv.Kit == "absorb":
			if !a.hasFx(mv.St) && d < 4 && !fxHarmful(mv.St) {
				switch mv.St {
				case "aegis_all", "aegis_phys", "aegis_magic", "skin", "reflect", "counter", "spiral", "might", "edge", "haste", "quick", "absorb", "undying", "combo":
					s = 1.8
				case "crisis", "crisis2", "crisis3":
					if hurt < 0.6 {
						s = 2.5
					}
				}
			}
		case mv.Kit == "debuff" || mv.Kit == "drain":
			if d <= moveRange(mv) && !foe.hasFx(mv.St) {
				s = 1.6
			}
		case mv.Kit == "mind" && (mv.St == "fear" || mv.St == "fear2"):
			if d <= moveRange(mv) && !foe.hasFx("fear") {
				s = 1.5
			}
		case mv.Kit == "blink" || mv.Kit == "dash" || mv.Kit == "leap":
			if hurt < 0.3 && d < 3 {
				s = 3 // away
			}
		case mv.Kit == "command":
			if foe.Wild != nil && d <= mv.B {
				s = 2
			}
		}
		if s > bs {
			best, bs, for_ = k, s, who
		}
	}
	if best == 0 {
		a.NPC.magicWhy = fmt.Sprintf("fighting %s: no move ready, in reach or worth it", firstName(foe.Name))
		return
	}
	mv := &pw.Moves[best-1]
	a.NPC.magicWhy = fmt.Sprintf("fighting %s, %.1f tiles off, health %.0f%%: %s (scored %.1f)", firstName(foe.Name), d, hurt*100, mv.Name, bs)
	ax, ay := foe.X-a.X, foe.Y-a.Y
	if mv.Kit == "blink" || mv.Kit == "dash" || mv.Kit == "leap" {
		ax, ay = -ax, -ay // getting away
	}
	a.castFoe = foe
	a.castAt = &[2]float64{foe.X, foe.Y}
	a.markTarget = foe
	if for_ != nil {
		a.castFoe = for_ // the companion it's for
		ax, ay = for_.X-a.X, for_.Y-a.Y
		a.NPC.magicWhy += fmt.Sprintf(", for %s", firstName(for_.Name))
	}
	w.CastMove(a, best, ax, ay)
	a.castFoe, a.castAt = nil, nil
}

// npcEverydayMagic: their power, put to an ordinary use if there's one to
// hand. True if they used it.
func (w *World) npcEverydayMagic(a *Actor, pw *PowerDef) bool {
	day := w.Daylight() > 0.5
	for k := 1; k <= w.moveStage(a); k++ {
		mv := &pw.Moves[k-1]
		if a.Cb.MoveCD[k-1] > 0 || a.MP < mv.Cost+a.MaxMP*0.2 {
			continue
		}
		var for_ *Actor // whom it's for, if not themselves
		cast := func(ax, ay float64, words string) bool {
			a.castFoe = for_
			w.CastMove(a, k, ax, ay)
			a.castFoe = nil
			if a.Cb.MoveCD[k-1] <= 0 {
				return false // it didn't take
			}
			if words != "" && a.BubbleT <= 0 {
				a.Say(words, 3)
			}
			a.NPC.magicWhy = "used " + mv.Name + " for an everyday need"
			return true
		}
		switch mv.Kit {
		case "heal":
			// someone near is hurt: they see to them
			for _, t := range w.targetsIn(a, a.X, a.Y, math.Max(mv.B, 1)*TS+TS) {
				if t.MaxHP > 0 && t.HP < t.MaxHP*0.6 && allyOf(a, t) {
					for_ = t
					return cast(t.X-a.X, t.Y-a.Y, pickStr(w, "Hold still. This'll help.", "Let me see to that.", "There. Better?"))
				}
			}
			if a.HP < a.MaxHP*0.6 {
				return cast(1, 0, "")
			}
		case "water", "grow":
			// a farmer, or anyone tending a garden, by day: the crops about them
			if !day || a.Map != w.Over {
				continue
			}
			dry := 0
			for _, o := range a.Map.Objects {
				if o.Kind == OCrop && !o.Hidden && !o.Lit && dist(o.X, o.Y, a.X, a.Y) < math.Max(mv.B, 1)*TS+TS {
					dry++
				}
			}
			if dry >= 2 && (a.NPC.Role == RoleFarmer || a.NPC.Role == RoleHerbalist || dry >= 4) {
				return cast(1, 0, pickStr(w, "*water gathers from nowhere and soaks the rows*", "*green shoots stir under her hands*", "Drink up."))
			}
		case "ignite":
			// home in the evening with a cold hearth
			if b := w.BuildingAt(a.Map, a.X, a.Y); b != nil && !day && !b.HearthLit && a.Map.Indoor {
				return cast(1, 0, "*a flame from a fingertip, and the hearth's going*")
			}
		case "light":
			if mv.St == "light" && !day && a.Map == w.Over && !a.hasFx("glow") && a.NPC.Act != nil && a.Moving {
				return cast(1, 0, "")
			}
		case "air":
			if w.Weather != nil && w.Weather.Rain > 0.3 && a.Map.Indoor {
				return cast(1, 0, "*a warm draught, and her clothes are dry*")
			}
		}
	}
	return false
}

// builderMagic: a builder whose power moves earth or stone puts it to the
// work, as their reserve allows: hours of hauling and setting done in
// moments (THREADS §43, the magical builder).
func (w *World) builderMagic(a *Actor) (float64, string) {
	n := a.NPC
	if n == nil || !n.Magic.Awake {
		return 0, ""
	}
	pw := powerByID[n.Magic.Power]
	if pw == nil {
		return 0, ""
	}
	for k := w.moveStage(a); k >= 1; k-- {
		mv := &pw.Moves[k-1]
		// Earth Creation raises and shapes the stone; Gravity lightens it
		earthy := mv.Kit == "dig" || mv.has("wall") || mv.has("dig") || mv.has("build") || (mv.Kit == "legacy" || mv.Kit == "legacy2") && pw.Aff[0] == AffStone
		if !earthy || a.MP < mv.Cost*2 {
			continue
		}
		a.MP -= mv.Cost * 2
		n.magicWhy = "used " + mv.Name + " at the building site"
		return 3, fmt.Sprintf("set the stone with %s, and the walls went up faster", mv.Name)
	}
	return 0, ""
}

// windAboard: someone on the voyage (you, or a passenger) with a power that
// can fill the sails, and the reserve to: the magical sailor (THREADS §43).
// They use it only when the wind has really failed.
func (w *World) windAboard(j *Journey) (*Actor, string) {
	var who []*Actor
	who = append(who, w.Player)
	for _, id := range j.Passengers {
		if a := w.actorByID(id); a != nil {
			who = append(who, a)
		}
	}
	for _, a := range who {
		var pw *PowerDef
		stage := 0
		switch {
		case a.P != nil:
			pw, stage = w.knownPower(a), w.moveStage(a)
		case a.NPC != nil && a.NPC.Magic.Awake:
			pw, stage = powerByID[a.NPC.Magic.Power], a.NPC.Magic.Stage
		}
		if pw == nil {
			continue
		}
		for k := 1; k <= stage; k++ {
			mv := &pw.Moves[k-1]
			if (mv.has("sail") || mv.Kit == "air" || mv.Kit == "push" || mv.Kit == "pull" && pw.Aff[0] == AffGale || (mv.Kit == "legacy" || mv.Kit == "legacy2") && pw.Aff[0] == AffGale) && a.MP >= mv.Cost*3 {
				a.MP -= mv.Cost * 3 // a day's sailing on it
				return a, mv.Name
			}
		}
	}
	return nil, ""
}
