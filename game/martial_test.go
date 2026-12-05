package game

import (
	"math"
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// The valley's masters exist from the start, each with how they came by
// their art: the captain and the watch in the Lantern Guard, the priest in
// the Stone Root, someone nobody would guess in the Willow Step. Nobody
// living knows the Ember Veil.
func TestFightingStyleMasters(t *testing.T) {
	w := newTestWorld(t)
	rhea := w.ByName["Captain Rhea Stonehart"]
	if l := w.styleLevel(rhea, "lantern"); l < 80 {
		t.Fatalf("the captain knows the Lantern Guard only to %.0f", l)
	}
	if pr := w.practiceOf(rhea); pr.From["lantern"] == "" || pr.How["lantern"] == "" || len(pr.History) == 0 {
		t.Fatal("the captain's art has no history")
	}
	found := map[string]int{}
	for _, s := range Styles {
		found[s.Key] = len(w.teachersOf(s.Key))
	}
	if found["lantern"] < 1 || found["stoneroot"] < 1 || found["willow"] < 1 {
		t.Fatalf("missing masters: %v", found)
	}
	if found["ember"] != 0 {
		t.Fatal("someone in the valley teaches the Ember Veil")
	}
	willow := w.teachersOf("willow")[0]
	if !w.practiceOf(willow).Secret["willow"] {
		t.Fatal("the Willow Step master's past is common knowledge")
	}
	// seeding is deterministic for a world seed
	w2 := newTestWorld(t)
	if w2.teachersOf("willow")[0].Name != willow.Name {
		t.Fatal("the same world seed gave a different Willow Step master")
	}
}

// A style changes how you fight, not only how hard you hit: the Stone Root
// takes blows on a guard that barely moves and parries longer; the Willow
// Step rolls cheaply and is wide open when out of breath; the Lantern
// Guard hits lighter. Without the right weapon a style does nothing.
func TestStylesChangeTheFight(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.St, p.HP = p.MaxSt, p.MaxHP
	thr, st, kn := w.styleBlock(p)
	if thr != 0.25 || st != 12 || kn != 0.3 || w.parryWindow(p) != 0.2 {
		t.Fatal("an untrained guard isn't the plain one")
	}
	pr := w.ensurePractice(p)
	pr.Level["stoneroot"], pr.Ceil["stoneroot"] = 100, 100
	p.P.Weapon = INone
	thr, st, kn = w.styleBlock(p)
	if thr != 0.15 || st != 8 || kn != 0 {
		t.Fatalf("Rooted Stance didn't take hold: %.2f %.0f %.2f", thr, st, kn)
	}
	if w.parryWindow(p) != 0.35 {
		t.Fatal("Turning Stone didn't lengthen the parry")
	}
	if _, _, d := w.dodgeCost(p); d >= 1 {
		t.Fatal("the Stone Root rolls as far as anyone")
	}
	if w.techHold(p, "stoneroot", "breath") != 1 {
		t.Fatal("a Stone Root master has no Deep Breath")
	}
	// a sword in hand: the Stone Root doesn't apply
	p.Inv.Add(ISword, 1)
	p.P.Weapon = ISword
	if s := w.activeStyle(p); s != nil && s.Key == "stoneroot" {
		t.Fatal("Stone Root with a sword")
	}
	pr.Level["willow"], pr.Ceil["willow"] = 100, 100
	c, iframe, _ := w.dodgeCost(p)
	if c >= 12 || iframe <= 0.26 {
		t.Fatalf("Willow Step rolls aren't cheaper or longer: %.0f %.2f", c, iframe)
	}
	p.P.Aff = AffEmber
	pr.Level["ember"], pr.Ceil["ember"] = 100, 100
	if w.activeStyle(p).Key != "willow" {
		t.Fatal("of two styles at the same level, the first wasn't kept")
	}
	pr.Stance = "ember"
	if w.techHold(p, "ember", "coals") != 1 || w.techHold(p, "willow", "cut") != 0 {
		t.Fatal("the Ember Veil isn't the style in hand for an ember master with a sword")
	}
	pr.Level["ember"], pr.Stance = 0, ""
	fresh := w.styleDamageTaken(p)
	p.St = p.MaxSt * 0.1
	if w.styleDamageTaken(p) <= fresh {
		t.Fatal("a winded Willow Step fighter isn't more exposed")
	}
	p.St = p.MaxSt
	pr.Level["willow"] = 0
	pr.Level["lantern"], pr.Ceil["lantern"] = 100, 100
	if w.styleDamageDealt(p, false) >= 1 {
		t.Fatal("the Lantern Guard hits as hard as anything")
	}
	// a technique only just learnt comes off only now and then
	pr.Level["lantern"] = 6
	p.St = p.MaxSt * 0.3
	hit := 0
	for i := 0; i < 400; i++ {
		if w.tech(p, "lantern", "steady") {
			hit++
		}
	}
	if hit == 0 || hit > 300 {
		t.Fatalf("a new technique came off %d times in 400", hit)
	}
}

// Villagers who know a style fight with it: a trained watchman turns
// aside blows an untrained one takes in full, and hits harder.
func TestVillagersFightWithTheirStyle(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	rhea := w.ByName["Captain Rhea Stonehart"]
	if w.npcStyleStrike(rhea) <= 1 {
		t.Fatal("the captain's training doesn't show in her blows")
	}
	var plain *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && w.activeStyle(a) == nil && a.NPC.Role != RoleChild {
			plain = a
			break
		}
	}
	taken := func(a *Actor) float64 {
		tot := 0.0
		for i := 0; i < 200; i++ {
			a.HP = a.MaxHP
			a.St = a.MaxSt
			a.Iframe = 0
			a.KO = false
			w.Damage(p, a, 5, 1, 0, 0, false)
			tot += a.MaxHP - a.HP
		}
		a.HP = a.MaxHP
		return tot
	}
	if taken(rhea) >= taken(plain)*0.95 {
		t.Fatal("the captain takes blows like someone with no training")
	}
}

