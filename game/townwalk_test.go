package game

import (
	"encoding/json"
	"strings"
	"testing"
)

// abroadIn: the player arrived in a town, at the inn yard.
func abroadIn(t *testing.T, g *Game, s *Settlement) {
	t.Helper()
	p := g.W.Player
	p.P.Away = s.Name
	g.W.parkPlayer()
}

// townFind: the first object in the streets for a place.
func townFind(m *Map, tag string) *Object {
	for _, o := range m.Objects {
		if o.Town == tag {
			return o
		}
	}
	return nil
}

// reach: whether you can walk from where you stand to beside an object.
func reach(w *World, p *Actor, o *Object) bool {
	sx, sy := p.TileXY()
	for _, d := range [][2]int{{0, 0}, {0, 1}, {0, -1}, {1, 0}, {-1, 0}, {1, 1}, {-1, 1}} {
		gx, gy := o.TX+d[0], o.TY+d[1]
		if !p.Map.Walkable(gx, gy) {
			continue
		}
		if path := w.FindPath(p, p.Map, sx, sy, gx, gy, nil); len(path) > 0 || (sx == gx && sy == gy) {
			return true
		}
	}
	return false
}

// You can walk the streets of a town you've travelled to: they're laid
// out from what the realm knows of it (its market's goods, its physician,
// its guilds, its sanitation), every place in them is reached on foot and
// does what the town's menu does; the town's custom about the body's needs
// is put to you; the walk survives a save; and the gate (or the coach
// leaving) takes you back.
func TestWalkAboutATown(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.arenasSet()
	ec := w.econ()
	var s *Settlement
	for _, st := range w.Realm.Settlements {
		if !st.Home && !st.Abandoned && st.Kind == "town" && ec.Markets[st.Name] != nil {
			s = st
			break
		}
	}
	if s == nil {
		t.Skip("no market town")
	}
	s.Works = 2
	abroadIn(t, g, s)
	// the inn yard offers the streets
	var walk func(*Game) bool
	m0 := &JourneyMenu{}
	w.townOptions(g, func(l string, f func(*Game) bool) {
		if strings.HasPrefix(l, "Walk about the streets of "+s.Name) {
			walk = f
		}
	}, m0)
	if walk == nil {
		t.Fatal("no way out into the streets")
	}
	if !walk(g) || !w.walkingTown() {
		t.Fatalf("not walking the streets: %s", m0.msg)
	}
	m := p.Map
	if m.ID != townMapID || p.Invisible != 0 || m.Name != s.Name {
		t.Fatal("not in the town, or not to be seen")
	}
	// it's a town: houses, and the places it keeps
	houses := 0
	for _, b := range m.Facades {
		if b.Kind == BHouse {
			houses++
		}
	}
	if houses < 8 {
		t.Fatalf("a town of %d houses", houses)
	}
	for _, tag := range []string{"gate", "inn", "notices", "physician", "coach", "market", "privy", "bath"} {
		o := townFind(m, tag)
		if o == nil {
			t.Fatalf("no %s in the streets", tag)
		}
		if !reach(w, p, o) {
			t.Fatalf("can't walk to the %s (%s at %d,%d)", tag, o.Name, o.TX, o.TY)
		}
		if w.objectAction(p, o) == "" && tag != "privy" {
			t.Fatalf("nothing to do at the %s", tag)
		}
	}
	// people in the streets, going about, who'll tell you about the town
	if len(w.townFolk) < 3 {
		t.Fatalf("%d people about at midday in a town", len(w.townFolk))
	}
	f := w.townFolk[0]
	fx, fy := f.X, f.Y
	moved := false
	for i := 0; i < 1800 && !moved; i++ {
		w.townTick()
		moved = w.townFolk[0] == f && dist(fx, fy, f.X, f.Y) > 2*TS
	}
	if !moved {
		t.Fatal("the townsfolk stand still")
	}
	if !f.Map.Walkable(f.TileXY()) {
		t.Fatal("someone walked into a wall")
	}
	if said := w.AskFolk(p, f); !strings.HasPrefix(said, capFirst(f.Name)+": \"") {
		t.Fatalf("asked: %q", said)
	}
	if again := w.AskFolk(p, f); !strings.Contains(again, "all they know") {
		t.Fatalf("asked twice: %q", again)
	}
	// the market's stalls are its own goods
	stalls := 0
	for _, o := range m.Objects {
		if o.Town == "market" && strings.HasSuffix(o.Name, " stall") {
			stalls++
			g := strings.ToLower(strings.TrimSuffix(o.Name, " stall"))
			if _, ok := ec.Markets[s.Name].Stock[g]; !ok {
				t.Fatalf("a %s stall at a market that doesn't trade it", g)
			}
		}
	}
	if stalls == 0 {
		t.Fatal("a market with no stalls")
	}
	// the stall opens the market; the inn, only the inn's business
	if r := w.UseObject(p, townFind(m, "market")); r != "town:market" {
		t.Fatalf("the stall: %q", r)
	}
	g.openTownPlace("market")
	jm, _ := g.UI.top().(*JourneyMenu)
	if jm == nil {
		t.Fatal("no market menu")
	}
	jm.Update(g)
	buy := false
	for _, l := range jm.l.items {
		buy = buy || strings.HasPrefix(l, "Buy ")
	}
	if !buy || jm.l.items[len(jm.l.items)-1] != "Back to the street" {
		t.Fatalf("the market from the street: %v", jm.l.items)
	}
	g.UI.close(g.UI.top())
	inn := &JourneyMenu{place: "inn"}
	var labels []string
	w.townOptions(g, func(l string, f func(*Game) bool) { labels = append(labels, l) }, inn)
	all := strings.Join(labels, "|")
	if !strings.Contains(all, "The inn: a bed") || strings.Contains(all, "notices") || strings.Contains(all, "Walk about") || !strings.Contains(all, "Back to the street") {
		t.Fatalf("at the inn: %v", labels)
	}
	// a well to drink at
	p.P.Needs.Thirst = 20
	if w.UseObject(p, townFind(m, "well")); p.P.Needs.Thirst != 100 {
		t.Fatal("the well doesn't quench")
	}
	// the custom: drains, so the watch fines anyone fouling the street
	w.Clock = float64(w.dayIndex())*1440 + 12*60
	p.Coins = 50
	fined := false
	for i := 0; i < 40 && !fined; i++ {
		p.P.Relief = 80
		msg := w.RelieveHere(p)
		fined = strings.Contains(msg, "the watch")
		w.Clock += 7
	}
	if !fined || p.Coins >= 50 {
		t.Fatal("fouled a town's streets at noon and nobody minded")
	}
	// the privy is the proper place
	pv := townFind(m, "privy")
	p.X, p.Y = pv.X, pv.Y+TS
	p.P.Relief = 80
	if msg := w.RelieveHere(p); !strings.Contains(msg, "privy") || p.P.Relief != 0 {
		t.Fatalf("at the privy: %s", msg)
	}
	// the bathhouse
	p.P.Needs.Hygiene = 10
	coins := p.Coins
	if msg := w.UseObject(p, townFind(m, "bath")); p.P.Needs.Hygiene != 100 || p.Coins != coins-bathFee || !strings.Contains(msg, "Hot water") {
		t.Fatalf("the bath: %s", msg)
	}
	w.wantSkip = 0
	// a save while walking keeps you in the town, where you stood
	p.X, p.Y = m.townSpawn[0]+3*TS, m.townSpawn[1]
	where := [2]float64{p.X, p.Y}
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := sd.Tiles[townMapID]; ok {
		t.Fatal("the streets were saved")
	}
	raw, _ := json.Marshal(sd)
	var back SaveData
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(&back); err != nil {
		t.Fatal(err)
	}
	w, p = g.W, g.W.Player
	g.departureTick()
	if !w.walkingTown() || p.X != where[0] || p.Y != where[1] || w.Maps[townMapID].Name != s.Name {
		t.Fatalf("after loading: walking %v at %.0f,%.0f", w.walkingTown(), p.X, p.Y)
	}
	if g.UI.top() != nil {
		t.Fatal("the town's menu opened over the streets")
	}
	// out by the gate: back to the inn yard and its menu
	if r := w.UseObject(p, townFind(p.Map, "gate")); r != "" || w.walkingTown() || w.Maps[townMapID] != nil {
		t.Fatal("still in the streets after the gate")
	}
	if p.Map != w.Over || p.Invisible < 1e6 || p.P.Away != s.Name {
		t.Fatal("not back at the inn yard")
	}
	g.departureTick()
	if top, _ := g.UI.top().(*JourneyMenu); top == nil {
		t.Fatal("the town's menu didn't open at the inn yard")
	}
	g.UI.close(g.UI.top())
	// in the streets when the coach goes: you're on it
	w.WalkTown()
	if !w.walkingTown() {
		t.Fatal("couldn't walk again")
	}
	var sv *Passage
	for _, x := range w.servicesFrom(s.Name) {
		sv = x
		break
	}
	if sv == nil {
		t.Skip("no passage from " + s.Name)
	}
	p.Coins = 200
	w.BookPassage(sv)
	if p.P.Booking == nil {
		t.Fatal("couldn't book")
	}
	w.Clock = float64(p.P.Booking.Day-w.DayOffset)*1440 + float64(sv.Hour)*60 + 1
	g.departureTick()
	if p.P.Journey == nil || w.walkingTown() || w.Maps[townMapID] != nil || p.P.Walking != "" {
		t.Fatal("left on the coach still walking the streets")
	}
}

