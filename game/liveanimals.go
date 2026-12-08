package game

import (
	"fmt"
	"sort"
)

// Animals in the realm's places (WORLD BIRTH §17, §18). A household out in
// the realm keeps what households of its kind of place keep: a village or
// hamlet family a few hens scratching by the door (a goat too, some of
// them), a town family now and then hens in the yard or a dog; and a town's
// streets have their strays, a dog by the market and a cat by the inn. They
// come with the place when it's first lived in, belong to who they belong
// to, are kept like the valley's animals (saved where they are), and the
// hens lay into their own household's pantry.

// householdAnimals: a household's animals, the day its home is first lived in.
func (w *World) householdAnimals(lp *LivePlace, h *LiveHome, hh []*Folk) {
	if lp == nil || h == nil || len(hh) == 0 || h.Lodging == "none" || h.Lodging == "road" || h.Lodging == "camp" {
		return
	}
	s := w.Realm.S(lp.Name)
	b := w.liveHomeBld(h)
	m := w.liveMap(lp)
	if s == nil || b == nil || m == nil {
		return
	}
	// the keeper: the eldest grown one
	var keeper *Actor
	day := w.dayIndex()
	best := -1.0
	for _, f := range hh {
		if a := w.actorByID(f.ID); a != nil && a.NPC != nil && w.folkAge(f, day) >= adultAge(f.Race) && w.folkAge(f, day) > best {
			keeper, best = a, w.folkAge(f, day)
		}
	}
	if keeper == nil {
		return
	}
	roll := func(k string) float64 { return hash01(fmt.Sprintf("%s:%d", k, h.House)) }
	hens, goat, sheep, dog := animalsFor(w.cultureOf(s.Kingdom).Family, s.Kind, h.House, h.Means)
	if lp.Facts.S.Kind == "wild" {
		return
	}
	ox, oy := b.Outside()
	spots := w.yardSpots(m, ox, oy, hens+5)
	k := 0
	put := func(kind PetKind, name string, sex int) {
		if k >= len(spots) {
			return
		}
		x, y := tileCenter(spots[k][0], spots[k][1])
		k++
		a := w.SpawnPet(m, x, y, kind, int(roll(name)*8))
		a.Pet.Owner, a.Pet.Sex = keeper.ID, uint8(sex)
		a.Pet.PetName = name
		a.Name = name
	}
	henNames := petSpeciesList[PetHen].Names
	for i := 0; i < hens; i++ {
		sex := 0
		if i == hens-1 && hens >= 4 {
			sex = 1 // a cockerel with them
		}
		name := henNames[(i+int(roll("hn")*7))%len(henNames)]
		if sex == 1 {
			name = []string{"Ruff", "Barnaby", "Crowley", "Captain"}[int(roll("cock")*4)%4]
		}
		put(PetHen, name, sex)
	}
	if goat {
		gn := petSpeciesList[PetGoat].Names
		put(PetGoat, gn[int(roll("gn")*float64(len(gn)))%len(gn)], 0)
	}
	if sheep {
		sn := petSpeciesList[PetSheep].Names
		for i := 0; i < 2; i++ {
			put(PetSheep, sn[(int(roll("sn")*float64(len(sn)))+i)%len(sn)], i)
		}
	}
	if dog {
		dn := petSpeciesList[PetDog].Names
		put(PetDog, dn[int(roll("dn")*float64(len(dn)))%len(dn)], int(roll("dsex")*2))
	}
}

// placeStrays: a town's strays, the day it's first lived in: a dog by the
// market and a cat by the inn (a village has the dog, a hamlet neither).
func (w *World) placeStrays(lp *LivePlace) {
	s := w.Realm.S(lp.Name)
	m := w.liveMap(lp)
	if s == nil || m == nil || s.Kind == "hamlet" {
		return
	}
	r := func(k string) float64 { return hash01(fmt.Sprintf("stray:%s:%s", k, lp.Name)) }
	if st := w.foodStall(m); st != nil {
		if sp := w.yardSpots(m, st.TX, st.TY+2, 1); len(sp) > 0 {
			x, y := tileCenter(sp[0][0], sp[0][1])
			a := w.SpawnPet(m, x, y, PetDog, int(r("dog")*8))
			a.Name = "Stray dog"
		}
	}
	if s.Kind == "village" {
		return
	}
	if x, y, ok := w.innDoor(m); ok {
		if sp := w.yardSpots(m, int(x)/TS+1, int(y)/TS, 1); len(sp) > 0 {
			cx, cy := tileCenter(sp[0][0], sp[0][1])
			a := w.SpawnPet(m, cx, cy, PetCat, int(r("cat")*8))
			a.Name = "Stray cat"
		}
	}
}

