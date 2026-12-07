package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Real-time combat in the top-down world: light combos, charged heavies,
// dodge rolls with invulnerability, blocking with a parry window, hitstop,
// knockback, stagger and telegraphed enemy attacks.

type Combat struct {
	MoveCD    [3]float64 // each power move's recovery (threads.go)
	LawCD     [3]float64 // a Law's abilities' (threads_laws.go)
	Reload    float64    // a bow's nock, a crossbow's crank
	AtkT      float64
	AtkDur    float64
	Combo     int
	ComboT    float64
	Heavy     bool
	Charge    float64
	Charging  bool
	Dodge     float64
	DX, DY    float64
	Block     bool
	BlockT    float64
	Stagger   float64
	CD        float64
	CD2       float64
	Hit       map[*Actor]bool
	HitObj    map[*Object]bool
	SinceHit  float64
	Buffer    float64
	KBX, KBY  float64
	Slow      float64
	Stun      float64
	Spar      *Actor
	Riposte   float64 // Stone's Answer: a hard strike back after a block (martial.go)
	RollCut   float64 // Cut from the Roll
	KindleT   float64 // Kindle: a burning weapon
	LastLight int     // the day Last Light last held
}

func (w *World) applyKnockback(a *Actor, dt float64) {
	if a.Cb.KBX == 0 && a.Cb.KBY == 0 {
		return
	}
	w.moveBy(a, a.Cb.KBX*dt, a.Cb.KBY*dt)
	k := math.Exp(-dt * 9)
	a.Cb.KBX *= k
	a.Cb.KBY *= k
	if math.Abs(a.Cb.KBX) < 4 && math.Abs(a.Cb.KBY) < 4 {
		a.Cb.KBX, a.Cb.KBY = 0, 0
	}
}

func (w *World) weaponOf(a *Actor) *Weapon {
	if a.P != nil && a.P.Weapon != INone && a.Inv.Count(a.P.Weapon) > 0 {
		return Items[a.P.Weapon].Weapon
	}
	return &Weapon{Dmg: 6, Reach: 22, Speed: 1.2, Knock: 80, Held: HFists, Style: "Fists"}
}

// updatePlayerCombat processes attack, dodge and block input.
func (g *Game) updatePlayerCombat(a *Actor, dt float64) {
	w := g.W
	in := g.In
	cb := &a.Cb
	wp := w.weaponOf(a)
	cb.CD = math.Max(0, cb.CD-dt)
	cb.CD2 = math.Max(0, cb.CD2-dt)
	cb.ComboT = math.Max(0, cb.ComboT-dt)
	cb.Buffer = math.Max(0, cb.Buffer-dt)
	cb.Riposte = math.Max(0, cb.Riposte-dt)
	cb.RollCut = math.Max(0, cb.RollCut-dt)
	cb.KindleT = math.Max(0, cb.KindleT-dt)
	if cb.Stun > 0 {
		cb.Stun -= dt
		return
	}
	dst, dif, ddist := w.dodgeCost(a)
	// dodge roll
	if cb.Dodge > 0 {
		cb.Dodge -= dt
		sp := 230.0
		if a.P.Race == Sylph {
			sp = 270
		}
		sp *= ddist
		w.moveBy(a, cb.DX*sp*dt, cb.DY*sp*dt)
		a.Iframe = math.Max(a.Iframe, 0.02)
		if cb.Dodge <= 0 {
			a.AnimLock = 0
			if w.tech(a, "willow", "cut") {
				cb.RollCut = 0.45 // strike as you come up
			}
		}
		return
	}
	if in.Pressed(e.ADodge) && a.St < dst && cb.AtkT <= 0 {
		in.Consume(e.ADodge)
		w.Toast("You're too winded to throw yourself aside. Catch your breath.", 0xd0d0d0)
	}
	if in.Pressed(e.ADodge) && a.St >= dst && cb.AtkT <= 0 {
		in.Consume(e.ADodge)
		mx, my := in.MoveVector()
		if mx == 0 && my == 0 {
			mx, my = dirVec(a.Dir)
		}
		l := math.Hypot(mx, my)
		cb.DX, cb.DY = mx/l, my/l
		cb.Dodge = 0.3
		a.Iframe = dif
		a.St -= dst
		if a.hasFx("burst") {
			// Burst Chain: every dodge a burst, further and free
			cb.Dodge, a.St = 0.42, a.St+dst
			cb.DX, cb.DY = cb.DX*1.5, cb.DY*1.5
			w.Emit(a.Map, PMagic, a.X, a.Y-8, 4, 8, 0xfff080)
		}
		a.PlayAnim(AnDodge, HNone, 0.3)
		w.Sound("whoosh", a)
		w.Emit(a.Map, PDust, a.X, a.Y, 2, 5, 0xd8c8a8)
		if w.tech(a, "ember", "ash") {
			w.emberTrail(a)
		}
		return
	}
	// blocking
	cb.Block = in.Held(e.ABlock) && cb.AtkT <= 0 && a.St > 0
	if cb.Block {
		cb.BlockT += dt
		a.PlayAnim(AnBlock, wp.Held, 0.05)
		if in.Pressed(e.AAttack) && a.St >= 15 && w.tech(a, "lantern", "bash") {
			in.Consume(e.AAttack)
			w.lanternBash(a)
			return
		}
	} else {
		cb.BlockT = 0
	}
	// a bow: hold to draw, release to loose
	if wp.Ranged {
		cb.Reload = math.Max(0, cb.Reload-dt)
		if in.Held(e.AAttack) && !cb.Block && cb.Reload <= 0 {
			cb.Charge += dt * wp.Speed
			a.PlayAnim(AnWork, wp.Held, 0.05)
			if g.In.UsingMouse {
				wx, wy := g.screenToWorld(g.In.MouseX, g.In.MouseY)
				a.FaceToward(wx, wy+8)
			}
		} else if cb.Charge > 0 {
			draw := cb.Charge
			cb.Charge, cb.Charging = 0, false
			if msg := w.loose(a, wp, draw); msg != "" {
				w.Toast(msg, 0xe0c0a0)
			}
			cb.Reload = 0.35 / wp.Speed
		}
		return
	}
	// attacks
	if cb.AtkT > 0 {
		cb.AtkT -= dt
		frac := 1 - cb.AtkT/cb.AtkDur
		if frac >= 0.25 && frac <= 0.75 {
			w.meleeSweep(a, wp, cb.Heavy)
		}
		if cb.AtkT <= 0 {
			cb.ComboT = 0.35
			if cb.Buffer > 0 {
				cb.Buffer = 0
				g.startAttack(a, wp, false)
			}
		}
		return
	}
	if in.Held(e.AAttack) && !cb.Block {
		cb.Charge += dt
		if cb.Charge > 0.35 && !cb.Charging {
			cb.Charging = true
			w.Sound("charge", a)
		}
		if cb.Charging {
			a.PlayAnim(AnWork, wp.Held, 0.05)
			if w.Rng.Chance(dt * 20) {
				w.Emit(a.Map, PMagic, a.X+w.Rng.FRange(-10, 10), a.Y-10, 10, 1, 0xffffff)
			}
		}
	} else if cb.Charge > 0 {
		heavy := cb.Charging && cb.Charge > 0.55 && a.St >= 22
		cb.Charge, cb.Charging = 0, false
		if heavy {
			a.St -= 22
		}
		g.startAttack(a, wp, heavy)
	}
	if in.Pressed(e.AAttack) && cb.AtkT > 0 {
		cb.Buffer = 0.25
	}
}

