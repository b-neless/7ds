package game

import (
	"fmt"
	"math"
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// Acceptance tests for the Everwoven systems: survival needs, equipment that
// changes the sprite, carrying and gripping, prison persistence, the life
// simulation and the world continuing without the player.

func newTestGame(t *testing.T) *Game {
	t.Helper()
	g := &Game{Set: DefaultSettings(), SaveDir: t.TempDir(), In: &e.Input{}, R: &Renderer{}}
	g.UI = newUI(g)
	w := newTestWorld(t)
	g.W = w
	g.State = StPlay
	return g
}

func TestNeedsFallAndAreRestored(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	start := p.P.Needs
	runMinutes(w, 10*60)
	n := p.P.Needs
	if n.Hunger >= start.Hunger || n.Thirst >= start.Thirst || n.Energy >= start.Energy {
		t.Fatalf("needs did not fall over ten hours: %+v -> %+v", start, n)
	}
	g := &Game{W: w, Set: DefaultSettings()}
	p.Inv.Add(IBread, 1)
	h := p.P.Needs.Hunger
	g.UseItem(IBread)
	if p.P.Needs.Hunger <= h {
		t.Fatal("eating bread did not restore hunger")
	}
	var well *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OWell {
			well = o
		}
	}
	if well == nil {
		t.Fatal("no well")
	}
	w.UseObject(p, well)
	if p.P.Needs.Thirst != 100 {
		t.Fatal("the well did not quench thirst")
	}
	// admin power switches needs off
	w.Admin.Cheats[CheatNoNeeds] = true
	before := p.P.Needs
	runMinutes(w, 120)
	if p.P.Needs != before {
		t.Fatal("needs changed with the no-needs power on")
	}
}

func TestEquipmentChangesSpriteAndDefence(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.Inv.Add(IIronHelm, 1)
	p.Inv.Add(IPlateArmour, 1)
	p.Inv.Add(IWardenCloak, 1)
	w.Equip(p, IIronHelm)
	w.Equip(p, IPlateArmour)
	w.Equip(p, IWardenCloak)
	l := p.Sheet.Look
	if l.Hat != HatHelm || l.Top != TopArmor || !l.Cape {
		t.Fatalf("worn gear not shown on the sprite: hat=%d top=%d cape=%v", l.Hat, l.Top, l.Cape)
	}
	// armour reduces damage
	wolf := w.SpawnWolf(w.Over, p.X+40, p.Y, false, false, false)
	hp := p.HP
	w.Damage(wolf, p, 20, 1, 0, 0, false)
	if taken := hp - p.HP; taken >= 20 || taken <= 0 {
		t.Fatalf("armour should reduce a 20-point hit, took %.1f", taken)
	}
	// taking it off restores the look
	w.Equip(p, IIronHelm)
	if p.Sheet.Look.Hat == HatHelm {
		t.Fatal("helmet still shown after taking it off")
	}
}

func TestCarryAndThrowProps(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var crate *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCrate && o.Bld < 0 && !o.Hidden {
			crate = o
			break
		}
	}
	if crate == nil {
		t.Fatal("no outdoor crate")
	}
	w.Teleport(p, w.Over, crate.X, crate.Y+20)
	p.Dir = DirUp
	w.PickUpProp(p, crate)
	if p.Hauling != crate || !crate.Hidden {
		t.Fatal("crate not picked up")
	}
	if w.carrySpeed(p) >= 1 {
		t.Fatal("carrying should slow you down")
	}
	p.Dir = DirDown
	tx, ty := p.TileXY()
	w.DropProp(p, false)
	if p.Hauling != nil || crate.Hidden || crate.TY != ty+1 || crate.TX != tx {
		t.Fatalf("crate not set down in front: at %d,%d (player %d,%d)", crate.TX, crate.TY, tx, ty)
	}
}

func TestGripCarryHandInAndPrisonPersists(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	post := w.BuildingByKind(BWarden)
	x, y := post.Outside()
	px, py := tileCenter(x, y+2)
	w.Teleport(p, w.Over, px, py)
	outlaw := w.SpawnPerson(PersonSpec{Name: "Vex Gallow", Look: Look{Race: Human, Skin: 0xc78c5e, Hair: HairMessy, HairC: 0x2b2424, Top: TopJerkin, C1: 0x5a3a2a, C2: 0x3a2a22, Pants: 0x2a2a2a, Boots: 0x1a1a1a}, Role: RoleTraveller, Born: w.dayIndex() - 30*DaysPerYear, Faction: "outlaw", Map: w.Over, X: px + 20, Y: py})
	outlaw.NPC.Bounty = 40
	w.knockOut(p, outlaw)
	if !outlaw.KO {
		t.Fatal("outlaw should be down")
	}
	// hold the grip key for the channel time
	p.Dir = DirRight
	g.In.SetAction(e.AGrip, true)
	g.updateGrip(tick)
	g.In.EndTick()
	for i := 0; i < 120 && !g.UI.TopIs("grip"); i++ {
		g.In.SetAction(e.AGrip, true)
		g.updateGrip(tick)
		g.In.EndTick()
	}
	if !g.UI.TopIs("grip") {
		t.Fatal("holding grip on a downed person should open the grip menu")
	}
	g.UI.reset()
	w.CarryActor(p, outlaw)
	if p.CarryingActor != outlaw || outlaw.CarriedBy != p {
		t.Fatal("not carrying the outlaw")
	}
	coins := p.Coins
	cx, cy := post.Center()
	w.Teleport(p, w.Over, cx, cy)
	w.DropActor(p)
	if !outlaw.NPC.Jailed || p.Coins <= coins {
		t.Fatalf("hand-in failed: jailed=%v coins %d->%d", outlaw.NPC.Jailed, coins, p.Coins)
	}
	// leave, let a day pass, save and reload: still in the cells
	w.Teleport(p, w.Over, px, py+200)
	runMinutes(w, 6*60)
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	o2 := g.W.ByName["Vex Gallow"]
	if o2 == nil || !o2.NPC.Jailed || o2.ID != outlaw.ID {
		t.Fatal("prisoner lost or freed after save and reload")
	}
	// the sentence ends and they walk free
	o2.NPC.JailUntil = g.W.Clock + 30
	runMinutes(g.W, 60)
	if o2.NPC.Jailed {
		t.Fatal("prisoner should be released when the sentence ends")
	}
}

// simulateDays runs the abstract daily life simulation (the part of the
// world that keeps going everywhere, near or far).
func simulateDays(w *World, days int) {
	for i := 0; i < days; i++ {
		w.Clock += 1440
		w.newDay()
	}
}

func chronicleOf(w *World, kinds ...HistKind) []string {
	var out []string
	for _, h := range w.History {
		for _, k := range kinds {
			if h.Kind == k && !h.Ancient {
				out = append(out, h.Text)
			}
		}
	}
	return out
}

// The world must live without the player: over years with no player at
// all, people court, marry, have children, grow up, grow old and die, and
// two different worlds produce different histories.
func TestWorldLivesWithoutThePlayer(t *testing.T) {
	run := func(seed uint64) *World {
		w := GenerateWorld(seed)
		w.SpawnRoster()
		w.Clock = 8 * 60
		simulateDays(w, 12*DaysPerYear)
		return w
	}
	a := run(11)
	b := run(12)
	for _, w := range []*World{a, b} {
		marr := chronicleOf(w, HMarriage)
		births := chronicleOf(w, HBirth)
		deaths := chronicleOf(w, HDeath)
		t.Logf("seed: %d marriage/engagement entries, %d births, %d deaths, %d people now", len(marr), len(births), len(deaths), len(w.Actors))
		if len(marr) == 0 {
			t.Error("no courtship ever led to an engagement or wedding in twelve years")
		}
		if len(births) == 0 {
			t.Error("no children were born in twelve years")
		}
	}
	same := 0
	ha := map[string]bool{}
	for _, s := range chronicleOf(a, HMarriage, HBirth, HDeath, HGeneral) {
		ha[s] = true
	}
	hb := chronicleOf(b, HMarriage, HBirth, HDeath, HGeneral)
	for _, s := range hb {
		if ha[s] {
			same++
		}
	}
	if len(hb) > 0 && same == len(hb) {
		t.Error("two worlds produced identical histories")
	}
}

func TestFamiliesPersistAcrossSave(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	// force a family into existence
	var adults []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && w.unmarriedAdult(a) {
			adults = append(adults, a)
		}
	}
	if len(adults) < 2 {
		t.Fatal("need two single adults")
	}
	ma, pa := adults[0], adults[1]
	w.Marry(ma, pa)
	baby := w.Birth(ma, pa)
	if baby == nil {
		t.Fatal("no baby")
	}
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	w2 := g.W
	b2 := w2.actorByID(baby.ID)
	m2 := w2.actorByID(ma.ID)
	if b2 == nil || b2.Name != baby.Name {
		t.Fatal("the child was lost on reload")
	}
	if b2.NPC.Parents[0] != ma.ID || m2.NPC.Spouse != pa.ID {
		t.Fatalf("family links lost: parents %v spouse %d", b2.NPC.Parents, m2.NPC.Spouse)
	}
	found := false
	for _, c := range m2.NPC.Children {
		if c == baby.ID {
			found = true
		}
	}
	if !found || !b2.Sheet.Look.Child {
		t.Fatal("child record incomplete after reload")
	}
	// a death persists too
	w2.KillActor(m2, "a test of mortality", nil)
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	m3 := g.W.actorByID(ma.ID)
	if m3 == nil || !m3.NPC.Dead || !m3.Removed {
		t.Fatal("death did not persist")
	}
}

func TestMagicProfilesDiffer(t *testing.T) {
	w := newTestWorld(t)
	affs := map[int]int{}
	var maxP float64
	n := 0
	for _, a := range w.Actors {
		if a.NPC == nil {
			continue
		}
		n++
		affs[a.NPC.Magic.Affinity]++
		if a.NPC.Magic.Potential > maxP {
			maxP = a.NPC.Magic.Potential
		}
	}
	if len(affs) < 3 {
		t.Fatalf("magical profiles too uniform: %v", affs)
	}
	if affs[-1] == 0 {
		t.Error("some people should have no innate magic")
	}
	t.Logf("%d people, affinities %s, strongest potential %.2f", n, fmt.Sprint(affs), maxP)
}

func TestWorldHasADeepAndDifferentHistory(t *testing.T) {
	a := GenerateWorld(101)
	b := GenerateWorld(202)
	ancient := func(w *World) (n int, earliest int) {
		earliest = 1 << 30
		for _, h := range w.History {
			if h.Ancient {
				n++
				if h.Year < earliest {
					earliest = h.Year
				}
			}
		}
		return
	}
	na, ea := ancient(a)
	nb, _ := ancient(b)
	if na < 40 || nb < 40 {
		t.Fatalf("history too thin: %d / %d entries", na, nb)
	}
	if StartYear-ea < 5000 {
		t.Fatalf("history should span thousands of years, earliest %d", ea)
	}
	if len(a.Relics) != 7 {
		t.Fatalf("expected seven relics, got %d", len(a.Relics))
	}
	same := 0
	hb := map[string]bool{}
	for _, h := range b.History {
		hb[h.Text] = true
	}
	for _, h := range a.History {
		if hb[h.Text] {
			same++
		}
	}
	if same > na/2 {
		t.Fatalf("two seeds share too much history (%d of %d)", same, na)
	}
	// the ruins know their story; books teach history
	w := newTestWorld(t)
	var ruin, shelf *Object
	for _, o := range w.Over.Objects {
		if o.Kind == ORuin {
			ruin = o
		}
		if o.Kind == OBookshelf && shelf == nil {
			shelf = o
		}
	}
	if ruin == nil {
		t.Fatal("no ruins in the world")
	}
	if msg := w.UseObject(w.Player, ruin); !strings.Contains(msg, "watchtower") {
		t.Fatalf("ruins should tell their history: %q", msg)
	}
	before := len(w.Player.P.Lore)
	if msg := w.UseObject(w.Player, shelf); msg != "library" {
		t.Fatalf("a bookshelf should open the library, got %q", msg)
	}
	books := w.Books()
	if len(books) < 12 {
		t.Fatalf("the library is thin: %d books", len(books))
	}
	for _, b := range books {
		if len(b.Pages) == 0 {
			t.Fatalf("%q has no pages", b.Title)
		}
	}
	w.finishBook(books[0])
	if len(w.Player.P.Lore) <= before {
		t.Fatal("finishing a history book should teach some history")
	}
}

