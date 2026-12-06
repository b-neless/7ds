package game

import (
	"strings"
	"testing"
)

// LIFE §100: Thistledown's moot chooses its elder and council; the player
// can stand, and win, if the village thinks well of them.
func TestVillageMoot(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	vp := w.pol()
	if a := w.actorByID(vp.Elder); a == nil || a.NPC.Role != RoleElder || len(vp.Council) != 2 || vp.Captain == 0 {
		t.Fatalf("the village's offices at the start: elder %v, council %v, captain %d", vp.Elder, vp.Council, vp.Captain)
	}
	if w.villageVoice().ID != vp.Elder {
		t.Fatal("the elder doesn't speak for the village")
	}
	// too new to stand
	if why := w.mayStand(); why == "" {
		t.Fatal("a newcomer could stand at the moot")
	}
	p.P.ArrivedDay -= DaysPerYear
	p.P.RentDays = 5
	if msg := w.StandForMoot(); !vp.Standing {
		t.Fatalf("couldn't stand: %q", msg)
	}
	// the village thinks well of you
	for _, a := range w.householdHeads() {
		r := a.NPC.R(p.ID)
		r.Aff, r.Respect = 80, 70
	}
	toYearSeason(w, w.Year()+1, 0)
	w.DayOffset += 3 // the fourth day of spring
	if !w.mootToday() {
		t.Fatal("not the moot's day")
	}
	runUntil(w, mootHour+0.5, w.Day())
	gathered := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "at the moot" {
			gathered++
		}
	}
	if gathered < 4 {
		t.Fatalf("only %d came to the moot", gathered)
	}
	cx, cy := w.mootSpot()
	w.Teleport(p, w.Over, cx, cy+TS)
	runUntil(w, mootHour+1.1, w.Day())
	if vp.LastMoot != w.dayIndex() || len(vp.Tally) == 0 {
		t.Fatal("the moot never counted")
	}
	if vp.Elder != p.ID {
		t.Fatalf("well liked and present, you weren't chosen: %v", vp.Tally)
	}
	if !w.playerInOffice() || w.holds(p.ID) != "elder" {
		t.Fatal("the office isn't yours")
	}
	posted := false
	for _, n := range w.Notices {
		posted = posted || strings.Contains(n, "chose "+p.Name+" as elder")
	}
	if !posted {
		t.Fatal("the result wasn't posted")
	}
}

// LIFE §100, §103: the elder judges quarrels; bylaws come and go at the
// moot; the council chooses the next work.
func TestElderBusiness(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	vp := w.pol()
	// an NPC elder settles a quarrel in a couple of days
	w.newDispute()
	if len(vp.Disputes) == 0 {
		t.Fatal("no quarrel")
	}
	d := vp.Disputes[0]
	w.DayOffset += 3
	w.politicsDay()
	if !d.Settled || d.By != vp.Elder {
		t.Fatal("the elder didn't settle the quarrel")
	}
	// the player as elder hears one
	vp.Elder = p.ID
	w.newDispute()
	w.DayOffset++
	w.newDispute()
	var mine *Dispute
	for _, x := range vp.Disputes {
		if !x.Settled {
			mine = x
		}
	}
	if mine == nil {
		t.Fatal("no quarrel for the new elder")
	}
	winner := w.actorByID(mine.A)
	aff := winner.NPC.R(p.ID).Aff
	if msg := w.HearDispute(mine, mine.A); !mine.Settled || winner.NPC.R(p.ID).Aff <= aff {
		t.Fatalf("hearing it: %q", msg)
	}
	// a bylaw put to the moot
	if msg := w.ProposeBylaw("tithe"); !strings.Contains(msg, "next moot") {
		t.Fatalf("proposing: %q", msg)
	}
	for _, a := range w.householdHeads() {
		a.NPC.Tr.Generous = 1
	}
	toYearSeason(w, w.Year()+1, 0)
	w.DayOffset += 3
	// each household votes its own way (generous ones mostly for); the
	// moot goes by the count
	yes, heads := 0, w.householdHeads()
	for _, v := range heads {
		v.NPC.Tr.Generous = 1
		if w.favoursBylaw(v, "tithe") {
			yes++
		}
	}
	w.holdMoot()
	if vp.Laws["tithe"] != (yes*2 > len(heads)) {
		t.Fatalf("the moot went against its own count: %d of %d for, tithe %v", yes, len(heads), vp.Laws["tithe"])
	}
	if !vp.Laws["tithe"] {
		vp.Laws["tithe"] = true // (this year's households said no; carry on with it in force)
	}
	// the tithe goes to the works on the first day of the week
	wk := w.currentWork()
	before, _ := wk.total()
	for w.WeekDay() != 0 {
		w.DayOffset++
	}
	vp.Elder = p.ID
	w.politicsDay()
	if after, _ := wk.total(); after <= before && !wk.Done {
		t.Fatal("the tithe gave nothing to the works")
	}
	// choosing the next work
	vp.WorkFirst = "flowers"
	if cw := w.currentWork(); cw == nil || cw.Key != "flowers" {
		t.Fatalf("the council's choice wasn't taken up: %v", cw)
	}
}

