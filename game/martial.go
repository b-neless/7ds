package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Fighting styles. A style is a discipline with a history, techniques
// that change how its practitioner moves, defends and strikes, and
// weaknesses of its own; none is best against everything. A technique
// is learnt by degrees: at first it comes off now and then, with practice
// it comes off every time. Styles are learnt from people who know them:
// real villagers with their own histories, who teach as they see fit,
// may refuse, want to see commitment before they show more, and charge
// or don't by their philosophy. Practice at a training post or in a
// sparring match takes you as far as you've been taught; beyond that
// you can only feel your own way, slowly, and that is how a student
// comes to surpass a teacher. What isn't practised fades a little. When
// the last person who knew a style's deeper techniques dies with them
// untaught, they're lost, unless someone works them out again.

// TechDef: one technique of a style.
type TechDef struct {
	Key, Name string
	Level     float64 // proficiency at which it starts to come off
	Desc      string
}

// StyleDef: a discipline.
type StyleDef struct {
	Key, Name   string
	Founder     string
	Origin      string
	Founded     int // years before the story
	Weapons     string
	Philosophy  string // how its masters teach: discipline, protection, coin, fire, company
	Lore        string
	Strength    string
	Weakness    string
	Techniques  []TechDef
	fits        func(a *Actor) bool
	needsAffin  bool
	affinityKey Affinity
}

// proficiency ladder
var styleRanks = []struct {
	at   float64
	name string
}{{0, "aware of it"}, {5, "basic understanding"}, {15, "beginner"}, {30, "consistent"}, {45, "intermediate"}, {65, "advanced"}, {85, "master"}, {92, "able to teach it"}, {97, "able to make it their own"}}

func rankOf(l float64) string {
	n := styleRanks[0].name
	for _, r := range styleRanks {
		if l >= r.at {
			n = r.name
		}
	}
	return n
}

// youAre: the rank as a teacher would put it to you.
func youAre(l float64) string {
	switch r := rankOf(l); r {
	case "aware of it", "consistent", "intermediate", "advanced":
		return "You're " + r
	case "basic understanding":
		return "You have a basic understanding of it"
	case "beginner", "master":
		return "You're a " + r
	}
	return "You're " + rankOf(l)
}

func heldIs(a *Actor, hs ...Held) bool {
	h := HFists
	if a.P != nil && a.P.Weapon != INone && Items[a.P.Weapon] != nil && Items[a.P.Weapon].Weapon != nil {
		h = Items[a.P.Weapon].Weapon.Held
	}
	for _, x := range hs {
		if x == h {
			return true
		}
	}
	return false
}

// Styles: the disciplines known in this part of the world.
var Styles = []*StyleDef{
	{Key: "stoneroot", Name: "Stone Root", Founder: "Brother Hale of the Fells", Origin: "the monastery of the High Fells", Founded: 212,
		Weapons: "bare hands or a staff", Philosophy: "discipline",
		Lore:     "A defensive art of the fell monks: stand like a rooted stone, take what comes, and answer once. Its students say a fight is won by not being moved.",
		Strength: "the steadiest guard of any style, and a hard answer after a blocked blow; tireless when it stands its ground",
		Weakness: "slow on its feet, a short roll, and no use against someone who won't come close",
		Techniques: []TechDef{
			{"rooted", "Rooted Stance", 5, "A blocked blow barely moves you and costs less."},
			{"turning", "Turning Stone", 20, "The moment to parry is longer."},
			{"answer", "Stone's Answer", 40, "After a blow you've blocked, your next strike lands hard and staggers."},
			{"breath", "Deep Breath", 60, "Standing your ground, your wind comes back faster."},
			{"unmoved", "Unmoved", 85, "Nothing knocks you off your feet."},
		},
		fits: func(a *Actor) bool { return heldIs(a, HFists, HStaff) }},
	{Key: "willow", Name: "Willow Step", Founder: "Ysolde the Reed", Origin: "the Kingsbridge road", Founded: 96,
		Weapons: "a light blade", Philosophy: "coin",
		Lore:     "A sword-for-hire's art from the high road: never be where the blow lands, and cut as you come out of the roll.",
		Strength: "quick, cheap rolls and a deadly cut out of them; fast hands",
		Weakness: "weighed down by heavy armour, and badly exposed when out of breath",
		Techniques: []TechDef{
			{"light", "Light Feet", 5, "A roll costs less wind."},
			{"bend", "Bending Reed", 20, "A roll keeps you out of harm a little longer."},
			{"cut", "Cut from the Roll", 40, "A strike straight out of a roll lands hard."},
			{"hands", "Quick Hands", 60, "Light strikes come faster."},
			{"dance", "Willow's Dance", 85, "Light Feet, further: rolls cost little more than a breath."},
		},
		fits: func(a *Actor) bool { return heldIs(a, HSword, HWoodSword) }},
	{Key: "lantern", Name: "Lantern Guard", Founder: "the first village watch", Origin: "Thistledown", Founded: 140,
		Weapons: "any weapon", Philosophy: "protection",
		Lore:     "The village watch's way: hold the line, keep your head, shove them back and keep the folk behind you safe. Not made to win duels.",
		Strength: "a cheap, steady guard, a shove that clears space, composure when hurt",
		Weakness: "its blows land lighter than other styles'",
		Techniques: []TechDef{
			{"steady", "Steady Light", 5, "Blocking costs less wind and staggers you less."},
			{"wall", "Shield Wall", 20, "While you block, folk close by are hurt less."},
			{"bash", "Lantern Bash", 40, "Strike while blocking to shove everyone in front of you back."},
			{"composure", "Watchman's Composure", 60, "Badly hurt, you take less."},
			{"lastlight", "Last Light", 85, "Once a day, a blow that would drop you leaves you standing."},
		},
		fits: func(a *Actor) bool { return true }},
	{Key: "ember", Name: "Ember Veil", Founder: "Maelis Cinderhand", Origin: "the old Dominion's fire-schools", Founded: 330,
		Weapons: "a blade or a staff, with the ember affinity", Philosophy: "fire", needsAffin: true, affinityKey: AffEmber,
		Lore:     "A blade-dance of the ember-touched, lost with the Dominion's schools save in books and the odd old soldier: the weapon carries the fire.",
		Strength: "blows that burn, a guard that sears whoever strikes it, embers left where you roll",
		Weakness: "it feeds on your inner fire; drained of it, the style is nothing; useless without the ember affinity",
		Techniques: []TechDef{
			{"warm", "Warm Blade", 5, "Your strikes carry a little heat."},
			{"kindle", "Kindle", 20, "A charged strike sets your weapon burning for a while (costs magic)."},
			{"sparks", "Veil of Sparks", 40, "Whoever strikes your guard is seared."},
			{"ash", "Ash Step", 60, "Your rolls leave burning embers behind."},
			{"coals", "Heart of Coals", 85, "Fighting feeds your inner fire."},
		},
		fits: func(a *Actor) bool { return heldIs(a, HSword, HWoodSword, HStaff) && a.P != nil && a.P.Aff == AffEmber }},
	{Key: "hearth", Name: "Hearth Brawling", Founder: "nobody remembers", Origin: "every tavern there ever was", Founded: 0,
		Weapons: "bare fists", Philosophy: "company",
		Lore:     "What you learn from the regulars after closing: keep your chin down, hit first and hit hard, and take a punch.",
		Strength: "heavy fists and a thick hide",
		Weakness: "fists only, and no answer to steel",
		Techniques: []TechDef{
			{"haymaker", "Haymaker", 10, "A charged punch lands much harder."},
			{"clinch", "Clinch", 30, "Your fists turn blows aside nearly as well as a blade."},
			{"tough", "Tavern Hide", 50, "You take less from every blow."},
		},
		fits: func(a *Actor) bool { return heldIs(a, HFists) }},
}

