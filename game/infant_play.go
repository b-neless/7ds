package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Playing a baby (BIRTH §19, §41-57, §84-89, §155-162). A newborn can't
// walk, fight, open the bag or speak; what you can do is what a baby can:
// cry (someone who hears will come), look at what's in front of you,
// reach out (to a face, a toy, whatever's near), babble, and rest. The
// movement keys turn your head and let you look about from where you're
// held; once you can crawl they move you, slowly, and later you toddle.
// Every adult action is refused where it's carried out (can(), in
// lifestage.go), not just hidden. Speech around you comes through as
// sounds at first and more and more words as you hear them; the first
// words you say are words you've heard, often.

// infantActions: the action bar, by what a little one can do now.
func (w *World) infantActions() []string {
	acts := []string{"Cry", "Look", "Reach", "Babble", "Rest"}
	p := w.Player
	if w.can(p, CapWords) {
		acts[3] = "Talk"
	}
	return acts
}

// updateInfant: a baby's turn.
func (g *Game) updateInfant(dt float64, modal bool) {
	w := g.W
	a := w.Player
	in := g.In
	if modal {
		return
	}
	c := w.ensureCare(a)
	// look about, or (when able, and not held) crawl or toddle
	mx, my := in.MoveVector()
	a.Moving = false
	carried := a.CarriedBy != nil
	if mx != 0 || my != 0 {
		l := math.Hypot(mx, my)
		a.Dir = dirFromVec(mx, my)
		switch {
		case !carried && !c.Cradle && w.can(a, CapCrawl) && !a.Sleeping:
			speed := a.Speed * 0.28
			if w.can(a, CapWalk) {
				speed = a.Speed * 0.55
			}
			w.movePlayer(a, mx/l*speed*dt, my/l*speed*dt)
			a.Moving = true
			w.tryCap(a, CapWalk, dt*0.0004)
			w.tryCap(a, CapStand, dt*0.0004)
		case !carried && w.ageYears(a) > 0.25*growScale(a) && !a.Sleeping:
			// trying to get going: on the floor, a roll and a scoot, a
			// little way at a time; every try brings crawling nearer
			if !c.Cradle {
				w.movePlayer(a, mx/l*a.Speed*0.07*dt, my/l*a.Speed*0.07*dt)
				a.Moving = true
			}
			w.tryCap(a, CapSit, dt*0.0008)
			w.tryCap(a, CapCrawl, dt*0.0008)
		}
		g.lookX = e.Approach(g.lookX, mx/l*40, dt*90)
		g.lookY = e.Approach(g.lookY, my/l*30, dt*90)
	} else {
		g.lookX = e.Approach(g.lookX, 0, dt*60)
		g.lookY = e.Approach(g.lookY, 0, dt*60)
	}
	if a.Moving {
		a.SetAnim(AnWalk, HNone)
	} else {
		a.SetAnim(AnIdle, HNone)
	}
	if w.Tick%30 == 0 && !a.Sleeping {
		w.revealNear(a, 4+int(math.Min(8, w.ageYears(a)*4))) // what a baby has seen of the world (BIRTH §94-96)
	}
	acts := w.infantActions()
	for i := range acts {
		if in.Pressed(hotActions[i]) {
			in.Consume(hotActions[i])
			if msg := w.infantDo(acts[i]); msg != "" {
				w.Toast(msg, 0xf0e0d0)
			}
		}
	}
	if sayKeyed(in) {
		in.Text = in.Text[:0]
		if w.can(a, CapWords) {
			w.Toast(keyText("Words come one at a time yet: say them with {Babble}."), 0xc8c0b0)
		} else {
			w.Toast(keyText("No words come yet, only sounds. Babble ({Babble}); people answer, and words come."), 0xc8c0b0)
		}
	}
	// what isn't for babies is refused where it would happen
	for _, act := range []e.Action{e.AAttack, e.ACast, e.ACast2, e.ACast3, e.ABlock, e.ADodge, e.AJump, e.ABuild, e.AUse, e.AInteract, e.AGesture, e.AGrip, e.AWhistle, e.ARacePower, e.ASneak, e.AInsight, e.AHot6, e.AHot7, e.AHot8, e.AHot9, e.AHot10} {
		if in.Pressed(act) {
			in.Consume(act)
			if msg := w.infantRefusal(act); msg != "" {
				w.Toast(msg, 0xc8c0b0)
			}
		}
	}
}

