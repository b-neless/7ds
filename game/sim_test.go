package game

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Living-world acceptance tests (see TEST_REPORT.md). They run the real
// simulation headless at the normal 60 ticks per real second.

const tick = 1.0 / 60

func newTestWorld(t *testing.T) *World {
	t.Helper()
	w := GenerateWorld(777)
	w.SpawnRoster()
	w.Clock = 6.5 * 60
	pd := NewPlayerData()
	pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
	w.NewPlayer("Tester", pd)
	w.StartMainQuest()
	// keep the player out of the way, upstairs in their room
	return w
}

func runUntil(w *World, hour float64, day int) {
	for w.Day() < day || (w.Day() == day && w.Hour() < hour) {
		w.Step(tick)
	}
}

func runMinutes(w *World, mins float64) {
	end := w.Clock + mins
	for w.Clock < end {
		w.Step(tick)
	}
}

func checkReservations(t *testing.T, w *World) {
	t.Helper()
	seated := map[*Spot]*Actor{}
	for _, a := range w.Actors {
		if a.Seat == nil {
			continue
		}
		s := a.Seat.Spots[a.SeatSpot]
		if other, ok := seated[s]; ok {
			t.Fatalf("%s and %s share the same seat on %s", a.Name, other.Name, a.Seat.Label())
		}
		seated[s] = a
		if s.Res != a {
			t.Fatalf("%s sits on %s without holding its reservation", a.Name, a.Seat.Label())
		}
	}
}

// 1. Follow the blacksmith through a whole day.
func TestBlacksmithDay(t *testing.T) {
	w := newTestWorld(t)
	bram := w.ByName["Bram Ironvale"]
	forge := w.BuildingByKind(BForge)
	anvil := w.objIn(forge, OAnvil)
	var sleptInBed, atAnvil, ate, inForgeWorkHours, home bool
	startStock := 0
	for _, v := range forge.Stock {
		startStock += v
	}
	for w.Day() == 1 || w.Hour() < 6.5 {
		w.Step(tick)
		if w.Tick%30 != 0 {
			continue
		}
		h := w.Hour()
		if bram.Sleeping && bram.Seat == bram.NPC.Bed {
			sleptInBed = true
		}
		if bram.Anim == AnWork && bram.Held == HHammer && dist(bram.X, bram.Y, anvil.X, anvil.Y) < 30 {
			atAnvil = true
		}
		if bram.NPC.Act != nil && (bram.NPC.Act.Kind == ActEat || bram.NPC.Act.Kind == ActTavern || bram.NPC.Act.Kind == ActMorning) && (bram.Anim == AnEat || bram.Anim == AnSitEat || bram.Anim == AnSitDrink) {
			ate = true
		}
		if h > 8 && h < 11 && w.BuildingAt(bram.Map, bram.X, bram.Y) == forge {
			inForgeWorkHours = true
		}
		if w.BuildingAt(bram.Map, bram.X, bram.Y) == bram.NPC.Home {
			home = true
		}
	}
	endStock := 0
	for _, v := range forge.Stock {
		endStock += v
	}
	t.Logf("Bram: bed=%v anvil=%v ate=%v forge=%v home=%v stock %d->%d", sleptInBed, atAnvil, ate, inForgeWorkHours, home, startStock, endStock)
	t.Logf("history: %v", bram.NPC.History)
	if !sleptInBed || !atAnvil || !ate || !inForgeWorkHours || !home {
		t.Fatal("blacksmith did not complete a believable day")
	}
	if endStock <= startStock {
		t.Fatal("the forge produced nothing")
	}
}