func TestFindingARelicIsRecorded(t *testing.T) {
	w := newTestWorld(t)
	w.Player.Inv.Add(IRelicEye, 1)
	w.checkRelics()
	if !w.Relics[4].Found {
		t.Fatal("relic not marked found")
	}
	found := false
	for _, h := range w.History {
		if strings.Contains(h.Text, "found the Stormglass Eye") {
			found = true
		}
	}
	if !found {
		t.Fatal("discovery not in the chronicle")
	}
}

// Crafting: each station offers its recipes, materials are consumed, the
// timing game decides extra output, skill grows, and a workbench exists.
func TestCraftingAtStations(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	a := w.Player
	kinds := map[ObjKind]*Object{}
	for _, m := range w.Maps {
		for _, o := range m.Objects {
			if _, ok := stationOf(o.Kind); ok && kinds[o.Kind] == nil {
				kinds[o.Kind] = o
			}
		}
	}
	for _, k := range []ObjKind{OAnvil, OFurnace, OOven, OStove, OWorkbench} {
		o := kinds[k]
		if o == nil {
			t.Fatalf("no %s in the world", objNames[k])
		}
		if lbl := w.objectAction(a, o); !strings.HasPrefix(lbl, "Work at") {
			t.Fatalf("%s offers %q instead of a work action", objNames[k], lbl)
		}
	}
	var sword Recipe
	for _, r := range Recipes {
		if r.Out == ISword {
			sword = r
		}
	}
	if sword.TakeMaterials(a) {
		t.Fatal("crafted a sword without materials")
	}
	a.Inv.Add(IIronIngot, 4)
	a.Inv.Add(IWood, 2)
	before := a.Inv.Count(ISword)
	if !sword.TakeMaterials(a) {
		t.Fatal("could not take materials that were in the pack")
	}
	if a.Inv.Count(IIronIngot) != 2 || a.Inv.Count(IWood) != 1 {
		t.Fatalf("materials not consumed: ingots %d wood %d", a.Inv.Count(IIronIngot), a.Inv.Count(IWood))
	}
	msg := w.FinishCraft(a, sword, sword.Strikes)
	if a.Inv.Count(ISword) != before+2 || !strings.Contains(msg, "Masterwork") {
		t.Fatalf("perfect timing should give a masterwork extra: %q, swords %d", msg, a.Inv.Count(ISword))
	}
	sk := a.P.Skill("smithing")
	if sk <= 0 {
		t.Fatal("smithing skill did not grow")
	}
	// a better smith gets a wider timing window
	m := &CraftMenu{St: StAnvil}
	narrow := m.window(&PlayerData{})
	if m.window(a.P) <= narrow {
		t.Fatal("skill did not widen the timing window")
	}
	// skill survives a save and load
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	if got := g.W.Player.P.Skill("smithing"); got != sk {
		t.Fatalf("smithing skill %v did not survive save/load (got %v)", sk, got)
	}
}

// Typed conversation: answers come from what the villager actually knows.
func TestTypedConversationIsGrounded(t *testing.T) {
	w := newTestWorld(t)
	runUntil(w, 10, 1)
	bram := w.ByName["Bram Ironvale"]
	elsie := w.ByName["Elsie Ironvale"]
	marta := w.ByName["Marta Hollis"]
	ask := func(npc *Actor, s string) string {
		r, _ := w.Converse(npc, s)
		t.Logf("%s <- %q: %s", firstName(npc.Name), s, r)
		return r
	}
	if in, _ := w.Understand(newUtter("Where's the smithy?"), marta); in != IWherePlace {
		t.Fatalf("place question read as %v", in)
	}
	if in, who := w.Understand(newUtter("what do you think of Bram?"), marta); in != IAboutPerson || who != bram {
		t.Fatalf("person question read as %v %v", in, who)
	}
	// where someone is follows their real position
	r := ask(marta, "where is elsie")
	if b := w.BuildingAt(elsie.Map, elsie.X, elsie.Y); b != nil && !elsie.Sleeping && !strings.Contains(r, b.Name) && !strings.Contains(r, "over there") && !strings.Contains(r, "Just there") && !strings.Contains(r, "Turn around") {
		t.Fatalf("whereabouts %q don't match Elsie at %s", r, b.Name)
	}
	// family comes from the life records
	bram.NPC.Spouse = elsie.ID
	if r := ask(bram, "Are you married?"); !strings.Contains(r, "Elsie Ironvale") {
		t.Fatalf("Bram didn't name his spouse: %q", r)
	}
	// news only from events this person has heard
	ev := w.NewEvent(EvTheft, w.ByName["Oswin Pell"], marta, "square", 0.9, true)
	if r := ask(bram, "any news?"); strings.Contains(r, "stole from") {
		t.Fatalf("Bram repeated news he never heard: %q", r)
	}
	bram.NPC.Knows[ev.ID] = true
	if r := ask(bram, "any news?"); !strings.Contains(r, "Oswin") {
		t.Fatalf("Bram didn't pass on the theft he heard about: %q", r)
	}
	// a death is reported with its cause
	elsie.NPC.Dead, elsie.NPC.DeathCause, elsie.NPC.DeathDay = true, "of a fever", w.Day()
	if r := ask(marta, "where is Elsie?"); !strings.Contains(r, "fever") {
		t.Fatalf("death not reported: %q", r)
	}
	elsie.NPC.Dead = false
	// insults are remembered; hostility closes the conversation down
	aff := marta.NPC.R(w.Player.ID).Aff
	ask(marta, "you're an idiot")
	if marta.NPC.R(w.Player.ID).Aff >= aff || marta.NPC.RecallAbout(w.Player.ID, MemInsult) == nil {
		t.Fatal("insult had no effect")
	}
	marta.NPC.R(w.Player.ID).Aff = -80
	if r := ask(marta, "what's your name?"); !strings.Contains(r, "nothing to say") && !strings.Contains(r, "Go away") && !strings.Contains(r, "No.") {
		t.Fatalf("hostile villager still chatting: %q", r)
	}
	// children are never part of romance
	bea := w.ByName["Bea Ironvale"]
	bea.NPC.R(w.Player.ID).Fam = 80
	bea.NPC.R(w.Player.ID).Aff = 90
	before := bea.NPC.R(w.Player.ID).Attract
	ask(bea, "you're beautiful, kiss me")
	if bea.NPC.R(w.Player.ID).Attract != before {
		t.Fatal("romance progressed with a child")
	}
	// a scholar teaches real history, which goes into the player's lore
	mira := w.ByName["Mira Venn"]
	n0 := len(w.Player.P.Lore)
	ask(mira, "tell me about the ancient history of the valley")
	if len(w.Player.P.Lore) <= n0 {
		t.Fatal("the scholar's story wasn't recorded as lore")
	}
	// gibberish is admitted, not faked
	if in, _ := w.Understand(newUtter("blorf zzz quantum"), marta); in != IUnknown {
		t.Fatalf("gibberish understood as %v", in)
	}
}

// The character sheet changes real equipment.
func TestCharacterSheetEquips(t *testing.T) {
	g := newTestGame(t)
	a := g.W.Player
	a.Inv.Add(IIronHelm, 1)
	m := &CharacterMenu{sel: int(SlotHead)}
	m.opts = m.candidates(a, m.sel)
	found := false
	for i, id := range m.opts {
		if id == IIronHelm {
			m.psel, found = i, true
		}
	}
	if !found {
		t.Fatal("helm not offered for the head slot")
	}
	arm := a.P.ArmourValue()
	m.apply(g)
	if a.P.Equip[SlotHead] != IIronHelm || a.P.ArmourValue() <= arm {
		t.Fatal("choosing the helm did not wear it")
	}
	m.opts = m.candidates(a, m.sel)
	m.psel = 0 // (nothing)
	m.apply(g)
	if a.P.Equip[SlotHead] != INone {
		t.Fatal("choosing nothing did not take the helm off")
	}
	// gear can also be worn straight from the inventory
	g.UseItem(IIronHelm)
	if a.P.Equip[SlotHead] != IIronHelm {
		t.Fatal("using the helm from the inventory did not wear it")
	}
}

// The wider realm lives on its own: over a few years rulers change, wars
// are fought and end, towns grow or empty, parties come and go, and news
// reaches Thistledown only after travelling there.
func TestRealmLivesAndNewsTravels(t *testing.T) {
	run := func(seed uint64) *World {
		w := GenerateWorld(seed)
		w.SpawnRoster()
		w.Clock = 8 * 60
		simulateDays(w, 6*DaysPerYear)
		return w
	}
	a, b := run(21), run(22)
	for i, w := range []*World{a, b} {
		r := w.Realm
		if r == nil || len(r.Kingdoms) < 4 || len(r.Settlements) < 20 {
			t.Fatalf("world %d: realm too small", i)
		}
		wars := len(r.Wars)
		rulers := len(chronicleOf(w, HRuler))
		news := 0
		late := 0
		for _, n := range r.News {
			if n.Delivered {
				news++
				if n.Arrive <= n.Day {
					late++
				}
			}
		}
		parties := len(r.Parties)
		t.Logf("world %d: %d wars, %d ruler changes, %d parties, %d news delivered, %d remote chronicle entries", i, wars, rulers, parties, news, len(chronicleOf(w, HWar, HRuler, HDisaster, HFounding, HDiscovery, HBusiness, HGeneral, HDeath)))
		if news == 0 {
			t.Errorf("world %d: no news ever reached Thistledown", i)
		}
		if late > 0 {
			t.Errorf("world %d: %d news items arrived the same day they happened", i, late)
		}
		if wars+rulers+parties == 0 {
			t.Errorf("world %d: nothing happened in the realm in six years", i)
		}
		// villagers know some of it, and only delivered news
		heard := 0
		for _, ev := range w.Events {
			if ev.Kind != EvRealm {
				continue
			}
			for _, x := range w.Actors {
				if x.NPC != nil && x.NPC.Knows[ev.ID] {
					heard++
					break
				}
			}
		}
		if heard == 0 {
			t.Errorf("world %d: no villager heard any realm news", i)
		}
		for _, h := range w.History {
			if h.Remote && h.Known {
				found := false
				for _, n := range r.News {
					if n.Text == h.Text && n.Delivered {
						found = true
					}
				}
				if !found {
					t.Fatalf("world %d: chronicle marks %q known without its news arriving", i, h.Text)
				}
			}
		}
	}
	// two seeds, two different continents and histories
	if a.Realm.Kingdoms[1].Name == b.Realm.Kingdoms[1].Name && a.Realm.Settlements[6].Name == b.Realm.Settlements[6].Name {
		t.Error("two seeds produced the same realm")
	}
	// the realm survives saving, and the clock of news keeps running
	g := newTestGame(t)
	simulateDays(g.W, 40)
	nk := len(g.W.Realm.Settlements)
	k0 := g.W.Realm.Kingdoms[0].Ruler
	nn := len(g.W.Realm.News)
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	if len(g.W.Realm.Settlements) != nk || g.W.Realm.Kingdoms[0].Ruler != k0 || len(g.W.Realm.News) != nn {
		t.Fatal("realm changed across save/load")
	}
}