// infantRefusal: why a little one can't (by the action asked for).
func (w *World) infantRefusal(act e.Action) string {
	p := w.Player
	switch act {
	case e.AAttack, e.ABlock, e.ADodge:
		return "You wave your fists. That's as much fighting as you can do."
	case e.ACast, e.ACast2, e.ACast3:
		return "Nothing happens. You're a baby."
	case e.AJump:
		if !w.can(p, CapJump) {
			return "Your legs aren't ready for that."
		}
	case e.AUse:
		return "You've no hands for using things yet."
	case e.AGrip:
		return "Your fingers close on nothing. Holding on comes later."
	case e.AWhistle:
		return "You blow a bubble. That's not a whistle yet."
	case e.ARacePower:
		return "Whatever your people can do, it's a long way off yet."
	case e.ASneak:
		return "You go where you're taken."
	case e.AGesture:
		return "You wave your arms. Someone may take it to mean you want picking up."
	case e.AHot6, e.AHot7, e.AHot8, e.AHot9, e.AHot10:
		return keyText("What a baby can do is on {Cry} to {Rest}: cry, look, reach, babble, rest.")
	case e.AInsight:
		return "You stare, very hard. Faces are what you read for now."
	case e.ABuild:
		return "Not for a long while yet."
	case e.AInteract:
		return "You can't reach. Try reaching ({Reach})."
	}
	return ""
}

// infantDo: one of the baby's own actions.
func (w *World) infantDo(what string) string {
	p := w.Player
	c := w.ensureCare(p)
	switch what {
	case "Cry":
		c.Asked = 6
		if p.Sleeping {
			p.Sleeping = false
		}
		w.careCrying(p, c)
		return ""
	case "Look":
		return w.babyLook(p)
	case "Reach":
		return w.babyReach(p)
	case "Babble", "Talk":
		return w.babble(p)
	case "Rest":
		if p.Sleeping {
			p.Sleeping = false
			return "You open your eyes."
		}
		if c.Energy > 75 {
			return "You close your eyes, but you're wide awake."
		}
		p.Sleeping = true
		return "You drift off to sleep. (The time menu, {Time}, lets time pass faster, as it does for anyone.)"
	}
	return ""
}

// babyLook: what's in front of you, as a baby knows it.
func (w *World) babyLook(p *Actor) string {
	if p.Sleeping {
		return "Your eyes are closed."
	}
	fx, fy := dirVec(p.Dir)
	var best *Actor
	bd := 5.5 * TS
	for _, a := range w.Actors {
		if a == p || a.Map != p.Map || a.Removed || a == p.CarriedBy {
			continue
		}
		dx, dy := a.X-p.X, a.Y-p.Y
		d := math.Hypot(dx, dy)
		if d < bd && (d < 12 || (dx*fx+dy*fy)/d > 0.3) {
			best, bd = a, d
		}
	}
	if best == nil {
		if cr := p.CarriedBy; cr != nil {
			w.grewFamiliar(p, cr, 0.01)
			return "You look up at " + w.babyNameFor(p, cr) + "."
		}
		if !p.Map.Indoor {
			w.firstSight(p, "sky", "the sky, so big and bright")
			return "Light, and the sky, and moving shapes."
		}
		return "The ceiling, and shadows moving on it."
	}
	switch {
	case best.Horse != nil:
		w.firstSight(p, "horse", "a horse")
		return "Something huge, warm-smelling, with a long face. It snorts."
	case best.Pet != nil || best.Wild != nil:
		w.firstSight(p, "animal", "an animal up close")
		return "A little animal! It moves, and you can't look away."
	case best.NPC != nil || best.P != nil:
		w.grewFamiliar(p, best, 0.005)
		if best.NPC != nil {
			best.NPC.R(p.ID).Fam = math.Min(100, best.NPC.R(p.ID).Fam+1)
			if best.BubbleT <= 0 && !best.Sleeping && w.amb().Chance(0.5) {
				best.Say(pickAmb(w, "Hello there!", "Who's this, then?", "*waves*", "Look at you!"), 2)
			}
		}
		return "You look at " + w.babyNameFor(p, best) + "."
	}
	return ""
}

