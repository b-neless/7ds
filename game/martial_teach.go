package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Finding a teacher, the villagers' own training, sparring as a lesson,
// the written record of a lost art, and the journal's Arts page.

// --------------------------------------------------------------------------
// Who knows what, and who'd tell you

// openly: someone whose art is no secret (the watch drill in the square,
// the priest's past is known, the tavern regulars brag).
func (w *World) openly(a *Actor, key string) bool {
	pr := w.practiceOf(a)
	return pr != nil && !pr.Secret[key]
}

// heardOf: the player has been told who practises a style, or seen it.
func (w *World) heardOf(a *Actor, key string) bool {
	pr := w.Player.P.Martial
	return pr != nil && pr.Heard[key+":"+a.Name] != ""
}

func (w *World) hear(key string, who *Actor, how string) bool {
	pr := w.ensurePractice(w.Player)
	if pr.Heard == nil {
		pr.Heard = map[string]string{}
	}
	k := key
	if who != nil {
		k = key + ":" + who.Name
	}
	if pr.Heard[k] != "" {
		return false
	}
	pr.Heard[k] = how
	if pr.Heard[key] == "" {
		pr.Heard[key] = how
	}
	return true
}

// AskAboutTeachers: "Who could teach me to fight?"
func (w *World) AskAboutTeachers(npc *Actor) string {
	p := w.Player
	n := npc.NPC
	var says []string
	var newRumour []string
	// themselves first
	if pr := w.practiceOf(npc); pr != nil {
		for _, s := range Styles {
			if pr.Level[s.Key] < 40 {
				continue
			}
			if pr.Secret[s.Key] && n.R(p.ID).Aff < 35 {
				continue // not to a stranger
			}
			if w.hear(s.Key, npc, firstName(npc.Name)+" told you themselves") {
				newRumour = append(newRumour, fmt.Sprintf("%s knows the %s.", npc.Name, s.Name))
			}
			if pr.Secret[s.Key] {
				says = append(says, fmt.Sprintf("\"Keep this to yourself: I %s. I could show you the %s.\"", pr.historyLine(s.Key), s.Name))
			} else {
				says = append(says, fmt.Sprintf("\"I could teach you a bit of the %s myself.\"", s.Name))
			}
		}
	}
	// others they know of
	for _, s := range Styles {
		for _, t := range w.teachersOf(s.Key) {
			if t == npc || len(says) >= 3 {
				continue
			}
			tp := w.practiceOf(t)
			close := n.R(t.ID).Aff >= 50 || n.R(t.ID).Family
			if tp.Secret[s.Key] && !close {
				continue // few here know it
			}
			if w.hear(s.Key, t, firstName(npc.Name)+" told you") {
				newRumour = append(newRumour, fmt.Sprintf("%s practises the %s.", t.Name, s.Name))
			}
			if tp.Secret[s.Key] {
				says = append(says, fmt.Sprintf("\"Don't say I told you, but %s %s.\"", firstName(t.Name), tp.historyLine(s.Key)))
			} else {
				says = append(says, fmt.Sprintf("\"%s knows the %s. %s\"", t.Name, s.Name, w.teacherNote(t, s)))
			}
		}
	}
	// the art nobody here knows
	if len(says) < 3 && n.Tr.Curious > 0.5 {
		for _, s := range Styles {
			if len(w.teachersOf(s.Key)) == 0 {
				w.hear(s.Key, nil, firstName(npc.Name)+" told you of it")
				says = append(says, fmt.Sprintf("\"There was the %s, once. Nobody living here knows it. They say it's still in books, if you can find one.\"", s.Name))
				break
			}
		}
	}
	for _, t := range newRumour {
		w.martialRumour(t, firstName(npc.Name)+" told you")
	}
	if len(says) == 0 {
		return pickAmb(w, "\"Fight? Can't help you there.\"", "\"Ask the watch. They're the fighters.\"", "\"No idea. Try the tavern.\"")
	}
	return strings.Join(says, " ")
}

func (w *World) martialRumour(text, how string) {
	pd := w.Player.P
	for _, r := range pd.Rumours {
		if r.Text == text {
			return
		}
	}
	pd.Rumours = append(pd.Rumours, RumourNote{Ev: -1, Day: w.Day(), Text: text, How: how})
	if len(pd.Rumours) > maxRumours {
		pd.Rumours = pd.Rumours[len(pd.Rumours)-maxRumours:]
	}
}

