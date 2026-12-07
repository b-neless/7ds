package game

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// The ecology in the world: grown once per world seed (the first time the
// country's animals are wanted), stepped a day at a time as the world's
// days pass, and saved with the game.

// ecoCache keeps a freshly grown country per seed and map, so worlds made
// from the same seed (tests, a new game after a quit) needn't grow it again.
var ecoCache = struct {
	sync.Mutex
	m map[uint64]*Eco
}{m: map[uint64]*Eco{}}

// treesOfMap: every tree on a map, felled ones included (they're skipped
// when the country is measured).
func treesOfMap(m *Map) []*Object {
	var out []*Object
	for _, o := range m.Objects {
		if o.Kind == OTree {
			out = append(out, o)
		}
	}
	return out
}

// eco: the world's animals, grown if they haven't been yet.
func (w *World) eco() *Eco {
	if w.Eco != nil {
		return w.Eco
	}
	ecoCache.Lock()
	base := ecoCache.m[w.Seed]
	if base == nil {
		base = newEco(w.Over, treesOfMap(w.Over), w.Seed, 0)
		ecoCache.m[w.Seed] = base
	}
	w.Eco = base.clone()
	ecoCache.Unlock()
	w.attachEco()
	return w.Eco
}

// attachEco links the ecology to this world's map.
func (w *World) attachEco() {
	ec := w.Eco
	ec.index()
	ec.place = w.placeAnimalHome
	ec.unplace = w.unplaceAnimalHome
	ec.nestSites = w.valleyNestSites
	ec.isBox = func(id int) bool { o := w.Obj(id); return o != nil && o.Kind == ONestBox && !o.Hidden }
	w.placeHomes()
}

// ecoDay brings the animals up to today: the valley's land is measured
// afresh (felled woods feed fewer deer), the days are lived, and the map
// catches up.
func (w *World) ecoDay() {
	ec := w.eco()
	if ec.Day < w.dayIndex()+ec.Epoch {
		trees := treesOfMap(w.Over)
		for _, r := range ec.Regions {
			if r.Valley {
				r.measure(w.Over, trees)
			}
		}
	}
	for ec.Day < w.dayIndex()+ec.Epoch {
		ec.Step()
	}
	w.placeHomes()
	w.ecoSync()
}

// clone: a deep copy, so one grown country can seed many worlds.
func (ec *Eco) clone() *Eco {
	c := &Eco{Day: ec.Day, Epoch: ec.Epoch, Clim: ec.Clim, Rng: ec.Rng, FishRng: ec.FishRng, BirdRng: ec.BirdRng, NextID: ec.NextID, NextNest: ec.NextNest, Extinct: map[string]int{}, Gone: map[string]int{}}
	for k, v := range ec.Extinct {
		c.Extinct[k] = v
	}
	for k, v := range ec.Gone {
		c.Gone[k] = v
	}
	c.Log = append([]string(nil), ec.Log...)
	c.Sea = append([]FishStock(nil), ec.Sea...)
	for _, a := range ec.Kept {
		na := *a
		c.Kept = append(c.Kept, &na)
	}
	for _, r := range ec.Regions {
		nr := *r
		nr.Agg = append([]float64(nil), r.Agg...)
		nr.Sick = append([]int32(nil), r.Sick...)
		nr.Near = append([]int(nil), r.Near...)
		nr.Fish = append([]FishStock(nil), r.Fish...)
		nr.Birds = append([]BirdStock(nil), r.Birds...)
		for i := range nr.Birds {
			if b := nr.Birds[i].Brood; b != nil {
				nb := *b // each world its own nests: a shared brood let one world's spring change the next's
				nr.Birds[i].Brood = &nb
			}
		}
		c.Regions = append(c.Regions, &nr)
	}
	for _, n := range ec.Nests {
		nn := *n
		c.Nests = append(c.Nests, &nn)
	}
	c.Animals = make([]*Animal, 0, len(ec.Animals))
	for _, a := range ec.Animals {
		na := *a
		c.Animals = append(c.Animals, &na)
	}
	for _, h := range ec.Homes {
		nh := *h
		c.Homes = append(c.Homes, &nh)
	}
	for _, y := range ec.History {
		c.History = append(c.History, y.clone())
	}
	if ec.year != nil {
		c.year = ec.year.clone()
	}
	c.index()
	return c
}

