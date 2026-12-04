package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The wider peoples of Everwoven. Each has a look (ears, horns, tails,
// scales, size), a lifespan, magical leanings, a gift, and a place in
// people's opinions. Race shapes a life; it doesn't decide it.

// raceBig: giant-kin use the larger sprite and body.
func raceBig(r Race) bool { return r == Stoneborn || r == Giant }

// raceAffinity: the magic a people leans to (-1 none in particular).
var raceAffinity = map[Race][]int{
	Cinderkin:  {int(AffEmber)},
	Wyrmblood:  {int(AffEmber), int(AffSpark)},
	Faelorn:    {int(AffGale), int(AffRadiance)},
	Wildkin:    {int(AffStone), int(AffGale)},
	Giant:      {int(AffStone)},
	Hollowborn: {int(AffSpark), int(AffFrost)},
}

// raceAttitude: how an ordinary villager first feels about someone of this
// people (affection, fear, respect), before they know them.
func raceAttitude(r Race, role Role) (aff, fear, respect float64) {
	switch r {
	case Cinderkin:
		// the Burning is remembered; horned folk get the blame
		aff = -8
		if role == RolePriest {
			aff = -18
		}
	case Hollowborn:
		aff, fear = -20, 25
		if role == RoleWarden {
			aff = -28
		}
		if role == RoleScholar {
			aff, fear = 5, 0 // fascinated
		}
	case Wyrmblood:
		respect = 15
		if role == RoleChild {
			aff = 12
		}
	case Faelorn:
		if role == RoleScholar || role == RoleHerbalist {
			aff = 12
		}
	case Giant:
		if role == RoleChild {
			aff = 10
		}
		if role == RoleFarmer || role == RoleWoodcutter {
			aff = 6
		}
	case Wildkin:
		if role == RoleFisher || role == RoleWoodcutter {
			aff = 6
		}
	}
	return
}

// applyRaceAttitudes: first impressions of the player across the village.
func (w *World) applyRaceAttitudes() {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	for _, a := range w.Actors {
		if a.NPC == nil {
			continue
		}
		r := a.NPC.R(p.ID)
		if r.Fam > 0 {
			continue // they already know you
		}
		aff, fear, resp := raceAttitude(p.P.Race, a.NPC.Role)
		if raceOf(a) == p.P.Race {
			aff += 8 // kin feel kinship
		}
		r.Aff += aff
		r.Fear += fear
		r.Respect += resp
	}
}

// racialStats sets the player's racial starting stats.
func racialStats(a *Actor, pd *PlayerData) {
	switch pd.Race {
	case Wildkin:
		a.Speed *= 1.1
		pd.Vigor += 4
		a.MaxSt += 20
	case Faelorn:
		pd.Arcana += 5
		a.MaxMP += 20
		a.MaxHP -= 10
	case Cinderkin:
		pd.Arcana += 3
		pd.Vigor += 3
		a.MaxHP += 10
	case Wyrmblood:
		pd.Vigor += 6
		pd.Resolve += 2
		a.MaxHP += 25
	case Giant:
		a.Speed *= 0.9
		a.MaxHP += 80
		pd.Vigor += 10
		a.Size = 7
		a.Big = true
	case Hollowborn:
		pd.Arcana += 4
		pd.Resolve += 4
		a.MaxMP += 15
	}
}

// naturalArmour: scales and hides.
func naturalArmour(r Race) float64 {
	switch r {
	case Wyrmblood:
		return 6
	case Giant:
		return 3
	}
	return 0
}

// growthFactor: how quickly a people learns a kind of thing.
func growthFactor(r Race, stat string) float64 {
	switch {
	case r == Faelorn && stat == "arcana":
		return 1.25
	case r == Human:
		return 1.1
	case r == Giant && stat == "vigor":
		return 1.2
	case r == Wildkin && stat == "vigor":
		return 1.1
	}
	return 1
}

// raceDamageTaken scales damage by the target's people.
func raceDamageTaken(t, src *Actor) float64 {
	if t.P == nil {
		return 1
	}
	switch t.P.Race {
	case Hollowborn:
		if src != nil && src.Mon != nil && src.Mon.Corrupt {
			return 0.5 // the Hollowing knows its own
		}
	}
	return 1
}

// paintRaceFeatures draws ears, horns, scales and marks over the hair.
func paintRaceFeatures(img *Img, l *Look, dir, x0, x1, top, y1, eyeY, cx int) {
	side := dir == DirLeft
	skin := e.Hex(l.Skin)
	hatted := l.Hat == HatHelm || l.Hat == HatHood
	switch l.Race {
	case Wildkin:
		if hatted {
			return
		}
		fur := e.Lighten(e.Hex(l.HairC), 0.12)
		inner := e.Hex(0xf0b0a8)
		ear := func(x int, flip bool) {
			// a tall pointed ear: 4 wide at the base, 6 high
			for i := 0; i < 6; i++ {
				w := 4 - i*4/6
				for j := 0; j < w; j++ {
					xx := x + j
					if flip {
						xx = x - j
					}
					img.Set(xx, top-i, fur)
				}
			}
			d := 1
			if flip {
				d = -1
			}
			img.Set(x+d, top-1, inner)
			img.Set(x+d, top-2, inner)
			img.Set(x+d*2, top-1, inner)
		}
		if side {
			ear(x0+4, false)
		} else {
			ear(x0+1, false)
			ear(x1-1, true)
		}
	case Faelorn:
		ey := (top + y1) / 2
		sk2 := e.Shade(skin, 0.86)
		if dir == DirDown {
			for i := 1; i <= 3; i++ {
				img.Set(x0-i, ey-i+1, skin)
				img.Set(x1+i, ey-i+1, sk2)
			}
		} else if side {
			for i := 1; i <= 3; i++ {
				img.Set(x1-1+i/2, ey-i, sk2)
			}
		}
		// a leaf at the temple
		if !hatted && dir != DirUp {
			img.Set(x1-2, top+1, e.Hex(0x4aa84a))
			img.Set(x1-1, top, e.Hex(0x6ac85a))
		}
	case Cinderkin, Wyrmblood:
		if l.Hat == HatHelm {
			return
		}
		bone := e.Hex(0xe8dcc0)
		if l.Race == Wyrmblood {
			bone = e.Hex(0x4a5a5a)
		}
		dk := e.Shade(bone, 0.75)
		if l.Race == Cinderkin {
			// curling horns rising from the brow
			pts := [][2]int{{0, 0}, {-1, -1}, {-1, -2}, {0, -3}}
			for _, hx := range []int{x0 + 2, x1 - 2} {
				if side && hx == x1-2 {
					continue
				}
				flip := 1
				if hx > cx {
					flip = -1
				}
				for i, p := range pts {
					c := bone
					if i == len(pts)-1 {
						c = dk
					}
					img.Set(hx+p[0]*flip, top-1+p[1], c)
				}
			}
		} else {
			// swept-back horns along the head
			for i := 0; i < 4; i++ {
				if side {
					img.Set(x1-1+i/2, top+1-i/2+i/3, bone)
				} else {
					img.Set(x0+1-i/2, top+1-i, bone)
					img.Set(x1-1+i/2, top+1-i, dk)
				}
			}
			// scales on the cheeks
			if dir != DirUp {
				sc := e.Mix(skin, e.Hex(0x3a8a6a), 0.55)
				img.Set(x0+1, eyeY+1, sc)
				img.Set(x0+1, eyeY+2, e.Shade(sc, 0.85))
				if !side {
					img.Set(x1-1, eyeY+1, sc)
					img.Set(x1-1, eyeY+2, e.Shade(sc, 0.85))
				}
			}
		}
	case Hollowborn:
		if dir != DirUp {
			v := e.Hex(0x9a5ad8)
			img.Set(x0+2, eyeY-2, v)
			img.Set(x0+3, eyeY-3, v)
			img.Set(x0+2, eyeY+3, e.Shade(v, 0.8))
			if !side {
				img.Set(x1-2, eyeY+2, v)
			}
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// paintTail draws a tail: behind the body, or over it in back view.
func paintTail(img *Img, l *Look, dir, cx, hipY int, p Pose) {
	var col uint32
	switch l.Race {
	case Wildkin:
		col = e.Hex(l.HairC)
	case Cinderkin:
		col = e.Shade(e.Hex(l.Skin), 0.7)
	case Wyrmblood:
		col = e.Mix(e.Hex(l.Skin), e.Hex(0x3a7a5a), 0.5)
	default:
		return
	}
	sway := 0
	if p.LegA != 0 {
		sway = 1
	}
	dk := e.Shade(col, 0.78)
	switch {
	case dir == DirLeft:
		// trailing out to the right
		for i := 0; i < 6; i++ {
			y := hipY - 1 - i/2 + btoi(i > 3)*2
			x := cx + 3 + i
			w := 2
			if l.Race == Wildkin && i > 1 && i < 5 {
				w = 3
			}
			img.FillRect(x, y-w/2+sway*(i%2), 1, w, col)
		}
		if l.Race == Cinderkin {
			img.FillRect(cx+9, hipY-4, 2, 2, dk)
		}
	case dir == DirUp:
		for i := 0; i < 5; i++ {
			w := 2
			if l.Race == Wildkin && i > 0 && i < 4 {
				w = 3
			}
			img.FillRect(cx-w/2+sway*(i%2), hipY-1+i, w, 1, col)
		}
		if l.Race == Cinderkin {
			img.FillRect(cx-1, hipY+4, 3, 2, dk)
		}
	default:
		// facing us: the tip shows to one side
		img.FillRect(cx+4, hipY-2+sway, 2, 3, col)
		img.Set(cx+6, hipY-3+sway, dk)
	}
}

// raceRegen: passive healing some peoples enjoy.
func (w *World) raceRegen(a *Actor, dt float64) {
	p := a.P
	switch p.Race {
	case Faelorn:
		// among trees, the woodland heals
		for _, o := range a.Map.Objects {
			if o.Kind == OTree && !o.Hidden && math.Abs(o.X-a.X) < 3*TS && math.Abs(o.Y-a.Y) < 3*TS {
				a.HP = math.Min(a.MaxHP, a.HP+dt*0.8)
				return
			}
		}
	case Wildkin:
		a.St = math.Min(a.MaxSt, a.St+dt*6)
	}
}

func raceMarkColor(r Race) uint32 {
	switch r {
	case Human:
		return 0x3a5a8a
	case Sylph:
		return 0x4ac08a
	case Stoneborn, Giant:
		return 0x8a6a4a
	case Duskborn, Hollowborn:
		return 0xb050f0
	case Lumen:
		return 0xf0c040
	case Cinderkin:
		return 0xf08030
	case Wyrmblood:
		return 0x3a8a6a
	case Faelorn:
		return 0x4aa84a
	}
	return 0x8a5a36
}
