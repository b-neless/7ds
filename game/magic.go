package game

import (
	"math"
)

// Innate magic. Each affinity has a primary spell and a secondary unlocked
// by mastery, and every spell touches the world: fire burns grass, frost
// freezes rivers into walkable ice, gusts snuff fires, stone raises walls,
// lightning arcs through water, light purges corruption.

func spellName(a Affinity, secondary bool) string {
	n := [NumAff][2]string{
		{"Firebolt", "Ring of Flame"},
		{"Ice Shard", "Glacial Path"},
		{"Gust", "Gale Step"},
		{"Stone Spike", "Earthen Wall"},
		{"Chain Lightning", "Static Field"},
		{"Light Lance", "Mending Light"},
		{"Unravel", "Null Field"}, // Unthread has no first spells: its power's moves (threads.go)
	}
	i := 0
	if secondary {
		i = 1
	}
	return n[a][i]
}

func spellCost(a Affinity, secondary bool) float64 {
	if secondary {
		return 28
	}
	return 12
}

func (w *World) spellPower(a *Actor) float64 {
	p := a.P
	pw := (1 + p.Arcana/35) * giftPower(p.Gift)
	if p.Injury.Head > 0 {
		pw *= 0.8 // hard to hold a weave with your head ringing
	}
	if p.Weapon == IStaff && a.Inv.Count(IStaff) > 0 {
		pw *= 1.2
	}
	if p.Race == Duskborn && w.IsNight() {
		pw *= 1.2
	}
	if p.Weapon == IWand && a.Inv.Count(IWand) > 0 {
		pw *= 1.15
	}
	if p.Equip[SlotRing] == IRelicLoom {
		pw *= 1.35
	}
	if p.Equip[SlotNeck] == ICirclet || p.Equip[SlotHead] == ICirclet {
		pw *= 1.08
	}
	return pw
}

