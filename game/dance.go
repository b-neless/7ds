package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Dancing. The valley has its dances: the Thistledown reel, a ring dance
// for festivals; the Hob jig, quick-footed, for the Kettle of an evening;
// the Kingsbridge step, slow and stately, for weddings; and the Lantern
// round, solemn, for holy days. Travellers bring others: the drovers'
// stamp comes up the road with the caravan and the pilgrims. Everyone
// knows some and not others, and better or worse.
//
// Dance alone, ask someone to dance, or start one at the Kettle or a
// festival and see who joins. People react as they are: the merry join
// in, the cheerful smile, the sociable clap, some laugh, some just watch,
// the shy look embarrassed for you, and outside of a gathering someone
// may ask what on earth you're doing. A musician who's free may strike up
// a tune. You learn a dance by watching it, by being taught (ask someone
// who knows it), by dancing at festivals, and by practice; people learn
// from each other the same way, so a dance a traveller brings can catch
// on over the weeks. Villagers start dances of their own, too.

type danceStyle struct {
	Key, Name string
	An        Anim
	Occasion  string // tavern, festival, wedding, holy, road
	Desc      string
}

var danceStyles = []danceStyle{
	{"reel", "Thistledown reel", AnRound, "festival", "a ring dance, hands out, round and round the green"},
	{"jig", "Hob jig", AnJig, "tavern", "quick feet and hands on hips, the Kettle's favourite"},
	{"step", "Kingsbridge step", AnCourtly, "wedding", "a slow, stately step with a bow, for weddings"},
	{"lantern", "Lantern round", AnDance, "holy", "slow and solemn, for Longnight and holy days"},
	{"stamp", "Drovers' stamp", AnStamp, "road", "stamping and clapping, brought up the road by drovers and travellers"},
}

func danceByKey(k string) *danceStyle {
	for i := range danceStyles {
		if danceStyles[i].Key == k {
			return &danceStyles[i]
		}
	}
	return nil
}

// dancesOf: what someone knows, worked out once from who they are.
func (w *World) dancesOf(a *Actor) map[string]float64 {
	if a.P != nil {
		if a.P.Dances == nil {
			a.P.Dances = map[string]float64{"reel": 0.2} // everyone's been to a festival
		}
		return a.P.Dances
	}
	n := a.NPC
	if n == nil {
		return nil
	}
	if n.Dances == nil {
		d := map[string]float64{}
		h := func(k string) float64 { return hash01(fmt.Sprintf("dance%d.%d.%s", w.Seed, a.ID, k)) }
		traveller := a == w.Caravan || a == w.Pilgrim || n.Role == RoleTraveller
		if !traveller {
			d["reel"] = 0.4 + 0.5*h("reel")
			if n.Tr.Social > 0.45 || n.Tr.Cheer > 0.6 {
				d["jig"] = 0.3 + 0.6*h("jig")
			}
			if n.Role == RoleElder || n.Role == RolePriest || n.Role == RoleMerchant || formalRole(a) {
				d["step"] = 0.4 + 0.5*h("step")
			}
			if n.Tr.Pious > 0.55 || n.Role == RolePriest {
				d["lantern"] = 0.4 + 0.5*h("lantern")
			}
		} else {
			d["stamp"] = 0.7 + 0.3*h("stamp")
			d["jig"] = 0.3 * h("jig")
		}
		n.Dances = d
	}
	return n.Dances
}

func knows(d map[string]float64, k string) bool { return d[k] >= 0.25 }

// learnDance: a little more of a dance, by whatever means.
func (w *World) learnDance(a *Actor, k string, amt float64) bool {
	d := w.dancesOf(a)
	if d == nil {
		return false
	}
	was := knows(d, k)
	d[k] = math.Min(1, d[k]+amt)
	return !was && knows(d, k)
}

// favouriteDance: the dance someone would choose for an occasion.
func (w *World) favouriteDance(a *Actor, occasion string) *danceStyle {
	d := w.dancesOf(a)
	var best *danceStyle
	bs := 0.0
	for i := range danceStyles {
		s := &danceStyles[i]
		if !knows(d, s.Key) {
			continue
		}
		v := d[s.Key]
		if s.Occasion == occasion {
			v += 0.5
		}
		if v > bs {
			best, bs = s, v
		}
	}
	return best
}

