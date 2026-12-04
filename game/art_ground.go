package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Ground baking: each map's terrain is painted once into a large image at
// load (and patched locally when terrain changes). Natural materials get
// wobbly, organic borders from a noise offset; built materials stay crisp.

var (
	grassC  = [4]uint32{e.Hex(0x3f8a3a), e.Hex(0x56a948), e.Hex(0x6cbc52), e.Hex(0x8fd468)}
	dirtC   = e.Hex(0xcaa06a)
	sandC   = e.Hex(0xe3cf94)
	cobbleC = e.Hex(0xa8a39c)
	waterC  = e.Hex(0x4a9ad8)
	deepC   = e.Hex(0x3576be)
	farmC   = e.Hex(0x7a4e30)
	woodC2  = e.Hex(0xb07b48)
	stoneFC = e.Hex(0x9e978e)
	wallTop = e.Hex(0x4a3a30)
	cliffC  = e.Hex(0x8c7d6e)
	caveC   = e.Hex(0x5e544c)
	rockC   = e.Hex(0x2e2824)
)

type groundCtx struct {
	m      *Map
	seed   uint32
	wob    []int8
	wobW   int
	tint   []float32
	tintW  int
}

func newGroundCtx(m *Map) *groundCtx {
	g := &groundCtx{m: m, seed: m.Seed + 1234}
	g.wobW = m.W*TS/4 + 2
	wh := m.H*TS/4 + 2
	g.wob = make([]int8, g.wobW*wh*2)
	for y := 0; y < wh; y++ {
		for x := 0; x < g.wobW; x++ {
			i := (y*g.wobW + x) * 2
			g.wob[i] = int8((e.ValueNoise(float64(x)*0.18, float64(y)*0.18, g.seed) - 0.5) * 16)
			g.wob[i+1] = int8((e.ValueNoise(float64(x)*0.18, float64(y)*0.18, g.seed+77) - 0.5) * 16)
		}
	}
	g.tintW = m.W*TS/8 + 2
	th := m.H*TS/8 + 2
	g.tint = make([]float32, g.tintW*th)
	for y := 0; y < th; y++ {
		for x := 0; x < g.tintW; x++ {
			g.tint[y*g.tintW+x] = float32(e.FBM(float64(x)*0.06, float64(y)*0.06, 2, g.seed+9))
		}
	}
	return g
}

func (g *groundCtx) mat(px, py int) Tile {
	m := g.m
	tx, ty := px/TS, py/TS
	t := m.At(tx, ty)
	if !t.Natural() {
		return t
	}
	i := ((py/4)*g.wobW + px/4) * 2
	if i < 0 || i+1 >= len(g.wob) {
		return t
	}
	t2 := m.At((px+int(g.wob[i]))/TS, (py+int(g.wob[i+1]))/TS)
	if t2.Natural() {
		// keep water bodies a little rounder than land patches
		return t2
	}
	return t
}

func (g *groundCtx) tintAt(px, py int) float64 {
	i := (py/8)*g.tintW + px/8
	if i < 0 || i >= len(g.tint) {
		return 0.5
	}
	return float64(g.tint[i])
}

