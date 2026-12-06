package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The small life of the country, counted rather than named: butterflies,
// bumblebees and moths on the flowers, ants and beetles in the ground,
// dragonflies, frogs, toads and lizards hunting the insects, aphids,
// caterpillars, snails and slugs on the gardens, red squirrels in the
// woods, and beavers on the brooks. Each lives region by region: it grows
// in its seasons up to what its habitat holds, eats and is eaten (from the
// same insects, seeds and grubs the birds and hedgehogs live on), sleeps
// or dies back in winter, spreads to neighbouring country, and can die out.
//
// They matter:
//   - pollinators set the fruit: the apple crop and the beans, strawberries
//     and pumpkins in the gardens grow and yield as well as the bees and
//     butterflies of their country allow;
//   - pests eat the gardens unless toads, hedgehogs and birds keep them
//     down;
//   - squirrels (and the jays and mice) carry seed: a felled tree's stump
//     sprouts again only as fast as seed comes to it;
//   - beetles and ants work the ground: tired soil recovers faster where
//     they're thriving;
//   - ants raise anthills you can see in the meadows; beavers dam the
//     brooks and make ponds that stay, where frogs and dragonflies follow.

type SmallKind struct {
	Key, Name, Plural string
	Role              string // pollinator, predator, pest, disperser, decomposer, engineer
	Active            [4]bool
	Hibernates        bool    // sleeps through the winter
	Overwinter        float64 // insects: the share that comes through as eggs and pupae
	Rate              float64 // growth a day when active
	Desc              string
	cap               func(rg *EcoRegion, s int) float64
}

var bloomCap = [4]float64{0.7, 1, 0.5, 0}

