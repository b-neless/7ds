package game

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// bornGame: a new world made and lived until the birth, as a new game does.
func bornGame(t *testing.T, seed uint64) *Game {
	t.Helper()
	return bornGameWhere(t, seed, nil)
}

// bornInValley: a controlled birth (WORLD BIRTH §24): the world made the
// same, but the life chosen from the valley's pregnancies only, for the
// tests of what's particular to the valley (its bakery, its archive, its
// houses to move between).
func bornInValley(t *testing.T, seed uint64) *Game {
	t.Helper()
	return bornGameWhere(t, seed, func(w *World, p Pregnancy) bool { return p.Valley })
}

// bornGameWhere: a birth chosen only among the pregnancies allowed.
func bornGameWhere(t *testing.T, seed uint64, only func(w *World, p Pregnancy) bool) *Game {
	t.Helper()
	return bornGameHow(t, seed, only, nil)
}

// bornGameHow: the same, with a circumstance set up in the made world first.
func bornGameHow(t *testing.T, seed uint64, only func(w *World, p Pregnancy) bool, prepare func(w *World)) *Game {
	t.Helper()
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	m := &BirthLoading{seed: seed, years: 30, only: only, prepare: prepare}
	g.UI.open(m)
	for i := 0; i < 40000 && g.State != StPlay; i++ {
		if m.errMsg != "" {
			t.Fatal(m.errMsg)
		}
		g.UI.Update()
	}
	if g.State != StPlay {
		t.Fatal("the birth never came")
	}
	return g
}

// A new game asks only about the world (BIRTH §2, §3, §213): nothing about
// the one you'll be.
func TestNewGameAsksOnlyAboutTheWorld(t *testing.T) {
	forbidden := []string{"Name", "Race", "Beginning", "Family", "Background", "Innate magic", "Magical gift", "Body", "Height", "Skin", "Hair", "Eyes", "Beard", "Outfit", "Headwear", "Marking", "Cloak"}
	for _, f := range worldOptions {
		for _, x := range forbidden {
			if f == x || strings.HasPrefix(f, x+" ") {
				t.Fatalf("the new-world screen offers %q", f)
			}
		}
	}
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	tm := &TitleMenu{}
	tm.Update(g)
	for _, it := range tm.l.items {
		if strings.Contains(it, "Hero") || strings.Contains(it, "Adventure") {
			t.Fatalf("the title still offers %q", it)
		}
	}
	if tm.l.items[0] != "Begin a New World" {
		t.Fatalf("first on the title: %q", tm.l.items[0])
	}
	// the world screen shows no portrait of you: it draws only words
	nw := NewWorldMenuFor(g)
	fb := e.NewImage(ScreenW, ScreenH)
	nw.Draw(g, fb)
}

// You begin at your own birth (BIRTH §12-24, §214, §215): a real mother of
// the valley, pregnant in the world's own course, who lived long before
// you; the birth at her home with the family about; you the very child the
// world made (same record, parents, name), a newborn in her arms; the
// birth in the chronicle once. The same seed gives the same birth.
func TestBornIntoTheWorld(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	if !bornInWorld(p) || w.ageYears(p) > 0.001 || w.stageOf(p) != StageNewborn {
		t.Fatalf("not a newborn: age %.4f stage %v", w.ageYears(p), w.stageOf(p))
	}
	mo := w.actorByID(p.P.Parents[0])
	if mo == nil || mo.NPC == nil || mo.NPC.Dead {
		t.Fatal("no living mother")
	}
	if !w.canBear(mo) {
		t.Fatal("the mother couldn't have carried a child")
	}
	born := w.dayIndex()
	if mo.NPC.Born > born-int(adultAge(raceOf(mo)))*DaysPerYear {
		t.Fatal("the mother wasn't a grown woman with a life before you")
	}
	if !hasInt(mo.NPC.Children, p.ID) || mo.NPC.R(p.ID).Kin != "child" {
		t.Fatal("the mother doesn't count you as her child")
	}
	if p.CarriedBy != mo || !p.Cuddled {
		t.Fatal("not in your mother's arms")
	}
	away := false
	if rs := w.Realm.Births; len(rs) > 0 && rs[len(rs)-1].Child == p.ID {
		away = rs[len(rs)-1].Lodging == "market" || rs[len(rs)-1].Lodging == "visiting" // (her time came while she was out: birth_away.go)
	}
	if home := mo.NPC.Home; home == nil || w.BuildingAt(mo.Map, mo.X, mo.Y) != home && !away {
		t.Fatal("not born at the family's home")
	}
	births := 0
	for _, h := range w.History {
		if h.Kind == HBirth && strings.Contains(h.Text, p.Name) {
			births++
		}
	}
	if births != 1 {
		t.Fatalf("the birth is in the chronicle %d times", births)
	}
	if w.actorByID(p.ID) != p {
		t.Fatal("two of you: the child's record wasn't yours")
	}
	for _, a := range w.Actors {
		if a != p && a.Name == p.Name && a.NPC != nil {
			t.Fatal("a second child of the same name left behind")
		}
	}
	if p.P.MagicKnown {
		t.Fatal("you know your own magic at birth")
	}
	// the same world, the same birth
	g2 := bornGame(t, 777)
	if g2.W.Player.Name != p.Name || g2.W.Player.P.Parents != p.P.Parents {
		t.Fatalf("the same seed gave a different birth: %s vs %s", g2.W.Player.Name, p.Name)
	}
}

