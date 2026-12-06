package game

import (
	"strings"
	"testing"
)

// planExp: a well-found expedition to the nearest target, signed on with
// villagers who like you.
func planExp(t *testing.T, w *World, dark bool, roles ...string) *Expedition {
	t.Helper()
	var ts []ExpTarget
	for _, x := range w.expTargets() {
		if !dark || x.Unseen > 0 {
			ts = append(ts, x)
		}
	}
	if len(ts) == 0 {
		t.Fatal("nowhere to go")
	}
	best := ts[0]
	for _, x := range ts {
		if x.Days < best.Days {
			best = x
		}
	}
	x := w.PlanExpedition(best)
	for _, a := range w.Actors {
		if a.NPC != nil {
			a.NPC.R(w.Player.ID).Aff = 60
		}
	}
	for _, role := range roles {
		for _, a := range w.expCandidates(role) {
			if msg := w.Recruit(x, a, role); strings.Contains(msg, "signs on") {
				break
			}
		}
	}
	return x
}

func provisionFully(w *World, x *Expedition) {
	w.Player.Coins = 100000
	for w.readiness(x) != nil {
		miss := strings.Join(w.readiness(x), " ")
		switch {
		case strings.Contains(miss, "food"):
			w.Provision(x, "food")
		case strings.Contains(miss, "water"):
			w.Provision(x, "water")
		case strings.Contains(miss, "tents"):
			w.Provision(x, "tent")
		case strings.Contains(miss, "tools"):
			w.Provision(x, "tools")
		case strings.Contains(miss, "medicine"):
			w.Provision(x, "medicine")
		case strings.Contains(miss, "pack"):
			w.Provision(x, "pack")
		case strings.Contains(miss, "guide"):
			x.Map = true
		default:
			return
		}
	}
}

// LIFE §105–107: an expedition needs real people and real provisions; it
// goes, raises a camp, finds things, sends pigeons and comes home.
func TestExpeditionGoesAndReturns(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if w.Realm == nil {
		t.Skip("no realm")
	}
	charted0 := 0
	w.chartKnown()
	for _, c := range w.Realm.Charted {
		charted0 += int(c)
	}
	x := planExp(t, w, true, "cartographer", "warrior", "guide", "researcher", "physician", "cook", "labourer", "animal handler")
	if len(x.Members) < 5 {
		t.Fatalf("only %d signed on: %s", len(x.Members), memberNames(x))
	}
	if miss := w.readiness(x); len(miss) < 3 {
		t.Fatalf("an unprovisioned expedition is nearly ready: %v", miss)
	}
	if msg := w.Embark(g, x, false); x.State != 0 || !strings.Contains(msg, "Not ready") {
		t.Fatalf("set out with nothing: %q", msg)
	}
	provisionFully(w, x)
	for i := 0; i < 3; i++ {
		w.Provision(x, "pigeon")
	}
	p.Coins = 0
	if msg := w.Embark(g, x, false); x.State != 0 || !strings.Contains(msg, "wages") {
		t.Fatalf("set out without paying wages: %q", msg)
	}
	p.Coins = 100000
	if msg := w.Embark(g, x, false); x.State != 1 {
		t.Fatalf("couldn't set out: %q", msg)
	}
	for _, m := range x.Members {
		a := w.actorByID(m.ID)
		if a == nil || !a.Removed || a.NPC.Expedition != x.ID {
			t.Fatalf("%s didn't go", m.Name)
		}
	}
	// a save mid-journey keeps them away
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	x = w.playerExpedition()
	if x == nil || x.State != 1 {
		t.Fatal("the expedition was lost in the save")
	}
	if a := w.actorByID(x.Members[0].ID); a == nil || !a.Removed {
		t.Fatal("a member came back from the road on loading")
	}
	letters := len(w.Player.P.Post)
	for i := 0; i < 200 && x.State < 4; i++ {
		w.DayOffset++
		w.expeditionsDay()
	}
	if x.State != 4 {
		t.Fatalf("after 200 days the expedition is %d: %v", x.State, x.Log)
	}
	camp := w.Realm.camp(x.Camp)
	if camp == nil || len(camp.Built) == 0 {
		t.Fatalf("no camp raised: %v", x.Log)
	}
	if len(w.Player.P.Post) <= letters {
		t.Fatal("no pigeons came home")
	}
	charted := 0
	for _, c := range w.Realm.Charted {
		charted += int(c)
	}
	if charted <= charted0 {
		t.Logf("%s; members %s; log %v", x.Target, memberNames(x), x.Log)
		t.Fatal("the cartographer charted nothing")
	}
	if len(x.Finds) == 0 {
		t.Fatalf("nothing found: %v", x.Log)
	}
	home, stayed := 0, 0
	for _, m := range x.Members {
		a := w.actorByID(m.ID)
		switch {
		case m.Dead:
			if a != nil && !a.NPC.Dead {
				t.Fatalf("%s died out there but lives at home", m.Name)
			}
		case m.Stays != "":
			stayed++
			if a == nil || a.NPC.Away == "" {
				t.Fatalf("%s stayed in %s but is back", m.Name, m.Stays)
			}
		default:
			home++
			if a == nil || a.Removed || a.NPC.Expedition != 0 {
				t.Fatalf("%s never came home", m.Name)
			}
		}
	}
	if home == 0 {
		t.Fatal("nobody came home")
	}
	if !strings.Contains(strings.Join(w.expeditionLines(), " "), x.Camp) {
		t.Fatal("the Archive has no report of it")
	}
}