var smallKinds = []SmallKind{
	{Key: "butterfly", Name: "Butterflies", Plural: "butterflies", Role: "pollinator", Active: [4]bool{true, true, true, false}, Overwinter: 0.2, Rate: 0.1,
		Desc: "Whites, blues and admirals over the meadows and gardens, drinking from the flowers and carrying their pollen. They pass the winter as eggs and chrysalises.",
		cap:  func(rg *EcoRegion, s int) float64 { return (rg.Meadow*0.6 + rg.Garden*0.8) * bloomCap[s] }},
	{Key: "bumblebee", Name: "Wild bumblebees", Plural: "bumblebees", Role: "pollinator", Active: [4]bool{true, true, true, false}, Overwinter: 0.15, Rate: 0.12,
		Desc: "Fat furry bees in old mouse holes and grass tussocks; only the young queens live through the winter, asleep underground.",
		cap:  func(rg *EcoRegion, s int) float64 { return (rg.Meadow*0.4 + rg.Garden + rg.Forest*0.1) * bloomCap[s] }},
	{Key: "moth", Name: "Moths", Plural: "moths", Role: "pollinator", Active: [4]bool{true, true, true, false}, Overwinter: 0.25, Rate: 0.1,
		Desc: "The night's pollinators, at the honeysuckle and the lamps. The bats and owls live well where there are plenty.",
		cap:  func(rg *EcoRegion, s int) float64 { return (rg.Meadow*0.4 + rg.Forest*0.3) * bloomCap[s] }},
	{Key: "ant", Name: "Ants", Plural: "ant colonies", Role: "engineer", Active: [4]bool{true, true, true, false}, Hibernates: true, Rate: 0.01,
		Desc: "Colonies of meadow ants in their hills of fine earth. They turn the soil over, carry seeds into their nests, and feed the woodpeckers.",
		cap:  func(rg *EcoRegion, s int) float64 { return rg.Meadow * 0.01 }},
	{Key: "beetle", Name: "Beetles", Plural: "beetles", Role: "decomposer", Active: [4]bool{true, true, true, false}, Overwinter: 0.4, Rate: 0.08,
		Desc: "Ground beetles, dung beetles and the great stag beetle: they break down the dead wood, dung and leaves into soil, and the hedgehogs and toads eat them.",
		cap:  func(rg *EcoRegion, s int) float64 { return rg.Forest*0.5 + rg.Meadow*0.3 + rg.Garden*0.2 }},
	{Key: "dragonfly", Name: "Dragonflies", Plural: "dragonflies", Role: "predator", Active: [4]bool{false, true, true, false}, Overwinter: 0.3, Rate: 0.08,
		Desc: "Hawkers and darters over the water, catching midges and flies on the wing. Their young live two years underwater.",
		cap:  func(rg *EcoRegion, s int) float64 { return rg.Water * 0.25 }},
	{Key: "pest", Name: "Aphids and caterpillars", Plural: "garden pests", Role: "pest", Active: [4]bool{true, true, true, false}, Overwinter: 0.1, Rate: 0.2,
		Desc: "Greenfly on the beans, caterpillars on the cabbages: left alone they strip a garden. The birds and the toads keep them down.",
		cap:  func(rg *EcoRegion, s int) float64 { return rg.Garden * 3 * bloomCap[s] }},
	{Key: "snail", Name: "Snails and slugs", Plural: "snails and slugs", Role: "pest", Active: [4]bool{true, true, true, false}, Hibernates: true, Rate: 0.06,
		Desc: "Out on wet nights in the gardens and the woods' edges. The thrushes crack the snails on stones; hedgehogs and toads eat the slugs.",
		cap:  func(rg *EcoRegion, s int) float64 { return rg.Garden*1.2 + rg.Forest*0.3 }},
	{Key: "frog", Name: "Common frogs", Plural: "frogs", Role: "predator", Active: [4]bool{true, true, true, false}, Hibernates: true, Rate: 0.04,
		Desc: "Spawning in the shallows in early spring, hunting flies in the wet grass all summer, and sleeping the winter away in the mud.",
		cap:  func(rg *EcoRegion, s int) float64 { return rg.Water*0.08 + rg.Meadow*0.01 }},
	{Key: "toad", Name: "Toads", Plural: "toads", Role: "predator", Active: [4]bool{true, true, true, false}, Hibernates: true, Rate: 0.03,
		Desc: "The gardener's friend: out at dusk after slugs and beetles, back to the same pond every spring to breed.",
		cap:  func(rg *EcoRegion, s int) float64 { return rg.Garden*0.08 + rg.Forest*0.02 + rg.Water*0.02 }},
	{Key: "lizard", Name: "Common lizards", Plural: "lizards", Role: "predator", Active: [4]bool{true, true, true, false}, Hibernates: true, Rate: 0.03,
		Desc: "Basking on warm stones and dry banks, quick after spiders and beetles, asleep under the stones all winter.",
		cap:  func(rg *EcoRegion, s int) float64 { return rg.Meadow*0.02 + rg.Cliff*0.15 }},
	{Key: "squirrel", Name: "Red squirrels", Plural: "red squirrels", Role: "disperser", Active: [4]bool{true, true, true, true}, Rate: 0.01,
		Desc: "In the hazels and oaks, burying nuts in autumn and forgetting half of them, which is how the woods spread.",
		cap:  func(rg *EcoRegion, s int) float64 { return rg.Forest * 0.04 }},
	{Key: "beaver", Name: "Beavers", Plural: "beaver families", Role: "engineer", Active: [4]bool{true, true, true, true}, Rate: 0.002,
		Desc: "Families of beavers on the woodland brooks. They fell the waterside trees and build dams of sticks and mud, and the ponds behind them fill with frogs and dragonflies.",
		cap: func(rg *EcoRegion, s int) float64 {
			if rg.Kind != WStream && rg.Kind != WRiver {
				return 0
			}
			return math.Min(rg.Water*0.01, rg.Forest*0.004)
		}},
}

func smallIdx(key string) int {
	for i, k := range smallKinds {
		if k.Key == key {
			return i
		}
	}
	return -1
}

// SmallLife: the counts, region by region.
type SmallLife struct {
	Pop        [][]float64 // [kind][region]
	AppleSet   float64     // how well the year's apple blossom was set
	AppleYear  int
	Gone       map[string]int `json:",omitempty"` // a kind's last day in the valley
	Dams       []BeaverDam    `json:",omitempty"`
	LastSeason int
}