// A baby is a baby (BIRTH §41, §162, §220): the adult actions are refused
// where they're carried out, and a baby can cry, look, reach, babble and
// rest. Time goes at the world's one rate (§32-35, §218, §219): three
// hours of play is three hours of life, and nothing skips infancy.
func TestABabyCantDoWhatAGrownUpCan(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	for _, c := range []Cap{CapWalk, CapRun, CapFight, CapCast, CapInventory, CapOpen, CapTools, CapRead, CapConverse} {
		if w.can(p, c) {
			t.Fatalf("a newborn can %s", capNames[c])
		}
	}
	if !w.infantPlayer() {
		t.Fatal("not played as a baby")
	}
	if msg := w.Cast(p, false, 1, 0); !strings.Contains(msg, "nothing") {
		t.Fatalf("a baby cast: %q", msg)
	}
	// the keys for grown-up things are refused, not acted on
	x0, y0 := p.X, p.Y
	g.In.SetAction(e.AAttack, true)
	g.Update()
	g.In.SetAction(e.AAttack, false)
	if p.Cb.AtkT > 0 {
		t.Fatal("a baby swung a weapon")
	}
	// the pack opens to be looked at (FIXES §41: the menus are the
	// player's at any age), but nothing in it can be used
	p.Inv.Add(IBread, 1)
	g.In.SetAction(e.AInventory, true)
	g.Update()
	g.In.SetAction(e.AInventory, false)
	g.Update()
	if !g.UI.TopIs("inventory") {
		t.Fatal("a baby couldn't look in their pack")
	}
	g.In.SetAction(e.AConfirm, true)
	g.Update()
	g.In.SetAction(e.AConfirm, false)
	g.Update()
	if p.Inv.Count(IBread) != 1 {
		t.Fatal("a baby used something from their pack")
	}
	g.UI.reset()
	// the baby's own actions do something
	if msg := w.infantDo("Look"); msg == "" {
		t.Fatal("looking showed nothing")
	}
	w.infantDo("Cry")
	if c := w.careOf(p); !c.Crying || c.Asked <= 0 {
		t.Fatal("crying didn't cry")
	}
	_ = x0
	_ = y0
	// one clock: three hours awake is three hours (asleep, a baby's hours
	// go by faster, as they should: TestABabysSleepGoesBy)
	start := w.absMinute()
	age0 := w.ageYears(p)
	frames, asleep := 60*60*3, 0
	asleepMin := 0.0
	for i := 0; i < frames; i++ {
		b, slept := w.absMinute(), p.Sleeping
		g.Update()
		g.UI.reset()
		if slept {
			asleep++
			asleepMin += w.absMinute() - b
		}
	}
	el := w.absMinute() - start
	if awake, want := el-asleepMin, float64(frames-asleep)/60; awake < want-1 || awake > want+1 {
		t.Fatalf("%d frames awake passed %.1f game minutes, not %.1f", frames-asleep, awake, want)
	}
	if asleepMin > float64(asleep)/60*babySleepSpeed+1 {
		t.Fatalf("asleep, %d frames passed %.1f minutes: faster than a baby's sleep goes", asleep, asleepMin)
	}
	if da := w.ageYears(p) - age0; da < el/1440/DaysPerYear*0.99 || da > el/1440/DaysPerYear*1.01 {
		t.Fatalf("a baby aged %.6f years in %.0f minutes", da, el)
	}
	if w.stageOf(p) != StageNewborn {
		t.Fatal("infancy skipped")
	}
}

// Babies are cared for by the people around them (BIRTH §43-49, §58-64,
// §221-224): needs fall, the baby cries, whoever's near enough to hear
// walks over (nobody appears), and real feeds and changes follow; a baby
// is laid in the family's cradle (made from the household's own timber),
// handed between carers, and nobody far off hears. The same care reaches
// a villager's baby (§179, §226).
func TestBabiesAreCaredFor(t *testing.T) {
	g := bornGame(t, trySeed())
	w := g.W
	p := w.Player
	c := w.careOf(p)
	mo := w.actorByID(p.P.Parents[0])
	cosleep := false
	if lp := w.livePlace(mo.NPC.Region); lp != nil && lp.Facts != nil {
		cosleep = w.cultureOf(lp.Facts.S.Kingdom).CoSleep
	}
	if cosleep {
		// their people's baby sleeps in with its mother: no cradle made
		mo.Inv.Add(IWood, 3)
		if w.makeFamilyCradle(mo) || w.objIn(mo.NPC.Home, OCradle) != nil {
			t.Fatal("a cradle made where babies sleep with their mothers")
		}
	} else if w.objIn(mo.NPC.Home, OCradle) == nil {
		// a family too poor for one: no wood of their own, no coin for any;
		// given the timber, they make it from their own
		if w.makeFamilyCradle(mo) {
			t.Fatal("the family could have made a cradle and didn't")
		}
		mo.Inv.Add(IWood, 3)
		if fa := w.actorByID(mo.NPC.Spouse); fa != nil {
			fa.Inv.Add(IWood, 3) // whichever of them makes it
		}
		if !w.makeFamilyCradle(mo) || w.objIn(mo.NPC.Home, OCradle) == nil {
			t.Fatal("the family made no cradle for the baby, even with the timber")
		}
	}
	// a day: fed, changed, rested, and never left crying long
	feeds0 := c.Feeds
	longest := 0.0
	for i := 0; i < 60*60*14; i++ {
		g.Update()
		g.UI.reset()
		longest = max(longest, c.CryT)
	}
	if c.Feeds-feeds0 < 2 {
		t.Fatalf("only %d feeds in fourteen hours", c.Feeds-feeds0)
	}
	if longest > 90 {
		t.Fatalf("left crying %.0f minutes", longest)
	}
	if c.Soiled+c.Cloths == 0 {
		t.Fatal("never changed")
	}
	if w.CareXP[mo.ID] <= 0 && (w.CareXP == nil || w.CareXP[p.P.Parents[1]] <= 0) {
		t.Fatal("nobody grew practised at it")
	}
	// put down, everyone far away: the crying isn't heard
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	far := []*Actor{}
	for _, x := range w.carersOf(p) {
		w.SetActivity(x, nil)
		w.Teleport(x, w.Over, 100*TS, 70*TS)
		far = append(far, x)
		x.NPC.Act = newAct(ActWork, "away", use(AnIdle, HNone, 600, nil))
		x.NPC.Act.Interruptible = false
	}
	c.Hunger, c.Crying, c.CryT, c.Tender = 10, false, 0, 0
	p.Sleeping = false
	for i := 0; i < 60*5; i++ {
		w.careTick()
		w.Clock++
	}
	if c.Tender != 0 {
		t.Fatal("a carer heard from the far end of the valley")
	}
	// one comes home: she hears and walks over
	x := far[0]
	x.NPC.Act = nil
	for _, o := range w.Actors {
		if oc := w.careOf(o); o != p && oc != nil && o.NPC != nil {
			// a brother or sister in the cradle too: content just now, so
			// the one crying is the one heard
			oc.Hunger, oc.Comfort, oc.Clean, oc.Energy, oc.Crying, oc.Asked = 100, 100, 100, 100, false, 0
		}
	}
	w.StandUp(x)
	x.Sleeping = false // coming in from outside: awake
	w.Teleport(x, p.Map, p.X+5*TS, p.Y)
	d0 := dist(x.X, x.Y, p.X, p.Y)
	w.careTick()
	if c.Tender != x.ID {
		t.Fatal("the carer close by didn't come")
	}
	if dist(x.X, x.Y, p.X, p.Y) < d0-1 {
		t.Fatal("the carer appeared at the baby's side")
	}
	// a villager's baby gets the same
	var vb *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && w.careAge(a) && !a.NPC.Dead {
			vb = a
		}
	}
	if vb != nil && w.careOf(vb) == nil {
		t.Fatal("a villager's baby has no one minding them")
	}
}