// The town's custom is its own: pits, privies, drains with a bathhouse,
// or conduits with fountains and public latrines; a hamlet of pits shrugs
// at what a town of drains fines.
func TestTownCustoms(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var s *Settlement
	for _, st := range w.Realm.Settlements {
		if !st.Home && !st.Abandoned && (st.Kind == "village" || st.Kind == "hamlet") {
			s = st
			break
		}
	}
	if s == nil {
		t.Skip("no village")
	}
	want := map[int][]string{0: {"pit"}, 1: {"privy"}, 2: {"privy", "bath"}, 3: {"privy", "fountain", "latrine"}}
	not := map[int][]string{0: {"privy", "bath"}, 1: {"pit", "bath"}, 2: {"pit", "latrine"}, 3: {"pit"}}
	for works := 0; works <= 3; works++ {
		s.Works = works
		abroadIn(t, g, s)
		if msg := w.WalkTown(); !w.walkingTown() {
			t.Fatal(msg)
		}
		m := p.Map
		for _, tag := range want[works] {
			if townFind(m, tag) == nil {
				t.Fatalf("sanitation %d: no %s", works, tag)
			}
		}
		for _, tag := range not[works] {
			if townFind(m, tag) != nil {
				t.Fatalf("sanitation %d: a %s", works, tag)
			}
		}
		if works == 0 {
			pit := townFind(m, "pit")
			if !reach(w, p, pit) {
				t.Fatal("can't get to the pits")
			}
			p.X, p.Y = pit.X, pit.Y
			p.P.Bowel = 80
			if msg := w.RelieveHere(p); !strings.Contains(msg, "latrine pit") {
				t.Fatalf("at the pit: %s", msg)
			}
			// in the lane, where there are only pits: no fine
			p.X, p.Y = m.townSpawn[0], m.townSpawn[1]
			coins := p.Coins
			w.Clock = float64(w.dayIndex())*1440 + 12*60
			for i := 0; i < 20; i++ {
				p.P.Relief = 80
				w.RelieveHere(p)
				w.Clock += 7
			}
			if p.Coins != coins {
				t.Fatal("fined in a place of pits")
			}
		}
		w.leaveStreets()
	}
}

