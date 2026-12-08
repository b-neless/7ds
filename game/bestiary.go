package game

import (
	"fmt"
	"sort"
	"strings"
)

// The bestiary: every wild species of the country, locked until you've
// met it. You learn a creature by seeing it, hunting it, hearing it at
// night or finding its home; each way of meeting it fills in more. Its
// standing comes from the real count of the country's animals: whether
// it's thriving, falling, scarce, gone from the valley or gone for good.

// BeastNote: what you know of a species.
type BeastNote struct {
	First   int      // the day you first met it
	Seen    int      // times you've seen one
	Hunted  int      // how many you've killed
	Heard   bool     // heard at night
	Homes   int      // homes of theirs you've found
	Notes   []string // what you've witnessed, newest last
	HomeIDs []int32  `json:",omitempty"`
}

// beastNote: the player's note on a species (nil if none yet).
func (w *World) beastNote(key string) *BeastNote {
	p := w.Player
	if p == nil || p.P == nil || p.P.Bestiary == nil {
		return nil
	}
	return p.P.Bestiary[key]
}

// beastDiscover: the player meets a species one way or another.
func (w *World) beastDiscover(key, how string) *BeastNote {
	p := w.Player
	if p == nil || p.P == nil || spIdx(key) < 0 {
		return nil
	}
	if p.P.Bestiary == nil {
		p.P.Bestiary = map[string]*BeastNote{}
	}
	n := p.P.Bestiary[key]
	isNew := n == nil
	if isNew {
		n = &BeastNote{First: w.Day()}
		p.P.Bestiary[key] = n
	}
	switch how {
	case "seen":
		n.Seen++
	case "hunted":
		n.Hunted++
	case "heard":
		n.Heard = true
	case "home":
		n.Homes++
	}
	if isNew {
		sp := Species[spIdx(key)]
		what := map[string]string{"seen": "first sighting of the " + lower(sp.Name), "hunted": "first " + lower(sp.Name) + " hunted",
			"heard": "heard a " + lower(lastWord(sp.Name)) + " in the night", "home": "found a " + homeNames[sp.Home]}[how]
		if what == "" {
			what = lower(sp.Name)
		}
		w.Toast("New in your bestiary: "+what+".", 0xd8c898)
	}
	return n
}

// beastWitness: something you saw happen, for the bestiary.
func (w *World) beastWitness(key, text string) {
	n := w.beastDiscover(key, "")
	if n == nil {
		return
	}
	if len(n.Notes) > 0 && n.Notes[len(n.Notes)-1] == text {
		return
	}
	n.Notes = append(n.Notes, text)
	if len(n.Notes) > 8 {
		n.Notes = n.Notes[len(n.Notes)-8:]
	}
}

// bestiarySight: creatures within sight of the player go in the bestiary
// (run each game minute).
func (w *World) bestiarySight() {
	p := w.Player
	if p == nil || p.Map != w.Over || p.P == nil || w.BuildingAt(p.Map, p.X, p.Y) != nil {
		return
	}
	reach := 8.0 * TS
	if w.IsNight() {
		reach = 4 * TS
	}
	for _, a := range w.Actors {
		if a.Removed || a.Map != p.Map || dist(a.X, a.Y, p.X, p.Y) > reach {
			continue
		}
		key := ""
		switch {
		case a.Wild != nil:
			key = wildSpeciesKey(a.Wild.Kind)
		case a.Kind == KWolf && a.Mon != nil && !a.Mon.Corrupt:
			key = "wolf"
		}
		if key == "" {
			continue
		}
		rec := actorRec(a)
		n := w.beastNote(key)
		if n != nil && p.P.beastSeen[rec] {
			continue
		}
		if p.P.beastSeen == nil {
			p.P.beastSeen = map[int32]bool{}
		}
		if rec != 0 {
			p.P.beastSeen[rec] = true
		}
		w.beastDiscover(key, "seen")
	}
}

// wildSpeciesKey: the ecology species a creature kind is.
func wildSpeciesKey(k WildKind) string {
	for _, s := range Species {
		if s.Live == k && s.Live >= 0 {
			return s.Key
		}
	}
	return ""
}

