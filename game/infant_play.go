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
		case !carried && w.ageYears(a) > 0.4*growScale(a) && !a.Sleeping:
			// trying to get going: every try brings it nearer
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
	// what isn't for babies is refused where it would happen
	for _, act := range []e.Action{e.AAttack, e.ACast, e.ACast2, e.ACast3, e.ABlock, e.ADodge, e.AJump, e.AInventory, e.ACharacter, e.AMap, e.ABuild, e.AUse, e.AInteract, e.AGesture} {
		if in.Pressed(act) {
			in.Consume(act)
			if msg := w.infantRefusal(act); msg != "" {
				w.Toast(msg, 0xc8c0b0)
			}
		}
	}
	if in.Pressed(e.AJournal) {
		in.Consume(e.AJournal)
		g.UI.open(&InfantGuide{})
	}
	if in.Pressed(e.ATime) {
		in.Consume(e.ATime)
		g.UI.open(&TimeMenu{})
	}
	if in.Pressed(e.AMenu) {
		in.Consume(e.AMenu)
		g.UI.open(&PauseMenu{})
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
	case e.AInventory, e.ACharacter, e.AUse:
		return "You've nothing of your own yet, and no hands for it."
	case e.AMap:
		return "You don't know anywhere yet but here."
	case e.ABuild:
		return "Not for a long while yet."
	case e.AInteract:
		return "You can't reach. Try reaching (3)."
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
		return "You drift off to sleep. (The time menu, T, lets time pass faster, as it does for anyone.)"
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
	// a toy near you on the floor
	for _, o := range p.Map.Objects {
		if o.Kind == OItem && o.Items != nil && dist(o.X, o.Y, p.X, p.Y) < 1.5*TS {
			for id := range o.Items {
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
	// understanding grows with hearing, as far as age lets it
	age := w.ageYears(p)
	cap := math.Min(1, 0.05+age/(4*growScale(p)))
	cur := w.profOf(p, common)
	if cur < cap {
		p.P.Langs[common] = math.Min(cap, cur+0.0006*weight*(1-cur))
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
func (w *World) babyHears(text string) string {
	p := w.Player
	d := w.devOf(p)
	prof := w.profOf(p, common)
	if prof >= 0.95 {
		return text
	}
	words := strings.Fields(text)
	out := []string{}
	gap := false
	for _, wd := range words {
		core := strings.Trim(wd, ".,!?\"'*()")
		known := core != "" && (hasStr(d.Words, core) || hash01("ear:"+strings.ToLower(core)) < prof*1.05-0.05)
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
	darkPanel(fb, 4, 4, 196, 46)
	fb.TextShadow(10, 8, w.babyOwnName(p), uiInk, uiDark, 1)
	feel := w.babyFeelings(p, c)
	fb.TextShadow(10, 20, feel, e.Hex(0xffd8b0), uiDark, 1)
	fb.TextShadow(10, 32, w.babyWhere(p, c), e.Hex(0xc8c0b0), uiDark, 1)
	// the actions, along the bottom
	acts := w.infantActions()
	x := ScreenW/2 - len(acts)*34
	for i, a := range acts {
		bx := x + i*68
		darkPanel(fb, bx, ScreenH-28, 64, 20)
		fb.TextShadow(bx+6, ScreenH-22, fmt.Sprintf("%d %s", i+1, a), uiInk, uiDark, 1)
	}
	hint := "Move: look about"
	switch {
	case w.can(p, CapWalk) && p.CarriedBy == nil:
		hint = "Move: toddle about"
	case w.can(p, CapCrawl) && p.CarriedBy == nil:
		hint = "Move: crawl"
	}
	fb.TextShadow(8, ScreenH-38, hint+" · U: what you can do · T: time", e.Hex(0xc8c0b0), uiDark, 1)
}

// babyOwnName: what you'd answer to (once you know it).
func (w *World) babyOwnName(p *Actor) string {
	d := w.devOf(p)
	if hasStr(d.Words, firstName(p.Name)) || w.profOf(p, common) > 0.3 {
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
		return "Held by " + w.babyNameFor(p, p.CarriedBy)
	case c.Cradle:
		return "Lying in your cradle"
	case w.can(p, CapCrawl):
		return "On the floor"
	}
	return "Lying down"
}

// InfantGuide: what you can do now, in a few lines (BIRTH §161).
type InfantGuide struct{}

func (m *InfantGuide) Name() string { return "infantguide" }

func (m *InfantGuide) Update(g *Game) bool {
	in := g.In
	if in.Pressed(e.AConfirm) || in.Pressed(e.ACancel) || in.Pressed(e.AJournal) || in.Pressed(e.AMenu) || in.MouseClicked(0) {
		in.Consume(e.AConfirm)
		in.Consume(e.ACancel)
		in.Consume(e.AJournal)
		in.Consume(e.AMenu)
		in.ConsumeMouse(0)
		return true
	}
	return false
}

func (m *InfantGuide) Draw(g *Game, fb *Img) {
	w := g.W
	p := w.Player
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x80000000)
	panel(fb, 110, 60, 420, 240)
	header(fb, 126, 70, "What you can do")
	lines := []string{
		"1 Cry: someone who hears you will come and see what's the matter.",
		"2 Look: at whoever or whatever is in front of you.",
		"3 Reach: for a face, a toy, whatever's near.",
		"4 Babble: make sounds; people answer, and that's how words come.",
		"5 Rest: close your eyes when you're tired.",
		"Move: turn your head and look about from where you are.",
	}
	if w.can(p, CapCrawl) {
		lines = append(lines, "You can crawl when you're put down: the movement keys move you.")
	} else if w.ageYears(p) > 0.4*growScale(p) {
		lines = append(lines, "Try moving when you're put down: you're getting stronger.")
	}
	lines = append(lines, "", "Time goes as it does for anyone; the time menu (T) passes it faster.", fmt.Sprintf("You've understood %d words.", len(w.devOf(p).Words)))
	y := 92
	for _, l := range lines {
		for _, ll := range e.Wrap(l, 390) {
			fb.Text(126, y, ll, uiInk, 1)
			y += 11
		}
	}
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