// LIFE §103: surveyed plots, bought or leased, inherited; leave to build
// on the common.
func TestLandAndLeave(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	vp := w.pol()
	if len(vp.Plots) < 2 {
		t.Fatalf("only %d plots surveyed", len(vp.Plots))
	}
	pl := vp.Plots[0]
	// the common needs leave
	var common [2]int
	found := false
	for y := 20; y < 70 && !found; y++ {
		for x := 30; x < 95 && !found; x++ {
			if w.villageCommon(x, y) && w.Over.At(x, y) == TGrass {
				common, found = [2]int{x, y}, true
			}
		}
	}
	if !found || !strings.Contains(w.buildLeave(common[0], common[1]), "leave") {
		t.Fatal("building on the common needs no leave")
	}
	if !strings.Contains(w.buildLeave(pl.X+1, pl.Y+1), "buy or lease") {
		t.Fatal("someone else's plot was free to build on")
	}
	p.Coins = 500
	if msg := w.BuyPlot(pl, false); pl.Owner != p.ID || !strings.Contains(msg, "stakes") {
		t.Fatalf("buying: %q", msg)
	}
	if w.buildLeave(pl.X+1, pl.Y+1) != "" {
		t.Fatal("you can't build on your own plot")
	}
	stakes := 0
	for _, o := range w.Over.Objects {
		if o.Name == "Boundary stake" {
			stakes++
		}
	}
	if stakes < 3 {
		t.Fatalf("%d boundary stakes", stakes)
	}
	// a lease, and its rent
	pl2 := vp.Plots[1]
	w.BuyPlot(pl2, true)
	coins := p.Coins
	w.DayOffset += DaysPerSeason
	w.politicsDay()
	if p.Coins != coins-pl2.Rent || pl2.Owner != p.ID {
		t.Fatal("the season's rent wasn't paid")
	}
	p.Coins = 0
	w.DayOffset += DaysPerSeason
	w.politicsDay()
	if pl2.Owner != 0 {
		t.Fatal("an unpaid lease didn't lapse")
	}
	// the council's leave
	p.Coins = 50
	for _, id := range append([]int{vp.Elder}, vp.Council...) {
		if a := w.actorByID(id); a != nil {
			a.NPC.R(p.ID).Aff = 40
		}
	}
	if msg := w.AskLeave(); !vp.Leave[p.ID] {
		t.Fatalf("no leave: %q", msg)
	}
	if w.buildLeave(common[0], common[1]) != "" {
		t.Fatal("leave given, still refused")
	}
	// it all survives a save, stakes and all
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if w.pol().Plots[0].Owner != w.Player.ID || !w.pol().Leave[w.Player.ID] {
		t.Fatal("the plot or the leave was lost in the save")
	}
	stakes = 0
	for _, o := range w.Over.Objects {
		if o.Name == "Boundary stake" {
			stakes++
		}
	}
	if stakes < 3 {
		t.Fatal("the stakes were lost in the save")
	}
}

// LIFE §101, §104: the realm's governments, governors, laws, pacts,
// unions and divisions, over a century.
func TestRealmPolitics(t *testing.T) {
	w := GenerateWorld(777)
	if w.Realm == nil {
		t.Skip("no realm")
	}
	r := w.Realm
	gov0 := map[string]string{}
	for _, k := range r.Kingdoms {
		gov0[k.Name] = k.Gov
	}
	w.Prehistory(150)
	kinds := map[string]int{}
	for _, p := range r.Pacts {
		kinds[p.Kind]++
		if p.Envoy == "" {
			t.Fatal("a pact with no envoy")
		}
	}
	if kinds["trade"] == 0 || kinds["treaty"]+kinds["alliance"]+kinds["road"] == 0 {
		t.Fatalf("a century and a half of diplomacy: %v", kinds)
	}
	laws, governed := 0, 0
	for _, k := range r.Kingdoms {
		laws += len(k.Laws)
	}
	for _, s := range r.Settlements {
		if s.Governor != "" && r.governorOf(s) != "" {
			governed++
		}
	}
	if laws == 0 || governed == 0 {
		t.Fatalf("laws %d, governed towns %d", laws, governed)
	}
	founded := 0
	for _, f := range r.Foundings {
		if f.Fate == "founded" {
			founded++
			if f.Rules == "" || f.Ended-f.Began < 10 {
				t.Fatalf("%s was founded in %d days, with rules %q", f.Name, f.Ended-f.Began, f.Rules)
			}
		}
	}
	if founded == 0 {
		t.Fatal("no place was founded in a century and a half")
	}
	// a trade agreement lifts the toll
	var a, b *Settlement
	for _, s := range r.Settlements {
		if !s.Abandoned && !s.Free {
			if a == nil {
				a = s
			} else if s.Kingdom != a.Kingdom && b == nil {
				b = s
			}
		}
	}
	if a != nil && b != nil {
		day := r.LastDay
		had := r.hasPact("trade", a.Kingdom, b.Kingdom, day)
		r.Pacts = append(r.Pacts, &Pact{Kind: "trade", A: a.Kingdom, B: b.Kingdom, Day: day, Envoy: "x"})
		if r.toll(a, b, day) != 1 {
			t.Fatal("a trade agreement left the toll")
		}
		if !had {
			r.Pacts = r.Pacts[:len(r.Pacts)-1]
			if r.toll(a, b, day) >= 1 {
				t.Fatal("no toll at a border without an agreement")
			}
		}
	}
	// governments can change with circumstances
	k := r.Kingdoms[0]
	k.Fallen, k.Gov, k.Stability = false, "kingdom", 10
	w.changeGov(k, r.LastDay, w.realmRand(1))
	if k.Gov != "council" {
		t.Fatalf("a failing monarchy became %q", k.Gov)
	}
	_ = gov0
}

