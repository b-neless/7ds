package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The Seven Threads (THREADS). Magic is rare. An affinity (Flame, Frost,
// Wind, Stone, Lightning, Radiance, Unthread) is not a power: someone with
// the potential for magic and an affinity, once awakened, has one
// personal power from the catalogue (threads_cat.go), compatible with
// their thread. Each power has exactly three moves:
//
//	Move I   foundation: accessible, often useful outside a fight (key N)
//	Move II  advancement (Q)
//	Move III mastery: needs real mastery (F)
//
// Every move is one of a set of real effects ("kits"), each resolved in
// the world: fire enters the fire system, ice freezes water, water fills
// flasks and waters crops, crops grow, walls rise, weather turns,
// creatures calm, statuses change how people move, fight and cast.
//
// The six spells the game began with are the first powers of their
// threads (Flame is Blaze, Frost is Frost Fang, Wind is Tempest, Stone is
// Earth Creation, Lightning is Thunderbolt, Radiance is Solar Dawn), and
// their old casting is kept exactly as it was: a life from an older save
// casts as it did.

// MoveDef: one of a power's three moves.
type MoveDef struct {
	Name     string
	Kit      string  // the effect it is (see castKit)
	Cost     float64 // mana
	CD       float64 // seconds before it can be cast again
	A, B     float64 // the kit's numbers (damage, radius, magnitude...)
	St       string  // a status, weather, mode or form
	Dur      float64 // seconds
	Tags     string  // what else it does: ignite, freeze, extinguish, water...
	Desc     string
	tagSet   map[string]bool
	PowerID  int
	Index    int // 0..2
	stageReq int
}

func (m *MoveDef) has(tag string) bool { return m.tagSet[tag] }

// PowerDef: one of the 69 powers.
type PowerDef struct {
	ID     int
	Name   string
	Class  string
	Aff    []Affinity
	Tier   float64 // how often it's someone's power: 3 common, 1 rare, 0.2 exceptional, 0 unique
	Uses   string  // what people use it for
	Limits string
	Moves  [3]MoveDef
}

var Powers []*PowerDef
var powerByID = map[int]*PowerDef{}

func indexPowers() {
	for _, p := range Powers {
		powerByID[p.ID] = p
		for i := range p.Moves {
			m := &p.Moves[i]
			m.PowerID, m.Index, m.stageReq = p.ID, i, []int{0, 0, 2}[i]
			m.tagSet = map[string]bool{}
			for _, t := range strings.Split(m.Tags, ",") {
				if t = strings.TrimSpace(t); t != "" {
					m.tagSet[t] = true
				}
			}
		}
	}
}

// Enchant: magic worked into something carried (threads_fx.go).
type Enchant struct {
	Item  ItemID
	Bonus float64
	Until float64 // the absolute minute it fades (0: for good)
}

// legacyPower: the power each thread's original spells belong to.
var legacyPower = map[Affinity]int{AffEmber: 1, AffFrost: 3, AffGale: 7, AffStone: 10, AffSpark: 5, AffRadiance: 21, AffUnthread: 91}

func powerOfID(id int) *PowerDef { return powerByID[id] }

// powerOf: someone's personal power (nil if they have none, or it's still
// asleep).
func (w *World) powerOf(a *Actor) *PowerDef {
	switch {
	case a == nil:
		return nil
	case a.P != nil:
		if a.P.Gift == giftNone {
			return nil
		}
		w.ensurePower(a)
		return powerByID[a.P.Power]
	case a.NPC != nil:
		if !a.NPC.Magic.Awake {
			return nil
		}
		return powerByID[a.NPC.Magic.Power]
	}
	return nil
}

// ensurePower: a gifted life's personal power, settled. A life born into
// the world has its own expression of its thread, fixed from birth (and
// unknown to it until it's found); a life made by hand, or carried over from
// before the Seven Threads were set down, has its thread's first power, so
// it keeps the spells it had.
func (w *World) ensurePower(a *Actor) {
	p := a.P
	if p == nil || p.Gift == giftNone || p.Power != 0 && powerByID[p.Power] != nil {
		return
	}
	if bornInWorld(a) {
		p.Power = choosePower(p.Aff, fmt.Sprintf("life:%d:%d", w.Seed, a.ID))
		return
	}
	p.Power = legacyPower[p.Aff]
}

// moveStage: how many of the three moves someone can use.
func (w *World) moveStage(a *Actor) int {
	if a.P != nil {
		if masteryLevel(a.P.Mastery) >= 2 {
			return 3
		}
		return 2
	}
	if a.NPC != nil {
		return min(3, max(1, a.NPC.Magic.Stage))
	}
	return 0
}

// compatiblePowers: those a thread can give rise to, not the unique ones.
func compatiblePowers(aff Affinity) []*PowerDef {
	var out []*PowerDef
	for _, p := range Powers {
		if p.Tier <= 0 {
			continue
		}
		for _, x := range p.Aff {
			if x == aff {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

// choosePower: the personal power a gift of this thread awakens as,
// weighted by how common each is. Fixed by the key, so it's the same in
// every telling of this world.
func choosePower(aff Affinity, key string) int {
	ps := compatiblePowers(aff)
	if len(ps) == 0 {
		return legacyPower[aff]
	}
	total := 0.0
	for _, p := range ps {
		total += p.Tier
	}
	r := hash01("power:"+key) * total
	for _, p := range ps {
		r -= p.Tier
		if r <= 0 {
			return p.ID
		}
	}
	return ps[len(ps)-1].ID
}

// --------------------------------------------------------------------------
// Statuses: what magic does to people, a while at a time.

type magicFx struct {
	T   float64 // seconds left
	Mag float64
	Src int
	acc float64 // toward its next second
}

// addFx puts a status on someone (the longer of the two if it's there).
func (w *World) addFx(a *Actor, st string, dur, mag float64, src *Actor) {
	if a.Fx == nil {
		a.Fx = map[string]*magicFx{}
	}
	sid := 0
	if src != nil {
		sid = src.ID
	}
	if f := a.Fx[st]; f != nil {
		f.T, f.Mag, f.Src = math.Max(f.T, dur), math.Max(f.Mag, mag), sid
		return
	}
	a.Fx[st] = &magicFx{T: dur, Mag: mag, Src: sid}
	switch st {
	case "invis":
		a.Invisible = math.Max(a.Invisible, 0.5)
	case "root":
		a.Cb.Slow = math.Max(a.Cb.Slow, dur)
	}
}

func (a *Actor) fx(st string) *magicFx {
	if a.Fx == nil {
		return nil
	}
	return a.Fx[st]
}

func (a *Actor) hasFx(st string) bool { return a.fx(st) != nil }

// fxTick, every frame: statuses run down; some act as they go, a second
// at a time (taken in a fixed order, so a world plays the same each time).
func (w *World) fxTick(dt float64) {
	for _, a := range w.Actors {
		if a.castWind != nil {
			w.windTick(a, dt)
		}
		for i := range a.Cb.MoveCD {
			if a.Cb.MoveCD[i] > 0 {
				a.Cb.MoveCD[i] -= dt
			}
			if a.Cb.LawCD[i] > 0 {
				a.Cb.LawCD[i] -= dt
			}
		}
		if len(a.Fx) == 0 {
			continue
		}
		keys := make([]string, 0, len(a.Fx))
		for k := range a.Fx {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			f := a.Fx[k]
			if f == nil {
				continue
			}
			f.T -= dt
			f.acc += dt
			tick := f.acc >= 1
			if tick {
				f.acc--
			}
			switch k {
			case "regen":
				if a.HP > 0 && !a.KO {
					a.HP = math.Min(a.MaxHP, a.HP+f.Mag*dt)
				}
			case "poison", "corrode", "bleed", "burn":
				if tick && !a.KO {
					if k == "poison" && a.hasFx("antivenom") {
						break // Venom Sense: it doesn't take
					}
					if k == "burn" && a.Swimming {
						delete(a.Fx, k) // the water puts it out
						continue
					}
					w.fxHurt(w.actorByID(f.Src), a, math.Max(1, f.Mag), k)
				}
			case "root":
				a.Cb.Slow = math.Max(a.Cb.Slow, 0.1)
			case "steady":
				a.Cb.Stun = 0 // Unbroken Will: nothing stuns you
			case "lifeless":
				a.HP = math.Min(a.HP, a.MaxHP*0.25) // Peace's Judgement
			case "fear":
				if a.NPC != nil && tick {
					a.NPC.Emo.Fear = math.Min(1, a.NPC.Emo.Fear+0.2)
					if src := w.actorByID(f.Src); src != nil && src.Map == a.Map && (a.NPC.Act == nil || a.NPC.Act.Kind != ActFlee) {
						w.SetActivity(a, w.planFlee(a, src.X, src.Y))
					}
				}
			case "invis":
				a.Invisible = math.Max(a.Invisible, 0.2)
			case "nullfield":
				if tick {
					for _, t := range w.targetsIn(a, a.X, a.Y, f.Mag*TS) {
						w.addFx(t, "nulled", 1.5, 1, a) // Null Dominion: no magic works near you
					}
				}
			case "truth2":
				if tick {
					// Clear Discernment: illusions and hiding magic near you fail
					for _, t := range w.targetsIn(a, a.X, a.Y, 6*TS) {
						if t.hasFx("invis") || t.hasFx("disguise") || t.hasFx("fade") {
							delete(t.Fx, "invis")
							delete(t.Fx, "disguise")
							delete(t.Fx, "fade")
							t.Invisible = 0
							if a == w.Player {
								w.Float(t.Map, t.X, t.Y-40, "Seen through", 0xe0e0ff)
							}
						}
					}
				}
			}
			if f.T <= 0 {
				delete(a.Fx, k)
				w.fxEnded(a, k, f)
			}
		}
	}
}

// fxEnded: what's left when a status goes.
func (w *World) fxEnded(a *Actor, k string, f *magicFx) {
	switch {
	case k == "transform" || strings.HasPrefix(k, "form:"):
		w.endForm(a)
	case k == "exhaust":
		// Maximum Drive: everything the body had, and now it's gone
		a.St = 0
		if a.P != nil {
			a.P.Needs.Energy = math.Max(0, a.P.Needs.Energy-15)
			if a == w.Player {
				w.Toast("It drains out of you all at once. You're spent.", 0xc0c0d0)
			}
		}
	case k == "invis" && a.Invisible > 0 && a.Invisible < 1:
		a.Invisible = 0
	}
}

// fxHurt: a second's harm from a lingering status: poison, a burn, a
// wound that won't close. Not a fresh blow, so it doesn't stagger or count
// as a new attack; it can still bring someone down.
func (w *World) fxHurt(src, t *Actor, dmg float64, why string) {
	if t.Removed || t.KO || t.Horse != nil || t.Cart != nil || t.Boat != nil || t.Pet != nil && (src == nil || src.Mon == nil) {
		return
	}
	if t == w.Player && w.Admin.On(CheatGod) {
		return
	}
	if t.hasFx("undying") && t.HP-dmg < 1 {
		dmg = math.Max(0, t.HP-1)
	}
	t.HP -= dmg
	col := map[string]uint32{"poison": 0x90d060, "corrode": 0xb0c060, "bleed": 0xd04040, "burn": 0xff8040}[why]
	w.Float(t.Map, t.X, t.Y-36, itoa(int(math.Ceil(dmg))), col)
	if t.HP <= 0 {
		w.knockOut(src, t)
	}
}

// fxSpeed: how magic changes someone's pace (1 = unchanged).
func fxSpeed(a *Actor) float64 {
	k := 1.0
	if f := a.fx("haste"); f != nil {
		k *= 1 + f.Mag
	}
	if a.hasFx("root") {
		k *= 0.05
	}
	if a.hasFx("heavy") {
		k *= 0.55
	}
	if a.hasFx("agony") {
		k *= 0.6
	}
	if a.hasFx("stone") {
		k = 0
	}
	if f := a.fx("skin"); f != nil && f.Mag >= 0.5 {
		k *= 0.85 // stone and iron are heavy
	}
	if a.hasFx("crisis") && a.MaxHP > 0 && a.HP/a.MaxHP < 0.7 {
		k *= 1.2
	}
	if a.hasFx("form:wolf") {
		k *= 1.5
	}
	if a.hasFx("form:bear") {
		k *= 1.1
	}
	return k
}

// fxMight: how much harder someone hits (1 = unchanged).
func (w *World) fxMight(a *Actor) float64 {
	if a == nil || len(a.Fx) == 0 {
		return 1
	}
	k := 1.0
	if f := a.fx("might"); f != nil {
		k *= 1 + f.Mag
	}
	if f := a.fx("edge"); f != nil {
		k *= 1 + f.Mag
	}
	if a.hasFx("weaken") || a.hasFx("hex") || a.hasFx("curse") || a.hasFx("malediction") || a.hasFx("hollowsick") || a.hasFx("agony") {
		k *= 0.7
	}
	if a.hasFx("oathcurse") {
		k *= 0.6
	}
	if a.MaxHP > 0 {
		hurt := 1 - a.HP/a.MaxHP
		if a.hasFx("crisis") && hurt > 0.3 {
			k *= 1.3 // Crisis Instinct: only while you're really hurt
		}
		if a.hasFx("crisis2") {
			k *= 1 + 1.2*hurt // Rising Crisis: the worse it is, the stronger
		}
		if a.hasFx("crisis3") {
			k *= 2 // Final Crisis
		}
	}
	if f := a.fx("combo"); f != nil {
		k *= 1 + f.Mag*float64(min(a.Cb.Combo, 10))
	}
	if a.hasFx("sunshine") || a.hasFx("highnoon") {
		k *= 1 + w.sunPower(a)
	}
	if a.hasFx("form:bear") {
		k *= 1.5
	}
	return k
}

// sunPower: Sunshine's strength from the sun's height: nothing at night or
// under a roof, most at noon under an open sky, less through cloud.
func (w *World) sunPower(a *Actor) float64 {
	if a.Map == nil || a.Map.Indoor || a.Map.Under {
		return 0
	}
	d := math.Max(0, (w.Daylight()-0.35)/0.65)
	k := 1.0
	if a.hasFx("highnoon") {
		k = 1.6 // High Noon: the whole of it
	}
	cloud := 0.0
	if w.Weather != nil {
		cloud = math.Min(0.6, w.Weather.Cloud*0.4+w.Weather.Rain*0.4)
	}
	return 0.9 * k * d * (1 - cloud)
}

// fxGuard: magic that protects; true if the hit is wholly turned aside.
func (w *World) fxGuard(src, t *Actor, dmg *float64, magic bool) bool {
	if len(t.Fx) == 0 {
		return false
	}
	if t.hasFx("aegis_all") || magic && (t.hasFx("aegis_magic") || t.hasFx("nulled")) || !magic && t.hasFx("aegis_phys") {
		w.Float(t.Map, t.X, t.Y-40, "Warded", 0xfff0b0)
		return true
	}
	if w.fxDepth > 0 {
		return false // a reversal isn't itself reversed
	}
	if f := t.fx("reflect"); f != nil && magic && src != nil && src != t {
		w.Float(t.Map, t.X, t.Y-40, "Reflected", 0xd0b0ff)
		back := *dmg * f.Mag
		delete(t.Fx, "reflect") // a reversal answers one blow
		w.fxDepth++
		w.Damage(t, src, back, 0, 0, 60, true)
		w.fxDepth--
		return true
	}
	if f := t.fx("absorb"); f != nil && magic {
		t.MP = math.Min(t.MaxMP, t.MP+*dmg*f.Mag)
		w.Float(t.Map, t.X, t.Y-40, "Absorbed", 0xc0c8ff)
		delete(t.Fx, "absorb")
		return true
	}
	if f := t.fx("counter"); f != nil && !magic && src != nil && src != t {
		w.fxDepth++
		w.Damage(t, src, *dmg*math.Max(0.3, f.Mag), 0, 0, 80, false) // Counter: the blow answered
		w.fxDepth--
	}
	if f := t.fx("spiral"); f != nil && !magic {
		*dmg *= 1 - f.Mag
	}
	if f := t.fx("skin"); f != nil {
		*dmg *= 1 - math.Min(0.9, f.Mag)
	}
	if t.hasFx("undying") && t.HP-*dmg < 1 {
		*dmg = math.Max(0, t.HP-1) // will not fall while it holds
	}
	return false
}

// --------------------------------------------------------------------------
// Casting

// CastMove casts move k (1-3) of someone's power toward (ax, ay).
func (w *World) CastMove(a *Actor, k int, ax, ay float64) string {
	if k < 1 || k > 3 {
		return ""
	}
	pw := w.powerOf(a)
	if a.P != nil {
		if pw == nil {
			return w.Cast(a, k == 3, ax, ay) // the refusals say why: no gift, asleep, spent
		}
		// a move that is one of the thread's first spells is cast as it
		// always was (magic.go), by someone of that thread
		if kit := pw.Moves[k-1].Kit; (kit == "legacy" || kit == "legacy2") && pw.Aff[0] == a.P.Aff {
			if k > w.moveStage(a) {
				return fmt.Sprintf("%s needs more mastery than you have yet.", pw.Moves[k-1].Name)
			}
			if a.Cb.MoveCD[k-1] > 0 {
				return ""
			}
			if a.hasFx("nulled") || a.hasFx("silence") || a.hasFx("sealed") || a.hasFx("stone") {
				return "The magic won't come together here."
			}
			mp := a.MP
			msg := w.Cast(a, kit == "legacy2", ax, ay)
			if a.MP < mp {
				a.Cb.MoveCD[k-1] = pw.Moves[k-1].CD
			}
			return msg
		}
	}
	if pw == nil {
		return "You have no power to call on."
	}
	mv := &pw.Moves[k-1]
	if a.P != nil {
		if w.inBout(a) {
			w.boutFoul(w.tourneyToday(), a, "used magic in the ring")
			return "Magic in the ring is against the rules. You're disqualified."
		}
		if bornInWorld(a) && (!a.P.MagicKnown || !w.can(a, CapCast)) {
			return "You reach for something inside you, and find nothing you know how to use."
		}
		if msg := w.castBlocked(a); msg != "" {
			return msg
		}
		w.hobby("magic", 0.2)
	}
	if a.hasFx("nulled") || a.hasFx("silence") || a.hasFx("silence2") || a.hasFx("sealed") || a.hasFx("stone") {
		return "The magic won't come together here."
	}
	if k > w.moveStage(a) {
		return fmt.Sprintf("%s needs more mastery than you have yet.", mv.Name)
	}
	cost := mv.Cost
	if a.P != nil {
		cost *= []float64{1, 1.15, 1.3, 1}[min(max(a.P.Gift, 0), 3)]
		if a.P.Weapon == IStaff && a.Inv.Count(IStaff) > 0 {
			cost *= 0.8
		}
	}
	if a.Cb.MoveCD[k-1] > 0 {
		return ""
	}
	if a.P != nil && !a.P.Codex["first-move:"+mv.Name] {
		defer func() {
			if a.Cb.MoveCD[k-1] > 0 && !a.P.Codex["first-move:"+mv.Name] {
				a.P.Codex["first-move:"+mv.Name] = true
				w.magicLog(a, "First used "+mv.Name+".")
			}
		}()
	}
	if a.MP < cost {
		w.Float(a.Map, a.X, a.Y-40, "Not enough mana", 0x80a0ff)
		return ""
	}
	if a.Seat != nil {
		w.StandUp(a)
	}
	l := math.Hypot(ax, ay)
	if l < 0.01 {
		ax, ay = dirVec(a.Dir)
		l = 1
	}
	ax, ay = ax/l, ay/l
	if k == 3 && !a.castReady {
		// a mastery move takes a moment to gather; a blow before it's
		// cast breaks it (THREADS §29)
		if a.castWind == nil {
			a.castWind = &pendingCast{K: k, AX: ax, AY: ay, T: 0.5, At: a.castAt, Foe: a.castFoe, Cost: cost}
			a.PlayAnim(AnCast, HNone, 0.5)
			w.Emit(a.Map, PMagic, a.X, a.Y-16, 8, 10, AffColor[pw.Aff[0]])
		}
		return ""
	}
	msg, ok := w.castKit(a, pw, mv, ax, ay)
	if !ok {
		return msg
	}
	a.MP -= cost
	if a.MaxMP > 0 && a.MP < a.MaxMP*0.15 {
		w.lawEvent("overexert", a, nil) // the Law of Rest (threads_laws.go)
	}
	if a.P != nil {
		w.spendMana(a)
		w.Grow(a, "arcana", 0.02, 0)
		w.Grow(a, "mastery", 0.3, 0)
		a.P.Glow, a.P.GlowC = 1, AffColor[pw.Aff[0]]
	}
	a.Cb.MoveCD[k-1] = mv.CD
	if a.NPC != nil {
		w.sawCast(a, mv) // seen, it's known (threads_talk.go)
	} else if a == w.Player {
		w.seenCasting(a)
	}
	a.FaceToward(a.X+ax, a.Y+ay)
	a.PlayAnim(AnCast, HNone, 0.35)
	w.Broadcast(&Stimulus{Kind: StSpell, Map: a.Map, X: a.X, Y: a.Y, Radius: 10 * TS, Actor: a, Severity: math.Min(1, 0.2+mv.Cost/60), NeedLOS: true})
	w.questEvent("cast", "")
	return msg
}

// magicPower: the caster's strength.
func (w *World) magicPower(a *Actor) float64 {
	if a.P != nil {
		return w.spellPower(a)
	}
	if a.NPC != nil {
		return 0.6 + a.NPC.Magic.Potential*0.8 + a.NPC.Magic.Control*0.4
	}
	return 1
}

// targetsIn: living others within r of (x, y) on the caster's map.
func (w *World) targetsIn(a *Actor, x, y, r float64) []*Actor {
	var out []*Actor
	for _, t := range w.Actors {
		if t == a || t.Map != a.Map || t.Removed || t.KO || t.Horse != nil || t.Cart != nil || t.Boat != nil {
			continue
		}
		if dist(t.X, t.Y, x, y) < r {
			out = append(out, t)
		}
	}
	return out
}

// inCone: others ahead of the caster within r tiles and the cone.
func (w *World) inCone(a *Actor, ax, ay, r, cosw float64) []*Actor {
	var out []*Actor
	for _, t := range w.targetsIn(a, a.X, a.Y, r) {
		dx, dy := t.X-a.X, t.Y-a.Y
		d := math.Hypot(dx, dy) + 0.01
		if (dx*ax+dy*ay)/d > cosw {
			out = append(out, t)
		}
	}
	return out
}

// nearestAhead: the nearest other in front of the caster. A creature at
// someone's feet doesn't take what was meant for the person standing there:
// between a person and an animal about as near, it's the person.
func (w *World) nearestAhead(a *Actor, ax, ay, r float64) *Actor {
	var best *Actor
	bd := r + 12
	for _, t := range w.inCone(a, ax, ay, r, 0.5) {
		d := dist(t.X, t.Y, a.X, a.Y)
		if !allyOf(a, t) && t.Mon == nil {
			d += 12 // a beast, a bird
		}
		if d < bd {
			best, bd = t, d
		}
	}
	return best
}

// aimTarget: whom a single-target move goes to: the one a villager means it
// for, if they're in reach; otherwise the nearest in front.
func (w *World) aimTarget(a *Actor, ax, ay, r float64) *Actor {
	if t := a.castFoe; t != nil && t.Map == a.Map && !t.Removed && dist(t.X, t.Y, a.X, a.Y) < r {
		return t
	}
	return w.nearestAhead(a, ax, ay, r)
}

// allyOf: whether t is on a's side: people, not beasts or monsters.
func allyOf(a, t *Actor) bool {
	return t.Mon == nil && t.Wild == nil && t.Kind != KWolf && t.Wolf == nil
}

// hitWith: damage and a status, as magic.
func (w *World) hitWith(a, t *Actor, dmg float64, mv *MoveDef, kx, ky, knock float64) {
	if dmg > 0 {
		w.Damage(a, t, dmg*w.fxMight(a), kx, ky, knock, true)
	}
	if mv.St != "" && mv.Dur > 0 && !t.KO {
		switch mv.St {
		case "stun":
			t.Cb.Stun = math.Max(t.Cb.Stun, mv.Dur)
		case "slow", "chill":
			t.Cb.Slow = math.Max(t.Cb.Slow, mv.Dur)
		default:
			mag := 1.0
			if mv.St == "poison" || mv.St == "corrode" {
				mag = math.Max(1, mv.A*0.25)
			}
			w.addFx(t, mv.St, mv.Dur, mag, a)
		}
	}
	if t.NPC != nil && a != nil {
		w.spellHit(a, t)
	}
}

// envAt: what a move does to the ground about a point.
func (w *World) envAt(a *Actor, mv *MoveDef, x, y, r float64) {
	m := a.Map
	tx, ty := int(x)/TS, int(y)/TS
	rt := int(math.Max(0, r/TS))
	for yy := ty - rt; yy <= ty+rt; yy++ {
		for xx := tx - rt; xx <= tx+rt; xx++ {
			if (xx-tx)*(xx-tx)+(yy-ty)*(yy-ty) > rt*rt+1 {
				continue
			}
			if mv.has("ignite") {
				w.Ignite(m, xx, yy)
			}
			if mv.has("freeze") && m.At(xx, yy).IsWater() {
				w.Freeze(m, xx, yy)
			}
		}
	}
	if mv.has("extinguish") || mv.has("water") {
		for _, f := range w.Fires {
			fx, fy := tileCenter(f.TX, f.TY)
			if f.Map == m && dist(fx, fy, x, y) < r+TS {
				f.Life = 0
				w.Emit(m, PSteam, fx, fy, 6, 4, 0xf0f0f0)
			}
		}
	}
}

// castKit: the move's effect. False if it couldn't be done (and why).
func (w *World) castKit(a *Actor, pw *PowerDef, mv *MoveDef, ax, ay float64) (string, bool) {
	pwr := w.magicPower(a)
	col := AffColor[pw.Aff[0]]
	m := a.Map
	px, py := a.X+ax*3*TS, a.Y+ay*3*TS // the point aimed at (the aim, three tiles on)
	if a.castAt != nil {
		px, py = a.castAt[0], a.castAt[1] // a point chosen with the mouse
		a.castAt = nil
	}
	switch mv.Kit {
	case "bolt":
		kind := projPlain // a bolt of force: it doesn't set things alight
		switch {
		case mv.has("ignite") || mv.St == "burn":
			kind = 0 // fire: it catches where it lands
		case pw.Aff[0] == AffFrost:
			kind = 1 // ice: it freezes water it crosses
		case pw.Aff[0] == AffRadiance:
			kind = 5 // light: it burns corruption
		}
		w.shoot(a, kind, ax, ay, mv.B, mv.A*pwr*w.fxMight(a), 4, col)
		if pr := w.lastProj(); pr != nil {
			pr.St, pr.StDur = mv.St, mv.Dur
			if mv.has("seek") {
				pr.Seek = true
			}
		}
		w.Sound(soundFor(pw), a)
	case "fan":
		for i := -1; i <= 1; i++ {
			ang := math.Atan2(ay, ax) + float64(i)*0.3
			kind := projPlain
			if mv.has("ignite") || mv.St == "burn" {
				kind = 0
			}
			w.shoot(a, kind, math.Cos(ang), math.Sin(ang), 240, mv.A*pwr*w.fxMight(a), 4, col)
			if pr := w.lastProj(); pr != nil {
				pr.St, pr.StDur, pr.Seek = mv.St, mv.Dur, mv.has("seek")
			}
		}
		w.Sound(soundFor(pw), a)
	case "cone":
		for _, t := range w.inCone(a, ax, ay, mv.B*TS, 0.55) {
			if w.spares(a, t) {
				continue
			}
			w.hitWith(a, t, mv.A*pwr, mv, ax, ay, 160)
		}
		for i := 1; i <= int(mv.B); i++ {
			w.Emit(m, PMagic, a.X+ax*float64(i)*TS, a.Y+ay*float64(i)*TS, 6, 3, col)
		}
		w.envAt(a, mv, a.X+ax*mv.B*TS/2, a.Y+ay*mv.B*TS/2, mv.B*TS/2)
		w.Sound(soundFor(pw), a)
	case "nova", "orbit":
		r := math.Max(mv.B, 1.5) * TS
		for _, t := range w.targetsIn(a, a.X, a.Y, r) {
			if mv.A > 0 && w.spares(a, t) {
				continue // a villager's magic spares people on their side
			}
			dx, dy := t.X-a.X, t.Y-a.Y
			d := math.Hypot(dx, dy) + 0.01
			w.hitWith(a, t, mv.A*pwr, mv, dx/d, dy/d, 140)
		}
		w.Emit(m, PRing, a.X, a.Y, 0, 1, col)
		w.envAt(a, mv, a.X, a.Y, r)
		w.Sound(soundFor(pw), a)
	case "blast", "cloud", "storm":
		r := math.Max(mv.B, 1) * TS
		strikes := 1
		if mv.Kit == "storm" {
			strikes = 4
		}
		for s := 0; s < strikes; s++ {
			cx, cy := px, py
			if strikes > 1 {
				cx += (hash01(fmt.Sprint("st", w.Tick, s)) - 0.5) * r
				cy += (hash01(fmt.Sprint("st2", w.Tick, s)) - 0.5) * r
			}
			for _, t := range w.targetsIn(a, cx, cy, r) {
				if w.spares(a, t) {
					continue
				}
				dx, dy := t.X-cx, t.Y-cy
				d := math.Hypot(dx, dy) + 0.01
				w.hitWith(a, t, mv.A*pwr/float64(strikes)*2, mv, dx/d, dy/d, 120)
			}
			kind := PMagic
			if mv.Kit == "cloud" {
				kind = PMist
			}
			w.Emit(m, kind, cx, cy, 4, 8, col)
			w.envAt(a, mv, cx, cy, r/2)
			if mv.has("break") {
				w.breakNear(m, cx, cy, r)
			}
		}
		w.Shake = math.Max(w.Shake, mv.A/10)
		w.Sound(soundFor(pw), a)
	case "beam":
		for d := 1; d <= int(mv.B); d++ {
			x, y := a.X+ax*float64(d)*TS, a.Y+ay*float64(d)*TS
			w.Emit(m, PMagic, x, y, 4, 2, col)
			for _, t := range w.targetsIn(a, x, y, 18) {
				if !w.spares(a, t) {
					w.hitWith(a, t, mv.A*pwr, mv, ax, ay, 120)
				}
			}
			if mv.has("ignite") {
				w.Ignite(m, int(x)/TS, int(y)/TS)
			}
		}
		if mv.has("break") {
			w.breakNear(m, a.X+ax*mv.B*TS/2, a.Y+ay*mv.B*TS/2, mv.B*TS/2)
		}
		w.Flash = 0.2
		w.Sound(soundFor(pw), a)
	case "touch":
		t := w.aimTarget(a, ax, ay, 1.6*TS)
		if t == nil {
			return "There's nothing within reach.", false
		}
		w.hitWith(a, t, mv.A*pwr, mv, ax, ay, 40)
	case "heal":
		r := mv.B * TS
		healed := 0
		heal := func(t *Actor, amt float64) {
			if t.HP <= 0 && !t.KO {
				return
			}
			t.HP = math.Min(t.MaxHP, t.HP+amt)
			if t.KO && t.NPC != nil {
				t.KOT = math.Min(t.KOT, 1)
			}
			if mv.has("cure") || mv.has("mend") {
				delete(t.Fx, "poison")
				delete(t.Fx, "burn")
				delete(t.Fx, "bleed")
				if t.P != nil {
					t.P.Injury.Bleed, t.P.Injury.Burn = 0, 0
					if mv.has("mend") {
						t.P.Injury.Leg, t.P.Injury.Arm, t.P.Injury.Head = 0, 0, 0
					}
				}
			}
			w.Emit(t.Map, PStar, t.X, t.Y-16, 6, 8, col)
			healed++
		}
		if t := a.castFoe; t != nil && t != a && dist(t.X, t.Y, a.X, a.Y) < 2.5*TS {
			heal(t, mv.A*pwr) // the one who asked (threads_talk.go)
		} else {
			heal(a, mv.A*pwr)
		}
		if r > 0 {
			for _, t := range w.targetsIn(a, a.X, a.Y, r) {
				if allyOf(a, t) {
					heal(t, mv.A*pwr*0.8)
					if t.NPC != nil {
						t.NPC.R(a.ID).Aff += 2
					}
				}
			}
		}
		if mv.has("water") {
			w.envAt(a, mv, a.X, a.Y, r)
			w.waterCropsNear(a, r)
		}
		if mv.has("cheer") {
			// Hope Light: spirits lift with the wounds
			for _, t := range append(w.targetsIn(a, a.X, a.Y, math.Max(r, 3*TS)), a) {
				if t.NPC != nil {
					t.NPC.Emo.Happy = math.Min(1, t.NPC.Emo.Happy+0.3)
					t.NPC.Emo.Sad = math.Max(0, t.NPC.Emo.Sad-0.3)
					t.NPC.Emo.Fear = math.Max(0, t.NPC.Emo.Fear-0.3)
				}
				if t.P != nil {
					t.P.Needs.Energy = math.Min(100, t.P.Needs.Energy+8)
				}
				w.cheer(t, 20)
			}
		}
		w.Sound("light", a)
	case "regen":
		w.addFx(a, "regen", mv.Dur, mv.A*pwr, a)
	case "buff":
		mag := fxMag(mv)
		msg := ""
		switch mv.St {
		case "sunshine", "highnoon":
			if !w.sunUp(a) {
				return "There's no sun to draw on.", false
			}
		case "crisis", "crisis3":
			// it answers real danger, not a scratch (THREADS: no farming it)
			need := map[string]float64{"crisis": 0.7, "crisis3": 0.25}[mv.St]
			if a.MaxHP <= 0 || a.HP/a.MaxHP > need {
				return "You're not in danger enough for it to answer.", false
			}
			if mv.St == "crisis3" {
				a.St = a.MaxSt
				w.addFx(a, "haste", mv.Dur, 0.5, a)
			}
		case "antivenom":
			delete(a.Fx, "poison") // and what's in you already goes
		case "disguise":
			msg = "Your face settles into someone else's. Nobody who sees you will know you."
		case "truth", "truth2":
			msg = "You listen differently now: a lie will feel wrong."
		case "invis":
			msg = "You fade out of sight."
		}
		w.addFx(a, mv.St, mv.Dur, mag, a)
		w.buffTags(a, mv)
		w.Emit(m, PStar, a.X, a.Y-16, 8, 10, col)
		w.Sound("light", a)
		if msg != "" && a == w.Player {
			return msg, true
		}
	case "allybuff":
		mag := fxMag(mv)
		w.addFx(a, mv.St, mv.Dur, mag, a)
		n := 0
		for _, t := range w.targetsIn(a, a.X, a.Y, math.Max(mv.B, 2)*TS) {
			if allyOf(a, t) {
				w.addFx(t, mv.St, mv.Dur, mag, a)
				w.Emit(t.Map, PStar, t.X, t.Y-16, 4, 6, col)
				n++
			}
		}
		w.Sound("light", a)
		if n > 0 && a == w.Player {
			return fmt.Sprintf("%s settles on you and %d beside you.", mv.Name, n), true
		}
	case "debuff":
		t := w.aimTarget(a, ax, ay, math.Max(mv.B, 2)*TS)
		if t == nil {
			return "There's no one there.", false
		}
		w.hitWith(a, t, 0, mv, 0, 0, 0)
		w.Emit(m, PMagic, t.X, t.Y-16, 6, 8, col)
		w.Sound(soundFor(pw), a)
	case "blink", "dash", "leap":
		return w.magicMove(a, mv, ax, ay)
	case "passage":
		return w.passage(a, mv)
	case "pull", "push":
		r := math.Max(mv.B, 1.5) * TS
		cx, cy := a.X, a.Y
		if mv.Kit == "pull" {
			cx, cy = px, py
		}
		for _, t := range w.targetsIn(a, cx, cy, r) {
			if w.spares(a, t) {
				continue
			}
			dx, dy := t.X-cx, t.Y-cy
			d := math.Hypot(dx, dy) + 0.01
			if mv.Kit == "pull" {
				dx, dy = -dx, -dy
			}
			w.Damage(a, t, mv.A*pwr*0.3, dx/d, dy/d, 60*mv.A, true)
		}
		w.Emit(m, PDust, cx, cy, 4, 12, col)
		w.envAt(a, mv, cx, cy, r)
		w.Sound("whoosh", a)
	case "flurry":
		for _, t := range w.targetsIn(a, a.X, a.Y, 1.8*TS) {
			dx, dy := t.X-a.X, t.Y-a.Y
			d := math.Hypot(dx, dy) + 0.01
			wd := 8.0
			if wp := w.weaponOf(a); wp != nil {
				wd = wp.Dmg
			}
			for i := 0; i < 3; i++ {
				t.Iframe = 0 // three blows in a breath
				w.Damage(a, t, wd*0.6, dx/d, dy/d, 30, false)
			}
		}
		w.Sound("swing", a)
	case "snatch":
		return w.snatch(a, mv, ax, ay)
	case "drain":
		r := math.Max(mv.B, 2) * TS
		got := 0
		if mv.has("beaten") {
			// Essence Claim: only from someone already down
			for _, t := range w.Actors {
				if t == a || t.Map != a.Map || !t.KO || t.Removed || dist(t.X, t.Y, a.X, a.Y) > r {
					continue
				}
				w.addFx(t, "weaken", mv.Dur, 1, a)
				got = 1
				break
			}
			if got == 0 {
				return "There's no beaten foe here to draw from.", false
			}
		} else {
			for _, t := range w.inCone(a, ax, ay, r, -1) {
				if w.spares(a, t) {
					continue
				}
				w.addFx(t, "weaken", mv.Dur, 1, a)
				w.Emit(m, PMagic, t.X, t.Y-14, 4, 6, col)
				got++
				if mv.has("one") {
					break // Strength Snatch: one at a time
				}
			}
		}
		if got == 0 {
			return "There's no one to draw from.", false
		}
		w.addFx(a, "might", mv.Dur, mv.A*float64(min(got, 3)), a)
		w.Sound("zap", a)
	case "mark":
		t := w.aimTarget(a, ax, ay, mv.B*TS)
		if t == nil {
			return "Nothing to mark.", false
		}
		w.addFx(t, "marked", mv.Dur, 1, a)
		a.markTarget = t
	case "ignite":
		// a small, held flame: it lights what's made to burn (a candle, a
		// lamp, a hearth, a campfire) and singes, but it doesn't set the
		// grass going (THREADS: enough for a candle, not a wildfire)
		x, y := a.X+ax*mv.B*TS*0.6, a.Y+ay*mv.B*TS*0.6
		lit := w.lightNear(a, x, y)
		for _, t := range w.targetsIn(a, x, y, 14) {
			w.hitWith(a, t, mv.A*pwr, mv, ax, ay, 20)
		}
		if mv.has("heat") {
			w.addFx(a, "warmth", 180, 4, a) // warm hands, and warmth about you
			if a.P != nil {
				a.P.Wet = math.Max(0, a.P.Wet-0.15)
			}
		}
		w.Emit(m, PEmber, x, y, 4, 8, col)
		w.Sound("fire", a)
		if lit != "" {
			return lit, true
		}
	case "freeze":
		x, y := a.X+ax*TS*1.5, a.Y+ay*TS*1.5
		w.Freeze(m, int(x)/TS, int(y)/TS)
		for _, t := range w.targetsIn(a, x, y, 18) {
			w.hitWith(a, t, mv.A*pwr, mv, ax, ay, 20)
		}
		w.preserveFood(a)
		w.Emit(m, PMagic, x, y, 4, 8, col)
		w.Sound("ice", a)
	case "water":
		n := w.fillFlasks(a, int(mv.A))
		w.envAt(a, mv, a.X, a.Y, math.Max(mv.B, 1)*TS)
		watered := w.waterCropsNear(a, math.Max(mv.B, 1)*TS)
		w.Emit(m, PSplash, a.X+ax*TS, a.Y+ay*TS, 0, 10, 0xc0e0ff)
		w.Sound("splash", a)
		if n == 0 && watered == 0 && mv.B == 0 {
			return "Water runs from your hands and soaks away. (Carry an empty flask to fill.)", true
		}
	case "grow":
		n := w.growNear(a, mv.A, mv.B*TS)
		if mv.St == "grove" {
			for _, t := range w.targetsIn(a, a.X, a.Y, mv.B*TS) {
				if !allyOf(a, t) {
					w.addFx(t, "root", 3, 1, a)
				}
			}
		}
		w.Emit(m, PLeaf, a.X, a.Y, 6, 14, 0x60c060)
		if n == 0 && mv.St != "grove" {
			return "There's nothing growing here to help.", true
		}
	case "dig":
		x, y := a.X+ax*TS, a.Y+ay*TS
		w.Emit(m, PDebris, x, y, 2, 8, 0xa08a6a)
		w.digAt(a, x, y)
		w.Sound("rumble", a)
	case "air":
		// a steady current: dries you, cools you, clears smoke about you
		if a.P != nil {
			a.P.Wet = 0
			a.P.heatLoad = math.Max(0, a.P.heatLoad-0.3)
		}
		for i := len(w.Parts) - 1; i >= 0; i-- {
			if pt := w.Parts[i]; pt.Kind == PSmoke && pt.Map == m && dist(pt.X, pt.Y, a.X, a.Y) < 3*TS {
				pt.Life = 0
			}
		}
		w.Emit(m, PDust, a.X+ax*TS, a.Y+ay*TS, 6, 10, 0xe0f0e8)
		w.Sound("whoosh", a)
	case "weather":
		return w.callWeather(a, mv)
	case "light":
		if msg := w.lightField(a, mv, px, py); msg != "" {
			return msg, true
		}
	case "sound":
		w.soundMagic(a, mv, px, py)
	case "command":
		return w.commandCreatures(a, mv)
	case "swarm":
		w.addSwarm(a, px, py, mv)
	case "transform":
		w.beginForm(a, mv.St, mv.Dur)
	case "null":
		n := 0
		if mv.St == "nulled" {
			// a field that goes with you: other people's magic falls apart in it
			n = w.dispelNear(a, a.X, a.Y, mv.B*TS, a)
			w.addFx(a, "nullfield", mv.Dur, mv.B, a)
		} else {
			// the magic on whoever's in front of you, or on yourself
			t := w.aimTarget(a, ax, ay, mv.B*TS)
			if t == nil || len(t.Fx) == 0 && t.Invisible == 0 {
				t = a
			}
			n = w.dispelNear(a, t.X, t.Y, 4, nil)
		}
		w.Emit(m, PRing, a.X, a.Y, 0, 1, 0x404050)
		if n == 0 && mv.St == "" {
			return "There's no magic there to undo.", true
		}
	case "enchant":
		return w.enchantHeld(a, mv)
	case "extend":
		n := 0
		for k, f := range a.Fx {
			if fxHarmful(k) {
				continue // it keeps what helps you, not what hurts
			}
			f.T *= mv.A
			n++
		}
		if n == 0 {
			return "Nothing of yours is working to extend.", false
		}
	case "mind":
		return w.mindMagic(a, mv, ax, ay)
	case "assess":
		return w.assessByPower(a, mv, ax, ay)
	case "awaken":
		return w.awakenBy(a, mv, ax, ay)
	case "detect":
		return w.detectLife(a, mv)
	case "absorb":
		w.addFx(a, "absorb", mv.Dur, mv.A, a)
	case "legacy", "legacy2":
		// an NPC with one of the first powers: the equivalent effect
		k2 := &MoveDef{Kit: "bolt", A: 14, B: 280, tagSet: map[string]bool{}}
		if mv.Kit == "legacy2" {
			k2 = &MoveDef{Kit: "nova", A: 18, B: 3, tagSet: map[string]bool{}}
		}
		return w.castKit(a, pw, k2, ax, ay)
	default:
		return "That magic hasn't been worked out yet.", false
	}
	return "", true
}

// projPlain: a projectile of plain force (no fire, ice or light in it).
const projPlain = 9

// fxMag: the strength a move's status has. Most carry it in the move's
// number; a few need it said.
func fxMag(mv *MoveDef) float64 {
	switch mv.St {
	case "breath":
		return 0.8 // Deep Breath: held long, not forever
	case "gills":
		return 1 // breathing water
	case "crisis", "crisis2", "crisis3":
		return 1
	case "waterform", "invis", "fade", "disguise", "truth", "truth2", "antivenom", "featherstep", "skywalk", "burst", "undying", "aegis_all", "aegis_magic", "aegis_phys", "sunshine", "highnoon":
		return 1
	}
	return mv.A
}

// buffTags: what else a strengthening move does.
func (w *World) buffTags(a *Actor, mv *MoveDef) {
	if mv.has("slow") && mv.St != "skin" {
		w.addFx(a, "heavy", mv.Dur, 1, a)
	}
	for _, t := range []string{"undying", "steady", "carry", "exhaust", "quick"} {
		if mv.has(t) {
			mag := 1.0
			if t == "quick" {
				mag = mv.A
			}
			w.addFx(a, t, mv.Dur, mag, a)
		}
	}
	if mv.has("warmth") {
		w.addFx(a, "warmth", mv.Dur, 5, a)
	}
	if mv.has("fear") {
		w.fearAround(a, 4*TS, mv.Dur)
	}
}

// masteryUnlockFor: what a new level of mastery opens, in your own power's
// terms.
func (w *World) masteryUnlockFor(a *Actor, lvl int) string {
	pw := w.powerOf(a)
	if pw == nil {
		return masteryUnlock(a.P.Aff, lvl)
	}
	if lvl == 2 {
		return fmt.Sprintf("Unlocked: %s, the mastery of %s (F).", pw.Moves[2].Name, pw.Name)
	}
	return fmt.Sprintf("Your %s is stronger.", pw.Name)
}

// fxNames: what each status is called where people read it.
var fxNames = map[string]string{
	"aegis_all": "Perfect Aegis", "aegis_magic": "Magic ward", "aegis_phys": "Blow ward", "reflect": "Reversal", "absorb": "Absorbing",
	"counter": "Counter", "spiral": "Spiral guard", "skin": "Hard skin", "undying": "Undying", "might": "Strength", "edge": "Edged blade",
	"weaken": "Weakened", "hex": "Hexed", "curse": "Cursed", "malediction": "Malediction", "crisis": "Crisis Instinct", "crisis2": "Rising Crisis", "crisis3": "Final Crisis", "combo": "Rhythm",
	"sunshine": "Sunshine", "highnoon": "High Noon", "haste": "Haste", "quick": "Quickened", "root": "Rooted", "heavy": "Heavy",
	"burn": "Burning", "poison": "Poisoned", "corrode": "Corroding", "bleed": "Bleeding", "regen": "Renewal", "fear": "Afraid",
	"blind": "Blinded", "silence": "Silenced", "nulled": "Magic stilled", "nullfield": "Null field", "invis": "Unseen", "fade": "Faded", "hush": "Hushed",
	"glow": "Light", "breath": "Deep breath", "gills": "Water breathing", "waterform": "Ocean form", "skywalk": "Skywalk", "featherstep": "Featherstep",
	"truth": "Lie Sense", "truth2": "Discernment", "antivenom": "Venom sense", "disguise": "Disguised", "marked": "Marked",
	"revealed": "Revealed", "tamed": "Tamed", "steady": "Unshakeable", "carry": "Strong back", "exhaust": "Overdrive",
	"warmth": "Warmth", "burst": "Burst", "form:wolf": "Wolf form", "form:bear": "Bear form",
	"stone": "Turned to stone", "lifeless": "Deathly weak", "stayed": "Stayed hand", "oathcurse": "Oath-cursed",
	"sealed": "Magic sealed", "mute": "No voice", "bound": "Bound", "agony": "Agony", "hollowsick": "Hollow sickness", "content": "Content",
}

// fxName: a status's name.
func fxName(k string) string {
	if n := fxNames[k]; n != "" {
		return n
	}
	return k
}

// fxKeys: someone's statuses in a fixed order.
func fxKeys(a *Actor) []string {
	keys := make([]string, 0, len(a.Fx))
	for k := range a.Fx {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// fxHarmful: a status that hurts or hinders whoever has it.
func fxHarmful(k string) bool {
	switch k {
	case "burn", "poison", "corrode", "bleed", "weaken", "hex", "curse", "malediction", "fear", "blind", "silence", "nulled", "root", "heavy", "marked", "exhaust", "revealed":
		return true
	}
	return lawPenaltyKey(k)
}

// pendingCast: a mastery move gathering.
type pendingCast struct {
	K      int
	AX, AY float64
	T      float64
	At     *[2]float64
	Foe    *Actor
	Cost   float64
}

// windTick: a gathering move is cast when it's ready.
func (w *World) windTick(a *Actor, dt float64) {
	pc := a.castWind
	if pc == nil {
		return
	}
	pc.T -= dt
	if a.KO || a.Removed || a.Cb.Stun > 0 {
		a.castWind = nil
		return
	}
	if pc.T > 0 {
		return
	}
	a.castWind = nil
	a.castReady, a.castAt, a.castFoe = true, pc.At, pc.Foe
	msg := w.CastMove(a, pc.K, pc.AX, pc.AY)
	a.castReady, a.castAt, a.castFoe = false, nil, nil
	if msg != "" && a == w.Player {
		w.Toast(msg, 0xb0c0ff)
	}
}

// breakCast: a blow breaks a gathering move, and half of what it would
// have cost is lost.
func (w *World) breakCast(a *Actor) {
	pc := a.castWind
	if pc == nil {
		return
	}
	a.castWind = nil
	a.MP = math.Max(0, a.MP-pc.Cost/2)
	w.Float(a.Map, a.X, a.Y-44, "Broken", 0x9080c0)
	if a == w.Player {
		w.Toast("The blow breaks your concentration, and the magic slips away.", 0x9080c0)
	}
}

// magicLog: a line in your own story with magic (the journal's Skills).
func (w *World) magicLog(a *Actor, s string) {
	if a == nil || a.P == nil {
		return
	}
	a.P.MagicLog = append(a.P.MagicLog, w.DateString()+": "+s)
	if len(a.P.MagicLog) > 60 {
		a.P.MagicLog = a.P.MagicLog[len(a.P.MagicLog)-60:]
	}
}
