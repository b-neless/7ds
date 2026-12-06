package game

import (
	"math"
	"testing"
)

// LIFE §198: the realm's economy over years. Every day, every market's
// goods change by exactly what its land and workshops made, what its people
// used, what merchants carried away and what arrived: nothing appears from
// nowhere. Over the years there is production, trade, want, and towns
// adapting to it (workshops set up where a thing stays dear).
func TestRegionalEconomyOverYears(t *testing.T) {
	w := GenerateWorld(21)
	if w.Realm == nil {
		t.Skip("no realm")
	}
	ec := w.econ()
	r := w.Realm
	makers0 := 0
	for _, m := range ec.Markets {
		for _, n := range m.Makers {
			makers0 += n
		}
	}
	produced, arrived, dearDays, runsDone := 0.0, 0.0, 0, 0
	for day := 0; day < 8*DaysPerYear; day++ {
		before := map[string]map[string]float64{}
		made := map[string]map[string]float64{}
		used := map[string]map[string]float64{}
		for _, s := range r.Settlements {
			m := ec.Markets[s.Name]
			if m == nil || s.Abandoned {
				continue
			}
			before[s.Name], made[s.Name], used[s.Name] = map[string]float64{}, map[string]float64{}, map[string]float64{}
			for _, g := range tradeGoods {
				before[s.Name][g] = m.Stock[g]
				made[s.Name][g] = w.makes(s, g)
				used[s.Name][g] = w.need(s, g)
			}
		}
		runs := map[int]*TradeRun{}
		for _, run := range ec.Runs {
			cp := *run
			runs[run.ID] = &cp
		}
		next := ec.NextRun
		w.econDay(day, w.realmRand(day*29+5))
		// what went out and what came in today
		out := map[string]map[string]float64{}
		add := func(mp map[string]map[string]float64, town, g string, q float64) {
			if mp[town] == nil {
				mp[town] = map[string]float64{}
			}
			mp[town][g] += q
		}
		in := map[string]map[string]float64{}
		for _, run := range ec.Runs {
			if run.ID > next {
				add(out, run.From, run.Good, run.Qty)
			}
			if old := runs[run.ID]; (old == nil || !old.Done) && run.Done {
				runsDone++
				if run.Fate == "sold" {
					add(in, run.To, run.Good, run.Qty)
				}
			}
		}
		for town, goods := range before {
			m := ec.Markets[town]
			for _, g := range tradeGoods {
				base := math.Max(0, goods[g]+made[town][g]-used[town][g])
				diff := m.Stock[g] - (base - out[town][g] + in[town][g])
				if diff > 1e-6 {
					t.Fatalf("day %d: %.3f %s appeared in %s from nowhere", day, diff, g, town)
				}
				if diff < -1e-6 {
					t.Fatalf("day %d: %s's %s went down %.3f more than its use and its traders", day, town, g, -diff)
				}
				arrived += in[town][g]
				produced += made[town][g]
				if m.Dear[g] > 0 {
					dearDays++
				}
			}
		}
	}
	makers := 0
	for _, m := range ec.Markets {
		for _, n := range m.Makers {
			makers += n
		}
	}
	t.Logf("eight years: %.0f goods made, %d trade runs ended, %.0f goods arrived by trade, %d market-days of dear goods, %d workshops set up (from %d)", produced, runsDone, arrived, dearDays, makers-makers0, makers0)
	if produced == 0 || runsDone == 0 || arrived == 0 {
		t.Fatal("no production or no trade in eight years")
	}
	if dearDays == 0 {
		t.Fatal("eight years without anything ever dear")
	}
	if makers <= makers0 {
		t.Fatal("no town ever set up to make what it lacked")
	}
}