type BeaverDam struct {
	X, Y int     // where the dam is
	Pond []int32 // the squares it flooded
	Day  int
}

func (w *World) small() *SmallLife {
	ec := w.eco()
	if w.Small == nil {
		w.Small = &SmallLife{AppleSet: 1, LastSeason: -1}
	}
	sl := w.Small
	nr := len(ec.Regions)
	if len(sl.Pop) != len(smallKinds) {
		old := sl.Pop
		sl.Pop = make([][]float64, len(smallKinds))
		copy(sl.Pop, old)
	}
	for ki, k := range smallKinds {
		if len(sl.Pop[ki]) != nr {
			sl.Pop[ki] = make([]float64, nr)
			for ri, rg := range ec.Regions {
				c := k.cap(rg, 1)
				if k.Key == "beaver" && rg.Valley {
					c = 0 // beavers only in the wild country to begin with
				}
				start := 0.6
				if k.Role == "pest" {
					start = 0.25 // kept down by what eats them
				}
				sl.Pop[ki][ri] = c * start
			}
		}
	}
	if sl.Gone == nil {
		sl.Gone = map[string]int{}
	}
	return sl
}

// smallDay: a day of the small life.
func (w *World) smallDay() {
	ec := w.eco()
	sl := w.small()
	s := w.Season()
	newSeason := sl.LastSeason != s
	sl.LastSeason = s
	before := make([]float64, len(smallKinds))
	for ki := range smallKinds {
		before[ki] = w.smallInValley(ki)
	}
	hog := spIdx("hedgehog")
	hogs := map[int]float64{}
	if hog >= 0 {
		for _, a := range ec.Animals {
			if int(a.Sp) == hog && a.alive() {
				hogs[int(a.Region)]++
			}
		}
	}
	for ri, rg := range ec.Regions {
		for ki, k := range smallKinds {
			n := sl.Pop[ki][ri]
			K := k.cap(rg, s)
			switch {
			case k.Active[s] && K > 0:
				n += k.Rate * n * (1 - n/K)
			case !k.Active[s] && newSeason && k.Overwinter > 0:
				n *= k.Overwinter // most die with the frosts; eggs and pupae wait for spring
			case !k.Active[s] && k.Hibernates:
				n *= 0.9995 // asleep
			case K <= 0:
				n *= 0.97
			}
			sl.Pop[ki][ri] = n
		}
		if s == 3 {
			continue // winter: the hunters are asleep too
		}
		// eating and being eaten
		p := func(key string) *float64 { return &sl.Pop[smallIdx(key)][ri] }
		pest, snail := p("pest"), p("snail")
		idx := w.pestControl(ri, hogs[ri])
		*pest -= *pest * 0.15 * idx    // eaten in proportion to how many
		*snail -= *snail * 0.045 * idx // there are to find
		// the hunters of flies take from the common store
		hunt := *p("frog")*0.02 + *p("dragonfly")*0.01 + *p("lizard")*0.01
		got := math.Min(hunt, rg.Flies*0.2)
		rg.Flies = math.Max(0, rg.Flies-got)
		if hunt > 0 && got < hunt*0.5 {
			for _, key := range []string{"frog", "dragonfly", "lizard"} {
				*p(key) *= 0.995 // hungry
			}
		}
		// squirrels on the seeds and nuts
		sq := p("squirrel")
		if need := *sq * 0.02; need > 0 {
			took := math.Min(need, rg.Seeds*0.2)
			rg.Seeds = math.Max(0, rg.Seeds-took)
			if took < need*0.5 {
				*sq *= 0.997
			}
		}
	}
	// spreading into empty country, then dying out
	for ki, k := range smallKinds {
		for ri, rg := range ec.Regions {
			n := sl.Pop[ki][ri]
			if n == 0 && k.Active[s] && k.cap(rg, s) >= 0.5 {
				for _, nb := range rg.Near {
					if nb < len(sl.Pop[ki]) && sl.Pop[ki][nb] > math.Max(1.5, k.cap(ec.Regions[nb], s)*0.15) && hash01(fmt.Sprintf("spread:%s:%d:%d", k.Key, ri, w.dayIndex())) < 0.05 {
						sl.Pop[ki][ri] = 1 // a few wander in
						sl.Pop[ki][nb] -= 1
						if rg.Valley {
							delete(sl.Gone, k.Key)
						}
						break
					}
				}
			}
		}
		for ri := range ec.Regions {
			if n := sl.Pop[ki][ri]; n > 0 && n < 0.5 {
				sl.Pop[ki][ri] = 0
			}
		}
		if _, gone := sl.Gone[k.Key]; !gone && before[ki] > 0 && w.smallInValley(ki) == 0 {
			sl.Gone[k.Key] = w.Day() // the last of them in the valley
		}
	}
	// the apple blossom is set by the end of spring
	if s == 1 && sl.AppleYear != w.Year() {
		sl.AppleYear = w.Year()
		sum, n := 0.0, 0
		for _, o := range w.appleTreesAll() {
			if ri := w.ecoRegionAt(o.Map, o.X, o.Y); ri >= 0 {
				sum += w.pollination(ri)
				n++
			}
		}
		if n > 0 {
			sl.AppleSet = sum / float64(n)
		}
	}
	w.syncAnthills()
	w.beaversDay()
}

