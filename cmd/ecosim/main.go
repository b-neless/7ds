// Command ecosim runs Everwoven's animal ecosystem on its own for many
// years, with no player, and reports how the populations went.
//
//	go run ./cmd/ecosim -seed 777 -years 1000 -every 100 -csv run.csv
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	e "github.com/b-neless/7ds/engine"
	"github.com/b-neless/7ds/game"
)

func main() {
	seed := flag.Uint64("seed", 777, "world seed")
	years := flag.Int("years", 100, "years to run")
	every := flag.Int("every", 10, "print a census every N years")
	packs := flag.Bool("packs", false, "show the wolf packs")
	burn := flag.Int("burn", 4, "years the country runs before the start")
	detail := flag.String("detail", "", "species to print yearly births and deaths for")
	csvPath := flag.String("csv", "", "write one row per year (populations, births, deaths by cause, food) to this file")
	fishing := flag.Int("fishing", 0, "casts a day of angling in each of the valley's reaches of the Wend (fishing pressure)")
	fishFrom := flag.Int("fishfrom", 0, "year the angling starts")
	fishTo := flag.Int("fishto", 0, "year the angling stops (0: never)")
	flag.Parse()
	t0 := time.Now()
	ec := game.NewEcosystem(*seed, *burn)
	keys := game.SpeciesKeys()
	n := len(keys)
	fkeys := game.FishKeys()
	nf := len(fkeys)
	bkeys := game.BirdKeys()
	nb := len(bkeys)
	fmt.Printf("seed %d: start: %s\n   fish: %s\n  birds: %s\n", *seed, ec.CensusLine(), ec.FishCensusLine(), ec.BirdCensusLine())
	rng := e.NewRand(*seed + 99)

	var csv *bufio.Writer
	if *csvPath != "" {
		f, err := os.Create(*csvPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		csv = bufio.NewWriter(f)
		defer csv.Flush()
		cols := []string{"year"}
		for _, k := range keys {
			for _, c := range []string{"pop", "valley", "births", "starved", "killed", "old", "ill", "hunted", "other"} {
				cols = append(cols, k+"_"+c)
			}
		}
		cols = append(cols, "grass", "browse", "bugs", "pond", "carrion", "summer", "winter", "mast")
		for _, k := range fkeys {
			cols = append(cols, "fish_"+k+"_pop", "fish_"+k+"_valley", "fish_"+k+"_caught")
		}
		for _, k := range bkeys {
			cols = append(cols, "bird_"+k+"_pop", "bird_"+k+"_valley")
		}
		fmt.Fprintln(csv, strings.Join(cols, ","))
	}

	// running statistics, from year 10 on (after the founding settles)
	st := make([]stat, n)
	for i := range st {
		st[i].min = math.MaxInt
	}
	births, deaths := make([]int, n), make([]int, n)
	var foodMin, foodMax, foodSum float64
	foodMin = math.MaxFloat64
	prevValley := make([]int, n)
	fst := make([]stat, nf)
	for i := range fst {
		fst[i].min = math.MaxInt
	}
	prevFish := make([]int, nf)
	bst := make([]stat, nb)
	for i := range bst {
		bst[i].min = math.MaxInt
	}
	prevBird := make([]int, nb)
	landed := 0
	for y := 1; y <= *years; y++ {
		for d := 0; d < 40; d++ {
			ec.Step()
			if *fishing > 0 && y >= *fishFrom && (*fishTo == 0 || y < *fishTo) {
				for _, ri := range []int{0, 3, 6} {
					landed += ec.Angle(ri, *fishing, rng)
				}
			}
		}
		if len(ec.History) == 0 {
			continue
		}
		yr := ec.History[len(ec.History)-1]
		for si := 0; si < n; si++ {
			births[si] += yr.Births[si]
			deaths[si] += yr.Starved[si] + yr.Killed[si] + yr.Old[si] + yr.Ill[si] + yr.Hunted[si] + yr.Other[si]
			if yr.Valley[si] == 0 && prevValley[si] > 0 {
				st[si].valleyLost++
			}
			if yr.Valley[si] > 0 && prevValley[si] == 0 && y > 1 {
				st[si].valleyBack++
			}
			prevValley[si] = yr.Valley[si]
			if y >= 10 {
				st[si].add(yr.Pop[si])
			}
		}
		food := yr.Grass + yr.Browse
		foodSum += food
		foodMin, foodMax = math.Min(foodMin, food), math.Max(foodMax, food)
		if csv != nil {
			row := []string{fmt.Sprint(y)}
			for si := 0; si < n; si++ {
				row = append(row, fmt.Sprint(yr.Pop[si]), fmt.Sprint(yr.Valley[si]), fmt.Sprint(yr.Births[si]), fmt.Sprint(yr.Starved[si]),
					fmt.Sprint(yr.Killed[si]), fmt.Sprint(yr.Old[si]), fmt.Sprint(yr.Ill[si]), fmt.Sprint(yr.Hunted[si]), fmt.Sprint(yr.Other[si]))
			}
			row = append(row, fmt.Sprintf("%.0f", yr.Grass), fmt.Sprintf("%.0f", yr.Browse), fmt.Sprintf("%.0f", yr.Bugs), fmt.Sprintf("%.0f", yr.Pond), fmt.Sprintf("%.0f", yr.Carrion),
				fmt.Sprintf("%.2f", yr.Clim.Summer), fmt.Sprintf("%.2f", yr.Clim.Winter), fmt.Sprint(yr.Clim.Mast))
			for fi := 0; fi < nf && len(yr.FishPop) == nf; fi++ {
				row = append(row, fmt.Sprint(yr.FishPop[fi]), fmt.Sprint(yr.FishValley[fi]), fmt.Sprint(yr.FishCaught[fi]))
			}
			for bi := 0; bi < nb && len(yr.BirdPop) == nb; bi++ {
				row = append(row, fmt.Sprint(yr.BirdPop[bi]), fmt.Sprint(yr.BirdValley[bi]))
			}
			fmt.Fprintln(csv, strings.Join(row, ","))
		}
		for fi := 0; fi < nf && len(yr.FishPop) == nf; fi++ {
			v := yr.FishValley[fi]
			if v == 0 && prevFish[fi] > 0 {
				fst[fi].valleyLost++
			}
			if v > 0 && prevFish[fi] == 0 && y > 1 {
				fst[fi].valleyBack++
			}
			prevFish[fi] = v
			if y >= 10 {
				fst[fi].add(yr.FishPop[fi])
			}
		}
		for bi := 0; bi < nb && len(yr.BirdPop) == nb; bi++ {
			v := yr.BirdValley[bi]
			if v == 0 && prevBird[bi] > 0 {
				bst[bi].valleyLost++
			}
			if v > 0 && prevBird[bi] == 0 && y > 1 {
				bst[bi].valleyBack++
			}
			prevBird[bi] = v
			if y >= 10 {
				bst[bi].add(yr.BirdPop[bi])
			}
		}
		if y%*every == 0 {
			fmt.Printf("year %5d: %s\n            fish: %s\n           birds: %s\n", y, ec.CensusLine(), ec.FishCensusLine(), ec.BirdCensusLine())
			if *packs {
				fmt.Println("   packs:", ec.PackSummary())
			}
		}
		if *detail != "" {
			for si, k := range keys {
				if k == *detail || *detail == "all" {
					fmt.Printf("    %s fed %.2f\n", ec.YearLine(yr, si), ec.FedOf(si))
				}
			}
		}
	}
	fmt.Printf("\nsummary, seed %d, %d years (populations from year 10):\n", *seed, *years)
	fmt.Printf("%-9s %6s %6s %6s %6s %5s %7s %9s %9s %6s %6s %s\n", "species", "min", "mean", "max", "cv", "crash", "recover", "births", "deaths", "vLost", "vBack", "extinct")
	for si, k := range keys {
		s := &st[si]
		ext := "-"
		if d, ok := ec.Extinct[k]; ok {
			ext = fmt.Sprintf("day %d (year %d)", d, d/40)
		}
		fmt.Printf("%-9s %6d %6.0f %6d %6.2f %5d %7d %9d %9d %6d %6d %s\n", k, s.minOr0(), s.mean(), s.max, s.cv(), s.crashes, s.recoveries, births[si], deaths[si], s.valleyLost, s.valleyBack, ext)
	}
	fmt.Printf("food (grass+browse, yearly mean): min %.0f mean %.0f max %.0f\n", foodMin, foodSum/float64(*years), foodMax)
	fmt.Printf("\nfish (big enough to catch, all waters and the sea; vLost/vBack: the valley's reaches):\n")
	fmt.Printf("%-12s %7s %7s %7s %6s %5s %7s %6s %6s %s\n", "fish", "min", "mean", "max", "cv", "crash", "recover", "vLost", "vBack", "extinct")
	for fi, k := range fkeys {
		s := &fst[fi]
		ext := "-"
		if d, ok := ec.FishExtinct(fi); ok {
			ext = fmt.Sprintf("day %d (year %d)", d, d/40)
		}
		fmt.Printf("%-12s %7d %7.0f %7d %6.2f %5d %7d %6d %6d %s\n", k, s.minOr0(), s.mean(), s.max, s.cv(), s.crashes, s.recoveries, s.valleyLost, s.valleyBack, ext)
	}
	fmt.Printf("\nbirds (here and away at the year's end; vLost/vBack: the valley):\n")
	fmt.Printf("%-12s %7s %7s %7s %6s %5s %7s %6s %6s %s\n", "bird", "min", "mean", "max", "cv", "crash", "recover", "vLost", "vBack", "extinct")
	for bi, k := range bkeys {
		s := &bst[bi]
		ext := "-"
		if d, ok := ec.BirdExtinct(bi); ok {
			ext = fmt.Sprintf("day %d (year %d)", d, d/40)
		}
		fmt.Printf("%-12s %7d %7.0f %7d %6.2f %5d %7d %6d %6d %s\n", k, s.minOr0(), s.mean(), s.max, s.cv(), s.crashes, s.recoveries, s.valleyLost, s.valleyBack, ext)
	}
	if *fishing > 0 {
		fmt.Printf("landed by anglers: %d\n", landed)
	}
	fmt.Printf("extinct: %v  (%.1fs)\n", ec.Extinct, time.Since(t0).Seconds())
}

// stat: a population's run. A crash is a fall to under half its mean
// after being above it; a recovery is getting back to the mean after one.
type stat struct {
	n, min, max            int
	sum, sq                float64
	vals                   []int
	crashes, recoveries    int
	down                   bool
	valleyLost, valleyBack int
}

func (s *stat) add(v int) {
	s.n++
	s.sum += float64(v)
	s.sq += float64(v) * float64(v)
	if v < s.min {
		s.min = v
	}
	if v > s.max {
		s.max = v
	}
	if s.n > 5 {
		m := s.mean()
		if !s.down && float64(v) < m*0.5 {
			s.down = true
			s.crashes++
		} else if s.down && float64(v) >= m*0.9 {
			s.down = false
			s.recoveries++
		}
	}
}

func (s *stat) mean() float64 {
	if s.n == 0 {
		return 0
	}
	return s.sum / float64(s.n)
}

func (s *stat) cv() float64 {
	m := s.mean()
	if m == 0 {
		return 0
	}
	v := s.sq/float64(s.n) - m*m
	return math.Sqrt(math.Max(v, 0)) / m
}

func (s *stat) minOr0() int {
	if s.n == 0 {
		return 0
	}
	return s.min
}