// What a baby knows comes from living (BIRTH §84-89, §97, §133): speech
// is sounds until words are heard enough; names are learnt; nobody's name
// is shown that hasn't been. Saving keeps the newborn as they are (§204).
func TestABabyLearnsByHearing(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	mo := w.actorByID(p.P.Parents[0])
	if got := w.babyHears("Hello there, little one, Mama loves you.", common); !strings.Contains(got, "~") {
		t.Fatalf("a newborn understood: %q", got)
	}
	if w.knowsName(p, mo) {
		t.Fatal("a newborn knows their mother's name")
	}
	// weeks of being talked to, at the age it would take
	p.P.BornAt -= 0.9 * DaysPerYear * 1440
	for i := 0; i < 60; i++ {
		w.hearLine(p, mo, "Shh, shh. Mama's here. Mama loves you.", 2)
	}
	if !hasStr(w.devOf(p).Words, "Mama") {
		t.Fatal("never learnt Mama")
	}
	if !w.knowsName(p, mo) {
		t.Fatal("still doesn't know their mother")
	}
	// save and load: the same baby
	p.P.BornAt += 0.9 * DaysPerYear * 1440
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(sd)
	var sd2 SaveData
	json.Unmarshal(b, &sd2)
	g2 := NewGame(DefaultSettings(), t.TempDir(), nil)
	if err := g2.loadSave(&sd2); err != nil {
		t.Fatal(err)
	}
	p2 := g2.W.Player
	if p2.ID != p.ID || p2.P.BornAt != p.P.BornAt || p2.P.Parents != p.P.Parents || !hasStr(w.devOf(p2).Words, "Mama") {
		t.Fatal("the baby didn't come back the same")
	}
	if g2.W.careOf(p2) == nil {
		t.Fatal("the baby's care wasn't kept")
	}
	if g2.W.stageOf(p2) != StageNewborn {
		t.Fatal("loading aged the baby")
	}
}

// Two worlds of one seed are the same world (BIRTH §17, §215): the grown
// country they're copied from isn't changed by the first one's living.
func TestOneSeedOneCountry(t *testing.T) {
	snap := func(w *World) string {
		var b strings.Builder
		for _, r := range w.eco().Regions {
			for _, s := range r.Birds {
				if s.Brood != nil {
					b.WriteString(fmtF(s.Brood.Eggs) + "/" + fmtF(s.Brood.Chicks) + ";")
				}
			}
		}
		return b.String()
	}
	a := GenerateWorld(4242)
	before := snap(a)
	ec := a.eco()
	for i := 0; i < 120; i++ {
		ec.Step()
	}
	b := GenerateWorld(4242)
	if snap(b) != before {
		t.Fatal("the first world's seasons changed the second's country")
	}
}

func fmtF(f float64) string { return strconv.FormatFloat(f, 'f', 3, 64) }

// Letters are learned (BIRTH §92): a child born in the world can't read
// a book or write in a journal until lessons have taught them.
func TestLettersAreLearned(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	p.P.BornAt -= 7 * DaysPerYear * 1440 // seven years on
	p.Inv.Add(IBook, 1)
	g.UseItem(IBook)
	if p.Inv.Count(IBook) != 1 {
		t.Fatal("read a book without knowing any letters")
	}
	p.Inv.Add(IJournal, 1)
	if msg := w.WriteEntry(p, "Today."); !strings.Contains(msg, "letters") {
		t.Fatalf("wrote without letters: %q", msg)
	}
	mornings := 0
	for !w.can(p, CapRead) && mornings < 100 {
		w.learnLetters(p, 3)
		mornings++
	}
	if mornings < 15 || mornings > 40 {
		t.Fatalf("reading took %d mornings of lessons", mornings)
	}
	g.UseItem(IBook)
	if p.Inv.Count(IBook) != 0 {
		t.Fatal("still can't read after learning")
	}
}

// A life ends; another begins as a birth (BIRTH §189-193, §234): the
// world goes on, the next life is a different newborn of a different
// mother's pregnancy, and they know nothing the last one knew.
func TestAnotherLifeIsABirth(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	first, firstID := p.Name, p.ID
	explored := func() int {
		n := 0
		for _, v := range w.Over.Explored {
			if v {
				n++
			}
		}
		return n
	}
	if explored() > len(w.Over.Explored)/20 {
		t.Fatalf("a newborn knows %d of the valley's %d tiles", explored(), len(w.Over.Explored))
	}
	for i := range w.Over.Explored {
		w.Over.Explored[i] = true // a whole life's wandering
	}
	p.P.Codex["place:The Forge"] = true
	day := w.dayIndex()
	g.beginNextBirth()
	for i := 0; i < 40000 && g.State != StPlay; i++ {
		g.UI.Update()
	}
	if g.State != StPlay {
		t.Fatal("no next birth")
	}
	q := w.Player
	if q.Name == first || q.ID == firstID || !bornInWorld(q) || w.stageOf(q) != StageNewborn {
		t.Fatalf("not a new newborn: %s (was %s)", q.Name, first)
	}
	if w.dayIndex() < day {
		t.Fatal("the world went backwards")
	}
	if explored() > len(w.Over.Explored)/20 || q.P.Codex["place:The Forge"] {
		t.Fatal("the new life remembers the last one's world")
	}
	if mo := w.actorByID(q.P.Parents[0]); mo == nil || q.CarriedBy != mo {
		t.Fatal("the new baby isn't with their mother")
	}
}