func (g *Game) startAttack(a *Actor, wp *Weapon, heavy bool) {
	w := g.W
	cb := &a.Cb
	if a.Seat != nil {
		w.StandUp(a)
	}
	if cb.ComboT > 0 {
		cb.Combo = (cb.Combo + 1) % 3
	} else {
		cb.Combo = 0
	}
	dur := 0.32 / wp.Speed
	if heavy {
		dur = 0.5 / wp.Speed
		if a.P != nil && a.MP >= 12 && w.tech(a, "ember", "kindle") {
			a.MP -= 12
			cb.KindleT = 8 // the blade takes fire
			w.Emit(a.Map, PMagic, a.X, a.Y-14, 10, 12, 0xff8a30)
		}
	} else if w.tech(a, "willow", "hands") {
		dur *= 0.85
	}
	if f := a.fx("quick"); f != nil {
		dur /= 1 + math.Max(0.25, f.Mag) // Swift Draw, Godspeed: the weapon moves faster
	}
	cb.AtkT, cb.AtkDur, cb.Heavy = dur, dur, heavy
	cb.Hit = map[*Actor]bool{}
	cb.HitObj = map[*Object]bool{}
	an := AnAttack
	if heavy {
		an = AnHeavy
	}
	a.PlayAnim(an, wp.Held, dur)
	a.AnimT = 0
	if g.In.UsingMouse {
		wx, wy := g.screenToWorld(g.In.MouseX, g.In.MouseY)
		a.FaceToward(wx, wy+8)
	}
	w.Sound("swing", a)
	w.Broadcast(&Stimulus{Kind: StCombat, Map: a.Map, X: a.X, Y: a.Y, Radius: 5 * TS, Actor: a, Severity: 0.2})
}

// meleeSweep hits everything inside the swing arc once.
func (w *World) meleeSweep(a *Actor, wp *Weapon, heavy bool) {
	if w.tilting(a) {
		return // a lance at the lists is the tilt's to judge (tilt.go)
	}
	cb := &a.Cb
	ax, ay := a.AimX, a.AimY
	if ax == 0 && ay == 0 {
		ax, ay = dirVec(a.Dir)
	}
	reach := wp.Reach + 8
	if heavy {
		reach *= 1.3
	}
	if a.Big {
		reach += 8
	}
	cx, cy := a.X, a.Y-10
	for _, t := range w.Actors {
		if t == a || t.Map != a.Map || t.Removed || t.KO || cb.Hit[t] || underground(t) {
			continue
		}
		dx, dy := t.X-cx, t.Y-10-cy
		d := math.Hypot(dx, dy)
		if d > reach+t.Size+4 {
			continue
		}
		if d > 6 && (dx*ax+dy*ay)/d < 0.1 {
			continue
		}
		cb.Hit[t] = true
		dmg := wp.Dmg * (1 + a.P.Vigor/45) * a.P.ArmFactor() * a.P.racePowerDamageDealt() * wearFactor(a) * a.P.DrinkDamage()
		dmg *= w.styleDamageDealt(a, heavy)
		if w.tech(a, "ember", "warm") {
			dmg += 2
		}
		if cb.KindleT > 0 {
			dmg *= 1.4
			w.Emit(t.Map, PMagic, t.X, t.Y-14, 8, 8, 0xff8a30)
		}
		answer := cb.Riposte > 0
		cb.Riposte, cb.RollCut = 0, 0
		if w.tech(a, "ember", "coals") {
			a.MP = math.Min(a.MaxMP, a.MP+3) // Heart of Coals: the fight feeds the fire
		}
		if s := w.activeStyle(a); s != nil && t.Cb.Spar == nil && (t.Mon != nil || t.NPC != nil) {
			w.practise(a, s.Key, 0.03) // a real fight teaches
		}
		w.wearHit(a, heavy)
		if a.Big {
			dmg *= 1.2
		}
		kn := wp.Knock
		if cb.Combo == 2 {
			dmg *= 1.35
			kn *= 1.6
		}
		if heavy {
			dmg *= 2.2
			kn *= 2
		}
		hit := dmg * w.Rng.FRange(0.9, 1.1)
		w.Damage(a, t, hit, ax, ay, kn, false)
		if answer {
			w.staggerFoe(t, 0.8)
		}
		w.racePowerOnHit(a, hit)
	}
	for _, o := range a.Map.Objects {
		if o.Hidden || cb.HitObj[o] {
			continue
		}
		if o.Kind != OTree && o.Kind != ORock && o.Kind != OOre && o.Kind != ODummy && o.Kind != OBush && o.Kind != OCrop && o.Kind != ORockWall && o.Kind != OCrate && o.Kind != OBarrel {
			continue
		}
		dx, dy := o.X-cx, o.Y-12-cy
		d := math.Hypot(dx, dy)
		if d > reach+14 || (d > 6 && (dx*ax+dy*ay)/d < 0.1) {
			continue
		}
		cb.HitObj[o] = true
		w.hitObject(a, o, wp, heavy)
		if a.P != nil && o.Kind != OBush && o.Kind != OCrop {
			w.wearHit(a, heavy)
		}
	}
}