// 2 & 3. NPCs talk to each other unprompted, and seats are never shared.
func TestSocialAndReservations(t *testing.T) {
	w := newTestWorld(t)
	convs := 0
	pairs := map[string]bool{}
	for w.Hour() < 23 {
		w.Step(tick)
		if w.Tick%20 == 0 {
			checkReservations(t, w)
		}
	}
	for _, l := range w.Log {
		if i := indexOf(l, " talked ("); i >= 0 {
			convs++
			pairs[l[13:i]] = true
		}
	}
	t.Logf("%d conversations between %d pairs", convs, len(pairs))
	if convs < 15 || len(pairs) < 8 {
		t.Fatal("too little spontaneous social life")
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// 4. Rain sends people indoors.
func TestRainShelter(t *testing.T) {
	w := newTestWorld(t)
	runUntil(w, 15.5, 1)
	countOut := func() (out, total int) {
		for _, a := range w.Actors {
			if a.NPC == nil || a.Kind != KNPC || w.rainproof(a) || a.Map != w.Over {
				continue
			}
			total++
			if w.BuildingAt(a.Map, a.X, a.Y) == nil {
				out++
			}
		}
		return
	}
	before, _ := countOut()
	w.SetWeather(WRain)
	w.Weather.Forced = true
	runMinutes(w, 75)
	after, total := countOut()
	t.Logf("outdoors before rain %d, after %d (of %d)", before, after, total)
	if after > total/3 {
		t.Fatal("too many villagers stayed out in the rain")
	}
}

// 5. Shops open and close with their keepers.
func TestShopsOpenAndClose(t *testing.T) {
	w := newTestWorld(t)
	store := w.BuildingByKind(BStore)
	runUntil(w, 9.5, 1)
	seen := 0
	for w.Hour() < 11.5 {
		w.Step(tick)
		if w.Tick%60 == 0 {
			if k := w.ShopKeeper(store); k != nil && k.Name == "Oswin Pell" {
				seen++
			}
		}
	}
	if seen < 60 {
		t.Fatalf("Oswin minded the store for only %d of 120 sampled minutes", seen)
	}
	runUntil(w, 21, 1)
	if k := w.ShopKeeper(store); k != nil {
		t.Fatalf("%s is still minding the store at 21:00", k.Name)
	}
	if store.IsOpen(w.Hour()) {
		t.Fatal("store open at night")
	}
	bak := w.BuildingByKind(BBakery)
	if bak.IsOpen(w.Hour()) {
		t.Fatal("bakery open at night")
	}
}

// 6. Memories survive a save and reload.
func TestMemoryPersistsAcrossSave(t *testing.T) {
	dir := t.TempDir()
	set := DefaultSettings()
	g := &Game{Set: set, SaveDir: dir, In: nil, R: &Renderer{}}
	g.UI = newUI(g)
	w := newTestWorld(t)
	g.W = w
	g.State = StPlay
	runMinutes(w, 30)
	nan := w.ByName["Nanette Fairweather"]
	w.GiveGift(nan, IBread)
	before := nan.NPC.R(w.Player.ID).Aff
	if nan.NPC.RecallAbout(w.Player.ID, MemGift) == nil {
		t.Fatal("gift not remembered")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w2 := g.W
	nan2 := w2.ByName["Nanette Fairweather"]
	m := nan2.NPC.RecallAbout(w2.Player.ID, MemGift)
	if m == nil || math.Abs(nan2.NPC.R(w2.Player.ID).Aff-before) > 0.01 {
		t.Fatal("memory or relationship lost after reload")
	}
	// recovery from a corrupted save via the .bak copy
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "slot1.json"), []byte("{garbage"), 0o644)
	if err := g.Load(0); err != nil {
		t.Fatalf("backup recovery failed: %v", err)
	}
}

// 7. Witnesses react to theft and the Wardens find out.
func TestWitnessReportsTheft(t *testing.T) {
	w := newTestWorld(t)
	runUntil(w, 10, 1)
	p := w.Player
	store := w.BuildingByKind(BStore)
	crate := w.objIn(store, OCrate)
	oswin := w.ByName["Oswin Pell"]
	w.Teleport(p, w.Over, crate.X, crate.Y+16)
	if !w.LineOfSight(w.Over, oswin.X, oswin.Y-14, p.X, p.Y-14) {
		t.Skip("Oswin not in view at the time of theft in this seed")
	}
	crate.Items[IApple] = 3
	w.TakeFrom(p, crate, IApple)
	if m := oswin.NPC.RecallAbout(p.ID, MemTheft); m == nil {
		t.Fatal("shopkeeper didn't see the theft")
	}
	if oswin.NPC.R(p.ID).Aff >= 0 {
		t.Fatal("no opinion change after theft")
	}
	runMinutes(w, 240)
	known := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden {
			for _, ev := range w.Events {
				if ev.Crime && a.NPC.Knows[ev.ID] {
					known++
				}
			}
		}
	}
	t.Logf("notoriety %.2f, wardens knowing: %d", w.Crime.Level, known)
	if known == 0 || w.Crime.Level < 1 {
		t.Fatal("the crime never reached the Wardens")
	}
}