// pestControl: how hard the toads, hedgehogs and birds hunt the pests of
// a region (1 an ordinary country).
func (w *World) pestControl(ri int, hogs float64) float64 {
	rg := w.eco().Regions[ri]
	sl := w.small()
	birds := 0.0
	for _, b := range rg.Birds {
		birds += b.count()
	}
	toadK := smallKinds[smallIdx("toad")].cap(rg, 1)
	t := sl.Pop[smallIdx("toad")][ri] / math.Max(1, toadK*0.6)
	h := hogs / 15
	b := birds / math.Max(10, (rg.Meadow+rg.Forest+rg.Garden)*0.3)
	return math.Min(1.2, (t+h+b)/3)
}

// smallInValley: how many of a kind live in the valley's own regions.
func (w *World) smallInValley(ki int) float64 {
	ec := w.eco()
	sl := w.small()
	t := 0.0
	for ri, rg := range ec.Regions {
		if rg.Valley {
			t += sl.Pop[ki][ri]
		}
	}
	return t
}

// pollination: how well a region's flowers are visited, 0..1.
func (w *World) pollination(ri int) float64 {
	ec := w.eco()
	sl := w.small()
	if ri < 0 || ri >= len(ec.Regions) {
		return 1
	}
	rg := ec.Regions[ri]
	need := (rg.Meadow*0.6 + rg.Garden) * 0.5
	if need <= 0 {
		return 1
	}
	have := sl.Pop[smallIdx("butterfly")][ri] + sl.Pop[smallIdx("bumblebee")][ri]*1.5 + sl.Pop[smallIdx("moth")][ri]*0.5
	have += float64(w.hivesIn(ri)) * 30 // a hive's bees
	return math.Min(1, have/need)
}

func (w *World) hivesIn(ri int) int {
	n := 0
	for _, o := range w.Over.Objects {
		if o.Kind == OHive && !o.Hidden && w.ecoRegionAt(o.Map, o.X, o.Y) == ri {
			n++
		}
	}
	return n
}

// pestLoad: how hard a region's gardens are being eaten, 0..1.
func (w *World) pestLoad(ri int) float64 {
	ec := w.eco()
	sl := w.small()
	if ri < 0 || ri >= len(ec.Regions) {
		return 0
	}
	rg := ec.Regions[ri]
	if rg.Garden <= 0 {
		return 0
	}
	load := math.Max(sl.Pop[smallIdx("pest")][ri]/(rg.Garden*3), sl.Pop[smallIdx("snail")][ri]/(rg.Garden*1.2+rg.Forest*0.3))
	return math.Max(0, math.Min(1, (load-0.3)/0.7)) // a garden shrugs off a few
}