func (g *groundCtx) color(t Tile, px, py int) uint32 {
	sd := g.seed
	n := e.Rnd01(px, py, sd)
	switch t {
	case TGrass, TPlateau:
		tn := g.tintAt(px, py)
		c := e.Mix(grassC[1], e.Hex(0x7ab048), (tn-0.35)*1.6)
		if t == TPlateau {
			c = e.Lighten(c, 0.06)
		}
		// tufts on a 7px lattice
		cx, cy := px/7, py/7
		h := e.Rnd01(cx, cy, sd+3)
		lx, ly := px%7, py%7
		if h > 0.72 {
			if (lx == 3 && ly >= 2 && ly <= 4) || (ly == 4 && (lx == 2 || lx == 4)) {
				return e.Shade(c, 0.8)
			}
			if lx == 3 && ly == 1 {
				return e.Lighten(c, 0.25)
			}
		}
		if h < 0.04 && lx >= 2 && lx <= 3 && ly >= 2 && ly <= 3 {
			return []uint32{e.Hex(0xf4f0f0), e.Hex(0xf0d040), e.Hex(0xe86a9a)}[int(e.Rnd01(cx, cy, sd+4)*3)]
		}
		if n > 0.94 {
			return e.Lighten(c, 0.12)
		}
		if n < 0.05 {
			return e.Shade(c, 0.88)
		}
		return c
	case TDirt, TDoorway:
		if t == TDoorway {
			tx, ty := px/TS, py/TS
			b := g.m.BldAt(tx, ty)
			if b >= 0 {
				lx, ly := px%TS, py%TS
				if lx > 5 && lx < 27 && ly > 8 && ly < 26 {
					c := e.Hex(0x9a3a3a)
					if lx == 6 || lx == 26 || ly == 9 || ly == 25 || (lx+ly)%6 == 0 {
						c = e.Hex(0xc8a050)
					}
					return c
				}
				return g.color(TFloorWood, px, py)
			}
		}
		c := e.Mix(dirtC, e.Hex(0xb8905a), g.tintAt(px, py))
		cx, cy := px/5, py/5
		if e.Rnd01(cx, cy, sd+5) > 0.9 {
			lx, ly := px%5, py%5
			if lx >= 1 && lx <= 2 && ly >= 1 && ly <= 2 {
				if ly == 1 {
					return e.Hex(0xe8d0a0)
				}
				return e.Hex(0x9a8060)
			}
		}
		return e.Shade(c, 0.95+n*0.08)
	case TSand:
		if n > 0.9 {
			return e.Shade(sandC, 0.9)
		}
		return e.Shade(sandC, 0.97+n*0.05)
	case TCobble:
		row := py / 7
		off := (row % 2) * 5
		col := (px + off) / 10
		lx, ly := (px+off)%10, py%7
		if lx == 0 || ly == 0 {
			return e.Hex(0x6c6762)
		}
		v := 0.88 + 0.2*e.Rnd01(col, row, sd+6)
		c := e.Shade(cobbleC, v)
		if ly == 1 || lx == 1 {
			c = e.Lighten(c, 0.12)
		}
		if ly == 6 || lx == 9 {
			c = e.Shade(c, 0.82)
		}
		return c
	case TWater, TDeep:
		c := waterC
		if t == TDeep {
			c = deepC
		}
		return e.Shade(c, 0.97+n*0.04)
	case TFarm:
		c := farmC
		if py%8 < 2 {
			c = e.Shade(c, 0.75)
		} else if py%8 == 2 {
			c = e.Lighten(c, 0.12)
		}
		return e.Shade(c, 0.94+n*0.1)
	case TFloorWood:
		row := py / 8
		seg := 48 + int(e.Rnd01(row, 0, sd+7)*16)
		off := int(e.Rnd01(row, 1, sd+7) * 40)
		plank := (px + off) / seg
		c := e.Shade(woodC2, 0.88+0.18*e.Rnd01(plank, row, sd+8))
		ly := py % 8
		if ly == 0 {
			return e.Shade(woodC2, 0.62)
		}
		if (px+off)%seg == 0 {
			return e.Shade(woodC2, 0.7)
		}
		if ly == 1 {
			c = e.Lighten(c, 0.1)
		}
		if e.Rnd01(px/6, py, sd+9) > 0.85 {
			c = e.Shade(c, 0.93)
		}
		return c
	case TFloorStone:
		lx, ly := px%16, py%16
		if lx == 0 || ly == 0 {
			return e.Shade(stoneFC, 0.7)
		}
		c := e.Shade(stoneFC, 0.92+0.12*e.Rnd01(px/16, py/16, sd+10))
		if lx == 1 || ly == 1 {
			c = e.Lighten(c, 0.08)
		}
		return e.Shade(c, 0.97+n*0.05)
	case TWall:
		c := e.Shade(wallTop, 0.95+n*0.08)
		lx, ly := px%TS, py%TS
		tx, ty := px/TS, py/TS
		// lighter rims where the wall meets the interior floor
		if !g.m.At(tx, ty+1).Walkable() && ly > 28 {
			return c
		}
		if g.m.At(tx, ty+1) != TWall && ly >= 29 {
			return e.Hex(0x2a1e18)
		}
		if g.m.At(tx-1, ty) != TWall && lx < 2 || g.m.At(tx+1, ty) != TWall && lx > 29 {
			return e.Lighten(c, 0.2)
		}
		if g.m.At(tx, ty-1) != TWall && ly < 2 {
			return e.Lighten(c, 0.2)
		}
		return c
	case TCliff:
		tx, ty := px/TS, py/TS
		depth := 0
		for g.m.At(tx, ty-depth-1) == TCliff {
			depth++
		}
		ly := depth*TS + py%TS
		above := g.m.At(tx, ty-depth-1)
		if (above == TPlateau || above == TGrass) && ly < 4 {
			return grassC[2]
		}
		if ly < 6 {
			return e.Shade(cliffC, 1.15)
		}
		strata := (ly + int(e.Rnd01(px/6, 0, sd+11)*3)) % 9
		c := e.Shade(cliffC, 0.85+0.25*e.Rnd01(px/5, ly/9, sd+12))
		if strata == 0 {
			c = e.Shade(cliffC, 0.62)
		} else if strata == 1 {
			c = e.Lighten(c, 0.1)
		}
		if e.Rnd01(px/3, ly/12, sd+13) > 0.93 {
			c = e.Shade(c, 0.6)
		}
		// darker toward the base
		return e.Shade(c, 1-float64(ly)/float64(TS*3)*0.4)
	case TStairs:
		ly := py % 8
		c := e.Hex(0xb0a594)
		if ly < 2 {
			c = e.Lighten(c, 0.2)
		} else if ly == 7 {
			c = e.Shade(c, 0.6)
		}
		lx := px % TS
		if (px/TS == 60 && lx < 3) || (px/TS == 61 && lx > 28) {
			c = e.Shade(c, 0.7)
		}
		return e.Shade(c, 0.95+n*0.08)
	case TBridge:
		lx := px % 7
		c := e.Shade(e.Hex(0xa8743f), 0.9+0.15*e.Rnd01(px/7, 0, sd+14))
		if lx == 0 {
			c = e.Hex(0x5a3a20)
		} else if lx == 1 {
			c = e.Lighten(c, 0.1)
		}
		ty := py / TS
		if g.m.At(px/TS, ty-1) != TBridge && py%TS < 3 || g.m.At(px/TS, ty+1) != TBridge && py%TS > 28 {
			c = e.Hex(0x6a4428)
		}
		return c
	case TCave:
		c := e.Shade(caveC, 0.9+0.15*g.tintAt(px, py)+n*0.06)
		if e.Rnd01(px/4, py/4, sd+15) > 0.93 && px%4 < 2 && py%4 < 2 {
			return e.Shade(caveC, 0.7)
		}
		return c
	case TRock:
		tx, ty := px/TS, py/TS
		if g.m.At(tx, ty+1) == TCave {
			ly := py % TS
			c := e.Shade(e.Hex(0x5a4e46), 0.85+0.2*e.Rnd01(px/5, ly/7, sd+16))
			if ly%7 == 0 {
				c = e.Shade(c, 0.7)
			}
			if ly < 3 {
				c = e.Hex(0x1e1a18)
			}
			return c
		}
		return e.Shade(rockC, 0.9+n*0.15)
	case TBurnt:
		c := e.Hex(0x3e342c)
		if n > 0.92 {
			return e.Hex(0x8a8078)
		}
		if n < 0.08 {
			return e.Hex(0x6a3a20)
		}
		return e.Shade(c, 0.9+n*0.2)
	case TIce:
		c := e.Hex(0xcfeaf7)
		if (px+py*2)%23 == 0 || (px*3-py)%31 == 0 {
			return e.Hex(0x9fd0ea)
		}
		return e.Shade(c, 0.97+n*0.04)
	}
	return e.Hex(0x0b0a10)
}

