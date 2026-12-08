package game

import (
	"fmt"
	e "github.com/b-neless/7ds/engine"
	"math"
)

// Life stages and what a body can do (BIRTH §73-83, §196). One shared
// answer, for you and for everyone: a person's age comes from the calendar
// (the day and minute they were born), their stage from their age against
// their people's span, and every age-limited action asks can(). Each
// milestone has its usual age for a human-like child, scaled to how long
// a people takes to grow, put earlier or later by the child's own pace
// (some are quicker, some slower; neither is wrong), slowed by going
// hungry, and brought on a little by practice: a baby who keeps trying to
// crawl crawls sooner. Nothing is unlocked by a level: a capability is
// there when the body is ready.

// LifeStage: broad stages, for how someone is drawn and what's offered.
type LifeStage int

const (
	StageNewborn LifeStage = iota
	StageYoungInfant
	StageOlderInfant
	StageToddler
	StageYoungChild
	StageOlderChild
	StageAdolescent
	StageAdult
	StageOlder
)

var lifeStageNames = [...]string{"newborn", "young infant", "older infant", "toddler", "young child", "older child", "adolescent", "adult", "older adult"}

// Cap: something a body can or can't yet do.
type Cap int

const (
	CapSit Cap = iota
	CapCrawl
	CapStand
	CapWalk
	CapRun
	CapJump
	CapClimb
	CapHold      // hold a small thing in the hand
	CapInventory // carry and manage belongings
	CapOpen      // open doors and lids
	CapTools     // use tools, craft
	CapFight
	CapCast
	CapSwim
	CapRide
	CapWords     // say a few real words
	CapSentences // put words together
	CapConverse  // talk with anyone
	CapRead
	NumCaps
)

var capNames = [NumCaps]string{"sit up", "crawl", "stand", "walk", "run", "jump", "climb", "hold things", "carry your own things", "open doors", "use tools", "fight", "weave magic", "swim", "ride", "say words", "put words together", "hold a conversation", "read"}

// capAge: the usual age, in years for a people that's grown at sixteen,
// at which a body can do it.
var capAge = [NumCaps]float64{
	CapSit: 0.5, CapCrawl: 0.7, CapStand: 0.85, CapWalk: 1.05, CapRun: 2.0, CapJump: 2.6, CapClimb: 3.5,
	CapHold: 0.4, CapInventory: 3, CapOpen: 2.5, CapTools: 5, CapFight: 7, CapCast: 6, CapSwim: 5, CapRide: 6,
	CapWords: 1.0, CapSentences: 2.2, CapConverse: 3.5, CapRead: 0,
}

// practisable: capabilities a child can bring on by trying.
var practisable = map[Cap]string{CapSit: "sit", CapCrawl: "crawl", CapStand: "stand", CapWalk: "walk", CapWords: "words"}

// absMinute: minutes since the calendar began (the one clock everyone's
// age is measured by).
func (w *World) absMinute() float64 {
	return float64(w.dayIndex())*1440 + math.Mod(w.Clock, 1440)
}

// bornInWorld: a life that began with a birth in this world.
func bornInWorld(a *Actor) bool { return a != nil && a.P != nil && a.P.BornAt != 0 }

// ageYears: how old someone is, from the calendar.
func (w *World) ageYears(a *Actor) float64 {
	if bornInWorld(a) {
		return math.Max(0, (w.absMinute()-a.P.BornAt)/1440/DaysPerYear)
	}
	return w.AgeOf(a)
}

// growScale: how long someone's people take to grow, against sixteen.
func growScale(a *Actor) float64 {
	return adultAge(raceOf(a)) / 16
}

// stageOf: someone's broad stage of life.
func (w *World) stageOf(a *Actor) LifeStage {
	age := w.ageYears(a)
	k := growScale(a)
	ad := adultAge(raceOf(a))
	switch {
	case age < 0.12*k:
		return StageNewborn
	case age < 0.5*k:
		return StageYoungInfant
	case age < 1.0*k:
		return StageOlderInfant
	case age < 3*k:
		return StageToddler
	case age < 7*k:
		return StageYoungChild
	case age < ad*0.75:
		return StageOlderChild
	case age < ad:
		return StageAdolescent
	case age < lifespan(raceOf(a))*0.6:
		return StageAdult
	}
	return StageOlder
}