func styleByKey(k string) *StyleDef {
	for _, s := range Styles {
		if s.Key == k {
			return s
		}
	}
	return nil
}

// Practice: one person's grasp of the fighting styles.
type Practice struct {
	Level   map[string]float64 // proficiency 0..100
	Ceil    map[string]float64 // how far instruction has taken them
	From    map[string]string  // who taught them
	Last    map[string]int     // the day they last practised
	Lessons map[string]int
	History []string            `json:",omitempty"`
	Trust   map[int]float64     `json:",omitempty"` // a teacher's trust in each student
	Surpass map[int]bool        `json:",omitempty"` // students who've passed them, noticed
	Taught  map[string][]string `json:",omitempty"` // a teacher's students, by style
	LastDay int                 `json:",omitempty"` // a student's last lesson day, for keeping it up
	Streak  int                 `json:",omitempty"`
	Heard   map[string]string   `json:",omitempty"` // styles you've heard of, and from whom or how
	Secret  map[string]bool     `json:",omitempty"` // arts they keep quiet about
	How     map[string]string   `json:",omitempty"` // how they came by each art, in their words
	Read    map[string]bool     `json:",omitempty"` // treatises read
	Mourned bool                `json:",omitempty"` // their death has been felt by their students
	Peak    map[string]float64  `json:",omitempty"` // the best they've ever been: what fades never falls below most of it
	Stance  string              `json:",omitempty"` // the style you've chosen to fight in, when what you hold suits it
}

func newPractice() *Practice {
	return &Practice{Level: map[string]float64{}, Ceil: map[string]float64{}, From: map[string]string{}, Last: map[string]int{}, Lessons: map[string]int{}}
}

func (pr *Practice) note(day int, s string) {
	pr.History = append(pr.History, fmt.Sprintf("Day %d: %s", day, s))
	if len(pr.History) > 16 {
		pr.History = pr.History[len(pr.History)-16:]
	}
}

// practiceOf: someone's martial record (nil if they know nothing).
func (w *World) practiceOf(a *Actor) *Practice {
	if a == nil {
		return nil
	}
	if a.P != nil {
		return a.P.Martial
	}
	return w.Martial[a.ID]
}

func (w *World) ensurePractice(a *Actor) *Practice {
	if pr := w.practiceOf(a); pr != nil {
		return pr
	}
	pr := newPractice()
	if a.P != nil {
		a.P.Martial = pr
	} else {
		if w.Martial == nil {
			w.Martial = map[int]*Practice{}
		}
		w.Martial[a.ID] = pr
	}
	return pr
}