// Magic is found, not given (BIRTH §133-139): a child's gift is hidden
// until someone who knows the threads looks; Mira can find a real gift
// and say which thread, can find nothing in someone without one, and only
// then can a gift be woken and used.
func TestMagicIsFoundNotGiven(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	mira := w.ByName["Mira Venn"]
	if mira == nil {
		t.Skip("no Mira in this world")
	}
	if w.castBlocked(p) == "" && w.can(p, CapCast) {
		t.Fatal("a newborn could cast")
	}
	if msg := w.assessMagic(mira, p); !strings.Contains(msg, "old enough") || p.P.MagicKnown {
		t.Fatalf("Mira assessed a newborn: %q", msg)
	}
	p.P.BornAt -= 8 * DaysPerYear * 1440
	p.P.Gift, p.P.Aff = giftModest, AffFrost
	msg := w.assessMagic(mira, p)
	if !p.P.MagicKnown || !strings.Contains(msg, "Frost") {
		t.Fatalf("Mira missed a modest gift: %q", msg)
	}
	if again := w.assessMagic(mira, p); !strings.Contains(again, "this season") {
		t.Fatalf("assessed twice in a season: %q", again)
	}
	// someone with none: she finds none, and nothing is revealed
	p.P.MagicKnown = false
	p.P.Gift = giftNone
	w.DayOffset += DaysPerSeason
	if msg := w.assessMagic(mira, p); p.P.MagicKnown || !strings.Contains(msg, "nothing") {
		t.Fatalf("Mira found magic in someone without any: %q", msg)
	}
	// an early sign is a sign, not a revelation
	p.P.Gift = giftStrong
	// past the age any sign comes (ten, in a human child's years; a
	// slower-growing people's child later)
	p.P.BornAt = w.absMinute() - (10.5*growScale(p)+0.1)*DaysPerYear*1440
	delete(p.P.Codex, "magic-sign")
	w.magicSign(p)
	if !p.P.Codex["magic-sign"] || p.P.MagicKnown {
		t.Fatal("the sign didn't come, or it told you everything")
	}
}

// Passing time is the same for a baby as for anyone, and a baby can't
// keep at grown-up routines (BIRTH §35, §130): no lessons, study or
// fishing for days until they're able.
func TestABabysTime(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	for _, k := range []string{"train", "study", "fish", "garden", "lessons", "work", "stall"} {
		if w.routineWhyNot(k) == "" {
			t.Fatalf("a newborn can keep at %q", k)
		}
	}
	if msg := g.SitLessons(); !strings.Contains(msg, "five") && !strings.Contains(msg, "working mornings") {
		t.Fatalf("a newborn sat lessons: %q", msg)
	}
}

// One seed, one world, whatever ran before it (BIRTH §14): two worlds of
// the same seed, lived for two days, one grown fresh and one from the
// cached country, come out the same to the last digit.
func TestOneSeedOneWorld(t *testing.T) {
	run := func(fresh bool) string {
		if fresh {
			ecoCache.Lock()
			delete(ecoCache.m, 777)
			ecoCache.Unlock()
		}
		g := newTestGame(t)
		w := g.W
		runMinutes(w, 2*1440)
		sd, err := g.buildSave()
		if err != nil {
			t.Fatal(err)
		}
		sd.Meta.Saved = ""
		b, _ := json.Marshal(sd)
		return string(b)
	}
	a, b := run(true), run(false)
	if a != b {
		n := 0
		for n < len(a) && n < len(b) && a[n] == b[n] {
			n++
		}
		t.Fatalf("the same seed lived differently, from: ...%s...", a[max(0, n-120):min(len(a), n+60)])
	}
}

// A growing body (BIRTH §73-81, §130, §162, §227): what a child can do
// comes with age, refused where it's tried until then. A three-year-old
// toddles and hops but can't fight, ride, climb or swim the deep river, and
// says words rather than holding conversations; by nine those have come.
func TestAGrowingBody(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	p.P.BornAt -= 3 * DaysPerYear * 1440 * growScale(p)
	if w.infantPlayer() {
		t.Fatal("a three-year-old is still played as a baby")
	}
	for _, c := range []Cap{CapFight, CapRide, CapClimb, CapSwim, CapTools} {
		if w.can(p, c) {
			t.Fatalf("a three-year-old can %s", capNames[c])
		}
	}
	if !w.can(p, CapWalk) || !w.can(p, CapRun) {
		t.Fatal("a three-year-old can't walk and run")
	}
	g.In.SetAction(e.AAttack, true)
	g.Update()
	g.In.SetAction(e.AAttack, false)
	if p.Cb.AtkT > 0 {
		t.Fatal("a toddler swung at something")
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden {
			if msg := w.ClimbTree(p, o); !strings.Contains(msg, "too high") {
				t.Fatalf("a toddler climbed: %q", msg)
			}
			break
		}
	}
	for _, a := range w.Actors {
		if a.Horse != nil {
			if msg := w.Mount(p, a); !strings.Contains(msg, "lift you") {
				t.Fatalf("a toddler mounted a horse: %q", msg)
			}
			break
		}
	}
	// the deep river stops them
	for ty := 0; ty < w.Over.H; ty++ {
		for tx := 0; tx < w.Over.W-1; tx++ {
			if w.Over.At(tx, ty) == TDeep && w.Over.At(tx-1, ty).Walkable() && w.Over.Block[ty*w.Over.W+tx-1] == 0 {
				x, y := tileCenter(tx-1, ty)
				w.Teleport(p, w.Over, x, y)
				for i := 0; i < 60; i++ {
					w.movePlayer(p, 2, 0)
				}
				if w.Over.At(int(p.X)/TS, int(p.Y-2)/TS) == TDeep {
					t.Fatal("a toddler waded into the deep river")
				}
				goto swum
			}
		}
	}
swum:
	if w.profOf(p, common) < 0.65 {
		opts := g.talkOptions(w.actorByID(p.P.Parents[0]))
		if len(opts) > 4 || opts[0].label != "Say something" {
			t.Fatalf("a toddler without the words for it has a full conversation: %d options", len(opts))
		}
	}
	// nine years old: it has all come
	p.P.BornAt -= 6 * DaysPerYear * 1440 * growScale(p)
	for _, c := range []Cap{CapFight, CapJump, CapRide, CapClimb, CapSwim, CapTools} {
		if !w.can(p, c) {
			t.Fatalf("a nine-year-old still can't %s", capNames[c])
		}
	}
}