// babyNameFor: what you know someone as (only what you've learnt).
func (w *World) babyNameFor(p, x *Actor) string {
	d := w.devOf(p)
	if hasStr(d.Words, firstName(x.Name)) {
		return firstName(x.Name)
	}
	if w.isParentOf(x, p) {
		term := "Papa"
		if x.ID == p.P.Parents[0] {
			term = "Mama"
		}
		if hasStr(d.Words, term) {
			return term
		}
	}
	switch f := d.Familiar[x.ID]; {
	case f > 0.6:
		return "a face you know well"
	case f > 0.25:
		return "a face you've seen before"
	}
	return "a stranger's face"
}

// firstOuting: the first time a little one is carried out of doors
// (BIRTH §96): the carrier makes a moment of it, showing them the sky and
// their own place; it's kept with the day, and remembered by both.
func (w *World) firstOuting(p *Actor) {
	if p.Map == nil || p.Map.Indoor || p.Map.Under {
		return
	}
	d := w.devOf(p)
	if _, ok := d.Seen["outdoors"]; ok || w.BuildingAt(p.Map, p.X, p.Y) != nil {
		return // (inside a house in the street is still indoors)
	}
	where := "home"
	if lp := w.livePlaceOf(p.Map); lp != nil {
		where = lp.Name
	} else if p.Map == w.Over {
		where = "the valley"
	}
	if cr := p.CarriedBy; cr != nil && cr.NPC != nil {
		cr.Say(pickAmb(w, "Look! That's the sky. And this is "+where+". All of it.", "Out we go. Feel the air? That's outside.", "There. The whole wide world, little one."), 4)
		w.hearLine(p, cr, cr.Bubble, 2)
	}
	w.firstSight(p, "outdoors", "out of doors, under the sky")
	w.rememberChildhood(p, carrierID(p), "carried out of doors for the first time, under the sky, by")
}

func carrierID(p *Actor) int {
	if p.CarriedBy != nil {
		return p.CarriedBy.ID
	}
	return 0
}

// firstSight: the first time you see something (kept, with the date).
func (w *World) firstSight(p *Actor, key, what string) {
	d := w.devOf(p)
	if _, ok := d.Seen[key]; ok {
		return
	}
	d.Seen[key] = w.dayIndex() + 1
	if cr := p.CarriedBy; cr != nil && cr.NPC != nil {
		cr.NPC.Remember(w, MemChild, p.ID, 0.5, fmt.Sprintf("showed %s %s for the first time", firstName(p.Name), what))
	}
}

// babyReach: reach out to what's nearest: a face, a toy, a thing.
func (w *World) babyReach(p *Actor) string {
	if p.Sleeping {
		return ""
	}
	if !w.can(p, CapHold) {
		if cr := p.CarriedBy; cr != nil {
			w.grewFamiliar(p, cr, 0.01)
			w.ensureCare(p).Comfort = math.Min(100, w.ensureCare(p).Comfort+3)
			return "Your hand bumps " + w.babyNameFor(p, cr) + "'s chin. They smile."
		}
		return "Your arms wave about. They don't do what you want yet."
	}
	if cr := p.CarriedBy; cr != nil {
		w.grewFamiliar(p, cr, 0.02)
		w.ensureCare(p).Comfort = math.Min(100, w.ensureCare(p).Comfort+5)
		if cr.NPC != nil && cr.BubbleT <= 0 {
			cr.Say(pickAmb(w, "Ow! That's my nose!", "Got me, did you?", "Hello, you."), 2)
		}
		return "You grab a fistful of " + w.babyNameFor(p, cr) + "'s hair. They laugh."
	}
	if msg := w.toddlerGetsIn(p); msg != "" {
		return msg // into the pantry, the shelf, the chest (BIRTH §102)
	}
	// a toy near you on the floor
	for _, o := range p.Map.Objects {
		if o.Kind == OItem && dist(o.X, o.Y, p.X, p.Y) < 1.5*TS && !o.Hidden {
			for _, id := range []ItemID{ItemID(o.Var), firstItem(o.Items)} { // (put down: its kind is Var)
				if id == ICarving {
					w.ensureCare(p).Comfort = math.Min(100, w.ensureCare(p).Comfort+8)
					w.tryCap(p, CapHold, 0.02)
					return "You get hold of the little wooden animal and chew on it."
				}
			}
		}
	}
	w.tryCap(p, CapCrawl, 0.01)
	return "You reach for something just too far away."
}