// aptitude: how naturally a style comes to someone (0.6 .. 1.4), fixed
// for life and never shown, only sensed.
func (w *World) aptitude(a *Actor, style string) float64 {
	h := uint64(a.ID)*0x9e3779b97f4a7c15 ^ w.Seed
	for _, c := range style {
		h = h*1099511628211 + uint64(c)
	}
	return 0.6 + e.Rnd01(int(h&0xffff), int(h>>16&0xffff), 77)*0.8
}

// styleLevel: proficiency in a style.
func (w *World) styleLevel(a *Actor, key string) float64 {
	pr := w.practiceOf(a)
	if pr == nil {
		return 0
	}
	return pr.Level[key]
}

// fitness: what the body allows of the art right now (0.6 .. 1.05):
// wind, health, age.
func (w *World) fitness(a *Actor) float64 {
	f := 1.0
	if a.MaxSt > 0 {
		f *= 0.75 + 0.3*a.St/a.MaxSt
	}
	if a.MaxHP > 0 {
		f *= 0.85 + 0.15*a.HP/a.MaxHP
	}
	if a.NPC != nil && a.NPC.Age > 55 {
		f *= math.Max(0.7, 1-float64(a.NPC.Age-55)*0.012) // the knowledge stays; the legs go
	}
	return clampF(f, 0.6, 1.05)
}

// activeStyle: the style you fight in: the one you've chosen if what's in
// your hand suits it, otherwise your best one that does.
func (w *World) activeStyle(a *Actor) *StyleDef {
	pr := w.practiceOf(a)
	if pr == nil {
		return nil
	}
	if pr.Stance != "" && a.P != nil {
		if s := styleByKey(pr.Stance); s != nil && pr.Level[s.Key] > 4.99 && s.fits(a) {
			return s
		}
	}
	var best *StyleDef
	bl := 4.99
	for _, s := range Styles {
		l := pr.Level[s.Key]
		if l > bl && (a.P == nil || s.fits(a)) {
			best, bl = s, l
		}
	}
	return best
}

// tech: whether a technique comes off this time. Just learnt, it comes off
// now and then; practised, every time; tired, less.
func (w *World) tech(a *Actor, style, key string) bool {
	s := w.activeStyle(a)
	if s == nil || s.Key != style {
		return false
	}
	for _, t := range s.Techniques {
		if t.Key != key {
			continue
		}
		l := w.styleLevel(a, style) * w.fitness(a)
		if l < t.Level {
			return false
		}
		return w.amb().Chance(math.Min(1, (l-t.Level+4)/14))
	}
	return false
}

// techHold: how reliably a technique comes off (0..1), for the ones that
// work all the time rather than blow by blow.
func (w *World) techHold(a *Actor, style, key string) float64 {
	s := w.activeStyle(a)
	if s == nil || s.Key != style {
		return 0
	}
	for _, t := range s.Techniques {
		if t.Key == key {
			l := w.styleLevel(a, style) * w.fitness(a)
			if l < t.Level {
				return 0
			}
			return math.Min(1, (l-t.Level+4)/14)
		}
	}
	return 0
}

// knowsTech: the technique is in someone's repertoire at all (for the sheet).
func knowsTech(level float64, t TechDef) bool { return level >= t.Level }

// --------------------------------------------------------------------------
// Getting better

// practise: proficiency gained, up to what's been taught at the normal
// rate, past it only slowly (your own discoveries).
func (w *World) practise(a *Actor, style string, amount float64) {
	pr := w.ensurePractice(a)
	l, c := pr.Level[style], pr.Ceil[style]
	gain := amount * w.aptitude(a, style)
	if l >= c {
		gain *= 0.12
	} else {
		gain = math.Min(gain, c-l+gain*0.12)
	}
	before := l
	pr.Level[style] = math.Min(100, l+gain*(1-l/130))
	if pr.Peak == nil {
		pr.Peak = map[string]float64{}
	}
	pr.Peak[style] = math.Max(pr.Peak[style], pr.Level[style])
	pr.Last[style] = w.Day()
	// a technique newly in reach
	s := styleByKey(style)
	for _, t := range s.Techniques {
		if before < t.Level && pr.Level[style] >= t.Level && a == w.Player {
			w.Toast(fmt.Sprintf("%s: you've begun to get the hang of %s. It won't always come off yet.", s.Name, t.Name), 0xffe080)
			pr.note(w.Day(), "first managed "+t.Name)
		}
	}
	if before < 85 && pr.Level[style] >= 85 {
		pr.note(w.Day(), "became a master of "+s.Name)
	}
	w.checkSurpassed(a, style)
}

// martialDay: what isn't practised fades, a little, never below most of it.
func (w *World) martialDay() {
	day := w.Day()
	fade := func(pr *Practice) {
		for k, l := range pr.Level {
			floor := math.Max(pr.Peak[k], l) * 0.6
			if pr.Peak == nil || pr.Peak[k] < l {
				if pr.Peak == nil {
					pr.Peak = map[string]float64{}
				}
				pr.Peak[k] = l
			}
			if day-pr.Last[k] > 20 && l > 10 && l > floor {
				pr.Level[k] = math.Max(floor, l-0.05)
			}
		}
	}
	if p := w.Player; p != nil && p.P != nil && p.P.Martial != nil {
		fade(p.P.Martial)
	}
	for _, id := range sortedIntKeys(w.Martial) {
		fade(w.Martial[id])
	}
	w.martialNPCDay()
	w.mournMasters()
	w.checkLostStyles()
}