// Fighting grounds are built to be walked: a colosseum has its outer wall,
// gates, cells, a concourse with stalls, stairs up to the seating, the
// royal box and the sand; you can climb to a seat and sit, and get down to
// the sand by the fighters' gate. One still going up is a partial ring of
// stone with the masons' yard, and its board says how far along it is,
// and why it stopped if it has. The other grounds stand as their kind.
func TestWalkTheColosseum(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.arenasSet()
	var s *Settlement
	for _, k := range w.Realm.Kingdoms {
		if c := w.Realm.S(k.Capital); c != nil && !c.Home && !c.Abandoned {
			s = c
			break
		}
	}
	if s == nil {
		t.Skip("no capital abroad")
	}
	s.Arena, s.ArenaWork, s.Works = "colosseum", 0, 3
	abroadIn(t, g, s)
	if msg := w.WalkTown(); !w.walkingTown() {
		t.Fatal(msg)
	}
	m := p.Map
	count := map[Tile]int{}
	raised := 0
	for i, tt := range m.T {
		count[tt]++
		if tt == TFloorStone && m.Height[i] == 1 {
			raised++
		}
	}
	if count[TRock] < 40 || raised < 60 || count[TSand] < 30 || count[TStairs] < 4 {
		t.Fatalf("not a colosseum: wall %d, seating %d, sand %d, stairs %d", count[TRock], raised, count[TSand], count[TStairs])
	}
	gard := false
	for _, o := range m.Objects {
		gard = gard || o.Town == "latrine" && strings.Contains(o.Name, "garderobe")
	}
	if !gard {
		t.Fatal("a capital of conduits with no garderobe at its court")
	}
	for _, tag := range []string{"royalbox", "cells", "arena"} {
		if townFind(m, tag) == nil {
			t.Fatalf("no %s", tag)
		}
	}
	var seat *Object
	seats, stalls := 0, 0
	for _, o := range m.Objects {
		if o.Kind == OBench && o.Name == "Seat in the stands" {
			seats++
			if seat == nil {
				seat = o
			}
		}
		if o.Town == "market" && o.Name == "Food stall" {
			stalls++
		}
	}
	if seats < 8 || stalls == 0 {
		t.Fatalf("%d seats, %d stalls", seats, stalls)
	}
	// up the stairs to a seat, and sit
	if !reach(w, p, seat) {
		t.Fatal("can't climb to the seats")
	}
	p.X, p.Y = seat.X, seat.Y+TS
	if w.UseObject(p, seat); p.Seat != seat {
		t.Fatal("can't sit in the stands")
	}
	w.StandUp(p)
	// down to the sand by the gates
	p.X, p.Y = m.townSpawn[0], m.townSpawn[1]
	sx, sy := p.TileXY()
	sand := false
	for i, tt := range m.T {
		if tt == TSand {
			if path := w.FindPath(p, m, sx, sy, i%m.W, i/m.W, nil); len(path) > 0 {
				sand = true
			}
			break
		}
	}
	if !sand {
		t.Fatal("can't get down to the sand")
	}
	if l := w.cellsLine(s); !strings.Contains(l, "Empty today") {
		t.Fatalf("the cells: %s", l)
	}
	// its own buildings: the office, the ticket office, the surgeon, the
	// armoury and a training yard with posts to practise at
	for _, tag := range []string{"arena", "tickets", "surgeon", "armoury"} {
		if o := townFind(m, tag); o == nil || !reach(w, p, o) {
			t.Fatalf("no way to the %s", tag)
		}
	}
	posts := 0
	for _, o := range m.Objects {
		if o.Kind == OTrainingPost && reach(w, p, o) && w.objectAction(p, o) != "" {
			posts++
		}
	}
	if posts == 0 {
		t.Fatal("no training yard")
	}
	p.HP, p.Coins = p.MaxHP/2, 10
	if msg := w.UseObject(p, townFind(m, "surgeon")); p.HP != p.MaxHP || p.Coins != 10-surgeonFee {
		t.Fatalf("the surgeon: %s", msg)
	}
	w.leaveStreets()
	// half-built, and stopped
	s.Arena, s.ArenaWork, s.ArenaPaused, s.ArenaBegun = "", 0.4, true, w.dayIndex()-400
	w.WalkTown()
	m = p.Map
	rock := 0
	for _, tt := range m.T {
		if tt == TRock {
			rock++
		}
	}
	if rock == 0 || rock > count[TRock] {
		t.Fatalf("a colosseum 40%% raised has %d stones of a finished one's %d", rock, count[TRock])
	}
	if b := townFind(m, "works"); b == nil || !strings.Contains(w.worksBoard(s), "40%") || !strings.Contains(w.worksBoard(s), "stopped") {
		t.Fatal("no board, or it doesn't say how far or why it stopped")
	}
	w.leaveStreets()
	// every other kind of ground stands as its kind
	for _, kind := range []string{"sparring ground", "wooden fighting ring", "tourney field", "royal tourney ground", "small arena", "fighting pit"} {
		s.Arena, s.ArenaWork, s.ArenaPaused = kind, 0, false
		w.WalkTown()
		m = p.Map
		sign := townFind(m, "arena")
		if sign == nil || !reach(w, p, sign) {
			t.Fatalf("%s: no way to its keeper", kind)
		}
		fences, benches, tents := 0, 0, 0
		for _, o := range m.Objects {
			switch {
			case o.Kind == OFence:
				fences++
			case o.Kind == OBench && o.Name == "Bench in the stands":
				benches++
			case o.Name == "Pavilion":
				tents++
			}
		}
		switch kind {
		case "tourney field", "royal tourney ground":
			if fences < 10 || tents < 2 || benches < 4 {
				t.Fatalf("%s: barrier %d, pavilions %d, stands %d", kind, fences, tents, benches)
			}
			if kind == "royal tourney ground" && townFind(m, "royalbox") == nil {
				t.Fatal("no royal stand")
			}
		case "wooden fighting ring", "small arena":
			if fences < 15 || benches < 2 {
				t.Fatalf("%s: ring %d, benches %d", kind, fences, benches)
			}
		case "fighting pit":
			stairs := 0
			for _, tt := range m.T {
				if tt == TStairs {
					stairs++
				}
			}
			if stairs < 2 {
				t.Fatal("no way up to the pit's walk")
			}
		}
		w.leaveStreets()
	}
}