// LIFE §104: a kingdom divides in peace; two crowns unite by consent.
func TestUnionAndPartition(t *testing.T) {
	w := GenerateWorld(777)
	r := w.Realm
	if r == nil || len(r.Kingdoms) < 2 {
		t.Skip("no realm")
	}
	k := r.Kingdoms[0]
	n0 := len(r.Kingdoms)
	// give it towns enough to divide
	cnt := 0
	for _, s := range r.Settlements {
		if s.Kingdom == k.Name && !s.Abandoned {
			cnt++
		}
	}
	if cnt < 4 {
		t.Skip("too few towns to divide")
	}
	w.partition(k, 1, w.realmRand(5))
	if len(r.Kingdoms) != n0+1 {
		t.Fatal("no new principality")
	}
	nk := r.Kingdoms[len(r.Kingdoms)-1]
	split := 0
	for _, s := range r.Settlements {
		if s.Kingdom == nk.Name {
			split++
		}
	}
	if split < 2 || !r.hasPact("treaty", k.Name, nk.Name, 2) || r.S(nk.Capital) == nil {
		t.Fatalf("the division: %d towns, treaty %v", split, r.hasPact("treaty", k.Name, nk.Name, 2))
	}
	// and they unite again, by consent
	r.Wars = nil
	w.unite(k, nk, 3, w.realmRand(6))
	for _, s := range r.Settlements {
		if s.Kingdom == nk.Name && !nk.Fallen {
			t.Fatal("the union left towns behind")
		}
	}
	if !nk.Fallen && !k.Fallen {
		t.Fatal("no crown gave way in the union")
	}
}

// LIFE §102: the player founds a place, stage by stage, never all at once;
// and carries a crown's letter as envoy.
func TestPlayerFoundsAPlace(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	r := w.Realm
	kb := r.S("Kingsbridge")
	if kb == nil {
		t.Skip("no Kingsbridge")
	}
	p.P.Away = kb.Name
	p.Coins = 1000
	if msg := w.BeginFounding(kb); w.playerFounding() != nil {
		t.Fatalf("a nobody was granted crown land: %q", msg)
	}
	if p.P.Fame == nil {
		p.P.Fame = map[string]float64{}
	}
	p.P.Fame["Hearthmoor"] = 10
	msg := w.BeginFounding(kb)
	f := w.playerFounding()
	if f == nil {
		t.Fatalf("no founding: %q", msg)
	}
	n0 := len(r.Settlements)
	// nothing is built at once
	if r.S(f.Name) != nil || len(r.Settlements) != n0 {
		t.Fatal("a village appeared the moment it was named")
	}
	// without means, a week's work goes nowhere
	w.WorkAtFounding(g, f)
	if f.Stage > 1 {
		t.Fatal("built shelters with no tools or timber")
	}
	for i := 0; i < 3; i++ {
		w.FundFounding(f, 20)
	}
	for i := 0; i < 8; i++ {
		w.RecruitSettlers(f)
	}
	for i := 0; i < 20 && f.Fate == ""; i++ {
		w.WorkAtFounding(g, f)
	}
	if f.Fate != "founded" {
		t.Fatalf("twenty weeks' work and still %s", f.stageName())
	}
	s := r.S(f.Name)
	if s == nil || !s.PlayerFounded || s.Founder != p.Name || s.Kind != "hamlet" {
		t.Fatal("the new place isn't on the map as yours")
	}
	// an envoy's letter
	p.P.Away = kb.Name
	if msg := w.OfferAsEnvoy(kb); p.P.Envoy == nil {
		t.Fatalf("no letter to carry: %q", msg)
	}
	court := p.P.Envoy.Court
	p.P.Away = court
	coins := p.Coins
	if msg := w.DeliverLetter(); !p.P.Envoy.Done || p.Coins <= coins {
		t.Fatalf("delivering: %q", msg)
	}
	p.P.Away = ""
}