// Illness: the sick take to bed, it spreads at home, medicine helps, it
// comes up the road from a sick town, and it survives a save.
func TestIllnessSpreadsAndIsTreated(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	runUntil(w, 11, 1)
	bram := w.ByName["Bram Ironvale"]
	if !w.Sicken(bram, 1, "test") {
		t.Fatal("could not make Bram ill")
	}
	bram.NPC.Sick.Sev = 0.6
	w.chooseActivity(bram)
	if bram.NPC.Act == nil || bram.NPC.Act.Kind != ActSleep {
		t.Fatalf("a fevered smith should be in bed, is %v", bram.NPC.Act)
	}
	// medicine from the player
	w.Player.Inv.Add(IPotion, 1)
	aff := bram.NPC.R(w.Player.ID).Aff
	sev := bram.NPC.Sick.Sev
	r := w.GiveGift(bram, IPotion)
	if bram.NPC.Sick != nil && bram.NPC.Sick.Sev >= sev {
		t.Fatalf("medicine did nothing (%q)", r)
	}
	if bram.NPC.R(w.Player.ID).Aff <= aff {
		t.Fatal("bringing medicine didn't endear you")
	}
	// it survives a save
	w.Sicken(w.ByName["Marta Hollis"], 2, "test")
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if w.ByName["Marta Hollis"].NPC.Sick == nil || w.ByName["Marta Hollis"].NPC.Sick.Kind != 2 {
		t.Fatal("illness lost on load")
	}
	// the player catches it from close contact, and medicine helps
	m := w.ByName["Marta Hollis"]
	w.Teleport(w.Player, m.Map, m.X+10, m.Y)
	w.playerExposure(120)
	if w.Player.P.Exposure <= 0 {
		t.Fatal("no exposure standing next to a sick person")
	}
	w.Sicken(w.Player, 0, "test")
	w.Player.Inv.Add(IPotion, 1)
	g.UseItem(IPotion)
	if w.Player.P.Sick != nil {
		t.Fatal("a potion should clear a cold")
	}
	// fever comes up the road from a sick Kingsbridge and spreads
	ks := w.Realm.S("Kingsbridge")
	ks.Plague = 200
	cases := 0
	for d := 0; d < 40; d++ {
		w.CaravanDay = w.dayIndex()
		w.Clock += 1440
		w.newDay()
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Sick != nil && a.NPC.Sick.Kind == 2 && a != m {
				cases++
			}
		}
		if cases > 0 {
			break
		}
	}
	if cases == 0 {
		t.Fatal("forty days of caravans from a plague town brought no fever")
	}
}

// Romance: adults only, consent matters, a ring and Restday make a
// marriage, the spouse's home becomes yours, children can follow, and it
// all survives a save.
func TestPlayerRomanceAndFamily(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	runUntil(w, 12, 1)
	bea := w.ByName["Bea Ironvale"]
	bea.NPC.R(p.ID).Aff, bea.NPC.R(p.ID).Attract, bea.NPC.R(p.ID).Fam = 90, 90, 90
	w.AskCourt(bea)
	if bea.NPC.R(p.ID).Romance != RomNone || p.P.Courting != 0 {
		t.Fatal("a child was courted")
	}
	var love *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Spouse == 0 && a.NPC.Courting == 0 && a.NPC.Home != nil {
			if ok, _ := w.canRomance(a); ok {
				love = a
				break
			}
		}
	}
	if love == nil {
		t.Fatal("no single adult in the village")
	}
	r := love.NPC.R(p.ID)
	r.Aff, r.Attract, r.Fam = 10, 0, 30
	w.AskCourt(love)
	if r.Romance == RomCourting {
		t.Fatal("someone who barely likes you said yes")
	}
	r.Aff, r.Attract = 60, 35
	if reply := w.AskCourt(love); r.Romance != RomCourting || p.P.Courting != love.ID {
		t.Fatalf("courtship refused at high affection: %q", reply)
	}
	if reply := w.Propose(love); r.Romance == RomEngaged {
		t.Fatalf("engaged without a ring: %q", reply)
	}
	p.Inv.Add(IRing, 1)
	r.Aff, r.Attract = 85, 70
	if reply := w.Propose(love); r.Romance != RomEngaged {
		t.Fatalf("proposal with a ring refused: %q", reply)
	}
	// the wedding is set for restday at eleven: be at the chapel
	var wed *Ceremony
	for _, c := range w.Ceremonies {
		if c.Player {
			wed = c
		}
	}
	if wed == nil || !w.isRestDayIndex(wed.Day) {
		t.Fatal("no wedding set for restday")
	}
	w.Clock = float64(wed.Day-w.DayOffset)*1440 + 11.2*60
	ch := w.chapel()
	cx, cy := ch.Center()
	w.Teleport(p, ch.Map, cx, cy)
	w.ceremoniesTick()
	if p.P.Spouse != love.ID || love.NPC.Spouse != p.ID {
		t.Fatal("no wedding on Restday")
	}
	if !w.HasKey(p, love.NPC.Home) {
		t.Fatal("the spouse's home isn't yours to enter")
	}
	if love.NPC.Bed != nil && !w.mayUseBed(p, love.NPC.Bed) {
		t.Fatal("can't sleep in the marriage bed")
	}
	// a child
	love.NPC.Expecting = 1
	w.Clock += 1440
	w.newDay()
	if len(p.P.Children) != 1 {
		t.Fatal("no child born to the player's family")
	}
	kid := w.actorByID(p.P.Children[0])
	if kid == nil || kid.NPC.Parents[1] != p.ID || kid.NPC.Parents[0] != love.ID {
		t.Fatal("the child doesn't know its parents")
	}
	if ok, _ := w.canRomance(kid); ok {
		t.Fatal("your own child is romanceable")
	}
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	sp := w.actorByID(p.P.Spouse)
	if sp == nil || sp.NPC.Spouse != p.ID || len(p.P.Children) != 1 || w.actorByID(p.P.Children[0]) == nil {
		t.Fatal("marriage or child lost on load")
	}
	w.EndRomance(sp)
	if p.P.Spouse != 0 || sp.NPC.Spouse != 0 {
		t.Fatal("couldn't end the marriage")
	}
}

// Wounds land on a body part, armour helps, bleeding drains health until
// bandaged, a hurt arm weakens your swing, and an iron arm can be fitted.
func TestWoundsByBodyPart(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Survival = 2
	wolf := w.SpawnWolf(w.Over, p.X+200, p.Y, false, false, false)
	parts := map[string]int{}
	for i := 0; i < 400; i++ {
		p.P.Injury = Injuries{}
		p.HP = p.MaxHP
		w.woundPlayer(p, wolf, 40, false)
		inj := p.P.Injury
		switch {
		case inj.Head > 0:
			parts["head"]++
		case inj.Bleed > 0:
			parts["torso"]++
		case inj.Arm > 0:
			parts["arm"]++
		case inj.Leg > 0:
			parts["leg"]++
		}
	}
	t.Logf("unarmoured: %v", parts)
	if len(parts) < 4 {
		t.Fatalf("wounds don't land on every part: %v", parts)
	}
	// a helm makes head wounds rarer
	p.Inv.Add(IIronHelm, 1)
	w.Equip(p, IIronHelm)
	heads := 0
	for i := 0; i < 400; i++ {
		p.P.Injury = Injuries{}
		w.woundPlayer(p, wolf, 40, false)
		if p.P.Injury.Head > 0 {
			heads++
		}
	}
	if heads >= parts["head"] {
		t.Fatalf("a helm didn't protect the head (%d vs %d)", heads, parts["head"])
	}
	// bleeding drains health; a bandage stops it
	p.P.Injury = Injuries{Bleed: 30}
	p.HP = 80
	w.updateInjuries(p, 5, 1)
	if p.HP >= 80 {
		t.Fatal("bleeding didn't drain health")
	}
	p.Inv.Add(IBandage, 1)
	g.UseItem(IBandage)
	if p.P.Injury.Bleed != 0 {
		t.Fatal("the bandage didn't stop the bleeding")
	}
	// a hurt arm weakens the swing; a lost one more; iron helps
	p.P.Injury = Injuries{Arm: 10}
	if p.P.ArmFactor() >= 1 {
		t.Fatal("hurt arm has no effect")
	}
	p.P.Injury = Injuries{LostArmR: true}
	lost := p.P.ArmFactor()
	w.RefreshLook(p)
	if !p.Sheet.Look.NoArmR {
		t.Fatal("the lost arm still shows")
	}
	p.Inv.Add(IIronArm, 1)
	g.UseItem(IIronArm)
	if !p.P.Prosthetic || p.P.ArmFactor() <= lost || !p.Sheet.Look.IronArmR || p.Sheet.Look.NoArmR {
		t.Fatal("the iron arm wasn't fitted")
	}
	// wounds heal with time
	p.P.Injury = Injuries{Leg: 2}
	w.updateInjuries(p, 1, 180)
	if p.P.Injury.Leg != 0 {
		t.Fatal("leg didn't heal in three hours")
	}
}

// The library grows: the scholar writes up each season that had news.
func TestScholarWritesChronicles(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	simulateDays(w, 2*DaysPerYear)
	if len(w.WrittenBooks) == 0 {
		t.Fatal("two years passed and Mira wrote nothing")
	}
	b := w.WrittenBooks[0]
	t.Logf("%q by %s, %d pages", b.Title, b.Author, len(b.Pages))
	for _, l := range b.Lore {
		for _, h := range w.History {
			if h.Text == l && h.Remote && !h.Known {
				t.Fatalf("the chronicle records news that never reached the valley: %q", l)
			}
		}
	}
	n := len(w.WrittenBooks)
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	if len(g.W.WrittenBooks) != n {
		t.Fatal("written books lost on load")
	}
}

