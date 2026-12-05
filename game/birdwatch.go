package game

import (
	"fmt"
	"sort"
	"strings"
)

// Birdwatching. Every kind of bird you see (or find the nest of, or hear)
// goes in the bestiary's bird pages: when you first saw one, how many
// times, where you see them most, the nests you've found and what became
// of them. What a page says beyond its name, you learnt by watching.

// BirdNote: what you know of a kind of bird.
type BirdNote struct {
	First   int            // the day you first saw one
	Seen    int            // sightings
	Nests   int            // nests found
	Heard   bool           `json:",omitempty"`
	Places  map[string]int `json:",omitempty"` // where you've seen them
	Notes   []string       `json:",omitempty"`
	Fledged int            `json:",omitempty"` // young you've seen leave a nest you found
}

func (w *World) birdNote(key string) *BirdNote {
	p := w.Player
	if p == nil || p.P == nil || p.P.BirdLog == nil {
		return nil
	}
	return p.P.BirdLog[key]
}

// birdNoted: you saw one, found a nest, or heard one.
func (w *World) birdNoted(key, how string) *BirdNote {
	p := w.Player
	bi := birdIdx(key)
	if p == nil || p.P == nil || bi < 0 {
		return nil
	}
	if p.P.BirdLog == nil {
		p.P.BirdLog = map[string]*BirdNote{}
	}
	n := p.P.BirdLog[key]
	isNew := n == nil
	if isNew {
		n = &BirdNote{First: w.Day()}
		p.P.BirdLog[key] = n
	}
	switch how {
	case "seen":
		n.Seen++
		if w.Eco != nil {
			if ri := w.ecoRegionAt(p.Map, p.X, p.Y); ri >= 0 {
				if n.Places == nil {
					n.Places = map[string]int{}
				}
				n.Places[w.Eco.Regions[ri].Name]++
			}
		}
	case "nest":
		n.Nests++
	case "heard":
		n.Heard = true
	}
	if isNew {
		b := Birds[bi]
		what := map[string]string{"seen": lower(b.Name), "nest": "a " + lower(b.Name) + "'s nest", "heard": "a " + lower(b.Name) + ", heard"}[how]
		w.newBirdNotes = append(w.newBirdNotes, what)
	}
	return n
}

// flushBirdNotes: the kinds new to your bird book this moment, told once
// together rather than one toast each.
func (w *World) flushBirdNotes() {
	if len(w.newBirdNotes) == 0 {
		return
	}
	l := w.newBirdNotes
	w.newBirdNotes = nil
	if len(l) > 6 {
		l = append(l[:5:5], fmt.Sprintf("%d more", len(l)-5))
	}
	w.Toast("New in your bird book: "+joinAnd(l)+".", 0xd8c898)
}

// birdRows: the birds, after the fish; unseen kinds are locked.
func (w *World) birdRows() ([]string, []int) {
	order := make([]int, len(Birds))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return Birds[order[i]].Name < Birds[order[j]].Name })
	var rows []string
	var idx []int
	for _, bi := range order {
		b := Birds[bi]
		label := "^ ???"
		if w.birdNote(b.Key) != nil {
			label = "^ " + b.Name
		}
		if w.Eco != nil && w.Eco.BirdStatus(bi) == "Extinct" {
			label += " (extinct)"
		}
		rows = append(rows, label)
		idx = append(idx, birdRowBase-bi)
	}
	return rows, idx
}

const birdRowBase = -1000 // bestiary row codes for birds: -1000 - index

// birdPage: what the bestiary says of a kind of bird.
func (w *World) birdPage(bi int) (string, []string) {
	b := Birds[bi]
	n := w.birdNote(b.Key)
	ec := w.Eco
	if n == nil {
		hint := "You haven't seen this bird yet."
		if ec != nil && ec.BirdStatus(bi) == "Extinct" {
			hint = "Whatever it was, there are none left: the last went before you ever saw one."
		}
		return "???", []string{hint}
	}
	var lines []string
	status := "Unknown"
	if ec != nil {
		status = ec.BirdStatus(bi)
	}
	lines = append(lines, fmt.Sprintf("Bird: %s. Standing: %s.", strings.ToLower(b.Family), status))
	met := []string{}
	if n.Seen > 0 {
		met = append(met, fmt.Sprintf("seen %d %s", n.Seen, plural(n.Seen, "time", "times")))
	}
	if n.Nests > 0 {
		met = append(met, fmt.Sprintf("%d %s found", n.Nests, plural(n.Nests, "nest", "nests")))
	}
	if n.Heard {
		met = append(met, "heard")
	}
	lines = append(lines, fmt.Sprintf("First noted on day %d: %s.", n.First, strings.Join(met, ", ")))
	if n.Seen == 0 {
		lines = append(lines, "You've never had a good look at one.")
		return b.Name, lines
	}
	lines = append(lines, b.Desc)
	facts := []string{"eats " + birdDietWords(b), "nests " + nestSiteNames[b.Nest]}
	switch b.Migrant {
	case SummerVisitor:
		facts = append(facts, "here from spring to autumn")
	case WinterVisitor:
		facts = append(facts, "here for the winter only")
	}
	if b.Night {
		facts = append(facts, "abroad at night")
	}
	lines = append(lines, capFirst(strings.Join(facts, "; "))+".")
	if n.Seen >= 3 || n.Nests > 0 {
		lines = append(lines, fmt.Sprintf("Lays %d to %d eggs, sat on about %d days; the young leave the nest %d days after.", b.Clutch[0], b.Clutch[1], b.Incubate, b.Fledge))
	}
	if len(n.Places) > 0 {
		best, bn := "", 0
		for k, v := range n.Places {
			if v > bn || v == bn && k < best {
				best, bn = k, v
			}
		}
		lines = append(lines, "Seen most in "+best+".")
	}
	return b.Name, lines
}

func birdDietWords(b *BirdDef) string {
	names := []string{"seeds and berries", "flies and caterpillars", "worms and beetles", "small fish", "", "carrion", "waterweed and grass"}
	var parts []string
	type fw struct {
		f int
		w float64
	}
	var fs []fw
	for f := 0; f < nBirdFood; f++ {
		if b.Food[f] > 0 {
			fs = append(fs, fw{f, b.Food[f]})
		}
	}
	sort.SliceStable(fs, func(i, j int) bool { return fs[i].w > fs[j].w })
	for _, x := range fs {
		if x.f == BFMeat {
			var prey []string
			for _, p := range birdPrefs(b.Prey) {
				prey = append(prey, map[string]string{"vole": "voles", "mouse": "mice", "rabbit": "young rabbits", "smallbird": "small birds", "pigeon": "pigeons", "duck": "ducks"}[p.key])
			}
			parts = append(parts, strings.Join(prey, ", "))
			continue
		}
		parts = append(parts, names[x.f])
	}
	return strings.Join(parts, ", ")
}

// birdYearCount: a kind's numbers here and away, and in the valley.
func (ec *Eco) birdYearCount(bi int) (all, valley int) {
	a, v := 0.0, 0.0
	for _, rg := range ec.Regions {
		if len(rg.Birds) != len(Birds) {
			continue
		}
		st := rg.Birds[bi]
		a += st.count() + st.Away
		if rg.Valley {
			v += st.count()
		}
	}
	return int(a + 0.5), int(v + 0.5)
}
