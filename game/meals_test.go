package game

import (
	"testing"
)

// A stew is hearty, a broth warming, a pie sweet, a fish supper fishy;
// a loaf is just a loaf; the feeling wears off after half a day.
func TestMeals(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if mealOf(IBread) != mealNone || mealOf(IApple) != mealNone {
		t.Fatal("bread and apples count as meals")
	}
	for id, k := range map[ItemID]mealKind{IStew: mealHearty, IBeanBroth: mealWarming, IPumpkinPie: mealSweet, IChowder: mealFishy} {
		if mealOf(id) != k {
			t.Fatalf("%s is %d", Items[id].Name, mealOf(id))
		}
	}
	// a hearty stew: stamina back faster
	p.Inv.Add(IStew, 1)
	g.UseItem(IStew)
	if w.meal(p) != mealHearty || w.mealStamina(p) <= 1 {
		t.Fatal("a stew didn't leave you hearty")
	}
	p.St = 0
	w.updatePlayerStats(p, 1)
	hearty := p.St
	p.P.Meal = nil
	p.St = 0
	w.updatePlayerStats(p, 1)
	if hearty <= p.St {
		t.Fatalf("hearty %.1f, plain %.1f", hearty, p.St)
	}
	// a pie: people like you better
	plain := w.attire(p).charm
	p.Inv.Add(IPumpkinPie, 1)
	g.UseItem(IPumpkinPie)
	if w.attire(p).charm <= plain {
		t.Fatal("a sweet temper didn't show")
	}
	// the latest meal replaces the last
	p.Inv.Add(IBeanBroth, 1)
	g.UseItem(IBeanBroth)
	if w.meal(p) != mealWarming || w.mealWarmth(p) <= 0 {
		t.Fatal("a broth didn't warm you")
	}
	if w.mealLine(p) == "" {
		t.Fatal("nothing on the character sheet")
	}
	// and it wears off
	w.Clock += mealHours*60 + 1
	if w.meal(p) != mealNone || p.P.Meal != nil {
		t.Fatal("still well fed half a day later")
	}
}

// Warm food keeps the cold out on a winter's day.
func TestWarmingMealInTheCold(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Clock += float64(3*DaysPerSeason) * 1440
	x, y := tileCenter(40, 40)
	w.Teleport(p, w.Over, x, y)
	w.Survival = 2
	p.P.Needs.Warmth = 100
	w.updateWarmth(p, 60)
	cold := 100 - p.P.Needs.Warmth
	p.P.Needs.Warmth = 100
	p.Inv.Add(IBeanBroth, 1)
	g.UseItem(IBeanBroth)
	w.updateWarmth(p, 60)
	if fed := 100 - p.P.Needs.Warmth; fed >= cold {
		t.Fatalf("broth made no difference: %.1f vs %.1f", fed, cold)
	}
}
