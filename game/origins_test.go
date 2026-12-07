package game

import (
	"strings"
	"testing"
)

// Where you came from (NO PREDETERMINED LIFE §21, §80): taken in as a
// baby, you don't know why until you ask someone who knows. A stranger
// doesn't; the priest who found you at the chapel door knows only that;
// your birth mother knows, and tells you.
func TestAskingWhereYouCameFrom(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	mum := w.actorByID(p.P.Parents[0])
	aldo := w.ByName["Brother Aldo"]
	if mum == nil || aldo == nil {
		t.Skip("no mother or priest")
	}
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	// given up at the chapel door as a baby
	w.giveUp(mum, p, aldo)
	if p.P.Guardian != aldo.ID || p.P.Origin != "given up" || !p.P.OriginAnon || p.P.KnowsOrigin {
		t.Fatal("not taken in by the priest, or already knowing")
	}
	if len(w.originOptions(aldo)) != 0 {
		t.Fatal("a baby asking where they came from")
	}
	p.P.BornAt = w.absMinute() - 9*DaysPerYear*1440*growScale(p)
	var stranger *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && !isChild(a) && a != mum && a != aldo && !w.knowsYourOrigin(a) {
			stranger = a
			break
		}
	}
	if stranger == nil {
		t.Fatal("nobody who doesn't know")
	}
	if len(w.originOptions(stranger)) != 1 {
		t.Fatal("no question to ask at nine")
	}
	if msg := w.AskOrigin(stranger); p.P.KnowsOrigin || !strings.Contains(msg, "couldn't tell you") {
		t.Fatalf("a stranger told you: %q", msg)
	}
	if msg := w.AskOrigin(aldo); !strings.Contains(msg, "chapel door") || strings.Contains(msg, mum.Name) {
		t.Fatalf("the priest knew more than he could: %q", msg)
	}
	p.P.KnowsOrigin = false
	if msg := w.AskOrigin(mum); !p.P.KnowsOrigin || !strings.Contains(msg, "I'm your mother") {
		t.Fatalf("your mother didn't tell you: %q", msg)
	}
}