// EcoSave: the country's animals in a save.
type EcoSave struct {
	Day      int
	Epoch    int
	Clim     EcoClimate
	Rng      uint64
	NextID   int32
	Regions  []EcoRegionSave
	Animals  []*Animal
	Homes    []*AnimalHome
	History  []*EcoYear
	Year     *EcoYear
	Extinct  map[string]int
	Gone     map[string]int
	Log      []string
	Sea      []FishStock `json:",omitempty"`
	FishRng  uint64      `json:",omitempty"`
	Kept     []*Animal   `json:",omitempty"`
	BirdRng  uint64      `json:",omitempty"`
	Nests    []*Nest     `json:",omitempty"`
	NextNest int32       `json:",omitempty"`
}

// EcoRegionSave: a region's food and troubles (its lie of the land comes
// from the map).
type EcoRegionSave struct {
	Grass, Browse, Bugs, Pond, Carrion float64
	Pickings                           float64 `json:",omitempty"`
	Agg                                []float64
	Sick                               []int32
	Meadow, Forest, Water, Garden      float64
	Fish                               []FishStock `json:",omitempty"`
	Wood0                              float64     `json:",omitempty"`
	Birds                              []BirdStock `json:",omitempty"`
	Seeds, Flies, Mice, Cliff          float64     `json:",omitempty"`
}

func (ec *Eco) save() *EcoSave {
	s := &EcoSave{Day: ec.Day, Epoch: ec.Epoch, Clim: ec.Clim, Rng: ec.Rng.S, NextID: ec.NextID, Animals: ec.Animals, Homes: ec.Homes, History: ec.History,
		Year: ec.year, Extinct: ec.Extinct, Gone: ec.Gone, Log: ec.Log, Sea: ec.Sea, FishRng: ec.FishRng.S, Kept: ec.Kept,
		BirdRng: ec.BirdRng.S, Nests: ec.Nests, NextNest: ec.NextNest}
	for _, r := range ec.Regions {
		s.Regions = append(s.Regions, EcoRegionSave{Grass: r.Grass, Browse: r.Browse, Bugs: r.Bugs, Pond: r.Pond, Carrion: r.Carrion, Pickings: r.Pickings,
			Agg: r.Agg, Sick: r.Sick, Meadow: r.Meadow, Forest: r.Forest, Water: r.Water, Garden: r.Garden, Fish: r.Fish, Wood0: r.Wood0,
			Birds: r.Birds, Seeds: r.Seeds, Flies: r.Flies, Mice: r.Mice, Cliff: r.Cliff})
	}
	return s
}