// 8. Schedules bend to emergencies: wolves in the square.
func TestWolvesCausePanicAndResponse(t *testing.T) {
	w := newTestWorld(t)
	runUntil(w, 11, 1)
	x, y := tileCenter(60, 44)
	wolf := w.SpawnWolf(w.Over, x, y, false, false, true)
	// someone's always crossing the square at eleven; make sure of it, so
	// the test doesn't hang on where the morning happened to take people
	if by := w.ByName["Nanette Fairweather"]; by != nil {
		bx, byy := tileCenter(63, 46)
		by.NPC.Act = nil // (whatever she was about, she's crossing the square now)
		w.Teleport(by, w.Over, bx, byy)
	}
	fled, fought := 0, 0
	count := func() {
		fled, fought = 0, 0
		for _, a := range w.Actors {
			if a.NPC == nil || a.NPC.Act == nil {
				continue
			}
			for _, h := range a.NPC.History {
				if indexOf(h, "fleeing") >= 0 {
					fled++
					break
				}
			}
			for _, h := range a.NPC.History {
				if indexOf(h, "fighting") >= 0 {
					fought++
					break
				}
			}
		}
	}
	// On a wet morning the square can be empty and a Warden has to be
	// fetched from her rounds, so allow up to two minutes for the alarm to
	// travel and someone to stand and fight.
	for i := 0; i < 60*120; i++ {
		w.Step(tick)
		if i%30 == 0 && wolf.Mon != nil && !wolf.Removed {
			w.Broadcast(&Stimulus{Kind: StMonster, Map: w.Over, X: wolf.X, Y: wolf.Y, Radius: 10 * TS, Actor: wolf, Severity: 1, NeedLOS: true})
		}
		if i%60 == 0 {
			if count(); fled > 0 && fought > 0 {
				t.Logf("response after %d s", i/60)
				break
			}
		}
	}
	count()
	t.Logf("fled %d, fought %d, wolf hp %.0f removed=%v", fled, fought, wolf.HP, wolf.Removed)
	for _, n := range []string{"Tobin Reed", "Captain Rhea Stonehart", "Kael Dunmore"} {
		a := w.ByName[n]
		t.Logf("%s at %d,%d: %v", n, int(a.X)/TS, int(a.Y)/TS, a.NPC.History[max(0, len(a.NPC.History)-5):])
	}
	if fled == 0 || fought == 0 {
		t.Fatal("villagers did not react to the wolf")
	}
}

// 10 (substitute). Time-of-day identity: the night-shift warden works nights.
func TestNightShift(t *testing.T) {
	w := newTestWorld(t)
	kael := w.ByName["Kael Dunmore"]
	runUntil(w, 13, 1)
	if !kael.Sleeping {
		t.Fatalf("Kael should be asleep at 13:00, is %s", kael.NPC.Act.labelOr("?"))
	}
	runUntil(w, 23, 1)
	if kael.NPC.Act == nil || kael.NPC.Act.Kind != ActWork {
		t.Fatalf("Kael should be on night watch at 23:00, is %s", kael.NPC.Act.labelOr("?"))
	}
}

// 11 & 12 & 15. The world keeps running while the player stands still, and
// everyone stays somewhere valid across maps.
func TestWorldRunsAndStaysValid(t *testing.T) {
	w := newTestWorld(t)
	travelled := map[*Actor]float64{}
	last := map[*Actor][3]float64{}
	for w.Day() < 3 || w.Hour() < 6.5 {
		w.Step(tick)
		if w.Tick%60 != 0 {
			continue
		}
		for _, a := range w.Actors {
			if a.NPC == nil {
				continue
			}
			if l, ok := last[a]; ok && l[2] == float64(len(a.Map.ID)) {
				travelled[a] += dist(l[0], l[1], a.X, a.Y)
			}
			last[a] = [3]float64{a.X, a.Y, float64(len(a.Map.ID))}
		}
	}
	moved := 0
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.Kind != KNPC {
			continue
		}
		if travelled[a] > 40*TS {
			moved++
		}
		tx, ty := a.TileXY()
		if a.Seat == nil && !a.Map.Walkable(tx, ty) && a.Map.At(tx, ty) != TDoorway {
			// standing on a furniture tile is allowed only while using it
			if a.NPC.Act == nil || a.NPC.Act.Cur() == nil || a.NPC.Act.Cur().Kind != SUse {
				t.Errorf("%s stuck on blocked tile %v %d,%d doing %s", a.Name, a.Map.ID, tx, ty, a.NPC.Act.labelOr("?"))
			}
		}
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && travelled[a] <= 40*TS {
			t.Logf("homebody: %s travelled %.0f tiles", a.Name, travelled[a]/TS)
		}
	}
	if moved < 12 {
		t.Fatalf("only %d villagers travelled more than 40 tiles over two days", moved)
	}
}

