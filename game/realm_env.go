package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The land changes across the realm too, by its nature and for good:
//
//   - Floods in spring, where a place lies by the sea, a lake or the marsh,
//     or on its own river; a great flood can move a river, and the ford with
//     it, so the roads are shut until a new bridge goes up.
//   - Coastal erosion in winter gales, until a sea wall is built; a town
//     that loses enough ground moves inland.
//   - Drought in a dry region's summer (the year decides), worse without
//     cisterns.
//   - Landslides on the hill and mountain roads in the wet seasons, and
//     avalanches in mountain winters: the roads are shut until cleared,
//     and a town that's lost its road twice cuts a new one round.
//   - Earthquakes in the mountains, eruptions by the ashlands (whose ash
//     buries the land around for good).
//   - Severe winters in the cold lands, worse without storehouses.
//   - Soil wearing out where many mouths farm the same ground, until the
//     farmers turn to resting their fields.
//   - Forest growing back over the fields of places long abandoned.
//
// Each hazard a town lives through teaches it something: once it has
// repaired the damage it builds against the next (levees, raised houses,
// a sea wall, cisterns, storehouses, braced timber, a new road), and the
// next one does less harm. Nothing comes because a place has been quiet
// too long: each day has its own fixed odds, and most places go
// generations without anything worse than a hard winter.

const (
	AdLevee = 1 << iota
	AdRaised
	AdSeaWall
	AdRotation
	AdCistern
	AdStore
	AdRoad
	AdBraced
)

var adaptNames = map[int]string{AdLevee: "levees", AdRaised: "houses raised on posts", AdSeaWall: "a sea wall", AdRotation: "resting their fields in turn",
	AdCistern: "cisterns", AdStore: "storehouses", AdRoad: "a new road round the slope", AdBraced: "braced timber houses"}

// what a town learns from each kind of trouble
var hazardLesson = map[string]int{"flood": AdLevee, "marsh flood": AdRaised, "erosion": AdSeaWall, "drought": AdCistern,
	"winter": AdStore, "quake": AdBraced}

// realm days count from 1 at the start of play; the calendar's seasons run
// on from the valley's.
func (w *World) realmDayIdx(day int) int { return day - 1 + w.DayOffset }
func (w *World) realmSeasonOf(day int) int {
	return ((floorDiv(w.realmDayIdx(day), DaysPerSeason) % 4) + 4) % 4
}

func (r *Realm) near(s *Settlement, rad int, f func(b uint8) bool) bool {
	for dy := -rad; dy <= rad; dy++ {
		for dx := -rad; dx <= rad; dx++ {
			if f(r.at(s.X+dx, s.Y+dy)) {
				return true
			}
		}
	}
	return false
}

func (r *Realm) byWater(s *Settlement) bool {
	return r.near(s, 1, func(b uint8) bool { return b == RBSea || b == RBLake }) || s.Biome == int(RBMarsh)
}

// hasRiver: some places stand on a river of their own.
func hasRiver(s *Settlement) bool {
	switch uint8(s.Biome) {
	case RBPlains, RBForest, RBMarsh, RBPine, RBSavanna, RBJungle:
		return hash01("river:"+s.Name) < 0.4
	}
	return false
}

func (s *Settlement) adapted(bit int) bool { return s.Adapt&bit != 0 }

// regionYear: droughts and hard winters come to a whole region in a year.
func (w *World) regionYear(kind string, s *Settlement, day int, odds float64) bool {
	return hash01(fmt.Sprintf("%s:%d:%d:%d", kind, floorDiv(w.realmDayIdx(day), DaysPerYear), s.X/12, s.Y/12)) < odds*w.cond().disasterFactor()
}

func droughtLand(b uint8) bool {
	return b == RBPlains || b == RBSavanna || b == RBDesert || b == RBHills || b == RBForest
}

func coldLand(b uint8) bool {
	return b == RBSnow || b == RBTundra || b == RBPine || b == RBMountain
}

func (w *World) realmDroughtAt(s *Settlement, day int) bool {
	return w.realmSeasonOf(day) == 1 && droughtLand(uint8(s.Biome)) && w.regionYear("rdrought", s, day, 0.05)
}