// cropLife: what the small life does to a crop's growth today.
func (w *World) cropLife(o *Object) float64 {
	if w.Small == nil || o.Map != w.Over {
		return 1
	}
	ri := w.ecoRegionAt(o.Map, o.X, o.Y)
	f := 1 - 0.6*w.pestLoad(ri)
	switch o.Var {
	case 2, 3, 4: // pumpkins, strawberries, beans want their flowers visited
		f *= 0.4 + 0.6*w.pollination(ri)
	}
	return f
}

// seedRain: how fast seed comes to a felled tree's stump, 0.1..1.2.
func (w *World) seedRain(o *Object) float64 {
	if w.Small == nil || w.Eco == nil {
		return 1
	}
	ec := w.Eco
	ri := w.ecoRegionAt(o.Map, o.X, o.Y)
	if ri < 0 || ri >= len(ec.Regions) {
		return 1
	}
	rg := ec.Regions[ri]
	carriers := w.small().Pop[smallIdx("squirrel")][ri] + rg.Mice*0.05
	for _, b := range rg.Birds {
		carriers += b.count() * 0.02 // jays, thrushes and pigeons drop seed too
	}
	need := rg.Forest*0.03 + 1
	return math.Max(0.1, math.Min(1.2, 0.1+carriers/need))
}

// soilWorkersAt: beetles and ants help tired ground recover, 0..1 (by
// the valley's tile index).
func (w *World) soilWorkersAt(tile int) float64 {
	if w.Small == nil || w.Eco == nil || w.Over == nil {
		return 0.5
	}
	ec := w.Eco
	ri := w.ecoRegionAt(w.Over, float64(tile%w.Over.W*TS+TS/2), float64(tile/w.Over.W*TS+TS/2))
	if ri < 0 || ri >= len(ec.Regions) {
		return 0.5
	}
	rg := ec.Regions[ri]
	k := rg.Forest*0.5 + rg.Meadow*0.3 + rg.Garden*0.2
	if k <= 0 {
		return 0.5
	}
	sl := w.small()
	return math.Min(1, (sl.Pop[smallIdx("beetle")][ri]+sl.Pop[smallIdx("ant")][ri]*20)/k)
}

// ---------------------------------------------------------------------------
// Anthills: ants make their mark on the meadows.

func (w *World) syncAnthills() {
	ec := w.eco()
	sl := w.small()
	m := w.Over
	ai := smallIdx("ant")
	for ri, rg := range ec.Regions {
		if !rg.Valley || ri >= 9 {
			continue
		}
		want := min(4, int(sl.Pop[ai][ri]/2))
		var have []*Object
		for _, o := range m.Objects {
			if o.Name == "Anthill" && !o.Hidden && o.TX >= rg.X0 && o.TX < rg.X1 && o.TY >= rg.Y0 && o.TY < rg.Y1 {
				have = append(have, o)
			}
		}
		for len(have) > want {
			w.RemoveObject(have[len(have)-1])
			have = have[:len(have)-1]
		}
		for t := 0; len(have) < want && t < 60; t++ {
			x := rg.X0 + int(hash01(fmt.Sprintf("ahx:%d:%d", ri, t))*float64(rg.X1-rg.X0))
			y := rg.Y0 + int(hash01(fmt.Sprintf("ahy:%d:%d", ri, t))*float64(rg.Y1-rg.Y0))
			if m.At(x, y) != TGrass || m.BldAt(x, y) >= 0 || w.objAtTile(m, x, y) != nil || w.inAllotment(m, x, y) || m.PortalAt(x, y) != nil {
				continue
			}
			o := w.put(m, OProp, x, y, 0, 0, single(PaintAnthill(), 7, 8))
			o.Name, o.Flat = "Anthill", true
			have = append(have, o)
		}
	}
}

