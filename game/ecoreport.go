package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// NewEcosystem grows the country's animals for a world seed, without the
// rest of the simulation: used by the long-run ecosystem simulator.
func NewEcosystem(seed uint64, burn int) *Eco {
	w := GenerateWorld(seed)
	var trees []*Object
	for _, o := range w.Over.Objects {
		if o.Kind == OTree {
			trees = append(trees, o)
		}
	}
	return newEcoBurn(w.Over, trees, seed, 0, burn)
}

// Census: living animals by species, in all the country and in the valley.
func (ec *Eco) Census() (all, valley []int) {
	for si := range Species {
		all = append(all, ec.Living(si, false))
		valley = append(valley, ec.Living(si, true))
	}
	return
}

// CensusLine: one line of populations.
func (ec *Eco) CensusLine() string {
	all, valley := ec.Census()
	var b strings.Builder
	for si, s := range Species {
		fmt.Fprintf(&b, "%s %d(%d) ", s.Key, all[si], valley[si])
	}
	return b.String()
}

// SpeciesKeys: the species, in order.
func SpeciesKeys() []string {
	var out []string
	for _, s := range Species {
		out = append(out, s.Key)
	}
	return out
}

// YearLine: how a year went for one species.
func (ec *Eco) YearLine(y *EcoYear, si int) string {
	return fmt.Sprintf("%-9s pop %5d births %5d starved %4d killed %4d old %4d ill %4d other %4d", Species[si].Key, y.Pop[si], y.Births[si], y.Starved[si], y.Killed[si], y.Old[si], y.Ill[si], y.Other[si])
}

// FedOf: the average body condition of a species.
func (ec *Eco) FedOf(si int) float64 {
	t, n := 0.0, 0
	for _, a := range ec.Animals {
		if a.alive() && int(a.Sp) == si {
			t += float64(a.Fed)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return t / float64(n)
}

// PackSummary: each wolf pack, its region and its members (debugging).
func (ec *Eco) PackSummary() string {
	wi := spIdx("wolf")
	packs := map[int32][]*Animal{}
	lone := 0
	for _, a := range ec.Animals {
		if a.alive() && int(a.Sp) == wi {
			if a.Pack == 0 {
				lone++
				continue
			}
			packs[a.Pack] = append(packs[a.Pack], a)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "lone %d; ", lone)
	for id, ms := range packs {
		h := ec.HomeOf(id)
		reg := -1
		if h != nil {
			reg = int(h.Region)
		}
		f, m := 0, 0
		for _, a := range ms {
			if a.ageYears(ec.Day) >= 2 {
				if a.Sex == 0 {
					f++
				} else {
					m++
				}
			}
		}
		fmt.Fprintf(&b, "[r%d n%d F%d M%d] ", reg, len(ms), f, m)
	}
	return b.String()
}

// PackDebug: each pack's size, condition and larder (debugging).
func (ec *Eco) PackDebug() string {
	wi := spIdx("wolf")
	type st struct {
		n, young  int
		fed       float64
		store     float32
		reg       int
		deer, boa int
	}
	packs := map[int32]*st{}
	for _, a := range ec.Animals {
		if a.alive() && int(a.Sp) == wi && a.Pack != 0 {
			s := packs[a.Pack]
			if s == nil {
				s = &st{}
				if h := ec.HomeOf(a.Pack); h != nil {
					s.store, s.reg = h.Store, int(h.Region)
				}
				packs[a.Pack] = s
			}
			if ec.Day-int(a.Born) < Species[wi].Wean {
				s.young++
			} else {
				s.n++
				s.fed += float64(a.Fed)
			}
		}
	}
	var b strings.Builder
	for _, s := range packs {
		d, bo := 0, 0
		for _, a := range ec.Animals {
			if a.alive() && int(a.Region) == s.reg {
				if Species[a.Sp].Key == "deer" {
					d++
				}
				if Species[a.Sp].Key == "boar" {
					bo++
				}
			}
		}
		fmt.Fprintf(&b, "[r%d n%d y%d fed%.2f st%.0f deer%d boar%d] ", s.reg, s.n, s.young, s.fed/float64(max(1, s.n)), s.store, d, bo)
	}
	return b.String()
}

// FishKeys: the kinds of fish, in order.
func FishKeys() []string {
	var out []string
	for _, f := range Fishes {
		out = append(out, f.Key)
	}
	return out
}

// FishCensusLine: one line of fish numbers (grown and growing, all
// waters and the sea; the valley's Wend in brackets).
func (ec *Eco) FishCensusLine() string {
	var b strings.Builder
	for fi, f := range Fishes {
		all, valley := ec.fishCount(fi)
		fmt.Fprintf(&b, "%s %d(%d) ", f.Key, all, valley)
	}
	return b.String()
}

// FishExtinct: the day a kind of fish died out, if it did.
func (ec *Eco) FishExtinct(fi int) (int, bool) {
	d, ok := ec.Extinct["fish:"+Fishes[fi].Key]
	return d, ok
}

// Angle: a day's fishing in one reach, casts spread over the daylight
// hours with a worm on the hook. Returns the fish landed (they're gone
// from the water). For the long-run simulator's fishing pressure.
func (ec *Eco) Angle(ri, casts int, r *e.Rand) int {
	got := 0
	s := ec.season(ec.Day)
	for c := 0; c < casts; c++ {
		h := 6 + c%14
		fc := FishCast{Region: ri, Hour: h, Season: s, Light: lightAt(float64(h), 6, 19), Bait: IWorm}
		if !r.Chance(ec.BiteChance(fc)) {
			continue
		}
		if fi := ec.HookFish(fc, r); fi >= 0 {
			got += ec.TakeFish(ri, fi, 1)
		}
	}
	return got
}

// BirdKeys: the kinds of bird, in order.
func BirdKeys() []string {
	var out []string
	for _, b := range Birds {
		out = append(out, b.Key)
	}
	return out
}

// BirdCensusLine: one line of bird numbers (here and away; the valley in
// brackets).
func (ec *Eco) BirdCensusLine() string {
	var b strings.Builder
	for bi, bd := range Birds {
		all, valley := ec.birdYearCount(bi)
		fmt.Fprintf(&b, "%s %d(%d) ", bd.Key, all, valley)
	}
	return b.String()
}

// BirdExtinct: the day a kind of bird died out, if it did.
func (ec *Eco) BirdExtinct(bi int) (int, bool) {
	d, ok := ec.Extinct["bird:"+Birds[bi].Key]
	return d, ok
}
