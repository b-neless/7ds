package game

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestLongTermStability (LIFE §205): several seeds run for centuries, with
// the population, wildlife, magic, economy, social life and performance
// measured as they go. A measurement rather than a pass/fail check except
// where something has plainly broken (everyone gone, a runaway), so it's
// skipped in the ordinary run: EW_STABILITY=100,500,1000 EW_SEEDS=7,8,9.
func TestLongTermStability(t *testing.T) {
	spec := os.Getenv("EW_STABILITY")
	if spec == "" {
		t.Skip("set EW_STABILITY=100,500,1000 (years) to measure")
	}
	var marks []int
	for _, s := range strings.Split(spec, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && n > 0 {
			marks = append(marks, n)
		}
	}
	sort.Ints(marks)
	seeds := []uint64{7, 8, 9}
	if s := os.Getenv("EW_SEEDS"); s != "" {
		seeds = nil
		for _, f := range strings.Split(s, ",") {
			if n, err := strconv.ParseUint(strings.TrimSpace(f), 10, 64); err == nil {
				seeds = append(seeds, n)
			}
		}
	}
	step := 50
	if marks[len(marks)-1] <= 200 {
		step = 10
	}
	for _, seed := range seeds {
		g := NewGame(DefaultSettings(), t.TempDir(), nil)
		pd := NewPlayerData()
		g.StartNew("Measure", pd, seed)
		w := g.W
		w.PlayerDies("measure")
		w.beginReturn()
		start := stabilitySample(g, 0, 0, w.dayIndex())
		t.Logf("seed %d, year 0: %s", seed, start)
		done := 0
		for _, m := range marks {
			for done < m {
				n := min(step, m-done)
				t0 := time.Now()
				from := w.dayIndex()
				w.PassYears(n)
				done += n
				s := stabilitySample(g, done, time.Since(t0), from)
				t.Logf("seed %d, year %d: %s", seed, done, s)
				if countPeople(w) == 0 {
					t.Errorf("seed %d: the valley emptied by year %d", seed, done)
					break
				}
			}
		}
	}
}

// stabilitySample: one line of measurements.
func stabilitySample(g *Game, year int, took time.Duration, from int) string {
	w := g.W
	people, kids, gifted, rare, coins := 0, 0, 0, 0, 0
	ages := 0.0
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || a.Removed {
			continue
		}
		people++
		if a.NPC.Role == RoleChild {
			kids++
		}
		ages += w.AgeOf(a)
		if a.NPC.Magic.Affinity >= 0 {
			gifted++
		}
		if a.NPC.Magic.Rare != "" {
			rare++
		}
		coins += a.Coins
	}
	tills, lying := 0, 0
	for _, b := range w.Buildings {
		tills += b.Till
	}
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			lying += o.Items[IGoldCoin]
		}
	}
	meanAge := 0.0
	if people > 0 {
		meanAge = ages / float64(people)
	}
	// wildlife: the living, by species
	alive := map[string]int{}
	if w.Eco != nil {
		for _, an := range w.Eco.Animals {
			if an.Died == 0 && int(an.Sp) < len(Species) {
				alive[Species[an.Sp].Key]++
			}
		}
	}
	var keys []string
	animals := 0
	for k, n := range alive {
		keys = append(keys, k)
		animals += n
	}
	sort.Strings(keys)
	var top []string
	for _, k := range keys {
		top = append(top, fmt.Sprintf("%s %d", k, alive[k]))
	}
	extinct := 0
	if w.Eco != nil {
		extinct = len(w.Eco.Extinct)
	}
	realmPop, standing, wealth := 0, 0, 0.0
	if r := w.Realm; r != nil {
		for _, s := range r.Settlements {
			if !s.Abandoned {
				realmPop += s.Pop
			}
		}
		for _, k := range r.Kingdoms {
			if !k.Fallen {
				standing++
				wealth += k.Wealth
			}
		}
	}
	awake, adv, holders, laws := 0, 0, 0, 0
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Magic.Awake {
			awake++
			if a.NPC.Magic.Stage >= 2 {
				adv++
			}
		}
		if lawOf(a) != nil {
			laws++
		}
	}
	holders = len(w.awakeningHolders())
	knights, academies := 0, 0
	for _, mt := range w.realmMagic() {
		for _, kn := range mt.Knights {
			if kn.Died == 0 {
				knights++
			}
		}
		if mt.Academy != nil && mt.Academy.Closed == 0 {
			academies++
		}
	}
	marriages := 0
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Spouse != 0 {
			marriages++
		}
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	sd, _ := g.buildSave()
	b, _ := json.Marshal(sd)
	return w.familyCensus(from).String() + "; " + fmt.Sprintf("magic: awake %d (advanced %d), Awakening holders %d, Law holders %d, realm knights %d, academies %d; people %d (children %d, mean age %.0f, married %d), gifted %d (%.0f%%, rare %d), coins in purses %d, tills %d, lying about %d; realm %d people, %d kingdoms, wealth %.0f; wildlife %d (%d species extinct) [%s]; actors %d, chronicle %d, inventions %d; save %d KB, heap %d MB; %v for the stretch",
		awake, adv, holders, laws, knights, academies, people, kids, meanAge, marriages, gifted, 100*float64(gifted)/float64(max(1, people)), rare, coins, tills, lying,
		realmPop, standing, wealth, animals, extinct, strings.Join(top, ", "),
		len(w.Actors), len(w.History), len(w.Inventions), len(b)/1024, ms.HeapAlloc>>20, took.Round(time.Millisecond))
}
