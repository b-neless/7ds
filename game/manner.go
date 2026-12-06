package game

import (
	"fmt"
	"regexp"
	"strings"
)

// How people talk. Everyone has a manner of their own, worked out from
// who they are: their temper, how sociable and cheerful, how curious and
// brave, what they do for a living and how they were brought up. A priest
// or a scholar speaks formally; a fisher or a farmer plainly, in the
// valley's way; a short-tempered smith bluntly; a shy one hesitantly.
// And people aren't perfect talkers: now and then someone hesitates,
// corrects themselves, wanders off the subject, cuts you short, makes a
// joke, says the important part twice, or gives you only half of a long
// answer (ask again and you get the rest). These are occasional, and they
// never stop you getting what you asked for.

type Manner int

const (
	MPlain Manner = iota
	MReserved
	MWarm
	MBlunt
	MSarcastic
	MHumorous
	MFormal
	MHesitant
	MEager
	MImpatient
	MThoughtful
	MWary
	MChatty
	MScatty
	numManners
)

var MannerNames = [numManners]string{"plain-spoken", "quiet and reserved", "friendly and welcoming", "blunt", "sarcastic", "humorous", "formal", "hesitant", "enthusiastic", "impatient", "thoughtful", "suspicious", "talkative", "easily distracted"}

// mannerOf: someone's way of talking, from their nature and upbringing.
func (w *World) mannerOf(a *Actor) Manner {
	n := a.NPC
	if n == nil {
		return MPlain
	}
	t := n.Tr
	child := n.Role == RoleChild || w.AgeOf(a) < 14
	var s [numManners]float64
	s[MPlain] = 0.5
	s[MReserved] = (0.35 - t.Social) * 3
	s[MWarm] = (t.Social-0.55)*1.5 + (t.Cheer-0.5)*1.2 + (t.Generous - 0.5)
	s[MBlunt] = (t.Temper-0.5)*2 + (0.6-t.Social)*0.8
	s[MSarcastic] = (t.Temper-0.4)*1.2 + (0.45-t.Cheer)*1.6 + (t.Curious - 0.5)
	s[MHumorous] = (t.Cheer-0.65)*3 + (t.Social - 0.5)
	s[MHesitant] = (0.35-t.Brave)*2.5 + (0.5 - t.Social)
	s[MEager] = (t.Cheer-0.7)*2.5 + (t.Curious-0.6)*1.5
	s[MImpatient] = (t.Temper-0.6)*2.5 + (t.Diligent-0.6)*1.5
	s[MThoughtful] = (t.Curious-0.65)*2.5 + (0.45 - t.Temper)
	s[MWary] = (0.45-t.Brave)*1.5 + (t.Temper-0.5)*1.5
	s[MChatty] = (t.Social - 0.78) * 4
	s[MScatty] = (t.Curious-0.6)*2 + (0.35-t.Diligent)*2.5
	switch {
	case formalRole(a):
		s[MFormal] = 1.6
	case n.Role == RoleWarden:
		s[MWary] += 0.4
		s[MBlunt] += 0.3
	}
	if child {
		s[MFormal], s[MSarcastic], s[MImpatient], s[MWary] = -9, -9, -9, -9
		s[MEager] += 0.6
	}
	// a little of what's in them that their traits don't show
	for i := range s {
		s[i] += hash01(fmt.Sprintf("manner%d.%d.%d", w.Seed, a.ID, i)) * 0.25
	}
	best := MPlain
	for i := range s {
		if s[i] > s[best] {
			best = Manner(i)
		}
	}
	return best
}

// formalRole: brought up or trained to speak properly.
func formalRole(a *Actor) bool {
	n := a.NPC
	switch n.Role {
	case RolePriest, RoleScholar, RoleElder:
		return true
	}
	for _, p := range []string{"Lord", "Lady", "Sir", "Dame", "Master of"} {
		if strings.HasPrefix(n.Title, p) {
			return true
		}
	}
	return false
}

// rustic: speaks the valley's plain country way.
func rustic(a *Actor) bool {
	n := a.NPC
	switch n.Role {
	case RoleFisher, RoleFarmer, RoleWoodcutter:
		return n.Tr.Curious < 0.7
	}
	return false
}

var (
	formalSwaps = strings.NewReplacer(
		"I'm ", "I am ", "I've ", "I have ", "I'd ", "I would ", "I'll ", "I shall ",
		"don't", "do not", "Don't", "Do not", "can't", "cannot", "Can't", "Cannot", "won't", "will not",
		"it's ", "it is ", "It's ", "It is ", "that's ", "that is ", "That's ", "That is ",
		"you're ", "you are ", "You're ", "You are ", "isn't", "is not", "doesn't", "does not",
		"didn't", "did not", "there's ", "there is ", "There's ", "There is ", "we're ", "we are ",
		"We're ", "We are ", "Yeah", "Yes", "yeah", "yes", "Hello there.", "Good day to you.", "Huh?", "I beg your pardon?")
	rusticYes  = regexp.MustCompile(`\b(Yes|yes)\b`)
	rusticSwap = strings.NewReplacer("nothing", "nowt", "Nothing", "Nowt", "before ", "afore ", "Hello there.", "Now then.", "isn't it", "in't it")
	compassRx  = regexp.MustCompile(`(?i)\b(north|south)(-(east|west))?\b|\b(east|west)\b`)
)