// hitObject handles chopping, mining, training and vandalism.
func (w *World) hitObject(a *Actor, o *Object, wp *Weapon, heavy bool) {
	o.HitT = 0.12
	mult := 1.0
	if heavy {
		mult = 2
	}
	mult *= wearFactor(a) // a blunt axe takes more strokes
	switch o.Kind {
	case ODummy:
		w.Sound("thwack", a)
		w.Emit(o.Map, PDust, o.X, o.Y-24, 14, 5, 0xd8b860)
		w.Hitstop = 2
		if a.P != nil && a.P.TrainToday < 3 {
			a.P.TrainToday += 0.06
			w.Grow(a, "vigor", 0.06*mult, 0)
		}
		w.questEvent("dummy", "")
	case OTree:
		if wp.Held != HAxe {
			w.Sound("thwack", a)
			w.Emit(o.Map, PLeaf, o.X, o.Y-50, 30, 3, 0x52a04c)
			return
		}
		o.HP -= wp.Dmg * mult
		w.Sound("chop", a)
		w.Emit(o.Map, PDebris, o.X, o.Y-10, 8, 4, 0xc89a68)
		if o.HP <= 0 {
			n, fire := timberOf(o)
			w.FellTree(o)
			if a.Big {
				n += n / 2
			}
			if n > 0 {
				a.Inv.Add(IWood, n)
				w.Float(o.Map, o.X, o.Y-30, "+"+itoa(n)+" Timber", 0xe0c090)
			}
			if fire > 0 {
				a.Inv.Add(IFirewood, fire)
			}
			if n > 0 && a.P != nil {
				a.Inv.Add(IStraightBranch, 1) // a good straight limb off it
			}
			if o.Var == 3 {
				a.Inv.Add(IApple, 2)
				w.CrimeEvent(a, CrimeVandal, o, nil)
			}
			w.questEvent("timber", "")
		}
	case ORock, OOre, ORockWall:
		if wp.Held != HPick && !a.Big {
			w.Sound("clink", a)
			w.Emit(o.Map, PSpark, o.X, o.Y-10, 8, 2, 0xffffff)
			return
		}
		if a.P != nil && a.P.Weapon == IStonePick && o.Kind != ORock {
			w.Sound("clink", a)
			w.Emit(o.Map, PSpark, o.X, o.Y-10, 8, 2, 0xffffff)
			w.Toast("The flints won't bite on that. You need an iron pick.", 0xe0d0b0)
			return
		}
		dmg := wp.Dmg * mult
		if a.Big {
			dmg *= 2
		}
		o.HP -= dmg
		w.Sound("clink", a)
		w.Emit(o.Map, PDebris, o.X, o.Y-8, 6, 5, 0x9a948c)
		if o.HP <= 0 {
			w.HideObject(o)
			if o.Kind == ORockWall {
				return
			}
			o.Respawn = 60 * 24 * 2
			got := map[ItemID]int{IStone: 1}
			for id, n := range o.Items {
				got[id] += n
				if a.Big {
					got[id] += n
				}
			}
			for id, n := range got {
				a.Inv.Add(id, n)
				w.Float(o.Map, o.X, o.Y-30, "+"+itoa(n)+" "+Items[id].Name, 0xe0e0e0)
				w.questEvent("ore", Items[id].Name)
			}
			w.Grow(a, "vigor", 0.05, 0)
		}
	case OBush:
		w.Emit(o.Map, PLeaf, o.X, o.Y-10, 10, 5, 0x52a04c)
	case OCrop:
		w.HideObject(o)
		o.Respawn = 60 * 24
		w.CrimeEvent(a, CrimeVandal, o, nil)
	case OCrate, OBarrel:
		if o.Bld >= 0 {
			w.Sound("thwack", a)
			w.CrimeEvent(a, CrimeVandal, o, nil)
		}
	}
}