// babble: sounds, and in time words you've heard.
func (w *World) babble(p *Actor) string {
	if p.Sleeping {
		return ""
	}
	d := w.devOf(p)
	say := pickAmb(w, "Ba-ba-ba.", "Mmm... ah!", "Goo.", "Da!", "Ah-ah-ah.", "Bwah.")
	if w.can(p, CapWords) && len(d.Words) > 0 {
		word := w.bestWord(p)
		if word != "" {
			say = word + "!"
			if !hasStr(d.Said, word) {
				d.Said = append(d.Said, word)
				if len(d.Said) == 1 {
					w.milestoneWitnessed(p, CapWords)
				}
			}
		}
	}
	p.Say(say, 2)
	w.Sound("coo", p)
	w.tryCap(p, CapWords, 0.01)
	// someone near answers, and that's how words are learnt
	for _, x := range w.Actors {
		if x.NPC != nil && !x.Sleeping && x.Map == p.Map && dist(x.X, x.Y, p.X, p.Y) < 5*TS && x.BubbleT <= 0 {
			if w.isParentOf(x, p) {
				term := "Papa"
				if x.ID == p.P.Parents[0] {
					term = "Mama"
				}
				x.Say(pickAmb(w, "Say "+term+"! "+term+"!", "Is that right? Is it?", "Clever "+firstName(p.Name)+"!"), 2.5)
				w.hearLine(p, x, x.Bubble, 3)
			} else if w.amb().Chance(0.5) {
				x.Say(pickAmb(w, "Listen to you!", "Ba-ba to you too.", "*smiles*"), 2)
			}
			break
		}
	}
	return ""
}

// bestWord: the word you'd say: the one you've heard most that you know.
func (w *World) bestWord(p *Actor) string {
	d := w.devOf(p)
	if len(d.Words) == 0 {
		return ""
	}
	// Mama and Papa first, as children everywhere say them
	for _, t := range []string{"Mama", "Papa"} {
		if hasStr(d.Words, t) && !hasStr(d.Said, t) {
			return t
		}
	}
	h := hash01(fmt.Sprintf("word%d:%.0f", p.ID, w.Clock))
	return d.Words[int(h*float64(len(d.Words)))%len(d.Words)]
}

// firstWords: the words a little one can pick up first.
var firstWords = []string{"Mama", "Papa", "milk", "up", "no", "yes", "more", "look", "bird", "horse", "cat", "dog", "bread", "water", "sleep", "bath", "hot", "good", "there"}

// hearLine: a line spoken near the baby: a little more of the tongue, and
// the words in it, heard (weight: speech meant for them counts for more).
func (w *World) hearLine(p, x *Actor, line string, weight float64) {
	if p.Sleeping || line == "" {
		return
	}
	d := w.devOf(p)
	if d.Practice == nil {
		d.Practice = map[string]float64{}
	}
	// understanding grows with hearing, as far as age lets it: of the
	// tongue they hear it in (their place's own: WORLD BIRTH §18)
	age := w.ageYears(p)
	cap := math.Min(1, 0.05+age/(4*growScale(p)))
	lang := common
	if x != nil && x.NPC != nil {
		lang = w.spokenTo(x, p)
	}
	cur := w.profOf(p, lang)
	if p.P.Langs == nil {
		p.P.Langs = map[string]float64{}
	}
	if cur < cap {
		p.P.Langs[lang] = math.Min(cap, cur+0.0006*weight*(1-cur))
	}
	// the words in it
	for _, wd := range strings.Fields(line) {
		wd = strings.Trim(wd, ".,!?\"'*()")
		if wd == "" {
			continue
		}
		key := ""
		for _, fw := range firstWords {
			if strings.EqualFold(fw, wd) {
				key = fw
			}
		}
		if key == "" && x != nil && strings.EqualFold(wd, firstName(x.Name)) {
			key = firstName(x.Name)
		}
		if key == "" {
			continue
		}
		d.Practice["heard:"+key] += weight
		if d.Practice["heard:"+key] >= 12 && cur >= 0.05 && !hasStr(d.Words, key) {
			d.Words = append(d.Words, key)
			sort.Strings(d.Words)
		}
	}
}

