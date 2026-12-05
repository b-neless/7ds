// Command ecosim runs Everwoven's animal ecosystem on its own for many
// years, with no player, and reports how the populations went.
package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/b-neless/7ds/game"
)

func main() {
	seed := flag.Uint64("seed", 777, "world seed")
	years := flag.Int("years", 100, "years to run")
	every := flag.Int("every", 10, "print a census every N years")
	packs := flag.Bool("packs", false, "show the wolf packs")
	burn := flag.Int("burn", 4, "years the country runs before the start")
	detail := flag.String("detail", "", "species to print yearly births and deaths for")
	flag.Parse()
	t0 := time.Now()
	ec := game.NewEcosystem(*seed, *burn)
	fmt.Printf("seed %d: start: %s\n", *seed, ec.CensusLine())
	for y := 1; y <= *years; y++ {
		for d := 0; d < 40; d++ {
			ec.Step()
		}
		if y%*every == 0 {
			fmt.Printf("year %5d: %s\n", y, ec.CensusLine())
			if *packs {
				fmt.Println("   packs:", ec.PackSummary())
			}
		}
		if *detail != "" && len(ec.History) > 0 {
			for si, k := range game.SpeciesKeys() {
				if k == *detail || *detail == "all" {
					fmt.Printf("    %s fed %.2f\n", ec.YearLine(ec.History[len(ec.History)-1], si), ec.FedOf(si))
				}
			}
		}
	}
	fmt.Printf("extinct: %v  (%.1fs)\n", ec.Extinct, time.Since(t0).Seconds())
}