// LIFE §105, §108: the roles are real: a ruin means nothing without a
// researcher; strangers can't be spoken to without their tongue.
func TestExpeditionRolesMatter(t *testing.T) {
	w := newTestWorld(t)
	r := w.Realm
	var site *Site
	for _, s := range w.sites() {
		if s.Kind == "ruin" {
			site = s
		}
	}
	if site == nil {
		t.Skip("no ruins")
	}
	x := &Expedition{ID: 99, Name: "test", Player: true, TX: site.X, TY: site.Y, State: 2, Members: []*ExpMember{{Name: "A", Role: "labourer"}}}
	w.explore(x, "k1")
	if site.Found || !hasStr(x.Finds, "strange stones") {
		t.Fatal("a company with no researcher understood the ruin")
	}
	x.Members = append(x.Members, &ExpMember{Name: "B", Role: "researcher"})
	w.explore(x, "k2")
	if !site.Found {
		t.Fatal("the researcher made nothing of the ruin")
	}
	learnt := false
	for _, l := range x.Log {
		learnt = learnt || strings.Contains(l, "inscriptions")
	}
	if !learnt {
		t.Fatal("no forgotten knowledge from the inscriptions")
	}
	// a stranger's tongue
	var far *Settlement
	for _, s := range r.Settlements {
		if !s.Known && !s.Abandoned && w.tongueOf(s.Kingdom) != common {
			far = s
			break
		}
	}
	if far != nil {
		y := &Expedition{ID: 98, Name: "test2", Player: true, Members: []*ExpMember{{Name: "C", Role: "warrior"}}}
		w.contact(y, far)
		if far.Known {
			t.Fatal("spoke to strangers without their tongue")
		}
		y.Members = append(y.Members, &ExpMember{Name: "D", Role: "interpreter"})
		w.contact(y, far)
		if !far.Known {
			t.Fatal("the interpreter couldn't make contact")
		}
	}
}

// LIFE §107, §109: a camp with keepers becomes a founding; the realm's own
// expeditions go out and find things too.
func TestCampsAndRealmExpeditions(t *testing.T) {
	w := newTestWorld(t)
	r := w.Realm
	ts := w.expTargets()
	if len(ts) == 0 {
		t.Skip("nowhere to go")
	}
	var spot ExpTarget
	for _, tg := range ts {
		if w.goodLand(tg.X, tg.Y) {
			spot = tg
		}
	}
	if spot.Name == "" {
		t.Skip("no good land at any target")
	}
	x := &Expedition{ID: 77, Name: "the test expedition", Player: false, From: "Thistledown", TX: spot.X, TY: spot.Y, State: 3, Days: 1}
	w.makeCamp(x)
	c := r.camp(x.Camp)
	c.Built = []string{"shelters", "a store", "a pen for the animals"}
	c.Keepers = []string{"Ana", "Bel"}
	w.expeditionHome(x)
	founding := false
	for _, f := range r.Foundings {
		founding = founding || f.Name == strings.TrimSuffix(c.Name, " camp")
	}
	if !founding || !c.Founding {
		t.Fatal("a kept camp didn't become a founding")
	}
	// the realm's colleges send expeditions out
	sent := 0
	for d := 0; d < 1500 && sent == 0; d++ {
		w.DayOffset++
		w.Clock += 1440
		w.realmExpeditions()
		for _, e := range r.Expeditions {
			if !e.Player {
				sent++
			}
		}
	}
	if sent == 0 {
		t.Fatal("no college ever sent an expedition")
	}
	for i := 0; i < 300; i++ {
		w.DayOffset++
		w.expeditionsDay()
	}
	others := 0
	for _, d := range r.Discoveries {
		if !strings.Contains(d.By, "Tester") {
			others++
		}
	}
	if others == 0 {
		t.Fatal("the realm's expeditions found nothing")
	}
}

// LIFE §106: going along: the days pass on the road, and you come home.
func TestExpeditionAlong(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	x := planExp(t, w, false, "warrior", "guide", "labourer", "cook", "physician")
	x.Along = true
	provisionFully(w, x)
	if msg := w.Embark(g, x, true); x.State != 1 || p.P.Expedition != x.ID || p.P.Away == "" {
		t.Fatalf("didn't go along: %q", msg)
	}
	m := &JourneyMenu{}
	for i := 0; i < 60 && x.State < 4; i++ {
		var acts []func(*Game) bool
		var labels []string
		w.expeditionOptions(g, func(s string, f func(*Game) bool) { labels = append(labels, s); acts = append(acts, f) }, m)
		if len(acts) < 2 {
			t.Fatalf("no choices on the road: %v", labels)
		}
		acts[1](g) // five days at a time
	}
	if x.State != 4 || p.P.Expedition != 0 || p.P.Away != "" || p.Map != w.Over {
		t.Fatalf("not home after the expedition: state %d, away %q", x.State, p.P.Away)
	}
}