// hearingTick, each game minute: what's said near a baby, heard.
func (w *World) hearingTick() {
	p := w.Player
	if !bornInWorld(p) || w.stageOf(p) > StageYoungChild || p.Sleeping {
		return
	}
	w.firstOuting(p)
	w.homeFeel(p)     // home, known (homefeel.go)
	w.carerPlays(p)   // a carer starts a game (BIRTH §56, §57)
	w.householdTalk() // and the household's talk of an evening (housetalk.go)
	if w.heard == nil {
		w.heard = map[int]string{}
	}
	for _, x := range w.Actors {
		if x.NPC == nil || x.Map != p.Map || x.BubbleT <= 0 || x.Bubble == "" || dist(x.X, x.Y, p.X, p.Y) > 8*TS {
			continue
		}
		if w.heard[x.ID] == x.Bubble {
			continue
		}
		w.heard[x.ID] = x.Bubble
		weight := 1.0
		if p.CarriedBy == x || dist(x.X, x.Y, p.X, p.Y) < 2*TS {
			weight = 2 // talked to, close up
		}
		w.hearLine(p, x, x.Bubble, weight)
	}
}

// babyHears: a line as a little one hears it: the words they know come
// through, the rest is just the sound of a voice.
func (w *World) babyHears(text, lang string) string {
	p := w.Player
	d := w.devOf(p)
	prof := w.profOf(p, lang) // (in the tongue it's said in: languages_realm.go)
	if prof >= 0.95 {
		return text
	}
	home := lang == w.homeTongue(p)
	words := strings.Fields(text)
	out := []string{}
	gap := false
	for _, wd := range words {
		core := strings.Trim(wd, ".,!?\"'*()")
		known := core != "" && (hasStr(d.Words, core) && (home || prof > 0.2) || hash01("ear:"+strings.ToLower(core)) < prof*1.05-0.05)
		if known {
			out = append(out, wd)
			gap = false
		} else if !gap {
			out = append(out, "~")
			gap = true
		}
	}
	s := strings.Join(out, " ")
	if strings.Trim(s, "~ ") == "" {
		return "~ ~ ~" // a voice, warm or sharp, but no words yet
	}
	return s
}

// babyGreeting: what grown-ups say to a baby.
func (w *World) babyGreeting(a, b *Actor) string {
	if w.isParentOf(a, b) {
		return pickAmb(w, "There's my little one.", "Hello, sweetheart.", "Who's awake, then?")
	}
	return pickAmb(w, "Oh, look at the little one!", "Hello, tiny.", "Aren't you a bonny thing?", "*coos*")
}

// ---------------------------------------------------------------------------
// The baby's view of things on screen.

