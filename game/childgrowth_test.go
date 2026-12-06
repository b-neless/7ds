package game

import "testing"

// LIFE §195: a child's body grows year by year (little, middling, nearly
// grown) and then they come of age; the drawn figure really is taller.
func TestChildrenGrowYearByYear(t *testing.T) {
	w := newTestWorld(t)
	var kid *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleChild && !a.NPC.Dead {
			kid = a
			break
		}
	}
	if kid == nil {
		t.Skip("no child")
	}
	adult := adultAge(raceOf(kid))
	heights := []int{}
	for _, years := range []float64{adult * 0.2, adult * 0.55, adult * 0.9} {
		kid.NPC.Born = w.dayIndex() - int(years*DaysPerYear) - 1
		w.lifeDay()
		if !kid.Sheet.Look.Child {
			t.Fatalf("grown up at %.0f", years)
		}
		heights = append(heights, figureHeight(kid.Sheet))
	}
	if kid.Sheet.Look.Grow != 3 || !(heights[0] < heights[1] && heights[1] < heights[2]) {
		t.Fatalf("a child doesn't grow: stage %d, heights %v", kid.Sheet.Look.Grow, heights)
	}
	kid.NPC.Born = w.dayIndex() - int(adult*DaysPerYear) - 2
	w.lifeDay()
	if kid.Sheet.Look.Child || figureHeight(kid.Sheet) <= heights[2] || kid.NPC.Role == RoleChild {
		t.Fatalf("didn't come of age: child %v, role %v", kid.Sheet.Look.Child, kid.NPC.Role)
	}
	t.Logf("figure heights through childhood %v, grown %d", heights, figureHeight(kid.Sheet))
	// the player as a child grows too
	g := childGame(t, StartYouth)
	pd := g.W.Player.P
	pd.Age = adultAge(pd.Look.Race) * 0.2
	g.W.lifeDay()
	small := figureHeight(g.W.Player.Sheet)
	pd.Age = adultAge(pd.Look.Race) * 0.9
	g.W.lifeDay()
	if pd.Look.Grow != 3 || figureHeight(g.W.Player.Sheet) <= small {
		t.Fatalf("you didn't grow: stage %d", pd.Look.Grow)
	}
}

// figureHeight: the drawn figure's height in art pixels, standing.
func figureHeight(s *Sheet) int {
	img := s.Frame(AnIdle, 0, 0, HNone)
	top, bot := -1, -1
	for y := 0; y < img.H; y++ {
		for x := 0; x < img.W; x++ {
			if img.At(x, y)>>24 != 0 {
				if top < 0 {
					top = y
				}
				bot = y
				break
			}
		}
	}
	return bot - top + 1
}
