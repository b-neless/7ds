package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"

	e "github.com/b-neless/7ds/engine"
)

// Typed conversation. The player writes whatever they like; an offline
// intent reader works out what they're asking, and the villager answers
// from what they actually know: their own life, their relationships, the
// events they've heard about, the old stories they were told, where people
// are right now, and how they feel about the player. Personality colours the
// wording. There is no script and no online model: if the villager doesn't
// know, they say so.

type Intent int

const (
	ISilent Intent = iota
	IGreet
	IBye
	IThanks
	ISorry
	IInsult
	IFlirt
	ITrade
	IQuest
	IWherePerson
	IAboutPerson
	IAboutMe
	IWherePlace
	IHistory
	ICrime
	INews
	IFamily
	IAge
	IName
	IJob
	IDoing
	IMood
	IAmbition
	IMagic
	IWeather
	ITime
	IVillage
	IRealm
	ISickness
	IRomance
	ICompanion
	IHouse
	IHorseBuy
	ISource
	IBank
	IDonate
	IDismiss
	IMeet
	ISupper
	IGift
	IGoAway
	IUnknown
)

// tokens lowercases, expands contractions and strips punctuation.
func tokens(s string) []string {
	s = strings.ToLower(s)
	rep := strings.NewReplacer("what's", "what is", "where's", "where is", "who's", "who is", "how's", "how is",
		"you're", "you are", "i'm", "i am", "don't", "do not", "isn't", "is not", "can't", "cannot", "it's", "it is",
		"'s", "", "’s", "", "?", " ", "!", " ", ".", " ", ",", " ", ";", " ", ":", " ", "\"", " ")
	s = rep.Replace(s)
	f := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' })
	return f
}

type utter struct {
	raw   string
	words []string
	set   map[string]bool
	text  string // the normalised words joined with single spaces
}

func newUtter(s string) *utter {
	u := &utter{raw: s, words: tokens(s), set: map[string]bool{}}
	for _, w := range u.words {
		u.set[w] = true
	}
	u.text = " " + strings.Join(u.words, " ") + " "
	return u
}

func (u *utter) any(ws ...string) bool {
	for _, w := range ws {
		if strings.Contains(w, " ") {
			if strings.Contains(u.text, " "+w+" ") {
				return true
			}
		} else if u.set[w] {
			return true
		}
	}
	return false
}

