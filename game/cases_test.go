package game

import (
	"strings"
	"testing"
)

func caseOpt(g *Game, npc *Actor, prefix string) func() string {
	for _, o := range g.caseOptions(npc) {
		if strings.HasPrefix(o.label, prefix) {
			return o.fn
		}
	}
	return nil
}

func TestNPCTheftInvestigation(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	bakery := w.BuildingByKind(BBakery)
	for id := range bakery.Stock {
		if Items[id].Cat == CatFood {
			bakery.Stock[id] = 0
		}
	}
	bakery.Stock[IBread] = 10
	var thief, warden *Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Role == RoleChild {
			continue
		}
		if n.Role == RoleWarden && warden == nil {
			warden = a
		}
		if thief == nil && n.Role != RoleWarden && a != bakery.Owner && n.Work != bakery && n.Home != bakery && n.Home != nil {
			thief = a
		}
	}
	thief.Coins = 0
	before := thief.Inv.Count(IBread)
	cs := w.PettyTheft(thief, bakery)
	if cs == nil || bakery.Stock[IBread] >= 10 || thief.Inv.Count(IBread) <= before {
		t.Fatal("the theft didn't really happen")
	}
	if len(cs.Clues) < 3 {
		t.Fatalf("only %d clues", len(cs.Clues))
	}
	for _, cl := range cs.Clues {
		ok := false
		for _, id := range cl.Matches {
			if id == thief.ID {
				ok = true
			}
		}
		if !ok {
			t.Fatalf("a clue doesn't fit the real thief: %q", cl.Text)
		}
	}
	// a Warden hands the player the case
	take := caseOpt(g, warden, "Any cases")
	if take == nil {
		t.Fatal("no case on offer from the Warden")
	}
	take()
	if !cs.PlayerOn || w.activeCase() != cs {
		t.Fatal("taking the case didn't stick")
	}
	// ask the victim and everyone who knows something
	victim := w.actorByID(cs.Victim)
	if reply := w.AskAboutCase(cs, victim); !strings.Contains(reply, "footprints") {
		t.Fatalf("the victim should describe the traces: %q", reply)
	}
	for _, cl := range cs.Clues {
		if h := w.actorByID(cl.Holder); h != nil && h.NPC != nil {
			h.NPC.R(p.ID).Aff = 30
			w.AskAboutCase(cs, h)
		}
	}
	sus := w.caseSuspects(cs, false)
	in := false
	for _, a := range sus {
		if a == thief {
			in = true
		}
		if a == p {
			t.Fatal("the player shouldn't suspect themselves")
		}
	}
	if !in {
		t.Fatal("the thief dropped out of the suspects")
	}
	// a wrong accusation costs goodwill
	var innocent *Actor
	for _, a := range w.suspects() {
		if a.NPC != nil && a != thief && a.ID != cs.Victim && a.NPC.Role != RoleWarden {
			innocent = a
			break
		}
	}
	aff := innocent.NPC.R(p.ID).Aff
	w.Accuse(cs, innocent)
	if innocent.NPC.R(p.ID).Aff >= aff || cs.State != CaseOpen {
		t.Fatal("a wrong accusation should offend and leave the case open")
	}
	// the right one, through the conversation's confirm step
	accuse := caseOpt(g, thief, "Accuse")
	if accuse == nil {
		t.Fatal("no accuse option with clues in hand")
	}
	accuse()
	yes := caseOpt(g, thief, "Yes")
	if yes == nil {
		t.Fatal("accusing should ask to confirm")
	}
	coins, stock := p.Coins, bakery.Stock[IBread]
	yes()
	if cs.State != CaseSolved || p.Coins <= coins || bakery.Stock[IBread] <= stock {
		t.Fatalf("naming the thief should solve the case, pay and return the bread (state %d)", cs.State)
	}
	// cases are saved
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if len(g.W.Cases) == 0 || g.W.Cases[0].State != CaseSolved || len(g.W.Cases[0].Clues) != len(cs.Clues) {
		t.Fatal("the case didn't survive a save")
	}
}

func TestUnseenPlayerTheftIsInvestigated(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	mine := w.Maps["mine"]
	x, y := tileCenter(8, 4)
	w.Teleport(p, mine, x, y)
	n := len(w.Cases)
	w.CrimeEvent(p, CrimeTheft, nil, w.ByName["Marta Hollis"])
	if len(w.Cases) != n+1 {
		t.Fatal("an unseen theft should open a case")
	}
	cs := w.Cases[len(w.Cases)-1]
	if cs.Culprit != p.ID || w.Crime.Level != 0 {
		t.Fatal("nobody saw it: no notoriety yet, but a case against the player")
	}
	for _, cl := range cs.Clues {
		ok := false
		for _, id := range cl.Matches {
			ok = ok || id == p.ID
		}
		if !ok {
			t.Fatalf("clue doesn't fit the player: %q", cl.Text)
		}
	}
	for d := 0; d < 9 && cs.State == CaseOpen; d++ {
		w.Clock += 1440
		w.casesDay()
	}
	sus := w.caseSuspects(cs, true)
	if len(sus) == 1 && sus[0] == p {
		if cs.State != CaseSolved || w.Crime.Level <= 0 {
			t.Fatal("evidence pointing only at the player should bring the Wardens")
		}
	} else if cs.State != CaseCold {
		t.Fatalf("with %d suspects the case should go cold (state %d)", len(sus), cs.State)
	}
}
