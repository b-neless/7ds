package game

import (
	"strings"
	"testing"
)

// SIN acceptance: commands change real state, persist through save and
// load, validate their input, and can be undone.

func sin(t *testing.T, g *Game, cmd string) string {
	t.Helper()
	out, err := g.SinExec(cmd)
	if err != nil {
		t.Fatalf("%s: %v", cmd, err)
	}
	return out
}

func TestSinCommandsChangeTheRealWorld(t *testing.T) {
	g := newTestGame(t)
	g.Sin = &SinUI{}
	w := g.W
	p := w.Player
	sin(t, g, "/godmode on")
	hp := p.HP
	wolf := w.SpawnWolf(p.Map, p.X+30, p.Y, false, false, false)
	w.Damage(wolf, p, 50, 1, 0, 0, false)
	if p.HP < hp {
		t.Fatal("god mode should block damage")
	}
	sin(t, g, "/give gold 100000")
	if p.Coins < 100000 {
		t.Fatal("gold not given")
	}
	sin(t, g, "/give iron helm")
	sin(t, g, "/player race fairy")
	if p.P.Race != Sylph || p.Sheet.Look.Race != Sylph {
		t.Fatal("race change did not change the sprite")
	}
	sin(t, g, "/npc rename \"Marta Hollis\" Marta Goldvoice")
	m := w.ByName["Marta Goldvoice"]
	if m == nil {
		t.Fatal("rename failed")
	}
	sin(t, g, "/npc set-job Lark blacksmith")
	if w.ByName["Lark"].NPC.Role != RoleSmith {
		t.Fatal("job not changed")
	}
	sin(t, g, "/npc set-relationship Lark \"Pip Hollis\" best-friend")
	if w.ByName["Lark"].NPC.R(w.ByName["Pip Hollis"].ID).Aff < 80 {
		t.Fatal("relationship not set")
	}
	sin(t, g, "/npc remember Tobin player rescued 1 you pulled me from the river")
	if w.ByName["Tobin Reed"].NPC.RecallAbout(p.ID, MemRescued) == nil {
		t.Fatal("memory implant failed")
	}
	sin(t, g, "/npc imprison Oswin 4")
	if !w.ByName["Oswin Pell"].NPC.Jailed {
		t.Fatal("imprison failed")
	}
	sin(t, g, "/npc spawn stoneborn 3 farmer")
	sin(t, g, "/history add 812 The river Wend changed course in a single night.")
	sin(t, g, "/npc fate Gil ruler 2")
	sin(t, g, "/weather blizzard")
	if !w.Weather.ForceSnow {
		t.Fatal("blizzard should force snow")
	}
	// bad input is refused with a helpful message
	if _, err := g.SinExec("/npc kill Nobody-At-All"); err == nil || !strings.Contains(err.Error(), "nobody") {
		t.Fatalf("expected a 'nobody called' error, got %v", err)
	}
	if _, err := g.SinExec("/frobnicate"); err == nil {
		t.Fatal("unknown command should fail")
	}
	// everything persists
	if err := g.Save(2); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(2); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if !w.Admin.On(CheatGod) || w.Player.Coins < 100000 || w.Player.P.Race != Sylph {
		t.Fatal("admin changes lost on reload")
	}
	if w.ByName["Marta Goldvoice"] == nil || !w.ByName["Oswin Pell"].NPC.Jailed {
		t.Fatal("NPC edits lost on reload")
	}
	stone := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Extra && raceOf(a) == Stoneborn {
			stone++
		}
	}
	if stone < 3 {
		t.Fatalf("spawned people lost on reload (%d)", stone)
	}
	found := false
	for _, h := range w.History {
		if strings.Contains(h.Text, "changed course") {
			found = true
		}
	}
	if !found {
		t.Fatal("history edit lost on reload")
	}
}

func TestSinUndoAndRedo(t *testing.T) {
	g := newTestGame(t)
	g.Sin = &SinUI{}
	before := g.W.Player.Coins
	sin(t, g, "/player money 777")
	if g.W.Player.Coins != 777 {
		t.Fatal("money not set")
	}
	sin(t, g, "/undo")
	if g.W.Player.Coins != before {
		t.Fatalf("undo failed: %d", g.W.Player.Coins)
	}
	sin(t, g, "/redo")
	if g.W.Player.Coins != 777 {
		t.Fatal("redo failed")
	}
	// killing someone can be undone
	sin(t, g, "/npc kill Wen")
	if !g.W.ByName["Wen Lo"].NPC.Dead {
		t.Fatal("kill failed")
	}
	sin(t, g, "/undo")
	if g.W.ByName["Wen Lo"].NPC.Dead {
		t.Fatal("undo did not bring Wen back")
	}
}

func TestSinRewindAndRealities(t *testing.T) {
	g := newTestGame(t)
	g.Sin = &SinUI{}
	g.timelineInTests = true
	g.keepTimeline()
	start := g.W.Clock
	runMinutes(g.W, 130)
	g.keepTimeline()
	sin(t, g, "/rewind 2 hours")
	if g.W.Clock > start+5 {
		t.Fatalf("rewind did not go back: %.0f vs %.0f", g.W.Clock, start)
	}
	sin(t, g, "/reality new test-branch")
	sin(t, g, "/player money 5")
	sin(t, g, "/reality save")
	sin(t, g, "/backup main")
	if out := sin(t, g, "/reality list"); !strings.Contains(out, "test-branch") {
		t.Fatal("reality not listed")
	}
}

func TestSinPossessionAndLifeViewer(t *testing.T) {
	g := newTestGame(t)
	g.Sin = &SinUI{}
	sin(t, g, "/npc possess Bea")
	if g.W.Possessed == nil || g.W.Possessed.Name != "Bea Ironvale" {
		t.Fatal("possession failed")
	}
	x := g.W.Possessed.X
	g.In.SetAction(0, true) // hold "up"
	for i := 0; i < 30; i++ {
		g.updatePossessed(tick)
	}
	_ = x
	sin(t, g, "/release-body")
	if g.W.Possessed != nil {
		t.Fatal("release failed")
	}
	out := sin(t, g, "/npc life Bram")
	if !strings.Contains(out, "THE LIFE OF") {
		t.Fatal("life viewer empty")
	}
	if out := sin(t, g, "/npc inspect Elsie"); !strings.Contains(out, "Personality") {
		t.Fatal("profile incomplete")
	}
}