// Family time (BIRTH §103, §104, §112, §114, §182): toys are made, sold
// and played with; a parent offers something to do together and, if the
// child says yes, spends the time at their side; a birthday comes round
// and the family marks it as they can; memories are kept, the earliest
// only as a feeling.
func TestFamilyTime(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	// toys: a bench recipe for each, and a few on Oswin's shelf
	w.toysInStore()
	store := w.BuildingByKind(BStore)
	for _, id := range toyKinds {
		found := false
		for _, r := range Recipes {
			found = found || r.Out == id
		}
		if !found || store.StockTarget[id] == 0 {
			t.Fatalf("%s can't be made or bought", Items[id].Name)
		}
	}
	// a five-year-old plays with a top
	p.P.BornAt -= 5 * DaysPerYear * 1440 * growScale(p)
	p.Inv.Add(ISpinTop, 1)
	g.UseItem(ISpinTop)
	d := w.devOf(p)
	if len(d.Memories) == 0 || !strings.Contains(d.Memories[len(d.Memories)-1].Text, "spinning top") || d.Memories[len(d.Memories)-1].Faint {
		t.Fatal("playing with a new toy left no memory")
	}
	// a parent offers; the child says yes; they spend the time together
	par := w.actorByID(p.P.Parents[0])
	w.Teleport(par, p.Map, p.X+20, p.Y)
	par.NPC.Act = nil
	p.P.Offer = &FamilyOffer{From: par.ID, Kind: "story", Until: w.absMinute() + 30}
	opts := g.talkOptions(par)
	if len(opts) == 0 || !strings.HasPrefix(opts[0].label, "Yes!") {
		t.Fatal("the parent's offer can't be answered")
	}
	fam0 := d.Familiar[par.ID]
	opts[0].fn()
	if par.NPC.Act == nil || !strings.Contains(par.NPC.Act.Label, "story") {
		t.Fatal("saying yes didn't start the story")
	}
	mem0 := len(d.Memories)
	for i := 0; i < 60*40 && len(d.Memories) == mem0; i++ {
		w.Step(tick)
	}
	if len(d.Memories) == mem0 || d.Familiar[par.ID] <= fam0 {
		t.Fatal("the story left nothing behind")
	}
	// birthday: the morning it comes round
	days := int(math.Floor(w.absMinute()/1440)) - int(math.Floor(p.P.BornAt/1440))
	p.P.BornAt -= float64((DaysPerYear-days%DaysPerYear)%DaysPerYear) * 1440
	par.Coins = 200
	before := p.Inv.Count(IRagDoll) + p.Inv.Count(ISpinTop) + p.Inv.Count(IToyBall) + p.Inv.Count(IToyCart)
	w.playerBirthday()
	after := p.Inv.Count(IRagDoll) + p.Inv.Count(ISpinTop) + p.Inv.Count(IToyBall) + p.Inv.Count(IToyCart)
	if after <= before {
		t.Fatal("a parent with coin to spare gave nothing on a birthday")
	}
	if last := d.Memories[len(d.Memories)-1].Text; !strings.HasPrefix(last, "turned ") {
		t.Fatalf("the birthday wasn't remembered: %q", last)
	}
	// memories from before three are only a feeling
	d.Memories = append([]ChildMemory{{Day: 0, Text: "was rocked", Faint: true}}, d.Memories...)
	rows := w.childhoodMemories(p)
	if !strings.Contains(rows[0], "blurred") || strings.Contains(strings.Join(rows, "|"), "was rocked") {
		t.Fatal("a baby's memory came back word for word")
	}
}

// Family outings (BIRTH §107, §108): a parent really takes the child out
// and back. A six-year-old who keeps up goes fishing at the river, is
// lent a rod to try and hands it back, and both remember it; a little
// one is carried; a child who won't come along gets the outing called
// off rather than summed up.
func TestFamilyOuting(t *testing.T) {
	g := bornGame(t, trySeed())
	w := g.W
	p := w.Player
	par := w.actorByID(p.P.Parents[0])
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	// a family within reach of the river: the test is of a fishing outing
	// (a world's history may have housed them further off)
	near := func(h *Building) bool {
		dx, dy := h.DoorTile(0)
		x, y := tileCenter(dx, dy+1)
		_, _, _, ok := w.bankSpot(&Actor{Map: w.Over, X: x, Y: y})
		return ok && w.Over.Walkable(dx, dy+1) && w.Over.Walkable(dx+1, dy+1) && w.Over.Walkable(dx+1, dy+2)
	}
	if !near(par.NPC.Home) {
		for _, h := range w.Buildings {
			if isDwelling(h) && len(h.Doors) > 0 && h.Map == w.Over && near(h) {
				for _, id := range p.P.Parents {
					if a := w.actorByID(id); a != nil && a.NPC != nil {
						w.MoveHouse(a, h)
					}
				}
				break
			}
		}
	}
	start := func(kind string) *Outing {
		hx, hy := par.NPC.Home.DoorTile(0)
		x, y := tileCenter(hx, hy+1)
		w.Teleport(par, w.Over, x, y)
		w.Teleport(p, w.Over, x+TS, y)
		par.NPC.Act, par.Sleeping = nil, false
		at := &Actor{Map: w.Over, X: x, Y: y}
		o := &Outing{Parent: par.ID, Child: p.ID, Kind: kind, Day: w.dayIndex(), Hour: w.Hour()}
		var ok bool
		o.X, o.Y, _, ok = w.bankSpot(at)
		if !ok {
			t.Fatal("no riverbank")
		}
		w.Outing = o
		return o
	}
	// a little one: carried there
	p.P.BornAt -= 0.5 * DaysPerYear * 1440 * growScale(p)
	o := start("fishing")
	for i := 0; i < 60*20 && p.CarriedBy != par && w.Outing != nil; i++ {
		w.Step(tick)
	}
	if p.CarriedBy != par {
		lbl := ""
		if par.NPC.Act != nil {
			lbl = par.NPC.Act.Label
		}
		t.Fatalf("the baby wasn't carried on the outing: outing %v stage %d, parent act %q at %.0f,%.0f map %s, baby at %.0f,%.0f carried by %v, can walk %v", w.Outing != nil, o.Stage, lbl, par.X/TS, par.Y/TS, par.Map.ID, p.X/TS, p.Y/TS, p.CarriedBy != nil, w.can(p, CapWalk))
	}
	w.endOuting(par, false)
	p.CarriedBy, par.CarryingActor, p.Cuddled = nil, nil, false
	// six: walks there alongside, keeping up
	p.P.BornAt -= 5.5 * DaysPerYear * 1440 * growScale(p)
	par.Inv.Add(IRodHazel, 1)
	o = start("fishing")
	sawThere, lent := false, false
	for i := 0; i < 60*60*4 && w.Outing != nil; i++ {
		// the child keeps close by
		if par.Map == w.Over && dist(par.X, par.Y, p.X, p.Y) > 2*TS {
			w.Teleport(p, w.Over, par.X+TS, par.Y)
		}
		w.Step(tick)
		sawThere = sawThere || o.Stage == 2
		lent = lent || o.Lent
	}
	if !sawThere || !lent {
		t.Fatalf("the outing never got there (stage %d) or no rod was lent", o.Stage)
	}
	if w.Outing != nil {
		t.Fatalf("the outing never came home (stage %d)", o.Stage)
	}
	if p.Inv.Count(IRodHazel) != 0 {
		t.Fatal("the lent rod wasn't handed back")
	}
	d := w.devOf(p)
	if last := d.Memories[len(d.Memories)-1].Text; !strings.Contains(last, "went fishing") {
		t.Fatalf("the outing wasn't remembered: %q", last)
	}
	// a child who won't come: the parent goes back for them, then calls it off
	o = start("fishing")
	w.Teleport(p, w.Over, p.X, p.Y)
	fetched := false
	for i := 0; i < 60*60*3 && w.Outing != nil; i++ {
		// the child runs off the other way
		if dist(par.X, par.Y, p.X, p.Y) < 4*TS {
			w.Teleport(p, w.Over, p.X+12*TS*float64(1-2*(i/600%2)), p.Y)
		}
		w.Step(tick)
		if par.NPC.Act != nil && par.NPC.Act.Label == "outing: fetching" {
			fetched = true
		}
	}
	if !fetched || w.Outing != nil {
		t.Fatalf("a child who won't come: fetched %v, outing still on %v", fetched, w.Outing != nil)
	}
}