// Finding and keeping a teacher: strangers are refused; the willow master
// only owns up to a friend; lessons take an hour and teach as far as the
// teacher trusts you; once a day; past what you've been taught practice is
// slow; the teacher's words follow your real progress.
func TestLearningFromATeacher(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	rhea := w.ByName["Captain Rhea Stonehart"]
	w.Clock = float64(3*1440 + 11*60)
	lantern := styleByKey("lantern")
	rhea.NPC.R(p.ID).Aff = 0
	if why := w.refusal(rhea, lantern); !strings.Contains(why, "don't know you") {
		t.Fatalf("a stranger wasn't refused: %q", why)
	}
	rhea.NPC.R(p.ID).Aff = 30
	w.Clock = float64(3*1440 + 23*60)
	if w.refusal(rhea, lantern) == "" {
		t.Fatal("a lesson in the middle of the night")
	}
	w.Clock = float64(3*1440 + 11*60)
	if why := w.refusal(rhea, lantern); why != "" {
		t.Fatalf("refused for no reason: %q", why)
	}
	// notoriety: the watch won't teach a known troublemaker
	w.Crime.Level = 2
	if w.refusal(rhea, lantern) == "" {
		t.Fatal("the watch taught a wanted troublemaker")
	}
	w.Crime.Level = 0
	// the willow master keeps quiet to strangers
	wm := w.teachersOf("willow")[0]
	if len(w.lessonOffers(wm)) > 0 && w.lessonOffers(wm)[0].Key == "willow" {
		t.Fatal("the secret master offered lessons to a stranger")
	}
	wm.NPC.R(p.ID).Aff = 40
	wm.Sleeping = false
	if ans := w.AskAboutTeachers(wm); !strings.Contains(ans, "Willow Step") {
		t.Fatalf("the willow master didn't own up to a friend: %q", ans)
	}
	offered := false
	for _, s := range w.lessonOffers(wm) {
		offered = offered || s.Key == "willow"
	}
	if !offered {
		t.Fatal("no Willow Step lessons after being told")
	}
	// a lesson
	lesson := func() {
		p.St = p.MaxSt
		p.HP = p.MaxHP
		g.TakeLesson(rhea, lantern)
		if g.skipTo == 0 {
			t.Fatal("the lesson took no time")
		}
		w.Clock = g.skipTo
		g.skipTo = 0
		g.skipDone()
	}
	lesson()
	pr := w.practiceOf(p)
	if pr.Level["lantern"] <= 0 || pr.From["lantern"] != rhea.Name {
		t.Fatal("a lesson taught nothing")
	}
	if pr.Ceil["lantern"] > 20 {
		t.Fatalf("a first lesson taught up to %.0f", pr.Ceil["lantern"])
	}
	if w.refusal(rhea, lantern) == "" {
		t.Fatal("a second lesson the same day")
	}
	// day after day: trust grows, and so does what she'll show you
	for d := 4; d < 40; d++ {
		w.Clock = float64(d*1440 + 11*60)
		lesson()
	}
	if pr.Ceil["lantern"] < 40 || pr.Level["lantern"] < 25 {
		t.Fatalf("forty days of lessons: level %.0f, taught to %.0f", pr.Level["lantern"], pr.Ceil["lantern"])
	}
	if w.practiceOf(rhea).Trust[p.ID] < 0.5 {
		t.Fatal("the captain doesn't trust a student who came every day")
	}
	if rhea.NPC.R(p.ID).Kin != "student" {
		t.Fatal("still not her student after weeks of lessons")
	}
	// past the ceiling, practice is slow
	pr.Level["lantern"] = pr.Ceil["lantern"]
	b := pr.Level["lantern"]
	w.practise(p, "lantern", 1)
	if pr.Level["lantern"]-b > 0.2 {
		t.Fatal("practice past what you were taught is as quick as with a teacher")
	}
	// her words follow the real state
	if fb := w.teacherFeedback(rhea, lantern, pr.Level["lantern"], 1); !strings.Contains(fb, rankOf(pr.Level["lantern"])) {
		t.Fatalf("feedback doesn't say where you are: %q", fb)
	}
}