// historyLine: how someone came by a style, in their own words.
func (pr *Practice) historyLine(key string) string {
	if pr.How != nil && pr.How[key] != "" {
		return pr.How[key]
	}
	return "learnt it a long time ago"
}

// teacherNote: what folk say of a teacher's way.
func (w *World) teacherNote(t *Actor, s *StyleDef) string {
	switch s.Philosophy {
	case "discipline":
		return "Strict. Won't teach anyone who can't keep their temper."
	case "protection":
		return "Teaches anyone who'd use it to keep folk safe."
	case "coin":
		return "Wants paying, mind."
	case "company":
		return "Buy a round and you'll learn plenty."
	case "fire":
		return "Only to the fire-touched."
	}
	return ""
}

// lessonOffers: the styles this person might teach you, as far as you know.
func (w *World) lessonOffers(npc *Actor) []*StyleDef {
	var out []*StyleDef
	pr := w.practiceOf(npc)
	if pr == nil || npc.Sleeping || npc.NPC == nil || npc.NPC.Dead {
		return nil
	}
	for _, s := range Styles {
		if pr.Level[s.Key] >= 40 && (w.openly(npc, s.Key) || w.heardOf(npc, s.Key)) {
			out = append(out, s)
		}
	}
	return out
}

// --------------------------------------------------------------------------
// The villagers' own training

// martialNPCDay: masters keep their hand in, the watch drills under the
// captain, children learn from a parent who knows an art, and now and
// then someone takes it up from a friend who'll teach them. That's how
// the valley's later masters come to be.
func (w *World) martialNPCDay() {
	if w.Martial == nil {
		return
	}
	r := e.NewRand(w.Seed*0x2545f4914f6cdd1d + uint64(w.Day())*7919 + 17)
	day := w.Day()
	for _, id := range sortedIntKeys(w.Martial) {
		pr := w.Martial[id]
		a := w.actorByID(id)
		if a == nil || a.NPC == nil || a.NPC.Dead {
			continue
		}
		for _, s := range Styles {
			if pr.Level[s.Key] >= 20 && r.Chance(0.3+a.NPC.Tr.Diligent*0.5) {
				w.practise(a, s.Key, 0.05) // keeping their hand in
			}
		}
	}
	// students: wardens under the captain, children under a parent, friends
	var people []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.Kind == KNPC {
			people = append(people, a)
		}
	}
	for _, a := range people {
		n := a.NPC
		if n.Age < 10 || n.Sick != nil || n.Injured {
			continue
		}
		var teacher *Actor
		var style *StyleDef
		if pr := w.practiceOf(a); pr != nil {
			// carry on with the teacher they have
			for _, s := range Styles {
				if t := w.ByName[pr.From[s.Key]]; t != nil && t.NPC != nil && !t.NPC.Dead && pr.Ceil[s.Key] < 100 {
					teacher, style = t, s
					break
				}
			}
		}
		if teacher == nil {
			for _, pid := range n.Parents {
				par := w.actorByID(pid)
				if par == nil || par.NPC == nil || par.NPC.Dead {
					continue
				}
				for _, s := range Styles {
					if w.styleLevel(par, s.Key) >= 40 && w.aptitude(a, s.Key) > 0.9 {
						teacher, style = par, s
						break
					}
				}
				if teacher != nil {
					break
				}
			}
		}
		if teacher == nil && n.Age >= 16 && n.Tr.Brave > 0.55 && r.Chance(0.01) {
			for _, s := range Styles {
				for _, t := range w.teachersOf(s.Key) {
					if t != a && n.R(t.ID).Aff >= 40 && !s.needsAffin {
						teacher, style = t, s
						break
					}
				}
				if teacher != nil {
					break
				}
			}
		}
		if teacher == nil || style == nil || !r.Chance(0.35) {
			continue
		}
		tp := w.practiceOf(teacher)
		pr := w.ensurePractice(a)
		if pr.From[style.Key] == "" {
			pr.From[style.Key] = teacher.Name
			if pr.How == nil {
				pr.How = map[string]string{}
			}
			pr.How[style.Key] = "learnt it from " + teacher.Name
			pr.note(day, fmt.Sprintf("began %s under %s", style.Name, teacher.Name))
			if tp.Taught == nil {
				tp.Taught = map[string][]string{}
			}
			tp.Taught[style.Key] = append(tp.Taught[style.Key], a.Name)
			if teacher.NPC.R(a.ID).Kin == "" {
				teacher.NPC.R(a.ID).Kin = "student"
			}
		}
		pr.Ceil[style.Key] = math.Max(pr.Ceil[style.Key], math.Min(teachingCeil(tp.Level[style.Key]), pr.Ceil[style.Key]+1.5))
		pr.Lessons[style.Key]++
		w.practise(a, style.Key, 0.6)
	}
}