func (w *World) realmHardWinterAt(s *Settlement, day int) bool {
	return w.realmSeasonOf(day) == 3 && coldLand(uint8(s.Biome)) && w.regionYear("rwinter", s, day, 0.1)
}

// roadsShut: a town's roads closed (slide, avalanche, a lost ford).
func roadsShut(s *Settlement, day int) bool { return s != nil && s.RoadsShut > day }

// envGrain: what the land gives in grain just now (drought, tired soil).
func (w *World) envGrain(s *Settlement, day int) float64 {
	f := 1 - 0.5*s.SoilUse
	if w.realmDroughtAt(s, day) {
		if s.adapted(AdCistern) {
			f *= 0.75
		} else {
			f *= 0.5
		}
	}
	return f
}

// hurt: a blow to a town. Its people, its prosperity, its buildings.
func (w *World) hurt(s *Settlement, pop, prosper, damage float64, lesson string) {
	s.Pop = max(0, int(math.Round(float64(s.Pop)*(1-pop))))
	s.Prosper = math.Max(0, s.Prosper-prosper)
	s.Damage = math.Min(1, s.Damage+damage)
	if lesson != "" {
		s.Lesson = lesson
	}
}

// realmEnvDay: one place's day.
func (w *World) realmEnvDay(day, i int, s *Settlement) {
	r := w.Realm
	if s.Home {
		return
	}
	if s.Abandoned {
		// forest comes back over the fields
		if !s.Left {
			s.Left, s.LeftDay = true, day // (an older save: count from now)
		}
		if day-s.LeftDay >= 3*DaysPerYear && !s.Regrown {
			b := uint8(s.Biome)
			if b == RBPlains || b == RBHills || b == RBSavanna {
				r.Biome[s.Y*r.W+s.X] = RBForest
				s.Biome = int(RBForest)
				w.realmNews(day, s, 0.15, HGeneral, fmt.Sprintf("Forest has grown back over the fields of %s.", s.Name))
			}
			s.Regrown = true
		}
		return
	}
	k := r.K(s.Kingdom)
	season := w.realmSeasonOf(day)
	roll := func(salt uint32) float64 { return e.Rnd01(day, i, salt) }
	b := uint8(s.Biome)
	ease := func(bit int) float64 {
		if s.adapted(bit) {
			return 0.3
		}
		return 1
	}
	switch {
	// spring floods
	case season == 0 && roll(1001) < 0.0012 && (r.byWater(s) || hasRiver(s)):
		lesson := "flood"
		if b == RBMarsh {
			lesson = "marsh flood"
		}
		f := ease(hazardLesson[lesson])
		w.hurt(s, 0.03*f, 8*f, 0.3*f, lesson)
		if f < 1 {
			w.realmNews(day, s, 0.3, HDisaster, fmt.Sprintf("Floods came to %s, but its %s held.", s.Name, adaptNames[hazardLesson[lesson]]))
		} else {
			w.realmNews(day, s, 0.45, HDisaster, fmt.Sprintf("Floods drowned the fields and lower streets of %s.", s.Name))
		}
		// a great one can move a river, and its ford
		if hasRiver(s) && roll(1002) < 0.25 {
			s.RiverMoved = day
			s.RoadsShut, s.RoadsWhy = day+20+int(roll(1003)*25), "the river has moved and taken the ford"
			s.Prosper = math.Max(0, s.Prosper-5)
			w.realmNews(day, s, 0.5, HDisaster, fmt.Sprintf("The river at %s has cut itself a new course; the old ford is dry and the roads are shut until a bridge is built.", s.Name))
		}
	// coastal erosion in winter gales
	case season == 3 && b == RBCoast && !s.adapted(AdSeaWall) && roll(1004) < 0.004:
		s.Eroded += 0.25
		if s.Eroded >= 1 {
			s.Eroded = 0
			w.hurt(s, 0.04, 6, 0.2, "erosion")
			s.Lost++
			w.realmNews(day, s, 0.35, HDisaster, fmt.Sprintf("The sea took another row of houses at %s.", s.Name))
			if s.Lost >= 2 {
				w.moveInland(day, s)
			}
		}
	// landslides on the hill and mountain roads in the wet seasons
	case (season == 0 || season == 2) && (b == RBHills || b == RBMountain || b == RBPine) && roll(1005) < 0.001:
		s.Slides++
		if s.adapted(AdRoad) {
			w.realmNews(day, s, 0.15, HDisaster, fmt.Sprintf("A slide came down the old road at %s; the new road round it stayed open.", s.Name))
			break
		}
		s.RoadsShut, s.RoadsWhy = day+15+int(roll(1006)*25), "a landslide"
		s.Damage = math.Min(1, s.Damage+0.05)
		w.realmNews(day, s, 0.3, HDisaster, fmt.Sprintf("A landslide blocked the road to %s.", s.Name))
		if s.Slides >= 2 && s.Prosper > 35 {
			s.Adapt |= AdRoad // they'll cut a new road round the slope
			s.Lesson = ""
			w.realmNews(day, s, 0.2, HFounding, fmt.Sprintf("%s is cutting a new road round the slope that keeps coming down.", s.Name))
		}
	// avalanches in mountain winters
	case season == 3 && (b == RBMountain || b == RBSnow) && roll(1007) < 0.002:
		next := (floorDiv(w.realmDayIdx(day), DaysPerYear)+1)*DaysPerYear - w.DayOffset + 1 + 3 // the spring thaw
		s.RoadsShut, s.RoadsWhy = max(s.RoadsShut, next), "an avalanche"
		w.hurt(s, 0.01, 2, 0.05, "")
		w.realmNews(day, s, 0.3, HDisaster, fmt.Sprintf("An avalanche closed the pass to %s until the thaw.", s.Name))
	// earthquakes in the mountains
	case roll(1008) < 0.00008 && (b == RBMountain || b == RBHills || b == RBAshland || r.near(s, 2, func(x uint8) bool { return x == RBMountain })):
		f := ease(AdBraced)
		w.hurt(s, 0.02*f, 10*f, 0.5*f, "quake")
		s.Works = max(0, s.Works-1)
		w.realmNews(day, s, 0.6, HDisaster, fmt.Sprintf("An earthquake shook %s; walls came down and wells were cracked.", s.Name))
	// eruptions by the ashlands
	case roll(1009) < 0.00005 && r.near(s, 3, func(x uint8) bool { return x == RBAshland }):
		w.hurt(s, 0.15, 25, 0.6, "")
		buried := 0
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}} {
			x, y := s.X+d[0], s.Y+d[1]
			if buried < 2 && r.land(x, y) && r.at(x, y) != RBAshland && r.settlementAt(x, y) == nil && roll(1010+uint32(buried)) < 0.6 {
				r.Biome[y*r.W+x] = RBAshland
				buried++
			}
		}
		w.realmNews(day, s, 0.8, HDisaster, fmt.Sprintf("The fire-mountain by %s woke; ash buried the land around it.", s.Name))
	}
	// droughts and hard winters come to whole regions
	if w.realmDroughtAt(s, day) {
		f := ease(AdCistern)
		s.Prosper = math.Max(0, s.Prosper-0.25*f)
		if !s.adapted(AdCistern) {
			s.Pop = max(0, s.Pop-int(float64(s.Pop)*0.0015))
		}
		if w.realmDayIdx(day)%DaysPerSeason == 0 && (s.Kind == "town" || s.Kind == "city") {
			w.realmNews(day, s, 0.3, HDisaster, fmt.Sprintf("Drought in the country round %s: the wells are low and the corn thin.", s.Name))
		}
		s.Lesson = "drought"
	}
	if w.realmHardWinterAt(s, day) {
		f := ease(AdStore)
		s.Pop = max(0, s.Pop-int(float64(s.Pop)*0.002*f))
		s.Prosper = math.Max(0, s.Prosper-0.2*f)
		if w.realmDayIdx(day)%DaysPerSeason == 0 && (s.Kind == "town" || s.Kind == "city") {
			w.realmNews(day, s, 0.25, HDisaster, fmt.Sprintf("A hard winter in the north country round %s.", s.Name))
		}
		s.Lesson = "winter"
	}
	// many mouths wear the soil out, until they rest their fields
	if b == RBPlains || b == RBForest || b == RBHills || b == RBSavanna {
		if s.adapted(AdRotation) {
			s.SoilUse = math.Max(0, s.SoilUse-0.002)
		} else {
			s.SoilUse = math.Min(0.6, s.SoilUse+0.00006*float64(s.Pop)/500)
			if s.SoilUse > 0.3 && roll(1011) < 0.004 {
				s.Adapt |= AdRotation
				w.realmNews(day, s, 0.15, HGeneral, fmt.Sprintf("The farmers round %s have taken to resting their fields in turn, the soil being tired.", s.Name))
			}
		}
	}
	// repairs, and building against the next time
	if s.Damage > 0 {
		s.Damage = math.Max(0, s.Damage-0.004*(0.4+s.Prosper/60))
	} else if s.Lesson != "" && !w.realmDroughtAt(s, day) && !w.realmHardWinterAt(s, day) && roll(1012) < 0.025 {
		// rebuilt (or through it): now they build against the next time,
		// when they can afford to
		bit := hazardLesson[s.Lesson]
		switch {
		case bit == 0 || s.adapted(bit):
			s.Lesson = ""
		case s.Prosper > 30 && (k == nil || k.Wealth > 10):
			s.Adapt |= bit
			what := map[string]string{"drought": "the drought", "winter": "the hard winter", "flood": "the floods", "marsh flood": "the floods", "erosion": "losing ground to the sea", "quake": "the earthquake"}[s.Lesson]
			w.realmNews(day, s, 0.15, HFounding, fmt.Sprintf("After %s, %s has built %s against the next time.", what, s.Name, adaptNames[bit]))
			s.Lesson = ""
		} // (too poor just now: it waits)
	}
	// a lost ford: a new bridge when the roads open again
	if s.RiverMoved != 0 && s.RoadsShut == day {
		w.realmNews(day, s, 0.2, HFounding, fmt.Sprintf("%s has a new bridge where the river runs now, and the roads are open.", s.Name))
	}
}