// danceAnimFor: how someone dances at an occasion (the old free dance if
// they know nothing better).
func (w *World) danceAnimFor(a *Actor, occasion string) Anim {
	if s := w.favouriteDance(a, occasion); s != nil {
		return s.An
	}
	return AnDance
}

// danceOccasion: what kind of dancing suits where you are.
func (w *World) danceOccasion(p *Actor) string {
	mood := w.moodAt(p)
	switch {
	case mood.wedding:
		return "wedding"
	case w.Festival || w.festivalHours():
		return "festival"
	}
	if b := w.BuildingAt(p.Map, p.X, p.Y); b != nil && b.Kind == BTavern {
		return "tavern"
	}
	return ""
}

// Dance: the player dances a style they know, and the room responds.
func (w *World) Dance(p *Actor, k string) string {
	s := danceByKey(k)
	d := w.dancesOf(p)
	if s == nil || !knows(d, k) {
		return "You don't know that one. Watch someone dance it, or ask to be taught."
	}
	skill := d[k]
	p.PlayAnim(s.An, HNone, 6)
	judged := ""
	w.hobby("dancing", 0.3)
	if p.P != nil {
		judged = w.danceForJudges(p, k, skill)
	}
	w.learnDance(p, k, 0.03) // practice
	occ := w.danceOccasion(p)
	w.musicStrikesUp(p)
	joined, reacted := 0, 0
	for _, a := range w.gestureWitnesses(p) {
		switch w.reactToDance(a, p, s, skill, occ) {
		case 2:
			joined++
		case 1:
			reacted++
		}
	}
	switch {
	case judged != "":
		return fmt.Sprintf("You dance the %s for the judge.", s.Name) + judged
	case joined > 0:
		return fmt.Sprintf("You dance the %s, and %d join in.", s.Name, joined)
	case reacted > 0:
		return fmt.Sprintf("You dance the %s.", s.Name)
	}
	return fmt.Sprintf("You dance the %s, to nobody in particular.", s.Name)
}

// reactToDance: one onlooker. 0 nothing, 1 a reaction, 2 joined in.
func (w *World) reactToDance(a, p *Actor, s *danceStyle, skill float64, occ string) int {
	n := a.NPC
	r := n.R(p.ID)
	child := isChild(a)
	rnd := w.amb()
	d := w.dancesOf(a)
	// watching teaches a little
	if !knows(d, s.Key) && w.learnDance(a, s.Key, 0.06) && a.BubbleT <= 0 {
		a.Say("Oh, I think I've got it now!", 2)
	}
	working := n.Act != nil && n.Act.Kind == ActWork
	if working && rnd.Chance(0.7) || n.Tr.Social < 0.25 && rnd.Chance(0.6) {
		return 0 // they ignore it
	}
	say := func(lines ...string) {
		if a.BubbleT <= 0 {
			a.Say(pickAmb(w, lines...), 2.5)
		}
	}
	a.FaceToward(p.X, p.Y)
	festive := occ != ""
	willing := festive && (knows(d, s.Key) || n.Tr.Social > 0.6 || child) && (n.Emo.Happy > 0.25 || n.Tipsy > 0 || child || n.Tr.Cheer > 0.6)
	if willing && !working && a.Seat == nil && rnd.Chance(0.45+0.3*n.Tr.Social) {
		w.joinDance(a, s, p)
		return 2
	}
	switch {
	case !festive && r.Fam >= 5 && rnd.Chance(0.5):
		say("What are you doing?", "Is this... dancing?", "There's no music...")
	case skill < 0.35 && n.Tr.Temper < 0.5 && rnd.Chance(0.4):
		a.PlayAnim(AnLaugh, HNone, 1.2)
		say("Ha! Mind your feet!", "*laughs*")
	case n.Tr.Social < 0.45 && !festive:
		a.PlayAnim(AnShy, HNone, 1.2)
		say("Oh dear...", "*looks away*")
	case festive && (n.Tr.Social > 0.5 || skill > 0.6):
		a.PlayAnim(AnClap, HNone, 2)
		n.Needs[NFun] = math.Min(100, n.Needs[NFun]+4)
	case n.Tr.Cheer > 0.5:
		a.PlayAnim(AnSmile, HNone, 1.5)
	default:
		return 0 // just watches
	}
	return 1
}