// Damage applies a hit from src to t. dx,dy is the hit direction.
func (w *World) Damage(src, t *Actor, dmg, dx, dy, knock float64, magic bool) {
	if t.P != nil && t.P.Away != "" {
		return // out of the valley
	}
	if t.Iframe > 0 || t.KO || t.Removed || t.Horse != nil {
		return // horses aren't part of the fighting
	}
	if t.Pet != nil && (src == nil || src.Mon == nil) {
		return // only wild things hurt the animals
	}
	if t.Cart != nil || t.Boat != nil || t.Bug != nil {
		return
	}
	// the Seven Threads: wards, reversals, stone skin, and the attacker's
	// strength (threads.go)
	if t.hasFx("stone") {
		return // stone, under the Law of Truth: nothing reaches them
	}
	if len(t.Fx) > 0 && w.fxGuard(src, t, &dmg, magic) {
		return
	}
	if !w.lawHarm(src, t, magic) {
		w.Float(t.Map, t.X, t.Y-36, "Stayed", 0xf2c45a) // a Law takes the blow out of their hands
		return
	}
	if src != nil && !magic && src.hasFx("blind") && w.Rng.Chance(0.6) {
		w.Float(t.Map, t.X, t.Y-36, "Miss", 0xc0c0c0) // they can't see what they're swinging at
		return
	}
	if src != nil && !magic {
		dmg *= w.fxMight(src) * w.enchantMight(src)
	}
	w.meleeStruck(src, t) // in the mêlée, the one struck turns on the striker (melee.go)
	// shield wall: a Lantern Guard blocking close by takes some of it
	if src != nil && !magic {
		dmg *= w.shieldWall(t)
	}
	// a villager who knows a style defends themselves with it
	if t.NPC != nil && src != nil && !magic {
		if d, done := w.npcDefend(src, t, dmg, dx, dy); done {
			return
		} else {
			dmg = d
		}
	}
	// blocking / parry
	if t.P != nil && t.Cb.Block {
		if t.Cb.BlockT < w.parryWindow(t) && !magic {
			w.Sound("parry", t)
			w.Emit(t.Map, PSpark, t.X+dx*-8, t.Y-14, 12, 12, 0xffffff)
			w.Hitstop = 6
			w.Shake = 3
			if src.Mon != nil || src.NPC != nil {
				src.Cb.Stagger = 0.9
				src.Cb.KBX, src.Cb.KBY = -dx*180, -dy*180
				if src.Mon != nil {
					src.Mon.State, src.Mon.T = MRecover, 0.9
				}
			}
			w.Float(t.Map, t.X, t.Y-40, "PARRY!", 0xfff080)
			w.Grow(t, "resolve", 0.15, w.ValorOf(src))
			return
		}
		through, stam, kk := w.styleBlock(t)
		dmg *= through
		t.St = math.Max(0, t.St-stam)
		knock *= kk
		w.Sound("block", t)
		if w.tech(t, "stoneroot", "answer") {
			t.Cb.Riposte = 0.8 // and now the answer
		}
		if src != nil && w.tech(t, "ember", "sparks") {
			w.Damage(t, src, 4, -dx, -dy, 40, true)
		}
		if s := w.activeStyle(t); s != nil && src != nil && src.Cb.Spar == nil {
			w.practise(t, s.Key, 0.02)
		}
	}
	if w.tech(t, "stoneroot", "unmoved") {
		knock = 0
	}
	if t.Mon != nil && t.Mon.Alpha {
		knock *= 0.3
	}
	if t.Big {
		knock *= 0.5
	}
	if src == w.Player && w.Admin.On(CheatOneHit) && t != w.Player {
		dmg = t.HP + t.MaxHP
	}
	dmg *= w.styleDamageTaken(t)
	if t.P != nil {
		dmg *= raceDamageTaken(t, src)
		if t.P.Equip[SlotCloak] == IRelicVeil && src != nil && src.Mon != nil && src.Mon.Corrupt {
			dmg *= 0.5
		}
		dmg *= 1 - math.Min(0.6, t.P.ArmourValue()/100)
		dmg = w.racePowerDamageTaken(t, dmg)
		if w.Admin.On(CheatGod) && t == w.Player {
			dmg = 0
		}
	} else if t.NPC != nil && !magic && !(src == w.Player && w.Admin.On(CheatOneHit)) {
		dmg = w.damageAfterArmour(t, dmg) // what they wear (npc_gear.go)
	}
	if t.HP-dmg <= 0 && t.Cb.LastLight != w.Day() && w.tech(t, "lantern", "lastlight") {
		dmg = math.Max(0, t.HP-1) // the Last Light holds
		t.Cb.LastLight = w.Day()
		w.Float(t.Map, t.X, t.Y-48, "Last Light!", 0xffe080)
	}
	if src != nil && t.Cb.Spar == src && !w.boutRules(src) {
		return
	}
	t.HP -= dmg
	if src != nil {
		t.lastStruckBy, t.lastStruckAt = src.ID, w.Clock
	}
	if t.castWind != nil && dmg > 0 {
		w.breakCast(t) // a gathering mastery move is broken (threads.go)
	}
	if t.P != nil {
		w.woundPlayer(t, src, dmg, magic)
	}
	if t.NPC != nil && src != nil && t.Cb.Spar == src && t.HP > 0 && w.yields(t, src) {
		t.HurtT = 0.18
		w.Float(t.Map, t.X, t.Y-36, itoa(int(math.Ceil(dmg))), 0xffffff)
		w.endSpar(src, t)
		return
	}
	if dmg > 0 && !magic && t.Kind != KKnight && t.Cb.Spar != src {
		w.stain(t, 0.08)   // your own, if it's you
		w.stain(src, 0.12) // theirs, on you
	}
	t.HurtT = 0.18
	t.Cb.SinceHit = 0
	t.Cb.KBX, t.Cb.KBY = dx*knock, dy*knock
	col := uint32(0xffffff)
	if t == w.Player {
		col = 0xff6060
		w.Shake = math.Max(w.Shake, 4)
		w.Grow(t, "resolve", 0.04, w.ValorOf(src))
	}
	w.Float(t.Map, t.X, t.Y-36, itoa(int(math.Ceil(dmg))), col)
	w.Emit(t.Map, PSpark, t.X, t.Y-14, 14, 6, 0xfff0d0)
	if w.Hitstop < 3 {
		w.Hitstop = 3
	}
	if src == w.Player {
		w.Shake = math.Max(w.Shake, 2.5)
		w.Grow(src, "vigor", 0.12, w.ValorOf(t))
		if !magic {
			w.Grow(src, "vigor", 0.02, 0)
		}
	}
	w.Sound("hit", t)
	if t.Mon != nil {
		t.Mon.Target = src
		if t.Mon.State != MLunge {
			t.Mon.State, t.Mon.T = MHurt, 0.25
		}
	}
	// hitting a villager is assault (sparring excepted); worse if they'd yielded
	w.struckYielded(src, t)
	if src == w.Player && t.NPC != nil && t.Cb.Spar != src && t.Kind != KKnight {
		w.CrimeEvent(src, CrimeAssault, nil, t)
		if t.NPC.Role == RoleWarden && t.NPC.Act != nil && t.NPC.Act.Kind != ActRespond {
			w.SetActivity(t, w.planArrestFight(t))
		}
	}
	// a bitten villager runs; a companion fighting beside you stands until badly hurt
	if t.NPC != nil && src.Mon != nil && t.NPC.Role != RoleWarden && !(t.NPC.Companion && t.HP > t.MaxHP*0.3) && (t.NPC.Act == nil || t.NPC.Act.Kind != ActFlee) {
		w.SetActivity(t, w.planFlee(t, src.X, src.Y))
	}
	if t.HP <= 0 {
		w.knockOut(src, t)
	}
}