// Eleven peoples: each paints, lives as long as its kind, has its gift, and
// is met with the village's opinions of its kind.
func TestElevenPeoples(t *testing.T) {
	if NumRaces != 11 {
		t.Fatalf("%d races, want 11", NumRaces)
	}
	for r := Race(0); r < NumRaces; r++ {
		if RaceNames[r] == "" || RaceBlurb[r] == "" || len(RaceSkins(r)) == 0 || lifespan(r) <= adultAge(r) {
			t.Fatalf("race %d is missing data", r)
		}
		l := Look{Race: r, Skin: RaceSkins(r)[0], HairC: 0x804020, Top: TopTunic}
		if NewSheet(l) == nil {
			t.Fatalf("%s doesn't paint", RaceNames[r])
		}
	}
	hp := map[Race]float64{}
	for _, r := range []Race{Human, Giant, Faelorn, Hollowborn, Cinderkin, Wyrmblood, Wildkin} {
		g := &Game{Set: DefaultSettings(), SaveDir: t.TempDir(), In: &e.Input{}, R: &Renderer{}}
		g.UI = newUI(g)
		pd := NewPlayerData()
		pd.Race = r
		pd.Look = Look{Race: r, Skin: RaceSkins(r)[0], Top: TopTunic}
		g.StartNew("Test", pd, 5)
		p := g.W.Player
		hp[r] = p.MaxHP
		switch r {
		case Giant:
			if !p.Big {
				t.Fatal("a giant isn't big")
			}
		case Hollowborn:
			marta := g.W.ByName["Marta Hollis"]
			if marta.NPC.R(p.ID).Aff >= 0 || marta.NPC.R(p.ID).Fear <= 0 {
				t.Fatal("the village isn't wary of the Hollowborn")
			}
			hw := g.W.SpawnWolf(g.W.Over, p.X+300, p.Y, true, false, false)
			if raceDamageTaken(p, hw) >= 1 {
				t.Fatal("Hollowborn take full damage from the Hollowing")
			}
		case Wyrmblood:
			if p.P.ArmourValue() <= 0 {
				t.Fatal("no natural armour for scales")
			}
		case Faelorn:
			a0 := p.P.Arcana
			g.W.Grow(p, "arcana", 1, 0)
			gain := p.P.Arcana - a0
			pd2 := NewPlayerData()
			p.P = pd2
			pd2.Race = Stoneborn
			pd2.Arcana = a0
			g.W.Grow(p, "arcana", 1, 0)
			if gain <= pd2.Arcana-a0 {
				t.Fatal("Faelorn don't learn magic faster")
			}
		}
	}
	if hp[Giant] <= hp[Human] || hp[Faelorn] >= hp[Human] {
		t.Fatalf("racial health doesn't differ: %v", hp)
	}
}

// A save from a version that generated different IDs still loads with
// every relationship pointing at the right person.
func TestLoadSurvivesShiftedIDs(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	marta, bram, elsie := w.ByName["Marta Hollis"], w.ByName["Bram Ironvale"], w.ByName["Elsie Ironvale"]
	marta.NPC.R(w.Player.ID).Aff = 77
	bram.NPC.R(elsie.ID).Aff = 66
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	// pretend the save came from a build whose IDs were 9 higher
	shift := func(id int) int {
		if id == 0 {
			return 0
		}
		return id + 9
	}
	sd.Player.ID = shift(sd.Player.ID)
	for i := range sd.NPCs {
		as := &sd.NPCs[i]
		as.ID = shift(as.ID)
		rel := map[int]*Rel{}
		for k, v := range as.Rel {
			rel[shift(k)] = v
		}
		as.Rel = rel
		if as.Life != nil {
			as.Life.Spouse = shift(as.Life.Spouse)
			for j := range as.Life.Children {
				as.Life.Children[j] = shift(as.Life.Children[j])
			}
			as.Life.Parents[0], as.Life.Parents[1] = shift(as.Life.Parents[0]), shift(as.Life.Parents[1])
		}
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w = g.W
	m2, b2, e2 := w.ByName["Marta Hollis"], w.ByName["Bram Ironvale"], w.ByName["Elsie Ironvale"]
	if m2.NPC.R(w.Player.ID).Aff != 77 {
		t.Fatalf("Marta forgot the player (aff %v)", m2.NPC.R(w.Player.ID).Aff)
	}
	if b2.NPC.R(e2.ID).Aff != 66 {
		t.Fatal("Bram's feelings for Elsie point at someone else")
	}
	if b2.NPC.Spouse != e2.ID {
		t.Fatal("Bram's spouse is no longer Elsie")
	}
	seen := map[int]bool{}
	for _, a := range w.Actors {
		if seen[a.ID] {
			t.Fatalf("two actors share ID %d", a.ID)
		}
		seen[a.ID] = true
	}
	// an older save that never stored the player's ID
	sd2, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	sd2.Player.ID = 0
	if err := g.loadSave(sd2); err != nil {
		t.Fatal(err)
	}
	if g.W.ByName["Marta Hollis"].NPC.R(g.W.Player.ID).Aff != 77 {
		t.Fatal("couldn't work out the player's ID in an old save")
	}
}

// The relics lie where their histories say, and each way of finding one works.
func TestRelicsCanBeFoundWhereHistoryPutThem(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	for _, rl := range w.Relics {
		rl.Found = false
	}
	// river: out of reach until the water freezes
	w.Relics[0].Where = "river"
	w.placeGlint(w.Over, relicItems[0])
	var glint *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OGlint && o.Items[relicItems[0]] > 0 {
			glint = o
		}
	}
	if glint == nil {
		t.Fatal("no glint placed in the river")
	}
	if msg, _ := w.useRelicObject(p, glint); p.Inv.Count(relicItems[0]) > 0 {
		t.Fatalf("took the relic from open water: %q", msg)
	}
	w.SetTile(w.Over, glint.TX, glint.TY, TIce)
	w.useRelicObject(p, glint)
	if p.Inv.Count(relicItems[0]) == 0 || !w.Relics[0].Found {
		t.Fatal("couldn't take the relic from the frozen river")
	}
	// tomb: dig with a pickaxe; it's a crime
	w.Relics[1].Where = "tomb"
	var grave *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OGrave && o.Name == "" && len(o.Items) == 0 {
			grave = o
		}
	}
	grave.Items = map[ItemID]int{relicItems[1]: 1}
	if msg, _ := w.useRelicObject(p, grave); !strings.Contains(msg, "worn") {
		t.Fatalf("reading the stone: %q", msg)
	}
	p.Inv.Add(IPickaxe, 1)
	p.P.Weapon = IPickaxe
	if lbl := w.objectAction(p, grave); lbl != "Dig up the grave" {
		t.Fatalf("no dig action with a pickaxe: %q", lbl)
	}
	w.useRelicObject(p, grave)
	if p.Inv.Count(relicItems[1]) == 0 {
		t.Fatal("dug the grave and found nothing")
	}
	// shards: three pieces reforged at the anvil
	w.Relics[2].Where = "shards"
	p.Inv.Add(IRelicShard, 3)
	r := w.shardRecipe()
	if r == nil || r.Out != relicItems[2] || !r.TakeMaterials(p) {
		t.Fatal("no reforging recipe for the shards")
	}
	w.FinishCraft(p, *r, r.Strikes)
	if p.Inv.Count(relicItems[2]) == 0 {
		t.Fatal("reforging didn't make the relic")
	}
	// monks: Brother Aldo hands it over only to someone he trusts who knows its story
	w.Relics[3].Where = "monks"
	aldo := w.ByName["Brother Aldo"]
	w.AskMonkRelic(aldo)
	if p.Inv.Count(relicItems[3]) > 0 {
		t.Fatal("Aldo gave it to a stranger who'd never heard of it")
	}
	p.P.LearnLore(&HistEntry{Text: "Something about " + w.Relics[3].Name})
	w.AskMonkRelic(aldo)
	if p.Inv.Count(relicItems[3]) > 0 {
		t.Fatal("Aldo gave it to someone he barely knows")
	}
	aldo.NPC.R(p.ID).Aff, aldo.NPC.R(p.ID).Trust = 90, 50
	w.AskMonkRelic(aldo)
	if p.Inv.Count(relicItems[3]) == 0 {
		t.Fatal("Aldo wouldn't part with it even trusting you")
	}
	// north: a party finds it abroad, word comes, the caravan sells it
	w.Relics[4].Where = "north"
	party := &Party{Name: "the Test Lanterns", Home: "Kingsbridge", JobKind: 0, Job: "clear the barrows of somewhere"}
	for i := 0; i < 400 && w.Relics[4].Party == ""; i++ {
		w.partyFindsRelic(party, w.Day(), w.realmRand(i))
	}
	if w.Relics[4].Party == "" {
		t.Fatal("the party never found it")
	}
	for _, nw := range w.Realm.News {
		nw.Arrive = 0
	}
	w.deliverNews(w.Day(), true)
	if w.relicForSale() != 4 {
		t.Fatal("the relic isn't for sale after the news arrived")
	}
	p.Coins = caravanRelicPrice
	w.BuyRelic()
	if p.Inv.Count(relicItems[4]) == 0 || !w.Relics[4].Found {
		t.Fatal("couldn't buy the relic")
	}
}

// Anyone can swim, slowly; it tires you, and an empty breath means drowning.
func TestSwimming(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	// find a river tile with water to the east and dry land west of it
	var sx, sy int
	for y := 30; y < w.Over.H-2 && sx == 0; y++ {
		for x := 2; x < 40; x++ {
			if !w.Over.At(x, y).IsWater() && w.Over.At(x, y).Walkable() && w.Over.At(x+1, y).IsWater() && w.Over.At(x+2, y).IsWater() && w.Over.Block[y*w.Over.W+x] == 0 {
				sx, sy = x, y
				break
			}
		}
	}
	if sx == 0 {
		t.Fatal("no river bank found")
	}
	x, y := tileCenter(sx, sy)
	w.Teleport(p, w.Over, x, y)
	for i := 0; i < 90 && !p.Swimming; i++ {
		w.movePlayer(p, 1.2, 0)
	}
	if !p.Swimming {
		t.Fatalf("couldn't wade in (at %d,%d)", int(p.X)/TS, int(p.Y)/TS)
	}
	st := p.St
	w.updatePlayerStats(p, 1)
	if p.St >= st {
		t.Fatal("swimming didn't tire you")
	}
	p.St = 0
	hp := p.HP
	w.Survival = 2
	w.updatePlayerStats(p, 1)
	if p.HP >= hp {
		t.Fatal("no danger with an empty breath")
	}
	// you can't swim carrying something
	p.Swimming = false
	w.Teleport(p, w.Over, x, y)
	p.Hauling = &Object{Kind: OCrate}
	for i := 0; i < 90; i++ {
		w.movePlayer(p, 1.2, 0)
	}
	if p.Swimming {
		t.Fatal("swam while carrying a crate")
	}
	p.Hauling = nil
}