// mannerRemark: how others describe someone's way of talking.
var mannerRemark = map[Manner]string{
	MReserved:   "Keeps themselves to themselves. You'll get a nod, if you're lucky.",
	MWarm:       "Always a kind word for everyone.",
	MBlunt:      "Says what they think. You'll not need to guess.",
	MSarcastic:  "Sharp tongue on them. Don't take it to heart.",
	MHumorous:   "Always has a joke ready. Most of them are terrible.",
	MFormal:     "Very proper. Talks like a book.",
	MHesitant:   "A bit shy. Give them time.",
	MEager:      "Keen as anything, about everything.",
	MImpatient:  "Doesn't suffer fools. Get to the point with them.",
	MThoughtful: "Thinks before they speak. Worth listening to.",
	MWary:       "Suspicious sort. Takes a while to trust you.",
	MChatty:     "Could talk the ears off a donkey.",
	MScatty:     "Head in the clouds. Lovely, but you'll have to say things twice.",
}

// lightIntent: small talk, where a quip or a wander is welcome.
func lightIntent(in Intent) bool {
	switch in {
	case IGreet, IThanks, IJob, IVillage, IWeather, ITime, IAge, IName, IDoing, IAmbition, IMagic:
		return true
	}
	return false
}

// longIntent: questions with long answers, which the impatient cut short.
func longIntent(in Intent) bool {
	switch in {
	case IVillage, IHistory, IRealm:
		return true
	}
	return false
}

// mannered: the line, as this person would say it.
func (w *World) mannered(npc *Actor, s string, in Intent, prefixed bool) string {
	n := npc.NPC
	if s == "" || strings.HasPrefix(s, "*") && strings.HasSuffix(s, "*") {
		return s
	}
	m := w.mannerOf(npc)
	rnd := w.amb()
	// register first: how they were brought up
	switch {
	case m == MFormal || formalRole(npc):
		s = formalSwaps.Replace(s)
	case rustic(npc):
		s = rusticYes.ReplaceAllString(s, "Aye")
		s = rusticSwap.Replace(s)
	}
	// the same question again soon after: they give it all, plainly
	again := n.lastIn == in && w.Clock-n.lastInT < 10
	n.lastIn, n.lastInT = in, w.Clock
	if again {
		return s
	}
	// cutting in on a long speech
	if (m == MImpatient || m == MChatty) && n.heardWords > 14 && !prefixed && rnd.Chance(0.4) {
		s = pickAmb(w, "Yes, yes— I follow. ", "I know, I know— ") + s
		prefixed = true
	}
	// then their manner, now and then
	switch m {
	case MReserved:
		if !prefixed && rnd.Chance(0.3) && !strings.HasPrefix(s, "...") {
			s = "... " + s
		}
	case MWarm:
		if lightIntent(in) && rnd.Chance(0.3) {
			s += pickAmb(w, " Good to see you.", " Come by any time.", " Mind how you go.")
		}
	case MBlunt:
		s = strings.NewReplacer("if I'm honest, ", "", "If I'm honest, ", "", ", if I'm honest", "", "I think ", "", "perhaps ", "", "Perhaps ", "").Replace(s)
		if lightIntent(in) && rnd.Chance(0.3) {
			if i := strings.Index(s, ". "); i > 0 {
				s = s[:i+1] // no more than needs saying
			} else {
				s += pickAmb(w, " Simple as that.", " That's the size of it.")
			}
		}
	case MSarcastic:
		if lightIntent(in) && rnd.Chance(0.25) {
			s += pickAmb(w, " As if you couldn't tell.", " Riveting, I know.", " Do try to contain yourself.")
		}
	case MHumorous:
		if lightIntent(in) && rnd.Chance(0.3) {
			s += " " + w.quip(npc)
		}
	case MHesitant:
		if !prefixed && rnd.Chance(0.35) {
			s = pickAmb(w, "Um... ", "I— well, ", "Oh. Er, ") + s
		}
	case MEager:
		if !prefixed && lightIntent(in) && rnd.Chance(0.35) {
			s = pickAmb(w, "Oh! ", "Ooh, ", "Well! ") + s
		}
	case MImpatient:
		if longIntent(in) && rnd.Chance(0.4) {
			if i := strings.Index(s, ". "); i > 0 && i < len(s)-2 {
				s = s[:i+1] + " That's the short of it. Ask again if you want the rest." // half an answer
			}
		} else if rnd.Chance(0.25) {
			s += pickAmb(w, " Anything else?", " Is that all?")
		}
	case MThoughtful:
		if !prefixed && rnd.Chance(0.3) {
			s = pickAmb(w, "Hm. ", "Let me think... ", "Now, ") + s
		}
	case MWary:
		if (in == IWherePerson || in == IAboutPerson) && n.R(w.Player.ID).Fam < 30 && rnd.Chance(0.5) {
			s = "Why d'you want to know? ...Well. " + s
		} else if lightIntent(in) && n.R(w.Player.ID).Fam < 40 && rnd.Chance(0.2) {
			s += pickAmb(w, " Why do you ask?", " ...Who wants to know?")
		}
	case MChatty:
		if lightIntent(in) && rnd.Chance(0.25) {
			s += " " + w.wanderOff(npc) // changes the subject
		}
	case MScatty:
		if !prefixed && rnd.Chance(0.2) {
			s = pickAmb(w, "Sorry, what was— oh, yes. ", "Hm? Oh! Right. ") + s
		} else if lightIntent(in) && rnd.Chance(0.15) {
			s += " " + w.wanderOff(npc)
		}
	}
	// the odd slip anyone makes
	if in == ITime && (m == MScatty || m == MHesitant) && rnd.Chance(0.4) {
		s = correctTime(s)
	}
	if (in == IWherePlace || in == IWherePerson) && (m == MThoughtful || m == MFormal || n.Role == RoleElder) && rnd.Chance(0.35) {
		if d := compassRx.FindString(s); d != "" {
			s += " " + strings.ToUpper(d[:1]) + d[1:] + ", mind." // the important part, twice
		}
	}
	return s
}