func (w *World) knockOut(src, t *Actor) {
	if t.Wild != nil {
		w.killWild(src, t)
		return
	}
	if t.Pet != nil {
		// animals aren't killed: they yelp, limp off and are well by morning
		t.HP = 1
		t.Pet.HurtDay = w.Day()
		t.Pet.target = nil
		if t.Pet.Owner != 0 && t.Pet.Owner == w.Player.ID {
			w.Toast(t.Pet.PetName+" yelps and limps back to you.", 0xffa0a0)
		}
		for _, m := range w.Actors {
			if m.Mon != nil && m.Mon.Target == t {
				m.Mon.Target = nil
			}
		}
		return
	}
	t.HP = 0
	switch {
	case t.Mon != nil:
		t.Removed = true
		w.ecoDied(t, src)
		w.Emit(t.Map, PDust, t.X, t.Y, 4, 18, 0x9a9a9a)
		if t.Mon.Corrupt {
			w.Emit(t.Map, PMagic, t.X, t.Y-10, 8, 20, 0xa060ff)
		}
		if src == w.Player {
			p := w.Player.P
			p.Kills++
			p.Recent[t.Kind] += 1
			w.Grow(src, "resolve", 0.3, w.ValorOf(t))
			w.Grow(src, "vigor", 0.3, w.ValorOf(t))
			w.dropLoot(t)
			w.questEvent("wolf", t.Name)
			if t.Map == w.Over && t.Mon.Raid {
				ev := w.NewEvent(EvHeroic, src, nil, w.placeName(t.X, t.Y), 0.7, false)
				w.AddFame(6)
				for _, a := range w.Actors {
					if a.NPC != nil && a.Map == t.Map && dist(a.X, a.Y, t.X, t.Y) < 14*TS {
						a.NPC.Knows[ev.ID] = true
						a.NPC.Remember(w, MemRescued, src.ID, 0.7, "drove off the wolves")
						a.NPC.R(src.ID).Aff += 8
						a.NPC.R(src.ID).Respect += 10
					}
				}
			}
		} else if src != nil && src.Pet != nil && w.Player != nil && src.Pet.Owner == w.Player.ID {
			// your animal's kill: the pelt and the quest credit are yours
			w.Player.P.Kills++
			w.dropLoot(t)
			w.questEvent("wolf", t.Name)
		}
	case t == w.Player && t.Cb.Spar != nil:
		t.HP = 1
		w.endSpar(t.Cb.Spar, t)
	case t == w.Player:
		t.KO = true
		t.KOT = 2.5
		w.Toast("You collapse...", 0xff6060)
		w.dropOnFall(t)
	case t.NPC != nil:
		if t.Cb.Spar != nil {
			w.endSpar(t.Cb.Spar, t)
			return
		}
		t.KO = true
		t.KOT = 120
		w.StandUp(t)
		w.Say("%s was knocked out", t.Name)
		if t.Kind == KKnight {
			t.Removed = true
		}
	}
}

func (w *World) dropLoot(t *Actor) {
	p := w.Player
	if t.Kind == KWolf || t.Kind == KAlpha {
		if w.Rng.Chance(0.5) {
			p.Inv.Add(IPelt, 1)
			w.Float(t.Map, t.X, t.Y-20, "+Wolf pelt", 0xe0e0e0)
		}
		if w.Rng.Chance(0.3) {
			p.Inv.Add(IFang, 1)
		}
		w.shardDrop(t)
		if t.Mon.Corrupt && (w.Rng.Chance(0.5) || w.questWantsShard()) {
			p.Inv.Add(IShard, 1)
			w.Float(t.Map, t.X, t.Y-30, "+Hollow shard", 0xc080ff)
		}
		p.Coins += w.Rng.Intn(4)
	}
}

// NPCAttack: an NPC swings at a target.
func (w *World) NPCAttack(a, t *Actor) {
	if a.AnimLock > 0 || t.Removed || t.KO {
		return
	}
	a.FaceToward(t.X, t.Y)
	a.PlayAnim(AnAttack, HSword, 0.3)
	w.Sound("swing", a)
	dx, dy := t.X-a.X, t.Y-a.Y
	l := math.Hypot(dx, dy) + 0.01
	dmg := 9.0
	if a.NPC != nil && a.NPC.Role == RoleWarden {
		dmg = 14
		if a.Big {
			dmg = 24
		}
		if a.Kind == KKnight {
			dmg = 26
		}
	}
	dmg *= w.npcStyleStrike(a)
	if l < 40 {
		if t == w.Player && a.Cb.Spar == nil && a.NPC != nil && a.NPC.Role == RoleWarden {
			dmg *= 0.6 // subdue, don't kill
		}
		w.Damage(a, t, dmg, dx/l, dy/l, 140, false)
	}
}

// ---------------------------------------------------------------------------
// Sparring (friendly duels)

func (w *World) StartSpar(p, npc *Actor) {
	p.Cb.Spar = npc
	npc.Cb.Spar = p
	npc.HP = npc.MaxHP
	w.StandUp(npc)
	act := w.planRespond(npc, p)
	act.Label = "sparring with you"
	act.Kind = ActRespond
	w.SetActivity(npc, act)
	npc.Say(pickStr(w, "Alright. Show me what you've got.", "Don't hold back!", "First to yield. Ready?"), 3)
	w.Toast("Sparring match! Bring them to their knees, not to the grave.", 0xffd060)
}

