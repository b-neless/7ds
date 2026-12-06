package game

import (
	"strings"
	"testing"
)

// The Staff Bout: the Bouts' own fighting with quarterstaffs: one is lent
// to you at the ring and taken back after; villagers fight with staves;
// striking with anything else is a foul; there's a champion.
func TestStaffBout(t *testing.T) {
	w := newTestWorld(t)
	d := tourneyDefOf("staff")
	if d == nil {
		t.Fatal("no Staff Bout")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("staff", w.dayIndex()+1)
	if !fightTourney(tt) || boutHeld(tt) != HStaff {
		t.Fatal("not a fight with staves")
	}
	p := w.Player
	p.Coins = 50
	w.Register(tt)
	p.Inv.Add(ISword, 1)
	p.P.Weapon = ISword
	sx, sy := w.ringSpot(0)
	for w.dayIndex() < tt.Day || w.Hour() < 9.8 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	var keep []int
	for _, id := range tt.Entrants {
		if id == p.ID || len(keep) == 0 && w.actorByID(id).NPC != nil {
			keep = append(keep, id)
		}
	}
	tt.Entrants = keep
	for i := 0; i < 120 && tt.FightAt == 0; i++ {
		w.Teleport(p, w.Over, sx, sy)
		runMinutes(w, 1)
	}
	if tt.FightAt == 0 {
		t.Fatal("the bout never started")
	}
	if p.P.Weapon != IQuarterstaff || Items[IQuarterstaff].Weapon.Held != HStaff {
		t.Fatal("not handed a quarterstaff")
	}
	foe := p.Cb.Spar
	if foe == nil {
		t.Fatal("not sparring")
	}
	if act := foe.NPC.Act; act == nil || !strings.Contains(act.Label, "staff bout") {
		t.Fatalf("your opponent isn't fighting the staff bout: %v", act)
	}
	for i := 0; i < 200 && tt.State == 1 && p.Cb.Spar != nil; i++ {
		w.Damage(p, foe, 12, 1, 0, 0, false)
	}
	runMinutes(w, tPause+2)
	if tt.State != 2 || tt.Champion != p.ID {
		t.Fatalf("beat them but didn't win: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	if p.P.Weapon != ISword || p.Inv.Count(IQuarterstaff) != 0 {
		t.Fatal("the quarterstaff wasn't taken back")
	}
}

// The Martial Showing: those with a fighting style show its forms in the
// ring, one at a time, marked by how far they've come; you show yours at a
// training post when it's your turn; nobody is struck; the best is
// crowned. Without a style you can't enter.
func TestMartialShowing(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	d := tourneyDefOf("forms")
	if d == nil {
		t.Fatal("no Martial Showing")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("forms", w.dayIndex()+1)
	p := w.Player
	p.Coins = 10
	if msg := w.Register(tt); tt.entered(p.ID) || !strings.Contains(msg, "style") {
		t.Fatalf("entered with no style to show: %s", msg)
	}
	// learn one well
	var s *StyleDef
	for _, x := range Styles {
		if x.fits(p) {
			s = x
			break
		}
	}
	if s == nil {
		t.Skip("no style fits")
	}
	pr := w.ensurePractice(p)
	pr.Level[s.Key], pr.Ceil[s.Key] = 40, 60
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't register with a style: %s", msg)
	}
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour-0.3 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	if len(tt.Entrants) < 2 {
		t.Skip("nobody else entered")
	}
	cx, cy := ringCentre()
	shown := ""
	for i := 0; i < 8*60 && tt.State < 2; i++ {
		if w.judgedTurn(p, "forms") != nil && shown == "" {
			w.Teleport(p, w.Over, cx, cy+TS)
			shown = w.ShowForms()
		}
		runMinutes(w, 1)
	}
	if !strings.Contains(shown, s.Name) {
		t.Fatalf("your showing: %q", shown)
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no champion: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	marked := 0
	for _, m := range tt.Matches {
		if m.How == "marked" {
			marked++
			if m.A == p.ID && (m.Score < 40 || !strings.Contains(m.What, s.Name)) {
				t.Fatalf("your forms marked %.0f for %q", m.Score, m.What)
			}
		}
	}
	if marked < 2 {
		t.Fatal("hardly anyone was marked")
	}
	t.Log(strings.Join(w.bracketLines(tt), "; "))
}