// Cast tries to cast the primary or secondary spell toward aim (ax, ay).
func (w *World) Cast(a *Actor, secondary bool, ax, ay float64) string {
	p := a.P
	if w.inBout(a) {
		w.boutFoul(w.tourneyToday(), a, "used magic in the ring")
		return "Magic in the ring is against the rules. You're disqualified."
	}
	if bornInWorld(a) && (!a.P.MagicKnown || !w.can(a, CapCast)) {
		// a born life finds its gift (if it has one) only by being shown it
		return "You reach for something inside you, and find nothing you know how to use."
	}
	if msg := w.castBlocked(a); msg != "" {
		w.Float(a.Map, a.X, a.Y-40, "No answer", 0x9080c0)
		return msg
	}
	if p.Aff == AffUnthread {
		// the seventh thread has no first spells: its power's moves
		k := 2
		if secondary {
			k = 3
		}
		return w.CastMove(a, k, ax, ay)
	}
	w.hobby("magic", 0.2)
	lvl := masteryLevel(p.Mastery)
	if secondary && lvl < 2 {
		return "Your " + AffNames[p.Aff] + " magic isn't strong enough yet (mastery 2)."
	}
	cost := spellCost(p.Aff, secondary) * []float64{1, 1.15, 1.3, 1}[min(max(p.Gift, 0), 3)]
	if p.Weapon == IStaff && a.Inv.Count(IStaff) > 0 {
		cost *= 0.8
	}
	wCost, wPow, wCD := w.weaveMul(a) // a weave of your own (inventions.go)
	cost *= wCost
	cd := &a.Cb.CD
	if secondary {
		cd = &a.Cb.CD2
	}
	if *cd > 0 {
		return ""
	}
	if a.MP < cost {
		w.Float(a.Map, a.X, a.Y-40, "Not enough mana", 0x80a0ff)
		return ""
	}
	if a.Seat != nil {
		w.StandUp(a)
	}
	a.MP -= cost
	w.spendMana(a)
	l := math.Hypot(ax, ay)
	if l < 0.01 {
		ax, ay = dirVec(a.Dir)
		l = 1
	}
	ax, ay = ax/l, ay/l
	a.FaceToward(a.X+ax, a.Y+ay)
	a.PlayAnim(AnCast, HNone, 0.35)
	if p.Weapon == IStaff {
		a.Held = HStaff
	}
	pw := w.spellPower(a) * wPow
	col := AffColor[p.Aff]
	p.Glow, p.GlowC = 1, col
	*cd = 0.45
	sev := 0.3 + p.Arcana/200
	switch p.Aff {
	case AffEmber:
		if !secondary {
			n := 1
			if lvl >= 3 {
				n = 3
			}
			for i := 0; i < n; i++ {
				ang := math.Atan2(ay, ax) + float64(i-n/2)*0.25
				w.shoot(a, 0, math.Cos(ang), math.Sin(ang), 260, 16*pw, 4, col)
			}
			w.Sound("fire", a)
		} else {
			*cd = 4
			w.Emit(a.Map, PRing, a.X, a.Y, 0, 1, col)
			for _, t := range w.Actors {
				if t != a && t.Map == a.Map && !t.Removed && dist(t.X, t.Y, a.X, a.Y) < 80 {
					dx, dy := t.X-a.X, t.Y-a.Y
					d := math.Hypot(dx, dy) + 0.01
					w.Damage(a, t, 22*pw, dx/d, dy/d, 200, true)
					w.spellHit(a, t)
				}
			}
			tx, ty := a.TileXY()
			for i := 0; i < 12; i++ {
				an := float64(i) / 12 * math.Pi * 2
				w.Ignite(a.Map, tx+int(math.Round(math.Cos(an)*2.5)), ty+int(math.Round(math.Sin(an)*2.5)))
			}
			w.Sound("fire", a)
			sev += 0.3
		}
	case AffFrost:
		if !secondary {
			w.shoot(a, 1, ax, ay, 300, 13*pw, 3, col)
			w.Sound("ice", a)
		} else {
			*cd = 3
			for d := 1; d <= 6; d++ {
				x, y := a.X+ax*float64(d)*TS, a.Y+ay*float64(d)*TS
				for _, o := range [][2]float64{{0, 0}, {-ay, ax}, {ay, -ax}} {
					w.Freeze(a.Map, int(x+o[0]*TS)/TS, int(y+o[1]*TS)/TS)
				}
				w.Emit(a.Map, PMagic, x, y, 4, 4, col)
			}
			for _, t := range w.Actors {
				if t != a && t.Map == a.Map && !t.Removed {
					dx, dy := t.X-a.X, t.Y-a.Y
					d := math.Hypot(dx, dy)
					if d < 6*TS && (dx*ax+dy*ay)/(d+0.01) > 0.7 {
						t.Cb.Slow = 4
						w.Damage(a, t, 8*pw, ax, ay, 40, true)
						w.spellHit(a, t)
					}
				}
			}
			w.Sound("ice", a)
		}
	case AffGale:
		if !secondary {
			*cd = 0.7
			for _, t := range w.Actors {
				if t != a && t.Map == a.Map && !t.Removed {
					dx, dy := t.X-a.X, t.Y-a.Y
					d := math.Hypot(dx, dy)
					if d < 4*TS && (dx*ax+dy*ay)/(d+0.01) > 0.5 {
						w.Damage(a, t, 7*pw, ax, ay, 420*pw/1.3, true)
						if t.Mon != nil {
							t.Mon.State, t.Mon.T = MRecover, 0.8
						}
						w.spellHit(a, t)
					}
				}
			}
			// gusts blow out fires
			for _, f := range w.Fires {
				x, y := tileCenter(f.TX, f.TY)
				dx, dy := x-a.X, y-a.Y
				d := math.Hypot(dx, dy)
				if f.Map == a.Map && d < 5*TS && (dx*ax+dy*ay)/(d+0.01) > 0.4 {
					f.Life = 0
					w.Emit(f.Map, PSmoke, x, y, 6, 4, 0x8a8a92)
				}
			}
			for i := 0; i < 16; i++ {
				w.Emit(a.Map, PDust, a.X+ax*float64(i*8), a.Y+ay*float64(i*8), 10, 1, 0xe0f0e8)
			}
			w.Sound("whoosh", a)
		} else {
			*cd = 1.5
			a.Cb.Dodge = 0.35
			a.Cb.DX, a.Cb.DY = ax*1.6, ay*1.6
			a.Iframe = 0.4
			a.PlayAnim(AnDodge, HNone, 0.35)
			w.Emit(a.Map, PMagic, a.X, a.Y-8, 4, 14, col)
			w.Sound("whoosh", a)
		}
	case AffStone:
		if !secondary {
			*cd = 0.8
			n := 4
			if lvl >= 3 {
				n = 7
			}
			hit := map[*Actor]bool{}
			for d := 1; d <= n; d++ {
				x, y := a.X+ax*float64(d)*22, a.Y+ay*float64(d)*22
				w.Emit(a.Map, PDebris, x, y, 2, 4, 0xa08a6a)
				for _, t := range w.Actors {
					if t != a && t.Map == a.Map && !t.Removed && !hit[t] && dist(t.X, t.Y, x, y) < 20 {
						hit[t] = true
						w.Damage(a, t, 15*pw, ax, ay, 160, true)
						t.Cb.Stun = 0.4
						w.spellHit(a, t)
					}
				}
			}
			w.Shake = 3
			w.Sound("rumble", a)
		} else {
			*cd = 5
			cx, cy := a.X+ax*2*TS, a.Y+ay*2*TS
			px, py := -ay, ax
			for i := -1; i <= 1; i++ {
				tx, ty := int(cx+px*float64(i)*TS)/TS, int(cy+py*float64(i)*TS)/TS
				if a.Map.Walkable(tx, ty) {
					o := w.put(a.Map, ORockWall, tx, ty, 1, 1, single(PaintRock(uint32(tx*7+ty), 0, a.Map.Under), 16, 25))
					o.HP, o.MaxHP = 60, 60
					o.Life = 25
				}
			}
			w.Shake = 4
			w.Sound("rumble", a)
		}
	case AffSpark:
		if !secondary {
			*cd = 0.6
			w.chain(a, a.X+ax*20, a.Y+ay*20-10, 3+lvl, 15*pw, map[*Actor]bool{})
			w.Sound("zap", a)
		} else {
			*cd = 4
			w.Emit(a.Map, PRing, a.X, a.Y, 0, 1, col)
			for _, t := range w.Actors {
				if t != a && t.Map == a.Map && !t.Removed {
					d := dist(t.X, t.Y, a.X, a.Y)
					inWater := a.Map.At(int(t.X)/TS, int(t.Y)/TS).IsWater()
					if d < 90 || (inWater && d < 240) {
						t.Cb.Stun = 1.5
						w.Damage(a, t, 12*pw, 0, 0, 0, true)
						w.spellHit(a, t)
					}
				}
			}
			w.Flash = 0.3
			w.Sound("zap", a)
		}
	case AffRadiance:
		if !secondary {
			w.shoot(a, 5, ax, ay, 340, 14*pw, 3, col)
			w.Sound("light", a)
		} else {
			*cd = 6
			a.HP = math.Min(a.MaxHP, a.HP+30*pw)
			for _, t := range w.Actors {
				if t != a && t.Map == a.Map && t.Mon == nil && dist(t.X, t.Y, a.X, a.Y) < 90 {
					t.HP = math.Min(t.MaxHP, t.HP+25*pw)
					if t.KO && t.NPC != nil {
						t.KOT = 1
					}
					if t.NPC != nil {
						t.NPC.R(a.ID).Aff += 2
					}
				}
			}
			w.Emit(a.Map, PStar, a.X, a.Y-12, 10, 30, col)
			w.Sound("light", a)
		}
	}
	*cd *= wCD
	w.Grow(a, "arcana", 0.02, 0)
	w.Grow(a, "mastery", 0.3, 0)
	w.Broadcast(&Stimulus{Kind: StSpell, Map: a.Map, X: a.X, Y: a.Y, Radius: 10 * TS, Actor: a, Severity: math.Min(1, sev), NeedLOS: true})
	w.questEvent("cast", "")
	return ""
}