// yardSpots: open ground near a spot (out of doors, off the buildings), n
// of them, nearest first.
func (w *World) yardSpots(m *Map, tx, ty, n int) [][2]int {
	var out [][2]int
	for r := 0; r < 6 && len(out) < n; r++ {
		for dy := -r; dy <= r && len(out) < n; dy++ {
			for dx := -r; dx <= r && len(out) < n; dx++ {
				if max(abs(dx), abs(dy)) != r {
					continue
				}
				x, y := tx+dx, ty+dy
				if m.In(x, y) && m.Walkable(x, y) && m.BldAt(x, y) < 0 && !m.At(x, y).IsWater() && w.objAtTile(m, x, y) == nil && m.PortalAt(x, y) == nil {
					out = append(out, [2]int{x, y})
				}
			}
		}
	}
	return out
}

// regionFlocksDay: a household out in the realm keeps its flock to what its
// yard feeds: past six birds (or two goats), the spare ones go to the
// market (a young male first, else the oldest), for coin.
func (w *World) regionFlocksDay() {
	byKeeper := map[[2]int][]*Actor{}
	for _, a := range w.pets() {
		if a.Removed || a.Pet.Owner == 0 || !a.Pet.species().Livestock {
			continue
		}
		if k := w.actorByID(a.Pet.Owner); k == nil || regionOf(k) == "" {
			continue
		}
		key := [2]int{a.Pet.Owner, int(a.Pet.Kind)}
		byKeeper[key] = append(byKeeper[key], a)
	}
	var keys [][2]int
	for key := range byKeeper {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i][0] < keys[j][0] || keys[i][0] == keys[j][0] && keys[i][1] < keys[j][1]
	})
	for _, key := range keys {
		flock := byKeeper[key]
		most := 6
		if PetKind(key[1]) == PetGoat || PetKind(key[1]) == PetSheep {
			most = 2
		}
		keeper := w.actorByID(key[0])
		for len(flock) > most {
			pick := 0
			for i, a := range flock {
				switch b := flock[pick]; {
				case a.Pet.Sex == 1 && b.Pet.Sex != 1:
					pick = i
				case a.Pet.Sex == b.Pet.Sex && a.Pet.Born < b.Pet.Born:
					pick = i
				}
			}
			a := flock[pick]
			a.Removed = true
			if h := w.herd(a.Pet.LID); h != nil {
				h.Fate = "sold at market"
			}
			if keeper != nil {
				keeper.Coins += max(2, petSpeciesPrice(a.Pet.Kind))
			}
			flock = append(flock[:pick], flock[pick+1:]...)
		}
	}
}

// petSpeciesPrice: what a beast fetches at a realm market.
func petSpeciesPrice(k PetKind) int {
	switch k {
	case PetGoat, PetSheep:
		return 20
	}
	return 5
}

// animalsFor: what a household keeps, by its country and its place and
// means (BIRTH §243): goats in the hot dry south, sheep for their wool in
// the cold north, both in the hills, hens everywhere but fewer where it's
// coldest; the same household always the same.
func animalsFor(fam, kind string, house, means int) (hens int, goat, sheep, dog bool) {
	roll := func(k string) float64 { return hash01(fmt.Sprintf("%s:%d", k, house)) }
	goatP := map[string]float64{"south": 0.5, "north": 0.1, "hills": 0.35, "marsh": 0.15, "jungle": 0.2, "ash": 0.25}[fam]
	sheepP := map[string]float64{"north": 0.4, "hills": 0.35, "plains": 0.1}[fam]
	if fam == "plains" || fam == "" {
		goatP = 0.3
	}
	henP := 0.5
	if fam == "north" {
		henP = 0.25
	}
	switch kind {
	case "hamlet", "village":
		if means > 0 || roll("hens") < henP {
			hens = 2 + int(roll("hencount")*3)
		}
		goat = roll("goat") < goatP
		sheep = roll("sheep") < sheepP
		dog = roll("dog") < 0.2
	default:
		if roll("hens") < henP/2 {
			hens = 2
		}
		dog = roll("dog") < 0.15
	}
	return
}