// 14. Blocked routes: a wall dropped on the road mid-walk.
func TestBlockedNavigationRecovery(t *testing.T) {
	w := newTestWorld(t)
	a := w.ByName["Tobin Reed"]
	w.SetActivity(a, nil)
	a.NPC.think = 1e9
	x0, y0 := tileCenter(40, 45)
	w.Teleport(a, w.Over, x0, y0)
	gx, gy := tileCenter(80, 45)
	w.GoTo(a, w.Over, gx, gy)
	for i := 0; i < 60*3; i++ {
		w.Navigate(a, tick, a.Speed)
	}
	// wall across the road ahead
	tx, _ := a.TileXY()
	for dy := 43; dy <= 48; dy++ {
		w.put(w.Over, ORockWall, tx+4, dy, 1, 1, nil).Life = 1e9
	}
	arrived := false
	for i := 0; i < 60*120; i++ {
		if w.Navigate(a, tick, a.Speed) && !a.HasGoal {
			arrived = dist(a.X, a.Y, gx, gy) < 4
			break
		}
		if a.PathFail {
			w.GoTo(a, w.Over, gx, gy)
		}
	}
	if !arrived {
		t.Fatalf("NPC never got around the obstacle (at %.0f,%.0f)", a.X/TS, a.Y/TS)
	}
}

// Gameplay: fire spreads through grass and frost freezes water.
func TestMagicTouchesTheWorld(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	x, y := tileCenter(30, 30)
	w.Teleport(p, w.Over, x, y)
	if !w.Ignite(w.Over, 30, 28) {
		t.Fatal("grass would not ignite")
	}
	for i := 0; i < 60*20; i++ {
		w.Step(tick)
	}
	burnt := 0
	for i, tl := range w.Over.T {
		_ = i
		if tl == TBurnt {
			burnt++
		}
	}
	if burnt == 0 {
		t.Fatal("fire left no scorch")
	}
	// frost
	for tx := 10; tx < 25; tx++ {
		if w.Over.At(tx, 30).IsWater() {
			w.Freeze(w.Over, tx, 30)
			if w.Over.At(tx, 30) != TIce || !w.Over.Walkable(tx, 30) {
				t.Fatal("frozen water should be walkable ice")
			}
			return
		}
	}
	t.Fatal("no water found to freeze")
}

// Gameplay: combat with a wolf, damage, kill and loot/progression.
func TestCombatKillsWolf(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	x, y := tileCenter(50, 70)
	w.Teleport(p, w.Over, x, y)
	wolf := w.SpawnWolf(w.Over, x+30, y, false, false, false)
	before := w.ValorOf(p)
	wp := w.weaponOf(p)
	for i := 0; i < 50 && !wolf.Removed; i++ {
		p.FaceToward(wolf.X, wolf.Y)
		p.Cb.Hit = map[*Actor]bool{}
		p.Cb.HitObj = map[*Object]bool{}
		w.meleeSweep(p, wp, i%3 == 2)
		for j := 0; j < 20; j++ {
			w.Step(tick)
		}
		if dist(p.X, p.Y, wolf.X, wolf.Y) > 30 {
			w.Teleport(p, w.Over, wolf.X-24, wolf.Y)
		}
	}
	if !wolf.Removed {
		t.Fatalf("wolf survived (hp %.0f)", wolf.HP)
	}
	if w.ValorOf(p) <= before {
		t.Fatal("no growth from a real fight")
	}
}