// misunderstands: now and then someone doesn't follow: the old, the
// merry, the distracted. Never twice running: ask again and they get it.
func (w *World) misunderstands(npc *Actor, in Intent) bool {
	n := npc.NPC
	if practical(in) || in == IUnknown || w.Clock-n.misT < 15 {
		return false
	}
	p := 0.0
	if w.AgeOf(npc) > 70 {
		p += 0.04
	}
	if n.Tipsy > 0.4 {
		p += 0.06
	}
	if w.mannerOf(npc) == MScatty {
		p += 0.04
	}
	if p == 0 || !w.amb().Chance(p) {
		return false
	}
	n.misT = w.Clock
	return true
}

// correctTime: "It's about 3 o'clock" becomes "It's about 2— no, 3 o'clock".
func correctTime(s string) string {
	i := strings.Index(s, "about ")
	if i < 0 {
		return s
	}
	j := i + 6
	k := j
	for k < len(s) && s[k] >= '0' && s[k] <= '9' {
		k++
	}
	if k == j || !strings.HasPrefix(s[k:], " o'clock") {
		return s
	}
	h := 0
	for _, c := range s[j:k] {
		h = h*10 + int(c-'0')
	}
	wrong := h - 1
	if wrong < 1 {
		wrong = h + 1
	}
	return s[:j] + itoa(wrong) + "— no, " + s[j:]
}

// quip: a joke about their work or the day.
func (w *World) quip(npc *Actor) string {
	n := npc.NPC
	byRole := map[Role][]string{
		RoleSmith:      {"Hammer's the only one round here that listens.", "Iron's like a mule: hit it enough and it agrees with you."},
		RoleFisher:     {"The fish are winning, mind.", "I'd tell you about the one that got away, but it's still growing."},
		RoleFarmer:     {"The crows have more say on this farm than I do.", "My cabbages are better company than most."},
		RoleBaker:      {"I knead the money. Ha!", "Up before the cockerel. He's jealous."},
		RoleInnkeeper:  {"Ale's good. The company, less so. Present company excepted.", "If walls could talk, mine would be thrown out."},
		RoleWoodcutter: {"Trees don't argue. That's why I like them.", "Wood you believe it? No? Fair."},
		RoleHerbalist:  {"Everything's a cure for something, if you're hopeful.", "Don't eat the purple ones. Learned that the hard way."},
		RoleBard:       {"I'd sing it, but you'd want your money back.", "Every song's about love or sheep. Sometimes both."},
		RoleWarden:     {"Quiet day. I'll find someone to blame.", "Crime never sleeps. I do, though."},
	}
	if ls, ok := byRole[n.Role]; ok && w.amb().Chance(0.6) {
		return pickAmb(w, ls...)
	}
	if w.Weather.Raining() {
		return pickAmb(w, "Lovely weather for ducks.", "The sky's having a good cry again.")
	}
	return pickAmb(w, "Life's short. Eat the pie.", "If you see my good sense, send it home.", "Don't tell the goat I said so.")
}

// wanderOff: someone talkative or distracted turning the talk elsewhere.
func (w *World) wanderOff(npc *Actor) string {
	rnd := w.amb()
	switch rnd.Intn(4) {
	case 0:
		return "Anyway— did you see the sky this morning? " + w.weatherTalk()
	case 1:
		if w.Festival {
			return "Oh, and are you going to the festival? I'll be there."
		}
		return "Do you know, I can't remember when we last had a proper festival."
	case 2:
		for _, b := range w.Actors {
			if b != npc && b.NPC != nil && !b.Removed && npc.NPC.R(b.ID).Aff > 30 && b.Kind == KNPC {
				return "Have you seen " + firstName(b.Name) + " lately? I must call round."
			}
		}
		return "Is that a magpie? No. Never mind."
	}
	return "Where was I? Oh, never mind."
}
