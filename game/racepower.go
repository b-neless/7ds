package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Racial powers: every people has one gift you can call on (X), with a
// cooldown. They're part of who you are, not spells: no mana, no affinity.

type RacePower struct {
	Name     string
	Desc     string
	Cooldown float64 // seconds
	Dur      float64 // seconds the effect lasts (0: instant)
}

var racePowers = [NumRaces]RacePower{
	Human:      {"Second Wind", "Dig deep: stamina restored and a burst of speed.", 60, 6},
	Sylph:      {"Take Wing", "Fly for a few seconds: over water, hedges and fences.", 45, 5},
	Stoneborn:  {"Stone Skin", "Your skin hardens to rock: much less damage taken.", 50, 10},
	Duskborn:   {"Night Hunger", "Your blows drink life: each hit heals you.", 50, 8},
	Lumen:      {"Radiant Ward", "A barrier of light absorbs harm, and mends a little.", 55, 10},
	Wildkin:    {"Keen Senses", "Smell and hear everything near: people and beasts show through walls.", 40, 15},
	Faelorn:    {"Verdant Mend", "The green thread knits you whole, faster among trees.", 50, 5},
	Cinderkin:  {"Infernal Form", "Horns blaze, skin smoulders: far stronger blows, fire at your feet. Exhausting.", 75, 12},
	Wyrmblood:  {"Dragon's Roar", "A roar from an older age: beasts flee and people flinch.", 50, 0},
	Giant:      {"Earthshaker", "Slam the ground: everything near is thrown back.", 40, 0},
	Hollowborn: {"Hollow Step", "Step through the gaps between threads, a few paces ahead, through anything.", 30, 0},
}

// UseRacePower triggers the player's racial gift.
func (w *World) UseRacePower(a *Actor) string {
	p := a.P
	if p == nil {
		return ""
	}
	rp := racePowers[p.Race]
	if p.PowerCD > 0 {
		return fmt.Sprintf("%s isn't ready (%ds).", rp.Name, int(math.Ceil(p.PowerCD)))
	}
	if a.Riding != nil && p.Race != Human && p.Race != Wildkin {
		return "Not while riding."
	}
	p.PowerCD = rp.Cooldown
	p.PowerT = rp.Dur
	switch p.Race {
	case Human:
		a.St = a.MaxSt
	case Sylph:
		w.Emit(a.Map, PMagic, a.X, a.Y-16, 10, 14, 0xc8f0d0)
	case Stoneborn:
		w.Emit(a.Map, PDust, a.X, a.Y-12, 8, 12, 0x9a9a8c)
	case Lumen:
		p.Ward = 40
		a.HP = math.Min(a.MaxHP, a.HP+15)
		w.Emit(a.Map, PMagic, a.X, a.Y-16, 14, 16, 0xfff0a0)
	case Faelorn:
		w.Emit(a.Map, PMagic, a.X, a.Y-16, 10, 12, 0x8ae06a)
	case Cinderkin:
		w.Emit(a.Map, PEmber, a.X, a.Y-14, 12, 20, 0xff7a30)
		w.Sound("fire", a)
	case Wyrmblood:
		w.Shake = math.Max(w.Shake, 5)
		w.Sound("charge", a)
		for _, t := range w.Actors {
			if t.Map != a.Map || t.Removed || dist(t.X, t.Y, a.X, a.Y) > 7*TS {
				continue
			}
			if t.Mon != nil && !t.Mon.Boss {
				t.Mon.State, t.Mon.T = MFlee, 5
				t.Mon.Target = nil
			} else if t.NPC != nil && !t.Sleeping {
				t.NPC.Emo.Fear = math.Min(1, t.NPC.Emo.Fear+0.3)
				t.FaceToward(a.X, a.Y)
				if t.BubbleT <= 0 {
					t.Say(pickStr(w, "Gods!", "What was that?!", "...!"), 2)
				}
			}
		}
	case Giant:
		w.Shake = math.Max(w.Shake, 7)
		w.Sound("rumble", a)
		w.Emit(a.Map, PDust, a.X, a.Y, 24, 24, 0xa89878)
		for _, t := range w.Actors {
			if t == a || t.Map != a.Map || t.Removed || t.NPC != nil && t.Mon == nil {
				continue
			}
			if d := dist(t.X, t.Y, a.X, a.Y); d < 4*TS && d > 0 {
				w.Damage(a, t, 18+p.Vigor*0.4, (t.X-a.X)/d, (t.Y-a.Y)/d, 320, false)
			}
		}
	case Hollowborn:
		fx, fy := dirVec(a.Dir)
		for step := 5; step >= 1; step-- {
			nx, ny := a.X+fx*float64(step)*TS, a.Y+fy*float64(step)*TS
			tx, ty := int(nx)/TS, int(ny)/TS
			if a.Map.Walkable(tx, ty) && a.Map.Block[ty*a.Map.W+tx] == 0 {
				w.Emit(a.Map, PMagic, a.X, a.Y-14, 10, 12, 0x9a5ad8)
				a.X, a.Y = nx, ny
				w.Emit(a.Map, PMagic, a.X, a.Y-14, 10, 12, 0x9a5ad8)
				break
			}
		}
	}
	return rp.Name + "!"
}