func PaintAnthill() *Img {
	m := e.NewImage(14, 9)
	m.FillEllipse(0, 2, 14, 7, e.Hex(0x8a6a44))
	m.FillEllipse(2, 1, 10, 5, e.Hex(0xa07c50))
	for i := 0; i < 5; i++ {
		m.Set(3+i*2, 4+i%2, e.Hex(0x3a2a1a))
	}
	return m
}

// ---------------------------------------------------------------------------
// Beavers: a family on a valley brook builds a dam and a pond that stays.

func (w *World) beaversDay() {
	ec := w.eco()
	sl := w.small()
	bi := smallIdx("beaver")
	m := w.Over
	for ri, rg := range ec.Regions {
		if !rg.Valley || ri >= 9 || sl.Pop[bi][ri] < 1 {
			continue
		}
		dammed := false
		for _, d := range sl.Dams {
			if d.X >= rg.X0 && d.X < rg.X1 && d.Y >= rg.Y0 && d.Y < rg.Y1 {
				dammed = true
			}
		}
		if dammed || hash01(fmt.Sprintf("dam:%d:%d", ri, w.dayIndex())) > 0.05 {
			continue
		}
		// a narrow stretch of water with grass beside it
		for y := rg.Y0; y < rg.Y1 && !dammed; y++ {
			for x := rg.X0; x < rg.X1 && !dammed; x++ {
				if m.At(x, y) != TWater {
					continue
				}
				narrow := m.At(x-1, y) != TWater && m.At(x+1, y) != TWater || m.At(x, y-1) != TWater && m.At(x, y+1) != TWater
				if !narrow {
					continue
				}
				var pond []int32
				for dy := -2; dy <= 2 && len(pond) < 6; dy++ {
					for dx := -2; dx <= 2 && len(pond) < 6; dx++ {
						tx, ty := x+dx, y+dy
						if m.At(tx, ty) == TGrass && m.BldAt(tx, ty) < 0 && w.objAtTile(m, tx, ty) == nil && !w.occupied(m, tx, ty) && m.PortalAt(tx, ty) == nil && !w.inAllotment(m, tx, ty) {
							pond = append(pond, int32(ty*m.W+tx))
						}
					}
				}
				if len(pond) < 3 {
					continue
				}
				for _, i := range pond {
					w.SetTile(m, int(i)%m.W, int(i)/m.W, TWater)
				}
				m.ver++
				w.unplain(pond)
				d := BeaverDam{X: x, Y: y, Pond: pond, Day: w.Day()}
				sl.Dams = append(sl.Dams, d)
				w.placeDam(d)
				w.ChronicleKind(HGeneral, 1, fmt.Sprintf("Beavers dammed the water in %s and made a pond.", rg.Name))
				if w.Player != nil && w.Player.Map == m && dist(w.Player.X, w.Player.Y, float64(x*TS), float64(y*TS)) < 20*TS {
					w.Toast("Beavers have dammed the water nearby: there's a new pond.", 0xb0d0a0)
				}
				dammed = true
			}
		}
	}
}

func (w *World) placeDam(d BeaverDam) {
	m := w.Over
	for _, dx := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		x, y := d.X+dx[0], d.Y+dx[1]
		if m.In(x, y) && m.At(x, y) != TWater && w.objAtTile(m, x, y) == nil {
			o := w.put(m, OProp, x, y, 0, 0, single(PaintBeaverDam(), 12, 10))
			o.Name, o.Flat = "Beaver dam", true
			return
		}
	}
}

// rebuildSmall: after loading (the ponds are in the saved ground).
func (w *World) rebuildSmall() {
	if w.Small == nil {
		return
	}
	for _, d := range w.Small.Dams {
		w.placeDam(d)
		w.unplain(d.Pond) // the pond is the beavers' now, not the flood's to give back
	}
	w.syncAnthills()
}

// unplain: squares that are water for good leave the flood plain.
func (w *World) unplain(sq []int32) {
	gone := map[int32]bool{}
	for _, i := range sq {
		gone[i] = true
	}
	keep := w.plain[:0]
	for _, i := range w.plain {
		if !gone[i] {
			keep = append(keep, i)
		}
	}
	w.plain = keep
}