// --------------------------------------------------------------------------
// Sparring as a lesson

// sparLesson: a bout teaches both, more than drill; your teacher tells you
// what they saw.
func (w *World) sparLesson(p, npc *Actor, won bool) {
	if s := w.activeStyle(npc); s != nil {
		w.practise(npc, s.Key, 0.3)
	}
	s := w.activeStyle(p)
	if s == nil {
		return
	}
	w.practise(p, s.Key, 0.8)
	pr := w.practiceOf(p)
	if pr.From[s.Key] != npc.Name {
		return
	}
	tp := w.practiceOf(npc)
	if tp != nil {
		if tp.Trust == nil {
			tp.Trust = map[int]float64{}
		}
		tp.Trust[p.ID] = math.Min(1, tp.Trust[p.ID]+0.03)
	}
	l := pr.Level[s.Key]
	var line string
	switch {
	case p.St < p.MaxSt*0.25:
		line = "\"You ran out of wind. Work on that before anything else.\""
	case won && l > w.styleLevel(npc, s.Key)*0.8:
		line = "\"That's the " + s.Name + " as it should be. I'd have had trouble holding you off with my full strength.\""
	case won:
		line = "\"You won, but your form went to pieces at the end. Again tomorrow.\""
	case l < 15:
		line = "\"Don't rush. Get the basics into your bones first.\""
	default:
		line = "\"Your timing's better. Your footwork isn't, yet.\""
	}
	npc.Say(line, 4)
	w.Toast(firstName(npc.Name)+", after the bout: "+line, 0xffe0a0)
}

// --------------------------------------------------------------------------
// The written record of the Ember Veil

func init() {
	Items[IEmberTreatise] = &ItemDef{Name: "Cinderhand's treatise", Cat: CatMisc, Price: 60, Desc: "A scorched copy of Maelis Cinderhand's forms of the Ember Veil. A book teaches what the forms are, not how to do them."}
	finishItems(IEmberTreatise)
}

func paintTreatiseIcon(m *Img, id ItemID) bool {
	if id != IEmberTreatise {
		return false
	}
	m.FillRect(3, 2, 10, 12, e.Hex(0x3a2a22))
	m.FillRect(4, 3, 8, 10, e.Hex(0x5a3a2a))
	m.FillRect(12, 3, 1, 10, e.Hex(0xe8d8b0))
	m.FillCircle(8, 8, 2, e.Hex(0xff8a30))
	return true
}

const treatisePrice = 60

// caravanHasTreatise: the caravan master turns one up now and then.
func (w *World) caravanHasTreatise() bool {
	p := w.Player
	if p.Inv.Count(IEmberTreatise) > 0 {
		return false
	}
	if pr := p.P.Martial; pr != nil && pr.Read["ember"] {
		return false
	}
	return e.Rnd01(w.today1(), int(w.Seed&0xffff), 51) < 0.35
}

func (w *World) BuyTreatise(seller *Actor) string {
	p := w.Player
	if p.Coins < treatisePrice {
		return fmt.Sprintf("%d gold for the book. It's old and it's rare.", treatisePrice)
	}
	p.Coins -= treatisePrice
	seller.Coins += treatisePrice
	p.Inv.Add(IEmberTreatise, 1)
	w.hear("ember", nil, "a treatise from the caravan")
	return "Came out of a Dominion fire-school, they say. Half the pages are scorched. Don't read it near the hay."
}

