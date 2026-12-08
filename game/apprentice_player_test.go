package game

import (
	"strings"
	"testing"
)

// Your own apprenticeship (BIRTH §128): at twelve a child asks a master to
// take them on; agreed, working mornings at the master's side in the
// workshop teach the trade from nothing; stuck at, coming of age makes a
// journeyman; nobody's one for being born to it.
func TestYourOwnApprenticeship(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 12.5)
	// a master of a trade who isn't your own father or mother (a smith if
	// there is one)
	var smith *Actor
	for _, role := range []Role{RoleSmith, RoleBaker, RoleWoodcutter, RoleFisher, RoleHerbalist} {
		for _, a := range w.Actors {
			if smith == nil && a.NPC != nil && !a.NPC.Dead && a.NPC.Role == role && a.NPC.Work != nil && !w.isParentOf(a, p) {
				smith = a
			}
		}
	}
	if smith == nil {
		t.Skip("no master who isn't your own father or mother")
	}
	skill := apprenticeSkill[smith.NPC.Role]
	before := p.P.Skill(skill)
	if skill == "smithing" && before != 0 {
		t.Fatal("a child knows smithing before learning it")
	}
	smith.NPC.R(p.ID).Aff = 0
	if msg := w.AskApprenticeship(smith); p.P.Master != 0 || !strings.Contains(msg, "know you well enough") {
		t.Fatalf("taken on by a stranger: %q", msg)
	}
	smith.NPC.R(p.ID).Aff = 40
	if msg := w.AskApprenticeship(smith); p.P.Master != smith.ID || p.P.Trade != smith.NPC.Role {
		t.Fatalf("not taken on: %q", msg)
	}
	b := smith.NPC.Work
	x, y := w.insidePoint(b)
	for w.IsRestDay() {
		w.Clock += 1440
	}
	day := float64(w.dayIndex()) * 1440
	for m := 0; m < 240; m++ {
		w.Clock = day + 9*60 + float64(m)
		w.Teleport(smith, b.Map, x, y)
		w.Teleport(p, b.Map, x+TS, y)
		smith.Sleeping, p.Sleeping = false, false
		w.apprenticeTick()
	}
	if p.P.ApprenticeMins < 200 || p.P.Skill(skill) <= before {
		t.Fatalf("four hours at the master's side taught nothing (%.0f minutes, %s %.2f)", p.P.ApprenticeMins, skill, p.P.Skill(skill))
	}
	if msg := w.apprenticeComesOfAge(p); p.P.Journeyman != "" || !strings.Contains(msg, "never stuck") {
		t.Fatal("a journeyman after a few mornings")
	}
	p.P.ApprenticeMins = 60 * 60
	if msg := w.apprenticeComesOfAge(p); p.P.Journeyman == "" || !strings.Contains(msg, "journeyman") {
		t.Fatalf("stuck at it, and no journeyman: %q", msg)
	}
}