// Acceptance 9: companions follow you between places, use the tavern's
// furniture with you, regroup after you change map, fight beside you, and
// go home when asked.
func TestCompanionsFollowSitRegroupAndFight(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	runUntil(w, 12, 1)
	bram := w.ByName["Bram Ironvale"]
	bram.NPC.R(p.ID).Aff = 10
	if w.AskCompanion(bram); bram.NPC.Companion {
		t.Fatal("a near-stranger agreed to come along")
	}
	bram.NPC.R(p.ID).Aff = 70
	if msg := w.AskCompanion(bram); !bram.NPC.Companion {
		t.Fatalf("a friend refused: %q", msg)
	}
	step := func(secs float64) {
		for i := 0; i < int(secs*60); i++ {
			w.Step(tick)
		}
	}
	// sit in the tavern: the companion finds a seat nearby
	kettle := w.buildingNamed("The Gilded Kettle")
	var chair *Object
	for _, o := range kettle.Map.Objects {
		if o.Kind == OChair && o.Bld == kettle.ID && o.FreeSpot(SpSit, p) >= 0 {
			chair = o
			break
		}
	}
	if chair == nil {
		t.Fatal("no free chair in the Kettle")
	}
	w.Teleport(p, chair.Map, chair.X, chair.Y+20)
	w.SitOn(p, chair, chair.FreeSpot(SpSit, p))
	for i := 0; i < 90 && bram.Seat == nil; i++ {
		step(1)
	}
	if bram.Seat == nil || dist(bram.X, bram.Y, p.X, p.Y) > 5*TS {
		t.Fatalf("companion didn't sit with you (at %d,%d on %s, act %v)", int(bram.X)/TS, int(bram.Y)/TS, bram.Map.Name, bram.NPC.Act.Label)
	}
	w.StandUp(p)
	// go somewhere else: they catch up
	up := w.Maps["kettle_up"]
	if up == nil {
		t.Fatal("no upper floor")
	}
	ux, uy := tileCenter(up.W/2, up.H/2)
	for y := 0; y < up.H; y++ {
		for x := 0; x < up.W; x++ {
			if up.Walkable(x, y) {
				ux, uy = tileCenter(x, y)
			}
		}
	}
	w.Teleport(p, up, ux, uy)
	for i := 0; i < 120 && bram.Map != up; i++ {
		step(1)
	}
	if bram.Map != up {
		t.Fatalf("companion didn't regroup upstairs (on %s)", bram.Map.Name)
	}
	// a wolf: they fight it
	w.Teleport(p, w.Over, tileCenterX(60), tileCenterY(50))
	for i := 0; i < 120 && bram.Map != w.Over; i++ {
		step(1)
	}
	wolf := w.SpawnWolf(w.Over, p.X+60, p.Y, false, false, false)
	fought := false
	for i := 0; i < 60*40 && !fought; i++ {
		w.Step(tick)
		if bram.NPC.Act != nil && bram.NPC.Act.Kind == ActCompanion && bram.NPC.Act.I >= 0 && wolf.HP < wolf.MaxHP {
			fought = true
		}
	}
	if !fought {
		t.Fatal("companion didn't fight the wolf")
	}
	// send them home; they persist as companions across a save until then
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	w = g.W
	b2 := w.ByName["Bram Ironvale"]
	if !b2.NPC.Companion || len(w.Player.P.Companions) != 1 {
		t.Fatal("companionship lost on load")
	}
	w.Dismiss(b2, "")
	if b2.NPC.Companion || len(w.Player.P.Companions) != 0 {
		t.Fatal("couldn't send them home")
	}
}

func tileCenterX(x int) float64 { cx, _ := tileCenter(x, 0); return cx }
func tileCenterY(y int) float64 { _, cy := tileCenter(0, y); return cy }

// A home of your own: buy the cottage, make furniture, set it up, sleep in
// your own bed, rearrange and pack things up, and keep it all in a save.
func TestHomeOfYourOwn(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	oswin := w.ByName["Oswin Pell"]
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = 10
	w.BuyCottage(oswin)
	if cottage.Owner == p {
		t.Fatal("bought a house with ten coins")
	}
	p.Coins = cottagePrice
	w.BuyCottage(oswin)
	if cottage.Owner != p || !w.HasKey(p, cottage) {
		t.Fatal("the cottage isn't yours after paying")
	}
	// a bed from the workbench
	var bed Recipe
	for _, r := range Recipes {
		if r.Out == IBedKit {
			bed = r
		}
	}
	p.Inv.Add(IWood, 4)
	p.Inv.Add(IWheat, 2)
	p.Inv.Add(IPelt, 1)
	if !bed.TakeMaterials(p) {
		t.Fatal("couldn't make a bed kit")
	}
	w.FinishCraft(p, bed, 1)
	p.Inv.Add(IChairKit, 1)
	p.Inv.Add(IChestKit, 1)
	// outside, kits don't work
	if msg := w.PlaceKit(p, IChairKit); !strings.Contains(msg, "home") {
		t.Fatalf("placed furniture in the street: %q", msg)
	}
	// stand inside facing up, set things down on free floor
	place := func(id ItemID) *Object {
		for y := cottage.Y + 1; y < cottage.Y+cottage.H-2; y++ {
			for x := cottage.X + 1; x < cottage.X+cottage.W-1; x++ {
				cx, cy := tileCenter(x, y+1)
				w.Teleport(p, cottage.Map, cx, cy)
				p.Dir = DirUp
				n := len(cottage.Map.Objects)
				w.PlaceKit(p, id)
				if len(cottage.Map.Objects) > n {
					return cottage.Map.Objects[len(cottage.Map.Objects)-1]
				}
			}
		}
		return nil
	}
	bedObj := place(IBedKit)
	chair := place(IChairKit)
	chest := place(IChestKit)
	if bedObj == nil || chair == nil || chest == nil {
		t.Fatal("couldn't furnish the cottage")
	}
	if !w.mayUseBed(p, bedObj) || w.UseObject(p, bedObj) != "sleep" {
		t.Fatal("can't sleep in your own bed")
	}
	chest.Items[IApple] = 3
	// pick up the chair and pack it
	w.PickUpProp(p, chair)
	if p.Hauling != chair {
		t.Fatal("couldn't pick up your own chair")
	}
	p.Hauling = nil
	w.ShowObject(chair)
	w.PackUp(p, chair)
	if p.Inv.Count(IChairKit) != 1 {
		t.Fatal("packing up didn't give the kit back")
	}
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	w = g.W
	c2 := w.buildingNamed("Vacant Cottage")
	if c2.Owner != w.Player || c2.Display() == "Vacant Cottage" {
		t.Fatal("house ownership or name lost on load")
	}
	beds, apples := 0, 0
	for _, o := range c2.Map.Objects {
		if o.Placed && o.Kind == OBed {
			beds++
		}
		if o.Placed && o.Kind == OChest {
			apples = o.Items[IApple]
		}
	}
	if beds != 1 || apples != 3 {
		t.Fatalf("furniture lost on load (beds %d, apples %d)", beds, apples)
	}
}

// Horses: bought from the farmer, ridden fast, left outside doors, called
// with a whistle, and kept in saves.
func TestHorses(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	gil := w.ByName["Gil Barrow"]
	p.Coins = horsePrice
	w.BuyHorse(gil)
	h := w.myHorse()
	if h == nil || p.Coins != 0 {
		t.Fatal("no horse after paying")
	}
	x, y := tileCenter(60, 46)
	w.Teleport(p, w.Over, x, y)
	h.X, h.Y = x+20, y
	if msg := w.Mount(p, h); msg != "" || p.Riding != h {
		t.Fatalf("couldn't mount: %q", msg)
	}
	// riding is faster than walking
	g.In = &e.Input{}
	start := p.X
	for i := 0; i < 60; i++ {
		g.In.SetAction(e.ARight, true)
		g.Update()
		g.In.EndTick()
	}
	ridden := p.X - start
	w.Dismount(p)
	start = p.X
	for i := 0; i < 60; i++ {
		g.In.SetAction(e.ARight, true)
		g.Update()
		g.In.EndTick()
	}
	walked := p.X - start
	g.In.SetAction(e.ARight, false)
	t.Logf("ridden %.0f px, walked %.0f px in a second", ridden, walked)
	if ridden < walked*1.5 {
		t.Fatal("riding isn't faster than walking")
	}
	// you can't ride indoors: you get down and the horse stays out
	w.Mount(p, h)
	kettle := w.buildingNamed("The Gilded Kettle")
	kx, ky := kettle.Center()
	w.Teleport(p, kettle.Map, kx, ky)
	w.horseRules(p)
	if p.Riding != nil || w.BuildingAt(h.Map, h.X, h.Y) != nil {
		t.Fatal("rode into the tavern")
	}
	// whistle from outside and it comes
	w.Teleport(p, w.Over, x+200, y)
	w.Whistle(p)
	for i := 0; i < 60*15; i++ {
		w.updateHorses(tick)
	}
	if dist(h.X, h.Y, p.X, p.Y) > 60 {
		t.Fatalf("the horse didn't come when called (%.0f px away)", dist(h.X, h.Y, p.X, p.Y))
	}
	// wolves don't eat it, swords don't hurt it
	hp := h.HP
	w.Damage(p, h, 50, 1, 0, 0, false)
	if h.HP != hp {
		t.Fatal("the horse was hurt")
	}
	w.Mount(p, h)
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	if g.W.Player.Riding == nil || g.W.myHorse() == nil {
		t.Fatal("horse or riding lost on load")
	}
}

// Rumours have sources, grow in the telling, can blame the wrong person,
// and culprits lie.
func TestRumoursDistortAndHaveSources(t *testing.T) {
	w := newTestWorld(t)
	oswin, marta, wen, lark := w.ByName["Oswin Pell"], w.ByName["Marta Hollis"], w.ByName["Wen Lo"], w.ByName["Lark"]
	ev := w.NewEvent(EvTheft, oswin, marta, "square", 0.9, true)
	marta.NPC.Knows[ev.ID] = true
	// the culprit never names himself
	oswin.NPC.Knows[ev.ID] = true
	if txt := w.eventText(ev, oswin); strings.Contains(txt, "Oswin") {
		t.Fatalf("the thief confessed: %q", txt)
	}
	// told on: the hearer knows who told them
	w.shareEvent(marta, lark, ev)
	h := lark.NPC.hearsay(ev.ID)
	if h == nil || h.From != marta.ID || h.How != 1 {
		t.Fatal("no source recorded")
	}
	lark.NPC.lastTold = ev.ID
	if src := w.sourceTalk(lark); !strings.Contains(src, "Marta") {
		t.Fatalf("Lark can't say where she heard it: %q", src)
	}
	// over many retellings, some versions grow and some blame the wrong person
	grew, misblamed := 0, 0
	for i := 0; i < 300; i++ {
		delete(wen.NPC.Knows, ev.ID)
		delete(wen.NPC.Src, ev.ID)
		w.shareEvent(lark, wen, ev)
		hh := wen.NPC.hearsay(ev.ID)
		if hh.Big > 0 {
			grew++
		}
		if hh.Blame != 0 {
			misblamed++
		}
	}
	t.Logf("of 300 retellings: %d grew, %d blamed someone else", grew, misblamed)
	if grew == 0 || misblamed == 0 {
		t.Fatal("rumours never change in the telling")
	}
	// whoever is wrongly blamed is the one people turn against
	wen.NPC.Src[ev.ID] = &Hearsay{From: lark.ID, How: 1, Blame: marta.ID}
	before := w.ByName["Gil Barrow"].NPC.R(marta.ID).Aff
	w.shareEvent(wen, w.ByName["Gil Barrow"], ev)
	gil := w.ByName["Gil Barrow"]
	if b := w.believedCulprit(gil.NPC, ev); b == oswin.ID {
		// the retelling may have shifted again; check the opinion followed the belief
		if gil.NPC.R(oswin.ID).Aff >= 0 {
			t.Fatal("opinion didn't follow belief")
		}
	} else if b == marta.ID && gil.NPC.R(marta.ID).Aff >= before {
		t.Fatal("the wrongly blamed suffered nothing")
	}
}

// Warden ranks: the Captain examines you when your Valor is enough; beat
// her in a spar and you're promoted.
func TestWardenPromotionExam(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	rhea := w.ByName["Captain Rhea Stonehart"]
	p.P.Rank = 1
	p.P.RankExam = true
	w.StartSpar(p, rhea)
	w.endSpar(rhea, p) // she wins
	if p.P.Rank != 1 || p.P.RankExam {
		t.Fatal("promoted after losing the exam")
	}
	p.P.RankExam = true
	w.StartSpar(p, rhea)
	w.endSpar(p, rhea)
	if p.P.Rank != 2 {
		t.Fatal("not promoted after beating the Captain")
	}
	heard := false
	for _, ev := range w.Events {
		if ev.Kind == EvPromotion && w.ByName["Tobin Reed"].NPC.Knows[ev.ID] {
			heard = true
		}
	}
	if !heard {
		t.Fatal("the other Wardens didn't hear about the promotion")
	}
}