func (w *World) spellHit(a, t *Actor) {
	w.Grow(a, "arcana", 0.15, w.ValorOf(t))
	w.Grow(a, "mastery", 1, w.ValorOf(t))
	if t.Kind == 0 && t.NPC == nil {
		return
	}
}

func (w *World) shoot(a *Actor, kind int, ax, ay, speed, dmg, r float64, col uint32) {
	pr := &Projectile{Map: a.Map, X: a.X + ax*14, Y: a.Y + ay*10, VX: ax * speed, VY: ay * speed, Owner: a, Kind: kind, Dmg: dmg, Life: 1.1, Radius: r, Col: col, hit: map[*Actor]bool{}}
	w.Projs = append(w.Projs, pr)
}

func (w *World) chain(a *Actor, x, y float64, hops int, dmg float64, hit map[*Actor]bool) {
	var best *Actor
	bd := 130.0
	for _, t := range w.Actors {
		if t == a || t.Map != a.Map || t.Removed || t.KO || hit[t] {
			continue
		}
		if t.NPC != nil && a.Cb.Spar != t && t.Kind != KKnight && len(hit) == 0 {
			// prefer monsters; villagers only if they're the only thing there
		}
		if d := dist(x, y, t.X, t.Y-10); d < bd {
			if t.NPC != nil && t.Kind != KKnight {
				d += 60
			}
			if d < bd {
				bd, best = d, t
			}
		}
	}
	if best == nil {
		w.Emit(a.Map, PMagic, x, y+10, 10, 8, 0xb0a0ff)
		return
	}
	hit[best] = true
	w.lightningArc(a.Map, x, y, best.X, best.Y-14)
	dx, dy := best.X-x, best.Y-y
	l := math.Hypot(dx, dy) + 0.01
	w.Damage(a, best, dmg, dx/l, dy/l, 60, true)
	best.Cb.Stun = 0.25
	w.spellHit(a, best)
	if hops > 1 {
		w.chain(a, best.X, best.Y-14, hops-1, dmg*0.8, hit)
	}
}

