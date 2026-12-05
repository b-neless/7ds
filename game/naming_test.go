package game

import (
	"strings"
	"testing"
)

// A birth brings a naming at the chapel three days on: notice, crier and a
// letter for a friend of the family; on the day the family stand at the
// altar with Aldo, guests sit, and the player who comes is thanked.
func TestNamingDay(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	elsie, bram := w.ByName["Elsie Ironvale"], w.ByName["Bram Ironvale"]
	elsie.NPC.R(p.ID).Aff = 50
	posts := len(p.P.Post)
	baby := w.Birth(elsie, bram)
	if baby == nil {
		t.Fatal("no baby")
	}
	var c *Ceremony
	for _, x := range w.Ceremonies {
		if x.Kind == "naming" && x.isWho(baby.ID) {
			c = x
		}
	}
	if c == nil || c.Day != w.dayIndex()+namingDelay || !c.isWho(elsie.ID) || !c.isWho(bram.ID) {
		t.Fatalf("naming ceremony %+v", c)
	}
	if len(p.P.Post) != posts+1 || !strings.Contains(p.P.Post[len(p.P.Post)-1].Body, firstName(baby.Name)) {
		t.Fatal("no letter asking a friend of the family")
	}
	w.Clock += float64(namingDelay-1) * 1440
	if !strings.Contains(strings.Join(w.crierNews(), " "), "naming tomorrow") {
		t.Fatalf("crier: %v", w.crierNews())
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 1440 + 13*60
	at := map[string]bool{}
	ch := w.chapel()
	for w.Hour() < 14.3 {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "at a naming" && w.BuildingAt(a.Map, a.X, a.Y) == ch {
				at[a.Name] = true
			}
			if a == baby && a.CarriedBy != nil && w.BuildingAt(a.Map, a.X, a.Y) == ch {
				at[a.Name] = true // in a parent's arms at the naming
			}
		}
	}
	if !at["Elsie Ironvale"] || !at["Bram Ironvale"] || !at["Brother Aldo"] || !at[baby.Name] {
		t.Fatalf("at the naming: %v", at)
	}
	cx, cy := ch.Center()
	w.Teleport(p, ch.Map, cx, cy+TS)
	aff := elsie.NPC.R(p.ID).Aff
	runMinutes(w, 3)
	if !c.Told || elsie.NPC.R(p.ID).Aff <= aff {
		t.Fatal("coming to the naming went unnoticed")
	}
	if ceremonyLabel(c) != "the naming of "+firstName(baby.Name) {
		t.Fatalf("label %q", ceremonyLabel(c))
	}
}
