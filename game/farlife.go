package game

import (
	"fmt"
	"math"
	"sort"
)

// The far countries' small life (LIFE §114). Beyond the valley each kind
// of country has its own small creatures, counted as populations as the
// valley's own are: tree monkeys and glass frogs in the jungles, grass
// baboons and spring-hares on the savanna, jerboas and fringe-toed lizards
// in the sands, marmots and pikas in the mountains, lemmings on the
// tundra, newts in the marshes, dormice in the woods. Each grows towards
// what its country can hold, less where towns crowd the land; a war
// fought over a kingdom's ground thins what lives there; a hard winter
// thins the cold-country kinds. The realm hears when one crashes or comes
// back, and an expedition through that country counts them.

// farKind: a small creature of a kind of country.
type farKind struct {
	Name    string
	Biome   uint8
	Density float64 // per cell of its country, at the most
	Rate    float64 // how fast it comes back, a year
	Cold    bool    // a hard winter thins it
	Primate bool
}

var farKinds = []farKind{
	{"red-faced tree monkeys", RBJungle, 60, 0.25, false, true},
	{"glass frogs", RBJungle, 900, 0.6, false, false},
	{"grass baboons", RBSavanna, 40, 0.2, false, true},
	{"spring-hares", RBSavanna, 500, 0.5, false, false},
	{"jerboas", RBDesert, 400, 0.6, false, false},
	{"fringe-toed lizards", RBDesert, 700, 0.5, false, false},
	{"marmots", RBMountain, 300, 0.35, true, false},
	{"rock pikas", RBMountain, 600, 0.5, true, false},
	{"lemmings", RBTundra, 1500, 0.9, true, false},
	{"stoats in ermine", RBSnow, 40, 0.3, true, false},
	{"newts", RBMarsh, 1200, 0.5, false, false},
	{"water shrews", RBMarsh, 500, 0.6, false, false},
	{"dormice", RBForest, 800, 0.5, false, false},
	{"pine voles", RBPine, 900, 0.7, true, false},
	{"field hamsters", RBPlains, 700, 0.6, false, false},
	{"shore crabs", RBCoast, 1500, 0.5, false, false},
	{"ash-lizards", RBAshland, 200, 0.3, false, false},
}

// FarPop: one kind's numbers across the realm.
type FarPop struct {
	Kind  string
	Count float64
	Low   bool `json:",omitempty"` // told the realm it's scarce
}

func farKindOf(name string) *farKind {
	for i := range farKinds {
		if farKinds[i].Name == name {
			return &farKinds[i]
		}
	}
	return nil
}

// farCap: what the country can hold: its cells, less where the towns are.
func (w *World) farCap(k *farKind) float64 {
	r := w.Realm
	if w.farCells == nil || w.farCellsDay != w.dayIndex()/DaysPerYear {
		// the land's kinds, counted once a year (they change slowly)
		w.farCells = map[uint8]float64{}
		w.farCellsDay = w.dayIndex() / DaysPerYear
		for _, b := range r.Biome {
			w.farCells[b]++
		}
	}
	cells := w.farCells[k.Biome]
	crowd := 0.0
	for _, s := range r.Settlements {
		if !s.Abandoned && r.at(s.X, s.Y) == k.Biome {
			crowd += float64(s.Pop) / 400 // a town's fields and hunters
		}
	}
	return math.Max(0, (cells-crowd)*k.Density)
}

// farPops: the populations, set up once (at what the land can hold).
func (w *World) farPops() []*FarPop {
	r := w.Realm
	if r == nil {
		return nil
	}
	if r.FarLife == nil {
		for i := range farKinds {
			k := &farKinds[i]
			if c := w.farCap(k); c > 0 {
				r.FarLife = append(r.FarLife, &FarPop{Kind: k.Name, Count: c * (0.7 + 0.3*hash01("far:"+k.Name))})
			}
		}
		if r.FarLife == nil {
			r.FarLife = []*FarPop{} // none of these countries in this realm
		}
	}
	return r.FarLife
}

// farLifeDay: a day of the far countries' small life.
func (w *World) farLifeDay(day int) {
	r := w.Realm
	pops := w.farPops()
	hardWinter := w.realmSeasonOf(day) == 3 && hash01(fmt.Sprintf("farwinter:%d", day/DaysPerYear)) < 0.25
	for _, p := range pops {
		k := farKindOf(p.Kind)
		if k == nil {
			continue
		}
		K := w.farCap(k)
		n := p.Count
		n += k.Rate / float64(DaysPerYear) * n * (1 - n/math.Max(1, K))
		// a war fought over a kingdom's ground
		for _, wr := range r.Wars {
			if wr.End != 0 {
				continue
			}
			for _, kn := range []string{wr.A, wr.B} {
				if kk := r.K(kn); kk != nil && w.kingdomHas(kk, k.Biome) {
					n *= 1 - 0.0008
				}
			}
		}
		if hardWinter && k.Cold {
			n *= 1 - 0.004
		}
		p.Count = math.Max(0, n)
		switch {
		case !p.Low && p.Count < K*0.3:
			p.Low = true
			w.realmNews(day, w.farPlace(k), 0.1, HGeneral, fmt.Sprintf("Travellers say the %s are scarce this year, where once they were everywhere.", p.Kind))
		case p.Low && p.Count > K*0.6:
			p.Low = false
			w.realmNews(day, w.farPlace(k), 0.1, HGeneral, fmt.Sprintf("The %s are back in their numbers, travellers say.", p.Kind))
		}
	}
}

// kingdomHas: a kingdom holds land of this kind.
func (w *World) kingdomHas(k *Kingdom, b uint8) bool {
	r := w.Realm
	for _, s := range r.Settlements {
		if s.Kingdom == k.Name && r.at(s.X, s.Y) == b {
			return true
		}
	}
	return false
}

// farPlace: a town in that country, for where the news comes from.
func (w *World) farPlace(k *farKind) *Settlement {
	r := w.Realm
	var c []*Settlement
	for _, s := range r.Settlements {
		if !s.Abandoned && r.at(s.X, s.Y) == k.Biome {
			c = append(c, s)
		}
	}
	sort.Slice(c, func(i, j int) bool { return c[i].Name < c[j].Name })
	if len(c) == 0 {
		return r.Home()
	}
	return c[0]
}

// farLifeIn: the small life of a kind of country, as an expedition counts
// it.
func (w *World) farLifeIn(b uint8) []string {
	var out []string
	for _, p := range w.farPops() {
		k := farKindOf(p.Kind)
		if k == nil || k.Biome != b {
			continue
		}
		K := math.Max(1, w.farCap(k))
		word := "plentiful"
		switch f := p.Count / K; {
		case f < 0.3:
			word = "scarce"
		case f < 0.6:
			word = "fewer than the land could hold"
		}
		out = append(out, fmt.Sprintf("%s, %s", p.Kind, word))
	}
	return out
}
