package game

import (
	"strings"
	"testing"
)

func atStove(t *testing.T, w *World, a *Actor) {
	t.Helper()
	st := w.objIn(w.BuildingByKind(BTavern), OStove)
	if st == nil {
		t.Fatal("no stove at the Kettle")
	}
	w.Teleport(a, st.Map, st.X, st.Y+TS)
}

func roleNPC(w *World, r Role) *Actor {
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == r && !a.NPC.Dead && !a.Removed {
			return a
		}
	}
	return nil
}

// LIFE §124–125, §128: a dish of your own, worked out at the stove over
// sessions, built from what really feeds you, with its whole record; it
// cooks at the stove after; names out of time are refused.
func TestInventADish(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.P.GrowSkill("cooking", 60)
	for p.P.Skill("cooking") < 45 {
		p.P.GrowSkill("cooking", 20)
	}
	atStove(t, w, p)
	p.Inv.Add(ICarrot, 6)
	p.Inv.Add(IMushroom, 6)
	p.Inv.Add(IRamsons, 3)
	spec := IdeaSpec{Kind: "dish", Base: IStew, In: map[ItemID]int{ICarrot: 2, IMushroom: 2, IRamsons: 1}}
	for _, bad := range []string{"Steam Engine Stew", "Electric Pottage", "X"} {
		spec.Name = bad
		if v, why := w.StartIdea(p, spec); v != nil || why == "" {
			t.Fatalf("%q was accepted", bad)
		}
	}
	bad := spec
	bad.Name, bad.In = "Iron Stew", map[ItemID]int{IIronIngot: 1, ICarrot: 1}
	if v, _ := w.StartIdea(p, bad); v != nil {
		t.Fatal("iron went into a stew")
	}
	spec.Name = "Hollow Pottage"
	v, why := w.StartIdea(p, spec)
	if v == nil {
		t.Fatal(why)
	}
	for i := 0; i < 6 && !v.Done; i++ {
		w.WorkOn(p, v)
	}
	if !v.Done || v.Slot == 0 || p.Inv.Count(v.Slot) == 0 {
		t.Fatalf("not finished: %+v", v)
	}
	it := Items[v.Slot]
	if it.Name != "Hollow Pottage" || it.Food < 15 || it.Food > 80 || baseItem(v.Slot) != IStew {
		t.Fatalf("the dish: %+v", it)
	}
	if v.By != p.ID || v.Place == "" || v.Needs == "" || len(v.History) < 2 || len(v.Learned) != 1 || v.Learned[0].How != "made it" {
		t.Fatalf("the record: %+v", v.Authorship)
	}
	if !hasStr(v.Places, w.homeName()) {
		t.Fatal("not known at home")
	}
	// it's a recipe at the stove now, for you
	rs := w.inventedRecipes(StStove)
	if len(rs) != 1 || rs[0].Out != v.Slot || !w.knowsRecipe(v.Slot) {
		t.Fatal("no recipe at the stove")
	}
	n0 := p.Inv.Count(v.Slot)
	if !rs[0].TakeMaterials(p) {
		t.Fatal("couldn't take the makings")
	}
	w.FinishCraft(p, rs[0], 2)
	if p.Inv.Count(v.Slot) <= n0 {
		t.Fatal("the stove made none")
	}
	// bettering it later is recorded
	for p.P.Skill("cooking") < 75 {
		p.P.GrowSkill("cooking", 20)
	}
	if msg := w.Refine(p, v, "quality"); len(v.Mods) != 1 {
		t.Fatalf("refine: %q", msg)
	}
}

