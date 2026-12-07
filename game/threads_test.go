package game

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// A place set up for magic: the player on open grass with someone, a
// rabbit, a crop, a candle and water near.
func threadsWorld(t *testing.T) (*World, *Actor) {
	t.Helper()
	w := newTestWorld(t)
	p := w.Player
	w.Survival = 0
	x, y := tileCenter(40, 52)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirRight
	p.AimX, p.AimY = 1, 0
	return w, p
}

// grantFull: a power with all three moves in reach and a full reserve.
func grantFull(t *testing.T, w *World, a *Actor, id int) *PowerDef {
	t.Helper()
	pw := powerByID[id]
	if pw == nil {
		t.Fatalf("no power %d", id)
	}
	if id == 147 {
		if _, err := w.makeAwakener(a); err != nil {
			t.Fatal(err)
		}
	} else if _, err := w.grantPower(a, pw, 3); err != nil {
		t.Fatal(err)
	}
	if a.P != nil {
		a.P.Mastery = 90
		a.P.Gift = giftStrong
	}
	a.MaxMP, a.MP = 500, 500
	return pw
}

func TestSevenThreadsCatalogue(t *testing.T) {
	if NumAff != 7 || AffNames[AffUnthread] != "Unthread" || AffNames[AffEmber] != "Flame" || AffNames[AffGale] != "Wind" || AffNames[AffSpark] != "Lightning" {
		t.Fatalf("the seven threads: %v", AffNames)
	}
	if len(Powers) != 69 {
		t.Fatalf("%d powers, want 69", len(Powers))
	}
	ids := map[int]bool{}
	names := map[string]bool{}
	unique := 0
	for _, p := range Powers {
		if ids[p.ID] {
			t.Fatalf("power %d twice", p.ID)
		}
		ids[p.ID] = true
		if p.Tier == 0 {
			unique++
		}
		if len(p.Aff) == 0 {
			t.Fatalf("%s has no thread", p.Name)
		}
		seen := map[string]bool{}
		for i, mv := range p.Moves {
			if mv.Name == "" || mv.Desc == "" || mv.Kit == "" || mv.Cost <= 0 && mv.Kit != "legacy" {
				t.Fatalf("%s move %d is incomplete: %+v", p.Name, i, mv)
			}
			if names[p.Name+"/"+mv.Name] {
				t.Fatalf("%s has %s twice", p.Name, mv.Name)
			}
			names[p.Name+"/"+mv.Name] = true
			sig := mv.Kit + "/" + mv.St
			if seen[sig] && mv.A == p.Moves[0].A {
				t.Fatalf("%s: two moves are the same effect (%s)", p.Name, sig)
			}
			seen[sig] = true
		}
	}
	if unique != 1 || powerByID[147].Name != "Awakening" {
		t.Fatalf("the Awakening should be the one unique power (%d unique)", unique)
	}
	// nothing ever chooses the Awakening for someone
	for af := Affinity(0); af < NumAff; af++ {
		for i := 0; i < 400; i++ {
			if id := choosePower(af, string(rune('a'+i%26))+itoa(i)); id == 147 {
				t.Fatal("a gift woke as the Awakening")
			}
		}
	}
	if n := iconsShared(); n > 0 {
		t.Fatalf("%d moves share their icon with another", n)
	}
}

// Every one of the 207 moves can be cast, and does what it does: none is
// a placeholder.
func TestEveryMoveCasts(t *testing.T) {
	for _, pw := range sortedPowers() {
		for k := 1; k <= 3; k++ {
			w, p := threadsWorld(t)
			grantFull(t, w, p, pw.ID)
			// someone, something and somewhere to cast at
			if mara := w.ByName["Marta Hollis"]; mara != nil {
				w.Teleport(mara, w.Over, p.X+TS*1.2, p.Y)
			}
			w.SpawnWild(w.Over, p.X+TS*2, p.Y+TS, WildRabbit)
			c := w.put(w.Over, OCrop, int(p.X)/TS, int(p.Y)/TS+1, 0, 0, cropArt(1, 0))
			c.Var = 1
			w.put(w.Over, OCandle, int(p.X)/TS+1, int(p.Y)/TS-1, 0, 0, nil)
			p.Inv.Add(IEmptyFlask, 2)
			p.Inv.Add(IShard, 1)
			p.P.Weapon = ISword
			p.Inv.Add(ISword, 1)
			mp := p.MP
			msg := castFull(w, p, k, 1, 0)
			if strings.Contains(msg, "hasn't been worked out") || strings.Contains(msg, "You have no power to call on") {
				t.Fatalf("%s %s: %q", pw.Name, pw.Moves[k-1].Name, msg)
			}
			if p.MP >= mp && !acceptableRefusal(msg) {
				t.Fatalf("%s %s cast nothing: %q", pw.Name, pw.Moves[k-1].Name, msg)
			}
			for i := 0; i < 30; i++ {
				w.Step(tick)
			}
		}
	}
}