func sortedIntKeys[V any](m map[int]V) []int {
	ks := make([]int, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Ints(ks)
	return ks
}

// checkSurpassed: a student better than their teacher, and how the
// teacher takes it.
func (w *World) checkSurpassed(a *Actor, style string) {
	pr := w.practiceOf(a)
	if pr == nil || pr.From[style] == "" {
		return
	}
	t := w.ByName[pr.From[style]]
	tp := w.practiceOf(t)
	if t == nil || tp == nil || t.NPC == nil || t.NPC.Dead || pr.Level[style] <= tp.Level[style] {
		return
	}
	if tp.Surpass == nil {
		tp.Surpass = map[int]bool{}
	}
	if tp.Surpass[a.ID] {
		return
	}
	tp.Surpass[a.ID] = true
	s := styleByKey(style)
	var says string
	r := t.NPC.R(a.ID)
	if t.NPC.Tr.Generous >= 0.5 || r.Aff > 40 {
		says = "\"There it is. You've gone past me. I've waited years for a student to do that.\""
		r.Aff = math.Min(100, r.Aff+10)
		r.Respect = math.Min(100, r.Respect+25)
	} else {
		says = "\"Don't think it makes you better than me. Not yet.\""
		r.Respect = math.Min(100, r.Respect+10)
		t.NPC.Remember(w, MemDuelWon, a.ID, 0.6, "outgrew my teaching")
	}
	tp.note(w.Day(), fmt.Sprintf("%s went past my %s", a.Name, s.Name))
	pr.note(w.Day(), fmt.Sprintf("passed %s in %s", t.Name, s.Name))
	if a == w.Player {
		w.Toast(fmt.Sprintf("You're better at %s than %s now. %s %s", s.Name, firstName(t.Name), firstName(t.Name), says), 0xffe080)
	}
}

// styleMasters: the living people who know a style, best first.
func (w *World) styleMasters(key string) []*Actor {
	var out []*Actor
	for _, id := range sortedIntKeys(w.Martial) {
		pr := w.Martial[id]
		if pr.Level[key] < 5 {
			continue
		}
		if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return w.Martial[out[i].ID].Level[key] > w.Martial[out[j].ID].Level[key] })
	return out
}

// checkLostStyles: when the best living teacher of a style dies, what they
// alone knew dies with them: nobody can be taught past what the living
// know.
func (w *World) checkLostStyles() {
	if w.StyleLost == nil {
		w.StyleLost = map[string]float64{}
	}
	for _, s := range Styles {
		best := 0.0
		for _, a := range w.styleMasters(s.Key) {
			best = math.Max(best, w.Martial[a.ID].Level[s.Key])
		}
		if p := w.Player; p != nil && p.P != nil && p.P.Martial != nil {
			best = math.Max(best, p.P.Martial.Level[s.Key])
		}
		prev, known := w.StyleLost[s.Key]
		if !known {
			w.StyleLost[s.Key] = best
			continue
		}
		if best+1 < prev {
			var lost []string
			for _, t := range s.Techniques {
				if t.Level > best && t.Level <= prev {
					lost = append(lost, t.Name)
					if w.LostTech == nil {
						w.LostTech = map[string]bool{}
					}
					w.LostTech[s.Key+":"+t.Key] = true
				}
			}
			if len(lost) > 0 {
				w.PostNotice(fmt.Sprintf("Day %d: with the last who knew them gone, the %s techniques %s are lost. Nobody living can teach them.", w.Day(), s.Name, strings.Join(lost, ", ")))
			}
		}
		// worked out again by someone practising past what they were taught
		for _, t := range s.Techniques {
			if w.LostTech[s.Key+":"+t.Key] && best >= t.Level {
				delete(w.LostTech, s.Key+":"+t.Key)
				who := "someone"
				for _, a := range w.styleMasters(s.Key) {
					if w.Martial[a.ID].Level[s.Key] >= t.Level {
						who = a.Name
						break
					}
				}
				if p := w.Player; p != nil && p.P != nil && p.P.Martial != nil && p.P.Martial.Level[s.Key] >= t.Level && who == "someone" {
					who = p.Name
				}
				w.PostNotice(fmt.Sprintf("Day %d: %s has worked out the lost %s technique %s again.", w.Day(), who, s.Name, t.Name))
				w.Chronicle(fmt.Sprintf("%s rediscovered %s, a lost technique of the %s.", who, t.Name, s.Name))
			}
		}
		w.StyleLost[s.Key] = best
	}
}

// --------------------------------------------------------------------------
// Teachers

// teachingCeil: how far a teacher can take someone: most of what they know.
func teachingCeil(level float64) float64 { return level * 0.9 }