// Surpassing, forgetting, death: a student better than their teacher gets a
// reaction; what isn't practised fades but never below most of it; when the
// last who knew the deeper techniques dies, they're lost, and the students
// keep only what they had; someone who works one out again is noted.
func TestMastersStudentsAndLoss(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	priest := w.teachersOf("stoneroot")[0]
	pr := w.ensurePractice(p)
	pr.From["stoneroot"] = priest.Name
	pr.Ceil["stoneroot"] = 100
	pr.Level["stoneroot"] = w.styleLevel(priest, "stoneroot") - 0.1
	w.practise(p, "stoneroot", 5)
	if !w.practiceOf(priest).Surpass[p.ID] {
		t.Fatal("the teacher never noticed being passed")
	}
	// forgetting
	pr.Level["willow"] = 50
	pr.Last["willow"] = w.Day()
	w.Clock += 25 * 1440
	for i := 0; i < 400; i++ {
		w.martialDay()
	}
	if l := pr.Level["willow"]; l >= 50 || l < 30 {
		t.Fatalf("an unpractised art went to %.1f", l)
	}
	for i := 0; i < 400; i++ {
		w.martialDay()
	}
	if l := pr.Level["willow"]; l < 29.99 {
		t.Fatalf("an unpractised art kept fading, to %.1f", l)
	}
	// a master's death: the student keeps what they had
	student := w.ByName["Tobin Reed"]
	sp := w.ensurePractice(student)
	sp.Level["stoneroot"], sp.Ceil["stoneroot"], sp.From["stoneroot"], sp.Last["stoneroot"] = 35, 35, priest.Name, w.Day()
	w.practiceOf(priest).Taught = map[string][]string{"stoneroot": {student.Name}}
	pr.Level["stoneroot"] = 0
	for _, a := range w.styleMasters("stoneroot") {
		if a != student {
			w.KillActor(a, "old age", nil)
		}
	}
	w.martialDay()
	if sp.Level["stoneroot"] < 35 || sp.Level["stoneroot"] > 35.5 || sp.Ceil["stoneroot"] != 35 {
		t.Fatalf("with the master gone the student has %.2f, taught to %.1f", sp.Level["stoneroot"], sp.Ceil["stoneroot"])
	}
	if !strings.Contains(student.NPC.Ambition, "work out") {
		t.Fatalf("the student's ambition: %q", student.NPC.Ambition)
	}
	lost := false
	for _, n := range w.Notices {
		lost = lost || strings.Contains(n, "are lost") && strings.Contains(n, "Deep Breath")
	}
	if !lost || !w.LostTech["stoneroot:breath"] {
		t.Fatal("the master's deepest techniques weren't lost with them")
	}
	if teachingCeil(w.styleLevel(student, "stoneroot")) >= 60 {
		t.Fatal("the student could teach what they never knew")
	}
	// worked out again, by long practice of one's own
	sp.Level["stoneroot"] = 61
	w.martialDay()
	if w.LostTech["stoneroot:breath"] {
		t.Fatal("a rediscovered technique is still lost")
	}
	again := false
	for _, n := range w.Notices {
		again = again || strings.Contains(n, "worked out the lost") && strings.Contains(n, student.Name)
	}
	if !again {
		t.Fatal("nobody heard the lost technique was worked out again")
	}
}