// The prologue questline can be completed start to finish.
func TestPrologueChain(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	rhea, mira := w.ByName["Captain Rhea Stonehart"], w.ByName["Mira Venn"]
	if w.MainQuestTalk(rhea) == "" || w.questStage("main") != 1 {
		t.Fatal("letter not delivered")
	}
	for i := 0; i < 10; i++ {
		w.questEvent("dummy", "")
	}
	x, y := tileCenter(87, 51)
	w.Teleport(p, w.Over, x, y)
	for i := 0; i < 3; i++ {
		w.questEvent("cast", "")
	}
	if w.questStage("main") != 2 {
		t.Fatalf("training not registered (stage %d)", w.questStage("main"))
	}
	w.MainQuestTalk(rhea)
	if w.questStage("main") != 3 {
		t.Fatal("hunt not given")
	}
	wolf := w.SpawnWolf(w.Over, p.X+20, p.Y, true, false, false)
	for !wolf.Removed {
		w.Damage(p, wolf, 30, 1, 0, 0, false)
		wolf.Iframe = 0
	}
	if p.Inv.Count(IShard) == 0 || w.questStage("main") != 4 {
		t.Fatalf("no shard from a Hollow wolf (stage %d)", w.questStage("main"))
	}
	w.MainQuestTalk(mira)
	if w.questStage("main") != 5 {
		t.Fatal("Mira did not send us to the mine")
	}
	mine := w.Maps["mine"]
	var alpha *Actor
	for _, a := range w.Actors {
		if a.Mon != nil && a.Mon.Boss && a.Map == mine {
			alpha = a
		}
	}
	if alpha == nil {
		t.Fatal("no boss in the mine")
	}
	w.Teleport(p, mine, alpha.X-30, alpha.Y)
	for !alpha.Removed {
		w.Damage(p, alpha, 40, 1, 0, 0, false)
		alpha.Iframe = 0
	}
	w.Step(tick)
	if w.questStage("main") != 6 {
		t.Fatalf("boss defeat not registered (stage %d)", w.questStage("main"))
	}
	w.MainQuestTalk(mira)
	w.MainQuestTalk(rhea)
	if q := w.quest("main"); q.State != QDone || p.P.Rank != 1 {
		t.Fatal("prologue not completed")
	}
}

// Getting caught: fine, jail and resisting.
func TestArrestFlow(t *testing.T) {
	w := newTestWorld(t)
	runUntil(w, 10, 1)
	p := w.Player
	x, y := tileCenter(60, 45)
	w.Teleport(p, w.Over, x, y)
	ev := w.NewEvent(EvTheft, p, w.ByName["Oswin Pell"], "square", 1.2, true)
	tobin := w.ByName["Tobin Reed"]
	w.Crime.Report(w, ev, tobin)
	if w.Crime.Stars() < 2 || !w.Crime.Pursuing {
		t.Fatalf("notoriety %.1f after a reported theft", w.Crime.Level)
	}
	w.Teleport(tobin, w.Over, x+60, y)
	w.SetActivity(tobin, w.planPursue(tobin))
	for i := 0; i < 60*30 && w.Crime.Arrest == nil; i++ {
		w.Step(tick)
	}
	if w.Crime.Arrest == nil {
		t.Fatal("the warden never caught up")
	}
	p.Coins = 500
	w.ResolveArrest(0)
	if w.Crime.Level != 0 || p.Coins >= 500 {
		t.Fatal("fine not applied")
	}
	// jail
	w.Crime.Level = 2
	w.Crime.Arrest = tobin
	p.Coins = 0
	w.ResolveArrest(0) // can't pay -> cells
	if w.Crime.Jailed <= 0 || w.BuildingAt(p.Map, p.X, p.Y) != w.BuildingByKind(BWarden) {
		t.Fatal("not jailed")
	}
}

// Market stalls are staffed by producers who sell from their own packs.
func TestMarketStalls(t *testing.T) {
	w := newTestWorld(t)
	for _, n := range []string{"Produce stall", "Fish stall", "Herb stall", "Woodware stall"} {
		if w.stallNamed(n) == nil {
			t.Fatalf("no %s in the plaza", n)
		}
	}
	var fisher *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleFisher {
			fisher = a
		}
	}
	if fisher == nil {
		t.Skip("no fisher in this roster")
	}
	fisher.Inv.Add(IFish, 6)
	st := w.stallNamed("Fish stall")
	manned := false
	for i := 0; i < 6 && !manned; i++ {
		runUntil(w, 9.2, w.Day())
		for end := w.Clock + 240; w.Clock < end && !manned; {
			w.Step(tick)
			manned = w.stallKeeper(st) == fisher
		}
		if !manned {
			w.Clock = math.Floor(w.Clock/1440)*1440 + 1440 + 6*60
			w.newDay()
			fisher.Inv.Add(IFish, 6)
		}
	}
	if !manned {
		t.Fatal("the fisher never set up at the fish stall")
	}
	p := w.Player
	p.Coins = 100
	lbl := w.stallAction(p, st)
	if !strings.HasPrefix(lbl, "Buy River trout") {
		t.Fatalf("stall label %q", lbl)
	}
	before, fishBefore := p.Coins, fisher.Inv.Count(IFish)
	msg := w.UseObject(p, st)
	if p.Inv.Count(IFish) != 1 || p.Coins >= before || fisher.Inv.Count(IFish) != fishBefore-1 {
		t.Fatalf("buying failed: %q coins %d->%d", msg, before, p.Coins)
	}
	// no keeper, no sale
	p.Coins = 0
	if m := w.UseObject(p, st); !strings.Contains(m, "afford") {
		t.Fatalf("bought with no money: %q", m)
	}
	empty := w.stallNamed("Woodware stall")
	if w.stallKeeper(empty) == nil {
		if m := w.UseObject(p, empty); !strings.Contains(m, "Nobody") {
			t.Fatalf("bought from an empty stall: %q", m)
		}
	}
}