// refusal: why someone won't teach you now ("" if they will).
func (w *World) refusal(t *Actor, s *StyleDef) string {
	p := w.Player
	n := t.NPC
	tp := w.practiceOf(t)
	name := firstName(t.Name)
	r := n.R(p.ID)
	switch {
	case tp == nil || tp.Level[s.Key] < 40:
		return name + " shrugs. \"I know a bit, but not enough to teach it.\""
	case n.Injured || n.Sick != nil:
		return name + " shakes their head. \"Not while I'm like this.\""
	case n.BlockAt(w.Hour()) == ActWork && !w.IsRestDay() && n.Role != RoleWarden:
		return "\"I'm working. Come back when I'm not.\""
	case w.IsNight():
		return "\"At this hour? Come back in daylight.\""
	case p.P.Martial != nil && p.P.Martial.Lessons[s.Key] > 0 && p.P.Martial.LastDay == w.Day():
		return "\"Once a day is enough. Practise what I showed you.\""
	case s.needsAffin && p.P.Aff != s.affinityKey:
		return name + " looks at your hands a long moment. \"There's no fire in you. I can't teach you to use what you haven't got.\""
	case r.Aff < 10 && s.Philosophy != "coin":
		return name + " looks you over. \"I don't know you. Why would I show you anything?\""
	case s.Philosophy == "protection" && w.notoriety() >= 1.5:
		return "\"I teach people to protect folk, not to hurt them. I've heard what you've been up to.\""
	case s.Philosophy == "discipline" && w.notoriety() >= 2.5:
		return "\"Our way is restraint. You haven't any.\""
	case s.Philosophy == "coin" && p.Coins < 8:
		return "\"Eight coins a lesson. Come back when you have them.\""
	case n.Tr.Generous < 0.25 && n.Tr.Social < 0.3 && r.Aff < 40:
		return name + " folds their arms. \"I don't teach. Find someone else.\""
	}
	return ""
}

// notoriety: the player's standing with the Wardens as a troublemaker (0..5).
func (w *World) notoriety() float64 {
	if w.Crime != nil {
		return w.Crime.Level
	}
	return 0
}

// teachers: who'd you ask about a style (the people known to practise it).
func (w *World) teachersOf(key string) []*Actor {
	var out []*Actor
	for _, a := range w.styleMasters(key) {
		if w.Martial[a.ID].Level[key] >= 40 {
			out = append(out, a)
		}
	}
	return out
}

// TakeLesson: an hour's lesson.
func (g *Game) TakeLesson(t *Actor, s *StyleDef) string {
	w := g.W
	p := w.Player
	if why := w.refusal(t, s); why != "" {
		return why
	}
	if p.St < 25 {
		return "\"You're dead on your feet. Rest, then come back.\""
	}
	tp := w.practiceOf(t)
	pr := w.ensurePractice(p)
	if tp.Trust == nil {
		tp.Trust = map[int]float64{}
	}
	trust := tp.Trust[p.ID]
	if s.Philosophy == "coin" {
		p.Coins -= 8
		t.Coins += 8
	}
	// how far they'll take you: as far as they trust you, and they know
	ceil := math.Min(teachingCeil(tp.Level[s.Key]), 18+trust*80)
	if ceil > pr.Ceil[s.Key] {
		pr.Ceil[s.Key] = math.Min(ceil, pr.Ceil[s.Key]+8)
	}
	if pr.From[s.Key] == "" {
		pr.From[s.Key] = t.Name
		pr.note(w.Day(), fmt.Sprintf("began %s under %s", s.Name, t.Name))
		if tp.Taught == nil {
			tp.Taught = map[string][]string{}
		}
		tp.Taught[s.Key] = append(tp.Taught[s.Key], p.Name)
	}
	// commitment: they trust a student who comes day after day
	if pr.LastDay == w.Day()-1 {
		pr.Streak++
	} else if pr.LastDay != w.Day() {
		pr.Streak = 1
	}
	pr.LastDay = w.Day()
	tp.Trust[p.ID] = math.Min(1, trust+0.06+0.02*math.Min(5, float64(pr.Streak)))
	idle := pr.Last[s.Key] > 0 && w.Day()-pr.Last[s.Key] > 10
	pr.Lessons[s.Key]++
	if pr.Lessons[s.Key] == 6 && t.NPC.R(p.ID).Kin == "" {
		t.NPC.R(p.ID).Kin = "student" // an apprenticeship now, not a few lessons
		pr.note(w.Day(), firstName(t.Name)+" calls you their student now")
	}
	before := pr.Level[s.Key]
	fit := w.fitness(p)
	g.SkipTime(w.Clock+60, "You train with "+firstName(t.Name)+"...", func() {
		p.St = math.Max(0, p.St-25)
		// a better teacher teaches better; a tired student takes less in
		quality := (0.8 + tp.Level[s.Key]/250) * (0.7 + 0.3*fit)
		w.practise(p, s.Key, 2.0*quality)
		w.Grow(p, "vigor", 0.4, 0)
		t.NPC.R(p.ID).Aff = math.Min(100, t.NPC.R(p.ID).Aff+1)
		fb := w.teacherFeedback(t, s, before, fit)
		if idle {
			fb += " \"And you haven't been practising. It shows.\""
		}
		w.Toast(fb, 0xffe0a0)
	})
	return w.lessonOpening(t, s)
}

// lessonOpening: how a teacher begins, by their way of teaching.
func (w *World) lessonOpening(t *Actor, s *StyleDef) string {
	name := firstName(t.Name)
	switch s.Philosophy {
	case "discipline":
		return name + " has you stand still in the stance for a long while before anything else. \"Breathe. Again.\""
	case "protection":
		return name + " puts a pole in your hands. \"You're not here to win. You're here so the people behind you go home.\""
	case "coin":
		return name + " pockets the coins. \"Right. Feet first. Always feet first.\""
	case "company":
		return name + " grins and squares up. \"Chin down. Here it comes.\""
	}
	return name + " shows you the first forms."
}

