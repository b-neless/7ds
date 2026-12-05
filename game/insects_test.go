package game

import (
	"strings"
	"testing"
)

func TestInsects(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	countKinds := func() map[BugKind]int {
		n := map[BugKind]int{}
		for _, a := range w.Actors {
			if a.Bug != nil && !a.Removed {
				n[a.Bug.Kind]++
			}
		}
		return n
	}
	// a summer morning
	day := w.dayIndex()
	for (day/DaysPerSeason)%4 != 1 {
		day++
	}
	w.Clock = float64(day-w.DayOffset)*1440 + 10*60
	w.Weather.Rain = 0
	w.bugsAbout()
	n := countKinds()
	if n[BugCabbageWhite] == 0 || n[BugDamselfly] == 0 || n[BugBumblebee] == 0 {
		t.Fatalf("a summer morning without butterflies, damselflies or bees: %v", n)
	}
	if n[BugMoth] != 0 || n[BugGlowWorm] != 0 {
		t.Fatal("night insects out in the morning")
	}
	// that night, the day insects have gone and the night ones are out
	w.Clock += 12 * 60
	w.bugsAbout()
	n = countKinds()
	if n[BugCabbageWhite] != 0 || n[BugGlowWorm] == 0 || n[BugMoth] == 0 {
		t.Fatalf("summer night: %v", n)
	}
	// rain sends the fliers to roost
	w.Weather.Rain = 0.8
	w.bugsAbout()
	if countKinds()[BugMoth] != 0 {
		t.Fatal("moths out in the rain")
	}
	w.Weather.Rain = 0

	// make a net and catch a ladybird
	var net Recipe
	for _, r := range Recipes {
		if r.Out == IBugNet {
			net = r
		}
	}
	if net.Station != StBench {
		t.Fatal("no bug net at the workbench")
	}
	p.Inv.Add(IBugNet, 1)
	x, y := tileCenter(50, 50)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirRight
	caught := false
	for i := 0; i < 10 && !caught; i++ {
		lb := w.SpawnBug(w.Over, x+20, y-4, BugLadybird)
		g.UseItem(IBugNet)
		caught = lb.Removed && p.Inv.Count(IBugLadybird) > 0
		lb.Removed = true
	}
	if !caught {
		t.Fatal("ten swings and no ladybird")
	}
	if p.P.Caught[IBugLadybird] == 0 || !strings.Contains(strings.Join(logRows(p), "|"), "Ladybird") {
		t.Fatal("the catch isn't in the log")
	}
	// insects shrug off a sword
	moth := w.SpawnBug(w.Over, x+20, y, BugMoth)
	w.Damage(p, moth, 50, 1, 0, 0, false)
	if moth.HP != moth.MaxHP || moth.Removed {
		t.Fatal("swords kill moths")
	}
	moth.Removed = true

	// Mira buys them, paying extra for the first of a kind
	mira := w.ByName["Mira Venn"]
	mira.Sleeping = false
	opt := false
	for _, o := range g.talkOptions(mira) {
		opt = opt || o.label == "Sell insects to the Archive"
	}
	if !opt {
		t.Fatal("Mira doesn't offer to buy insects")
	}
	coins := p.Coins
	have := p.Inv.Count(IBugLadybird)
	msg := w.SellInsects(mira)
	first := p.Coins - coins
	if have == 0 || p.Inv.Count(IBugLadybird) != 0 || first <= Items[IBugLadybird].Price*have || !strings.Contains(msg, "didn't have") {
		t.Fatalf("selling: %q (+%d)", msg, first)
	}
	p.Inv.Add(IBugLadybird, 1)
	coins = p.Coins
	w.SellInsects(mira)
	if p.Coins-coins != Items[IBugLadybird].Price {
		t.Fatal("the second ladybird still earns the first-of-a-kind bonus")
	}
}