// drawInfantHUD: how you feel, where you are, and what you can do.
func (g *Game) drawInfantHUD(fb *Img) {
	w := g.W
	p := w.Player
	c := w.careOf(p)
	if c == nil {
		return
	}
	// like anyone's: your face, your name and age, your health and how
	// you're doing (fed, rested, clean, cosy, warm), and in words how you
	// feel and where you are
	darkPanel(fb, 4, 4, 214, 80)
	g.drawHUDPortrait(fb, 8, 8)
	fb.TextShadow(46, 8, firstName(p.Name), hudInk, hudDark, 1)
	age := w.ageLabel(p)
	fb.TextShadow(214-e.TextWidth(age), 8, age, e.Hex(0xffd890), hudDark, 1)
	needIcon(fb, 46, 18, 0)
	bar(fb, 56, 18, 154, 6, p.HP, p.MaxHP, 0xd84848, fmt.Sprintf("%d/%d", int(p.HP), int(p.MaxHP)))
	warm := 100.0
	if p.P != nil {
		warm = p.P.Needs.Warmth
	}
	for i, st := range []struct {
		icon int
		v    float64
		col  uint32
	}{{3, c.Hunger, 0xe8a040}, {5, c.Energy, 0xe8d870}, {6, c.Clean, 0xa0d8f0}, {0, c.Comfort, 0xf08aa0}, {7, warm, 0xe87a40}} {
		x := 46 + i*33
		babyIcon(fb, x, 28, st.icon)
		miniBar(fb, x+9, 30, 21, st.v, st.col)
	}
	feel := w.babyFeelings(p, c)
	fb.TextShadow(46, 40, feel, e.Hex(0xffd8b0), hudDark, 1)
	where := w.babyWhere(p, c)
	if next, pct := w.nextMilestone(p); next != "" {
		where += fmt.Sprintf(" · learning to %s %d%%", next, pct)
	}
	fb.TextShadow(46, 52, where, hudInk2, hudDark, 1)
	if ps := w.playerParents(); len(ps) > 0 {
		var ns []string
		for _, x := range ps {
			ns = append(ns, firstName(x.Name)+" ("+w.kinWord(p, x)+")")
		}
		fb.TextShadow(10, 66, "Family: "+strings.Join(ns, ", "), hudInk2, hudDark, 1)
	}
	// the actions, along the bottom
	acts := w.infantActions()
	x := ScreenW/2 - len(acts)*34
	for i, a := range acts {
		bx := x + i*68
		darkPanel(fb, bx, ScreenH-28, 64, 20)
		fb.TextShadow(bx+6, ScreenH-22, keyOf(hotActions[i])+" "+a, hudInk, hudDark, 1)
	}
	hint := "Move: look about"
	switch {
	case w.can(p, CapWalk) && p.CarriedBy == nil:
		hint = "Move: toddle about"
	case w.can(p, CapCrawl) && p.CarriedBy == nil:
		hint = "Move: crawl"
	}
	fb.TextShadow(8, ScreenH-38, hint+keyText(" · {Journal}: journal and family tree · {Map}: map · {Time}: time"), e.Hex(0xc8c0b0), hudDark, 1)
}

// babyOwnName: what you'd answer to (once you know it).
func (w *World) babyOwnName(p *Actor) string {
	d := w.devOf(p)
	if hasStr(d.Words, firstName(p.Name)) || w.profOf(p, w.homeTongue(p)) > 0.3 {
		return firstName(p.Name)
	}
	return "You"
}

// babyFeelings: how you feel, in plain words (needs you can feel, not
// numbers you couldn't know).
func (w *World) babyFeelings(p *Actor, c *InfantCare) string {
	var f []string
	if p.Sleeping {
		return "Asleep"
	}
	if c.Hunger < 35 {
		f = append(f, "hungry")
	}
	if c.Energy < 25 {
		f = append(f, "tired")
	}
	if c.Clean < 25 {
		f = append(f, "wet and uncomfortable")
	}
	if c.Comfort < 30 {
		f = append(f, "lonely")
	}
	if c.Crying {
		f = append(f, "crying")
	}
	if len(f) == 0 {
		if c.Comfort > 70 && p.CarriedBy != nil {
			return "Warm, full and content"
		}
		return "Content"
	}
	return capFirst(strings.Join(f, ", "))
}

// babyWhere: where you are, as you'd know it.
func (w *World) babyWhere(p *Actor, c *InfantCare) string {
	switch {
	case p.CarriedBy != nil:
		if lp := w.familyPlace(p); lp != nil && w.cultureOf(lp.Facts.S.Kingdom).Carry != "in arms" {
			return "Carried by " + w.babyNameFor(p, p.CarriedBy) + ", " + w.cultureOf(lp.Facts.S.Kingdom).Carry // as babies are carried there
		}
		return "Held by " + w.babyNameFor(p, p.CarriedBy)
	case c.Cradle:
		return "Lying in your cradle"
	case w.can(p, CapCrawl):
		return "On the floor"
	}
	return "Lying down"
}

// knowsName: whether a little one has a name (or Mama, Papa) for someone.
func (w *World) knowsName(p, x *Actor) bool {
	n := w.babyNameFor(p, x)
	return !strings.Contains(n, "face")
}