// refusals a move gives when the world in front of it lacks what it needs
func acceptableRefusal(msg string) bool {
	for _, s := range []string{"no sun", "nowhere clear", "don't know anywhere", "nothing loose", "no one there", "nothing within reach", "no creatures", "nothing to mark", "nothing of yours", "There's no sky", "no one beside", "already awake", "There's nothing in", "no one to draw", "not in danger", "Nothing of yours", "no one there to", "no beaten foe"} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

func TestFlameTouchLightsACandleNotTheGrass(t *testing.T) {
	w, p := threadsWorld(t)
	grantFull(t, w, p, 1)
	tx, ty := int(p.X)/TS+1, int(p.Y)/TS
	cand := w.put(w.Over, OCandle, tx, ty, 0, 0, nil)
	fires := len(w.Fires)
	msg := w.CastMove(p, 1, 1, 0)
	if !cand.Lit {
		t.Fatalf("the candle didn't catch: %q", msg)
	}
	if len(w.Fires) != fires {
		t.Fatal("Flame Touch set the grass going")
	}
	if !p.hasFx("warmth") {
		t.Fatal("no warmth from a held flame")
	}
}

func TestWaterAndGrowth(t *testing.T) {
	w, p := threadsWorld(t)
	grantFull(t, w, p, 9) // Ocean
	p.Inv.Add(IEmptyFlask, 2)
	c := w.put(w.Over, OCrop, int(p.X)/TS, int(p.Y)/TS+1, 0, 0, cropArt(1, 0))
	c.Var = 1
	w.CastMove(p, 1, 1, 0)
	if p.Inv.Count(IWater) < 2 || !c.Lit {
		t.Fatalf("Water Bend: %d water, crop watered %v", p.Inv.Count(IWater), c.Lit)
	}
	// a grower
	var grow *PowerDef
	for _, pw := range sortedPowers() {
		if pw.Moves[1].Kit == "grow" && pw.Moves[1].A >= 1 {
			grow = pw
			break
		}
	}
	if grow == nil {
		t.Fatal("no power grows crops")
	}
	grantFull(t, w, p, grow.ID)
	before := c.Stage
	w.CastMove(p, 2, 1, 0)
	if c.Stage <= before {
		t.Fatalf("%s didn't bring the crop on (stage %d)", grow.Moves[1].Name, c.Stage)
	}
}

func TestWardsReversalsAndSkin(t *testing.T) {
	w, p := threadsWorld(t)
	foe := w.ByName["Kael Dunmore"]
	w.Teleport(foe, w.Over, p.X+20, p.Y)
	hp := p.HP
	w.addFx(p, "aegis_phys", 5, 1, p)
	w.Damage(foe, p, 20, 1, 0, 0, false)
	if p.HP != hp {
		t.Fatal("the ward let a blow through")
	}
	delete(p.Fx, "aegis_phys")
	w.addFx(p, "skin", 5, 0.5, p)
	w.Damage(foe, p, 20, 1, 0, 0, false)
	took := hp - p.HP
	if took <= 0 || took >= 20 {
		t.Fatalf("stone skin: took %.1f of 20", took)
	}
	delete(p.Fx, "skin")
	// a reversal sends magic back
	fhp := foe.HP
	w.addFx(p, "reflect", 3, 1, p)
	p.Iframe = 0
	w.Damage(foe, p, 15, 1, 0, 0, true)
	if foe.HP >= fhp {
		t.Fatal("the reversal didn't send it back")
	}
	if p.hasFx("reflect") {
		t.Fatal("a reversal answers one blow")
	}
	// two counters don't answer each other forever
	w.addFx(p, "counter", 3, 1, p)
	w.addFx(foe, "counter", 3, 1, foe)
	p.Iframe, foe.Iframe = 0, 0
	w.Damage(foe, p, 5, 1, 0, 0, false)
}

func TestStatusesChangeHowPeopleMove(t *testing.T) {
	w, p := threadsWorld(t)
	if fxSpeed(p) != 1 {
		t.Fatal("speed changed with no magic")
	}
	w.addFx(p, "haste", 5, 0.5, p)
	if fxSpeed(p) <= 1.4 {
		t.Fatal("haste")
	}
	w.addFx(p, "root", 5, 1, p)
	if fxSpeed(p) > 0.2 {
		t.Fatal("rooted, and still walking")
	}
	// statuses run out
	for i := 0; i < 60*6; i++ {
		w.Step(tick)
	}
	if p.hasFx("haste") || p.hasFx("root") {
		t.Fatal("statuses didn't run out")
	}
	// poison works a second at a time and can't touch the warded
	n := w.ByName["Marta Hollis"]
	hp := n.HP
	w.addFx(n, "poison", 3, 2, p)
	for i := 0; i < 60*4; i++ {
		w.Step(tick)
	}
	if n.HP >= hp {
		t.Fatal("poison did nothing")
	}
}

func TestWeatherMagicFades(t *testing.T) {
	w, p := threadsWorld(t)
	grantFull(t, w, p, 11) // Calamity
	w.Weather.Kind, w.Weather.Rain, w.Weather.Forced = WClear, 0, false
	if msg := w.CastMove(p, 1, 1, 0); !strings.Contains(msg, "rain") {
		t.Fatalf("Cloud Calling: %q", msg)
	}
	if w.Weather.Kind != WRain || !w.Weather.Forced {
		t.Fatal("no rain called")
	}
	for i := 0; i < 125; i++ {
		w.magicSkyTick(1)
	}
	if w.Weather.Forced {
		t.Fatal("the sky never went its own way again")
	}
}

func TestBlinkPassageAndForms(t *testing.T) {
	w, p := threadsWorld(t)
	grantFull(t, w, p, 113) // Teleportation
	x0 := p.X
	w.CastMove(p, 1, 1, 0)
	if p.X-x0 < 2*TS {
		t.Fatalf("Blink moved %.0f", p.X-x0)
	}
	// Passage: home (the player rents at the Kettle in a new world: with
	// nowhere known, it refuses)
	msg := w.CastMove(p, 2, 1, 0)
	if !strings.Contains(msg, "folds") && !strings.Contains(msg, "don't know anywhere") {
		t.Fatalf("Passage: %q", msg)
	}
	// Beast Form: drawn as a wolf, wordless
	var shift *PowerDef
	for _, pw := range sortedPowers() {
		if pw.Moves[1].Kit == "transform" {
			shift = pw
		}
	}
	grantFull(t, w, p, shift.ID)
	w.CastMove(p, 2, 1, 0)
	if formOf(p) != "wolf" {
		t.Fatalf("form %q", formOf(p))
	}
	g := &Game{W: w}
	opts := g.talkOptions(w.ByName["Marta Hollis"])
	if len(opts) == 0 || opts[0].label != "Growl" {
		t.Fatal("a wolf talks")
	}
	for i := 0; i < 61*60; i++ {
		w.Step(tick)
	}
	if formOf(p) != "" {
		t.Fatal("the form never ended")
	}
}

func TestMemoryVeilAndRestoration(t *testing.T) {
	w, p := threadsWorld(t)
	n := w.ByName["Marta Hollis"]
	w.Teleport(n, w.Over, p.X+TS, p.Y)
	n.NPC.Remember(w, MemTheft, p.ID, 0.5, "took my purse")
	var mem *PowerDef
	for _, pw := range sortedPowers() {
		if pw.Moves[0].St == "forget1" {
			mem = pw
		}
	}
	grantFull(t, w, p, mem.ID)
	w.CastMove(p, 1, 1, 0)
	for _, m := range n.NPC.Mem {
		if m.Kind == MemTheft && m.Who == p.ID {
			t.Fatal("the memory's still there")
		}
	}
	if len(n.NPC.Forgot) == 0 {
		t.Fatal("a veiled memory is lost, not kept")
	}
	castFull(w, p, 3, 1, 0)
	found := false
	for _, m := range n.NPC.Mem {
		found = found || m.Kind == MemTheft && m.Who == p.ID
	}
	if !found {
		t.Fatal("Deep Restoration didn't bring it back")
	}
}

func TestLifeSenseAndDispel(t *testing.T) {
	w, p := threadsWorld(t)
	grantFull(t, w, p, 148)
	w.SpawnWild(w.Over, p.X+TS*3, p.Y, WildRabbit)
	msg := w.CastMove(p, 2, 1, 0)
	if !strings.Contains(msg, "rabbit") || !strings.Contains(msg, "east") {
		t.Fatalf("Living Trace: %q", msg)
	}
	w.addFx(p, "haste", 30, 0.3, p)
	grantFull(t, w, p, 91)
	w.CastMove(p, 1, 1, 0)
	if p.hasFx("haste") {
		t.Fatal("Dispel Touch left the magic on you")
	}
}

func TestLieSense(t *testing.T) {
	w, p := threadsWorld(t)
	thief := w.ByName["Marta Hollis"]
	ev := w.NewEvent(EvTheft, thief, nil, "the square", 0.5, true)
	if s := w.truthSense(ev, thief); s != "" {
		t.Fatal("you feel lies without the power")
	}
	w.addFx(p, "truth", 60, 1, p)
	if s := w.truthSense(ev, thief); !strings.Contains(s, "lie") {
		t.Fatalf("a culprit's own story: %q", s)
	}
	// in conversation, the same lie is felt through the truthsense notes,
	// at no cost while the move lasts
	w.storyClaim(ev, thief)
	mp := p.MP
	if s := w.senseClaim(thief); !strings.Contains(s, "rang false") && !strings.Contains(s, "lie") {
		// the gift's chance of feeling it is part of its nature; the power
		// at Lie Sense's strength feels it more often than not
		w.storyClaim(ev, thief)
		if s2 := w.senseClaim(thief); !strings.Contains(s2, "false") {
			t.Logf("not felt twice running: %q %q", s, s2)
		}
	}
	if p.MP != mp {
		t.Fatal("Lie Sense charged for each statement")
	}
}

// The first spells keep working as they did, on the second and third keys,
// for a life made by hand.
func TestFirstSpellsKeepTheirKeys(t *testing.T) {
	w, p := threadsWorld(t)
	p.P.Gift, p.P.Aff, p.P.Power = giftStrong, AffEmber, 0
	p.MaxMP, p.MP = 100, 100
	if pw := w.powerOf(p); pw == nil || pw.ID != 1 {
		t.Fatalf("a made life of Flame has Blaze, not %v", pw)
	}
	projs := len(w.Projs)
	w.CastMove(p, 2, 1, 0)
	if len(w.Projs) != projs+1 || w.Projs[len(w.Projs)-1].Kind != 0 {
		t.Fatal("Move II of Blaze isn't the firebolt it was")
	}
	if p.Cb.MoveCD[1] <= 0 {
		t.Fatal("no recovery after a cast")
	}
	// born lives have their own power, fixed from birth
	q := &Actor{ID: 9999, P: NewPlayerData()}
	q.P.Gift, q.P.Aff, q.P.BornAt = giftModest, AffFrost, 1
	w.ensurePower(q)
	a1 := q.P.Power
	q.P.Power = 0
	w.ensurePower(q)
	if q.P.Power != a1 || powerByID[a1] == nil {
		t.Fatal("a born life's power isn't fixed")
	}
}

func TestMovesOnTheHotbar(t *testing.T) {
	w, p := threadsWorld(t)
	grantFull(t, w, p, 1)
	g := &Game{W: w, In: &e.Input{}}
	p.P.Hotbar[4] = moveHot(1)
	cand := w.put(w.Over, OCandle, int(p.X)/TS+1, int(p.Y)/TS, 0, 0, nil)
	g.selectHot(4, true)
	if !cand.Lit {
		t.Fatal("the hotbar didn't cast Flame Touch")
	}
}

// Magic is rare: most of the valley can't work it, Mira can, and one
// person in the whole world holds the Awakening.
func TestMagicIsRare(t *testing.T) {
	adults, awake := 0, 0
	for s := uint64(1); s <= 8; s++ {
		w := GenerateWorld(s)
		w.SpawnRoster()
		a, aw, _, _ := w.threadsCensus()
		adults += a
		awake += aw - 1 // Mira
		m := w.ByName["Mira Venn"].NPC.Magic
		if !m.Awake || m.Power != 49 {
			t.Fatalf("seed %d: Mira hasn't her Discrimination", s)
		}
		if w.Threads == nil || w.Threads.Holder == nil || len(w.awakeningHolders()) != 1 {
			t.Fatalf("seed %d: one Awakening holder, not %d", s, len(w.awakeningHolders()))
		}
		for _, x := range w.Actors {
			if x.NPC != nil && x.NPC.Magic.Power == 147 && w.Threads.Holder.ID != x.ID {
				t.Fatal("a second holder in the valley")
			}
		}
	}
	if pct := float64(awake) / float64(adults) * 100; pct > 2 {
		t.Fatalf("%.1f%% of grown people awake: magic isn't rare", pct)
	}
}

func TestAwakeningRegistryHolds(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	h := w.Threads.Holder
	name := h.Name
	// a save keeps the registry; loading never makes another
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(sd)
	var back SaveData
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(&back); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p := w.Player
	h = w.Threads.Holder
	if h.Name != name || len(w.Threads.Made) != 0 || len(w.awakeningHolders()) != 1 {
		t.Fatal("loading lost the holder, or made another")
	}
	x, y := tileCenter(40, 52)
	w.Teleport(p, w.Over, x, y)
	p.Dir, p.AimX, p.AimY = DirRight, 1, 0
	// the keeper can't grant it as a power, only make a holder
	if _, err := w.grantPower(p, powerByID[147], 3); err == nil {
		t.Fatal("granted the Awakening")
	}
	// when the holder dies, nobody has it: nothing replaces them
	if h.ID == 0 {
		for d := w.dayIndex(); d <= h.Dies+1; d += 1 {
			w.threadsRealmDay(d)
		}
	} else {
		w.KillActor(w.actorByID(h.ID), "old age", nil)
	}
	if h.Died == 0 || len(w.awakeningHolders()) != 0 {
		t.Fatal("the holder didn't die, or was replaced")
	}
	if _, err := w.makeAwakener(p); err != nil {
		t.Fatal(err)
	}
	if len(w.awakeningHolders()) != 1 || !w.Threads.Made[0].Made || p.P.Power != 147 {
		t.Fatal("the keeper's holder")
	}
	// the Awakening wakes a sleeping gift, as the person's own power
	n := w.ByName["Marta Hollis"]
	w.Teleport(n, w.Over, p.X+TS, p.Y)
	n.NPC.Magic.Affinity, n.NPC.Magic.Potential, n.NPC.Magic.Awake = int(AffFrost), 0.6, false
	p.MaxMP, p.MP, p.P.Mastery = 300, 300, 90
	w.CastMove(p, 2, 1, 0)
	if !n.NPC.Magic.Awake || powerByID[n.NPC.Magic.Power] == nil || n.NPC.Magic.Power == 147 {
		t.Fatal("Awaken didn't wake her gift as her own")
	}
}

func TestThreadsSurviveASave(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	grantFull(t, w, p, 1)
	w.addFx(p, "might", 30, 0.25, p)
	n := w.ByName["Marta Hollis"]
	w.addFx(n, "root", 20, 1, p)
	mira := w.ByName["Mira Venn"].NPC.Magic
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(sd)
	var back SaveData
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(&back); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	if !p.hasFx("might") || p.P.Power != 1 {
		t.Fatal("your magic wasn't kept")
	}
	if !w.ByName["Marta Hollis"].hasFx("root") {
		t.Fatal("the magic on someone else wasn't kept")
	}
	if m := w.ByName["Mira Venn"].NPC.Magic; m.Power != mira.Power || !m.Awake || m.Stage != mira.Stage {
		t.Fatal("Mira's power wasn't kept")
	}
}

// Villagers with a power use it: against a wolf that comes for them, and
// on the crops they tend, at most once an hour (THREADS §39-47).
func TestVillagersUseTheirPowers(t *testing.T) {
	w, p := threadsWorld(t)
	gil := w.ByName["Gil Barrow"]
	grantFull(t, w, gil, 1) // Blaze, all three moves
	x, y := tileCenter(44, 52)
	w.Teleport(gil, w.Over, x, y)
	gil.NPC.Act = nil
	wolf := w.SpawnWolf(w.Over, x+TS*3, y, false, false, false)
	wolf.Mon.Target, wolf.Mon.State = gil, MChase
	hp, mp := wolf.HP, gil.MP
	for i := 0; i < 60*6 && !wolf.KO && !wolf.Removed; i++ {
		w.Step(tick)
	}
	if gil.MP >= mp || wolf.HP >= hp && !wolf.KO {
		t.Fatalf("Gil didn't use his fire on the wolf (mp %.0f->%.0f, wolf %.0f->%.0f)", mp, gil.MP, hp, wolf.HP)
	}
	// a farmer with Ocean waters the rows, by day, and not every minute
	w2, _ := threadsWorld(t)
	gil = w2.ByName["Gil Barrow"]
	grantFull(t, w2, gil, 9)
	w2.Clock = float64(w2.Day())*1440 + 11*60
	w2.Teleport(gil, w2.Over, x, y)
	var rows []*Object
	for i := 0; i < 4; i++ {
		c := w2.put(w2.Over, OCrop, 44+i%2, 53+i/2, 0, 0, cropArt(1, 0))
		c.Var = 1
		rows = append(rows, c)
	}
	_ = p
	used := 0
	gil.NPC.magicUsed = -1e9
	for i := 0; i < 60*30; i++ {
		before := gil.MP
		w2.npcMagic(gil, tick)
		if gil.MP < before {
			used++
		}
	}
	wet := 0
	for _, c := range rows {
		if c.Lit {
			wet++
		}
	}
	if wet < 2 || used != 1 {
		t.Fatalf("watered %d rows with %d casts in half an hour", wet, used)
	}
}

// Asking a villager to use their power for you: they must be known to
// have it; they charge, or do it as a favour you then owe; they can refuse.
func TestAskingForMagic(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	gil := w.ByName["Gil Barrow"]
	grantFull(t, w, gil, 109) // Healing Star
	x, y := tileCenter(40, 52)
	w.Teleport(p, w.Over, x, y)
	w.Teleport(gil, w.Over, p.X+TS, p.Y)
	gil.NPC.Act = nil
	has := func(label string) *wheelOpt {
		for i, o := range g.talkOptions(gil) {
			if strings.HasPrefix(o.label, label) {
				return &g.talkOptions(gil)[i]
			}
		}
		return nil
	}
	if has("Ask them to use their magic") != nil {
		t.Fatal("asked for magic you don't know they have")
	}
	r := gil.NPC.R(p.ID)
	r.Fam, r.Trust, r.Aff = 40, 40, 20
	ask := has("Ask whether they've any magic")
	if ask == nil {
		t.Fatal("can't ask a friend whether they've magic")
	}
	if reply := ask.fn(); !strings.Contains(reply, "Healing Star") || !w.knowsPowerOf(gil) {
		t.Fatalf("he didn't tell: %q", reply)
	}
	// hurt, you ask him to see to it, and pay
	p.HP = p.MaxHP * 0.4
	p.Coins = 100
	var heal *wheelOpt
	for _, o := range w.magicServices(gil) {
		if strings.HasPrefix(o.label, "See to your wounds (") {
			o := o
			heal = &o
		}
	}
	if heal == nil {
		t.Fatal("no healing offered")
	}
	hp := p.HP
	reply := heal.fn()
	if p.HP <= hp || p.Coins >= 100 {
		t.Fatalf("not healed or not paid: %q (hp %.0f->%.0f, coins %d)", reply, hp, p.HP, p.Coins)
	}
	// as a favour, between friends, and then owed
	r.Aff = 50
	p.HP = p.MaxHP * 0.4
	gil.Cb.MoveCD = [3]float64{}
	for _, o := range w.magicServices(gil) {
		if strings.HasSuffix(o.label, "as a favour") && strings.HasPrefix(o.label, "See to your wounds") {
			o.fn()
		}
	}
	if r.Owed != 1 {
		t.Fatalf("a favour done, %d owed", r.Owed)
	}
	p.Inv.Add(IBread, 1)
	w.GiveGift(gil, IBread)
	if r.Owed != 0 {
		t.Fatal("a gift didn't square it")
	}
	// someone who dislikes you won't
	r.Aff = -10
	gil.Cb.MoveCD = [3]float64{}
	if reply := w.askService(gil, 1, 5, false, nil); !strings.Contains(reply, "No") && !strings.Contains(reply, "don't think") {
		t.Fatalf("a man who dislikes you did it: %q", reply)
	}
	// seeing someone use their power is knowing it
	mara := w.ByName["Marta Hollis"]
	grantFull(t, w, mara, 1)
	w.Teleport(mara, w.Over, p.X+2*TS, p.Y)
	w.CastMove(mara, 1, 1, 0)
	if !w.knowsPowerOf(mara) {
		t.Fatal("you saw her use it and don't know")
	}
}

func TestAskingForMagicInYourOwnWords(t *testing.T) {
	w, p := threadsWorld(t)
	gil := w.ByName["Gil Barrow"]
	grantFull(t, w, gil, 109)
	w.Teleport(gil, w.Over, p.X+TS, p.Y)
	if _, act := w.Converse(gil, "Could you heal me with your magic?"); act == "#magic" {
		t.Fatal("he took a request for magic he hasn't owned to")
	}
	r := gil.NPC.R(p.ID)
	r.Fam, r.Trust, r.Aff = 40, 40, 30
	if reply, _ := w.Converse(gil, "Do you have any magic?"); !strings.Contains(reply, "Healing Star") {
		t.Fatalf("asked in your own words: %q", reply)
	}
	p.HP = p.MaxHP / 2
	if _, act := w.Converse(gil, "Please heal me"); act != "#magic" {
		t.Fatal("no services offered when asked in words")
	}
}

// The Legendary Laws: nobody has one, nothing makes one but the keeper,
// and a Law judges only what someone really did (THREADS §34-38, 112).
func TestLegendaryLaws(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	for _, a := range w.Actors {
		if lawOf(a) != nil {
			t.Fatalf("%s holds a Law nobody gave", a.Name)
		}
	}
	if len(Laws) != 10 {
		t.Fatal("ten Laws")
	}
	for _, l := range Laws {
		for af := Affinity(0); af < NumAff; af++ {
			for _, pw := range compatiblePowers(af) {
				if pw.ID == l.ID {
					t.Fatal("a Law can be woken")
				}
			}
		}
		if _, err := w.grantPower(p, l, 3); err == nil {
			t.Fatal("a Law granted as a power")
		}
	}
	x, y := tileCenter(40, 52)
	w.Teleport(p, w.Over, x, y)
	p.Dir, p.AimX, p.AimY = DirRight, 1, 0
	if _, err := w.grantLaw(p, lawByID[LawTruth]); err != nil {
		t.Fatal(err)
	}
	thief := w.ByName["Marta Hollis"]
	w.Teleport(thief, w.Over, p.X+TS, p.Y)
	thief.NPC.Act = nil
	// a mark: a lie is noted, not judged
	if msg := w.CastLaw(p, 1, 1, 0); !strings.Contains(msg, "Law of Truth") {
		t.Fatalf("Truthmark: %q", msg)
	}
	w.claim(thief, VMistaken) // an honest mistake is no lie
	if thief.hasFx("stone") || w.markOn(thief, LawTruth, p.ID).Breaches != 0 {
		t.Fatal("a mistake counted as a lie")
	}
	w.claim(thief, VLie)
	if thief.hasFx("stone") || w.markOn(thief, LawTruth, p.ID).Breaches != 1 {
		t.Fatal("a lie under a mark alone should be noted, not judged")
	}
	// judgement: the lie on record is judged at once; she's stone, not gone
	p.Cb.LawCD = [3]float64{}
	w.CastLaw(p, 2, 1, 0)
	if !thief.hasFx("stone") || thief.Removed {
		t.Fatal("Stone Judgement")
	}
	tx := thief.X
	hp := thief.HP
	for i := 0; i < 120; i++ {
		w.Step(tick)
	}
	if thief.X != tx || thief.HP != hp {
		t.Fatal("stone moved, or was hurt")
	}
	w.Damage(p, thief, 30, 1, 0, 0, false)
	if thief.HP != hp {
		t.Fatal("stone took a blow")
	}
	// ordinary magic can't undo a Law's judgement; the keeper can
	w.dispelNear(p, thief.X, thief.Y, TS, nil)
	if !thief.hasFx("stone") {
		t.Fatal("dispelled a Law")
	}
	if w.clearLaw(thief) != 1 || thief.hasFx("stone") {
		t.Fatal("the keeper couldn't clear it")
	}
	// every activation is recorded with its cause
	ls := w.laws()
	if len(ls.Events) < 2 || !strings.Contains(ls.Events[len(ls.Events)-1].Source, "mark") {
		t.Fatalf("events: %+v", ls.Events)
	}
	// Patience, in a dominion: the first blow brings the pain, and the
	// pain never sets itself off again
	if _, err := w.grantLaw(p, lawByID[LawPatience]); err != nil {
		t.Fatal(err)
	}
	p.Cb.LawCD = [3]float64{}
	p.MP = p.MaxMP
	w.CastLaw(p, 3, 1, 0)
	gil := w.ByName["Gil Barrow"]
	w.Teleport(gil, w.Over, p.X+TS, p.Y+TS)
	w.Teleport(thief, w.Over, p.X-TS, p.Y)
	n := len(ls.Events)
	w.Damage(gil, thief, 5, 1, 0, 0, false)
	if !gil.hasFx("agony") || len(ls.Events) != n+1 {
		t.Fatalf("the first blow wasn't judged (%d events)", len(ls.Events)-n)
	}
	// struck back, she isn't striking first
	w.Damage(thief, gil, 5, 1, 0, 0, false)
	if thief.hasFx("agony") {
		t.Fatal("answering a blow counted as striking first")
	}
	// the keeper takes it back, and its marks go with it
	if _, err := w.removeLaw(p); err != nil {
		t.Fatal(err)
	}
	for _, m := range ls.Marks {
		if m.Holder == p.ID {
			t.Fatal("a mark outlived its Law")
		}
	}
	if len(ls.Grants) != 2 || ls.Grants[1].Removed == 0 {
		t.Fatal("provenance")
	}
	// it all survives a save
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(sd)
	var back SaveData
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.Laws == nil || len(back.Laws.Events) != len(ls.Events) || len(back.Laws.Grants) != 2 {
		t.Fatal("the Laws' record wasn't saved")
	}
}

// Peace: only a killing by one's own hand; Silence: only telling of the
// holder's deed; Purity: a kept Hollow shard.
func TestLawsJudgeRealDeeds(t *testing.T) {
	w, p := threadsWorld(t)
	gil := w.ByName["Gil Barrow"]
	w.Teleport(gil, w.Over, p.X+TS, p.Y)
	for _, id := range []int{LawPeace, LawSilence, LawPurity} {
		w.grantLaw(p, lawByID[id])
		p.Cb.LawCD = [3]float64{}
		p.MP = p.MaxMP
		w.CastLaw(p, 1, 1, 0)
		p.Cb.LawCD = [3]float64{}
		w.CastLaw(p, 2, 1, 0)
	}
	// a death he didn't cause is nothing to him
	other := w.ByName["Brother Aldo"]
	w.KillActor(other, "a fever", nil)
	if gil.hasFx("lifeless") {
		t.Fatal("judged for a death he didn't cause")
	}
	w.KillActor(w.ByName["Wen Lo"], "struck down", gil)
	if !gil.hasFx("lifeless") || gil.HP > gil.MaxHP*0.25+0.01 {
		t.Fatal("a killing by his own hand went unjudged")
	}
	// telling of something someone else did isn't speaking of yours
	ev := w.NewEvent(EvTheft, w.ByName["Marta Hollis"], nil, "the square", 0.5, true)
	w.eventText(ev, gil)
	if gil.hasFx("mute") {
		t.Fatal("silenced for another's deed")
	}
	ev2 := w.NewEvent(EvTheft, p, nil, "the square", 0.5, true)
	w.eventText(ev2, gil)
	if !gil.hasFx("mute") {
		t.Fatal("spoke of the holder's deed, and kept his voice")
	}
	gil.Say("Hello there", 2)
	if !strings.Contains(gil.Bubble, "no sound") {
		t.Fatal("a stolen voice still speaks")
	}
	// a Hollow shard kept
	gil.Inv.Add(IShard, 1)
	w.Clock = float64(int(w.Clock)/30*30 + 30)
	w.lawMinute()
	if !gil.hasFx("hollowsick") {
		t.Fatal("kept a shard under the Law of Purity, unjudged")
	}
}

// A SIN rewind takes the magic back with everything else, and rewinding
// again and again never makes another Awakening holder (THREADS §104).
func TestMagicRewinds(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	holder := w.Threads.Holder.Name
	s := g.snapshot("before")
	p := w.Player
	if _, err := w.makeAwakener(p); err != nil {
		t.Fatal(err)
	}
	w.grantLaw(p, lawByID[LawTruth])
	p.Inv.Add(ISword, 1)
	p.P.Weapon = ISword
	p.P.Enchant = &Enchant{Item: ISword, Bonus: 0.4}
	w.addFx(p, "might", 60, 0.3, p)
	for i := 0; i < 3; i++ {
		if err := g.restore(s); err != nil {
			t.Fatal(err)
		}
	}
	w = g.W
	p = w.Player
	if p.P.Power == 147 || p.P.Law != 0 || p.P.Enchant != nil || p.hasFx("might") {
		t.Fatal("the rewind kept magic made after it")
	}
	if len(w.awakeningHolders()) != 1 || w.Threads.Holder.Name != holder || len(w.Threads.Made) != 0 {
		t.Fatal("rewinding made or lost a holder")
	}
}

// castFull: a move cast and, if it's a mastery move that gathers, seen
// through to its casting.
func castFull(w *World, a *Actor, k int, ax, ay float64) string {
	msg := w.CastMove(a, k, ax, ay)
	if pc := a.castWind; pc != nil {
		// as windTick casts it once it's gathered, with its answer kept
		a.castWind = nil
		a.castReady, a.castAt, a.castFoe = true, pc.At, pc.Foe
		msg = w.CastMove(a, pc.K, pc.AX, pc.AY)
		a.castReady, a.castAt, a.castFoe = false, nil, nil
	}
	return msg
}

// A mastery move gathers for a moment, and a blow breaks it (THREADS §29).
func TestMasteryMovesCanBeBroken(t *testing.T) {
	w, p := threadsWorld(t)
	grantFull(t, w, p, 4) // Blizzard: Winter Dominion
	mp := p.MP
	w.CastMove(p, 3, 1, 0)
	if p.castWind == nil || p.MP != mp {
		t.Fatal("a mastery move went off at once")
	}
	foe := w.ByName["Kael Dunmore"]
	p.Iframe = 0
	w.Damage(foe, p, 3, 1, 0, 0, false)
	if p.castWind != nil || p.MP >= mp || p.Cb.MoveCD[2] > 0 {
		t.Fatal("the blow didn't break it, or it still went off")
	}
	// left alone, it's cast
	p.MP = mp
	w.CastMove(p, 3, 1, 0)
	for i := 0; i < 40; i++ {
		w.fxTick(tick)
	}
	if p.Cb.MoveCD[2] <= 0 || w.Weather.Kind != WRain && !w.Weather.ForceSnow {
		t.Fatal("left alone, it never came")
	}
	if len(p.P.MagicLog) == 0 || !strings.Contains(strings.Join(p.P.MagicLog, " "), "Winter Dominion") {
		t.Fatalf("your story with magic: %v", p.P.MagicLog)
	}
}

// An awakened villager who sees you cast comes over, one practitioner to
// another, and owns to theirs (THREADS §55).
func TestFellowPractitionersApproach(t *testing.T) {
	w, p := threadsWorld(t)
	grantFull(t, w, p, 1)
	gil := w.ByName["Gil Barrow"]
	grantFull(t, w, gil, 9)
	w.Teleport(gil, w.Over, p.X+4*TS, p.Y)
	gil.NPC.Act = nil
	if w.approachReason(gil) == whyMagic {
		t.Fatal("he knows of your magic without seeing it")
	}
	w.CastMove(p, 1, 1, 0)
	if !gil.NPC.Magic.SawYourMagic || w.approachReason(gil) != whyMagic {
		t.Fatal("he saw you cast and has nothing to say")
	}
	w.arriveWith(gil, whyMagic)
	if !strings.Contains(gil.Bubble, "Ocean") || !w.knowsPowerOf(gil) || w.approachReason(gil) == whyMagic {
		t.Fatalf("he came over: %q", gil.Bubble)
	}
}

// The search for the Awakening (BIRTH §142-143): a gift too deep for
// lessons; a parent who asks, saves and takes the child along the real
// roads; and what's found is what is.
func TestTheSearchForTheAwakening(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	p.P.BornAt = w.absMinute() - 9*DaysPerYear*1440*growScale(p)
	p.P.Gift, p.P.DeepGift, p.P.MagicKnown, p.P.Aff, p.P.Potential = giftFaint, true, true, AffFrost, 0.4
	p.Coins = 500
	mira := w.ByName["Mira Venn"]
	for i := 0; i < 8; i++ {
		delete(p.P.Codex, fmt.Sprintf("lesson:%d", w.Day()))
		w.magicLesson(mira, p, mira.NPC.R(p.ID))
	}
	if p.P.awake() || !p.P.Codex["deep-gift"] {
		t.Fatal("lessons woke a deep gift, or Mira never said")
	}
	coins := p.Coins
	delete(p.P.Codex, fmt.Sprintf("lesson:%d", w.Day()))
	if msg := w.magicLesson(mira, p, mira.NPC.R(p.ID)); !strings.Contains(msg, "won't take your coin") || p.Coins != coins {
		t.Fatalf("charged for a futile lesson: %q", msg)
	}
	// a parent set on it begins
	var par *Actor
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead {
			par = a
		}
	}
	if par == nil {
		t.Skip("no parent in this world")
	}
	par.NPC.Hopes = "mage"
	par.Coins = 400
	w.searchDay()
	s := p.P.Search
	if s == nil || s.State != "asking" {
		t.Fatal("no search begun")
	}
	par = w.actorByID(s.Parent) // whichever parent set their heart on it
	par.Coins = 400
	// word of the holder: put them somewhere the roads reach, known
	h := w.Threads.Holder
	home := w.Realm.Home().Name
	var town string
	for _, st := range w.Realm.Settlements {
		if !st.Home && len(w.legsTo(home, st.Name)) >= 2 && len(w.legsTo(st.Name, home)) > 0 {
			town = st.Name
			break
		}
	}
	if town == "" {
		t.Skip("no town two legs away")
	}
	h.Settlement, h.ID, h.Died, h.Known, h.Way, h.Aware = town, 0, 0, true, "freely", true
	for i := 0; i < 200 && s.State != "travelling"; i++ {
		w.DayOffset++
		w.searchDay()
	}
	if s.State != "travelling" || p.P.Booking == nil || !p.P.Booking.Family || p.P.Booking.Guardian != par.ID {
		t.Fatalf("the family never set out (%s, %v)", s.State, s.Clues)
	}
	// the first leg: the parent walks you down and you're off
	first := w.service(p.P.Booking.Passage)
	if first.From != home {
		t.Fatal("the first leg doesn't leave from home")
	}
	// arriving somewhere on the way: they book on toward the lead
	p.P.Booking = nil
	p.P.Away = first.To
	if first.To != town {
		w.searchArrived(first.To)
		if p.P.Booking == nil || w.service(p.P.Booking.Passage).From != first.To {
			t.Fatal("didn't book on toward the lead")
		}
		p.P.Booking = nil
	}
	// rumours first, perhaps: asked after in each town the leads name, and
	// on to the next, till the true word brings them to the holder's town
	for i := 0; i < 400 && w.searchLead(s) != town; i++ {
		if l := w.searchLead(s); l != "" {
			p.P.Booking, p.P.Away = nil, l
			w.searchArrived(l)
			continue
		}
		// nothing there: home again, asking, till the true word comes
		p.P.Booking, p.P.Away = nil, ""
		w.DayOffset++
		w.searchDay()
	}
	if w.searchLead(s) != town {
		t.Fatalf("the leads never came to %s: %v (tried %v)", town, s.Leads, s.Tried)
	}
	p.P.Booking = nil
	// there: the holder wakes it, as the child's own power
	p.P.Away = town
	msg := w.searchArrived(town)
	if !p.P.awake() || s.State != "found" || powerByID[p.P.Power] == nil || !strings.Contains(msg, "awake") {
		t.Fatalf("not woken in %s: %q (%s)", town, msg, s.State)
	}
	if p.P.Booking == nil {
		t.Fatal("no passage home")
	}
	// another time, another world: the holder doesn't know what they have
	p.P.WakeLessons, p.P.Power = 0, 0
	s.State, s.Tried = "travelling", nil
	h.Way, h.Aware = "unaware", false
	p.P.Booking = nil
	if msg := w.askAfterAwakening(town, par); !strings.Contains(msg, "no idea") || s.State != "failed" {
		t.Fatalf("an unaware holder: %q", msg)
	}
	// or they're dead, and there's nobody else
	s.State = "travelling"
	h.Died = w.dayIndex() - 30
	if msg := w.askAfterAwakening(town, par); !strings.Contains(msg, "too late") || s.State != "failed" {
		t.Fatalf("a dead holder: %q", msg)
	}
	// and in a town where they aren't, nobody's heard
	if msg := w.askAfterAwakening(home+"x", par); !strings.Contains(msg, "Nobody here") {
		t.Fatalf("a wrong town: %q", msg)
	}
}

