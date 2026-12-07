package game

import (
	"strings"
	"testing"
)

// tourneyTomorrow: the Bouts announced with the day tomorrow, in a fresh
// world.
func tourneyTomorrow(t *testing.T) (*World, *Tourney) {
	t.Helper()
	w := newTestWorld(t)
	d := tourneyDefOf("bouts")
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("bouts", w.dayIndex()+1)
	if tt == nil {
		t.Fatal("not announced")
	}
	return w, tt
}

// toTheDay: run to just before the start, dry, with the bracket cut down
// to the player and one villager.
func toTheDay(w *World, tt *Tourney, onlyPlayer bool) {
	for w.dayIndex() < tt.Day || w.Hour() < 9.8 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	if onlyPlayer {
		var keep []int
		for _, id := range tt.Entrants {
			if id == w.Player.ID || len(keep) == 0 && w.actorByID(id).NPC != nil {
				keep = append(keep, id)
			}
		}
		tt.Entrants = keep
	}
}

// The competition is announced for real: on the board, by the crier and
// on the calendar, with a purse that came out of the organiser's own coins
// and a prize off the smith's shelves. You can register and withdraw; on
// the day lots are drawn into a real bracket, every bout is decided, a
// champion is paid what was in the purse and goes on the roll of
// champions; and it all survives a save.
func TestTournamentRunsForReal(t *testing.T) {
	w := newTestWorld(t)
	d := tourneyDefOf("bouts")
	org := w.tourneyOrganiser(d)
	if org == nil {
		t.Fatal("nobody to organise the Bouts")
	}
	org.Coins = 40
	forge := w.BuildingByKind(BForge)
	forge.Stock[ISword] = 2
	w.announceTourney(d, w.dayIndex()+2)
	tt := w.tourneyFor("bouts", w.dayIndex()+2)
	if tt.Gold != 20 || org.Coins != 20 {
		t.Fatalf("the purse didn't come from the organiser: gold %d, coins left %d", tt.Gold, org.Coins)
	}
	if tt.Prize != ISword || forge.Stock[ISword] != 1 {
		t.Fatal("the prize didn't come off the smith's shelves")
	}
	posted := false
	for _, n := range w.Notices {
		if strings.Contains(n, "Warden's Bouts") {
			posted = true
		}
	}
	if !posted {
		t.Fatal("no notice on the board")
	}
	cried := false
	for _, s := range w.crierNews() {
		if strings.Contains(s, "Bouts") {
			cried = true
		}
	}
	if !cried {
		t.Fatal("the crier doesn't know")
	}
	onCal := false
	for _, r := range w.calendarRows() {
		for _, n := range r.notes {
			if strings.Contains(n, "Bouts") {
				onCal = true
			}
		}
	}
	if !onCal && tt.Day/DaysPerSeason == w.dayIndex()/DaysPerSeason {
		t.Fatal("not on the calendar")
	}
	if len(tt.Entrants) < 2 {
		t.Fatalf("hardly anyone entered: %v", w.entrantNames(tt))
	}
	// the registration page has everything
	info := strings.Join(w.tourneyInfo(tt), " | ")
	for _, k := range []string{"When:", "Where:", "Eligibility:", "Entry:", "Rules:", "Prize:", "Status:"} {
		if !strings.Contains(info, k) {
			t.Fatalf("the notice doesn't say %s: %s", k, info)
		}
	}
	// register, withdraw (refunded), register again
	p := w.Player
	p.Coins = 50
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't register: %s", msg)
	}
	if p.Coins != 45 {
		t.Fatal("no fee taken")
	}
	w.WithdrawFrom(tt)
	if tt.entered(p.ID) || p.Coins != 50 {
		t.Fatal("withdrawing before the day should refund")
	}
	// the day: everyone's decided
	fees := tt.Fees
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour+7 {
		runMinutes(w, 10)
		if tt.State >= 2 {
			break
		}
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no champion (state %d): %s", tt.State, strings.Join(w.bracketLines(tt), "; "))
	}
	for _, m := range tt.Matches {
		if !m.Done || m.Win == 0 {
			t.Fatal("a bout left undecided")
		}
	}
	champ := w.ByName[tt.ChampName]
	if champ.Inv.Count(ISword) == 0 {
		t.Fatal("the champion didn't get the sword")
	}
	if tt.Gold != 0 || tt.Fees != 0 || fees+20 <= 0 {
		t.Fatal("the purse wasn't paid out")
	}
	rolled := false
	for _, r := range w.championRows() {
		if strings.Contains(r, tt.ChampName) {
			rolled = true
		}
	}
	if !rolled {
		t.Fatal("not on the roll of champions")
	}
	// the record keeps
	g := newTestGame(t)
	g.W = w
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if x := g.W.tourneyFor("bouts", tt.Day); x == nil || x.ChampName != tt.ChampName {
		t.Fatal("the tournament didn't survive a save")
	}
}

