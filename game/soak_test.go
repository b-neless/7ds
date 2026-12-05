package game

import (
	"math"
	"testing"
)

// A day and a half of a player living in the village, with every new system in
// play at once: a house with a post box and a stove, a horse, snares and a
// hive, a garden, a treasure hunt. Nothing may panic, wander off the map or
// pile up without bound.
func TestVillageLifeSoak(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Coins = cottagePrice + horsePrice + 200
	w.BuyCottage(w.ByName["Oswin Pell"])
	w.BuyHorse(w.ByName["Gil Barrow"])
	p.Inv.Add(ITreasureMap, 1)
	w.ReadTreasureMap(p)
	// the newer life: a goat and hens, a stall on the square with goods
	// out, a scarecrow; the player minds the stall all day
	p.Coins += 200
	w.BuyGoat(p)
	w.BuyHen(p)
	w.ensureCommonStall()
	w.Clock = float64(w.Day()-1)*1440 + 9*60
	w.RentStall(p)
	for _, id := range []ItemID{IApple, IPie, IFish, IHoney} {
		p.Inv.Add(id, 6)
		w.SetOut(p, id, 6)
	}
	w.StepBehind(p)
	for _, a := range w.Actors {
		if a.NPC != nil {
			a.NPC.R(p.ID).Aff, a.NPC.R(p.ID).Fam = 55, 40
		}
	}
	start := w.dayIndex()
	for w.dayIndex() < start+1 || w.Hour() < 12 {
		w.Step(tick)
		if w.Tick%3600 == 0 && w.stallLet() && w.Hour() < 18 {
			w.StepBehind(p)
		}
		if w.Tick%600 == 0 {
			for _, a := range w.Actors {
				if a.Removed {
					continue
				}
				if math.IsNaN(a.X) || math.IsNaN(a.Y) || a.X < -TS || a.Y < -TS || a.X > float64((a.Map.W+1)*TS) || a.Y > float64((a.Map.H+1)*TS) {
					t.Fatalf("%s is off the map at %.0f,%.0f", a.Name, a.X, a.Y)
				}
			}
		}
	}
	bugs := 0
	for _, a := range w.Actors {
		if a.Bug != nil && !a.Removed {
			bugs++
		}
	}
	if bugs > 40 || len(w.Snowballs) > 50 || len(w.Ceremonies) > 20 || len(p.P.Post) > maxPost+5 {
		t.Fatalf("things piled up: %d bugs, %d snowballs, %d ceremonies, %d letters", bugs, len(w.Snowballs), len(w.Ceremonies), len(p.P.Post))
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
}
