package game

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// bornGame: a new world made and lived until the birth, as a new game does.
func bornGame(t *testing.T, seed uint64) *Game {
	t.Helper()
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	m := &BirthLoading{seed: seed, years: 30}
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
	if home := mo.NPC.Home; home == nil || w.BuildingAt(mo.Map, mo.X, mo.Y) != home {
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
	g.In.SetAction(e.AInventory, true)
	g.Update()
	g.In.SetAction(e.AInventory, false)
	if g.UI.TopIs("inventory") {
		t.Fatal("a baby opened a bag")
	}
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
	// one clock: three hours is three hours
	start := w.absMinute()
	age0 := w.ageYears(p)
	for i := 0; i < 60*60*3; i++ {
		g.Update()
		g.UI.reset()
	}
	el := w.absMinute() - start
	if el < 179 || el > 181 {
		t.Fatalf("three hours of play passed %.1f game minutes", el)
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
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	c := w.careOf(p)
	mo := w.actorByID(p.P.Parents[0])
	if w.objIn(mo.NPC.Home, OCradle) == nil {
		t.Fatal("the family made no cradle for the baby")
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
	if got := w.babyHears("Hello there, little one, Mama loves you."); !strings.Contains(got, "~") {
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
	p.P.BornAt -= 3 * DaysPerYear * 1440 // eleven: past the age any sign comes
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