// Banking: deposits survive a knockout and earn interest; loans must be repaid.
func TestBanking(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	oswin := w.ByName["Oswin Pell"]
	p.Coins = 500
	w.Deposit(400)
	if p.Coins != 100 || p.P.Bank != 400 {
		t.Fatal("deposit failed")
	}
	g.recoverFromKO()
	if p.P.Bank != 400 {
		t.Fatal("a knockout touched the strongbox")
	}
	for i := 0; i < 10; i++ {
		w.Clock += 1440
		w.newDay()
	}
	if p.P.Bank <= 400 {
		t.Fatal("no interest after ten days")
	}
	if msg := w.Borrow(oswin); p.P.Loan != 0 && oswin.NPC.R(p.ID).Trust < 15 && oswin.NPC.R(p.ID).Aff < 30 {
		t.Fatalf("lent to a stranger: %q", msg)
	}
	oswin.NPC.R(p.ID).Trust = 40
	coins := p.Coins
	w.Borrow(oswin)
	if p.Coins != coins+loanAmount || p.P.Loan <= loanAmount {
		t.Fatal("loan not given with interest owed")
	}
	// let it go unpaid
	for i := 0; i < loanDays+12; i++ {
		w.Clock += 1440
		w.newDay()
	}
	if p.P.Loan != 0 || w.Crime.Bounty <= 0 {
		t.Fatal("an unpaid debt never reached the Wardens")
	}
}

// Accessibility: captions describe nearby sounds when switched on; the
// settings menu reaches every gameplay and accessibility option.
func TestCaptionsAndSettings(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.Sound("howl", w.Player)
	if len(w.Captions) != 0 {
		t.Fatal("captions shown while switched off")
	}
	g.Set.Captions = true
	w.CaptionsOn = true
	w.Sound("howl", w.Player)
	if len(w.Captions) != 1 || !strings.Contains(w.Captions[0].Text, "wolf") {
		t.Fatalf("no caption for a howl: %+v", w.Captions)
	}
	far := w.SpawnWolf(w.Over, w.Player.X+40*TS, w.Player.Y, false, false, false)
	w.Sound("growl", far)
	if len(w.Captions) != 1 {
		t.Fatal("captioned a sound far out of earshot")
	}
	for i := 0; i < 200; i++ {
		w.Step(tick)
	}
	if len(w.Captions) != 0 {
		t.Fatal("captions never fade")
	}
	m := &SettingsMenu{}
	g.In = &e.Input{}
	m.Update(g)
	joined := strings.Join(m.labels, "|")
	for _, want := range []string{"Survival needs", "Handheld camera lens", "Sound captions", "Colour-blind markers", "Allow finishing", "Ask for SIN"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("settings menu lacks %q", want)
		}
	}
	// every setting is reachable from exactly one section, and described
	seen := map[int]int{}
	for _, c := range settingCats {
		for _, r := range c.rows {
			seen[r]++
		}
	}
	for r := 0; r < len(m.labels)-1; r++ {
		if seen[r] != 1 {
			t.Fatalf("setting %q is in %d sections", m.labels[r], seen[r])
		}
		if settingDesc[r] == "" {
			t.Fatalf("setting %q has no description", m.labels[r])
		}
	}
}

// Generations: the player ages and dies; a grown child carries on with the
// family's house and savings and their own life; or a newcomer starts over
// in the same world. Ancestors keep their graves.
func TestDeathAndSuccession(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	// a family: married, with a grown child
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
	kid := w.Birth(love, p)
	kid.NPC.Born -= 30 * DaysPerYear
	w.comeOfAge(kid)
	if len(w.heirs()) != 1 {
		t.Fatalf("no grown heir (age %.0f)", w.AgeOf(kid))
	}
	cottage := w.buildingNamed("Vacant Cottage")
	cottage.Owner = p
	p.Coins, p.P.Bank = 50, 200
	friend := w.ByName["Marta Hollis"]
	friend.NPC.R(kid.ID).Aff = 64
	kidID, kidName := kid.ID, kid.Name
	w.PlayerDies("old age")
	if !p.P.Dead {
		t.Fatal("didn't die")
	}
	w.ContinueAs(w.heirs()[0])
	p = w.Player
	if p.ID != kidID || p.Name != kidName || p.P.Dead {
		t.Fatal("didn't become the heir")
	}
	if cottage.Owner != p || p.P.Bank != 200 || p.Coins < 50 {
		t.Fatal("the heir didn't inherit")
	}
	if friend.NPC.R(p.ID).Aff != 64 {
		t.Fatal("the heir's own friendships were lost")
	}
	if w.ByName[kidName] != nil && w.ByName[kidName] != p {
		t.Fatal("the heir still exists as a separate villager")
	}
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if w.Player.Name != kidName || len(w.Ancestors) != 1 {
		t.Fatal("succession lost on load")
	}
	graves := 0
	for _, o := range w.Over.Objects {
		if o.Kind == OGrave && o.Name == w.Ancestors[0].Name {
			graves++
		}
	}
	if graves != 1 {
		t.Fatalf("the ancestor has %d graves", graves)
	}
	if n := 0; true {
		for _, a := range w.Actors {
			if a.Name == kidName {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("%d actors called %s after loading", n, kidName)
		}
	}
	// a new life in the same world
	w.PlayerDies("a fall")
	g.NewLifeHere("Wren", NewPlayerData())
	if g.W.Player.Name != "Wren" || g.W.buildingNamed("Vacant Cottage").Owner == g.W.Player {
		t.Fatal("a newcomer inherited the old family's house")
	}
}

// Deeds are recorded the day they're done; the family tab knows your kin.
func TestDeedsAndFamilyTree(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.checkDeeds()
	if _, ok := p.P.Deeds["married"]; ok {
		t.Fatal("a deed recorded before it was done")
	}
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
	w.Birth(love, p)
	w.checkDeeds()
	for _, id := range []string{"married", "parent"} {
		if _, ok := p.P.Deeds[id]; !ok {
			t.Fatalf("deed %q not recorded", id)
		}
	}
	rows := w.familyRows()
	if len(rows) < 3 || !strings.HasPrefix(rows[1].label, "Spouse") || !strings.HasPrefix(rows[2].label, "Child") {
		t.Fatalf("family tree wrong: %+v", rows)
	}
	jm := &JournalMenu{tab: jtDeeds}
	if len(jm.rows(g)) != len(deeds) {
		t.Fatal("deeds tab doesn't list every deed")
	}
}

// Beginnings: each way of starting a life sets it up differently, and only
// the traveller and the soldier begin with the Wardens' story.
func TestBeginnings(t *testing.T) {
	start := func(mode int) *Game {
		g := &Game{Set: DefaultSettings(), SaveDir: t.TempDir(), In: &e.Input{}, R: &Renderer{}}
		g.UI = newUI(g)
		pd := NewPlayerData()
		pd.Start = mode
		pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic}
		g.StartNew("Test", pd, 9)
		return g
	}
	trav := start(0)
	if trav.W.quest("main") == nil {
		t.Fatal("the traveller has no letter")
	}
	orphan := start(1)
	if orphan.W.quest("main") != nil || orphan.W.Player.Coins > 10 || orphan.W.ByName["Brother Aldo"].NPC.R(orphan.W.Player.ID).Aff < 50 {
		t.Fatal("the orphan's beginning is wrong")
	}
	noble := start(2)
	if noble.W.Player.Coins < 300 || noble.W.myHorse() == nil {
		t.Fatal("the noble has no gold or horse")
	}
	soldier := start(3)
	p := soldier.W.Player
	if p.P.Equip[SlotBody] != IChainShirt || p.P.Injury.Scars == 0 || soldier.W.quest("main") == nil {
		t.Fatal("the soldier's beginning is wrong")
	}
	// someone who didn't come with a letter can still ask to join
	w := orphan.W
	rhea := w.ByName["Captain Rhea Stonehart"]
	found := false
	for _, o := range orphan.talkOptions(rhea) {
		if o.label == "I want to join the Wardens" {
			o.fn()
			found = true
		}
	}
	if !found || w.questStage("main") != 1 {
		t.Fatal("couldn't ask to join the Wardens")
	}
}

// Racial powers: each people's gift works, and has a cooldown.
func TestRacialPowers(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	x, y := tileCenter(60, 46)
	w.Teleport(p, w.Over, x, y)
	try := func(r Race) {
		p.P.Race = r
		p.P.PowerCD, p.P.PowerT, p.P.Ward = 0, 0, 0
	}
	// Human: stamina back, and the cooldown holds
	try(Human)
	p.St = 0
	w.UseRacePower(p)
	if p.St != p.MaxSt {
		t.Fatal("Second Wind didn't restore stamina")
	}
	if msg := w.UseRacePower(p); !strings.Contains(msg, "isn't ready") {
		t.Fatal("no cooldown")
	}
	// Stoneborn: hits hurt less
	try(Stoneborn)
	wolf := w.SpawnWolf(w.Over, x+40, y, false, false, false)
	p.HP = 100
	p.Iframe = 0
	w.Damage(wolf, p, 20, 1, 0, 0, false)
	plain := 100 - p.HP
	p.HP = 100
	p.Iframe = 0
	w.UseRacePower(p)
	w.Damage(wolf, p, 20, 1, 0, 0, false)
	if 100-p.HP >= plain {
		t.Fatal("Stone Skin didn't reduce damage")
	}
	// Lumen: the ward soaks a blow
	try(Lumen)
	w.UseRacePower(p)
	p.HP = 100
	p.Iframe = 0
	w.Damage(wolf, p, 20, 1, 0, 0, false)
	if p.HP < 100 {
		t.Fatal("the Radiant Ward didn't absorb")
	}
	// Duskborn: hits heal
	try(Duskborn)
	w.UseRacePower(p)
	p.HP = 50
	w.racePowerOnHit(p, 20)
	if p.HP <= 50 {
		t.Fatal("Night Hunger didn't heal")
	}
	// Wyrmblood: beasts flee
	try(Wyrmblood)
	wolf.Mon.State = MChase
	w.UseRacePower(p)
	if wolf.Mon.State != MFlee {
		t.Fatal("the roar didn't scatter the wolf")
	}
	// Giant: thrown back and hurt
	try(Giant)
	wolf.X, wolf.Y, wolf.Iframe = x+30, y, 0
	hp := wolf.HP
	w.UseRacePower(p)
	if wolf.HP >= hp {
		t.Fatal("Earthshaker didn't hit")
	}
	// Hollowborn: a step forward through anything
	try(Hollowborn)
	p.Dir = DirRight
	px := p.X
	w.UseRacePower(p)
	if p.X <= px {
		t.Fatal("Hollow Step didn't move you")
	}
	// Faelorn: mends over time
	try(Faelorn)
	p.HP = 40
	w.UseRacePower(p)
	for i := 0; i < 60; i++ {
		w.updateRacePower(p, tick)
	}
	if p.HP <= 40 {
		t.Fatal("Verdant Mend didn't heal")
	}
	// Cinderkin: stronger, then spent
	try(Cinderkin)
	w.UseRacePower(p)
	if p.P.racePowerDamageDealt() <= 1 {
		t.Fatal("Infernal Form isn't stronger")
	}
	p.St = p.MaxSt
	for i := 0; i < 60*13; i++ {
		w.updateRacePower(p, tick)
	}
	if p.St != 0 {
		t.Fatal("Infernal Form didn't leave you spent")
	}
	// Sylph: on the wing
	try(Sylph)
	w.UseRacePower(p)
	if !p.P.flying() {
		t.Fatal("Take Wing didn't fly")
	}
}