// ReadTreatise: an evening with the book: you learn what the forms are.
// Only someone with the fire in them can make anything of it.
func (g *Game) ReadTreatise() string {
	w := g.W
	p := w.Player
	pr := w.ensurePractice(p)
	if pr.Read == nil {
		pr.Read = map[string]bool{}
	}
	w.hear("ember", nil, "Cinderhand's treatise")
	if p.P.Aff != AffEmber {
		pr.Read["ember"] = true
		return "You read it through. The forms are clear enough on the page, but every one begins with the fire inside you, and there's none in you."
	}
	g.SkipTime(w.Clock+120, "You read Cinderhand's treatise...", func() {
		if !pr.Read["ember"] {
			pr.Read["ember"] = true
			pr.Ceil["ember"] = math.Max(pr.Ceil["ember"], 30) // the book takes you as far as its forms go
			if pr.From["ember"] == "" {
				pr.From["ember"] = "Cinderhand's treatise"
				pr.note(w.Day(), "began the Ember Veil from Cinderhand's treatise")
			}
			w.practise(p, "ember", 5)
		}
	})
	return "Two hours over the scorched pages. You know what the Ember Veil's first forms are. Doing them is another thing: the training post."
}

// --------------------------------------------------------------------------
// The journal's Arts page

// artsRows: the styles you practise or have heard of.
func (w *World) artsStyles() []*StyleDef {
	pr := w.Player.P.Martial
	var out []*StyleDef
	for _, s := range Styles {
		if pr != nil && (pr.Level[s.Key] > 0 || pr.Heard[s.Key] != "" || pr.Ceil[s.Key] > 0) {
			out = append(out, s)
		}
	}
	return out
}

func (w *World) artsRows() []string {
	var r []string
	pr := w.Player.P.Martial
	for _, s := range w.artsStyles() {
		if l := pr.Level[s.Key]; l > 0 {
			r = append(r, fmt.Sprintf("%s: %s", s.Name, rankOf(l)))
		} else {
			r = append(r, s.Name+": heard of it")
		}
	}
	if len(r) == 0 {
		r = append(r, "(no fighting arts: ask who might teach you)")
	}
	return r
}

// chooseStyle: fight in this style when what you hold suits it (again to
// go back to letting your hands decide).
func (w *World) chooseStyle(i int) string {
	ss := w.artsStyles()
	if i < 0 || i >= len(ss) {
		return ""
	}
	s := ss[i]
	pr := w.Player.P.Martial
	switch {
	case pr.Stance == s.Key:
		pr.Stance = ""
		return "You'll fight in whichever art suits what you're holding."
	case pr.Level[s.Key] < 5:
		return "You don't know enough of the " + s.Name + " to fight in it."
	}
	pr.Stance = s.Key
	if !s.fits(w.Player) {
		return fmt.Sprintf("You'll fight in the %s when you can. Not with what you're holding: it wants %s.", s.Name, s.Weapons)
	}
	return "You'll fight in the " + s.Name + "."
}

// techWord: how reliably a technique comes off for you.
func techWord(l, need float64) string {
	c := math.Min(1, (l-need+4)/14)
	switch {
	case c >= 1:
		return "every time"
	case c >= 0.6:
		return "usually"
	case c >= 0.3:
		return "sometimes"
	}
	return "now and then"
}

