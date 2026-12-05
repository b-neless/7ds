package game

import (
	"strings"
	"testing"
)

// Half past nine on a market morning: someone rings a handbell by the well
// and cries the news, market first; you hear it if you're near. Restday
// has no crier.
func TestTownCrier(t *testing.T) {
	w := newTestWorld(t)
	w.Clock = float64(int(w.Clock/1440)+1)*1440 + 9*60
	for w.WeekDay() != marketWeekDay || w.FestivalToday() >= 0 {
		w.Clock += 1440
	}
	news := w.crierNews()
	if len(news) == 0 {
		t.Fatal("nothing to cry")
	}
	hasMarket, hasWeather := false, false
	for _, n := range news {
		hasMarket = hasMarket || strings.Contains(n, "Market day")
		hasWeather = hasWeather || strings.Contains(n, "Tomorrow's weather")
	}
	if !hasMarket || !hasWeather {
		t.Fatalf("market-day news: %q", news)
	}
	x, y := tileCenter(crierSpot[0], crierSpot[1]+2)
	w.Teleport(w.Player, w.Over, x, y)
	bells := 0
	w.Sfx = func(name string, x, y float64, m *Map, vol float32) {
		if name == "handbell" {
			bells++
		}
	}
	crier := ""
	w.Messages = nil
	var heard []string
	for i := 0; i < 70; i++ {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "crying the news" {
				crier = a.Name
			}
		}
		for _, m := range w.Messages {
			if strings.Contains(m.Text, " cries: ") && (len(heard) == 0 || heard[len(heard)-1] != m.Text) {
				heard = append(heard, m.Text)
			}
		}
	}
	if crier == "" || bells == 0 {
		t.Fatalf("no crier (%q) or bell (%d)", crier, bells)
	}
	all := strings.Join(heard, " | ")
	if !strings.Contains(all, "Oyez") || !strings.Contains(all, "Market day") {
		t.Fatalf("heard: %s", all)
	}
	// Restday: quiet
	for w.WeekDay() != 6 {
		runMinutes(w, 60)
	}
	for w.Hour() < 9 {
		runMinutes(w, 30)
	}
	bells = 0
	runMinutes(w, 120)
	if bells > 0 {
		t.Fatal("a crier on Restday")
	}
}

func TestPluralNames(t *testing.T) {
	for in, want := range map[string]string{"iron ingot": "iron ingots", "firewood": "firewood", "bread loaf": "bread loaves",
		"river trout": "river trout", "berry pie": "berry pies", "egg": "eggs", "lockpick": "lockpicks", "honey jar": "honey jars",
		"linen bandage": "linen bandages", "torch": "torches", "strawberry": "strawberries"} {
		if got := pluralName(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

// The news names a wedding tomorrow, birthdays, the works' wants.
func TestCrierNews(t *testing.T) {
	w := newTestWorld(t)
	w.Ceremonies = append(w.Ceremonies, &Ceremony{Kind: "wedding", Day: w.dayIndex() + 1, Hour: 12, Names: "Tam and Pip"})
	news := strings.Join(w.crierNews(), " ")
	if !strings.Contains(news, "A wedding tomorrow at 12 o'clock at the chapel: Tam and Pip") {
		t.Fatalf("no wedding: %s", news)
	}
	if wk := w.currentWork(); wk != nil && !strings.Contains(news, "still wants") {
		t.Fatalf("no word of the works: %s", news)
	}
	if len(w.crierNews()) > crierItems {
		t.Fatal("too much news")
	}
}