// LIFE §124: garments, furniture, tools and plans of your own exist, are
// used, and come back whole from a save.
func TestInventionsSaveAndUse(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	for _, s := range []string{"weaving", "woodcraft", "smithing"} {
		for p.P.Skill(s) < 55 {
			p.P.GrowSkill(s, 20)
		}
	}
	make1 := func(s IdeaSpec) *Invention {
		v, why := w.StartIdea(p, s)
		if v == nil {
			t.Fatalf("%s: %s", s.Name, why)
		}
		for id, n := range v.In {
			p.Inv.Add(id, n)
		}
		for i := 0; i < 6 && !v.Done; i++ {
			// at the right station
			switch v.Station {
			case StBench:
				o := w.objIn(w.BuildingByKind(BForge), OWorkbench)
				if o == nil {
					for _, x := range w.Over.Objects {
						if x.Kind == OWorkbench {
							o = x
						}
					}
				}
				w.Teleport(p, o.Map, o.X, o.Y+TS)
			case StAnvil:
				o := w.objIn(w.BuildingByKind(BForge), OAnvil)
				w.Teleport(p, o.Map, o.X, o.Y+TS)
			}
			if msg := w.WorkOn(p, v); strings.HasPrefix(msg, "You'd") {
				t.Fatalf("%s: %s", v.Name, msg)
			}
		}
		if !v.Done {
			t.Fatalf("%s never finished", v.Name)
		}
		return v
	}
	cloak := make1(IdeaSpec{Kind: "garment", Name: "Wren Cloak", Base: IWoolCloak, C1: 0x3a5a8a})
	chair := make1(IdeaSpec{Kind: "furniture", Name: "Ladder Chair", Base: IChairKit, C1: 0x4a2e1c})
	axe := make1(IdeaSpec{Kind: "tool", Name: "Feller's Friend", Base: IAxe, Mod: "light"})
	for p.P.Skill("woodcraft") < 55 {
		p.P.GrowSkill("woodcraft", 20)
	}
	plan, why := w.StartIdea(p, IdeaSpec{Kind: "plan", Name: "Long Cottage", Plan: "cottage", Mod: "wide", C1: 0xe8e0d0})
	if plan == nil {
		t.Fatal(why)
	}
	for i := 0; i < 6 && !plan.Done; i++ {
		w.WorkOn(p, plan)
	}
	// they work
	w.Equip(p, cloak.Slot)
	l := p.Sheet.Look
	Items[cloak.Slot].Look(&l)
	if l.CapeC != 0x3a5a8a || !l.Cape || p.P.woolWarmth() < 0.8 {
		t.Fatalf("the cloak: cape %x, warmth %.1f", l.CapeC, p.P.woolWarmth())
	}
	if wp := Items[axe.Slot].Weapon; wp == nil || wp.Held != HAxe || wp.Speed <= Items[IAxe].Weapon.Speed {
		t.Fatal("the axe isn't a lighter axe")
	}
	d := prefabByKey(fmtKey(plan.ID))
	if d == nil || d.W != prefabByKey("cottage").W+1 || d.Needs[IWood] <= prefabByKey("cottage").Needs[IWood] || !w.knowsPlan(d) {
		t.Fatal("the plan isn't a wider cottage")
	}
	// furniture set down in a home is the design, named
	o := w.makeFurniture(w.Over, chair.Slot, 40, 40, DirDown)
	if o.Name != "Ladder Chair" || o.Kit != chair.Slot || len(o.Spots) == 0 {
		t.Fatalf("the chair: %q", o.Name)
	}
	w.RemoveObject(o)
	// save and load: everything comes back as it was
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w2 := g.W
	p2 := w2.Player
	for _, v := range []*Invention{cloak, chair, axe} {
		v2 := w2.inventionByID(v.ID)
		if v2 == nil || Items[v.Slot] == nil || p2.Inv.Count(v.Slot) == 0 || !strings.HasPrefix(Items[v.Slot].Name, v.Name) {
			t.Fatalf("%s didn't come back", v.Name)
		}
	}
	if prefabByKey(fmtKey(plan.ID)) == nil {
		t.Fatal("the plan didn't come back")
	}
	// a fresh world has none of them
	w3 := newTestWorld(t)
	if Items[cloak.Slot] != nil || prefabByKey(fmtKey(plan.ID)) != nil || len(w3.Inventions) != 0 {
		t.Fatal("one world's inventions leaked into another")
	}
}

func fmtKey(id int) string { return "inv:" + itoa(id) }