// mentioned finds people named in the sentence (full name, first name,
// surname or a well-known nickname), best match first.
func (w *World) mentioned(u *utter, speaker *Actor) []*Actor {
	type hit struct {
		a     *Actor
		score int
	}
	var hits []hit
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed && !a.NPC.Dead {
			continue
		}
		score := 0
		full := strings.ToLower(a.Name)
		if strings.Contains(u.text, " "+strings.Join(tokens(full), " ")+" ") {
			score = 3
		} else {
			for i, part := range tokens(full) {
				if len(part) < 3 || part == "the" || part == "old" || part == "brother" || part == "captain" {
					continue
				}
				if u.set[part] {
					if i == 0 {
						score = max(score, 2)
					} else {
						score = max(score, 1)
					}
				}
			}
			if a.Name == "Nanette Fairweather" && u.set["nan"] {
				score = 2
			}
			if a.NPC.Surname != "" && u.set[strings.ToLower(a.NPC.Surname)] {
				score = max(score, 1)
			}
		}
		if score > 0 {
			if a == speaker {
				score--
			}
			hits = append(hits, hit{a, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	var out []*Actor
	for _, h := range hits {
		if h.score > 0 {
			out = append(out, h.a)
		}
	}
	return out
}

// placeQuery finds a named place in the sentence.
func (w *World) placeQuery(u *utter) (string, float64, float64, bool) {
	type place struct {
		keys []string
		kind BKind
		name string
		x, y int
	}
	places := []place{
		{[]string{"smithy", "forge", "blacksmith", "smith"}, BForge, "", 0, 0},
		{[]string{"tavern", "inn", "kettle", "pub", "bar"}, BTavern, "", 0, 0},
		{[]string{"chapel", "church", "temple", "shrine"}, BChapel, "", 0, 0},
		{[]string{"archive", "library", "books"}, BLibrary, "", 0, 0},
		{[]string{"bakery", "baker", "bread"}, BBakery, "", 0, 0},
		{[]string{"shop", "store", "general store", "market stall", "merchant"}, BStore, "", 0, 0},
		{[]string{"warden post", "wardens", "barracks", "jail", "cells", "prison", "guard"}, BWarden, "", 0, 0},
		{[]string{"mine", "old mine", "cave"}, -1, "the Old Mine", 90, 21},
		{[]string{"square", "market", "plaza"}, -1, "the square", 60, 44},
		{[]string{"well"}, -1, "the well", 60, 44},
		{[]string{"river", "wend", "fishing"}, -1, "the river", 18, 44},
		{[]string{"farm", "fields", "field"}, -1, "the farm", 40, 62},
		{[]string{"ruins", "watchtower", "tower", "ridge"}, -1, "the ruined watchtower", 104, 28},
	}
	for _, pl := range places {
		if !u.any(pl.keys...) {
			continue
		}
		if pl.kind >= 0 {
			if b := w.BuildingByKind(pl.kind); b != nil {
				x, y := b.Center()
				return b.Name, x, y, true
			}
			continue
		}
		x, y := tileCenter(pl.x, pl.y)
		if pl.name == "the ruined watchtower" {
			for _, o := range w.Over.Objects {
				if o.Kind == ORuin {
					x, y = o.X, o.Y
				}
			}
		}
		return pl.name, x, y, true
	}
	return "", 0, 0, false
}

// Understand classifies an utterance.
func (w *World) Understand(u *utter, npc *Actor) (Intent, *Actor) {
	if len(u.words) == 0 {
		return ISilent, nil
	}
	people := w.mentioned(u, npc)
	var who *Actor
	if len(people) > 0 {
		who = people[0]
	} else if n := npc.NPC; n != nil && n.ctxWho != 0 && w.Clock-n.ctxT < 15 && u.any("he", "him", "his", "she", "her", "hers", "they", "them") {
		who = w.actorByID(n.ctxWho) // the one we were just talking about
	}
	where := u.any("where", "find", "seen", "whereabouts", "location")
	asksMeet := u.any("meet me", "meet you", "lets meet", "let's meet", "meet up", "see you at", "see you in", "see you by", "see you on", "come to my", "come round", "come over", "join me at", "meet at", "meet tomorrow", "meet tonight")
	switch {
	case u.any("supper", "dinner") && u.any("come", "round", "over", "invite", "join me", "would you like"):
		return ISupper, nil
	case asksMeet:
		return IMeet, nil
	case u.any("a gift for you", "a present for you", "i brought you", "something for you", "have a gift", "here's a gift", "here is a gift", "got you something"):
		return IGift, nil
	case u.any("go away", "leave me alone", "get out", "leave my house", "get lost", "please leave", "off you go", "clear off") && !npc.NPC.Companion:
		return IGoAway, nil
	case u.any("bye", "goodbye", "farewell", "see you", "see ya", "later", "gotta go", "must go", "leave you"):
		return IBye, nil
	case u.any("sorry", "apologise", "apologize", "apologies", "forgive", "my bad"):
		return ISorry, nil
	case u.any("idiot", "stupid", "ugly", "moron", "fool", "dumb", "shut up", "loser", "hate you", "useless", "pathetic", "smell"):
		return IInsult, nil
	case u.any("thanks", "thank", "thx", "ty", "appreciate", "grateful"):
		return IThanks, nil
	case u.any("donate", "artifact", "artifacts", "my finds", "found these", "dominion coin", "the archive's collection"):
		return IDonate, nil
	case u.any("bank", "deposit", "withdraw", "loan", "borrow", "savings", "strongbox", "lend me"):
		return IBank, nil
	case u.any("how do you know", "who told you", "says who", "where did you hear", "are you sure", "who said", "how did you hear", "really"):
		return ISource, nil
	case u.any("buy a horse", "horse for sale", "sell me a horse", "horses for sale", "need a horse"):
		return IHorseBuy, nil
	case u.any("buy a house", "buy the house", "buy the cottage", "house for sale", "a home", "property", "vacant cottage", "buy a home"):
		return IHouse, nil
	case u.any("come with me", "follow me", "join me", "travel with me", "adventure with me", "come along", "join my party", "fight with me"):
		return ICompanion, nil
	case u.any("go home", "leave me", "you can go", "stop following", "wait here", "dismissed") && npc.NPC.Companion:
		return IDismiss, nil
	case u.any("walk out", "court me", "go out with me", "be my partner", "marry me", "will you marry", "be mine", "date me", "be together", "be my wife", "be my husband", "be my spouse"):
		return IRomance, nil
	case u.any("beautiful", "handsome", "gorgeous", "pretty", "cute", "love you", "kiss", "marry me", "date", "attractive", "lovely eyes", "fancy you"):
		return IFlirt, nil
	case u.any("buy", "sell", "trade", "shop", "wares", "goods", "prices", "for sale", "what do you sell", "selling") && !where:
		return ITrade, nil
	case u.any("need help", "any work", "work for me", "job for me", "help you", "task", "errand", "quest", "can i help", "favour", "favor", "jobs"):
		return IQuest, nil
	case who != nil && who != npc && where:
		return IWherePerson, who
	case where:
		if _, _, _, ok := w.placeQuery(u); ok {
			return IWherePlace, nil
		}
		if who != nil {
			return IWherePerson, who
		}
	}
	switch {
	case who != nil && who != npc && !u.any("your wife", "your husband", "your son", "your daughter", "your mother", "your father"):
		return IAboutPerson, who
	case u.any("think of me", "think about me", "like me", "about me", "trust me", "know me", "who am i", "know who i am", "hate me", "opinion of me", "feel about me", "friends"):
		return IAboutMe, nil
	case u.any("sick", "ill", "illness", "fever", "disease", "plague", "sickness", "cough", "coughing", "healthy") && w.realmPlaceIn(u) == "" && !u.any("how are you", "you feeling", "are you ill", "are you sick"):
		return ISickness, nil
	case u.any("war", "wars", "kingdom", "kingdoms", "realm", "guild", "guilds", "adventurers", "adventuring", "army", "armies", "battle", "plague", "sickness", "kingsbridge", "abroad", "far away", "outside world", "other lands", "neighbours", "border") || w.realmPlaceIn(u) != "":
		return IRealm, nil
	case u.any("history", "legend", "legends", "story", "stories", "old days", "ancient", "relic", "relics", "thread", "threads", "loom", "ruins", "tower", "war", "wars", "king", "queen", "ruler", "rules", "founded", "past", "lore", "myth", "tale", "tales", "long ago"):
		return IHistory, nil
	case u.any("crime", "crimes", "thief", "thieves", "steal", "stolen", "stole", "murder", "murdered", "killed", "prison", "jail", "cells", "bounty", "wanted", "law", "criminal", "criminals", "safe"):
		return ICrime, nil
	case u.any("news", "rumour", "rumours", "rumor", "rumors", "gossip", "heard", "happening", "happened", "new", "going on"):
		return INews, nil
	case u.any("family", "wife", "husband", "married", "spouse", "kids", "children", "child", "son", "daughter", "parents", "mother", "mum", "mom", "father", "dad", "baby", "single", "partner", "brother", "sister"):
		return IFamily, nil
	case u.any("how old", "age", "born", "birthday"):
		return IAge, nil
	case u.any("who are you", "your name", "name", "introduce", "yourself", "who is this"):
		return IName, nil
	case u.any("what are you doing", "doing", "busy", "up to", "right now", "today"):
		return IDoing, nil
	case u.any("job", "work", "do for a living", "profession", "what do you do", "occupation", "trade", "craft"):
		return IJob, nil
	case u.any("how are you", "feel", "feeling", "mood", "are you ill", "are you sick", "okay", "ok", "alright", "how is it going", "how goes", "happy", "sad", "tired", "hungry", "well"):
		return IMood, nil
	case u.any("dream", "dreams", "ambition", "goal", "goals", "wish", "hope", "future", "plans", "want in life", "aspire"):
		return IAmbition, nil
	case u.any("magic", "spell", "spells", "mana", "affinity", "mage", "wizard", "witch", "sorcery", "arcane", "cast"):
		return IMagic, nil
	case u.any("weather", "rain", "raining", "snow", "snowing", "season", "cold", "hot", "sunny", "storm", "winter", "summer", "spring", "autumn"):
		return IWeather, nil
	case u.any("time", "what day", "date", "year", "hour", "clock", "o'clock"):
		return ITime, nil
	case u.any("village", "town", "thistledown", "valley", "this place", "live here", "around here"):
		return IVillage, nil
	case u.any("hi", "hello", "hey", "greetings", "morning", "evening", "afternoon", "howdy", "yo", "hiya", "good day"):
		return IGreet, nil
	}
	return IUnknown, nil
}

// Converse answers one line from the player. The second result is "#end"
// when the villager ends the conversation and "#shop" when they open their
// wares.
func (w *World) Converse(npc *Actor, said string) (string, string) {
	p := w.Player
	w.claim(npc, VHonest)
	theirs := w.spokenTo(npc, p)
	if npc.Sleeping || theirs == w.homeTongue(p) || w.profOf(p, theirs) >= 0.97 {
		return w.converseCore(npc, said)
	}
	// they've little Common: what gets across, and in their tongue back
	_, prof := w.shared(p, npc)
	interp := w.interpreterFor(npc, theirs)
	if interp != nil {
		prof = math.Max(prof, w.profOf(interp, theirs))
	}
	u := newUtter(said)
	in, _ := w.Understand(u, npc)
	var reply, act string
	switch {
	case in == ISilent:
		return "", ""
	case u.any("teach me", "your language", "your tongue", "learn your", "how do you say", "teach you"):
		reply = w.languageLesson(npc)
		w.learnTongue(p, theirs, 0.006)
		return reply, ""
	case !limitedIntent(in, prof):
		reply = pickStr(w, "I am sorry, I do not understand.", "Slower? I not understand.", "*shakes head, smiling* No. I do not know these words.")
		w.claim(npc, VMisheard)
	default:
		reply, act = w.converseCore(npc, said)
	}
	spoken := heardIn(reply, theirs, w.profOf(p, theirs))
	w.learnTongue(p, theirs, 0.006)
	if interp != nil && spoken != reply {
		spoken += " (" + firstName(interp.Name) + ": \"" + translated(reply, theirs, w.profOf(interp, theirs)) + "\")"
	}
	return spoken, act
}

// converseCore: the answer in Common, whatever tongue it's then said in.
func (w *World) converseCore(npc *Actor, said string) (string, string) {
	n := npc.NPC
	p := w.Player
	r := n.R(p.ID)
	u := newUtter(said)
	in, who := w.Understand(u, npc)
	if who != nil && who != npc {
		n.ctxWho, n.ctxT = who.ID, w.Clock
	}
	child := n.Role == RoleChild || w.AgeOf(npc) < 16
	if in == ISilent {
		return "", ""
	}
	if npc.Sleeping {
		return "Zzz... mmh... five more minutes...", "#end"
	}
	// hostility shuts most doors
	if r.Aff < -55 && in != ISorry && in != IBye {
		return pickStr(w, "I've nothing to say to you.", "Go away.", "After what you did? No."), ""
	}
	// every real exchange makes you a little more familiar
	r.Fam = math.Min(100, r.Fam+0.6)
	n.Needs[NSocial] = math.Min(100, n.Needs[NSocial]+1.5)
	thanks := w.spaceThanks(npc, in)
	tired := w.chatter(npc)
	say := func(s string) (string, string) {
		if thanks != "" {
			s = thanks + " " + s
		}
		if tired != "" {
			s += " " + tired
		}
		return w.voice(npc, s, in), ""
	}
	if news := w.meetingNews(npc); news != "" {
		return say(news) // first, about the meeting
	}
	if u.any("favourite place", "favorite place", "where do you like to go", "your favourite spot") {
		return say(w.favouriteTalk(npc))
	}
	if u.any("like winter", "like summer", "like spring", "like autumn", "favourite season", "favorite season", "like this season", "time of year") {
		return say(w.seasonTalk(npc))
	}
	if u.any("don't like", "do not like", "i hate", "can't stand", "cannot stand", "not fond of", "i dislike", "not one for") {
		if l := w.TellDislike(npc, u); l != "" {
			return say(l)
		}
	}
	if u.any("favourite animal", "favorite animal") || u.any("i love", "i adore", "my favourite", "my favorite", "soft spot for") && animalIn(u.raw) != nil {
		if l := w.TellAnimal(npc, u.raw); l != "" {
			return say(l)
		}
	}
	if u.any("sleep", "blanket", "lie in", "early riser", "late riser", "wake me", "by the fire", "away from the fire") {
		if l := w.TellSleep(npc, u.raw); l != "" {
			return say(l)
		}
	}
	if u.any("favourite food", "favorite food", "i love eating", "my favourite", "my favorite") {
		if l := w.TellFavourite(npc, u); l != "" {
			return say(l)
		}
	}
	if u.any("dance", "dances", "dancing") || mentionedDance(u) != nil {
		return say(w.danceTalk(npc, u))
	}
	if u.any("teach me your gift", "your gift", "teach me that gift", "teach me your power", "share your gift") {
		return say(w.giftLesson(npc))
	}
	// asking them to use their power at a time and place: a meeting with
	// the service in it (threads_talk.go)
	if in == IMeet && w.knowsPowerOf(npc) && u.any("heal", "wounds", "magic", "power", "light the fire", "crops") {
		return say(w.scheduleService(npc, u))
	}
	// asking them to use their power, in your own words (threads_talk.go)
	if u.any("use your magic", "use your power", "with your magic", "your magic for", "heal me", "see to my wounds", "take me home", "light the fire", "light my fire", "water the crops", "read my magic", "what magic do i have", "wake my gift", "lay it on me") {
		if !w.knowsPowerOf(npc) {
			w.claim(npc, VHonest)
			return say(pickStr(w, "My magic? What makes you think I've any?", "I'm not sure what you take me for."))
		}
		if len(w.magicServices(npc)) == 0 {
			return say("There's nothing my magic could do for you just now, I think.")
		}
		r, _ := say(pickStr(w, "Maybe. What is it you want, exactly?", "I could. Tell me what."))
		return r, "#magic"
	}
	if u.any("any magic", "have magic", "got magic", "do magic", "a mage", "use magic", "can you cast") && !w.knowsPowerOf(npc) {
		r := n.R(p.ID)
		if r.Fam >= 30 && n.Magic.Awake && (r.Trust >= 30 || r.Aff >= 40) {
			w.learnPowerOf(npc)
			w.claim(npc, VHonest)
			if pw := powerByID[n.Magic.Power]; pw != nil {
				return say(fmt.Sprintf("...Since you ask. %s: %s. Keep it to yourself.", pw.Name, lowerFirst(pw.Class)))
			}
		}
		if n.Magic.Awake {
			w.claim(npc, VLie)
		} else {
			w.claim(npc, VHonest)
		}
		return say(pickStr(w, "Me? No.", "Not a scrap. Most of us haven't.", "Magic? No more than the next person."))
	}
	if u.any("truthsense", "tell when people lie", "tell when someone lies", "hear lies", "sense lies", "sense a lie", "know when someone lies", "know when people lie", "detect lies", "hear a lie", "feel a lie") {
		return say(w.truthsenseTalk(npc, u))
	}
	switch in {
	case IMeet:
		return say(w.ArrangeMeeting(npc, u))
	case ISupper:
		if w.playerHouse() == nil {
			return say("Supper where? You've no house of your own.")
		}
		return say(w.InviteToSupper(npc))
	case IGift:
		return w.voice(npc, pickStr(w, "Oh? For me?", "A present? Let's see."), in), "#give"
	case IGoAway:
		if b := w.playerHouse(); b != nil && w.BuildingAt(npc.Map, npc.X, npc.Y) == b {
			w.SetActivity(npc, w.planGoHome(npc, 60))
			return w.voice(npc, pickStr(w, "Oh. Right. I'll be off, then.", "Sorry, I'll go."), in), "#end"
		}
		r.Aff = math.Max(-100, r.Aff-1)
		return w.voice(npc, pickStr(w, "Charming. Fine.", "I'm going, I'm going."), in), "#end"
	}
	if l, end := w.boundary(npc, in); l != "" {
		act := ""
		if end {
			act = "#end"
		}
		return w.voice(npc, l, in), act
	}
	if n.Low > 0 && r.Aff >= 30 {
		n.Low = math.Max(0, n.Low-0.005) // someone who cares, asking
	}
	n.heardWords = len(strings.Fields(said))
	if w.misunderstands(npc, in) {
		return say(pickAmb(w, "Eh? Sorry, I didn't follow. Say that again?", "Hm? You've lost me. Again?", "Sorry, I was miles away. What was that?"))
	}

	switch in {
	case IGreet:
		h := w.Hour()
		part := "day"
		switch {
		case h < 12:
			part = "morning"
		case h < 18:
			part = "afternoon"
		default:
			part = "evening"
		}
		switch {
		case r.Fam < 5:
			return say(pickStr(w, "Hello there. I don't think we've met.", "Good "+part+", stranger.", "Oh! Hello. You're new here."))
		case r.Aff > 40:
			return say(pickStr(w, "There you are! Good "+part+"!", firstName(p.Name)+"! Lovely to see you.", "Good "+part+", friend."))
		case r.Aff < -15:
			return say(pickStr(w, "...What.", "Oh. It's you.", "Yes?"))
		}
		return say(pickStr(w, "Good "+part+".", "Hello again.", "Hello, "+firstName(p.Name)+"."))
	case IBye:
		return w.voice(npc, pickStr(w, "Take care.", "Safe roads.", "See you around.", "Off you go, then."), in), "#end"
	case IThanks:
		r.Aff = math.Min(100, r.Aff+0.5)
		return say(pickStr(w, "You're welcome.", "Any time.", "Don't mention it."))
	case ISorry:
		m := n.RecallAbout(p.ID, MemTheft, MemAssault, MemThreat, MemInsult, MemBrokenPromise)
		if m == nil || m.Str <= 0.1 {
			return say("Sorry? For what? You've done nothing to me.")
		}
		if r.Aff < -65 {
			return say("Sorry doesn't cover it.")
		}
		m.Str *= 0.4
		r.Aff = math.Min(100, r.Aff+8)
		n.Remember(w, MemApology, p.ID, 0.3, "apologised")
		n.Emo.Anger *= 0.5
		return say(pickStr(w, "...Fine. I accept your apology.", "Hm. Thank you for saying it.", "Alright. Don't make me regret it."))
	case IInsult:
		r.Aff -= 6
		n.Emo.Anger = math.Min(1, n.Emo.Anger+0.25)
		n.Remember(w, MemInsult, p.ID, 0.35, "insulted me")
		switch {
		case child:
			return w.voice(npc, "That's mean! I'm telling!", in), "#end"
		case n.Tr.Temper > 0.6 || n.Tr.Brave > 0.75:
			return say(pickStr(w, "Say that again. I dare you.", "Watch your mouth.", "You want to try that outside?"))
		}
		return w.voice(npc, pickStr(w, "Well! I don't have to listen to this.", "How rude.", "...I think you should go."), in), "#end"
	case IFlirt:
		return say(w.flirtReply(npc, child))
	case IDonate:
		if npc.Name == "Mira Venn" {
			return say(w.DonateFinds(npc))
		}
		return say("Mira at the Archive collects old things. Oswin might buy them, if you'd rather have coin.")
	case IBank:
		if npc.NPC.Role == RoleMerchant && npc != w.Caravan {
			if why := w.RefusesService(npc); why != "" {
				return say(why)
			}
			return w.voice(npc, "Your money's safe with me. Let's see.", in), "#bank"
		}
		return say("Oswin keeps the strongbox. He'll hold your gold, or lend you some.")
	case ISource:
		return say(w.sourceTalk(npc))
	case IHorseBuy:
		if npc.Name == "Gil Barrow" {
			return say(w.BuyHorse(npc))
		}
		return say("Gil Barrow breeds horses down at the farm. Ask him.")
	case IHouse:
		if npc.NPC.Role == RoleMerchant && npc != w.Caravan {
			return say(w.BuyCottage(npc))
		}
		if b := w.buildingNamed("Vacant Cottage"); b != nil && b.Owner == nil {
			return say("The Vacant Cottage by the south road's been empty a while. Oswin handles the deed.")
		}
		return say("No houses going that I know of.")
	case ICompanion:
		return say(w.AskCompanion(npc))
	case IDismiss:
		return say(w.Dismiss(npc, ""))
	case IRomance:
		switch {
		case r.Romance == RomMarried:
			return say("We're already married, you daft thing.")
		case r.Romance == RomEngaged:
			return say("I already said yes! Restday, at the chapel.")
		case r.Romance == RomCourting && p.P.Courting == npc.ID:
			return say(w.Propose(npc))
		}
		return say(w.AskCourt(npc))
	case ITrade:
		if why := w.RefusesService(npc); why != "" {
			return say(why)
		}
		if w.ShopOf(npc) != nil || n.Role == RoleInnkeeper {
			return w.voice(npc, "Have a look.", in), "#shop"
		}
		return say(pickStr(w, "I've nothing to sell. Try Oswin's shop on the square.", "Do I look like a merchant? Oswin's the man for that."))
	case IQuest:
		if n.Quest != nil && (n.Quest.State == QOffered || n.Quest.State == QActive) {
			s, _ := w.QuestTalk(npc)
			return say(s)
		}
		return say(pickStr(w, "Nothing I need right now. Kind of you to ask.", "Not today. Check the notice board in the square, folk post work there."))
	case IWherePerson:
		return say(w.whereIs(npc, who))
	case IAboutPerson:
		return say(w.aboutPerson(npc, who))
	case IAboutMe:
		if l, ok := w.politeLie(npc); ok {
			return say(l)
		}
		return say(w.aboutPlayer(npc))
	case IWherePlace:
		name, x, y, _ := w.placeQuery(u)
		return say(w.directions(npc, x, y, name))
	case IHistory:
		return say(w.tellHistory(npc, u))
	case ICrime:
		return say(w.crimeTalk(npc))
	case INews:
		return say(w.rumour(npc))
	case IFamily:
		return say(w.familyTalk(npc))
	case IAge:
		if u.any("birthday", "born") {
			return say(w.birthdayLine(npc))
		}
		age := int(w.AgeOf(npc))
		if child {
			return say(fmt.Sprintf("I'm %d! Nearly %d.", age, age+1))
		}
		if age > 60 && n.Tr.Cheer > 0.5 {
			return say(fmt.Sprintf("Old enough to know better. %d this year.", age))
		}
		if n.Tr.Temper > 0.6 {
			return say("Rude question. " + fmt.Sprint(age) + ", if you must know.")
		}
		return say(fmt.Sprintf("I'm %d.", age))
	case IName:
		return say(w.introduce(npc))
	case IJob:
		if t := w.tradeTalk(npc); t != "" {
			return say(w.jobTalk(npc) + " " + t)
		}
		return say(w.jobTalk(npc))
	case IDoing:
		if u.any("last night", "yesterday", "the night", "that night") {
			return say(w.nightAccount(npc))
		}
		return say(w.dayReport(npc))
	case IMood:
		return say(w.moodTalk(npc))
	case IAmbition:
		if t := w.apprenticeTalk(npc); t != "" {
			return say(t)
		}
		if n.Ambition == "" {
			return say("Dreams? I just want a quiet life.")
		}
		if r.Fam < 15 && n.Tr.Social < 0.5 {
			return say("That's a personal question for someone I barely know.")
		}
		line := pickStr(w, "One day I'd like to "+n.Ambition+".", "Honestly? I want to "+n.Ambition+". Don't laugh.", "Someday I'll "+n.Ambition+". You'll see.")
		if t := w.goalTalk(npc); t != "" {
			line += " " + t
		}
		return say(line)
	case IMagic:
		return say(w.magicTalk(npc))
	case IWeather:
		if n.Role == RoleFarmer || n.Role == RoleFisher || n.Role == RoleElder {
			return say(w.weatherTalk() + " " + w.forecastLine())
		}
		return say(w.weatherTalk())
	case ITime:
		return say(fmt.Sprintf("It's about %d o'clock. %s.", int(w.Hour()), w.DateString()))
	case IVillage:
		return say(w.villageTalk(npc))
	case IRealm:
		return say(w.realmTalk(npc, u))
	case ISickness:
		return say(w.sicknessTalk(npc))
	}
	// not understood
	w.claim(npc, VMisheard)
	if child {
		return say(pickStr(w, "Huh? You talk funny.", "I don't get it."))
	}
	return say(pickStr(w, "I'm not sure what you mean.", "Sorry, you've lost me.", "Hm? Say that another way?") +
		" " + pickStr(w, "Ask me about the village, or about someone.", "I can tell you who's who, or where things are.", "Folk ask me for news, mostly."))
}

// voice gives a line the speaker's manner. Cheerful interjections are kept
// for light topics, never for grief, crime or someone being gone.
func (w *World) voice(npc *Actor, s string, in Intent) string {
	orig := s
	n := npc.NPC
	r := n.R(w.Player.ID)
	light := false
	switch in {
	case IGreet, IThanks, IJob, IVillage, IWeather, ITime, IAge, IName, IDoing, IAmbition, IMagic, IQuest, ITrade:
		light = true
	}
	switch {
	case n.Role == RoleChild:
		if light && w.Rng.Chance(0.3) {
			s = pickStr(w, "Um... ", "Ooh! ", "Okay! ") + s
		}
	case n.Tr.Temper > 0.65 && r.Aff < 40:
		if w.Rng.Chance(0.35) {
			s = pickStr(w, "Hmph. ", "Tch. ", "Look. ") + s
		}
	case n.Tr.Social < 0.25:
		if w.Rng.Chance(0.4) {
			s = "... " + s
		}
	case n.Tr.Cheer > 0.75:
		if light && w.Rng.Chance(0.3) {
			s = pickStr(w, "Oh! ", "Ha! ", "Well now! ") + s
		}
	}
	return w.mannered(npc, s, in, s != orig)
}

// yearsAgo turns a history year into speech.
func (w *World) yearsAgo(y int) string {
	d := w.Year() - y
	switch {
	case d <= 1:
		return "just last year"
	case d < 20:
		return fmt.Sprintf("%d years ago", d)
	case d < 100:
		return fmt.Sprintf("some %d years ago", d/5*5)
	case d < 1000:
		return fmt.Sprintf("some %d years ago", d/50*50)
	}
	return fmt.Sprintf("more than %d years ago", d/1000*1000)
}

func (w *World) introduce(npc *Actor) string {
	n := npc.NPC
	r := n.R(w.Player.ID)
	r.Fam = math.Max(r.Fam, 10)
	name := npc.Name
	what := RoleTitles[n.Role]
	if n.Title != "" {
		what = n.Title
	}
	if n.Role == RoleChild {
		return "I'm " + firstName(name) + "! Who are YOU?"
	}
	place := ""
	if n.Work != nil && n.Role != RoleChild {
		place = " at " + n.Work.Name
	}
	return fmt.Sprintf("%s. I'm the %s%s.", name, lower(what), place)
}

func (w *World) jobTalk(npc *Actor) string {
	n := npc.NPC
	if n.Jailed {
		return "Right now my job is sitting in this cell."
	}
	if n.Role == RoleChild {
		return "I'm a kid! I don't have a job. I help sometimes, though."
	}
	what := RoleTitles[n.Role]
	if n.Title != "" {
		what = n.Title
	}
	s := "I'm the " + lower(what)
	if n.Work != nil {
		s += ", at " + n.Work.Name
	}
	s += "."
	for _, b := range n.Sched {
		if b.Kind == ActWork {
			s += fmt.Sprintf(" I work from %d to %d.", int(b.From), int(b.To)%24)
			break
		}
	}
	if w.ShopOf(npc) != nil {
		s += " Come and buy something, if you like."
	}
	return s
}

func (w *World) moodTalk(npc *Actor) string {
	n := npc.NPC
	if s := n.Sick; s != nil {
		switch {
		case s.Kind == 0:
			return "Full of cold. *sniff* I'll live."
		case s.Sev > 0.7:
			return "Bad. Very bad. I can barely lift my head."
		case s.Treated:
			return "I've " + s.Name() + ", but Elsie's been in to see me. I'm mending."
		}
		return "I've got " + s.Name() + ". Keep your distance."
	}
	if l := w.lowLine(npc); l != "" {
		return l
	}
	if l := bodyMoodLine(npc); l != "" {
		return l
	}
	if n.Uneasy > 0.3 && n.UneasyWhy != "" {
		return "On edge, truth be told. I've not slept right since " + n.UneasyWhy + "."
	}
	if n.Bright > 0.35 && n.BrightWhy != "" {
		return "Never better! " + n.BrightWhy
	}
	mood, _ := n.Mood()
	why := ""
	if m := n.recentStrongMemory(); m != nil {
		switch m.Kind {
		case MemGrief:
			why = " I'm still grieving, if I'm honest."
		case MemWolves:
			why = " Those wolves have me on edge."
		case MemFire:
			why = " I keep thinking about that fire."
		case MemMarried:
			why = " I got married, you know!"
		case MemChild:
			why = " We've a new little one at home."
		case MemTheft, MemAssault:
			why = " Someone's done me wrong lately."
		}
	}
	base := map[string]string{
		"frightened": "Scared, honestly.", "angry": "Angry. Don't push me.", "downcast": "A bit low.",
		"exhausted": "Worn out.", "hungry": "Hungry enough to eat a horse.", "cheerful": "Wonderful, thank you!",
		"stressed": "Stretched thin.", "content": "Well enough.",
	}[mood]
	return base + why
}

func (n *NPC) recentStrongMemory() *Memory {
	var best *Memory
	for _, m := range n.Mem {
		if m.Str > 0.3 && (best == nil || m.Str*m.Sev > best.Str*best.Sev) {
			best = m
		}
	}
	return best
}

// whereIs answers from where the person actually is right now.
func (w *World) whereIs(npc, who *Actor) string {
	if who == nil {
		return "Who? I don't know anyone by that name."
	}
	fn := firstName(who.Name)
	if who == npc {
		return "I'm right here!"
	}
	wn := who.NPC
	if wn.Dead {
		return fn + "? " + fn + " is gone. " + w.deathLine(who)
	}
	if wn.Away != "" {
		return awayLine(who)
	}
	if who.Removed {
		return "No one's seen " + fn + " in a long while."
	}
	if wn.Jailed {
		return fn + " is in the cells at the Warden post."
	}
	if who.CarriedBy != nil {
		return "Last I saw, " + fn + " was being carried off by " + firstName(who.CarriedBy.Name) + "!"
	}
	if wn.Sick.bedridden() {
		home := "at home"
		if wn.Home != nil {
			home = "at " + wn.Home.Name
		}
		ill := wn.Sick.Name()
		return fn + "'s ill in bed " + home + ". " + strings.ToUpper(ill[:1]) + ill[1:] + ", poor thing."
	}
	if who.Map == npc.Map && dist(who.X, who.Y, npc.X, npc.Y) < 9*TS {
		return pickStr(w, fn+"'s right over there.", "Just there, look.", "Turn around!")
	}
	// out of sight: what they believe, which may not be so
	if b, guess := w.believedPlace(npc, who); guess {
		if w.BuildingAt(who.Map, who.X, who.Y) != b {
			w.claim(npc, VMistaken)
		} else {
			w.claim(npc, VUnsure)
		}
		return pickStr(w, "At this hour? I'd think "+fn+"'s at "+b.Name+".", fn+" should be at "+b.Name+" about now.")
	}
	doing := ""
	if wn.Act != nil {
		doing = ", " + wn.Act.Label
	}
	if who.Map != w.Over {
		if who.Map.Name == "Old Mine" || strings.Contains(strings.ToLower(who.Map.Name), "mine") {
			return fn + " went down the old mine" + doing + "."
		}
		return fn + " is at " + who.Map.Name + doing + "."
	}
	if b := w.BuildingAt(who.Map, who.X, who.Y); b != nil {
		if who.Sleeping {
			return "At this hour? Asleep at " + b.Name + ", I'd think."
		}
		return pickStr(w, "I'd try "+b.Name+".", fn+" should be at "+b.Name+doing+".")
	}
	if pl := w.placeName(who.X, who.Y); pl != "village" {
		return fn + " was out by the " + pl + doing + ", last I saw."
	}
	return fn + " was out and about" + doing + ", last I saw."
}

func (w *World) deathLine(who *Actor) string {
	wn := who.NPC
	s := "Died " + dateOfDay(wn.DeathDay)
	if wn.DeathCause != "" {
		s += ", " + wn.DeathCause
	}
	return s + "."
}

// aboutPerson: who they are, how the speaker feels about them, and one
// thing the speaker knows about them.
func (w *World) aboutPerson(npc, who *Actor) string {
	n := npc.NPC
	wn := who.NPC
	fn := firstName(who.Name)
	rel := n.R(who.ID)
	var parts []string
	kin := ""
	switch {
	case n.Spouse == who.ID:
		kin = "my " + pickByLook(who, "husband", "wife", "spouse")
	case contains(n.Children, who.ID):
		kin = "my " + pickByLook(who, "son", "daughter", "child")
	case n.Parents[0] == who.ID || n.Parents[1] == who.ID:
		kin = "my " + pickByLook(who, "father", "mother", "parent")
	case rel.Kin != "":
		kin = "my " + rel.Kin
	}
	what := lower(RoleTitles[wn.Role])
	if wn.Title != "" {
		what = lower(wn.Title)
	}
	if kin != "" {
		parts = append(parts, fmt.Sprintf("%s? That's %s.", fn, kin))
	} else if wn.Role == RoleChild {
		parts = append(parts, fmt.Sprintf("%s's one of the village kids.", fn))
	} else {
		parts = append(parts, fmt.Sprintf("%s's the %s.", fn, what))
	}
	if wn.Dead {
		parts = append(parts, w.deathLine(who))
		if rel.Aff > 20 || kin != "" {
			parts = append(parts, "I miss them.")
		}
		return strings.Join(parts, " ")
	}
	switch {
	case rel.Romance == 2 || n.Courting == who.ID:
		parts = append(parts, "We've been... walking out together. Don't tell anyone.")
	case rel.Aff > 60:
		parts = append(parts, pickStr(w, "I'd trust them with my life.", "One of the best people I know."))
	case rel.Aff > 25:
		parts = append(parts, pickStr(w, "I'm fond of them.", "Good sort."))
	case rel.Aff > -10:
		parts = append(parts, pickStr(w, "We get on alright.", "Don't know them that well, honestly."))
	case rel.Aff > -45:
		parts = append(parts, pickStr(w, "We don't see eye to eye.", "I keep my distance."))
	default:
		parts = append(parts, pickStr(w, "Can't stand them.", "Don't get me started."))
	}
	if rel.Fam > 25 && wn.Role != RoleChild {
		if l := mannerRemark[w.mannerOf(who)]; l != "" {
			parts = append(parts, l)
		}
	}
	if wn.Low > 0.45 && rel.Aff > 20 {
		parts = append(parts, "They've been low lately, poor soul. I've been meaning to call round.")
	}
	if wn.Jailed {
		parts = append(parts, "They're locked up at the moment.")
	}
	if wn.Sick != nil {
		parts = append(parts, "They're down with "+wn.Sick.Name()+" just now.")
	}
	// one thing the speaker heard about them
	var best *Event
	for _, ev := range w.Events {
		if n.Knows[ev.ID] && (ev.Who == who.ID || ev.Victim == who.ID) && ev.Kind != EvGift {
			if best == nil || ev.Sal > best.Sal || ev.Day > best.Day {
				best = ev
			}
		}
	}
	if best != nil {
		n.lastTold = best.ID
		parts = append(parts, w.eventText(best, npc)+w.storyClaim(best, npc))
	} else if wn.Ambition != "" && rel.Fam > 30 {
		parts = append(parts, fmt.Sprintf("They've always wanted to %s.", wn.Ambition))
	}
	return strings.Join(parts, " ")
}

// pickByLook chooses a kin word from the person's pronouns.
func pickByLook(a *Actor, male, female, neutral string) string {
	if a.NPC != nil {
		switch a.NPC.Pron {
		case "he":
			return male
		case "she":
			return female
		}
	}
	return neutral
}

func contains(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func (w *World) aboutPlayer(npc *Actor) string {
	n := npc.NPC
	p := w.Player
	r := n.R(p.ID)
	if r.Fam < 5 {
		fame := 0.0
		for _, f := range p.P.Fame {
			fame = math.Max(fame, f)
		}
		if fame > 30 {
			return "I've heard of you, I think. People talk."
		}
		return "I don't know you. Should I?"
	}
	var bits []string
	switch {
	case r.Romance >= 2:
		bits = append(bits, "You know how I feel about you.")
	case r.Aff > 60:
		bits = append(bits, "You're one of my favourite people, if you must know.")
	case r.Aff > 25:
		bits = append(bits, "I like you. You're alright.")
	case r.Aff > -10:
		bits = append(bits, "I don't know what to make of you yet.")
	case r.Aff > -40:
		bits = append(bits, "I'm wary of you.")
	default:
		bits = append(bits, "Honestly? I don't like you.")
	}
	if l := w.opinionLine(npc); l != "" {
		bits = append(bits, l)
	}
	if m := n.RecallAbout(p.ID, MemTheft, MemAssault, MemThreat, MemInsult, MemBrokenPromise); m != nil && m.Str > 0.2 {
		bits = append(bits, "I haven't forgotten that you "+m.Note+".")
	} else if m := n.RecallAbout(p.ID, MemRescued, MemHelped, MemQuestDone, MemGift); m != nil && m.Str > 0.2 {
		bits = append(bits, "You "+m.Note+". That meant something.")
	}
	return strings.Join(bits, " ")
}

func (w *World) familyTalk(npc *Actor) string {
	n := npc.NPC
	var bits []string
	if n.Spouse != 0 {
		if s := w.actorByID(n.Spouse); s != nil {
			if s.NPC != nil && s.NPC.Dead {
				bits = append(bits, fmt.Sprintf("I was married to %s. %s", s.Name, w.deathLine(s)))
			} else {
				bits = append(bits, fmt.Sprintf("I'm married to %s.", s.Name))
			}
		}
	} else if n.Courting != 0 {
		if s := w.actorByID(n.Courting); s != nil {
			bits = append(bits, fmt.Sprintf("I'm courting %s, if you must know.", firstName(s.Name)))
		}
	} else if n.Role != RoleChild && w.AgeOf(npc) >= 18 {
		bits = append(bits, pickStr(w, "Not married.", "No spouse, no.", "Single. Happily, mostly."))
	}
	var kids []string
	for _, c := range n.Children {
		if a := w.actorByID(c); a != nil && a.NPC != nil && !a.NPC.Dead {
			kids = append(kids, firstName(a.Name))
		}
	}
	if len(kids) == 1 {
		bits = append(bits, "We've one child, "+kids[0]+".")
	} else if len(kids) > 1 {
		bits = append(bits, fmt.Sprintf("Children: %s.", joinAnd(kids)))
	}
	if n.Expecting > 0 {
		bits = append(bits, "And another on the way!")
	}
	var parents []string
	for _, pid := range n.Parents {
		if pid == 0 {
			continue
		}
		if a := w.actorByID(pid); a != nil {
			if a.NPC != nil && a.NPC.Dead {
				parents = append(parents, a.Name+" (rest their soul)")
			} else {
				parents = append(parents, a.Name)
			}
		}
	}
	if len(parents) > 0 {
		bits = append(bits, "My parents are "+joinAnd(parents)+".")
	}
	if len(bits) == 0 {
		return "No family to speak of. The village is family enough."
	}
	return strings.Join(bits, " ")
}

func joinAnd(xs []string) string {
	switch len(xs) {
	case 0:
		return ""
	case 1:
		return xs[0]
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
}

// tellHistory: an old story this person actually knows, or the ruler, or a
// relic rumour. What they tell you goes in your Chronicle.
func (w *World) tellHistory(npc *Actor, u *utter) string {
	n := npc.NPC
	p := w.Player
	if u.any("ruler", "rules", "king", "queen", "lord", "lady") && w.Ruler != "" {
		return "The valley answers to " + w.Ruler + ", far off as they are."
	}
	if npc.Name == "Brother Aldo" && w.relicWhere("monks") >= 0 && (u.any("relic", "relics") || w.relicNamed(u) == w.relicWhere("monks")) {
		return w.AskMonkRelic(npc)
	}
	if npc == w.Caravan && w.relicForSale() >= 0 {
		return fmt.Sprintf("Funny you should ask. I'm carrying %s, if you've %d gold. Don't tell the Wardens.", w.Relics[w.relicForSale()].Name, caravanRelicPrice)
	}
	if u.any("relic", "relics", "thread", "threads", "loom") && len(w.Relics) > 0 {
		learned := n.Role == RoleScholar || n.Role == RolePriest || n.Role == RoleElder
		var pool []*Relic
		for _, rl := range w.Relics {
			if !rl.Found {
				pool = append(pool, rl)
			}
		}
		if len(pool) == 0 {
			return "They say all seven relics have been found. Strange times."
		}
		rl := pool[w.Rng.Intn(len(pool))]
		if learned {
			p.P.Codex["relic:"+rl.Name] = true
			return fmt.Sprintf("Seven relics were spun from the old threads. %s is one: %s %s", rl.Name, rl.Desc, rl.Clue)
		}
		return "Seven relics, they say, from before the Unweaving. Ask Mira at the Archive, she knows more."
	}
	// legends this person has actually heard
	var known []*Event
	for _, ev := range w.Events {
		if ev.Kind == EvLegend && n.Knows[ev.ID] {
			known = append(known, ev)
		}
	}
	scholar := n.Role == RoleScholar || n.Role == RoleElder || n.Role == RolePriest
	if scholar {
		if h := w.LoreFor(w.Player); h != nil {
			p.P.LearnLore(h)
			when := w.yearsAgo(h.Year)
			return pickStr(w, "Long ago, "+when+": ", "The old records say that "+when+": ") + h.Text
		}
	}
	if len(known) > 0 {
		ev := known[w.Rng.Intn(len(known))]
		for _, h := range w.History {
			if h.Text == ev.Text {
				p.P.LearnLore(h)
			}
		}
		return w.eventText(ev, npc) + w.storyClaim(ev, npc)
	}
	if n.Role == RoleChild {
		return "Nan tells stories about the old days. Ask her!"
	}
	return pickStr(w, "I'm no scholar. Mira at the Archive knows the old stories.", "History? Ask Nan, or Mira at the Archive. I just live here.")
}

func (w *World) crimeTalk(npc *Actor) string {
	n := npc.NPC
	var crimes []*Event
	for _, ev := range w.Events {
		if ev.Crime && n.Knows[ev.ID] {
			crimes = append(crimes, ev)
		}
	}
	var jailed []string
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Jailed && !a.NPC.Dead {
			jailed = append(jailed, firstName(a.Name))
		}
	}
	var bits []string
	switch {
	case w.Crime.Level > 3:
		bits = append(bits, "It's bad. Wardens are everywhere and everyone's jumpy.")
	case w.Crime.Level > 1.5:
		bits = append(bits, "There's been trouble lately. I lock my door now.")
	default:
		bits = append(bits, "Thistledown's quiet, mostly. The Wardens see to that.")
	}
	if len(crimes) > 0 {
		sort.Slice(crimes, func(i, j int) bool { return crimes[i].Day > crimes[j].Day })
		n.lastTold = crimes[0].ID
		bits = append(bits, "Last I heard, "+lower(w.eventText(crimes[0], npc))+w.storyClaim(crimes[0], npc))
	}
	if len(jailed) > 0 {
		bits = append(bits, "In the cells right now: "+joinAnd(jailed)+".")
	}
	if p := w.Player; p.P != nil && w.Crime.Bounty > 0 && n.R(p.ID).Aff < 20 {
		bits = append(bits, fmt.Sprintf("And there's a %d gold bounty on your head, so I'd mind myself.", w.Crime.Bounty))
	}
	return strings.Join(bits, " ")
}

func (w *World) magicTalk(npc *Actor) string {
	n := npc.NPC
	m := n.Magic
	if n.Role == RoleScholar {
		return "Everyone has a little of it. Most never learn to use it. I can teach you, for a fee."
	}
	switch {
	case m.Rare != "":
		return "I... have a gift. " + m.Rare + ". I don't talk about it much."
	case m.Potential > 0.7:
		af := ""
		if m.Affinity >= 0 && m.Affinity < len(AffNames) {
			af = " Mine runs to " + AffNames[m.Affinity] + "."
		}
		return "Mira says I've a strong spark." + af
	case m.Potential > 0.35:
		return "I can light a candle with it on a good day. That's about all."
	}
	return pickStr(w, "Magic? Not me. Not a drop.", "I leave that to the Archive folk.")
}

func (w *World) weatherTalk() string {
	if w.inDrought() {
		if w.cisternBuilt() {
			return "Not a drop in weeks. Thank goodness for the cistern; we'd have lost the crops."
		}
		return "Not a drop in weeks. The wells are for drinking, and the gardens are cracking."
	}
	if w.hardWinter() {
		return "A hard winter, this. The worst in years. Look in on the old folk."
	}
	s := SeasonNames[w.Season()]
	k := "clear"
	if w.Weather != nil {
		k = strings.ToLower(WeatherNames[w.Weather.Kind])
		if w.Weather.Snow > 0.2 {
			k = "snowing"
		} else if w.Weather.Rain > 0.3 {
			k = "raining"
		}
	}
	switch k {
	case "snowing":
		return "Snowing, and " + s + " not done yet. Keep warm."
	case "raining", "rain":
		return "Wet. The Wend'll be up by tonight."
	case "storm":
		return "A proper storm. Stay indoors if you've sense."
	case "fog":
		return "Foggy. Wolves like fog."
	}
	return "Fine " + strings.ToLower(s) + " weather, for now."
}

func (w *World) villageTalk(npc *Actor) string {
	alive, born, died := 0, 0, 0
	for _, a := range w.Actors {
		if a.NPC == nil {
			continue
		}
		if a.NPC.Dead {
			died++
			continue
		}
		if !a.Removed {
			alive++
		}
		if a.NPC.Born > 0 {
			born++
		}
	}
	s := fmt.Sprintf("Thistledown. About %d of us, give or take.", alive)
	if born > 0 {
		s += fmt.Sprintf(" %d born since last winter's tally.", born)
	}
	if died > 0 {
		s += fmt.Sprintf(" We've buried %d.", died)
	}
	return s + " " + pickStr(w, "It's a good place, mostly.", "Quiet. Too quiet, some say.", "The wolves are the worst of it.")
}

func (w *World) flirtReply(npc *Actor, child bool) string {
	n := npc.NPC
	p := w.Player
	r := n.R(p.ID)
	// romance is only ever between adults
	if child || w.AgeOf(npc) < 18 || (p.P != nil && p.P.Age < 18) {
		return pickStr(w, "Huh? You're weird.", "That's not a thing you say to me.")
	}
	if n.Spouse != 0 && n.Spouse != p.ID {
		return "I'm married. Mind yourself."
	}
	if r.Fam < 20 {
		r.Aff -= 1
		return pickStr(w, "We've only just met!", "Bit forward, aren't you?")
	}
	if r.Aff > 45 {
		r.Attract = math.Min(100, r.Attract+4)
		r.Aff = math.Min(100, r.Aff+1)
		n.Emo.Embarrass = 0.7
		return pickStr(w, "Oh! I... thank you. You're not so bad yourself.", "Stop it, you'll make me blush.")
	}
	return pickStr(w, "Ha. Nice try.", "I don't think of you that way. Not yet, anyway.")
}

// TalkPanel is the typed conversation window. Suggestions underneath can be
// clicked or picked with a controller; they're sent through the same reader.
type TalkPanel struct {
	NPC    *Actor
	line   []rune
	log    []string
	sugg   []string
	sel    int
	t      float64
	closed bool
	tx     int // left edge of the text column, right of the portrait
}

func (m *TalkPanel) Name() string { return "talk" }

func (m *TalkPanel) OnClose(g *Game) {
	if m.NPC.Talking == g.W.Player {
		m.NPC.Talking = nil
	}
}

func (m *TalkPanel) suggestions(w *World) []string {
	s := []string{"Who are you?", "How are you?", "Any news?", "What do you do?"}
	n := m.NPC.NPC
	if n.R(w.Player.ID).Fam > 10 {
		s = append(s, "Tell me about your family.")
	}
	s = append(s, "What do you think of me?", "Tell me an old story.")
	// someone they care about
	best, ba := (*Actor)(nil), 20.0
	for _, a := range w.Actors {
		if a != m.NPC && a.NPC != nil && !a.NPC.Dead && !a.Removed && n.R(a.ID).Aff > ba {
			best, ba = a, n.R(a.ID).Aff
		}
	}
	if best != nil {
		s = append(s, "Where is "+firstName(best.Name)+"?")
	}
	return append(s, "Goodbye.")
}

func (m *TalkPanel) ask(g *Game, text string) bool {
	w := g.W
	text = strings.TrimSpace(text)
	if text == "" {
		return false
	}
	m.log = append(m.log, "You: "+text)
	if w.Player.hasFx("mute") {
		m.log = append(m.log, "(No sound comes: the Law of Silence has your voice. Signs, or the written word, will have to do.)")
		return false
	}
	reply, act := w.Converse(m.NPC, text)
	if reply != "" {
		m.log = append(m.log, firstName(m.NPC.Name)+": "+reply+w.senseClaim(m.NPC))
		m.NPC.Say(reply, 4)
	}
	if len(m.log) > 40 {
		m.log = m.log[len(m.log)-40:]
	}
	switch act {
	case "#end":
		m.closed = true
		return true
	case "#give":
		g.UI.close(m)
		g.UI.open(&GiveMenu{NPC: m.NPC})
		return true
	case "#magic":
		g.UI.close(m)
		opts := g.W.magicServices(m.NPC)
		g.UI.open(&Wheel{NPC: m.NPC, opts: append(opts, wheelOpt{"Never mind", nil}), sub: true, init: true})
		return true
	case "#bank":
		g.UI.close(m)
		g.UI.open(&BankMenu{Banker: m.NPC})
		return true
	case "#shop":
		b := w.ShopOf(m.NPC)
		if b == nil {
			b = m.NPC.NPC.Work
		}
		if b.Kind == BTavern && m.NPC.NPC.Role == RoleCook {
			b = w.BuildingByKind(BTavern)
		}
		g.UI.close(m)
		g.UI.open(&ShopMenu{B: b, Keeper: m.NPC})
		return true
	}
	return false
}

func (m *TalkPanel) Update(g *Game) bool {
	in := g.In
	w := g.W
	m.t += 1.0 / 60
	if m.closed {
		return true
	}
	if m.sugg == nil {
		m.sugg = m.suggestions(w)
		m.NPC.Talking = w.Player
		m.NPC.FaceToward(w.Player.X, w.Player.Y)
		// the key that opened this window must not type into it
		in.Text = in.Text[:0]
		in.Backspace = 0
		return false
	}
	for _, r := range in.Text {
		switch {
		case r == '\n' || r == '\r':
			if len(m.line) == 0 && in.UsingPad {
				break
			}
			done := m.ask(g, string(m.line))
			m.line = m.line[:0]
			if done {
				in.Text = in.Text[:0]
				return m.closed
			}
		case r >= 32 && len(m.line) < 90:
			m.line = append(m.line, r)
		}
	}
	in.Text = in.Text[:0]
	for ; in.Backspace > 0; in.Backspace-- {
		if len(m.line) > 0 {
			m.line = m.line[:len(m.line)-1]
		}
	}
	// Esc leaves; controllers pick a suggestion with up/down and A, B leaves
	if in.Pressed(e.AMenu) {
		return true
	}
	if in.UsingPad {
		if in.Pressed(e.ACancel) {
			return true
		}
		if in.Pressed(e.AUp) {
			m.sel = (m.sel + len(m.sugg) - 1) % len(m.sugg)
		}
		if in.Pressed(e.ADown) {
			m.sel = (m.sel + 1) % len(m.sugg)
		}
		if in.Pressed(e.AConfirm) {
			if m.ask(g, m.sugg[m.sel]) {
				return m.closed
			}
		}
	}
	// mouse on a suggestion
	if in.MouseClicked(0) {
		for i := range m.sugg {
			x, y, ww, hh := m.chipRect(i)
			if in.MouseX >= x && in.MouseX < x+ww && in.MouseY >= y && in.MouseY < y+hh {
				in.ConsumeMouse(0)
				if m.ask(g, m.sugg[i]) {
					return m.closed
				}
			}
		}
	}
	// walk away and the conversation ends
	if dist(w.Player.X, w.Player.Y, m.NPC.X, m.NPC.Y) > 5*TS || m.NPC.Map != w.Player.Map {
		return true
	}
	return false
}

const talkX, talkY, talkW, talkH = 20, 150, 600, 196

func (m *TalkPanel) chipRect(i int) (int, int, int, int) {
	// chips flow in rows under the input line, wrapping before overflow
	if m.tx == 0 {
		m.tx = talkX + 80
	}
	x, y := m.tx, talkY+talkH-38
	for j := 0; j <= i; j++ {
		cw := len(m.sugg[j])*6 + 10
		if x+cw > talkX+talkW-8 && x != m.tx {
			x = m.tx
			y += 15
		}
		if j == i {
			return x, y, cw, 13
		}
		x += cw + 4
	}
	return x, y, 0, 0
}

func (m *TalkPanel) Draw(g *Game, fb *Img) {
	panel(fb, talkX, talkY, talkW, talkH)
	if m.NPC.Sheet != nil {
		mood := 0
		if m.NPC.NPC != nil {
			_, mood = m.NPC.NPC.Mood()
		}
		pt := actorPortrait(m.NPC, int(m.t*6)%2 == 0 && m.NPC.BubbleT > 0, mood)
		fb.Draw(pt, talkX+10, talkY+12)
		m.tx = talkX + 10 + pt.W + 10
	}
	tx := m.tx
	if tx == 0 {
		tx = talkX + 80
	}
	header(fb, tx-2, talkY+6, m.NPC.Name)
	// log, newest at the bottom
	var lines []struct {
		s   string
		you bool
	}
	k := tsc()
	for _, l := range m.log {
		you := strings.HasPrefix(l, "You: ")
		for _, wl := range wrapText(l, (talkX+talkW-tx-12)/k) {
			lines = append(lines, struct {
				s   string
				you bool
			}{wl, you})
		}
	}
	maxL := 8 / k
	if len(lines) > maxL {
		lines = lines[len(lines)-maxL:]
	}
	y := talkY + 28
	for _, l := range lines {
		col := uiInk
		if l.you {
			col = uiInk2
		}
		fb.Text(tx, y, l.s, col, k)
		y += 11 * k
	}
	if len(m.log) == 0 {
		fb.Text(tx, y, "Type anything and press Enter. Ask about people, places, the past...", uiInk2, 1)
	}
	// input line
	iy := talkY + talkH - 56
	fb.FillRect(tx-4, iy-2, talkX+talkW-tx-8, 14, uiParch2)
	cur := ""
	if int(m.t*2)%2 == 0 {
		cur = "_"
	}
	fb.Text(tx, iy+1, "> "+string(m.line)+cur, uiSel, 1)
	for i, s := range m.sugg {
		x, cy, cw, chh := m.chipRect(i)
		bg := uiParch2
		if g.In.UsingPad && i == m.sel {
			bg = uiGold
		}
		fb.FillRect(x, cy, cw, chh, bg)
		fb.Text(x+5, cy+3, s, uiInk, 1)
	}
	fb.Text(talkX+10, talkY+talkH-12, "Esc: leave", uiInk2, 1)
}

func wrapText(s string, width int) []string { return e.Wrap(s, width) }

// realmPlaceIn finds a kingdom or settlement of the wider realm named in the
// sentence (Thistledown itself doesn't count).
func (w *World) realmPlaceIn(u *utter) string {
	if w.Realm == nil {
		return ""
	}
	for _, k := range w.Realm.Kingdoms {
		if k.Name != "Hearthmoor" && u.any(strings.ToLower(k.Name)) {
			return k.Name
		}
	}
	if u.any("hearthmoor") {
		return "Hearthmoor"
	}
	for _, s := range w.Realm.Settlements {
		if !s.Home && u.any(strings.ToLower(s.Name)) {
			return s.Name
		}
	}
	return ""
}

// realmTalk: what this villager has heard of the wider world. Only news that
// has reached the valley, and only what they personally heard.
func (w *World) realmTalk(npc *Actor, u *utter) string {
	n := npc.NPC
	r := w.Realm
	if r == nil {
		return "The world beyond the valley? I couldn't tell you."
	}
	place := w.realmPlaceIn(u)
	// who rules?
	if u.any("rules", "ruler", "rule", "king", "queen", "throne", "crown", "reigns") {
		k := r.K("Hearthmoor")
		if place != "" && r.K(place) != nil {
			k = r.K(place)
		}
		return fmt.Sprintf("%s sits the throne of %s, in %s. Last I heard, anyway.", k.KnownRuler, k.Name, k.Capital)
	}
	// what kind of news are they after?
	var topic []string
	switch {
	case u.any("war", "wars", "battle", "army", "armies", "fighting", "border"):
		topic = []string{"war", "War", "Battle", "battle", "sacked", "Peace", "raiders", "Raiders", "blows"}
	case u.any("plague", "sickness", "fever", "disease", "sick", "ill", "illness"):
		topic = []string{"sickness", "fever"}
	case u.any("guild", "guilds"):
		topic = []string{"guild", "Company", "Brotherhood", "Order", "Circle", "Collegium", "Society", "Sisters", "Hands"}
	case u.any("adventurers", "adventuring", "party", "parties"):
		topic = []string{"party", "returned", "came back", "never came back", "hung up"}
	}
	var heard []*Event
	for _, ev := range w.Events {
		if ev.Kind != EvRealm || !n.Knows[ev.ID] {
			continue
		}
		if place != "" && !strings.Contains(ev.Text, place) && ev.Place != place {
			continue
		}
		if len(topic) > 0 {
			hit := false
			for _, t := range topic {
				if strings.Contains(ev.Text, t) {
					hit = true
				}
			}
			if !hit {
				continue
			}
		}
		heard = append(heard, ev)
	}
	sort.SliceStable(heard, func(i, j int) bool { return heard[i].Day > heard[j].Day })
	var bits []string
	if place != "" {
		if k := r.K(place); k != nil {
			bits = append(bits, fmt.Sprintf("%s? Ruled by %s, last I heard, from %s.", k.Name, k.KnownRuler, k.Capital))
		} else if s := r.S(place); s != nil && s.Known {
			bits = append(bits, fmt.Sprintf("%s is a %s in %s.", s.Name, s.Kind, s.Kingdom))
		} else if s != nil {
			bits = append(bits, "Never heard of it.")
		}
	}
	if u.any("war", "wars", "battle", "army", "fighting") {
		for _, wr := range r.Wars {
			if wr.End == 0 && wr.Known && (wr.A == "Hearthmoor" || wr.B == "Hearthmoor") {
				foe := wr.B
				if foe == "Hearthmoor" {
					foe = wr.A
				}
				bits = append(bits, fmt.Sprintf("We're at war with %s. %s.", foe, pickStr(w, "Pray it stays far from here", "Prices are up already", "The Wardens are worried")))
			}
		}
	}
	switch {
	case len(heard) > 0:
		n.lastTold = heard[0].ID
		bits = append(bits, "Latest I heard: "+heard[0].Text)
		if len(heard) > 1 && n.Tr.Social > 0.5 {
			bits = append(bits, "And before that: "+heard[1].Text)
		}
	case len(topic) > 0 && len(bits) == 0:
		bits = append(bits, "I haven't heard anything about that.")
	case len(bits) == 0 && n.Role == RoleTraveller:
		bits = append(bits, "Quiet on the roads, for once.")
	case len(bits) == 0:
		bits = append(bits, pickStr(w, "News from outside comes with the caravan. Ask Corin when he's in.", "I don't hear much from beyond the valley. Marta at the Kettle might."))
	}
	return strings.Join(bits, " ")
}

// sicknessTalk: who this villager knows is ill, and any word of sickness
// from outside.
func (w *World) sicknessTalk(npc *Actor) string {
	n := npc.NPC
	seen := map[int]bool{}
	var ill []string
	for _, ev := range w.Events {
		if ev.Kind != EvSick || !n.Knows[ev.ID] || seen[ev.Who] {
			continue
		}
		seen[ev.Who] = true
		if a := w.actorByID(ev.Who); a != nil && a.NPC != nil && a.NPC.Sick != nil && !a.NPC.Dead && a != npc {
			ill = append(ill, fmt.Sprintf("%s (%s)", firstName(a.Name), a.NPC.Sick.Name()))
		}
	}
	var bits []string
	if n.Sick != nil {
		bits = append(bits, "I'm ill myself, with "+n.Sick.Name()+".")
	}
	switch len(ill) {
	case 0:
		if n.Sick == nil {
			bits = append(bits, "Everyone's well, as far as I know. Touch wood.")
		}
	default:
		bits = append(bits, "Ill just now: "+joinAnd(ill)+". Elsie's doing the rounds.")
	}
	var news *Event
	for _, ev := range w.Events {
		if ev.Kind == EvRealm && n.Knows[ev.ID] && (strings.Contains(ev.Text, "fever") || strings.Contains(ev.Text, "sickness")) {
			if news == nil || ev.Day > news.Day {
				news = ev
			}
		}
	}
	if news != nil {
		bits = append(bits, "And from outside: "+news.Text)
	}
	return strings.Join(bits, " ")
}
