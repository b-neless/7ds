package engine

import "math"

// Rand is a small deterministic PRNG (xorshift64*), so worlds and art are
// reproducible from a seed and can be saved.
type Rand struct{ S uint64 }

func NewRand(seed uint64) *Rand {
	if seed == 0 {
		seed = 0x9E3779B97F4A7C15
	}
	r := &Rand{S: seed}
	r.Next()
	return r
}

func (r *Rand) Next() uint64 {
	x := r.S
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	r.S = x
	return x * 2685821657736338717
}

func (r *Rand) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.Next() % uint64(n))
}

// Range returns an int in [a, b].
func (r *Rand) Range(a, b int) int {
	if b < a {
		a, b = b, a
	}
	return a + r.Intn(b-a+1)
}

func (r *Rand) Float() float64 { return float64(r.Next()>>11) / float64(1<<53) }

func (r *Rand) FRange(a, b float64) float64 { return a + (b-a)*r.Float() }

func (r *Rand) Chance(p float64) bool { return r.Float() < p }

// Hash2 is a stateless integer hash for procedural textures.
func Hash2(x, y int, seed uint32) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + seed*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

// Rnd01 returns a stable pseudo-random value in [0,1) for a lattice point.
func Rnd01(x, y int, seed uint32) float64 {
	return float64(Hash2(x, y, seed)&0xFFFFFF) / 16777216.0
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

// ValueNoise is smooth 2D value noise in [0,1).
func ValueNoise(x, y float64, seed uint32) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := smooth(x-x0), smooth(y-y0)
	ix, iy := int(x0), int(y0)
	a := Rnd01(ix, iy, seed)
	b := Rnd01(ix+1, iy, seed)
	c := Rnd01(ix, iy+1, seed)
	d := Rnd01(ix+1, iy+1, seed)
	return a + (b-a)*fx + (c-a)*fy + (a-b-c+d)*fx*fy
}

// FBM sums octaves of value noise.
func FBM(x, y float64, oct int, seed uint32) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for i := 0; i < oct; i++ {
		sum += ValueNoise(x, y, seed+uint32(i)*101) * amp
		norm += amp
		amp *= 0.5
		x *= 2
		y *= 2
	}
	return sum / norm
}

func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func Lerp(a, b, t float64) float64 { return a + (b-a)*t }

func Approach(v, target, step float64) float64 {
	if v < target {
		return math.Min(v+step, target)
	}
	return math.Max(v-step, target)
}