// devPace: how quickly this child comes on (0.88 quick .. 1.12 slow), and
// slower for going hungry.
func (w *World) devPace(a *Actor) float64 {
	p := 0.88 + 0.24*hash01(fmt.Sprintf("pace%d", a.ID))
	if c := w.careOf(a); c != nil {
		p *= 1 + 0.25*(1-c.Thrive) // a child kept short of food comes on slower
	}
	return p
}

// practice: how much a child has worked at something (0..1).
func practiceOf(a *Actor, c Cap) float64 {
	if a.P == nil || a.P.Dev == nil {
		return 0
	}
	return a.P.Dev.Practice[practisable[c]]
}

// capReadyAge: the age at which this person can do it.
func (w *World) capReadyAge(a *Actor, c Cap) float64 {
	base := capAge[c] * growScale(a) * w.devPace(a)
	return base * (1 - 0.35*practiceOf(a, c)) // practice brings it on a good deal
}

// can: whether someone can do something now. The one place every
// age-limited action asks.
func (w *World) can(a *Actor, c Cap) bool {
	if a == nil {
		return false
	}
	if c == CapRead {
		if bornInWorld(a) {
			return a.P.Dev != nil && a.P.Dev.Letters >= 0.5 // reading is learned
		}
		return true
	}
	if !bornInWorld(a) && a.P != nil {
		return true // a life taken up grown: all of it
	}
	age := w.ageYears(a)
	if age >= capAge[c]*growScale(a)*1.3+1 {
		return true // well past it
	}
	if c == CapWords || c == CapSentences || c == CapConverse {
		if !w.speechReady(a, c) {
			return false
		}
	}
	return age >= w.capReadyAge(a, c)
}

// speechReady: words come from what's been heard, as well as age.
func (w *World) speechReady(a *Actor, c Cap) bool {
	if a.P == nil || a.P.Dev == nil {
		return true // a villager's child: by age alone
	}
	comp := w.profOf(a, common)
	switch c {
	case CapWords:
		return comp >= 0.12
	case CapSentences:
		return comp >= 0.4
	}
	return comp >= 0.65
}

// infant: too young to get about on their own two feet.
func (w *World) infant(a *Actor) bool {
	if a == nil || a.P == nil && a.NPC == nil {
		return false
	}
	if a.P != nil && !bornInWorld(a) {
		return false
	}
	if a.NPC != nil && !isChild(a) {
		return false
	}
	return !w.can(a, CapWalk)
}

// infantPlayer: you're a baby (or a toddler not yet steady).
func (w *World) infantPlayer() bool {
	p := w.Player
	return bornInWorld(p) && w.stageOf(p) <= StageToddler && !w.can(p, CapInventory)
}

// tryCap: a child working at something they're nearly ready for.
func (w *World) tryCap(a *Actor, c Cap, amt float64) {
	if a.P == nil {
		return
	}
	k, ok := practisable[c]
	if !ok {
		return
	}
	d := w.devOf(a)
	// practice only counts once the body's close to ready
	if w.ageYears(a) < w.capReadyAge(a, c)*0.6 {
		return
	}
	d.Practice[k] = math.Min(1, d.Practice[k]+amt)
}

// Development: a born life's own record of coming on.
type Development struct {
	Practice map[string]float64 `json:",omitempty"` // sit, crawl, stand, walk, words: tries
	Told     map[Cap]bool       `json:",omitempty"` // what you've been told you can now do
	Words    []string           `json:",omitempty"` // words understood, as heard
	Said     []string           `json:",omitempty"` // words you've said
	Familiar map[int]float64    `json:",omitempty"` // faces and voices known (0..1)
	Seen     map[string]int     `json:",omitempty"` // first sights: the day you first saw a horse, the snow...
	Letters  float64            `json:",omitempty"` // reading, as taught
	Memories []ChildMemory      `json:",omitempty"` // what's remembered of growing up (family_time.go)
	HomeFam  float64            `json:",omitempty"` // how well home is known: its rooms, its smells, its sounds (homefeel.go)
	Away     int                `json:",omitempty"` // the day (+1) you were last taken away from home's place, while away
}

func (w *World) devOf(a *Actor) *Development {
	if a.P == nil {
		return &Development{}
	}
	if a.P.Dev == nil {
		a.P.Dev = &Development{}
	}
	d := a.P.Dev
	if d.Practice == nil {
		d.Practice = map[string]float64{}
	}
	if d.Told == nil {
		d.Told = map[Cap]bool{}
	}
	if d.Familiar == nil {
		d.Familiar = map[int]float64{}
	}
	if d.Seen == nil {
		d.Seen = map[string]int{}
	}
	return d
}