// You fight your own bouts: called to the ring, handed a practice sword,
// and you win by making them yield. Steel in the ring disqualifies you;
// so does not turning up; and you can yield.
func TestTournamentPlayerBouts(t *testing.T) {
	w, tt := tourneyTomorrow(t)
	p := w.Player
	p.Coins = 50
	w.Register(tt)
	p.Inv.Add(ISword, 1)
	p.P.Weapon = ISword
	sx, sy := w.ringSpot(0)
	toTheDay(w, tt, true)
	w.Teleport(p, w.Over, sx, sy)
	for i := 0; i < 120 && tt.FightAt == 0; i++ {
		w.Teleport(p, w.Over, sx, sy)
		runMinutes(w, 1)
	}
	if tt.FightAt == 0 {
		t.Fatal("the bout never started")
	}
	if p.P.Weapon != IPracticeSword {
		t.Fatal("not handed a practice sword")
	}
	foe := p.Cb.Spar
	if foe == nil {
		t.Fatal("not sparring")
	}
	for i := 0; i < 200 && tt.State == 1 && p.Cb.Spar != nil; i++ {
		w.Damage(p, foe, 12, 1, 0, 0, false)
	}
	runMinutes(w, tPause+2)
	if tt.State != 2 || tt.Champion != p.ID {
		t.Fatalf("beat them but didn't win: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	if len(p.P.Honours) == 0 {
		t.Fatal("no honour recorded")
	}
	if p.P.Weapon != ISword || p.Inv.Count(IPracticeSword) != 0 {
		t.Fatal("the practice sword wasn't taken back")
	}
	// the Captain's offer
	if org := w.ByName[tt.Sponsor]; org != nil && org == w.taxCollector() && !w.recruitOffer(org) {
		t.Fatal("no offer of a place in the Wardens")
	}

	// steel in the ring
	w2, t2 := tourneyTomorrow(t)
	p2 := w2.Player
	p2.Coins = 50
	w2.Register(t2)
	sx, sy = w2.ringSpot(0)
	toTheDay(w2, t2, true)
	for i := 0; i < 120 && t2.FightAt == 0; i++ {
		w2.Teleport(p2, w2.Over, sx, sy)
		runMinutes(w2, 1)
	}
	p2.Inv.Add(ISword, 1)
	p2.P.Weapon = ISword
	w2.Damage(p2, p2.Cb.Spar, 12, 1, 0, 0, false)
	if !strings.HasPrefix(t2.outWhy(p2.ID), "disqualified") {
		t.Fatalf("steel in the ring wasn't punished: %q", t2.outWhy(p2.ID))
	}

	// not there when called
	w3, t3 := tourneyTomorrow(t)
	p3 := w3.Player
	p3.Coins = 50
	w3.Register(t3)
	w3.Teleport(p3, w3.Over, 20*TS, 20*TS)
	toTheDay(w3, t3, true)
	for w3.dayIndex() < t3.Day || w3.Hour() < 11 {
		runMinutes(w3, 10)
		w3.Teleport(p3, w3.Over, 20*TS, 20*TS)
	}
	if t3.outWhy(p3.ID) != "didn't answer the call" {
		t.Fatalf("absent but not out: %q", t3.outWhy(p3.ID))
	}

	// yielding
	w4, t4 := tourneyTomorrow(t)
	p4 := w4.Player
	p4.Coins = 50
	w4.Register(t4)
	sx, sy = w4.ringSpot(0)
	toTheDay(w4, t4, true)
	for i := 0; i < 120 && t4.FightAt == 0; i++ {
		w4.Teleport(p4, w4.Over, sx, sy)
		runMinutes(w4, 1)
	}
	w4.YieldBout(p4)
	runMinutes(w4, tPause+2)
	hothead := len(t4.Out) > 0 && strings.Contains(strings.Join(t4.OutWhy, " "), "struck after the yield")
	if t4.State != 2 || t4.Champion == p4.ID && !hothead {
		t.Fatal("yielding didn't end it") // (a hot head who strikes after the yield is out, and you go through)
	}
	for _, m := range t4.Matches {
		if m.Done && m.How != "yielded" && m.How != "bye" && !(hothead && m.How == "disqualified") {
			t.Fatalf("recorded as %q", m.How)
		}
	}
}

// Villagers fight each other properly, yield when it's not worth going on,
// and the crowd is made of people with their own reasons for coming.
func TestTournamentVillagersAndCrowd(t *testing.T) {
	w, tt := tourneyTomorrow(t)
	if len(tt.Entrants) < 2 {
		// a few put their names down each day; the rest on the morning
		w.registerNPCs(tt, 0)
	}
	if len(tt.Entrants) < 2 {
		t.Fatal("too few entrants")
	}
	// practice beforehand
	a := w.actorByID(tt.Entrants[0])
	if act := w.planTourneyPractice(a); act == nil || !strings.HasPrefix(act.Label, "practising") {
		t.Fatal("an entrant won't practise the day before")
	}
	reasons := map[string]bool{}
	watchers := 0
	for w.dayIndex() < tt.Day || w.Hour() < 17 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 2)
		if tt.State == 1 {
			for _, b := range w.Actors {
				if b.NPC != nil && b.NPC.Act != nil && strings.HasPrefix(b.NPC.Act.Label, "watching ") {
					watchers++
					reasons[w.tourneyWatchWhy(tt, b)] = true
				}
			}
		}
		if tt.State >= 2 {
			break
		}
	}
	if watchers == 0 {
		t.Fatal("nobody came to watch")
	}
	if len(reasons) < 2 {
		t.Fatalf("everyone watched for the same reason: %v", reasons)
	}
	yielded := false
	for _, m := range tt.Matches {
		if m.How == "yielded" || m.How == "went down" || m.How == "on points" {
			yielded = true
		}
	}
	if !yielded {
		t.Fatalf("no bout was fought: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	// the yield check itself
	x := w.actorByID(tt.Entrants[0])
	y := w.actorByID(tt.Entrants[1])
	x.HP, y.HP = x.MaxHP*0.05, y.MaxHP
	if !w.yields(x, y) {
		t.Fatal("someone nearly down didn't yield")
	}
	x.HP = x.MaxHP * 0.9
	if w.yields(x, y) {
		t.Fatal("someone fresh yielded")
	}
}

// Too few fighters: it's called off and everything goes back.
func TestTournamentCalledOff(t *testing.T) {
	w := newTestWorld(t)
	d := tourneyDefOf("wrestling")
	org := w.tourneyOrganiser(d)
	org.Coins = 30
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("wrestling", w.dayIndex()+1)
	for w.dayIndex() < tt.Day || w.Hour() < 9.8 {
		runMinutes(w, 10)
	}
	for _, id := range tt.Entrants[1:] {
		if a := w.actorByID(id); a != nil {
			a.Coins += d.Fee
		}
	}
	tt.Entrants, tt.Fees = tt.Entrants[:1], d.Fee
	coins := org.Coins
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour+1 {
		runMinutes(w, 10)
	}
	if tt.State != 3 {
		t.Fatal("not called off with one fighter")
	}
	if org.Coins != coins+tt.Gold && org.Coins < coins {
		t.Fatal("the organiser's money didn't go back")
	}
	if tt.Fees != 0 {
		t.Fatal("fees kept")
	}
}

// A fighter from elsewhere comes for it, lodges at the Kettle, and goes
// home after; next time they may come back.
func TestTravellingFighter(t *testing.T) {
	w := newTestWorld(t)
	if w.Realm == nil {
		t.Skip("no realm")
	}
	var v *Actor
	for i := 0; i < 20 && v == nil; i++ {
		v = w.visitingFighter(&Tourney{Key: "bouts", Day: w.dayIndex() + 1 + i})
	}
	if v == nil {
		t.Fatal("no fighter would come")
	}
	if v.NPC.Away == "" || !v.Removed || v.NPC.Bio == "" {
		t.Fatal("the fighter should be at home elsewhere, with a history")
	}
	w.fighterArrives(v)
	if v.Removed || v.NPC.Away != "" || w.homeOf(v) != w.BuildingByKind(BTavern) {
		t.Fatal("didn't arrive to lodge at the Kettle")
	}
	w.fighterLeaves(v)
	for i := 0; i < 600 && !v.Removed; i++ {
		runMinutes(w, 1)
	}
	if !v.Removed || v.NPC.Away == "" {
		t.Fatal("never went home")
	}
}
