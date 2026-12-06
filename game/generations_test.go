package game

import (
	"strings"
	"testing"
	"time"
)

// LIFE §162–165: after a death the world is kept; you can go on as anyone
// in it, with their own life and knowledge, not yours; the estate goes to
// the family.
func TestBecomeAnyone(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var love *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Spouse == 0 && a.NPC.Home != nil {
			if ok, _ := w.canRomance(a); ok {
				love = a
				break
			}
		}
	}
	w.MarryPlayer(love)
	cottage := w.buildingNamed("Vacant Cottage")
	cottage.Owner = p
	p.P.GrowSkill("cooking", 80)
	p.P.Codex["secret:old-mine"] = true
	p.Inv.Add(IJournal, 1)
	w.WriteEntry(p, "My own words.")
	p.P.Bank = 120
	smith := roleNPC(w, RoleSmith)
	friend := villager(w, smith, love)
	friend.NPC.R(smith.ID).Aff = 70
	friend.NPC.R(smith.ID).Fam = 50
	oldName := p.Name
	w.PlayerDies("a fever")
	lg := w.lastLegacy()
	if lg == nil || lg.Name != oldName || lg.Home == "" || lg.Spouse != love.Name {
		t.Fatalf("the life's legacy: %+v", lg)
	}
	cats := w.lifeChoices()
	got := map[string]bool{}
	for _, c := range cats {
		got[c.How] = true
	}
	if !got["family"] || !got["inhabitant"] {
		t.Fatalf("choices: %v", got)
	}
	smithID := smith.ID
	msg := w.BecomeSomeone(smith, "inhabitant")
	p = w.Player
	if p.ID != smithID || p.P.Dead || !strings.Contains(msg, "their own memories") {
		t.Fatalf("didn't become the smith: %q", msg)
	}
	// their own life, not yours
	if p.P.Skill("cooking") >= 40 || p.P.Skill("smithing") < 20 || p.P.Codex["secret:old-mine"] {
		t.Fatalf("knowledge carried over: cooking %.0f smithing %.0f", p.P.Skill("cooking"), p.P.Skill("smithing"))
	}
	if friend.NPC.R(p.ID).Aff != 70 {
		t.Fatal("the smith's own friends don't know them")
	}
	// the estate went to the widow(er)
	if cottage.Owner != love || love.Coins < 120 {
		t.Fatal("the estate didn't pass to the family")
	}
	held := false
	for _, j := range w.Journals {
		held = held || j.Author == oldName && j.Holder == love.ID
	}
	if !held {
		t.Fatal("the journal didn't pass to the family")
	}
	// someone who knew the old life speaks of it
	if s := w.legacyWords(love, lg); !strings.Contains(s, firstName(oldName)) {
		t.Fatalf("the widow(er) says: %q", s)
	}
}

// LIFE §163: a child born into the valley; the first years pass.
func TestBornIntoTheValley(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.PlayerDies("a fall")
	day := w.dayIndex()
	msg, kid := w.BeBorn()
	if kid == nil {
		t.Fatal(msg)
	}
	p := w.Player
	if w.dayIndex()-day < 4*DaysPerYear || !w.isMinor(p) || p.P.Age < 3.9 || len(w.playerParents()) == 0 {
		t.Fatalf("born: age %.1f, parents %d: %q", p.P.Age, len(w.playerParents()), msg)
	}
}

// LIFE §166: come back a century or more later: the world went on; your home and
// your town are as the years have left them; you're remembered, or told
// of wrongly, or forgotten.
func TestReturningCenturiesLater(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cottage := w.buildingNamed("Vacant Cottage")
	cottage.Owner = p
	if w.Realm != nil {
		s := w.Realm.Settlements[len(w.Realm.Settlements)-1]
		s.PlayerFounded, s.Founder = true, p.Name
	}
	w.PlayerDies("old age")
	lg := w.lastLegacy()
	start := w.dayIndex()
	t0 := time.Now()
	msg := w.ReturnLater(100)
	t.Logf("a century in %v; %d actors", time.Since(t0), len(w.Actors))
	if w.dayIndex()-start != 100*DaysPerYear {
		t.Fatal("the years didn't pass")
	}
	if !strings.Contains(msg, "100 years") || !strings.Contains(msg, "Vacant Cottage") {
		t.Fatalf("the news: %q", msg)
	}
	living := 0
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed {
			living++
			if w.AgeOf(a) > lifespan(raceOf(a))*1.2 && !a.NPC.Immortal {
				t.Fatalf("%s is %.0f", a.Name, w.AgeOf(a))
			}
		}
	}
	if living < 15 {
		t.Fatalf("the valley emptied: %d living", living)
	}
	// someone born long after speaks only of the story, if any
	var young *Actor
	for _, a := range w.Actors {
		if w.playable(a) && a.NPC.Rel[lg.ID] == nil {
			young = a
			break
		}
	}
	words := w.legacyWords(young, lg)
	switch lg.State {
	case 0:
		if !strings.Contains(words, "Before my time") {
			t.Fatalf("remembered: %q", words)
		}
	case 1:
		if !strings.Contains(words, "old story") {
			t.Fatalf("half-remembered: %q", words)
		}
	default:
		if !strings.Contains(words, "Never heard") {
			t.Fatalf("forgotten: %q", words)
		}
	}
	// take up a life in the later world
	before := len(w.Legacies)
	if m := w.TakeUpLife(young, "inhabitant"); w.Player.ID != young.ID || len(w.Legacies) != before {
		t.Fatalf("no new life: %q", m)
	}
	// forgetting, with nothing to keep the story: a stone with no name
	lone := &Legacy{Name: "Hesper Vane", ID: -77, Died: w.dayIndex() - 900*DaysPerYear, GraveX: 77, GraveY: 8}
	w.Legacies = append(w.Legacies, lone)
	for y := 0; y < 2000 && lone.State < 2; y++ {
		w.DayOffset += DaysPerYear
		w.legendsDrift()
	}
	if lone.State != 2 {
		t.Fatal("a nameless life was never forgotten")
	}
}