// developDay: each day a born life comes on: what's newly possible is
// told once, plainly (not every small thing: the steps of moving and
// speaking).
func (w *World) developDay() {
	p := w.Player
	if !bornInWorld(p) {
		return
	}
	d := w.devOf(p)
	w.magicSign(p)
	for _, c := range []Cap{CapSit, CapCrawl, CapStand, CapWalk, CapRun, CapWords, CapSentences, CapConverse, CapInventory} {
		if d.Told[c] || !w.can(p, c) {
			continue
		}
		d.Told[c] = true
		msg := map[Cap]string{
			CapSit:       "You can sit up by yourself now.",
			CapCrawl:     "You can crawl now: move about on hands and knees.",
			CapStand:     "You can pull yourself up to stand, holding on.",
			CapWalk:      "You can walk now, a few wobbling steps at a time.",
			CapRun:       "You can run now.",
			CapWords:     "You can say a few words now.",
			CapSentences: "You can put words together now.",
			CapConverse:  "You can talk with people properly now.",
			CapInventory: "You're old enough to keep things of your own.",
		}[c]
		w.Toast(msg, 0xffe8c0)
		w.milestoneWitnessed(p, c)
	}
	// growing: how they're drawn (and every little one in the valley)
	w.refreshBabyLook(p)
}

// babyLooksDay: every little one drawn as the age they are.
func (w *World) babyLooksDay() {
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && isChild(a) && w.AgeOf(a) < 3*growScale(a) {
			w.refreshBabyLook(a)
		}
	}
}

// textItem: things that are read (a book, a map's writing, a treatise).
func textItem(id ItemID) bool {
	switch id {
	case IBook, ITreasureMap, IEmberTreatise, IJournal:
		return true
	}
	return false
}

// cantRead: what a life that hasn't learned its letters sees on a page.
func (w *World) cantRead(a *Actor) string {
	if w.ageYears(a) < 4 {
		return "Marks on a page. You turn it over to see if there's more on the back."
	}
	if d := w.devOf(a); d != nil && d.Letters > 0.15 {
		return "You know some of the letters, but they won't make words yet. More lessons."
	}
	return "The marks on the page mean nothing to you. Lessons would teach you your letters."
}

// learnLetters: an hour of letters at lessons (or at a parent's knee).
// About twenty-five mornings at the schoolroom and a child can read.
func (w *World) learnLetters(a *Actor, hours float64) {
	if !bornInWorld(a) {
		return
	}
	d := w.devOf(a)
	if d == nil {
		return
	}
	before := d.Letters
	d.Letters = math.Min(1, d.Letters+0.007*hours*w.devPace(a))
	if before < 0.5 && d.Letters >= 0.5 && a == w.Player {
		w.Toast("The letters have turned into words. You can read.", 0xd0e0f0)
	}
}

// youngLimits: a child born in the world can only do what their body has
// come to (BIRTH §41, §130, §162). What they can't yet is refused here,
// where the keys are read, before anything acts on them; each refusal
// says why.
func (g *Game) youngLimits(a *Actor) {
	w := g.W
	if !bornInWorld(a) {
		return
	}
	in := g.In
	refuse := func(act e.Action, c Cap, msg string) {
		if in.Pressed(act) && !w.can(a, c) {
			in.Consume(act)
			w.youngNote(a, msg)
		}
	}
	refuse(e.AAttack, CapFight, "You swing a little fist at the air. Nobody's going to let you fight anything yet.")
	refuse(e.ABlock, CapFight, "You hide behind your hands. It's the best you can do for now.")
	refuse(e.ADodge, CapJump, "You try to dive aside and sit down hard instead.")
	refuse(e.AJump, CapJump, "You bend your knees and bounce. Your feet don't leave the ground yet.")
	refuse(e.ABuild, CapTools, "Building wants bigger hands than yours, for now.")
	refuse(e.AWhistle, CapRide, "You put two fingers in your mouth and blow. Only spit comes out.")
	refuse(e.ARacePower, CapFight, "Whatever your people can do, you're far too small to call on it yet.")
}

// youngNote: a refusal shown, but not every frame it's tried.
func (w *World) youngNote(a *Actor, msg string) {
	if a != w.Player {
		return
	}
	if w.Tick-w.youngNoteT < 90 && w.youngNoteMsg == msg {
		return
	}
	w.youngNoteT, w.youngNoteMsg = w.Tick, msg
	w.Toast(msg, 0xe0d0c0)
}