// updateRacePower: cooldowns and ongoing effects.
func (w *World) updateRacePower(a *Actor, dt float64) {
	p := a.P
	if p.PowerCD > 0 {
		p.PowerCD = math.Max(0, p.PowerCD-dt)
	}
	if p.PowerT <= 0 {
		return
	}
	p.PowerT -= dt
	switch p.Race {
	case Faelorn:
		heal := 7.0
		for _, o := range a.Map.Objects {
			if o.Kind == OTree && math.Abs(o.X-a.X) < 4*TS && math.Abs(o.Y-a.Y) < 4*TS {
				heal = 12
				break
			}
		}
		a.HP = math.Min(a.MaxHP, a.HP+heal*dt)
	case Cinderkin:
		if w.Tick%12 == 0 {
			w.Emit(a.Map, PEmber, a.X, a.Y-4, 6, 3, 0xff7a30)
			tx, ty := a.TileXY()
			if w.Tick%60 == 0 && a.Map == w.Over {
				w.Ignite(a.Map, tx, ty+1)
			}
		}
		if p.PowerT <= 0 {
			a.St = 0 // spent
			w.Toast("The fire goes out of you. You're spent.", 0xffb080)
		}
	case Lumen:
		if p.PowerT <= 0 {
			p.Ward = 0
		}
	}
}

// powerActive: is this racial effect running?
func (p *PlayerData) powerActive(r Race) bool { return p.Race == r && p.PowerT > 0 }

// racePowerDamageDealt scales the player's blows.
func (p *PlayerData) racePowerDamageDealt() float64 {
	if p.powerActive(Cinderkin) {
		return 1.45
	}
	return 1
}

// racePowerDamageTaken scales and absorbs blows to the player.
func (w *World) racePowerDamageTaken(t *Actor, dmg float64) float64 {
	p := t.P
	if p == nil {
		return dmg
	}
	if p.powerActive(Stoneborn) {
		dmg *= 0.4
	}
	if p.Ward > 0 {
		absorb := math.Min(p.Ward, dmg)
		p.Ward -= absorb
		dmg -= absorb
		w.Emit(t.Map, PMagic, t.X, t.Y-16, 6, 6, 0xfff0a0)
	}
	return dmg
}

// racePowerOnHit: life drain for the Duskborn.
func (w *World) racePowerOnHit(a *Actor, dmg float64) {
	if a.P != nil && a.P.powerActive(Duskborn) {
		a.HP = math.Min(a.MaxHP, a.HP+dmg*0.4)
		w.Emit(a.Map, PMagic, a.X, a.Y-16, 3, 4, 0xb050f0)
	}
}

// flying: Sylph on the wing ignore water and low obstacles.
func (p *PlayerData) flying() bool { return p.powerActive(Sylph) }

// drawPowerHUD shows the racial power's readiness.
func (g *Game) drawPowerHUD(fb *Img) {
	p := g.W.Player
	if p == nil || p.P == nil || bornInWorld(p) && !g.W.can(p, CapFight) {
		return // a little one has no use of a people's power yet
	}
	rp := racePowers[p.P.Race]
	col := e.Hex(0xe8dcc0)
	label := "[X] " + rp.Name
	if p.P.PowerT > 0 {
		col = e.Hex(0xffe060)
		label += fmt.Sprintf(" (%ds)", int(math.Ceil(p.P.PowerT)))
	} else if p.P.PowerCD > 0 {
		col = e.Hex(0x8a7a6a)
		label += fmt.Sprintf(" %ds", int(math.Ceil(p.P.PowerCD)))
	}
	tw := e.TextWidth(label)
	x, y := ScreenW-tw-14, ScreenH-28
	fb.BlendRect(x, y-2, tw+8, 11, 0x90000000)
	fb.Text(x+4, y, label, col, 1)
	if p.P.Sneaking {
		s := "Sneaking"
		sw := e.TextWidth(s)
		fb.BlendRect(ScreenW-sw-14, y-15, sw+8, 11, 0x90000000)
		fb.Text(ScreenW-sw-10, y-13, s, e.Hex(0xb0b8d0), 1)
	}
}

// drawSenses: a Wildkin's keen senses mark everyone nearby, walls or not.
func (g *Game) drawSenses(fb *Img) {
	w := g.W
	p := w.Player
	if p == nil || p.P == nil || !p.P.powerActive(Wildkin) {
		return
	}
	for _, a := range w.Actors {
		if a == p || a.Removed || a.Map != p.Map || dist(a.X, a.Y, p.X, p.Y) > 30*TS || (a.NPC == nil && a.Mon == nil) {
			continue
		}
		sx, sy := g.worldToScreenUp(a.X, a.Y, 20)
		if sx < 0 || sy < 0 || sx >= ScreenW || sy >= ScreenH {
			continue
		}
		col := e.Hex(0xf0f0e0)
		if a.Mon != nil {
			col = e.Hex(0xff5040)
		}
		fb.FillRect(sx-1, sy-3, 3, 1, col)
		fb.FillRect(sx-2, sy-2, 5, 3, col)
		fb.FillRect(sx-1, sy+1, 3, 1, col)
	}
}
