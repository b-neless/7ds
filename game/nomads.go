package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Nomads (WORLD BIRTH §2, §6, §7, §8, §9): in herding country (the dry
// grass of the savanna, the desert, the tundra, and the hills, whose herds
// go up to the high grass for the summer and down for the winter) some of
// a hamlet's or a village's herding households have no house there at all:
// they live with
// their herds, in tents, a community of households together, moving
// between their summer and their winter grazing as the year turns, the
// village their market and the place they belong to. They marry among
// themselves, have their children at whichever camp they're at, and die
// there; the camp they're at, lived in, is a place like any other (their
// tents round the fire, their pen of hurdles, the country round it), and a
// child born there grows up knowing the grazing and the road between, and
// little else.

const nomadHalfYear = DaysPerYear / 2

// pastoral: a place whose herders can live on the move.
func pastoral(s *Settlement) bool {
	if s == nil || s.Kind != "hamlet" && s.Kind != "village" {
		return false
	}
	switch uint8(s.Biome) {
	case RBSavanna, RBDesert, RBTundra, RBHills:
		return true
	}
	return false
}

// nomadShare: how many of a herding place's herders live on the move: most
// in the dry and the cold country, fewer in the hills.
func nomadShare(s *Settlement) float64 {
	if uint8(s.Biome) == RBHills {
		return 0.35
	}
	return 0.6
}

// grazingCamp: a place's summer or winter grazing, as somewhere people are.
func grazingCamp(place string, winter bool) string {
	if winter {
		return "the camp at " + place + "'s winter grazing"
	}
	return "the camp at " + place + "'s summer grazing"
}

// grazingOf: whose grazing a camp is, and which (ok false: not a grazing).
func grazingOf(camp string) (place string, winter, ok bool) {
	name := strings.TrimPrefix(camp, "the camp at ")
	for _, k := range []string{"'s summer grazing", "'s winter grazing"} {
		if strings.HasSuffix(name, k) && name != camp {
			return strings.TrimSuffix(name, k), k == "'s winter grazing", true
		}
	}
	return "", false, false
}

// nomadOffset: the days into the half-year a community moves on.
func nomadOffset(place string) int { return int(hash01("nomadmove:"+place) * 3) }

// nomadMoveDay: the next day a place's nomads move on, after a day.
func nomadMoveDay(place string, day int) int {
	off := nomadOffset(place)
	b := floorDiv(day-off, nomadHalfYear)*nomadHalfYear + off
	for b <= day {
		b += nomadHalfYear
	}
	return b
}

// nomadCampOn: the grazing a place's nomads are at on a day: the summer
// grazing from spring, the winter grazing from autumn.
func nomadCampOn(place string, day int) string {
	half := floorDiv(day-nomadOffset(place), nomadHalfYear) % 2
	return grazingCamp(place, half != 0)
}

// pastureSite: where a grazing is: out from its place, the summer grazing
// one way and the winter the other, on open land.
func (w *World) pastureSite(camp string) *Site {
	place, winter, ok := grazingOf(camp)
	if !ok || w.Realm == nil {
		return nil
	}
	if w.pastureSites == nil {
		w.pastureSites = map[string]*Site{}
	}
	if st := w.pastureSites[camp]; st != nil {
		return st
	}
	s := w.Realm.S(place)
	if s == nil {
		return nil
	}
	r := w.Realm
	a := hash01("pasturedir:"+place) * 6.283
	if winter {
		a += 3.1416
	}
	x, y := s.X, s.Y
	for d := 6; d >= 2; d-- {
		tx, ty := s.X+int(float64(d)*math.Cos(a)), s.Y+int(float64(d)*math.Sin(a))
		if tx >= 0 && ty >= 0 && tx < r.W && ty < r.H && r.at(tx, ty) != RBSea && r.at(tx, ty) != RBLake {
			x, y = tx, ty
			break
		}
	}
	text := "The summer grazing: good grass while it lasts, water near, the herds spread out over it."
	if winter {
		text = "The winter grazing: sheltered ground, the last grass, a stream that runs all year."
	}
	st := &Site{Kind: "pasture", Name: strings.TrimPrefix(camp, "the camp at "), Text: text, X: x, Y: y}
	w.pastureSites[camp] = st
	return st
}

// nomadMoveOn: a community's household whose half-year at one grazing is
// up moves on to the other along the road, with any born there.
func (w *World) nomadMoveOn(f *Folk, day int) {
	place, winter, ok := grazingOf(f.At)
	if !ok {
		return
	}
	var hh []*Folk
	for _, g := range w.folkIdx().living(f.At) {
		if g.House == f.House {
			g.Arr = 0 // (one move for the household)
			hh = append(hh, g)
		}
	}
	w.folkMoveHousehold(hh, grazingCamp(place, !winter))
}

// folkNomadsDay: the nomads' own days at their grazing: they marry among
// themselves (another household of the community, not kin), conceive, and
// die, at the same rates as everywhere, as the places they belong to do.
func (w *World) folkNomadsDay(day int, rng *e.Rand) {
	ix := w.folkIdx()
	const base = 0.035 / DaysPerYear
	for _, s := range w.Realm.Settlements {
		if !pastoral(s) {
			continue
		}
		camp := nomadCampOn(s.Name, day)
		people := ix.living(camp)
		if len(people) == 0 {
			continue
		}
		pop := float64(len(people))
		// marriages
		if n := stochRound(0.016/DaysPerYear*pop, rng); n > 0 {
			for tries := 0; n > 0 && tries < 40; tries++ {
				a := people[rng.Intn(len(people))]
				b := people[rng.Intn(len(people))]
				if a == b || a.Live || b.Live || a.Fem == b.Fem || a.Race != b.Race || !w.folkMarriageable(a, day) || !w.folkMarriageable(b, day) || folkKin(a, b) || a.Keep != "nomad" || b.Keep != "nomad" {
					continue
				}
				a.Spouse, b.Spouse = b.ID, a.ID
				house := w.NewID()
				for _, f := range []*Folk{a, b} {
					f.House, f.Lodging = house, "camp"
					if f.Work == "" {
						f.Work = "herder"
					}
				}
				if !a.Fem {
					b.Name = b.Name[:len(b.Name)-len(lastName(b.Name))] + lastName(a.Name)
				} else {
					a.Name = a.Name[:len(a.Name)-len(lastName(a.Name))] + lastName(b.Name)
				}
				n--
			}
		}
		// conceptions
		want := stochRound(base*pop, rng)
		for tries := 0; want > 0 && tries < 40; tries++ {
			f := people[rng.Intn(len(people))]
			if !f.Fem || f.Spouse == 0 || f.Due != 0 || f.Live || !w.folkFertile(f, day) || f.Last != 0 && day-(f.Last-1) < folkBirthGap {
				continue
			}
			f.Due = day + 8
			ix.due[f.Due] = append(ix.due[f.Due], f)
			want--
		}
		// deaths, mostly of the old
		for i, n := 0, stochRound(base*pop, rng); i < n; i++ {
			var best *Folk
			bw := -1.0
			for t := 0; t < 6; t++ {
				f := people[rng.Intn(len(people))]
				if f.Live || f.Died != 0 {
					continue
				}
				if wgt := w.folkAge(f, day)/lifespan(f.Race) + rng.Float()*0.3; wgt > bw {
					best, bw = f, wgt
				}
			}
			if best != nil {
				w.folkDies(best, day, "old age and the year's hardships")
			}
		}
	}
}

// pastureSetPiece: at a grazing: a pen of hurdles for the herd, and a tent
// for each household of the community there besides the one living there.
func (w *World) pastureSetPiece(m *Map, camp string, cx, cy int) {
	hurdle := func(x, y int) {
		if m.In(x, y) && w.objAtTile(m, x, y) == nil {
			img := PaintFenceKind(fenceHurdle)
			o := w.put(m, OFence, x, y, 1, 1, single(img, img.W/2, img.H-1))
			o.Var, o.Name = fenceHurdle, "The herd's hurdles"
		}
	}
	for x := cx + 6; x <= cx+11; x++ {
		hurdle(x, cy-3)
		hurdle(x, cy+1)
	}
	for y := cy - 2; y <= cy; y++ {
		hurdle(cx+6, y)
		hurdle(cx+11, y)
	}
	houses := map[int]bool{}
	for _, f := range w.folkIdx().living(camp) {
		houses[f.House] = true
	}
	for i := 1; i < min(len(houses), 6); i++ {
		tx, ty := cx-3+(i%3)*5-5, cy-4+(i/3)*8
		if m.In(tx, ty) && w.objAtTile(m, tx, ty) == nil {
			t := w.put(m, OTent, tx, ty, 0, 0, tentArt())
			t.Name = "A tent of the community"
		}
	}
}

// nomadHouseholds: households living on the move, for the census.
func (w *World) nomadHouseholds() int {
	seen := map[int]bool{}
	for _, f := range w.Folk {
		if f.Died == 0 && f.Keep == "nomad" {
			seen[f.House] = true
		}
	}
	return len(seen)
}

// placeHerd: the community's herd in its pen, the day the grazing's first
// lived in: goats in the dry country, sheep in the cold and the hills.
func (w *World) placeHerd(lp *LivePlace) {
	if _, _, ok := grazingOf(lp.Name); !ok {
		return
	}
	m := w.liveMap(lp)
	if m == nil {
		return
	}
	x0, y0, x1, y1 := m.W, m.H, -1, -1
	for _, o := range m.Objects {
		if o.Kind == OFence && o.Var == fenceHurdle {
			x0, y0, x1, y1 = min(x0, o.TX), min(y0, o.TY), max(x1, o.TX), max(y1, o.TY)
		}
	}
	if x1 < 0 {
		return
	}
	kind := PetGoat
	if b := uint8(lp.Facts.S.Biome); b == RBTundra || b == RBHills || b == RBSnow || b == RBPine {
		kind = PetSheep
	}
	names := petSpeciesList[kind].Names
	keeper := 0 // the community's herd, kept by its herders
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Region == lp.Name && a.NPC.Occupation == "herder" && !a.NPC.Dead {
			keeper = a.ID
			break
		}
	}
	n := 0
	for y := y0 + 1; y < y1 && n < 5; y++ {
		for x := x0 + 1; x < x1 && n < 5; x++ {
			if !m.Walkable(x, y) || w.objAtTile(m, x, y) != nil {
				continue
			}
			cx, cy := tileCenter(x, y)
			a := w.SpawnPet(m, cx, cy, kind, int(hash01(fmt.Sprintf("herd:%s:%d", lp.Name, n))*8))
			a.Pet.PetName = names[(n+int(hash01("herdname:"+lp.Name)*8))%len(names)]
			a.Name = a.Pet.PetName
			a.Pet.Sex = uint8(n % 2)
			a.Pet.Owner = keeper
			n++
		}
	}
}