// Magic across the realm (THREADS §10-12, 56-61, 65, 85): uneven
// traditions, academies only where wealth and knowledge are, a few
// magical knights, orders that offer a place to the gifted, and real
// study and service.
func TestMagicAcrossTheRealm(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	trads := w.realmMagic()
	if len(trads) == 0 {
		t.Fatal("no kingdoms' magic")
	}
	lo, hi := 1.0, 0.0
	for _, mt := range trads {
		lo, hi = math.Min(lo, mt.Knowledge), math.Max(hi, mt.Knowledge)
		k := w.Realm.K(mt.Kingdom)
		if len(mt.Knights) > 8 {
			t.Fatalf("%s: %d magical knights is not uncommon", mt.Kingdom, len(mt.Knights))
		}
		if mt.Academy != nil && !academyCan(k, mt) {
			t.Fatalf("an academy in %s without the wealth or the knowledge", mt.Kingdom)
		}
	}
	if hi-lo < 0.2 {
		t.Fatalf("magic is spread evenly (%.2f-%.2f)", lo, hi)
	}
	// the home kingdom's order, for the rest of this
	home := w.Realm.Home()
	mt := w.traditionOf(home.Kingdom)
	k := w.Realm.K(home.Kingdom)
	if mt.Order == "" {
		mt.Order = "the Order of the Test Lance"
	}
	// a woken villager is offered a place, and takes it or doesn't
	gil := w.ByName["Gil Barrow"]
	grantFull(t, w, gil, 1)
	for d := w.dayIndex(); d < w.dayIndex()+6000 && !gil.NPC.Magic.Recruited; d++ {
		w.recruitDay(d)
	}
	if !gil.NPC.Magic.Recruited {
		t.Fatal("no order ever looked at him")
	}
	if gil.Removed && gil.NPC.Away != k.Capital {
		t.Fatal("went somewhere other than the order")
	}
	// you, woken and with some mastery
	p.P.Gift, p.P.WakeLessons, p.P.Mastery = giftModest, 99, 30
	w.ensurePower(p)
	for d := w.dayIndex(); d < w.dayIndex()+2000 && p.P.OrderOffer == ""; d++ {
		w.recruitDay(d)
	}
	if p.P.OrderOffer != home.Kingdom {
		t.Fatal("no offer for you")
	}
	// at the capital: join, train, draw a wage
	p.P.Away = k.Capital
	m := &JourneyMenu{}
	opts := map[string]func(*Game) bool{}
	add := func(l string, f func(*Game) bool) { opts[l] = f }
	w.realmMagicOptions(g, k.Capital, add, m)
	join := opts["Take up "+mt.Order+"'s offer"]
	if join == nil {
		t.Fatalf("no way to join at the capital: %v", opts)
	}
	join(g)
	if p.P.Order != home.Kingdom {
		t.Fatal("didn't join")
	}
	opts = map[string]func(*Game) bool{}
	w.realmMagicOptions(g, k.Capital, add, m)
	coins := p.Coins
	opts[fmt.Sprintf("Draw your wage (%d, once a season)", orderWage)](g)
	if p.Coins != coins+orderWage {
		t.Fatal("no wage")
	}
	opts[fmt.Sprintf("Draw your wage (%d, once a season)", orderWage)](g)
	if p.Coins != coins+orderWage {
		t.Fatal("two wages in a season")
	}
	// an academy wakes a sleeping gift with real study, but not a deep one
	ac := &Academy{Town: k.Capital, Founded: 0, Students: 30, Masters: []string{"Magister Test (Blaze)"}, Fee: 50}
	p.P.Gift, p.P.WakeLessons, p.P.Power, p.P.MagicKnown = giftFaint, 0, 0, true
	p.Coins = 500
	if msg := w.studyAtAcademy(g, ac); !p.P.awake() || !strings.Contains(msg, "awake") {
		t.Fatalf("a season's study didn't wake it: %q", msg)
	}
	p.P.WakeLessons, p.P.DeepGift = 0, true
	w.DayOffset += DaysPerSeason
	if msg := w.studyAtAcademy(g, ac); p.P.awake() || !strings.Contains(msg, "too deep") {
		t.Fatalf("an academy woke a deep gift: %q", msg)
	}
}

