package game

import (
	"fmt"
	"math"
	"sort"
)

// The seas round the realm, counted stretch by stretch: shoals of herring
// and cod, seals on the skerries, dolphins and sharks after the fish,
// whales on their long roads, gulls and puffins on the cliffs, mussel and
// oyster beds along the shore, and in the warm southern water the reefs,
// which shelter the fish. Each grows to what its water holds, eats and is
// eaten, and is taken by the coast towns: the fishing fleets take fish
// (and the towns' catch is only as good as the shoals), some peoples hunt
// whales and seals, the shore folk gather shellfish. Hunted too hard, a
// kind dies out of a stretch of sea; if it's gone from every stretch, it
// is gone for good.

type MarineKind struct {
	Key, Name string
	K         float64 // what a stretch of sea holds (per sea square)
	Rate      float64 // growth a day
	Eats      string  // prey kind, if it hunts
	Need      float64 // what each eats a day, of the prey
	Warm      bool    // only in the warm southern water
	Roams     bool    // moves between stretches
	Desc      string
}

var marineKinds = []MarineKind{
	{Key: "herring", Name: "herring", K: 400, Rate: 0.02, Desc: "great silver shoals, the coast towns' bread"},
	{Key: "cod", Name: "cod", K: 60, Rate: 0.008, Eats: "herring", Need: 0.5, Desc: "big cod on the banks"},
	{Key: "seal", Name: "grey seals", K: 1.5, Rate: 0.002, Eats: "herring", Need: 6, Desc: "seals hauled out on the skerries"},
	{Key: "dolphin", Name: "dolphins", K: 0.8, Rate: 0.0015, Eats: "herring", Need: 8, Roams: true, Desc: "dolphins riding the bow waves"},
	{Key: "shark", Name: "basking and blue sharks", K: 0.4, Rate: 0.001, Eats: "cod", Need: 1.5, Roams: true, Desc: "sharks, slow and huge"},
	{Key: "whale", Name: "great whales", K: 0.15, Rate: 0.0006, Eats: "herring", Need: 30, Roams: true, Desc: "whales blowing far out"},
	{Key: "seabird", Name: "gulls and puffins", K: 6, Rate: 0.004, Eats: "herring", Need: 0.6, Desc: "the cliffs white with gulls and puffins"},
	{Key: "shellfish", Name: "mussel and oyster beds", K: 30, Rate: 0.004, Desc: "mussel and oyster beds along the shore"},
	{Key: "reef", Name: "reefs", K: 3, Rate: 0.0005, Warm: true, Desc: "reefs of bright coral under the warm water, thick with small fish"},
}

func marineIdx(key string) int {
	for i, k := range marineKinds {
		if k.Key == key {
			return i
		}
	}
	return -1
}

type SeaZone struct {
	X, Y  int // the stretch's middle
	Sea   int // sea squares in it
	Warm  bool
	Pop   []float64
	Gone  []bool  `json:",omitempty"`
	Taken float64 // fish landed last
}

// seas: the stretches of sea, laid out once.
func (w *World) seas() []*SeaZone {
	r := w.Realm
	if len(r.Seas) > 0 {
		for _, z := range r.Seas {
			if len(z.Pop) < len(marineKinds) {
				z.Pop = append(z.Pop, make([]float64, len(marineKinds)-len(z.Pop))...)
				z.Gone = append(z.Gone, make([]bool, len(marineKinds)-len(z.Gone))...)
			}
		}
		return r.Seas
	}
	for cy := 0; cy < r.H; cy += 12 {
		for cx := 0; cx < r.W; cx += 12 {
			z := &SeaZone{X: cx + 6, Y: cy + 6, Warm: cy+6 > r.H*6/10}
			for y := cy; y < min(r.H, cy+12); y++ {
				for x := cx; x < min(r.W, cx+12); x++ {
					if r.at(x, y) == RBSea {
						z.Sea++
					}
				}
			}
			if z.Sea < 10 {
				continue
			}
			z.Pop = make([]float64, len(marineKinds))
			z.Gone = make([]bool, len(marineKinds))
			for i, k := range marineKinds {
				if k.Warm && !z.Warm {
					continue
				}
				z.Pop[i] = k.K * float64(z.Sea) * 0.8
			}
			r.Seas = append(r.Seas, z)
		}
	}
	return r.Seas
}

func (z *SeaZone) cap(k MarineKind, ki int) float64 {
	c := k.K * float64(z.Sea)
	if k.Warm && !z.Warm {
		return 0
	}
	if (k.Key == "herring" || k.Key == "cod") && z.Warm {
		ri := marineIdx("reef")
		c *= 1 + 0.5*math.Min(1, z.Pop[ri]/math.Max(1, marineKinds[ri].K*float64(z.Sea))) // the reefs shelter them
	}
	return c
}

// seaOf: the stretch of sea a coast town fishes.
func (w *World) seaOf(s *Settlement) *SeaZone {
	var best *SeaZone
	bd := 1e9
	for _, z := range w.seas() {
		if d := math.Hypot(float64(z.X-s.X), float64(z.Y-s.Y)); d < bd {
			best, bd = z, d
		}
	}
	if bd > 12 {
		return nil
	}
	return best
}

// whalers: some coast peoples hunt whales and seals.
func (w *World) whalers(k *Kingdom) bool {
	return k != nil && (k.Gov == "clanholds" || hash01("whaling:"+k.Name) < 0.3)
}