// joinDance: someone joins a dance, learning from whoever leads.
func (w *World) joinDance(a *Actor, s *danceStyle, lead *Actor) {
	a.PlayAnim(s.An, HNone, 12)
	a.NPC.Needs[NFun] = math.Min(100, a.NPC.Needs[NFun]+15)
	w.learnDance(a, s.Key, 0.08)
	if lead != nil && lead != a {
		if lead.P != nil {
			a.NPC.Remember(w, MemDanced, lead.ID, 0.4, "danced the "+s.Name+" with me")
		}
		if lead.NPC != nil && !knows(w.dancesOf(lead), s.Key) {
			w.learnDance(lead, s.Key, 0.05)
		}
	}
	if a.BubbleT <= 0 && w.amb().Chance(0.4) {
		a.Say(pickAmb(w, "Ooh, I love this one!", "Go on then!", "Make room!"), 2)
	}
}

// DanceWith: ask the person in front of you to dance.
func (w *World) DanceWith(p, t *Actor) string {
	n := t.NPC
	r := n.R(p.ID)
	fn := firstName(t.Name)
	occ := w.danceOccasion(p)
	if n.Act != nil && n.Act.Kind == ActWork {
		return fn + ": \"Not while I'm working!\""
	}
	if r.Aff < 10 && occ == "" || r.Aff < -10 {
		return fn + ": \"Dance? With you? No, thank you.\""
	}
	if occ == "" && n.Tr.Social < 0.5 && r.Aff < 40 {
		return fn + ": \"Here? Without any music? No.\""
	}
	mine, theirs := w.dancesOf(p), w.dancesOf(t)
	// a dance you both know; else theirs, and they teach you
	var s *danceStyle
	if f := w.favouriteDance(t, occ); f != nil && knows(mine, f.Key) {
		s = f
	}
	taught := false
	if s == nil {
		for i := range danceStyles {
			if knows(mine, danceStyles[i].Key) && knows(theirs, danceStyles[i].Key) {
				s = &danceStyles[i]
				break
			}
		}
	}
	if s == nil {
		s = w.favouriteDance(t, occ)
		if s == nil {
			return fn + ": \"I'd love to, but I don't know any dances!\""
		}
		taught = true
		w.learnDance(p, s.Key, 0.3)
	}
	p.FaceToward(t.X, t.Y)
	t.FaceToward(p.X, p.Y)
	p.PlayAnim(s.An, HNone, 6)
	t.PlayAnim(s.An, HNone, 6)
	w.learnDance(p, s.Key, 0.04)
	w.learnDance(t, s.Key, 0.04)
	n.Needs[NFun] = math.Min(100, n.Needs[NFun]+20)
	if n.DancedDay != w.Day()+1 {
		n.DancedDay = w.Day() + 1
		r.Aff = math.Min(100, r.Aff+w.warmth(t, 3))
		if r.Romance >= RomCourting && r.Romance <= RomMarried {
			r.Attract = math.Min(100, r.Attract+2)
		}
		n.Remember(w, MemDanced, p.ID, 0.5, "danced the "+s.Name+" with me")
	}
	w.musicStrikesUp(p)
	if taught {
		return fn + " shows you the " + s.Name + ", step by step, and you dance it together."
	}
	return "You dance the " + s.Name + " with " + fn + "."
}

// musicStrikesUp: a musician who's free starts a tune for the dancers.
func (w *World) musicStrikesUp(p *Actor) {
	b := w.BuildingAt(p.Map, p.X, p.Y)
	if b == nil || b.Kind != BTavern {
		return
	}
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Role != RoleBard || a.Sleeping || w.BuildingAt(a.Map, a.X, a.Y) != b {
			continue
		}
		if a.Anim == AnPlay || a.AnimLock > 0 {
			return // already playing
		}
		a.PlayAnim(AnPlay, HNone, 20)
		w.Emit(a.Map, PNote, a.X+6, a.Y-26, 4, 3, 0xffe060)
		if a.BubbleT <= 0 {
			a.Say("Here, let me give you a tune!", 2.5)
		}
		return
	}
}