// SIN can see childhood whole (BIRTH §208-212): a child's stage,
// abilities and when the rest will come, their care and hidden magic; a
// family; every baby's carers; the valley's children in numbers. None of
// it shows in ordinary play.
func TestSinSeesChildhood(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	mo := w.actorByID(p.P.Parents[0])
	for cmd, want := range map[string][]string{
		"child me":                    {"newborn", "Not yet:", "walk at about", "Care:", "[hidden] magic"},
		"household me":                {"Parent: " + mo.Name, "Home:"},
		"family me":                   {"parent: " + mo.Name},
		"care":                        {p.Name, "carer"},
		"childhood":                   {"Children in the valley", "under 1", "Births on record"},
		"child " + firstName(mo.Name): {"[hidden] magic"},
	} {
		out, err := g.SinExec(cmd)
		if err != nil {
			t.Fatalf("/%s: %v", cmd, err)
		}
		for _, s := range want {
			if !strings.Contains(out, s) {
				t.Fatalf("/%s doesn't show %q:\n%s", cmd, s, out)
			}
		}
	}
}

// A child asks (BIRTH §93), hears true family stories (§184), and as a
// grown-up comes back to where a childhood memory happened (§187).
func TestChildAsksAndRemembers(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	p.P.BornAt -= 4 * DaysPerYear * 1440 * growScale(p)
	p.P.Langs[common] = 0.5
	// someone they don't know yet
	var stranger *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.Map == w.Over && !hasStr(w.devOf(p).Words, firstName(a.Name)) && !w.isParentOf(a, p) && w.AgeOf(a) > 20 {
			stranger = a
			break
		}
	}
	if stranger == nil {
		t.Fatal("nobody unknown in the valley")
	}
	w.Teleport(p, w.Over, stranger.X+TS, stranger.Y)
	stranger.Sleeping = false
	var who, what *wheelOpt
	opts := g.talkOptions(stranger)
	for i := range opts {
		switch opts[i].label {
		case "Who are you?":
			who = &opts[i]
		case "What's that?":
			what = &opts[i]
		}
	}
	if who == nil || what == nil {
		t.Fatal("a four-year-old with words can't ask")
	}
	who.fn()
	if !w.knowsName(p, stranger) {
		t.Fatal("being told a name didn't teach it")
	}
	if ans := what.fn(); !strings.HasPrefix(ans, "That") && !strings.Contains(ans, "That's") {
		t.Fatalf("no answer: %q", ans)
	}
	// a true family story
	par := w.actorByID(p.P.Parents[0])
	w.ChronicleKind(HGeneral, 1, par.Name+" won the bread contest at the Harvest Fair.", par.ID)
	if fs := w.familyStory(par); !strings.Contains(fs, "This really happened") {
		t.Fatalf("no true family story: %q", fs)
	}
	// grown, back where it happened
	w.rememberChildhood(p, par.ID, "skimmed stones with")
	d := w.devOf(p)
	m := &d.Memories[len(d.Memories)-1]
	m.Day -= 5 * DaysPerYear
	x, y := m.X, m.Y
	p.P.BornAt -= 20 * DaysPerYear * 1440 * growScale(p)
	p.P.Age = w.ageYears(p)
	w.Teleport(p, w.Over, x+TS*6, y)
	w.rememberPlaceTick()
	if m.Recalled {
		t.Fatal("remembered from too far away")
	}
	w.Teleport(p, w.Over, x+TS, y)
	w.rememberPlaceTick()
	if !m.Recalled {
		t.Fatal("coming back to the place brought nothing back")
	}
}