// BakeGround paints a whole map.
func BakeGround(m *Map) {
	if m.Ground == nil || m.Ground.W != m.W*TS {
		m.Ground = e.NewImage(m.W*TS, m.H*TS)
		m.WaterPx = make([]bool, m.W*TS*m.H*TS)
	}
	g := newGroundCtx(m)
	g.bake(0, 0, m.W, m.H)
}

// Rebake repaints the dirty regions of a map after terrain changes.
func Rebake(m *Map) {
	if len(m.dirty) == 0 || m.Ground == nil {
		return
	}
	g := newGroundCtxCached(m)
	for _, r := range m.dirty {
		g.bake(r[0]-1, r[1]-1, r[2]+2, r[3]+2)
	}
	m.dirty = m.dirty[:0]
}

var ctxCache = map[*Map]*groundCtx{}

func newGroundCtxCached(m *Map) *groundCtx {
	if c, ok := ctxCache[m]; ok {
		return c
	}
	c := newGroundCtx(m)
	ctxCache[m] = c
	return c
}

func (g *groundCtx) bake(tx0, ty0, tw, th int) {
	m := g.m
	tx0, ty0 = max(tx0, 0), max(ty0, 0)
	tx1, ty1 := min(tx0+tw, m.W), min(ty0+th, m.H)
	W := m.W * TS
	img := m.Ground
	for py := ty0 * TS; py < ty1*TS; py++ {
		for px := tx0 * TS; px < tx1*TS; px++ {
			t := g.mat(px, py)
			c := g.color(t, px, py)
			isW := t.IsWater()
			m.WaterPx[py*W+px] = isW
			// borders
			if t != TWall && t != TCliff && t != TRock && t != TVoid {
				up := g.mat(px, py-1)
				up2 := g.mat(px, py-2)
				switch {
				case isW && (!up.IsWater() || !g.mat(px, py-3).IsWater()):
					c = e.Lighten(c, 0.45)
				case isW && (!g.mat(px-2, py).IsWater() || !g.mat(px+2, py).IsWater() || !g.mat(px, py+2).IsWater()):
					c = e.Lighten(c, 0.3)
				case !isW && g.mat(px, py+1).IsWater():
					c = e.Shade(c, 0.6)
				case (t == TDirt || t == TSand || t == TFarm || t == TCobble || t == TBridge) && (up == TGrass || up == TPlateau):
					c = e.Shade(c, 0.78)
				case (t == TDirt || t == TSand || t == TFarm) && (up2 == TGrass || up2 == TPlateau):
					c = e.Shade(c, 0.9)
				case (t == TGrass || t == TPlateau) && (g.mat(px, py+1) == TDirt || g.mat(px, py+1) == TSand):
					c = e.Lighten(c, 0.12)
				}
				// cliff and wall shadows
				tyAbove := (py - 1) / TS
				if m.At(px/TS, tyAbove) == TCliff && t != TCliff && t != TStairs {
					d := py % TS
					if d < 10 {
						c = e.Shade(c, 0.55+float64(d)*0.045)
					}
				}
				if t == TCave && m.At(px/TS, (py-1)/TS) == TRock {
					d := py % TS
					if d < 8 {
						c = e.Shade(c, 0.6+float64(d)*0.05)
					}
				}
				if t == TFloorWood || t == TFloorStone || t == TDoorway {
					// soft shadow under the back wall and along side walls
					if m.At(px/TS, (py-6)/TS) == TWall && py%TS < 8 {
						c = e.Shade(c, 0.7+float64(py%TS)*0.035)
					}
					if m.At((px-5)/TS, py/TS) == TWall && px%TS < 5 {
						c = e.Shade(c, 0.8)
					}
				}
				// building shadows on the ground (sun from the upper left)
				if !isW && m.Bld[(py/TS)*m.W+px/TS] < 0 {
					if b := m.BldAt((px-10)/TS, py/TS); b >= 0 && m.BldAt(px/TS, py/TS) < 0 {
						c = e.Shade(c, 0.78)
					} else if b := m.BldAt(px/TS, (py-5)/TS); b >= 0 && py%TS < 5 {
						c = e.Shade(c, 0.8)
					}
				}
			}
			img.Pix[py*W+px] = c
		}
	}
}

// SetTile changes terrain at runtime and schedules a local rebake.
func (w *World) SetTile(m *Map, tx, ty int, t Tile) {
	if !m.In(tx, ty) || m.At(tx, ty) == t {
		return
	}
	m.Set(tx, ty, t)
	m.MarkDirty(tx, ty, 1, 1)
}