// Sixty years of the valley without you: magic doesn't spread, nothing
// unique is duplicated, nobody gains a Law, and the Awakening, once its
// holder dies, stays gone (THREADS §14, §114). Longer runs, to a thousand
// years, are measured by TestLongTermStability (EW_STABILITY).
func TestMagicStaysRareOverTheYears(t *testing.T) {
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	pd := NewPlayerData()
	g.StartNew("Measure", pd, 7)
	w := g.W
	w.PlayerDies("measure")
	w.beginReturn()
	holder := w.Threads.Holder
	for y := 0; y < 60; y += 20 {
		w.PassYears(20)
		adults, awake, _, _ := w.threadsCensus()
		if awake > max(2, adults/20) {
			t.Fatalf("year %d: %d of %d grown people awake", y+20, awake, adults)
		}
		if w.Threads.Holder != holder || len(w.Threads.Made) != 0 || len(w.awakeningHolders()) > 1 {
			t.Fatal("the Awakening was duplicated or replaced")
		}
		for _, a := range w.Actors {
			if lawOf(a) != nil {
				t.Fatalf("%s holds a Law nobody gave", a.Name)
			}
			if a.NPC != nil && a.NPC.Magic.Power == 147 && holder.ID != a.ID {
				t.Fatalf("%s has the Awakening", a.Name)
			}
		}
	}
}