// Warmth: a winter night outside chills you; a fire and a roof warm you;
// a cloak helps. Rare events happen and are remembered.
func TestWarmthAndRareEvents(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	w.Survival = 2
	w.DayOffset = 3 * DaysPerSeason // winter
	w.Clock = 23 * 60
	x, y := tileCenter(60, 52)
	w.Teleport(p, w.Over, x, y)
	p.P.Equip[SlotCloak] = INone
	p.P.Needs.Warmth = 100
	for i := 0; i < 60; i++ {
		w.updateWarmth(p, 2)
	}
	cold := p.P.Needs.Warmth
	if cold >= 100 {
		t.Fatal("a winter night outside didn't chill you")
	}
	p.P.Needs.Warmth = 100
	p.Inv.Add(ITravelCloak, 1)
	w.Equip(p, ITravelCloak)
	for i := 0; i < 60; i++ {
		w.updateWarmth(p, 2)
	}
	if p.P.Needs.Warmth <= cold {
		t.Fatal("a cloak made no difference")
	}
	p.P.Needs.Warmth = 20
	kettle := w.buildingNamed("The Gilded Kettle")
	kx, ky := kettle.Center()
	w.Teleport(p, kettle.Map, kx, ky)
	for i := 0; i < 60; i++ {
		w.updateWarmth(p, 2)
	}
	if p.P.Needs.Warmth <= 20 {
		t.Fatal("indoors didn't warm you")
	}
	// a dragon overhead: remembered by everyone
	w.RareEvent = &Rare{Kind: "dragon", At: w.Clock}
	w.updateRare(tick)
	found := false
	for _, h := range w.History {
		if strings.Contains(h.Text, "dragon") && !h.Ancient {
			found = true
		}
	}
	if !found {
		t.Fatal("the dragon wasn't chronicled")
	}
	// a red moon: chronicled, the night goes rusty, nothing comes down
	objs := len(w.Over.Objects)
	w.Clock = float64(int(w.Clock/1440))*1440 + 23*60
	w.Weather.Cloud, w.Weather.Rain = 0, 0
	w.RareEvent = &Rare{Kind: "redmoon", At: w.Clock}
	w.updateRare(tick)
	seen := false
	for _, h := range w.History {
		seen = seen || strings.Contains(h.Text, "copper-red")
	}
	if !seen || len(w.Over.Objects) != objs || !w.redMoon() {
		t.Fatal("the red moon wasn't chronicled, or something landed")
	}
	w.Player.Map = w.Over
	w.Player.X, w.Player.Y = openSpot(t, w)
	if sky := w.SkyView(w.Player); !strings.Contains(sky, "copper") {
		t.Fatalf("the sky doesn't show the red moon: %q", sky)
	}
	w.Clock += 80
	w.updateRare(tick)
	if w.redMoon() {
		t.Fatal("the red moon never passed")
	}
}

// Prison life: the cells offer choices; escaping makes you wanted again.
func TestPrisonChoicesAndEscape(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Jail(nil)
	if w.Crime.Jailed <= 0 {
		t.Fatal("not jailed")
	}
	g.Update()
	if !g.UI.TopIs("prison") {
		t.Fatal("the cells offer no choices")
	}
	m := g.UI.top().(*PrisonMenu)
	opts := strings.Join(m.options(g), "|")
	for _, want := range []string{"Sit out", "Work it off", "Try the lock"} {
		if !strings.Contains(opts, want) {
			t.Fatalf("no %q in the cells: %s", want, opts)
		}
	}
	// working it off halves the time
	jail := w.Crime.Jailed
	m.l.sel = 1
	g.In = &e.Input{}
	g.In.SetAction(e.AConfirm, true)
	m.Update(g)
	g.In.EndTick()
	if g.skipTo == 0 || g.skipTo-w.Clock > jail/2+1 {
		t.Fatal("work didn't shorten the sentence")
	}
	// an escape is a new crime
	g.skipTo = 0
	w.Jail(nil)
	w.Escape("picked the lock")
	if w.Crime.Jailed != 0 || w.Crime.Level < 2 || !w.Crime.Pursuing || w.BuildingAt(p.Map, p.X, p.Y) != nil {
		t.Fatal("escape didn't free you and make you wanted")
	}
}

// The barrows: vaults under the ruin, reachable by stairs, with beasts,
// treasure and dig sites; finds can go to the Archive.
func TestBarrowsDigAndDonate(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	b := w.Maps["barrows"]
	if b == nil {
		t.Fatal("no vaults under the ruin")
	}
	linked := false
	for _, pt := range w.Over.Portals {
		if pt.To == b {
			linked = true
		}
	}
	if !linked {
		t.Fatal("no way down to the vaults")
	}
	w.Clock += 1440
	w.newDay()
	beasts, guard := 0, false
	for _, a := range w.Actors {
		if a.Map == b && a.Mon != nil {
			beasts++
			if a.Name == "Vault-warden" {
				guard = true
			}
		}
	}
	if beasts < 3 || !guard {
		t.Fatalf("the vaults are empty (%d beasts, guard %v)", beasts, guard)
	}
	var site *Object
	for _, o := range b.Objects {
		if o.Kind == ODig {
			site = o
			break
		}
	}
	if site == nil {
		t.Fatal("no dig sites")
	}
	p.P.Weapon = ISword
	if msg := w.dig(p, site); site.Stage != 0 || !strings.Contains(msg, "pick") {
		t.Fatalf("dug without a pick: %q", msg)
	}
	p.Inv.Add(IPickaxe, 1)
	p.P.Weapon = IPickaxe
	before := 0
	for _, t := range artifactTable {
		before += p.Inv.Count(t.id)
	}
	w.dig(p, site)
	after := 0
	for _, t := range artifactTable {
		after += p.Inv.Count(t.id)
	}
	if after != before+1 || site.Stage != 1 {
		t.Fatal("digging found nothing")
	}
	if msg := w.dig(p, site); !strings.Contains(msg, "already") {
		t.Fatal("dug the same site twice")
	}
	p.Inv.Add(IDominionCoin, 2)
	mira := w.ByName["Mira Venn"]
	lore := len(p.P.Lore)
	w.DonateFinds(mira)
	if p.Inv.Count(IDominionCoin) != 0 || len(p.P.Lore) <= lore || p.P.Donated < 2 {
		t.Fatal("the Archive didn't take the finds")
	}
	// a dug site stays dug after a save
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	for _, o := range g.W.Maps["barrows"].Objects {
		if o.Kind == ODig && o.TX == site.TX && o.TY == site.TY && o.Stage != 1 {
			t.Fatal("the dug site was refilled on load")
		}
	}
}

// Map pins: placed, written on, followed, removed, and kept in saves.
func TestMapMarkers(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	pd := w.Player.P
	i := pd.AddMark("over", 40, 30, "Fox den")
	if i != 0 || pd.MarkNear("over", 41, 31, 2) != 0 || pd.MarkNear("over", 50, 30, 2) != -1 {
		t.Fatal("pins aren't where they were put")
	}
	if pd.MarkNear("mine", 40, 30, 2) != -1 {
		t.Fatal("a valley pin showed up in the mine")
	}
	pd.AddMark("over", 10, 10, "")
	pd.FollowMark(1)
	if !pd.Marks[1].Follow || pd.Marks[0].Follow {
		t.Fatal("following a pin")
	}
	pd.FollowMark(0)
	if !pd.Marks[0].Follow || pd.Marks[1].Follow {
		t.Fatal("only one pin can be followed")
	}
	// the map menu: typing writes the note and doesn't leak into the game
	mm := &MapMenu{}
	g.UI.open(mm)
	mm.Update(g)
	mm.editing = 1
	g.In.Text = append(g.In.Text, []rune("Old well\n")...)
	mm.Update(g)
	if pd.Marks[1].Note != "Old well" || mm.editing != -1 {
		t.Fatalf("note written as %q", pd.Marks[1].Note)
	}
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	pd = g.W.Player.P
	if len(pd.Marks) != 2 || pd.Marks[0].Note != "Fox den" || !pd.Marks[0].Follow {
		t.Fatal("pins lost in the save")
	}
	pd.RemoveMark(0)
	if len(pd.Marks) != 1 || pd.Marks[0].Note != "Old well" {
		t.Fatal("removing a pin")
	}
	for k := 0; k < maxMarks+5; k++ {
		pd.AddMark("over", k, 5, "")
	}
	if len(pd.Marks) != maxMarks {
		t.Fatal("pins without limit")
	}
}

// Population setting: Bustling fills the valley with settlers; Quiet lets
// newcomers drift away (alive, elsewhere, and remembered).
func TestPopulationSetting(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	count := func() int {
		n := 0
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed {
				n++
			}
		}
		return n
	}
	start := count()
	w.Density = densityFor(1)
	for i := 0; i < 120; i++ {
		w.Clock += 1440
		w.lifeDay()
	}
	busy := count()
	if busy < start+3 {
		t.Fatalf("bustling valley didn't grow: %d -> %d", start, busy)
	}
	// settlers stop coming once the valley is full
	var alive []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed {
			alive = append(alive, a)
		}
	}
	for len(alive) < w.popTarget() {
		alive = append(alive, alive[0])
	}
	before := len(w.Actors)
	for i := 0; i < 100; i++ {
		w.migration(alive)
	}
	if len(w.Actors) != before {
		t.Fatal("settlers kept coming into a full valley")
	}
	// now quiet: some of the newcomers move on
	w.Density = densityFor(2)
	w.Player.X, w.Player.Y = 2*TS, 2*TS // out of the way
	for i := 0; i < 200; i++ {
		w.Clock += 1440
		w.lifeDay()
	}
	var gone *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Away != "" {
			gone = a
			if !a.Removed || a.NPC.Dead {
				t.Fatal("someone who moved away is still here, or died")
			}
			if !a.NPC.Extra {
				t.Fatal("one of the founding villagers left")
			}
		}
	}
	if gone == nil {
		t.Fatalf("nobody moved away in a quiet valley (%d -> %d)", busy, count())
	}
	marta := w.ByName["Marta Brightwell"]
	if marta == nil {
		for _, a := range w.Actors {
			if a.NPC != nil && !a.Removed && !a.NPC.Dead {
				marta = a
				break
			}
		}
	}
	if s := w.whereIs(marta, gone); !strings.Contains(s, "moved to") {
		t.Fatalf("asked where they went: %q", s)
	}
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	for _, a := range g.W.Actors {
		if a.NPC != nil && a.Name == gone.Name && (!a.Removed || a.NPC.Away == "") {
			t.Fatal("they came back after a load")
		}
	}
	if g.W.startPop != w.startPop {
		t.Fatal("the valley forgot its size")
	}
}

// Large text doubles the reading surfaces and reflows books.
func TestLargeText(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	bigText = true
	defer func() { bigText = false }()
	if tsc() != 2 {
		t.Fatal("large text off")
	}
	var b *Book
	for _, bk := range w.Books() {
		if len(bk.Pages) > 1 && len(bk.Pages[0]) > 600 {
			b = bk
			break
		}
	}
	if b == nil {
		t.Fatal("no long book to read")
	}
	m := &LibraryMenu{book: b}
	if m.spreads() < 2 {
		t.Fatal("a full page fits one large-text spread?")
	}
	ls, per := bigLines(b.Pages[0])
	for _, l := range ls {
		if e.TextWidth(l)*2 > bookPW()-20 {
			t.Fatalf("large line too wide for the page: %q", l)
		}
	}
	if per < 8 {
		t.Fatal("too few lines a side")
	}
	// reading every spread of every page finishes the book
	g.UI.open(m)
	for i := 0; i < 200 && !w.Player.P.ReadTitles[b.Title]; i++ {
		g.In.SetAction(e.ARight, true)
		m.Update(g)
		g.In.EndTick()
		g.In.SetAction(e.ARight, false)
		g.In.EndTick()
	}
	if !w.Player.P.ReadTitles[b.Title] {
		t.Fatal("couldn't read to the end in large text")
	}
}