// littleTalk: what a small child can do with someone before they can hold
// a conversation (BIRTH §88, §89): say the words they have, hold up their
// arms to be picked up, or wander off.
func (g *Game) littleTalk(npc *Actor) []wheelOpt {
	w := g.W
	p := w.Player
	var o []wheelOpt
	o = append(o, wheelOpt{"Say something", func() string { return w.babble(p) }})
	carer := false
	for _, x := range w.carersOf(p) {
		carer = carer || x == npc
	}
	if carer && p.CarriedBy == nil && !npc.Sleeping {
		o = append(o, wheelOpt{"Hold up your arms", func() string {
			if npc.CarryingActor != nil || npc.Hauling != nil || npc.NPC.Act != nil && !npc.NPC.Act.Interruptible {
				return "*" + w.babyNameFor(p, npc) + " is busy, and pats your head instead*"
			}
			if w.takeChild(npc, p) {
				return "Up you go! *" + w.babyNameFor(p, npc) + " lifts you onto a hip*"
			}
			return ""
		}})
	}
	if p.CarriedBy == npc {
		o = append(o, wheelOpt{"Wriggle to be put down", func() string {
			npc.CarryingActor, p.CarriedBy, p.Cuddled = nil, nil, false
			return "Down you go, then."
		}})
	}
	o = append(o, wheelOpt{"Goodbye", nil})
	return o
}

// babyIcon: the need icons, with a hand-knitted look for comfort and a
// little flame for warmth.
func babyIcon(fb *Img, x, y, kind int) {
	switch kind {
	case 0: // held and cosy: a small pink heart
		c := e.Hex(0xf08aa0)
		fb.FillRect(x+1, y+1, 2, 2, c)
		fb.FillRect(x+4, y+1, 2, 2, c)
		fb.FillRect(x, y+2, 7, 2, c)
		fb.FillRect(x+1, y+4, 5, 1, c)
		fb.FillRect(x+2, y+5, 3, 1, c)
		fb.Set(x+3, y+6, c)
	case 7: // warm: a flame
		fb.FillRect(x+2, y+3, 3, 4, e.Hex(0xe87a40))
		fb.Set(x+3, y+1, e.Hex(0xe87a40))
		fb.FillRect(x+3, y+2, 1, 1, e.Hex(0xe87a40))
		fb.Set(x+3, y+5, e.Hex(0xffe070))
	default:
		needIcon(fb, x, y, kind)
	}
}

// nextMilestone: the next way of getting about you're working towards, and
// how near you are (your age against when you'll manage it, which practice
// brings forward).
func (w *World) nextMilestone(p *Actor) (string, int) {
	for _, c := range []Cap{CapSit, CapCrawl, CapStand, CapWalk} {
		if w.can(p, c) {
			continue
		}
		ready := w.capReadyAge(p, c)
		if ready <= 0 {
			return "", 0
		}
		return practisable[c], min(99, int(w.ageYears(p)/ready*100))
	}
	return "", 0
}

// toddlerGetsIn: a toddler on their own two feet gets into things (BIRTH
// §102): the pantry, a low shelf, a chest. Out comes something, onto the
// floor; a grown-up of the house near enough comes and puts it back with a
// word (and remembers it), or it stays where it fell for someone to find.
// The first time at each is kept.
func (w *World) toddlerGetsIn(p *Actor) string {
	if p.CarriedBy != nil || !w.can(p, CapWalk) || w.stageOf(p) > StageToddler {
		return ""
	}
	var box *Object
	for _, o := range p.Map.Objects {
		switch o.Kind {
		case OPantry, OShelf, OChest, OBookshelf:
		default:
			continue
		}
		if len(o.Items) > 0 && dist(o.X, o.Y, p.X, p.Y) < 1.8*TS && !o.Hidden {
			box = o
			break
		}
	}
	if box == nil {
		return ""
	}
	var ids []int
	for id, n := range box.Items {
		if n > 0 {
			ids = append(ids, int(id))
		}
	}
	if len(ids) == 0 {
		return ""
	}
	sort.Ints(ids)
	id := ItemID(ids[int(hash01(fmt.Sprintf("mischief:%d:%d", p.ID, int(w.Clock)))*float64(len(ids)))%len(ids)])
	box.Items[id]--
	if box.Items[id] <= 0 {
		delete(box.Items, id)
	}
	what := map[ObjKind]string{OPantry: "the pantry", OShelf: "the shelf", OChest: "the chest", OBookshelf: "the books"}[box.Kind]
	if _, ok := w.devOf(p).Seen["into:"+what]; !ok {
		w.devOf(p).Seen["into:"+what] = w.dayIndex() + 1
		w.rememberChildhood(p, 0, "got into "+what+" and pulled out "+lower(Items[id].Name))
	}
	// a grown-up near enough
	for _, a := range w.Actors {
		if a.NPC == nil || a.Sleeping || a.NPC.Dead || a.Map != p.Map || w.careAge(a) || dist(a.X, a.Y, p.X, p.Y) > 6*TS || !w.isParentOf(a, p) && a.NPC.House != w.familyHouse(p) {
			continue
		}
		box.Items[id]++
		a.Say(pickAmb(w, "No! Not in there!", "What have you got? Give it here.", "Out of there, you little mischief!", "Those aren't for you, sweetheart."), 3)
		w.hearLine(p, a, a.Bubble, 2)
		a.NPC.Remember(w, MemChild, p.ID, 0.3, "caught "+firstName(p.Name)+" in "+what)
		return "You pull " + lower(Items[id].Name) + " out of " + what + ". " + w.babyNameFor(p, a) + " comes and takes it off you."
	}
	w.putDown(p.Map, p.X, p.Y+6, id, 1)
	return "You pull " + lower(Items[id].Name) + " out of " + what + ". It lands on the floor with a bump."
}