// Lessons, really attended (BIRTH §123-126, §229): on a working morning a
// parent walks a six-year-old to lessons; in the room with the teacher the
// child learns minute by minute and counts as present; the morning's
// friends are made.
func TestSchooling(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	p.P.BornAt -= 6 * DaysPerYear * 1440 * growScale(p)
	// the next working morning, just before half past seven
	for w.IsRestDay() || w.Hour() >= 7.3 {
		runMinutes(w, 30)
	}
	for w.Hour() < 7.3 {
		w.Step(tick)
	}
	home := w.homeOfParents(p)
	dx, dy := home.DoorTile(0)
	x, y := tileCenter(dx, dy+1)
	w.Teleport(p, w.Over, x, y)
	w.LyingIn = nil // (the years were skipped by hand: the mother is long up)
	for _, par := range w.playerParents() {
		par.Sleeping = false
		par.NPC.Act = nil
		w.Teleport(par, w.Over, x+TS, y)
	}
	for w.Hour() < 7.55 {
		w.Step(tick)
	}
	// (this family keeps late hours: wake one, as a parent with a school
	// child would be)
	p.P.SchoolRunDay = 0
	for _, par := range w.playerParents() {
		par.Sleeping = false
		par.NPC.Act = nil
	}
	w.schoolRun()
	walking := false
	for _, par := range w.playerParents() {
		walking = walking || par.NPC.Act != nil && strings.Contains(par.NPC.Act.Label, "to lessons")
	}
	if !walking {
		t.Fatal("nobody walked the six-year-old to lessons")
	}
	// in the room with the teacher, through the morning
	teacher, school := w.teacher()
	for w.Hour() < 8.2 {
		w.Step(tick)
	}
	tx, ty := tileCenter(school.X+school.W/2, school.Y+school.H/2)
	w.Teleport(teacher, school.Map, tx, ty)
	teacher.NPC.Act = nil
	w.Teleport(p, school.Map, tx+TS, ty)
	l0 := w.devOf(p).Letters
	for i := 0; i < 90; i++ {
		w.Teleport(teacher, school.Map, tx, ty) // keep her at the front
		w.lessonTick()
		w.Clock++
	}
	if w.devOf(p).Letters <= l0 || p.P.SchoolDay != w.dayIndex()+1 {
		t.Fatal("sitting through the lesson taught nothing, or didn't count")
	}
}

// Asking (BIRTH §129, §130) and growing ambitions (§131): a parent weighs
// where, how far, how dangerous, the hour and the child's behaviour, so
// playing at a friend's by day is not the same as going to another town
// or out after dark; and a child's pastimes turn into something they'd
// like to be.
func TestAskingAndAmbitions(t *testing.T) {
	g := bornInValley(t, 777)
	w := g.W
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	p.P.BornAt -= 10 * DaysPerYear * 1440 * growScale(p)
	p.P.Langs[common] = 0.8
	par := w.actorByID(p.P.Parents[0])
	// a friend
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && w.isChildNPC(a) && a.NPC.Home != nil {
			friend = a
			break
		}
	}
	if friend == nil {
		t.Skip("no children in this valley")
	}
	friend.NPC.R(p.ID).Fam = 60
	places := map[string]askPlace{}
	for _, pl := range w.askPlaces(p) {
		places[pl.key] = pl
	}
	for w.IsNight() || w.Hour() < 9 || w.Hour() > 15 {
		runMinutes(w, 30)
	}
	w.SetWeather(WClear)
	w.Weather.Rain, w.Weather.Snow, w.Weather.Wind = 0, 0, 0 // (controlled: a clear day, the last storm's wind gone too)
	if ok, why := w.mayGo(par, p, places["town"]); ok {
		t.Fatalf("a ten-year-old let go to another town alone: %q", why)
	}
	okDay, whyDay := w.mayGo(par, p, places["friend"])
	if !okDay {
		t.Fatalf("a ten-year-old can't play at a friend's by day: %q", whyDay)
	}
	// the same ask after skipping lessons, at dusk
	p.P.TruantDay = w.dayIndex()
	for w.Hour() < 19.5 {
		w.Step(tick)
	}
	if ok, why := w.mayGo(par, p, places["friend"]); ok {
		t.Fatalf("let out at dusk the day lessons were skipped: %q", why)
	}
	// asking through talk works and is remembered
	opts := w.askOptions(par)
	if len(opts) == 0 || !strings.HasPrefix(opts[0].label, "Can I go") {
		t.Fatal("a child can't ask their parent")
	}
	opts[0].fn()
	if len(p.P.Asked) == 0 {
		t.Fatal("the asking left no record")
	}
	// twelve, and all that fishing
	p.P.BornAt -= 2 * DaysPerYear * 1440 * growScale(p)
	for w.dayIndex()%DaysPerSeason != 0 {
		runMinutes(w, 1440)
	}
	// (set on the day itself: days of lessons on the way there would add
	// to the reading)
	p.P.Hobbies = map[string]float64{"fishing": 9, "books": 3}
	p.P.Ambition = ""
	w.teenAmbition()
	if p.P.Ambition != "fisher" {
		t.Fatalf("all that fishing came to nothing: ambition %q", p.P.Ambition)
	}
}

// Parents act on what they see (BIRTH §137, §138, §141): a parent who
// saw something odd takes the child to Mira at the Archive, on foot, an
// afternoon she's at her work; she looks; if she finds a gift, a parent
// who cares about schooling may set their heart on it.
func TestParentsActOnASign(t *testing.T) {
	g := bornInValley(t, 777) // (Mira and her Archive are the valley's)
	w := g.W
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	mira := w.ByName["Mira Venn"]
	if mira == nil {
		t.Skip("no Mira")
	}
	p.P.BornAt -= 7 * DaysPerYear * 1440 * growScale(p)
	p.P.Gift, p.P.Aff = giftStrong, AffGale
	var seer *Actor
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil && a != mira && a.NPC != nil && !a.NPC.Dead {
			seer = a
		}
	}
	if seer == nil {
		t.Skip("Mira is the only parent")
	}
	p.P.SignSeenBy = seer.ID
	for w.IsRestDay() {
		runMinutes(w, 1440)
	}
	w.Outing = nil
	w.outingPlan()
	o := w.Outing
	if o == nil || o.Kind != "archive" || o.Parent != seer.ID {
		t.Fatal("the parent who saw it didn't plan to take the child to Mira")
	}
	o.Hour = w.Hour()
	w.LyingIn = nil
	seer.Sleeping, seer.NPC.Act = false, nil
	hx, hy := seer.NPC.Home.DoorTile(0)
	x, y := tileCenter(hx, hy+1)
	w.Teleport(seer, w.Over, x, y)
	w.Teleport(p, w.Over, x+TS, y)
	for i := 0; i < 60*60*4 && w.Outing != nil && !p.P.MagicKnown; i++ {
		if dist(seer.X, seer.Y, p.X, p.Y) > 2*TS && seer.Map == w.Over {
			w.Teleport(p, w.Over, seer.X+TS, seer.Y)
		}
		if o.Stage == 2 && dist(mira.X, mira.Y, p.X, p.Y) > 6*TS {
			w.Teleport(mira, w.Over, p.X+2*TS, p.Y) // at her door, as she would be by day
			mira.Sleeping, mira.NPC.Act = false, nil
		}
		w.Step(tick)
	}
	if !p.P.MagicKnown {
		t.Fatalf("the visit didn't find a strong gift (stage %d)", o.Stage)
	}
}