func (w *World) drawArts(fb *Img, sel, dx int) {
	ss := w.artsStyles()
	if sel >= len(ss) {
		fb.Text(dx, 72, "Fighting arts are learnt from people who know them.", uiInk2, 1)
		fb.Text(dx, 84, "Ask about: someone will know who practises what.", uiInk2, 1)
		return
	}
	s := ss[sel]
	p := w.Player
	pr := p.P.Martial
	l, c := pr.Level[s.Key], pr.Ceil[s.Key]
	y := 70
	line := func(t string, col uint32) {
		for _, ln := range e.Wrap(t, 296) {
			fb.Text(dx, y, ln, col, 1)
			y += 10
		}
	}
	line(s.Name, uiSel)
	if s.Founded > 0 {
		line(fmt.Sprintf("Founded by %s in %s, %d years ago. With %s.", s.Founder, s.Origin, s.Founded, s.Weapons), uiInk2)
	} else {
		line(fmt.Sprintf("From %s. With %s.", s.Origin, s.Weapons), uiInk2)
	}
	line(s.Lore, uiInk)
	line("Good at: "+s.Strength+".", uiInk)
	line("Weak at: "+s.Weakness+".", uiInk)
	y += 3
	if l > 0 {
		bar := int(l * 1.2)
		fb.FillRect(dx, y, 120, 5, e.Hex(0x4a3a2a))
		fb.FillRect(dx, y, bar, 5, e.Hex(0xe0b050))
		if c > l {
			fb.FillRect(dx+int(c*1.2), y-1, 1, 7, e.Hex(0xf0e0c0))
		}
		fb.Text(dx+126, y-2, rankOf(l), uiSel, 1)
		y += 9
		from := pr.From[s.Key]
		if from != "" {
			line("Taught by "+from+".", uiInk2)
		}
		if l >= c {
			line("You're past what you've been taught: what comes now, you find yourself.", uiInk2)
		}
		if !s.fits(p) {
			line("Not with what you're holding.", 0xc05040)
		} else if w.activeStyle(p) == s {
			line("You fight in this.", 0x80c060)
		}
	} else {
		line("You've heard of it: "+pr.Heard[s.Key]+".", uiInk2)
	}
	y += 2
	for _, t := range s.Techniques {
		switch {
		case knowsTech(l, t):
			line(fmt.Sprintf("%s: comes off %s. %s", t.Name, techWord(l*w.fitness(p), t.Level), t.Desc), uiInk)
		case c >= t.Level:
			line(t.Name+": shown to you, not yet in your hands.", uiInk2)
		case w.StyleLost[s.Key] < t.Level:
			line(t.Name+": nobody living knows it.", 0xa08070)
		default:
			line("(a technique you haven't been shown)", uiInk2)
		}
	}
	// who practises it, as far as you know
	var who []string
	for _, a := range w.styleMasters(s.Key) {
		if w.heardOf(a, s.Key) || w.openly(a, s.Key) && w.Player.P.Codex["npc:"+a.Name] {
			who = append(who, firstName(a.Name))
		}
	}
	if len(who) > 0 {
		sort.Strings(who)
		line("Known to practise it: "+strings.Join(who, ", ")+".", uiInk2)
	}
	fb.Text(dx, 318, "Choose a style to fight in it when you can.", uiInk2, 1)
}

// --------------------------------------------------------------------------
// A master's death

// mournMasters: when someone who taught dies, their students keep what
// they learnt and no more; what was shown but not yet in hand survives as
// a fragment, and the deepest thing the master knew that the best student
// doesn't becomes that student's ambition to work out.
func (w *World) mournMasters() {
	for _, id := range sortedIntKeys(w.Martial) {
		pr := w.Martial[id]
		a := w.actorByID(id)
		if pr.Mourned || a == nil || a.NPC == nil || !a.NPC.Dead {
			continue
		}
		pr.Mourned = true
		for _, s := range Styles {
			names := pr.Taught[s.Key]
			if len(names) == 0 {
				continue
			}
			// the master's last technique the students hadn't got
			var final *TechDef
			for i := range s.Techniques {
				if pr.Level[s.Key] >= s.Techniques[i].Level {
					final = &s.Techniques[i]
				}
			}
			for _, nm := range names {
				st := w.ByName[nm]
				if st == nil {
					continue
				}
				sp := w.practiceOf(st)
				if sp == nil {
					continue
				}
				fragment := ""
				if final != nil && sp.Level[s.Key] < final.Level {
					fragment = final.Name
				}
				sp.note(w.Day(), fmt.Sprintf("%s died; I keep what they taught me of the %s", firstName(a.Name), s.Name))
				if st == w.Player {
					msg := fmt.Sprintf("%s is dead. What they taught you of the %s is yours to keep; the rest went with them.", a.Name, s.Name)
					if fragment != "" {
						msg += fmt.Sprintf(" They'd begun to show you %s: you have only a fragment of it now.", fragment)
					}
					w.Toast(msg, 0xd0c0ff)
					continue
				}
				if st.NPC != nil && !st.NPC.Dead && fragment != "" && (st.NPC.Ambition == "" || sp.Level[s.Key] >= 30) {
					// a committed student makes it their life's work
					st.NPC.Ambition = fmt.Sprintf("work out %s, the %s technique %s never finished teaching them", fragment, s.Name, firstName(a.Name))
				}
			}
		}
	}
}