// LIFE §126–127: knowledge spreads by teachers, books, apprentices,
// demonstrations, trade and travel; it becomes part of a place; places
// make their own versions, and the ancestry is kept.
func TestSharingInventions(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	for p.P.Skill("cooking") < 45 {
		p.P.GrowSkill("cooking", 20)
	}
	oven := w.objIn(w.BuildingByKind(BBakery), OOven)
	w.Teleport(p, oven.Map, oven.X, oven.Y+TS)
	p.Inv.Add(IFlour, 4)
	p.Inv.Add(IHoney, 4)
	p.Inv.Add(IHazelnuts, 4)
	v, _ := w.StartIdea(p, IdeaSpec{Kind: "bake", Name: "Honey Twist", Base: IHazelCake, In: map[ItemID]int{IFlour: 1, IHoney: 1, IHazelnuts: 1}})
	for i := 0; i < 6 && !v.Done; i++ {
		w.WorkOn(p, v)
	}
	// a teacher: you teach the cook
	cook := roleNPC(w, RoleCook)
	cook.NPC.R(p.ID).Aff = 40
	if msg := w.TeachCreation(p, cook, v); !hasIt(v, cook) {
		t.Fatal(msg)
	}
	// a book: written in your journal, read by someone else
	p.Inv.Add(IJournal, 1)
	if msg := w.WriteCreation(p, v); !v.Written {
		t.Fatal(msg)
	}
	j := w.ownJournal(p)
	reader := villager(w, cook)
	got := w.learnFromJournal(reader, j)
	if len(got) != 1 || !hasIt(v, reader) || !strings.Contains(v.Learned[len(v.Learned)-1].How, "journal") {
		t.Fatal("no one learnt it from the journal")
	}
	// apprentices and family, day by day
	var kin *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a != cook && !isChild(a) && a.NPC.Role != RoleWarden && !hasIt(v, a) && a.Kind == KNPC {
			kin = a
			break
		}
	}
	r := kin.NPC.R(cook.ID)
	r.Kin, r.Aff = "mentor", 60
	for d := 0; d < 120 && !hasIt(v, kin); d++ {
		w.DayOffset++
		w.inventionsDay()
	}
	if !hasIt(v, kin) {
		t.Fatal("an apprentice never picked it up")
	}
	// a demonstration in the square
	x, y := w.demoSpot()
	w.Teleport(p, w.Over, x, y)
	p.Inv.Add(v.Slot, 1)
	n := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && !hasIt(v, a) && a.NPC.Role != RoleWarden && n < 4 {
			w.Teleport(a, w.Over, x+float64(n)*12, y+20)
			a.Sleeping = false
			n++
		}
	}
	if msg := w.Demonstrate(p, v); !strings.Contains(msg, "have it now") && !strings.Contains(msg, "has it now") {
		t.Fatalf("demonstration: %q", msg)
	}
	// enough people: part of how folk live
	for _, a := range w.Actors {
		if len(v.Known) >= 8 {
			break
		}
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) {
			w.learnt(&v.Authorship, a, "test")
		}
	}
	w.checkSignificant(v)
	if !v.Significant {
		t.Fatal("eight people know it and it's not part of the village")
	}
	// trade carries it down the roads
	links := w.services()
	if len(links) == 0 {
		t.Skip("no passages in this realm")
	}
	for d := 0; d < 400 && len(v.Places) < 2; d++ {
		w.DayOffset++
		w.tradeSpread()
	}
	if len(v.Places) < 2 {
		t.Fatal("trade never carried it anywhere")
	}
	far := ""
	for _, s := range w.Realm.Settlements {
		if !s.Home && s.Kind != "hamlet" && !s.Abandoned {
			far = s.Name
			break
		}
	}
	w.notePlace(&v.Authorship, far)
	v.PlaceDay[len(v.PlaceDay)-1] = w.dayIndex() - DaysPerYear
	// travel: someone moving away takes it with them
	mover := villager(w, cook, reader, kin)
	w.learnt(&v.Authorship, mover, "test")
	var dest string
	for _, s := range w.Realm.Settlements {
		if !hasStr(v.Places, s.Name) && !s.Home {
			dest = s.Name
			break
		}
	}
	w.MoveAway(mover, dest)
	if !hasStr(v.Places, dest) {
		t.Fatal("someone moved away and it didn't go with them")
	}
	// a season on, the far place makes its own; its ancestry is kept
	for d := 0; d < 20*DaysPerYear && w.variantOf(v.Name, far) == nil; d++ {
		w.DayOffset++
		w.regionalVariants()
	}
	vc := w.variantOf(v.Name, far)
	if vc == nil {
		t.Fatal("no regional version after twenty years")
	}
	vv := vc.(*Invention)
	lin := w.lineage(vv)
	if vv.Parent != v.Name || vv.Place != far || vv.Region != w.Realm.S(far).Kingdom || len(lin) != 1 || !strings.HasPrefix(lin[0], "Honey Twist") {
		t.Fatalf("the variant: %+v %v", vv.Authorship, lin)
	}
	// it comes back up the road with the caravan, and the caravan master
	// will teach it
	w.notePlace(&vv.Authorship, w.homeName())
	cv := w.Caravan
	if cv != nil {
		cv.Removed = false
		w.caravanBrings()
		if !hasIt(vv, cv) {
			t.Fatal("the caravan didn't bring it")
		}
		for p.P.Skill("cooking") < 45 {
			p.P.GrowSkill("cooking", 20)
		}
		cv.NPC.R(p.ID).Aff = 40
		if msg := w.LearnCreation(cv, p, vv); !hasIt(vv, p) {
			t.Fatal(msg)
		}
		w.complete(vv, p) // (as it would be, learnt here: it gets its slot)
		if vv.Slot == 0 || Items[vv.Slot] == nil {
			t.Fatal("the version learnt here makes nothing")
		}
	}
}