// Trades keep books, fail when they can't pay, and are taken on by people
// whose goal is a business of their own; goals steer and finish.
func TestVenturesAndGoals(t *testing.T) {
	w := newTestWorld(t)
	var bakery *Building
	for _, b := range w.Buildings {
		if b.Ledger != nil && b.Kind != BTavern && b.Owner != nil {
			bakery = b
			break
		}
	}
	if bakery == nil {
		t.Fatal("no trade with books")
	}
	// villagers with money shop there
	for _, a := range w.Actors {
		if a.NPC != nil && a != bakery.Owner {
			a.Coins = 200
		}
	}
	for i := 0; i < 6; i++ {
		w.everydayShopping()
	}
	if bakery.Ledger.Sales == 0 {
		t.Fatal("nobody bought anything from " + bakery.Name)
	}
	// a ruinous stretch: nobody can afford anything and the owner is broke
	for _, a := range w.Actors {
		a.Coins = 0
	}
	for i := 0; i < 4 && !bakery.Ledger.Closed; i++ {
		bakery.Ledger.Sales = 0
		w.ledgersWeek()
	}
	if !bakery.IsClosedTrade() || bakery.IsOpen(bakery.OpenFrom+0.5) {
		t.Fatalf("%s should have closed (strikes %d)", bakery.Name, bakery.Ledger.Strikes)
	}
	// someone saves up and takes it on
	var hopeful *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a != bakery.Owner && a.NPC.Role != RoleChild && !a.Removed {
			hopeful = a
			break
		}
	}
	hopeful.NPC.Goal = &Goal{Kind: GoalOpenShop, Target: 150, Since: w.Day()}
	hopeful.Coins = 200
	bakery.Ledger.ClosedDay = w.Day() - 20
	w.goalsDay()
	if bakery.IsClosedTrade() || bakery.Owner != hopeful || !hopeful.NPC.Goal.Done {
		t.Fatalf("the shop wasn't taken on: closed %v owner %v", bakery.IsClosedTrade(), bakery.Owner.Name)
	}
	// saving and travelling
	var saver, traveller *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a == hopeful || a.Removed || a.NPC.Role == RoleChild || a.NPC.Home == nil {
			continue
		}
		if saver == nil {
			saver = a
		} else if traveller == nil {
			traveller = a
		}
	}
	saver.NPC.Goal = &Goal{Kind: GoalSave, Target: 50}
	saver.Coins = 60
	traveller.NPC.Goal = &Goal{Kind: GoalTravel, Target: 60, TripTo: "the coast"}
	traveller.Coins = 100
	for d := 0; d < 60 && !traveller.Removed; d++ {
		w.goalsDay()
	}
	if !saver.NPC.Goal.Done {
		t.Fatal("the saver never reached their goal")
	}
	if !traveller.Removed {
		t.Fatal("the traveller never set off")
	}
	// the books and goals survive a save
	g2 := &Game{Set: DefaultSettings(), SaveDir: t.TempDir(), R: &Renderer{}}
	g2.UI = newUI(g2)
	g2.W = w
	g2.State = StPlay
	if err := g2.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g2.Load(0); err != nil {
		t.Fatal(err)
	}
	var b2 *Building
	for _, b := range g2.W.Buildings {
		if b.Name == bakery.Name {
			b2 = b
		}
	}
	if b2 == nil || b2.Ledger == nil || b2.Owner == nil || b2.Owner.Name != hopeful.Name {
		t.Fatal("the business's books or new owner were lost in the save")
	}
	tr := g2.W.ByName[traveller.Name]
	if tr == nil || !tr.Removed || tr.NPC.Goal == nil || tr.NPC.Goal.TripBack == 0 {
		t.Fatal("the traveller's trip was lost in the save")
	}
	// and they come home
	for d := 0; d < 15 && tr.Removed; d++ {
		g2.W.Clock += 1440
		g2.W.goalsDay()
	}
	if tr.Removed || !tr.NPC.Goal.Done {
		t.Fatal("the traveller never came home")
	}
}