// Combat fairness (THREADS §118): the same rules for everyone decide it.
// A skilled warrior beats a beginner with a candle-flame; an advanced
// practitioner with a fighting power and a full reserve gets the better of
// the same warrior; the same power with an empty reserve doesn't.
func TestCombatFairness(t *testing.T) {
	fight := func(power, stage int, mp float64) (gilLeft, kaelLeft float64) {
		w, _ := threadsWorld(t)
		kael := w.ByName["Kael Dunmore"]
		gil := w.ByName["Gil Barrow"]
		grantFull(t, w, gil, power)
		gil.NPC.Magic.Stage = stage
		gil.MaxMP, gil.MP = math.Max(mp, 1), mp
		x, y := tileCenter(44, 52)
		w.Teleport(gil, w.Over, x, y)
		w.Teleport(kael, w.Over, x+3*TS, y)
		w.SetActivity(gil, w.planRespond(gil, kael))
		w.SetActivity(kael, w.planRespond(kael, gil))
		for i := 0; i < 60*90 && !gil.KO && !kael.KO; i++ {
			w.Step(tick)
		}
		g, k := gil.HP/gil.MaxHP, kael.HP/kael.MaxHP
		if gil.KO {
			g = 0
		}
		if kael.KO {
			k = 0
		}
		return g, k
	}
	if g, k := fight(1, 1, 30); g > 0 || k < 0.5 {
		t.Fatalf("a beginner with Flame Touch held off a warden (%.2f vs %.2f)", g, k)
	}
	g, k := fight(6, 3, 300)
	if g <= k {
		t.Fatalf("an advanced practitioner of Great Thunder with a full reserve didn't get the better of him (%.2f vs %.2f)", g, k)
	}
	if g2, _ := fight(6, 3, 0); g2 >= g {
		t.Fatalf("an empty reserve made no difference (%.2f vs %.2f)", g2, g)
	}
}