// On the road, at the night's stop, you can get down and walk about it:
// what the road's traffic has built stands there and does its job (water
// at the spring or well, the guide post's days, supper at the inn, the
// stables beside it, food at the market), and the coach waits in the road
// to take you back to the journey.
func TestStretchYourLegsOnTheRoad(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var sv *Passage
	for _, x := range w.services() {
		if x.Kind == "coach" || x.Kind == "caravan" || x.Kind == "wagon" {
			sv = x
			break
		}
	}
	if sv == nil {
		t.Skip("no road service")
	}
	rt := w.route(sv.From, sv.To)
	rt.Built = nil
	for _, x := range roadside {
		rt.Built = append(rt.Built, x.name)
	}
	p.P.Away = sv.From
	w.parkPlayer()
	w.beginJourney(sv)
	j := p.P.Journey
	want := map[string]string{"campsite": "road:water", "well": "road:water", "guide post": "road:guide", "roadside inn": "road:inn", "stables": "road:stables", "market": "road:market", "shelter": "road:shelter"}
	for day := 0; day < len(j.Stops); day++ {
		j.Day = day
		stop := w.roadsideStop(j)
		var label string
		var get func(*Game) bool
		w.journeyOptions(g, j, func(l string, f func(*Game) bool) {
			if strings.HasPrefix(l, "Get down") {
				label, get = l, f
			}
		}, &JourneyMenu{})
		if get == nil {
			t.Fatalf("no getting down at %s", stop)
		}
		_ = label
		if !get(g) || !w.walkingTown() {
			t.Fatalf("not walking at %s", stop)
		}
		m := p.Map
		for k, tag := range want {
			if strings.Contains(stop, k) && townFind(m, tag) == nil {
				t.Fatalf("%s: no %s", stop, tag)
			}
		}
		if strings.Contains(stop, "campsite") && townFind(m, "road:guide") != nil {
			t.Fatal("tonight's stop has every stop's things")
		}
		aboard := townFind(m, "road:aboard")
		if aboard == nil || !reach(w, p, aboard) {
			t.Fatal("can't get back to the coach")
		}
		if o := townFind(m, "road:water"); o != nil {
			p.P.Needs.Thirst = 10
			if w.UseObject(p, o); p.P.Needs.Thirst != 100 {
				t.Fatal("no water at the water")
			}
		}
		if o := townFind(m, "road:guide"); o != nil {
			if s := w.UseObject(p, o); !strings.Contains(s, j.To) || !strings.Contains(s, "more day") {
				t.Fatalf("the guide post: %s", s)
			}
		}
		if o := townFind(m, "road:market"); o != nil {
			p.Coins = 10
			if w.UseObject(p, o); p.Inv.Count(IBread) == 0 || p.Coins != 8 {
				t.Fatal("bought nothing at the market")
			}
		}
		if o := townFind(m, "road:shelter"); o != nil {
			p.P.Needs.Energy = 10
			if w.UseObject(p, o); p.P.Needs.Energy <= 10 || w.wantSkip != 60 {
				t.Fatal("no rest in the shelter")
			}
			w.wantSkip = 0
		}
		if o := townFind(m, "road:inn"); o != nil {
			p.Coins, p.P.Needs.Hunger = 10, 20
			if w.UseObject(p, o); p.P.Needs.Hunger <= 20 || p.Coins != 8 {
				t.Fatal("no supper at the inn")
			}
		}
		if day == 1 {
			// a save at the stop keeps you there
			sd, err := g.buildSave()
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := json.Marshal(sd)
			var back SaveData
			json.Unmarshal(raw, &back)
			if err := g.loadSave(&back); err != nil {
				t.Fatal(err)
			}
			w, p = g.W, g.W.Player
			j = p.P.Journey
			g.departureTick()
			if !w.walkingTown() || p.P.Journey == nil {
				t.Fatal("lost the stop in the save")
			}
			aboard = townFind(p.Map, "road:aboard")
		}
		w.UseObject(p, aboard)
		if w.walkingTown() || p.P.Journey == nil || p.Map != w.Over {
			t.Fatal("not back aboard")
		}
	}
}