// Work and parenting (BIRTH §62, §63, §225): when the one holding the
// baby has to go to work, the baby goes to someone at home who can mind
// them; with nobody at home, the baby comes along to the work.
func TestWorkAndParenting(t *testing.T) {
	g := bornInValley(t, 2) // a smith's baby: the forge is down the lane
	w := g.W
	p := w.Player
	w.LyingIn = nil
	// a carer whose work is away from home, holding the baby just before it starts
	var worker *Actor
	var start float64
	for _, x := range w.carersOf(p) {
		if x.NPC.Work == nil || x.NPC.Work == w.homeOfChild(p) {
			continue
		}
		for h := 5.0; h < 14; h += 0.25 {
			if x.NPC.BlockAt(h) == ActWork && x.NPC.BlockAt(h-0.5) != ActWork {
				worker, start = x, h
				break
			}
		}
		if worker != nil {
			break
		}
	}
	if worker == nil {
		t.Skip("no carer here works away from home")
	}
	for w.Hour() < start-0.6 || w.Hour() > start-0.4 {
		w.Step(tick)
	}
	if p.CarriedBy != worker {
		if p.CarriedBy != nil {
			p.CarriedBy.CarryingActor = nil
		}
		w.SetActivity(worker, nil)
		worker.Sleeping = false
		w.Teleport(worker, p.Map, p.X, p.Y)
		w.takeChild(worker, p)
	}
	handed, along := false, false
	for i := 0; i < 60*60*2 && !handed && !along; i++ {
		w.Step(tick)
		if p.CarriedBy != nil && p.CarriedBy != worker || p.CarriedBy == nil && w.careOf(p).Cradle {
			handed = true
		}
		if p.CarriedBy == worker && w.BuildingAt(worker.Map, worker.X, worker.Y) == worker.NPC.Work {
			along = true
		}
	}
	if !handed && !along {
		t.Fatalf("%s went to work and the baby went nowhere: carried by %v", worker.Name, p.CarriedBy != nil)
	}
	t.Logf("handed to a minder: %v; taken along to work: %v", handed, along)
}

// Leaving home and coming back (BIRTH §244-246): a grown child who buys a
// house leaves home with their parents' blessing (and a loaf); a season
// without a visit brings a letter; years later a parent, and a childhood
// friend, greet them with what they really did together.
func TestLeavingAndComingBack(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	par := w.actorByID(p.P.Parents[0])
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a != par && !w.isParentOf(a, p) && a.Kind == KNPC {
			friend = a
			break
		}
	}
	// a childhood, as it was: an outing with a parent, a game with a friend
	p.P.BornAt -= 8 * DaysPerYear * 1440 * growScale(p)
	w.rememberChildhood(p, par.ID, "went fishing with")
	w.rememberChildhood(p, friend.ID, "played knights and dragons with")
	// grown up
	p.P.BornAt -= 12 * DaysPerYear * 1440 * growScale(p)
	p.P.Age = w.ageYears(p)
	for i := range w.devOf(p).Memories {
		w.devOf(p).Memories[i].Day -= 12 * DaysPerYear
	}
	p.Coins = cottagePrice + 10
	if pan := w.pantryOf(par.NPC.Home); pan != nil && pan.Items != nil {
		pan.Items[IBread] += 2
	}
	oswin := w.ByName["Oswin Hale"]
	if oswin == nil {
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Role == RoleMerchant {
				oswin = a
			}
		}
	}
	if msg := w.BuyCottage(oswin); !strings.Contains(msg, "Sold") {
		t.Fatalf("couldn't buy the cottage: %q", msg)
	}
	if p.P.LeftHome == 0 {
		t.Fatal("leaving home wasn't noticed")
	}
	// a season, no visit: a letter
	n0 := len(p.P.Post)
	w.DayOffset += DaysPerSeason + 2
	w.homeTiesDay()
	if len(p.P.Post) == n0 || p.P.Post[len(p.P.Post)-1].Subject != "From home" {
		t.Fatal("no letter from home after a season away")
	}
	// years later: they remember
	if line := w.reunionLine(par); !strings.Contains(line, "went fishing") {
		t.Fatalf("a parent's welcome back remembers nothing: %q", line)
	}
	if line := w.reunionLine(friend); !strings.Contains(line, "knights and dragons") {
		t.Fatalf("a childhood friend remembers nothing: %q", line)
	}
	w.noteMet(par)
	if line := w.reunionLine(par); line != "" {
		t.Fatalf("a reunion every time you talk: %q", line)
	}
}

// Helping at a parent's work (BIRTH §109, §110, §146-148): a smith's
// child asked to help at the forge, half an hour at the bellows beside
// them, has done their chore, picked up something of the trade, and
// remembers it.
func TestHelpingAtWork(t *testing.T) {
	g := bornInValley(t, 2) // to the Ironvales: a smith of the valley, at the forge
	w := g.W
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	p.P.BornAt -= 8 * DaysPerYear * 1440 * growScale(p)
	p.P.Age = w.ageYears(p)
	var smith *Actor
	for _, x := range w.playerParents() {
		if x.NPC.Role == RoleSmith {
			smith = x
		}
	}
	if smith == nil {
		t.Skip("no smith in this family")
	}
	pd := p.P
	pd.Chore, pd.ChoreDay, pd.ChoreDone, pd.ChoreBy, pd.HelpMins = "help", w.dayIndex()+1, false, smith.ID, 0
	b := smith.NPC.Work
	x, y := tileCenter(b.X+b.W/2, b.Y+b.H/2)
	w.Teleport(smith, b.Map, x, y)
	smith.Sleeping = false
	w.Teleport(p, b.Map, x+TS, y)
	for i := 0; i < 31; i++ {
		w.Teleport(smith, b.Map, x, y)
		w.helpTick()
	}
	if !pd.ChoreDone || pd.Hobbies["crafting"] <= 0 {
		t.Fatal("half an hour at the forge didn't count")
	}
	if last := w.devOf(p).Memories[len(w.devOf(p).Memories)-1].Text; !strings.Contains(last, "helped at") {
		t.Fatalf("not remembered: %q", last)
	}
}

func trySeed() uint64 {
	if v, err := strconv.ParseUint(os.Getenv("EW_TRYSEED"), 10, 64); err == nil {
		return v
	}
	return 777
}