// The valley's later masters come from somewhere: the watch drills under
// the captain, and children learn from a parent who knows an art.
func TestVillagersLearnFromEachOther(t *testing.T) {
	w := newTestWorld(t)
	seeded := map[int]bool{}
	for id := range w.Martial {
		seeded[id] = true
	}
	start := map[int]float64{}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && a.Name != "Captain Rhea Stonehart" {
			start[a.ID] = w.styleLevel(a, "lantern")
		}
	}
	for d := 0; d < 200; d++ {
		w.Clock += 1440
		w.martialNPCDay()
	}
	grew := false
	for id, l := range start {
		grew = grew || w.styleLevel(w.actorByID(id), "lantern") > l+3
	}
	if !grew {
		t.Fatal("no warden got better drilling under the captain")
	}
	// a child of a practitioner
	var par, kid *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleChild && a.NPC.Age >= 10 {
			kid = a
			break
		}
	}
	if kid == nil {
		t.Skip("no child old enough")
	}
	for _, id := range kid.NPC.Parents {
		if pa := w.actorByID(id); pa != nil && pa.NPC != nil && !pa.NPC.Dead {
			par = pa
		}
	}
	if par == nil {
		t.Skip("no living parent")
	}
	pp := w.ensurePractice(par)
	key := ""
	for _, s := range Styles {
		if w.aptitude(kid, s.Key) > 0.9 && !s.needsAffin {
			key = s.Key
			break
		}
	}
	if key == "" {
		t.Skip("no style suits the child")
	}
	pp.Level[key], pp.Ceil[key] = 70, 70
	for d := 0; d < 120; d++ {
		w.Clock += 1440
		w.martialNPCDay()
	}
	kp := w.practiceOf(kid)
	if kp == nil || kp.From[key] != par.Name || kp.Level[key] < 5 {
		t.Fatal("a child never learnt their parent's art")
	}
}

// A book teaches what the forms are, not how to do them: Cinderhand's
// treatise gives the fire-touched the Ember Veil's first forms and a
// ceiling to practise toward; to anyone else it's only words.
func TestEmberTreatiseAndJournal(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Inv.Add(IEmberTreatise, 1)
	p.P.Aff = AffFrost
	g.UseItem(IEmberTreatise)
	if pr := w.practiceOf(p); pr.Level["ember"] > 0 || pr.Ceil["ember"] > 0 {
		t.Fatal("the treatise taught someone without the fire")
	}
	p.P.Aff = AffEmber
	w.practiceOf(p).Read = nil
	g.UseItem(IEmberTreatise)
	w.Clock = g.skipTo
	g.skipTo = 0
	g.skipDone()
	pr := w.practiceOf(p)
	if want := 5 * w.aptitude(p, "ember"); math.Abs(pr.Level["ember"]-want) > 0.5 || pr.Ceil["ember"] != 30 {
		t.Fatalf("after the treatise: level %.1f, ceiling %.0f", pr.Level["ember"], pr.Ceil["ember"])
	}
	for i := 0; i < 5 && pr.Level["ember"] < 5; i++ {
		w.practise(p, "ember", 2) // a slow reader of forms needs a little more
	}
	p.Inv.Add(ISword, 1)
	p.P.Weapon = ISword
	if s := w.activeStyle(p); s == nil || s.Key != "ember" {
		t.Fatal("can't fight in the Ember Veil with a sword and the fire")
	}
	// the journal lists it, with techniques shown, unshown and lost
	rows := w.artsRows()
	if len(rows) == 0 || !strings.Contains(rows[len(rows)-1], "Ember Veil") {
		t.Fatalf("Arts rows: %v", rows)
	}
	fb := e.NewImage(ScreenW, ScreenH)
	w.drawArts(fb, len(rows)-1, 300)
	// the training post
	o := w.makePenPiece(w.Over, ITrainingPost, int(p.X)/TS+1, int(p.Y)/TS)
	if o == nil || o.Kind != OTrainingPost {
		t.Fatal("no training post")
	}
	b := pr.Level["ember"]
	p.St = p.MaxSt
	g.PractiseForms()
	w.Clock = g.skipTo
	g.skipTo = 0
	g.skipDone()
	if pr.Level["ember"] <= b {
		t.Fatal("practice at the post taught nothing")
	}
	// and it all comes through a save
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	lv := pr.Level["ember"]
	rl := w.styleLevel(w.ByName["Captain Rhea Stonehart"], "lantern")
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if w.styleLevel(w.Player, "ember") != lv || w.styleLevel(w.ByName["Captain Rhea Stonehart"], "lantern") != rl {
		t.Fatal("fighting styles didn't survive a save")
	}
}

// SIN shows who practises what and can set a level openly.
func TestSinArts(t *testing.T) {
	g := newTestGame(t)
	out, err := g.SinExec("arts census")
	if err != nil || !strings.Contains(out, "Captain Rhea Stonehart") || !strings.Contains(out, "Ember Veil: 0 practitioners") {
		t.Fatalf("census: %q %v", out, err)
	}
	if out, err = g.SinExec("arts set me willow 50"); err != nil || !strings.Contains(out, "Willow Step 50") {
		t.Fatalf("set: %q %v", out, err)
	}
	if g.W.styleLevel(g.W.Player, "willow") != 50 {
		t.Fatal("arts set changed nothing")
	}
	if out, err = g.SinExec("arts of Captain Rhea Stonehart"); err != nil || !strings.Contains(out, "Lantern Guard") {
		t.Fatalf("arts of: %q %v", out, err)
	}
}