func (w *World) lightningArc(m *Map, x0, y0, x1, y1 float64) {
	n := int(dist(x0, y0, x1, y1)/6) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		x := x0 + (x1-x0)*t + w.Rng.FRange(-4, 4)
		y := y0 + (y1-y0)*t + w.Rng.FRange(-4, 4)
		p := &Particle{Kind: PMagic, Map: m, X: x, Y: y + 10, Z: 10, Life: 0.25, Max: 0.25, Col: 0xd0c8ff, Glow: true}
		w.Parts = append(w.Parts, p)
	}
}

// Freeze turns a water tile into ice for a while.
func (w *World) Freeze(m *Map, tx, ty int) {
	if !m.At(tx, ty).IsWater() {
		return
	}
	orig := m.At(tx, ty)
	w.SetTile(m, tx, ty, TIce)
	w.thaw = append(w.thaw, thawCell{m: m, tx: tx, ty: ty, orig: orig, t: 40})
}

type thawCell struct {
	m      *Map
	tx, ty int
	orig   Tile
	t      float64
}

func (w *World) updateProjectiles(dt float64) {
	n := 0
	for _, pr := range w.Projs {
		pr.Life -= dt
		if pr.Seek && pr.Owner != nil {
			w.steerProj(pr, dt) // threads_fx.go
		}
		pr.X += pr.VX * dt
		pr.Y += pr.VY * dt
		dead := pr.Life <= 0
		tx, ty := int(pr.X)/TS, int(pr.Y)/TS
		t := pr.Map.At(tx, ty)
		if w.Rng.Chance(dt * 40) {
			w.Emit(pr.Map, PMagic, pr.X, pr.Y, 10, 1, pr.Col)
		}
		switch pr.Kind {
		case 1: // ice freezes water it crosses
			w.Freeze(pr.Map, tx, ty)
		}
		if t == TWall || t == TRock || t == TCliff || t == TVoid || (pr.Map.Block[ty*pr.Map.W+tx] > 0 && !t.IsWater()) {
			dead = true
		}
		for _, a := range w.Actors {
			if a == pr.Owner || a.Map != pr.Map || a.Removed || a.KO || pr.hit[a] {
				continue
			}
			if dist(a.X, a.Y-12, pr.X, pr.Y) < pr.Radius+a.Size+6 {
				pr.hit[a] = true
				dmg := pr.Dmg
				if pr.Kind == 5 && a.Mon != nil && a.Mon.Corrupt {
					dmg *= 2.2
					w.Emit(a.Map, PStar, a.X, a.Y-10, 8, 10, 0xfff0a0)
				}
				l := math.Hypot(pr.VX, pr.VY) + 0.01
				w.Damage(pr.Owner, a, dmg, pr.VX/l, pr.VY/l, 120, true)
				if pr.Kind == 1 {
					a.Cb.Slow = 2.5
				}
				if pr.St != "" && pr.StDur > 0 && !a.KO {
					w.hitWith(pr.Owner, a, 0, &MoveDef{St: pr.St, Dur: pr.StDur, A: pr.Dmg}, 0, 0, 0)
				}
				if pr.Owner.P != nil {
					w.spellHit(pr.Owner, a)
				}
				if pr.Pierce <= 0 {
					dead = true
				}
				pr.Pierce--
				break
			}
		}
		if dead {
			if pr.Kind == 0 {
				w.Ignite(pr.Map, tx, ty)
				w.Emit(pr.Map, PEmber, pr.X, pr.Y, 6, 10, 0xff8a30)
			}
			w.Emit(pr.Map, PMagic, pr.X, pr.Y, 8, 8, pr.Col)
			continue
		}
		w.Projs[n] = pr
		n++
	}
	w.Projs = w.Projs[:n]
	// thaw frozen water and crumble stone walls
	k := 0
	for _, c := range w.thaw {
		c.t -= dt
		if c.t <= 0 {
			w.SetTile(c.m, c.tx, c.ty, c.orig)
			continue
		}
		w.thaw[k] = c
		k++
	}
	w.thaw = w.thaw[:k]
	var gone []*Object
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == ORockWall {
				o.Life -= dt
				if o.Life <= 0 || o.Hidden {
					gone = append(gone, o)
					w.Emit(m, PDebris, o.X, o.Y-10, 6, 8, 0xa08a6a)
				}
			}
		}
	}
	for _, o := range gone {
		w.RemoveObject(o)
	}
}