// teacherFeedback: what they say, from where you really are.
func (w *World) teacherFeedback(t *Actor, s *StyleDef, before, fit float64) string {
	p := w.Player
	pr := w.practiceOf(p)
	l, c := pr.Level[s.Key], pr.Ceil[s.Key]
	var bits []string
	apt := w.aptitude(p, s.Key)
	switch {
	case pr.Lessons[s.Key] == 1 && apt > 1.2:
		bits = append(bits, "\"You've a feel for this. Don't waste it.\"")
	case pr.Lessons[s.Key] == 1 && apt < 0.8:
		bits = append(bits, "\"This won't come easy to you. That's no reason to stop.\"")
	case fit < 0.85:
		bits = append(bits, "\"You came to me worn out. Half that hour went to waste. Rest before a lesson.\"")
	case p.St < p.MaxSt*0.4:
		bits = append(bits, "\"You tire too quickly. Build your wind.\"")
	case l >= c-1 && c < teachingCeil(w.styleLevel(t, s.Key))-1:
		bits = append(bits, "\"Keep coming. There's more I'll show you when I see you mean it.\"")
	case l >= c-1:
		bits = append(bits, "\"I've shown you all I can. The rest you'll find on your own.\"")
	case l-before < 0.6:
		bits = append(bits, "\"That came slowly today. Practise what you have.\"")
	case apt > 1.15 && w.amb().Chance(0.3):
		bits = append(bits, "\"You take to this quicker than most.\"")
	case apt < 0.85 && w.amb().Chance(0.3):
		bits = append(bits, "\"It comes slowly to you. It'll stay with you longer for it.\"")
	default:
		bits = append(bits, pickAmb(w, "\"Better. Your timing's coming.\"", "\"Again. Slower, then faster.\"", "\"Good. Now do it a hundred times.\""))
	}
	for _, tq := range s.Techniques {
		if l >= tq.Level-6 && l < tq.Level && c >= tq.Level {
			bits = append(bits, fmt.Sprintf("\"Soon I'll show you %s.\"", tq.Name))
			break
		}
	}
	return fmt.Sprintf("An hour of %s with %s. %s. %s", s.Name, firstName(t.Name), youAre(l), strings.Join(bits, " "))
}

// --------------------------------------------------------------------------
// The training post

func init() {
	Items[ITrainingPost] = &ItemDef{Name: "Training post", Cat: CatMaterial, Price: 8, Desc: "A padded post to strike, block and turn against. Practise your forms on it."}
	finishItems(ITrainingPost)
	outdoorKits = append(outdoorKits, ITrainingPost)
	Recipes = append(Recipes, Recipe{ITrainingPost, 1, StBench, map[ItemID]int{IWood: 3, IRope: 1}, 1})
}

func paintPostIconMartial(m *Img, id ItemID) bool {
	if id != ITrainingPost {
		return false
	}
	m.FillRect(6, 2, 4, 13, e.Hex(0x8a6a3a))
	m.FillRect(4, 4, 8, 5, e.Hex(0xc8b890))
	m.HLine(3, 12, 14, e.Hex(0x5a3e24))
	return true
}

func PaintTrainingPost() *Img {
	m := e.NewImage(16, 34)
	m.FillRect(6, 4, 5, 29, e.Hex(0x8a6a3a))
	m.FillRect(3, 8, 11, 10, e.Hex(0xc8b890))
	m.HLine(4, 12, 12, e.Hex(0x9a8a68))
	m.FillRect(2, 30, 13, 3, e.Hex(0x5a3e24))
	m.Outline(cOutline)
	return m
}

// PractiseForms: half an hour on the post, in your style.
func (g *Game) PractiseForms() string {
	w := g.W
	p := w.Player
	s := w.activeStyle(p)
	if s == nil {
		return "You hit the post a few times. Without any training it's only hitting a post."
	}
	if p.St < 20 {
		return "You're too winded to practise."
	}
	g.SkipTime(w.Clock+30, "You work through your "+s.Name+" forms...", func() {
		p.St = math.Max(0, p.St-20)
		w.practise(p, s.Key, 0.9)
		w.Grow(p, "vigor", 0.2, 0)
	})
	l, c := w.styleLevel(p, s.Key), w.practiceOf(p).Ceil[s.Key]
	if l >= c {
		return fmt.Sprintf("Half an hour of %s forms. You're past what you were taught: every step forward now is your own, and slow.", s.Name)
	}
	return fmt.Sprintf("Half an hour of %s forms. %s.", s.Name, youAre(l))
}

// --------------------------------------------------------------------------
// Masters of the valley, from before the story