// familyHouse: the household a child of the world belongs to (their
// parents'), 0 if none.
func (w *World) familyHouse(p *Actor) int {
	if p == nil || p.P == nil {
		return 0
	}
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); id != 0 && a != nil && a.NPC != nil && a.NPC.House != 0 {
			return a.NPC.House
		}
	}
	return -1
}

// carerPlays: now and then a carer holding a little one who's awake and
// content starts a game of their own accord (BIRTH §56, §57): peekaboo
// behind their hands, the rag doll or the little wooden animal waggled in
// front of them, a song with clapping; the little one laughs, reaches, and
// comes on (holding, sitting), and knows them a little better; the first
// game of peekaboo is kept.
func (w *World) carerPlays(p *Actor) {
	cr := p.CarriedBy
	if cr == nil || cr.NPC == nil || cr.Sleeping || w.stageOf(p) > StageToddler {
		return
	}
	c := w.ensureCare(p)
	if c.Crying || c.Hunger < 40 || hash01(fmt.Sprintf("carerplay:%d:%d", p.ID, int(w.absMinute()))) > 1.0/150 {
		return
	}
	toy := INone
	if cr.Inv.Count(IRagDoll) > 0 {
		toy = IRagDoll
	} else if cr.Inv.Count(ICarving) > 0 {
		toy = ICarving
	}
	game := "peekaboo"
	switch h := hash01(fmt.Sprintf("carergame:%d:%d", p.ID, int(w.absMinute()))); {
	case toy != INone && h < 0.4:
		game = "toy"
	case h < 0.6:
		game = "clapping"
	}
	switch game {
	case "peekaboo":
		cr.Say(pickAmb(w, "Where's "+firstName(p.Name)+"? ...Boo!", "Where did I go? ...Here I am!", "Peek... a... boo!"), 3)
		if _, ok := w.devOf(p).Seen["peekaboo"]; !ok {
			w.devOf(p).Seen["peekaboo"] = w.dayIndex() + 1
			w.rememberChildhood(p, cr.ID, "laughed and laughed at peekaboo with")
		}
	case "toy":
		cr.Say(pickAmb(w, "Look who's come to see you! Can you get it?", "Here, take it. Hold on tight!"), 3)
		w.tryCap(p, CapHold, 0.03)
	default:
		cr.Say(pickAmb(w, "Clap, clap, clap your hands...", "Pat-a-cake, pat-a-cake..."), 3)
		w.tryCap(p, CapSit, 0.02)
	}
	w.hearLine(p, cr, cr.Bubble, 2)
	c.Comfort = math.Min(100, c.Comfort+10)
	w.grewFamiliar(p, cr, 0.02)
	w.Sound("coo", p)
}

// firstItem: the one kind of thing in a holder of items, if one.
func firstItem(m map[ItemID]int) ItemID {
	for id, n := range m {
		if n > 0 {
			return id
		}
	}
	return INone
}