// ecoNightSounds: what you hear of the country after dark: wolves howling
// from where packs really are, foxes yipping where foxes really live.
func (w *World) ecoNightSounds() {
	p := w.Player
	ec := w.Eco
	if p == nil || ec == nil || p.Map != w.Over || !w.IsNight() || w.BuildingAt(p.Map, p.X, p.Y) != nil || !w.amb().Chance(0.03) {
		return
	}
	rg := w.ecoRegionAt(p.Map, p.X, p.Y)
	if rg < 0 {
		return
	}
	near := append([]int{rg}, ec.Regions[rg].Near...)
	wolf, fox := spIdx("wolf"), spIdx("fox")
	var wolves, foxes int
	for _, a := range ec.Animals {
		if !a.alive() {
			continue
		}
		in := false
		for _, r := range near {
			if int(a.Region) == r {
				in = true
				break
			}
		}
		switch {
		case in && int(a.Sp) == wolf:
			wolves++
		case int(a.Sp) == fox && int(a.Region) == rg:
			foxes++
		}
	}
	switch {
	case wolves > 0 && w.amb().Chance(0.5):
		w.Sound("howl", nil)
		w.beastDiscover("wolf", "heard")
	case foxes > 0:
		w.Sound("yip", nil)
		w.beastDiscover("fox", "heard")
	}
}

// BeastStatus: how a species stands in the country, as the hunters and
// foresters would tell it.
func (ec *Eco) BeastStatus(si int) string {
	sp := Species[si]
	if _, ok := ec.Extinct[sp.Key]; ok {
		return "Extinct"
	}
	all, valley := ec.Living(si, false), ec.Living(si, true)
	if all == 0 {
		return "Extinct"
	}
	// against the last few years
	mean, peak, n := 0.0, 0, 0
	for i := len(ec.History) - 1; i >= 0 && n < 5; i-- {
		mean += float64(ec.History[i].Pop[si])
		n++
	}
	for _, y := range ec.History {
		if y.Pop[si] > peak {
			peak = y.Pop[si]
		}
	}
	if n > 0 {
		mean /= float64(n)
	}
	s := "Common"
	switch {
	case all < 12 || peak > 0 && float64(all) < float64(peak)*0.12:
		s = "Endangered"
	case all < 40 || peak > 0 && float64(all) < float64(peak)*0.3:
		s = "Scarce"
	case mean > 0 && float64(all) < mean*0.7:
		s = "Declining"
	case mean > 0 && float64(all) > mean*1.3:
		s = "Thriving"
	}
	if valley == 0 {
		s += "; none in the valley"
	}
	return s
}

// bestiaryRows: the list, in order; undiscovered species are locked.
func (w *World) bestiaryRows() ([]string, []int) {
	var rows []string
	var idx []int
	order := make([]int, len(Species))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return Species[order[i]].Name < Species[order[j]].Name })
	for _, si := range order {
		sp := Species[si]
		n := w.beastNote(sp.Key)
		label := "???"
		if n != nil {
			label = sp.Name
			if w.Eco != nil && w.Eco.BeastStatus(si) == "Extinct" {
				label += " (extinct)"
			}
		} else if w.Eco != nil && w.Eco.BeastStatus(si) == "Extinct" && !(bornInWorld(w.Player) && w.isMinor(w.Player)) {
			label = "??? (extinct)" // (a grown-up's heard of what's gone; a child knows only what they've seen: BIRTH §99)
		}
		rows = append(rows, label)
		idx = append(idx, si)
	}
	fr, fi := w.fishRows()
	br, bx := w.birdRows()
	sr, sx := w.smallRows()
	rows = append(append(append(rows, fr...), br...), sr...)
	return rows, append(append(append(idx, fi...), bx...), sx...)
}

