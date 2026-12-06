package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// LIFE §172–173: near you people are simulated in full; further off and on
// other maps more coarsely, but they're the same people living the same
// lives, never made afresh.
func TestSimulationLevels(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	gx, gy := tileCenter(58, 45)
	w.Teleport(p, w.Over, gx, gy)
	var near, far, other *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.Kind != KNPC {
			continue
		}
		switch {
		case a.Map == w.Over && dist(a.X, a.Y, p.X, p.Y) < 10*TS && near == nil:
			near = a
		case a.Map == w.Over && dist(a.X, a.Y, p.X, p.Y) > 30*TS && far == nil:
			far = a
		}
	}
	if near == nil {
		near = villager(w)
		w.Teleport(near, w.Over, gx+20, gy)
	}
	other = villager(w, near, far)
	mine := w.Maps["mine"]
	w.Teleport(other, mine, float64(mine.W*TS/2), float64(mine.H*TS/2))
	w.updateNPCs(tick)
	if near.NPC.Tier != 1 || other.NPC.Tier != 3 || far != nil && far.NPC.Tier != 2 {
		t.Fatalf("tiers: near %d, other %d", near.NPC.Tier, other.NPC.Tier)
	}
	// the one away from you is the same person, and has been living
	id, mem, hunger := other.ID, len(other.NPC.Mem), other.NPC.Needs[NHunger]
	ptr := other
	runMinutes(w, 120)
	if w.actorByID(id) != ptr || len(other.NPC.Mem) < mem {
		t.Fatal("the far-off villager was made anew")
	}
	if other.NPC.Needs[NHunger] == hunger {
		t.Fatal("the far-off villager stood frozen")
	}
}

// LIFE §176: everything meaningful survives a save.
func TestSavePersistsEverything(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	// work under way: an invention half worked out, a building site
	p.P.GrowSkill("music", 10)
	p.Inv.Add(ILute, 1)
	idea, _ := w.StartIdea(p, IdeaSpec{Kind: "song", Name: "Half A Tune", Song: &SongDef{Mode: 1, Tempo: 0, Shape: 2, Len: 8}})
	idea.Progress = 0.4
	// a journal, needs, a meeting, possessions, a death, a record, a
	// friendship, an ambition, a tournament entry
	p.Inv.Add(IJournal, 1)
	w.WriteEntry(p, "Kept for later.")
	p.P.Needs.Hunger = 37
	a := villager(w)
	w.Meetings = append(w.Meetings, &Meeting{Who: a.ID, Map: "overworld", Place: "the well", Day: w.dayIndex() + 1, Hour: 12})
	p.Inv.Add(IHoney, 3)
	dead := villager(w, a)
	w.KillActor(dead, "a fever", nil)
	w.ChronicleKind(HGeneral, 1, "Something worth remembering happened.")
	a.NPC.R(p.ID).Aff = 42
	a.NPC.Ambition = "to see the sea"
	w.Tourneys = append(w.Tourneys, &Tourney{Key: "bouts", Year: w.Year(), Day: w.dayIndex() + 5, Entrants: []int{p.ID}})
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	a2 := w.actorByID(a.ID)
	d2 := w.actorByID(dead.ID)
	v := w.ideaNamed("Half A Tune")
	met := false
	for _, m := range w.Meetings {
		met = met || m.Who == a.ID && m.Place == "the well"
	}
	hist := false
	for _, h := range w.History {
		hist = hist || h.Text == "Something worth remembering happened."
	}
	tour := false
	for _, tr := range w.Tourneys {
		tour = tour || tr.Key == "bouts" && hasInt(tr.Entrants, p.ID)
	}
	j := w.ownJournal(p)
	switch {
	case v == nil || v.Progress != 0.4:
		t.Fatal("work under way was lost")
	case j == nil || len(j.Entries) == 0:
		t.Fatal("the journal was lost")
	case p.P.Needs.Hunger != 37:
		t.Fatal("needs were lost")
	case !met:
		t.Fatal("the meeting was lost")
	case p.Inv.Count(IHoney) != 3:
		t.Fatal("possessions were lost")
	case d2 == nil || d2.NPC == nil || !d2.NPC.Dead:
		t.Fatal("the dead came back, or vanished")
	case !hist:
		t.Fatal("the chronicle was lost")
	case a2 == nil || a2.NPC.R(p.ID).Aff != 42 || a2.NPC.Ambition != "to see the sea":
		t.Fatal("a friendship or an ambition was lost")
	case !tour:
		t.Fatal("the tournament entry was lost")
	}
}

