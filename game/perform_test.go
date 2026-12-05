package game

import "testing"

func TestPlayTheLute(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	tv := w.BuildingByKind(BTavern)
	stage := w.objIn(tv, OStage)
	if stage == nil {
		t.Fatal("no stage at the inn")
	}
	if w.stageAction(p, stage) != "" {
		t.Fatal("no lute, no performance")
	}
	p.Inv.Add(ILute, 1)
	stage.Spots[0].Res = nil
	if w.stageAction(p, stage) != "Play the lute" {
		t.Fatalf("with a lute and a free stage: %q", w.stageAction(p, stage))
	}
	// fill the room with listeners who have coin
	cx, cy := tv.Center()
	n := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role != RoleChild && n < 5 {
			w.Teleport(a, tv.Map, cx+float64(n*10-20), cy+10)
			a.Sleeping = false
			a.Coins = 30
			n++
		}
	}
	coins := p.Coins
	m := &PerformMenu{Stage: stage}
	for i := 0; i < performNotes; i++ {
		m.strike(w, 0.5) // every note dead centre
	}
	if !m.done || m.score < 0.99 || p.Coins <= coins {
		t.Fatalf("a perfect tune to a full room should earn tips (score %.2f, coins %d -> %d)", m.score, coins, p.Coins)
	}
	if w.stageAction(p, stage) == "Play the lute" {
		t.Fatal("once an evening")
	}
	// a bad tune earns nothing
	p.P.PlayedDay = 0
	coins = p.Coins
	m = &PerformMenu{Stage: stage}
	for i := 0; i < performNotes; i++ {
		m.strike(w, 0.02)
	}
	if p.Coins != coins {
		t.Fatal("a rough tune shouldn't be tipped")
	}
	// Lark on stage: no room for you
	lark := w.ByName["Lark"]
	p.P.PlayedDay = 0
	w.Teleport(lark, tv.Map, stage.X, stage.Y)
	stage.Spots[0].Res = lark
	if w.stageAction(p, stage) != "" {
		t.Fatal("the stage is taken")
	}
}