// A service booked for later: "Meet me at the well tomorrow at noon and
// heal me": they come at the time and do it there (THREADS §54).
func TestScheduledMagicService(t *testing.T) {
	w, p := threadsWorld(t)
	gil := w.ByName["Gil Barrow"]
	grantFull(t, w, gil, 109)
	r := gil.NPC.R(p.ID)
	r.Fam, r.Trust, r.Aff = 40, 40, 20
	w.learnPowerOf(gil)
	p.Coins = 200
	reply, _ := w.Converse(gil, "Meet me at the well tomorrow at noon and heal me")
	if len(w.Meetings) == 0 || w.Meetings[len(w.Meetings)-1].Service == 0 {
		t.Fatalf("no service booked: %q", reply)
	}
	m := w.Meetings[len(w.Meetings)-1]
	mp := w.Maps[m.Map]
	if mp == nil {
		mp = w.Over
	}
	// be there, hurt, at the time
	for w.Clock < w.clockOfDay(m.Day, m.Hour)-30 {
		w.Step(tick * 8)
	}
	w.Teleport(p, mp, m.X+TS, m.Y)
	p.HP = p.MaxHP * 0.4
	hp, coins := p.HP, p.Coins
	for i := 0; i < 60*120 && m.State < meetMet; i++ {
		w.Teleport(p, mp, m.X+TS, m.Y)
		w.Step(tick)
	}
	if m.State != meetMet {
		t.Fatalf("he never came (state %d)", m.State)
	}
	for i := 0; i < 60*10 && !m.Served; i++ {
		w.Teleport(p, mp, m.X+TS, m.Y)
		w.Step(tick)
	}
	if !m.Served {
		t.Fatal("he came, and never did what he came for")
	}
	if p.HP <= hp+10 || m.Fee > 0 && p.Coins != coins-m.Fee {
		var said []string
		for _, ms := range w.Messages {
			said = append(said, ms.Text)
		}
		t.Fatalf("met, but no healing or no payment (hp %.0f->%.0f, coins %d->%d, fee %d, gil mp %.0f/%.0f cd %v why %q): %v", hp, p.HP, coins, p.Coins, m.Fee, gil.MP, gil.MaxMP, gil.Cb.MoveCD, gil.NPC.magicWhy, said)
	}
}