// Guilds and parties: letters by caravan, admission rules, dues and ranks,
// real benefits, riding out with a party, and the realm going on regardless.
func TestGuildsAndParties(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	pd := p.P
	r := w.Realm
	// a known merchants' company
	var merch *Guild
	for _, gd := range w.KnownGuilds() {
		if gd.Kind == "merchants" {
			merch = gd
		}
	}
	if merch == nil {
		merch = &Guild{Name: "the Test Company", Kind: "merchants", Seat: r.Settlements[0].Name, Members: 20, Founded: StartYear - 5}
		r.Settlements[0].Known = true
		r.Guilds = append(r.Guilds, merch)
	}
	p.Coins = 10
	pd.Bank = 0
	msg := w.WriteLetter(merch.Name, false)
	if len(pd.Letters) != 1 || p.Coins != 8 || !strings.Contains(msg, "caravan") {
		t.Fatalf("letter not sent: %q", msg)
	}
	if w.WriteLetter(merch.Name, false) == msg {
		t.Fatal("wrote twice to the same guild")
	}
	advance := func(days int) {
		for i := 0; i < days; i++ {
			w.Clock += 1440
			w.newDay()
		}
	}
	advance(pd.Letters[0].Arrive - w.dayIndex())
	if pd.Guild != nil || len(pd.Letters) != 0 {
		t.Fatal("a poor applicant got into the merchants")
	}
	// with means, admitted; first dues paid
	p.Coins = 300
	w.WriteLetter(merch.Name, false)
	advance(pd.Letters[0].Arrive - w.dayIndex())
	if pd.Guild == nil || pd.Guild.Name != merch.Name || p.Coins != 300-2-guildDues["merchants"] {
		t.Fatalf("not admitted (coins %d)", p.Coins)
	}
	// the benefit is real: better prices
	store := w.BuildingByKind(BStore)
	with := w.PlayerPrice(store, nil, IPotion, true)
	keeper := w.ByName["Oswin Pell"]
	if keeper == nil {
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Work == store {
				keeper = a
			}
		}
	}
	withK := w.PlayerPrice(store, keeper, IPotion, true)
	saved := pd.Guild
	pd.Guild = nil
	withoutK := w.PlayerPrice(store, keeper, IPotion, true)
	pd.Guild = saved
	_ = with
	if withK >= withoutK {
		t.Fatalf("merchants pay the same: %d vs %d", withK, withoutK)
	}
	// dues each season; ranks rise
	for s := 0; s < 4; s++ {
		advance(DaysPerYear / 4)
		p.Coins = 500
	}
	if pd.Guild == nil || pd.Guild.Paid < 4 || pd.Guild.Rank() < 2 {
		t.Fatalf("dues and rank: %+v", pd.Guild)
	}
	// can't pay: struck off
	p.Coins, pd.Bank = 0, 0
	advance(DaysPerYear / 4)
	if pd.Guild != nil {
		t.Fatal("kept membership without paying dues")
	}
	// a party: apply, join, ride out
	pt := &Party{Name: "the Test Lanterns", Home: r.Settlements[0].Name, Power: 30, Members: []string{"Ada", "Bo", "Cy"}}
	w.giveJob(pt, w.Rng)
	pt.Diff = 1 // whatever job they drew, they survive it while your letter travels
	r.Parties = append(r.Parties, pt)
	w.realmNews(w.dayIndex()-20, r.Settlements[0], 0.9, HGeneral, "A new adventuring party, the Test Lanterns, set out.")
	w.deliverNews(w.dayIndex(), true)
	found := false
	for _, k := range w.KnownParties() {
		found = found || k == pt
	}
	if !found {
		t.Fatal("the party's news arrived but nobody knows of them")
	}
	p.Coins = 50
	w.WriteLetter(pt.Name, true)
	pd.Fame = map[string]float64{"Thistledown": 40}
	advance(pd.Letters[0].Arrive - w.dayIndex())
	if pd.Party != pt.Name {
		t.Fatalf("not taken into the party (gone %v, letters %d, power %.0f vs %.0f)", pt.Gone, len(pd.Letters), w.partyPower(), pt.Power)
	}
	inParty := false
	for _, m := range pt.Members {
		inParty = inParty || m == p.Name
	}
	if !inParty {
		t.Fatal("the party's roll doesn't list you")
	}
	coins := p.Coins
	pt.Power, pt.Diff = 1e6, 1 // a sure thing (at 500 to 1 a ride still fails one time in 500), whatever job the dice gave them
	out, days := w.RideOut(pt)
	if days < 2 || p.Coins <= coins || !strings.Contains(out, "share") {
		t.Fatalf("the ride: %q (%d days, %d -> %d gold)", out, days, coins, p.Coins)
	}
	// left at home while the party fails: you're never among the dead
	pt.Power, pt.Diff, pt.Days = 0.0001, 1000, 1
	for i := 0; i < 5 && !pt.Gone; i++ {
		pt.Days = 1
		w.partyDay(w.dayIndex(), w.Rng)
	}
	for _, m := range pt.Members {
		if m != p.Name && pt.Gone {
			continue
		}
	}
	stillListed := false
	for _, m := range pt.Members {
		stillListed = stillListed || m == p.Name
	}
	if !stillListed && !pt.Gone {
		t.Fatal("you died in a fight you weren't at")
	}
	for _, n := range r.News {
		if strings.Contains(n.Text, "without") && strings.Contains(n.Text, p.Name) && !strings.Contains(n.Text, "of Thistledown") {
			t.Fatalf("you were listed among the dead: %q", n.Text)
		}
	}
	// persistence
	pd.Guild = &Membership{Name: merch.Name, Kind: "merchants", Seat: merch.Seat, Paid: 3, Season: w.Year()*4 + w.Season()}
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	if g.W.Player.P.Guild == nil || g.W.Player.P.Guild.Paid != 3 {
		t.Fatal("guild membership lost in the save")
	}
}

// Seasonal festivals: announced the day before, the square dressed, a
// contest the player can win or lose, somebody wins regardless, and gifts at
// Longnight.
func TestSeasonalFestivals(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	toDay := func(season, sday int) {
		for !(w.Season() == season && w.SeasonDay() == sday) {
			w.Clock += 1440
			w.newDay()
		}
	}
	at := func(h float64) {
		w.Clock = math.Floor(w.Clock/1440)*1440 + h*60
		w.updateWorldRhythm(0)
	}
	// spring: the notice goes up the day before
	toDay(0, festivalDay-1)
	if w.Season() != 0 {
		toDay(0, festivalDay-1)
	}
	posted := false
	for _, n := range w.Notices {
		posted = posted || strings.Contains(n, "Blossom Fair")
	}
	if !posted {
		t.Fatal("no notice for tomorrow's festival")
	}
	w.Clock += 1440
	w.newDay()
	w.Weather.Rain = 0
	at(10)
	if !w.Festival || w.FestivalName() != "the Blossom Fair" || len(w.festObjs) == 0 {
		t.Fatalf("the fair didn't start (festival %v, %d decorations)", w.Festival, len(w.festObjs))
	}
	judge := w.festJudge()
	if msg := w.EnterContest(judge); !strings.Contains(msg, "flowers") {
		t.Fatalf("entered without flowers: %q", msg)
	}
	p.Inv.Add(IFlowers, 8)
	coins := p.Coins
	msg := w.EnterContest(judge)
	if p.Inv.Count(IFlowers) != 0 || !w.contestEntered() {
		t.Fatalf("crown not entered: %q", msg)
	}
	if strings.Contains(msg, "prize") != (p.Coins > coins) {
		t.Fatal("the result and the prize disagree")
	}
	if again := w.EnterContest(judge); !strings.Contains(again, "turn") {
		t.Fatal("entered twice")
	}
	recorded := false
	for _, h := range w.History {
		recorded = recorded || strings.Contains(h.Text, "flower-crown contest")
	}
	if !recorded {
		t.Fatal("nobody remembers who won the crown")
	}
	at(22)
	if w.Festival || len(w.festObjs) != 0 {
		t.Fatal("the fair didn't end, or the decorations stayed up")
	}
	// summer: the footrace
	toDay(1, festivalDay)
	w.Weather.Rain = 0
	at(11)
	sx, sy, cx, cy := w.raceRoute()
	w.Teleport(p, w.Over, sx, sy)
	w.EnterContest(w.festJudge())
	if w.Race == nil || w.Race.Best <= 0 {
		t.Fatal("the race didn't start")
	}
	best := w.Race.Best
	// a runner who teleports to the post and back beats any time
	w.Race.T = best * 0.2
	w.Teleport(p, w.Over, cx, cy)
	w.updateRace(1.0 / 60)
	if !w.Race.Turned {
		t.Fatal("touching the chapel door didn't count")
	}
	coins = p.Coins
	judge = w.festJudge()
	jc := judge.Coins
	w.Teleport(p, w.Over, sx, sy)
	w.updateRace(1.0 / 60)
	if w.Race != nil || p.Coins <= coins || p.Coins-coins != jc-judge.Coins || p.P.FestWins < 1 {
		t.Fatal("a fast race wasn't won")
	}
	// autumn: nobody enters, someone still wins
	toDay(2, festivalDay)
	w.Weather.Rain = 0
	at(10)
	at(21.5)
	won := false
	for _, h := range w.History {
		won = won || strings.Contains(h.Text, "supper contest")
	}
	if !won {
		t.Fatal("the supper contest went unjudged")
	}
	// winter: Longnight gifts from friends, once each
	toDay(3, festivalDay)
	at(12)
	if !w.Festival {
		t.Fatal("no Longnight")
	}
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && !a.NPC.Dead && a.Map == w.Over && !a.Sleeping {
			friend = a
			break
		}
	}
	friend.NPC.R(p.ID).Aff = 60
	w.Teleport(p, friend.Map, friend.X+10, friend.Y)
	before := len(p.Inv.Items)
	total := 0
	for _, c := range p.Inv.Items {
		total += c
	}
	w.longnightGifts()
	after := 0
	for _, c := range p.Inv.Items {
		after += c
	}
	if after <= total {
		t.Fatalf("no Longnight gift (%d kinds before)", before)
	}
	w.longnightGifts()
	again := 0
	for _, c := range p.Inv.Items {
		again += c
	}
	if again != after {
		t.Fatal("the same friend gave twice")
	}
}

// Every item needs a definition and an icon, wherever it was defined.
func TestEveryItemHasAnIcon(t *testing.T) {
	for id := ItemID(1); id < NumItems; id++ {
		if Items[id] == nil {
			t.Errorf("item %d has no definition", id)
			continue
		}
		if Items[id].Icon == nil {
			t.Errorf("%s has no icon", Items[id].Name)
			continue
		}
		n := 0
		for _, c := range Items[id].Icon.Pix {
			if c>>24 != 0 {
				n++
			}
		}
		if n < 12 {
			t.Errorf("%s's icon is blank (%d pixels)", Items[id].Name, n)
		}
	}
}
