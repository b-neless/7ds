package game

import "testing"

// A child the Wardens want isn't arrested, fined or jailed (BIRTH; FIXES
// §95): the Warden who catches them marches them home to their parents,
// who hear of it and aren't pleased; the notoriety is the parents'
// business now.
func TestAChildIsTakenHome(t *testing.T) {
	g := newbornGame(t)
	ageTo(g, 9)
	w := g.W
	p := w.Player
	var wd *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && !a.NPC.Dead && a.Map == w.Over {
			wd = a
			break
		}
	}
	if wd == nil {
		t.Skip("no Warden about")
	}
	home := w.homeOfChild(p)
	w.Teleport(p, w.Over, wd.X+3*TS, wd.Y)
	w.Unstick(p)
	w.Crime.Level = 2
	w.SetActivity(wd, w.planPursue(wd))
	for i := 0; i < 60*60*2 && w.Crime.Level > 0; i++ {
		w.Step(tick)
	}
	if w.Crime.Arrest != nil || w.Crime.Level != 0 || g.UI.TopIs("arrest") {
		t.Fatal("a child arrested, or still wanted")
	}
	if home != nil {
		hx, hy := home.DoorTile(0)
		x, y := tileCenter(hx, hy+1)
		if dist(p.X, p.Y, x, y) > 3*TS {
			t.Fatal("the child wasn't taken home")
		}
	}
	told := false
	for _, par := range w.playerParents() {
		for _, m := range par.NPC.Mem {
			told = told || m.Who == p.ID && m.Kind == MemBrokenPromise
		}
	}
	if !told {
		t.Fatal("the parents never heard")
	}
}