// LIFE §177: every new system has a way in from the game itself.
func TestNewSystemsHaveEntryPoints(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	labels := func(npc *Actor) string {
		var l []string
		for _, o := range g.talkOptions(npc) {
			l = append(l, o.label)
		}
		return strings.Join(l, "|")
	}
	cook := roleNPC(w, RoleCook)
	cook.NPC.R(p.ID).Aff = 40
	cook.Sleeping = false
	// something of yours to teach, a past life to ask about, a hearing
	p.Inv.Add(ILute, 1)
	p.P.GrowSkill("music", 10)
	v, _ := w.StartIdea(p, IdeaSpec{Kind: "song", Name: "Entry Song", Song: &SongDef{Len: 8}})
	for i := 0; i < 6 && !v.Done; i++ {
		w.WorkOn(p, v)
	}
	w.Legacies = append(w.Legacies, &Legacy{Name: "Old Someone", ID: -5})
	w.summon(cook, 0, "theft", 0.8, false, 1, 0)
	got := labels(cook)
	for _, want := range []string{"Teach them something of yours", "Ask about someone from the past", "Offer to speak for them at their hearing"} {
		if !strings.Contains(got, want) {
			t.Fatalf("talk lacks %q: %s", want, got)
		}
	}
	if !strings.Contains(strings.Join(journalTabs, "|"), "Inventions") {
		t.Fatal("no Inventions page in the journal")
	}
	if !w.stationIdeas(StStove) || !w.stationIdeas(StAnvil) {
		t.Fatal("no way to work something out at the stations")
	}
	vm := &VillageMenu{}
	g.In = &e.Input{}
	vm.Update(g)
	if !strings.Contains(strings.Join(vm.l.items, "|"), "The court's business") {
		t.Fatal("no way to the court's business")
	}
	if !strings.Contains(strings.Join(createFields, "|"), "Temper") {
		t.Fatal("no world conditions at creation")
	}
}

// LIFE §178: high contrast, forgiving timing and first-time tips, beside
// rebinding, text size, volumes, reduced effects and the need pace.
func TestAccessibilityOptions(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	before := uiInk2
	applyContrast(true)
	if uiInk2 == before {
		t.Fatal("high contrast changes nothing")
	}
	applyContrast(false)
	if uiInk2 != before {
		t.Fatal("high contrast doesn't turn off")
	}
	m := &CraftMenu{St: StAnvil}
	std := m.window(w.Player.P)
	forgivingTiming = true
	wide := m.window(w.Player.P)
	forgivingTiming = false
	if wide <= std {
		t.Fatal("forgiving timing isn't wider")
	}
	// a first-time tip, once
	w.Player.P.Needs.Hunger = 10
	for i := 0; i < 600; i++ {
		g.tipTick()
	}
	if !w.Player.P.Tipped["hungry"] {
		t.Fatal("no tip when hungry")
	}
	w.Messages = nil
	for i := 0; i < 600; i++ {
		g.tipTick()
	}
	for _, t2 := range w.Messages {
		if strings.Contains(t2.Text, "You're hungry") {
			t.Fatal("the same tip twice")
		}
	}
	sm := &SettingsMenu{}
	g.In = &e.Input{}
	sm.Update(g)
	joined := strings.Join(sm.labels, "|")
	for _, want := range []string{"High contrast", "Timing games", "First-time tips", "Text size", "Reduce flashing", "Bodily needs", "Master volume"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("settings lack %q", want)
		}
	}
	if len(g.Set.Bind[e.AInteract]) == 0 {
		t.Fatal("no key bindings to change")
	}
}