// The magical economy (THREADS §117): services are real (they cost the
// practitioner reserve and the customer coin), they can be refused, they
// have limits, they do something nobody else could (frost keeps food), and
// they stay uncommon: ordinary healers, carriers and farmers still matter.
func TestMagicalEconomy(t *testing.T) {
	w, p := threadsWorld(t)
	gil := w.ByName["Gil Barrow"]
	grantFull(t, w, gil, 3) // Frost Fang: Freeze Touch keeps food
	w.Teleport(gil, w.Over, p.X+TS, p.Y)
	gil.NPC.R(p.ID).Aff = 10
	w.learnPowerOf(gil)
	p.Coins = 100
	var keep *wheelOpt
	for _, o := range w.magicServices(gil) {
		if strings.HasPrefix(o.label, "Keep your food cold") && !strings.HasSuffix(o.label, "favour") {
			o := o
			keep = &o
		}
	}
	if keep == nil {
		t.Fatal("no frost service")
	}
	mp := gil.MP
	keep.fn()
	if p.P.ColdKept == 0 || p.P.ColdKept < w.dayIndex() || p.Coins >= 100 || gil.MP >= mp || gil.Coins == 0 {
		t.Fatal("the service didn't happen, cost nothing, or wasn't paid")
	}
	// limits: not again at once; not on an empty reserve
	if reply := keep.fn(); !strings.Contains(reply, "moment") {
		t.Fatalf("again at once: %q", reply)
	}
	gil.Cb.MoveCD = [3]float64{}
	gil.MP = 2
	if reply := keep.fn(); !strings.Contains(reply, "nothing left") {
		t.Fatalf("on an empty reserve: %q", reply)
	}
	// what it does: food carried cold spoils far less
	w.Survival = 2
	spoiled := func(cold bool) int {
		p.Inv.Items[IFish] = 400
		p.Inv.Items[ISpoiled] = 0
		p.P.ColdKept = 0
		if cold {
			p.P.ColdKept = w.dayIndex() + 2
		}
		w.spoilDay()
		return 400 - p.Inv.Count(IFish)
	}
	warm, cold := spoiled(false), spoiled(true)
	if warm == 0 || cold*3 > warm {
		t.Fatalf("frost kept nothing (%d went off warm, %d cold)", warm, cold)
	}
	// and it stays uncommon: the ordinary trades remain
	if _, awake, _, _ := w.threadsCensus(); awake > 3 {
		t.Fatalf("%d awake in one valley", awake)
	}
	herb := false
	for _, a := range w.Actors {
		herb = herb || a.NPC != nil && a.NPC.Role == RoleHerbalist
	}
	if !herb || len(w.services()) == 0 {
		t.Fatal("no herbalist or no ordinary passage left")
	}
}

