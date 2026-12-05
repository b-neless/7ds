package game

import (
	"strings"
	"testing"
)

func TestAleAndDrunkenness(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	pd := p.P
	p.Inv.Add(IAle, 10)

	g.UseItem(IAle)
	g.UseItem(IAle)
	if pd.drinkStatus() != "merry" || pd.DrinkDamage() != 1 {
		t.Fatalf("two mugs should leave you merry, not %q", pd.drinkStatus())
	}
	g.UseItem(IAle)
	if pd.drinkStatus() != "drunk" || pd.DrinkDamage() >= 1 {
		t.Fatalf("three mugs: %q", pd.drinkStatus())
	}
	// a drunk's feet wander
	moved := false
	for i := 0; i < 20; i++ {
		mx, my := veer(pd, float64(i)*0.37, 1, 0)
		if my > 0.1 || my < -0.1 {
			moved = true
		}
		if d := mx*mx + my*my; d < 0.99 || d > 1.01 {
			t.Fatal("veering shouldn't change speed")
		}
	}
	if !moved {
		t.Fatal("a drunk walks a straight line")
	}
	// the camera sways, unless screen shake is off
	g.Time = 1.3
	if dx, dy := g.drunkSway(); dx == 0 && dy == 0 {
		t.Fatal("no sway when drunk")
	}
	g.Set.Shake = 0
	if dx, dy := g.drunkSway(); dx != 0 || dy != 0 {
		t.Fatal("sway ignores the screen shake setting")
	}
	g.Set.Shake = 1

	// sobering up brings a hangover, which water eases
	for i := 0; i < 12*60 && pd.Hangover == 0; i++ {
		w.updateDrink(p, 1)
	}
	if pd.Drink > 0.6 || pd.Hangover <= 0 || pd.drinkStatus() != "hungover" {
		t.Fatalf("no hangover after sobering (drink %.2f, hangover %.0f)", pd.Drink, pd.Hangover)
	}
	if pd.DrinkSpeed() >= 1 {
		t.Fatal("a hangover should slow you")
	}
	h := pd.Hangover
	p.Inv.Add(IWater, 1)
	g.UseItem(IWater)
	if pd.Hangover >= h-100 {
		t.Fatal("water didn't help the hangover")
	}
	pd.Hangover = 0

	// one too many: you wake in the morning at the Kettle
	p.Coins = 60
	for i := 0; i < 6 && g.skipTo == 0; i++ {
		g.UseItem(IAle)
	}
	if g.skipTo == 0 {
		t.Fatalf("six mugs and still standing (%.1f)", pd.Drink)
	}
	w.Clock = g.skipTo
	g.skipDone()
	if h := w.Hour(); h < 6.9 || h > 7.1 {
		t.Fatalf("woke at %.2f", h)
	}
	if b := w.BuildingAt(p.Map, p.X, p.Y); b == nil || b.Kind != BTavern {
		t.Fatal("didn't wake at the Kettle")
	}
	if p.Coins >= 60 || pd.Drink != 0 || pd.Hangover <= 0 {
		t.Fatalf("after the blackout: %d coins, drink %.1f, hangover %.0f", p.Coins, pd.Drink, pd.Hangover)
	}
	if top := g.UI.top(); top == nil {
		t.Fatal("nobody tells you what happened")
	}

	// villagers drink, walk home crooked and sober up
	wen := w.ByName["Wen"]
	if wen == nil {
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Role == RoleFisher {
				wen = a
			}
		}
	}
	wen.Seat, wen.Sleeping, wen.KO = nil, false, false
	w.npcDrinks(wen)
	w.npcDrinks(wen)
	if wen.NPC.Tipsy < 2 {
		t.Fatalf("tipsy %.1f after two mugs", wen.NPC.Tipsy)
	}
	swayed := false
	for i := 0; i < 30; i++ {
		if actorSway(wen, float64(i)*0.2) != 0 {
			swayed = true
		}
	}
	if !swayed {
		t.Fatal("a tipsy villager walks straight")
	}
	for i := 0; i < 10*60; i++ {
		w.npcSober(wen, 1)
	}
	if wen.NPC.Tipsy != 0 {
		t.Fatal("villagers never sober up")
	}
	// and they notice when you've had a few
	pd.Drink = 3
	said := false
	for i := 0; i < 10; i++ {
		if s := w.drunkChat(wen); s != "" && !strings.HasPrefix(s, " ") {
			said = true
		}
	}
	if !said {
		t.Fatal("nobody remarks on a drunk")
	}
}