// LIFE §124: songs are notes the game plays; board games are rules the
// game plays out; both spread by being played.
func TestSongsAndBoardGames(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.Inv.Add(ILute, 1)
	p.P.GrowSkill("music", 10)
	sg := &SongDef{Mode: 3, Tempo: 2, Shape: 2, Len: 12}
	v, why := w.StartIdea(p, IdeaSpec{Kind: "song", Name: "The Wend in Spate", Song: sg})
	if v == nil {
		t.Fatal(why)
	}
	v.Song.compose(v.Name)
	for i := 0; i < 6 && !v.Done; i++ {
		w.WorkOn(p, v)
	}
	if !v.Done || !v.Song.valid() || strings.Count(v.Song.notation(), " ") < 11 {
		t.Fatalf("the song: %+v", v.Song)
	}
	if s := renderSong(v.Song); len(s.S) < 1000 {
		t.Fatal("the song makes no sound")
	}
	bard := roleNPC(w, RoleBard)
	w.Teleport(bard, p.Map, p.X+20, p.Y)
	bard.Sleeping = false
	w.learnt(&v.Authorship, bard, "test")
	if msg := w.PlaySong(p, v); !strings.Contains(msg, "sing") {
		t.Fatalf("play: %q", msg)
	}
	// a board game, played out by its rules
	gr := &GameRules{Track: 20, Pieces: 2, Throw: 0, Capture: true, Safe: 4, Again: true}
	gv, why := w.StartIdea(p, IdeaSpec{Kind: "game", Name: "Crows and Corn Two", Game: gr})
	if gv == nil {
		t.Fatal(why)
	}
	for i := 0; i < 6 && !gv.Done; i++ {
		w.WorkOn(p, gv)
	}
	r1 := playBoard(gv.Game, [2]float64{0.9, 0.1}, 5)
	r2 := playBoard(gv.Game, [2]float64{0.9, 0.1}, 5)
	if r1 != r2 || r1.Turns < 4 {
		t.Fatalf("the game isn't played by its rules: %+v %+v", r1, r2)
	}
	wins := 0
	for i := 0; i < 60; i++ {
		wins += 1 - playBoard(gv.Game, [2]float64{0.95, 0}, uint64(i)).Winner
	}
	if wins < 33 {
		t.Fatalf("playing well doesn't help: %d of 60", wins)
	}
	friend := villager(w)
	friend.NPC.R(p.ID).Aff = 30
	if msg := w.PlayBoardGame(friend, gv); !hasIt(gv, friend) || !strings.Contains(msg, "teach") {
		t.Fatalf("game: %q", msg)
	}
	bad := &GameRules{Track: 13, Pieces: 2}
	if g, _ := w.StartIdea(p, IdeaSpec{Kind: "game", Name: "Broken Rules", Game: bad}); g != nil {
		t.Fatal("broken rules were accepted")
	}
}