// Magical teamwork (THREADS §66): a healer fighting beside someone hurt
// worse than they are heals them first; a ward is laid over the group.
func TestMagicalTeamwork(t *testing.T) {
	w, p := threadsWorld(t)
	gil := w.ByName["Gil Barrow"]
	grantFull(t, w, gil, 109) // Healing Star
	kael := w.ByName["Kael Dunmore"]
	x, y := tileCenter(44, 52)
	w.Teleport(gil, w.Over, x, y)
	w.Teleport(kael, w.Over, x+TS, y)
	wolf := w.SpawnWolf(w.Over, x+3*TS, y, false, false, false)
	wolf.Mon.Target = gil
	kael.HP = kael.MaxHP * 0.2
	hp := kael.HP
	w.npcFightMagic(gil, powerByID[109], wolf)
	if kael.HP <= hp || !strings.Contains(gil.NPC.magicWhy, "Kael") {
		t.Fatalf("the healer didn't see to the wounded beside him (%.0f -> %.0f): %s", hp, kael.HP, gil.NPC.magicWhy)
	}
	// a group ward: Hope Shield over everyone near
	var hope *PowerDef
	for _, pw := range sortedPowers() {
		for _, mv := range pw.Moves {
			if mv.Kit == "allybuff" && mv.St == "skin" {
				hope = pw
			}
		}
	}
	grantFull(t, w, gil, hope.ID)
	kael.HP = kael.MaxHP
	gil.Cb.MoveCD = [3]float64{}
	_ = p
	for i := 0; i < 3 && !kael.hasFx("skin"); i++ {
		w.npcFightMagic(gil, hope, wolf)
		gil.Cb.MoveCD = [3]float64{}
	}
	if !kael.hasFx("skin") {
		t.Fatalf("no ward over the group: %s", gil.NPC.magicWhy)
	}
}

// A magical builder (THREADS §43): a hired builder with an earth power
// sets the stone by it, and a shift does more, for their reserve.
func TestMagicalBuilder(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	d := prefabByKey("cottage")
	x, y := sitePatch(t, w, d)
	w.MarkOut(p, d, x, y)
	pj := w.Projects[0]
	pj.Have = map[ItemID]int{IWood: 30, IStone: 16, IWheat: 12}
	if s := w.HireBuilder(pj); pj.Builder == nil {
		t.Fatalf("no builder: %q", s)
	}
	b := w.actorByID(pj.Builder.Who)
	grantFull(t, w, b, 10) // Earth Creation
	for w.IsRestDay() || w.Hour() < 8 || w.Hour() > 12 {
		w.Clock += 60
	}
	b.NPC.Sick, b.NPC.Injured = nil, false
	act := w.planBuilderShift(b)
	if act == nil {
		t.Fatal("no shift")
	}
	before, mp := pj.Hours, b.MP
	act.Steps[len(act.Steps)-1].Fx(w, b)
	if pj.Hours < before+6.9 || b.MP >= mp {
		t.Fatalf("an earth-worker's shift did %.1f hours for %.0f reserve", pj.Hours-before, mp-b.MP)
	}
	// Gravity lightens the stones; a power with nothing for building doesn't help
	for _, c := range []struct {
		power int
		more  bool
	}{{45, true}, {46, false}} {
		grantFull(t, w, b, c.power)
		b.MP = b.MaxMP
		pj.Builder.Shift = -1 // the next day's shift
		act = w.planBuilderShift(b)
		if act == nil {
			t.Fatal("no second shift")
		}
		before = pj.Hours
		act.Steps[len(act.Steps)-1].Fx(w, b)
		if got := pj.Hours - before; (got > 4.5) != c.more {
			t.Fatalf("power %d: a shift did %.1f hours", c.power, got)
		}
	}
}

// A magical sailor (THREADS §43): a becalmed ship is held up a day, unless
// someone aboard can call a wind, at a cost to their reserve.
func TestMagicalSailor(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var ship *Passage
	for _, s := range w.services() {
		if s.Kind == "ship" {
			ship = s
			break
		}
	}
	if ship == nil {
		// this world's towns aren't on a shared coast: put a ship on
		ss := w.Realm.Settlements
		ship = &Passage{ID: 900, Kind: "ship", Operator: "Hal Brine", From: ss[0].Name, To: ss[1].Name, Every: 3, Hour: 7, Seats: 6, Price: 9, Days: 2}
		w.Realm.Passages = append(w.Realm.Passages, ship)
	}
	becalmed := func(withWind bool) (int, float64) {
		j := &Journey{Passage: ship.ID, From: ship.From, To: ship.To, Days: 99, Talked: map[int]bool{}}
		p.P.Journey, p.P.Away = j, "the sea road"
		w.Weather.Wind = 0.1
		if withWind {
			grantFull(t, w, p, 8) // Miracle Wind
		} else {
			p.P.Power, p.P.Gift = 0, giftNone
		}
		mp := p.MP
		// a day when the wind fails
		for d := 0; d < 400; d++ {
			j.Day = d
			h := hash01(fmt.Sprintf("delay:%d:%d:%d", j.Passage, w.dayIndex(), j.Day))
			if h >= 0.08 && h < 0.2 && w.Season() != 3 && !roadsShut(w.Realm.S(j.To), w.Day()) && !roadsShut(w.Realm.S(j.From), w.Day()) {
				before := j.Delay
				w.Weather.Wind = 0.1
				g.travelDay(j)
				return j.Delay - before, mp - p.MP
			}
		}
		t.Skip("no becalmed day found")
		return 0, 0
	}
	if d, _ := becalmed(false); d != 1 {
		t.Fatalf("becalmed with nobody to call a wind: %d days lost", d)
	}
	if d, spent := becalmed(true); d != 0 || spent <= 0 {
		t.Fatalf("with Miracle Wind aboard: %d days lost, %.0f reserve spent", d, spent)
	}
}