// marineDay: a day in the seas.
func (w *World) marineDay(day int) {
	r := w.Realm
	zones := w.seas()
	if len(zones) == 0 {
		return
	}
	for _, z := range zones {
		for ki, k := range marineKinds {
			n := z.Pop[ki]
			if n <= 0 {
				continue
			}
			K := z.cap(k, ki)
			n += k.Rate * n * (1 - n/math.Max(0.01, K))
			if k.Eats != "" {
				pi := marineIdx(k.Eats)
				want := n * k.Need * 0.01
				got := math.Min(want, z.Pop[pi]*0.05)
				z.Pop[pi] -= got
				if got < want*0.5 {
					n *= 0.998 // hungry
				}
			}
			z.Pop[ki] = n
		}
		z.Taken = 0
	}
	// the coast towns' fleets
	for _, s := range r.Settlements {
		if s.Abandoned || s.Biome != int(RBCoast) {
			continue
		}
		z := w.seaOf(s)
		if z == nil {
			continue
		}
		fleet := float64(s.Pop) / 1000
		hi, ci := marineIdx("herring"), marineIdx("cod")
		take := math.Min(z.Pop[hi]*0.02, fleet*4)
		z.Pop[hi] -= take
		z.Taken += take
		tc := math.Min(z.Pop[ci]*0.02, fleet*0.6)
		z.Pop[ci] -= tc
		z.Taken += tc * 3
		si := marineIdx("shellfish")
		z.Pop[si] -= math.Min(z.Pop[si]*0.01, fleet*0.3)
		if k := r.K(s.Kingdom); w.whalers(k) {
			for _, key := range []string{"whale", "seal"} {
				ki := marineIdx(key)
				if z.Pop[ki] > 0 && hash01(fmt.Sprintf("whale:%s:%d:%s", s.Name, day, key)) < 0.02*fleet {
					z.Pop[ki] = math.Max(0, z.Pop[ki]-math.Max(0.05, z.Pop[ki]*0.05))
				}
			}
		}
	}
	// roamers move between stretches; the last of a kind in a stretch
	// dies out of it; gone from every stretch, gone for good
	for ki, k := range marineKinds {
		if k.Roams {
			for i, z := range zones {
				nb := zones[(i+1)%len(zones)]
				if z.Pop[ki] > z.cap(k, ki)*0.5 && nb.Pop[ki] < nb.cap(k, ki)*0.2 && !r.marineExtinct(ki) {
					move := z.Pop[ki] * 0.01
					z.Pop[ki] -= move
					nb.Pop[ki] += move
					nb.Gone[ki] = false
				}
			}
		}
		for _, z := range zones {
			min := 0.05
			if k.K > 10 {
				min = 1
			}
			if z.Pop[ki] > 0 && z.Pop[ki] < min {
				z.Pop[ki] = 0
				z.Gone[ki] = true
				if r.marineExtinct(ki) && !hasStr(r.MarineGone, k.Key) {
					r.MarineGone = append(r.MarineGone, k.Key)
					w.realmNews(day, nil, 0.4, HDisaster, fmt.Sprintf("No one has seen %s in any of the realm's seas for a year. They're thought to be gone.", k.Name))
				}
			}
		}
	}
}

// marineExtinct: gone from every stretch.
func (r *Realm) marineExtinct(ki int) bool {
	for _, z := range r.Seas {
		if z.Pop[ki] > 0 {
			return false
		}
	}
	if marineKinds[ki].Warm {
		warm := false
		for _, z := range r.Seas {
			warm = warm || z.Warm
		}
		if !warm {
			return false // (never lived here to begin with)
		}
	}
	return len(r.Seas) > 0
}

// fishFactor: how a coast town's catch stands against its sea's shoals.
func (w *World) fishFactor(s *Settlement) float64 {
	if w.Realm == nil || len(w.Realm.Seas) == 0 {
		return 1
	}
	z := w.seaOf(s)
	if z == nil {
		return 1
	}
	hi := marineIdx("herring")
	return math.Max(0.1, math.Min(1.2, z.Pop[hi]/math.Max(1, z.cap(marineKinds[hi], hi))*1.25))
}

// marineFinds: what an expedition on a coast can see, from what lives there.
func (w *World) marineFinds(x, y int) []string {
	var out []string
	for _, z := range w.seas() {
		if abs(z.X-x) > 8 || abs(z.Y-y) > 8 {
			continue
		}
		for ki, k := range marineKinds {
			if z.Pop[ki] > 0 {
				out = append(out, k.Desc)
			}
		}
	}
	sort.Strings(out)
	return out
}

// marineLines: the state of the seas, for the Archive.
func (w *World) marineLines() []string {
	var l []string
	zones := w.seas()
	for ki, k := range marineKinds {
		have, cap := 0.0, 0.0
		for _, z := range zones {
			have += z.Pop[ki]
			cap += z.cap(k, ki)
		}
		state := "plentiful"
		switch {
		case w.Realm.marineExtinct(ki):
			state = "gone from every sea"
		case have < cap*0.2:
			state = "scarce"
		case have < cap*0.5:
			state = "fewer than they were"
		}
		l = append(l, fmt.Sprintf("%s: %s.", capFirst(k.Name), state))
	}
	return l
}