// bestiaryPage: what the bestiary says of a species.
func (w *World) bestiaryPage(si int) (title string, lines []string) {
	if si <= smallRowBase {
		return w.smallPage(smallRowBase - si)
	}
	if si <= birdRowBase {
		return w.birdPage(birdRowBase - si)
	}
	if si < 0 {
		return w.fishPage(-1 - si)
	}
	sp := Species[si]
	n := w.beastNote(sp.Key)
	ec := w.Eco
	if n == nil {
		hint := "You haven't met this creature yet."
		if ec != nil && ec.BeastStatus(si) == "Extinct" {
			hint = "Whatever it was, it is gone now: the last of them died before you ever saw one."
		}
		return "???", []string{hint}
	}
	title = sp.Name
	status := "Unknown"
	if ec != nil {
		status = ec.BeastStatus(si)
		if d, ok := ec.Extinct[sp.Key]; ok {
			status += fmt.Sprintf(" (the last died on day %d)", ec.dayNo(d))
		}
	}
	lines = append(lines, fmt.Sprintf("%s. Standing: %s.", sp.Class, status))
	met := []string{}
	if n.Seen > 0 {
		met = append(met, fmt.Sprintf("seen %d", n.Seen))
	}
	if n.Hunted > 0 {
		met = append(met, fmt.Sprintf("hunted %d", n.Hunted))
	}
	if n.Heard {
		met = append(met, "heard at night")
	}
	if n.Homes > 0 {
		met = append(met, fmt.Sprintf("%d %s found", n.Homes, plural(n.Homes, homeNames[sp.Home], homeNames[sp.Home]+"s")))
	}
	lines = append(lines, fmt.Sprintf("First met on day %d: %s.", n.First, strings.Join(met, ", ")))
	if n.Seen == 0 && n.Hunted == 0 {
		// heard or tracked but never seen: only what that tells you
		lines = append(lines, "You've never set eyes on one.")
		return
	}
	lines = append(lines, sp.Desc)
	facts := []string{fmt.Sprintf("Lives about %s years", trimFloat(sp.Lifespan*0.6)), "eats " + dietWords(sp)}
	if eaters := eatenBy(sp.Key); len(eaters) > 0 {
		facts = append(facts, "hunted by "+strings.Join(eaters, " and "))
	}
	if sp.Home != HomeNone {
		facts = append(facts, "makes a "+homeNames[sp.Home])
	}
	lines = append(lines, capFirst(strings.Join(facts, "; "))+".")
	if n.Seen >= 3 || n.Hunted >= 2 {
		lines = append(lines, "Young: "+breedWords(sp)+".")
	}
	for i := len(n.Notes) - 1; i >= 0 && i >= len(n.Notes)-3; i-- {
		lines = append(lines, "- "+n.Notes[i])
	}
	return
}

func trimFloat(f float64) string {
	if f == float64(int(f)) {
		return fmt.Sprint(int(f))
	}
	return fmt.Sprintf("%.0f", f)
}

// dietWords: what a species lives on.
func dietWords(sp *SpeciesDef) string {
	switch sp.Diet {
	case DietGrazer:
		return "grass"
	case DietBrowser:
		return "shoots, leaves and brambles"
	case DietRooter:
		return "roots, nuts and anything it turns up"
	case DietInsects:
		return "worms, beetles and slugs"
	case DietWaterfowl:
		return "pondweed and water insects"
	case DietHunter:
		var prey []string
		for _, p := range sortedPrefs(sp.Prey) {
			if i := spIdx(p.key); i >= 0 {
				prey = append(prey, Species[i].Plural)
			}
		}
		s := strings.Join(prey, ", ")
		if sp.Forage > 0 {
			s += ", or worms and berries when it must"
		}
		return s
	}
	return "what it can"
}

// eatenBy: the hunters that take a species.
func eatenBy(key string) []string {
	var out []string
	for _, s := range Species {
		if _, ok := s.Prey[key]; ok {
			out = append(out, s.Plural)
		}
	}
	return out
}

// breedWords: when and how it breeds.
func breedWords(sp *SpeciesDef) string {
	var seasons []string
	for i, b := range sp.Breed {
		if b {
			seasons = append(seasons, strings.ToLower(SeasonNames[i]))
		}
	}
	what := fmt.Sprintf("%d to %d at a time", sp.Litter[0], sp.Litter[1])
	if sp.Eggs {
		what = fmt.Sprintf("a clutch of %d to %d eggs", sp.Litter[0], sp.Litter[1])
	}
	return fmt.Sprintf("%s, in %s", what, strings.Join(seasons, " and "))
}