func PaintBeaverDam() *Img {
	m := e.NewImage(24, 12)
	m.FillEllipse(0, 3, 24, 9, e.Hex(0x5a4630))
	for i := 0; i < 7; i++ {
		m.Line(1+i*3, 4+(i%3), 6+i*3, 9-(i%2), e.Hex(0x8a6a44))
	}
	m.Outline(cOutline)
	return m
}

// ---------------------------------------------------------------------------
// The bestiary's small life

const smallRowBase = -2000

func (w *World) smallStatus(ki int) string {
	n := w.smallInValley(ki)
	k := smallKinds[ki]
	if n <= 0 {
		if _, gone := w.small().Gone[k.Key]; gone {
			return "Gone from the valley"
		}
		return "Not found in the valley"
	}
	ec := w.eco()
	K := 0.0
	for _, rg := range ec.Regions {
		if rg.Valley {
			K += k.cap(rg, 1)
		}
	}
	switch r := n / math.Max(1, K); {
	case r > 0.6:
		return "Thriving"
	case r > 0.25:
		return "Common"
	}
	return "Scarce"
}

func (w *World) smallRows() ([]string, []int) {
	var rows []string
	var idx []int
	order := make([]int, len(smallKinds))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return smallKinds[order[i]].Name < smallKinds[order[j]].Name })
	for _, ki := range order {
		k := smallKinds[ki]
		label := "???"
		if w.Player != nil && w.Player.P.SmallSeen[k.Key] > 0 {
			label = "+ " + k.Name
		}
		rows = append(rows, label)
		idx = append(idx, smallRowBase-ki)
	}
	return rows, idx
}

func (w *World) smallPage(ki int) (string, []string) {
	k := smallKinds[ki]
	if w.Player == nil || w.Player.P.SmallSeen[k.Key] == 0 {
		return "???", []string{"You haven't noticed these yet. Look in their season, where they live."}
	}
	lines := []string{fmt.Sprintf("Small life: %s. In the valley: %s.", k.Role, strings.ToLower(w.smallStatus(ki))), k.Desc}
	var seasons []string
	for s, on := range k.Active {
		if on {
			seasons = append(seasons, strings.ToLower(SeasonNames[s]))
		}
	}
	act := "About in " + strings.Join(seasons, ", ")
	if k.Hibernates {
		act += "; asleep through the winter"
	} else if k.Overwinter > 0 {
		act += "; through the winter only as eggs and young"
	}
	lines = append(lines, act+".")
	lines = append(lines, fmt.Sprintf("First noticed on day %d.", w.Player.P.SmallSeen[k.Key]))
	return k.Name, lines
}

// smallNotice: out of doors in their season, the player notices what's
// about where they stand (run every ten game minutes).
func (w *World) smallNotice() {
	p := w.Player
	if p == nil || p.P == nil || p.Map != w.Over || w.Small == nil || w.BuildingAt(p.Map, p.X, p.Y) != nil {
		return
	}
	ri := w.ecoRegionAt(p.Map, p.X, p.Y)
	if ri < 0 {
		return
	}
	s := w.Season()
	for ki, k := range smallKinds {
		if !k.Active[s] || p.P.SmallSeen[k.Key] > 0 || w.Small.Pop[ki][ri] < 1 {
			continue
		}
		rg := w.eco().Regions[ri]
		if hash01(fmt.Sprintf("notice:%s:%d:%d", k.Key, w.dayIndex(), int(w.Clock)/10)) < math.Min(0.3, w.Small.Pop[ki][ri]/math.Max(1, k.cap(rg, s))*0.3) {
			if p.P.SmallSeen == nil {
				p.P.SmallSeen = map[string]int{}
			}
			p.P.SmallSeen[k.Key] = w.Day()
			w.Toast("New in your bestiary: "+strings.ToLower(k.Name)+".", 0xd8c898)
		}
	}
}