// LIFE §124: a weave of your own works through the same rules as any spell.
func TestWeaveOfYourOwn(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.P.Gift = 0
	p.P.Arcana = 40
	p.P.Mastery = 400
	if masteryLevel(p.P.Mastery) < 2 {
		t.Skip("mastery scale differs")
	}
	v, why := w.StartIdea(p, IdeaSpec{Kind: "weave", Name: "Thrift Weave", Mod: "tight"})
	if v == nil {
		t.Fatal(why)
	}
	for i := 0; i < 6 && !v.Done; i++ {
		w.WorkOn(p, v)
	}
	c0, _, _ := w.weaveMul(p)
	p.P.Weave = v.ID
	c1, pw, _ := w.weaveMul(p)
	if c0 != 1 || c1 >= 1 || pw >= 1 {
		t.Fatalf("weave: cost %.2f→%.2f power %.2f", c0, c1, pw)
	}
	// someone of another affinity can't take it up
	if v.canLearn(w, villager(w)) {
		t.Fatal("a villager without the gift learnt a weave")
	}
}

// LIFE §124, §126: the valley's own inventors work things out, show them
// at the well, and whoever watches has it.
func TestNPCInventorsDemonstrate(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	cook := roleNPC(w, RoleCook)
	var v *Invention
	for i := 0; i < 40 && v == nil; i++ {
		w.DayOffset++
		v = w.npcInvent(cook, "dish")
	}
	if v == nil || !v.Done || v.Slot == 0 || len(v.History) < 3 || len(w.Demos) == 0 {
		t.Fatal("the cook worked nothing out")
	}
	d := w.Demos[len(w.Demos)-1]
	posted := false
	for _, n := range w.Notices {
		posted = posted || strings.Contains(n, v.Name) && strings.Contains(n, "show")
	}
	if !posted {
		t.Fatal("the demonstration wasn't announced")
	}
	w.DayOffset = d.Day - int(w.Clock/1440)
	w.Clock = float64(int(w.Clock/1440))*1440 + 12.6*60
	x, y := w.demoSpot()
	w.Teleport(p, w.Over, x+10, y)
	for p.P.Skill("cooking") < 20 {
		p.P.GrowSkill("cooking", 20)
	}
	w.demoTick()
	if !d.Done || !hasIt(v, p) {
		t.Fatal("you watched the demonstration and didn't learn it")
	}
	// the cook makes it for the Kettle's counter, from the pantry
	b := w.BuildingByKind(BTavern)
	pantry := w.objIn(b, OPantry)
	for id, n := range v.In {
		pantry.Items[id] += n
	}
	if st := w.cookInvented(cook, b, w.objIn(b, OStove), pantry); st == nil {
		t.Fatal("the cook won't make their own dish")
	}
}

// LIFE §127: a dance of your own is danced like any other, spreads by
// dancing, and other places make their own of it.
func TestInventADance(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.P.Dances = map[string]float64{"reel": 0.7}
	v, why := w.StartIdea(p, IdeaSpec{Kind: "dance", Name: "Bramble Round", Dance: "reel", Mod: "pairs", Occasion: "festival"})
	if v == nil {
		t.Fatal(why)
	}
	for i := 0; i < 6 && !v.Done; i++ {
		w.WorkOn(p, v)
	}
	k := danceKey(v)
	if !v.Done || danceByKey(k) == nil || !knows(w.dancesOf(p), k) {
		t.Fatal("the dance isn't one you can dance")
	}
	if msg := w.Dance(p, k); !strings.Contains(msg, "Bramble Round") {
		t.Fatalf("dancing it: %q", msg)
	}
	// someone who picks it up by dancing it is in its record
	o := villager(w)
	w.learnDance(o, k, 0.5)
	w.syncDance(v)
	if !hasIt(v, o) {
		t.Fatal("dancing it didn't put them in the record")
	}
	nv := w.makeVariant(v, "Kingsbridge")
	if nv == nil || nv.(*Invention).Mod == v.Mod || nv.au().Parent != v.Name {
		t.Fatal("no Kingsbridge version")
	}
}