func (w *World) endSpar(winner, loser *Actor) {
	if w.boutOver(winner, loser) {
		return
	}
	p := w.Player
	if winner != p && loser != p {
		winner.Cb.Spar, loser.Cb.Spar = nil, nil
		return
	}
	npc := winner
	if winner == p {
		npc = loser
	}
	p.Cb.Spar = nil
	npc.Cb.Spar = nil
	w.hobby("fighting", 1)
	npc.HP = math.Max(npc.HP, npc.MaxHP*0.3)
	p.HP = math.Max(p.HP, p.MaxHP*0.3)
	w.SetActivity(npc, nil)
	n := npc.NPC
	if winner == p {
		npc.Say(pickStr(w, "I yield! Well fought.", "Ha! You've got real skill.", "Enough! You win."), 3.5)
		n.Remember(w, MemDuelLost, p.ID, 0.7, "beat me in a sparring match")
		n.R(p.ID).Respect = math.Min(100, n.R(p.ID).Respect+20)
		n.R(p.ID).Aff += 5
		w.Grow(p, "vigor", 1.5, w.ValorOf(npc))
		w.Grow(p, "resolve", 1.0, w.ValorOf(npc))
		ev := w.NewEvent(EvDuel, p, npc, "training yard", 0.5, false)
		n.Knows[ev.ID] = true
		w.questEvent("spar", npc.Name)
		w.Toast("You won the sparring match!", 0xffe060)
		if p.P.RankExam && npc.Name == "Captain Rhea Stonehart" {
			w.Promote(npc)
		}
	} else {
		npc.Say(pickStr(w, "Not bad. Train harder.", "Get up. You'll do better next time.", "Ha! Back to the dummies with you."), 3.5)
		n.Remember(w, MemDuelWon, p.ID, 0.4, "lost a sparring match to me")
		w.Grow(p, "resolve", 0.5, w.ValorOf(npc))
		w.Toast("You lost the sparring match.", 0xffa060)
		if p.P.RankExam {
			npc.Say("You're not ready. Train, and come back.", 4)
		}
	}
	p.P.RankExam = false
	w.sparLesson(p, npc, winner == p)
}

// ---------------------------------------------------------------------------
// Monsters

type MState int

const (
	MIdle MState = iota
	MWander
	MChase
	MCircle
	MWindup
	MLunge
	MRecover
	MFlee
	MHurt
)

type Monster struct {
	State   MState
	T       float64
	Target  *Actor
	HomeX   float64
	HomeY   float64
	Corrupt bool
	Alpha   bool
	Dmg     float64
	Angle   float64
	LX, LY  float64
	Raid    bool
	Hit     bool
	shoutT  float64
	Boss    bool
	// hunting (wolfhunt.go)
	Prey                           *Actor
	kill                           *Object
	hungerT, feedT, sprintT, lookT float64
	Rec                            int32 // the animal it is, for a real wolf (ecolive.go)
	recRegion, raidHome            int
}

var wolfSheets map[int]*WolfSheet

func (w *World) SpawnWolf(m *Map, x, y float64, corrupt, alpha, raid bool) *Actor {
	if wolfSheets == nil {
		wolfSheets = map[int]*WolfSheet{
			0: NewWolfSheet(0x8a8a92, 0x5a5a62, 0xf0c040, false),
			1: NewWolfSheet(0x5a4a6a, 0x3a2a4a, 0xd070ff, true),
			2: NewWolfSheet(0x3a3044, 0x1a1424, 0xff60ff, true),
		}
	}
	a := &Actor{ID: w.NewID(), Name: "Grey wolf", Kind: KWolf, Map: m, X: x, Y: y, Speed: 80, Size: 8, Inv: NewInv()}
	a.Mon = &Monster{State: MWander, HomeX: x, HomeY: y, Dmg: 9, Angle: w.Rng.Float() * math.Pi * 2, Corrupt: corrupt, Raid: raid}
	a.MaxHP, a.Valor = 45, 28
	a.Wolf = wolfSheets[0]
	if corrupt {
		a.Name = "Hollow wolf"
		a.Wolf = wolfSheets[1]
		a.MaxHP, a.Valor = 75, 70
		a.Mon.Dmg = 13
		a.Speed = 88
	}
	if alpha {
		a.Name = "Hollow Alpha"
		a.Kind = KAlpha
		a.Wolf = w.alphaSheet()
		a.MaxHP, a.Valor = 520, 260
		a.Mon.Dmg = 22
		a.Mon.Alpha = true
		a.Mon.Boss = true
		a.Size = 14
		a.Speed = 76
	}
	a.HP = a.MaxHP
	a.Mon.hungerT = w.amb().Float() * 240 // not every wolf is hungry at once
	w.Actors = append(w.Actors, a)
	return a
}

var alphaCache *WolfSheet

func (w *World) alphaSheet() *WolfSheet {
	if alphaCache != nil {
		return alphaCache
	}
	base := NewWolfSheet(0x3a3044, 0x1a1424, 0xff60ff, true)
	ws := &WolfSheet{}
	for d := 0; d < 4; d++ {
		for f := 0; f < 6; f++ {
			src := base.frames[d][f]
			big := e.NewImage(src.W*2, src.H*2)
			big.DrawScaled(src, 0, 0, 2)
			for i, c := range big.Pix {
				if c>>24 != 0 && (i/big.W+i%big.W)%7 == 0 {
					big.Pix[i] = e.Mix(c, e.Hex(0xb060ff), 0.6)
				}
			}
			ws.frames[d][f] = big
		}
	}
	alphaCache = ws
	return ws
}