// loadEco: the animals as they were saved, on this world's land.
func (w *World) loadEco(s *EcoSave) {
	w.clearEcoMap()
	if s == nil {
		w.Eco = nil // an older save: the country grows anew
		w.eco()
		return
	}
	ec := &Eco{Day: s.Day, Epoch: s.Epoch, Clim: s.Clim, NextID: s.NextID, Animals: s.Animals, Homes: s.Homes, History: s.History, year: s.Year,
		Extinct: s.Extinct, Gone: s.Gone, Log: s.Log, Kept: s.Kept}
	ec.Rng.S = s.Rng
	ec.Regions = buildRegions(w.Over, treesOfMap(w.Over))
	for i, rs := range s.Regions {
		if i >= len(ec.Regions) {
			break
		}
		r := ec.Regions[i]
		r.Grass, r.Browse, r.Bugs, r.Pond, r.Carrion, r.Pickings = rs.Grass, rs.Browse, rs.Bugs, rs.Pond, rs.Carrion, rs.Pickings
		if len(rs.Agg) == len(Species) {
			r.Agg = rs.Agg
		}
		if len(rs.Sick) == len(Species) {
			r.Sick = rs.Sick
		}
		if !r.Valley {
			r.Meadow, r.Forest, r.Water, r.Garden = rs.Meadow, rs.Forest, rs.Water, rs.Garden
		}
		r.Kind = r.waterKindOf()
		if len(rs.Fish) == len(Fishes) {
			r.Fish, r.Wood0 = rs.Fish, rs.Wood0
		}
		if len(rs.Birds) == len(Birds) {
			r.Birds, r.Seeds, r.Flies, r.Mice = rs.Birds, rs.Seeds, rs.Flies, rs.Mice
			if !r.Valley {
				r.Cliff = rs.Cliff
			}
		}
	}
	if len(s.Sea) == len(Fishes) {
		ec.Sea = s.Sea
		ec.FishRng.S = s.FishRng
	} else {
		// a save from before the fish were counted: the waters stocked as
		// they'd be after long years left alone
		ec.stockWaters(uint64(s.Day)*31 + uint64(s.NextID))
	}
	ec.allotBirds()
	if len(ec.Regions) > 0 && len(ec.Regions[0].Birds) == len(Birds) {
		ec.BirdRng.S, ec.Nests, ec.NextNest = s.BirdRng, s.Nests, s.NextNest
	} else {
		// a save from before the birds were counted: every land holds the
		// birds it would after long years
		ec.stockBirds(uint64(s.Day)*37 + uint64(s.NextID))
	}
	if ec.Extinct == nil {
		ec.Extinct = map[string]int{}
	}
	if ec.Gone == nil {
		ec.Gone = map[string]int{}
	}
	w.Eco = ec
	w.attachEco()
}

// packFolk / unpackFolk: the realm's people, the same way (world_folk.go).
func packFolk(f []*Folk) ([]byte, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if err := json.NewEncoder(zw).Encode(f); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func unpackFolk(z []byte) ([]*Folk, error) {
	zr, err := gzip.NewReader(bytes.NewReader(z))
	if err != nil {
		return nil, fmt.Errorf("the realm's people: %w", err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		return nil, fmt.Errorf("the realm's people: %w", err)
	}
	var f []*Folk
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("the realm's people: %w", err)
	}
	return f, nil
}

// packEco / ecoData: the animals go into a save gzipped (thousands of
// records); a damaged blob is an error, never a quietly empty country.
func packEco(s *EcoSave) ([]byte, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if err := json.NewEncoder(zw).Encode(s); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (sd *SaveData) ecoData() (*EcoSave, error) {
	if sd.eco != nil || len(sd.EcoZ) == 0 {
		return sd.eco, nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(sd.EcoZ))
	if err != nil {
		return nil, fmt.Errorf("animal records: %w", err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		return nil, fmt.Errorf("animal records: %w", err)
	}
	es := &EcoSave{}
	if err := json.Unmarshal(b, es); err != nil {
		return nil, fmt.Errorf("animal records: %w", err)
	}
	sd.eco = es
	return es, nil
}

func (y *EcoYear) clone() *EcoYear {
	n := *y
	cp := func(s []int) []int { return append([]int(nil), s...) }
	n.Pop, n.Valley, n.Births, n.Starved, n.Killed = cp(y.Pop), cp(y.Valley), cp(y.Births), cp(y.Starved), cp(y.Killed)
	n.Old, n.Ill, n.Hunted, n.Other = cp(y.Old), cp(y.Ill), cp(y.Hunted), cp(y.Other)
	n.FishPop, n.FishValley, n.FishCaught = cp(y.FishPop), cp(y.FishValley), cp(y.FishCaught)
	n.BirdPop, n.BirdValley = cp(y.BirdPop), cp(y.BirdValley)
	return &n
}