// villagersDance: of an evening at the Kettle, or at a festival, someone
// may start a dance of their own, and others join. Travellers dance what
// they brought, and it catches on.
func (w *World) villagersDance(a *Actor) {
	n := a.NPC
	if n == nil || a.Sleeping || a.Seat != nil || a.Moving || a.AnimLock > 0 || isChild(a) || n.Act != nil && n.Act.Kind == ActWork {
		return
	}
	b := w.BuildingAt(a.Map, a.X, a.Y)
	occ := ""
	switch {
	case b != nil && b.Kind == BTavern && w.Hour() >= 19:
		occ = "tavern"
	case w.Festival && a.Map == w.Over:
		occ = "festival"
	default:
		return
	}
	if w.Clock-w.lastDance < 45 {
		return
	}
	keen := n.Tr.Social*0.5 + n.Tr.Cheer*0.3 + math.Min(0.4, n.Tipsy)
	if keen < 0.55 || !w.amb().Chance(0.15*keen) {
		return
	}
	s := w.favouriteDance(a, occ)
	if a == w.Caravan || a == w.Pilgrim || n.Role == RoleTraveller {
		s = danceByKey("stamp") // what they brought with them
	}
	if s == nil {
		return
	}
	w.lastDance = w.Clock
	a.PlayAnim(s.An, HNone, 15)
	if a.BubbleT <= 0 {
		a.Say(pickAmb(w, "Who's for a dance?", "Come on, up you get!", "This one's from home!"), 2.5)
	}
	if b != nil {
		w.musicStrikesUp(a)
	}
	for _, o := range w.Actors {
		if o == a || o.NPC == nil || o.Map != a.Map || o.Sleeping || isChild(o) || dist(o.X, o.Y, a.X, a.Y) > 6*TS || o.Seat != nil {
			continue
		}
		d := w.dancesOf(o)
		want := (knows(d, s.Key) || o.NPC.Tr.Social > 0.6) && (o.NPC.Emo.Happy > 0.25 || o.NPC.Tipsy > 0)
		if want && w.amb().Chance(0.45+0.4*o.NPC.Emo.Happy) {
			w.joinDance(o, s, a)
		} else if !knows(d, s.Key) {
			w.learnDance(o, s.Key, 0.04) // watching
		}
	}
	// and the player, if they're watching
	if p := w.Player; p != nil && p.Map == a.Map && dist(p.X, p.Y, a.X, a.Y) < 6*TS {
		if w.learnDance(p, s.Key, 0.08) {
			w.Toast("Watching "+firstName(a.Name)+", you've picked up the "+s.Name+".", 0xe0d0b0)
		}
	}
}

// danceTalk: asking about dances, or to be taught one.
func (w *World) danceTalk(npc *Actor, u *utter) string {
	d := w.dancesOf(npc)
	var known []string
	keys := make([]string, 0, len(d))
	for k := range d {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if s := danceByKey(k); s != nil && knows(d, k) {
			known = append(known, s.Name)
		}
	}
	if u.any("teach", "show me", "learn") {
		if s := mentionedDance(u); s != nil {
			if d[s.Key] < 0.4 {
				return "The " + s.Name + "? I don't know it well enough to teach it."
			}
			if npc.NPC.R(w.Player.ID).Aff < 5 {
				return "I don't give dancing lessons to strangers."
			}
			if w.learnDance(w.Player, s.Key, 0.3) {
				return "Like this: " + s.Desc + ". Again. Yes! You've got it now."
			}
			w.learnDance(w.Player, s.Key, 0.1)
			return "Watch my feet. " + strings.ToUpper(s.Desc[:1]) + s.Desc[1:] + ". There. Better."
		}
		if len(known) > 0 {
			return "Teach you which? I know the " + joinAnd(known) + "."
		}
	}
	if len(known) == 0 {
		return "Dances? Me? I've two left feet."
	}
	line := "I know the " + joinAnd(known) + "."
	if knows(d, "stamp") && npc != w.Caravan && npc != w.Pilgrim {
		line += " The stamp's new: a traveller showed us."
	}
	return line
}

// danceWords: the words that name each dance.
var danceWords = map[string][]string{
	"reel": {"reel"}, "jig": {"jig"}, "step": {"kingsbridge step", "the step"}, "lantern": {"lantern round", "lantern dance"}, "stamp": {"stamp", "drovers"},
}

// mentionedDance: a dance named in what was said, or nil.
func mentionedDance(u *utter) *danceStyle {
	t := strings.ToLower(u.raw)
	for i := range danceStyles {
		for _, wd := range danceWords[danceStyles[i].Key] {
			if strings.Contains(t, wd) {
				return &danceStyles[i]
			}
		}
	}
	return nil
}