// seedMasters: the people who already practise a style when the story
// opens, each with how they came by it.
func (w *World) seedMasters() {
	if w.MastersSeeded {
		return
	}
	w.MastersSeeded = true
	if w.Martial == nil {
		w.Martial = map[int]*Practice{}
	}
	day := w.Day()
	give := func(a *Actor, key string, level float64, from, how string) {
		if a == nil || a.NPC == nil {
			return
		}
		pr := w.Martial[a.ID]
		if pr == nil {
			pr = newPractice()
			w.Martial[a.ID] = pr
		}
		pr.Level[key], pr.Ceil[key], pr.From[key], pr.Last[key] = level, level, from, day
		pr.History = append(pr.History, "Before: "+how)
		if pr.How == nil {
			pr.How = map[string]string{}
		}
		pr.How[key] = how
	}
	r := e.NewRand(w.Seed*0x5851f42d4c957f2d + 909)
	// the watch has always kept the Lantern Guard
	cap := w.ByName["Captain Rhea Stonehart"]
	give(cap, "lantern", 82+r.Float()*8, "Sergeant Odo Vell", "learnt the Lantern Guard from old Sergeant Vell of the watch, and have kept it twenty years")
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && a != cap && !a.NPC.Dead {
			give(a, "lantern", 25+r.Float()*30, "Captain Rhea Stonehart", "was drilled in the Lantern Guard by Captain Stonehart")
		}
	}
	// a priest who was once a fell monk
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RolePriest && !a.NPC.Dead {
			give(a, "stoneroot", 70+r.Float()*20, "Brother Corwen of the Fells", "spent my youth at the monastery in the High Fells, where Brother Corwen taught me the Stone Root")
			break
		}
	}
	// someone who walked the high road with a sword: not who you'd guess
	var cands []*Actor
	for _, a := range w.Actors {
		if n := a.NPC; n != nil && !n.Dead && n.Role != RoleChild && n.Role != RoleWarden && n.Role != RolePriest && n.Age >= 35 && n.Tr.Brave > 0.5 {
			cands = append(cands, a)
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	if len(cands) > 0 {
		a := cands[r.Intn(len(cands))]
		give(a, "willow", 60+r.Float()*25, "Tam Ferrow", "was a sword for hire on the Kingsbridge road when I was young, and Tam Ferrow, who had it from Ysolde's own pupils, taught me the Willow Step")
		pr := w.Martial[a.ID]
		pr.Secret = map[string]bool{"willow": true} // few here know it
	}
	// the tavern's regulars know how to throw a punch
	for _, a := range w.Actors {
		if n := a.NPC; n != nil && !n.Dead && n.Role != RoleChild && n.Tr.Brave > 0.6 && n.Tr.Social > 0.5 && r.Chance(0.4) {
			give(a, "hearth", 20+r.Float()*40, "the regulars at the Kettle", "picked up Hearth Brawling at the Kettle after closing")
			if pr := w.Martial[a.ID]; pr.Level["hearth"] > 40 {
				pr.How["hearth"] = "learnt to brawl at the Kettle after closing, from the regulars"
			}
		}
	}
	// Ember Veil: no living master in the valley; it survives in books
	w.checkLostStyles()
}

// --------------------------------------------------------------------------
// In the fight: what the styles change

// styleDamageDealt: a multiplier on what a strike does.
func (w *World) styleDamageDealt(a *Actor, heavy bool) float64 {
	s := w.activeStyle(a)
	if s == nil {
		return 1
	}
	m := 1.0 + w.inventedFor(a, "cut")
	if heavy {
		m += w.inventedFor(a, "blow")
	}
	switch s.Key {
	case "lantern":
		m *= 0.85
	case "hearth":
		if heavy && w.tech(a, "hearth", "haymaker") {
			m *= 1.3
		}
	case "willow":
		if a.P != nil && a.P.ArmourValue() > 30 {
			m *= 0.9 // the art doesn't fit heavy mail
		}
	}
	if a.Cb.Riposte > 0 {
		m *= 1.8
	}
	if a.Cb.RollCut > 0 {
		m *= 1.6
	}
	return m
}

// styleDamageTaken: a multiplier on what a blow does to you.
func (w *World) styleDamageTaken(t *Actor) float64 {
	s := w.activeStyle(t)
	if s == nil {
		return 1
	}
	m := 1.0
	switch s.Key {
	case "willow":
		if t.MaxSt > 0 && t.St < t.MaxSt*0.2 {
			m *= 1.25 // out of breath, wide open
		}
	case "lantern":
		if t.HP < t.MaxHP*0.5 && w.tech(t, "lantern", "composure") {
			m *= 0.88
		}
	case "hearth":
		if w.tech(t, "hearth", "tough") {
			m *= 0.9
		}
	case "ember":
		if t.MaxMP > 0 && t.MP < t.MaxMP*0.15 {
			m *= 1.1
		}
	}
	return m
}

// styleBlock: how much of a blocked blow gets through, and its stamina cost.
func (w *World) styleBlock(t *Actor) (through, stamina, knock float64) {
	through, stamina, knock = 0.25, 12, 0.3
	s := w.activeStyle(t)
	if s == nil {
		st, ss := w.shieldBlock(t) // behind a shield (shields.go)
		return through * st, stamina * ss, knock
	}
	switch s.Key {
	case "stoneroot":
		if w.tech(t, "stoneroot", "rooted") {
			through, stamina, knock = 0.15, 8, 0
		}
	case "lantern":
		if w.tech(t, "lantern", "steady") {
			stamina, knock = 7, 0.15
		}
	case "hearth":
		if w.tech(t, "hearth", "clinch") {
			through = 0.2
		}
	}
	through *= 1 - w.inventedFor(t, "guard")
	st, ss := w.shieldBlock(t) // behind a shield (shields.go)
	through, stamina = through*st, stamina*ss
	return
}

// parryWindow: how long after raising your guard a blow is parried.
func (w *World) parryWindow(t *Actor) float64 {
	extra := 0.5 * w.inventedFor(t, "turn")
	if w.tech(t, "stoneroot", "turning") {
		return 0.35 + extra
	}
	return 0.2 + extra
}

// dodgeCost: the wind a roll costs, and its i-frames.
func (w *World) dodgeCost(a *Actor) (st, iframe, dist float64) {
	st, iframe, dist = 18, 0.26, 1
	s := w.activeStyle(a)
	if s == nil {
		return
	}
	switch s.Key {
	case "willow":
		if w.tech(a, "willow", "dance") {
			st = 7
		} else if w.tech(a, "willow", "light") {
			st = 12
		}
		if w.tech(a, "willow", "bend") {
			iframe += 0.1
		}
	case "stoneroot":
		dist = 0.75
	}
	st *= 1 - w.inventedFor(a, "step")
	return
}

// emberTrail: Ash Step: embers where you rolled that burn whatever's close.
func (w *World) emberTrail(a *Actor) {
	w.Emit(a.Map, PMagic, a.X, a.Y-4, 10, 10, 0xff7a30)
	for _, t := range w.Actors {
		if t != a && t.Map == a.Map && !t.Removed && (t.Mon != nil || t.Wild != nil) && dist(t.X, t.Y, a.X, a.Y) < 26 {
			w.Damage(a, t, 3, 0, 0, 0, true)
		}
	}
}

// lanternBash: strike from behind your guard: everyone in front shoved back.
func (w *World) lanternBash(a *Actor) {
	a.St -= 15
	ax, ay := dirVec(a.Dir)
	a.PlayAnim(AnHeavy, HFists, 0.3)
	w.Sound("thwack", a)
	for _, t := range w.Actors {
		if t == a || t.Map != a.Map || t.Removed || t.KO || t.Horse != nil || t.Pet != nil {
			continue
		}
		dx, dy := t.X-a.X, t.Y-a.Y
		d := math.Hypot(dx, dy)
		if d > 44 || d > 6 && (dx*ax+dy*ay)/d < 0.3 {
			continue
		}
		w.Damage(a, t, 3, ax, ay, 320, false)
		w.staggerFoe(t, 0.6)
	}
}

// staggerFoe: knocked off balance for a moment.
func (w *World) staggerFoe(t *Actor, d float64) {
	if t.Mon != nil {
		t.Mon.State, t.Mon.T = MRecover, d
	} else {
		t.Cb.Stun = math.Max(t.Cb.Stun, d)
	}
}

// shieldWall: a Lantern Guard blocking beside someone takes some of it.
func (w *World) shieldWall(t *Actor) float64 {
	p := w.Player
	if p == nil || t == p || p.Map != t.Map || !p.Cb.Block || dist(p.X, p.Y, t.X, t.Y) > 2*TS {
		return 1
	}
	if (t.NPC != nil || t.Pet != nil) && w.tech(p, "lantern", "wall") {
		return 0.7
	}
	return 1
}

// npcDefend: a villager who knows a style blocks, parries or steps aside.
// Returns the damage left, or done when it's turned entirely.
func (w *World) npcDefend(src, t *Actor, dmg, dx, dy float64) (float64, bool) {
	s := w.activeStyle(t)
	if s == nil || t.KO {
		if d, ok := w.npcShieldTurn(t, dmg); ok {
			return d, false // turned on a shield, style or none (shields.go)
		}
		return dmg, false
	}
	l := w.styleLevel(t, s.Key) * w.fitness(t)
	r := w.amb()
	switch s.Key {
	case "willow":
		if r.Chance(l / 220) {
			w.moveBy(t, -dy*18, dx*18) // a step aside
			w.Float(t.Map, t.X, t.Y-36, "dodged", 0xc0e0ff)
			return 0, true
		}
	case "stoneroot", "lantern", "hearth":
		if r.Chance(l / 170) {
			w.Sound("block", t)
			w.Float(t.Map, t.X, t.Y-36, "blocked", 0xc0e0ff)
			if s.Key == "stoneroot" && l >= 40 {
				t.Cb.Riposte = 0.8
			}
			if s.Key == "stoneroot" && l >= 20 && r.Chance(0.3) && src != nil {
				w.staggerFoe(src, 0.7) // turned aside and off balance
			}
			return dmg * 0.25, false
		}
	case "ember":
		if r.Chance(l/220) && src != nil {
			w.Damage(t, src, 4, -dx, -dy, 40, true)
		}
	}
	return dmg, false
}

// npcStyleStrike: a villager's blow, by their training.
func (w *World) npcStyleStrike(a *Actor) float64 {
	s := w.activeStyle(a)
	if s == nil {
		return 1
	}
	m := 1 + w.styleLevel(a, s.Key)*w.fitness(a)/150
	if s.Key == "lantern" {
		m *= 0.85
	}
	if a.Cb.Riposte > 0 {
		m *= 1.6
		a.Cb.Riposte = 0
	}
	return m
}