// A ferry's landing can be walked while you wait: the shore, the jetty
// over the water, the ferry at its end, the ferryman's hut and his bell.
func TestWaitAtTheFerryLanding(t *testing.T) {
	g := newTestGame(t)
	w := GenerateWorld(7) // a realm with lakes and inlets to cross
	w.SpawnRoster()
	w.Clock = 6.5 * 60
	pd := NewPlayerData()
	pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
	w.NewPlayer("Tester", pd)
	g.W = w
	p := w.Player
	var sv *Passage
	for _, x := range w.services() {
		if x.Kind == "ferry" {
			sv = x
			break
		}
	}
	if sv == nil {
		t.Fatal("no ferry in a realm of lakes")
	}
	p.P.Away = sv.From
	w.parkPlayer()
	w.beginJourney(sv)
	var get func(*Game) bool
	w.journeyOptions(g, p.P.Journey, func(l string, f func(*Game) bool) {
		if strings.HasPrefix(l, "Get down") {
			get = f
		}
	}, &JourneyMenu{})
	if get == nil || !get(g) || !w.walkingTown() {
		t.Fatal("can't walk about the landing")
	}
	m := p.Map
	water, jetty := 0, 0
	for _, tt := range m.T {
		if tt.IsWater() {
			water++
		}
		if tt == TBridge {
			jetty++
		}
	}
	if water < 100 || jetty < 6 || len(m.Facades) != 1 {
		t.Fatalf("not a landing: water %d, jetty %d, buildings %d", water, jetty, len(m.Facades))
	}
	bell, ferry := townFind(m, "road:bell"), townFind(m, "road:aboard")
	if bell == nil || ferry == nil || !reach(w, p, bell) {
		t.Fatal("no bell or no ferry")
	}
	if msg := w.UseObject(p, bell); !strings.Contains(msg, firstName(sv.Operator)) {
		t.Fatalf("the bell: %s", msg)
	}
	// out along the jetty to the ferry
	sx, sy := p.TileXY()
	if path := w.FindPath(p, m, sx, sy, 20, 18, nil); len(path) == 0 {
		t.Fatal("can't walk out along the jetty")
	}
	w.UseObject(p, ferry)
	if w.walkingTown() || p.P.Journey == nil {
		t.Fatal("not back with the crossing")
	}
}