func (w *World) updateMonsters(dt float64) {
	p := w.Player
	for _, a := range w.Actors {
		if a.Mon == nil || a.Removed {
			continue
		}
		if a.Map != p.Map && (w.Tick+a.ID)%4 != 0 {
			continue
		}
		w.updateMonster(a, dt)
	}
}

func (w *World) updateMonster(a *Actor, dt float64) {
	m := a.Mon
	a.AnimT += dt
	if a.HurtT > 0 {
		a.HurtT -= dt
	}
	w.applyKnockback(a, dt)
	a.Moving = false
	m.T -= dt
	if a.Cb.Stun > 0 {
		a.Cb.Stun -= dt
		return
	}
	slow := 1.0
	if a.Cb.Slow > 0 {
		a.Cb.Slow -= dt
		slow = 0.5
	}
	if len(a.Fx) > 0 {
		slow *= fxSpeed(a)
		if a.hasFx("fear") || a.hasFx("blind") && m.Target != nil && w.amb().Chance(dt*2) {
			m.Target = nil // it can't see you, or daren't
		}
	}
	// pick a target: the player, or a villager near a raiding pack
	if m.Target == nil || m.Target.Removed || m.Target.KO || m.Target.Map != a.Map || dist(a.X, a.Y, m.Target.X, m.Target.Y) > 16*TS {
		m.Target = nil
		sense := 7.0 * TS
		if m.Corrupt {
			sense = 10 * TS
		}
		if m.Raid {
			// a raiding pack came for the village: it hunts by scent
			sense = math.Max(sense, 12*TS)
		}
		var best *Actor
		bd := sense
		for _, t := range w.Actors {
			if t.Map != a.Map || t.Mon != nil || t.Removed || t.KO || t.Sleeping || t.Horse != nil || t.Cart != nil || t.Boat != nil || t.Wild != nil || t.Bug != nil || (t.Pet != nil && t.Pet.Owner == 0) {
				continue
			}
			if t.P != nil && t.P.Suppress && !m.Corrupt {
				continue
			}
			if t == w.Player && w.Admin.On(CheatInvisible) {
				continue
			}
			if t.Invisible > 0 && !m.Corrupt || t.hasFx("fade") && dist(a.X, a.Y, t.X, t.Y) > 3*TS {
				continue // unseen by magic (threads.go); the corrupted sense you anyway
			}
			if t.NPC != nil && !m.Raid {
				continue
			}
			if w.BuildingAt(t.Map, t.X, t.Y) != nil {
				continue
			}
			if d := dist(a.X, a.Y, t.X, t.Y); d < bd {
				bd, best = d, t
			}
		}
		if best != nil {
			m.Target = best
			m.State = MChase
			if m.shoutT <= 0 {
				w.Sound("howl", a)
				m.shoutT = 8
			}
		}
	}
	m.shoutT -= dt
	t := m.Target
	if m.Raid && a.Map == w.Over && w.Tick%45 == 0 {
		w.Broadcast(&Stimulus{Kind: StMonster, Map: a.Map, X: a.X, Y: a.Y, Radius: 9 * TS, Actor: a, Severity: 0.8, NeedLOS: true})
	}
	if a.HP < a.MaxHP*0.25 && !m.Corrupt && m.State != MFlee {
		m.State, m.T = MFlee, 4
	}
	speed := a.Speed * slow
	switch m.State {
	case MIdle, MWander:
		if t != nil {
			m.State = MChase
			break
		}
		if w.wolfHunts(a, speed, dt) {
			break
		}
		if m.T <= 0 {
			m.T = 2 + w.Rng.Float()*3
			m.LX = m.HomeX + w.Rng.FRange(-90, 90)
			m.LY = m.HomeY + w.Rng.FRange(-90, 90)
		}
		if dist(a.X, a.Y, m.LX, m.LY) > 6 {
			w.steer(a, m.LX, m.LY, speed*0.4, dt)
		}
	case MChase:
		if t == nil {
			m.State = MWander
			break
		}
		d := dist(a.X, a.Y, t.X, t.Y)
		if d < 70 {
			m.State, m.T = MCircle, 0.8+w.Rng.Float()*1.4
			if m.Alpha {
				m.T = 0.4
			}
		} else {
			w.steer(a, t.X, t.Y, speed, dt)
		}
	case MCircle:
		if t == nil {
			m.State = MWander
			break
		}
		m.Angle += dt * 1.2
		r := 62.0
		if m.Alpha {
			r = 80
		}
		tx, ty := t.X+math.Cos(m.Angle)*r, t.Y+math.Sin(m.Angle)*r*0.7
		w.steer(a, tx, ty, speed*0.7, dt)
		a.FaceToward(t.X, t.Y)
		if m.T <= 0 {
			m.State, m.T = MWindup, 0.45
			if m.Alpha {
				m.T = 0.6
			}
			m.LX, m.LY = t.X, t.Y
			w.Sound("growl", a)
		}
	case MWindup:
		a.FaceToward(m.LX, m.LY)
		if w.Rng.Chance(dt * 30) {
			w.Emit(a.Map, PDust, a.X, a.Y, 2, 1, 0xd8c8a8)
		}
		if m.T <= 0 {
			m.State, m.T = MLunge, 0.28
			if t != nil {
				m.LX, m.LY = t.X, t.Y
			}
			dx, dy := m.LX-a.X, m.LY-a.Y
			l := math.Hypot(dx, dy) + 0.01
			a.Cb.DX, a.Cb.DY = dx/l, dy/l
			m.Hit = false
			if m.Alpha {
				m.T = 0.4
			}
		}
	case MLunge:
		sp := 330.0
		if m.Alpha {
			sp = 380
		}
		w.moveBy(a, a.Cb.DX*sp*dt*slow, a.Cb.DY*sp*dt*slow)
		a.Moving = true
		if t != nil && !m.Hit && dist(a.X, a.Y, t.X, t.Y) < 22+a.Size {
			m.Hit = true
			w.Damage(a, t, m.Dmg, a.Cb.DX, a.Cb.DY, 160, false)
		}
		if m.T <= 0 {
			m.State, m.T = MRecover, 0.6
			if m.Alpha {
				// shockwave slam
				w.Emit(a.Map, PRing, a.X, a.Y, 0, 1, 0xc080ff)
				w.Shake = 5
				for _, x := range w.Actors {
					if x != a && x.Mon == nil && x.Map == a.Map && dist(x.X, x.Y, a.X, a.Y) < 70 {
						dx, dy := x.X-a.X, x.Y-a.Y
						l := math.Hypot(dx, dy) + 0.01
						w.Damage(a, x, 10, dx/l, dy/l, 220, true)
					}
				}
			}
		}
	case MRecover, MHurt:
		if m.T <= 0 {
			m.State = MChase
		}
	case MFlee:
		if t != nil {
			dx, dy := a.X-t.X, a.Y-t.Y
			l := math.Hypot(dx, dy) + 0.01
			w.steer(a, a.X+dx/l*60, a.Y+dy/l*60, speed*1.1, dt)
		}
		if m.T <= 0 {
			if a.Map == w.Over && m.Raid {
				a.Removed = true
				w.raiderHome(a) // it runs for home
			}
			m.State = MWander
			a.HP = math.Min(a.MaxHP, a.HP+10)
		}
	}
	// keep wolves apart
	for _, o := range w.Actors {
		if o != a && o.Mon != nil && o.Map == a.Map && !o.Removed {
			dx, dy := a.X-o.X, a.Y-o.Y
			d := math.Hypot(dx, dy)
			if d < 20 && d > 0.01 {
				w.moveBy(a, dx/d*30*dt, dy/d*30*dt)
			}
		}
	}
}