// moveInland: a town the sea keeps eating moves back from it.
func (w *World) moveInland(day int, s *Settlement) {
	r := w.Realm
	best, bd := [2]int{}, -1
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		x, y := s.X+d[0], s.Y+d[1]
		if !r.land(x, y) || r.settlementAt(x, y) != nil {
			continue
		}
		sea := 0
		for _, d2 := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if !r.land(x+d2[0], y+d2[1]) {
				sea++
			}
		}
		if v := 4 - sea; v > bd {
			best, bd = [2]int{x, y}, v
		}
	}
	if bd < 0 {
		return
	}
	s.X, s.Y = best[0], best[1]
	s.Biome = int(r.at(s.X, s.Y))
	s.Lost = 0
	s.Adapt |= AdSeaWall
	r.computeOwners()
	w.realmNews(day, s, 0.45, HFounding, fmt.Sprintf("%s has moved inland, away from the sea that kept taking it, and walled its new shore.", s.Name))
}

func (r *Realm) settlementAt(x, y int) *Settlement {
	for _, s := range r.Settlements {
		if s.X == x && s.Y == y {
			return s
		}
	}
	return nil
}

// envLine: for the realm map.
func envLine(s *Settlement, day int) string {
	var l []string
	if s.RoadsShut > day {
		l = append(l, "roads shut ("+s.RoadsWhy+")")
	}
	if s.Damage > 0.05 {
		l = append(l, "rebuilding")
	}
	for _, bit := range []int{AdLevee, AdRaised, AdSeaWall, AdCistern, AdStore, AdRoad, AdBraced, AdRotation} {
		if s.adapted(bit) {
			l = append(l, adaptNames[bit])
		}
	}
	if len(l) == 0 {
		return ""
	}
	out := l[0]
	for _, x := range l[1:] {
		out += ", " + x
	}
	return out
}