func (w *World) steer(a *Actor, x, y, speed, dt float64) {
	dx, dy := x-a.X, y-a.Y
	d := math.Hypot(dx, dy)
	if d < 1 {
		return
	}
	step := math.Min(d, speed*dt)
	if !w.moveBy(a, dx/d*step, dy/d*step) {
		// slide sideways around obstacles
		w.moveBy(a, -dy/d*step, dx/d*step)
	}
	a.Moving = true
	a.Dir = dirFromVec(dx, dy)
}

// maintainWildlife: the Hollowing's wolves, and the real packs' raids.
// Grey wolves are the country's own animals (ecolive.go puts them on the
// map); nothing here makes one. The hollow wolves are the blight's
// creatures, not animals: they gather at the north-west den while the
// Wardens are hunting them, and now and then walk the woods at night.
func (w *World) maintainWildlife() {
	hollow, raiders := 0, 0
	for _, a := range w.Actors {
		if a.Mon != nil && !a.Removed && a.Map == w.Over {
			if a.Mon.Corrupt {
				hollow++
			}
			if a.Mon.Raid {
				raiders++
			}
		}
	}
	dens := []pt{{8, 10}, {104, 12}, {100, 76}, {6, 72}}
	h := w.Hour()
	night := h > 21 || h < 4
	st := w.questStage("main")
	want, at := 0, dens[0]
	switch {
	case st == 3 || st == 4:
		want = 3 // the hunt for the hollow-eyed wolves
	case night && w.Rng.Chance(0.06):
		want, at = 2, dens[w.Rng.Intn(len(dens))]
	}
	if hollow < want {
		x, y := tileCenter(at.X, at.Y)
		if w.Over.Walkable(at.X, at.Y) && dist(x, y, w.Player.X, w.Player.Y) > 14*TS {
			for i := hollow; i < want; i++ {
				w.SpawnWolf(w.Over, x+w.Rng.FRange(-30, 30), y+w.Rng.FRange(-30, 30), true, false, false)
			}
		}
	}
	// a hungry pack comes down on the farm by night
	if raiders == 0 && night && w.Day() > 1 && w.Rng.Chance(0.12) && w.packRaid() {
		ev := w.NewEvent(EvWolves, nil, nil, "farm", 0.6, false)
		if gil := w.ByName["Gil Barrow"]; gil != nil {
			gil.NPC.Knows[ev.ID] = true
		}
		w.Say("Wolves raid the farm!")
		w.offerQuest("Gil Barrow", "wolves")
	}
	// remove old raiders at dawn
	if h > 6 && h < 7 {
		for _, a := range w.Actors {
			if a.Mon != nil && a.Mon.Raid && dist(a.X, a.Y, w.Player.X, w.Player.Y) > 12*TS {
				a.Removed = true
				w.raiderHome(a)
			}
		}
	}
	// prune removed actors that aren't persistent villagers
	k := 0
	for _, a := range w.Actors {
		if a.Removed && a.Kind != KNPC && a != w.Player {
			continue
		}
		w.Actors[k] = a
		k++
	}
	w.Actors = w.Actors[:k]
}

// Promote raises the player a Warden rank after the Captain's exam.
func (w *World) Promote(captain *Actor) {
	p := w.Player
	if p.P.Rank >= len(RankNames)-1 {
		return
	}
	p.P.Rank++
	r := RankNames[p.P.Rank]
	pay := 60 * p.P.Rank
	p.Coins += pay
	captain.Say("On your feet, "+r+". You've earned it.", 4)
	w.ChronicleKind(HPlayer, 3, fmt.Sprintf("%s passed the Captain's exam and was made %s.", p.Name, r), p.ID)
	w.AddFame(10)
	w.Toast(fmt.Sprintf("Promoted to %s! (+%d gold)", r, pay), 0xffe060)
	ev := w.NewEvent(EvPromotion, p, nil, "Warden Post", 0.6, false)
	ev.Text = r
	for _, a := range w.Actors {
		if a.NPC != nil && (a.NPC.Role == RoleWarden || a.NPC.R(p.ID).Aff > 30) {
			a.NPC.Knows[ev.ID] = true
		}
	}
}
