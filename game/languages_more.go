package game

import (
	"fmt"
	"strings"
)

// More of the realm's tongues (FREE §281, §283; WWL §152):
//
//   - Grammars at the Archive: for each tongue the scholar knows well
//     there's a grammar of it on the shelves, in their hand. Studying it
//     teaches you that tongue a little, once a day, but only so far:
//     books take you to getting by, and the rest needs speaking.
//   - Trade abroad goes by tongue: speak the town's well (or have an
//     interpreter by you) and you get fair prices; a stranger with no
//     word of it pays more and is offered less.
//   - Interpreters for hire: at the inn of a town whose tongue isn't
//     yours, someone will interpret for you for the day, for coin. With
//     them by you, you trade fairly and the court's letters are read
//     right.
//   - Diplomacy: carrying the crown's letters, the court's answer comes
//     warmer for an envoy who can say it in their own tongue, and
//     cooler through a clerk's halting translation.

// grammarBooks: a grammar for each tongue the scholar knows well.
func (w *World) grammarBooks() []*Book {
	var scholar *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleScholar && !a.NPC.Dead {
			scholar = a
			break
		}
	}
	if scholar == nil {
		return nil
	}
	var out []*Book
	for _, t := range w.foreignTongues() {
		if w.profOf(scholar, t) < 0.5 {
			continue
		}
		pages := paginate([]string{
			fmt.Sprintf("A grammar of %s, as it is spoken and written, set down for the Archive of Thistledown by %s.", t, scholar.Name),
			fmt.Sprintf("Its words: \"%s\" for greeting, \"%s\" for water, \"%s\" for bread, \"%s\" for road, \"%s\" for friend.", foreignWord(t, "hello"), foreignWord(t, "water"), foreignWord(t, "bread"), foreignWord(t, "road"), foreignWord(t, "friend")),
			"How a sentence is put together, how a question is asked, how you speak to a lord and how to a child; the numbers, the days and the coins.",
			"Read a little each day and say the words aloud. A book will take you as far as getting by; the rest you'll learn from people.",
		})
		out = append(out, &Book{Title: "A Grammar of " + t, Author: scholar.Name, Shelf: 1, Pages: pages, Lang: t})
	}
	return out
}

const grammarCap = 0.45 // as far as books will take you

// studyGrammar: an hour with a grammar, once a day.
func (w *World) studyGrammar(b *Book) string {
	p := w.Player
	if b.Lang == "" || p.P == nil {
		return ""
	}
	if p.P.PostOnce == nil {
		p.P.PostOnce = map[string]int{}
	}
	key := "grammar:" + b.Lang
	if p.P.PostOnce[key] == w.today1() {
		return "You've studied the grammar enough for one day; it won't go in."
	}
	p.P.PostOnce[key] = w.today1()
	have := p.P.Langs[b.Lang]
	if have >= grammarCap {
		return fmt.Sprintf("There's nothing more in the grammar for you: you'll learn the rest of %s by speaking it.", b.Lang)
	}
	w.learnTongue(p, b.Lang, 0.03)
	if p.P.Langs[b.Lang] > grammarCap {
		p.P.Langs[b.Lang] = grammarCap
	}
	return fmt.Sprintf("You study the grammar of %s and say the words over. (%s: %s)", b.Lang, b.Lang, langLevel(p.P.Langs[b.Lang]))
}

// interpreting: someone's interpreting for you today in this tongue.
func (w *World) interpreting(lang string) bool {
	p := w.Player
	return p != nil && p.P != nil && p.P.InterpLang == lang && p.P.InterpDay == w.today1()
}

// tradeTongue: how a market's price moves for a stranger by their tongue
// (a buying factor; selling is its inverse).
func (w *World) tradeTongue(s *Settlement) float64 {
	k := w.Realm.K(s.Kingdom)
	if k == nil {
		return 1
	}
	lang := w.tongueOf(k.Name)
	if lang == common || w.interpreting(lang) {
		return 1
	}
	switch v := w.profOf(w.Player, lang); {
	case v >= 0.5:
		return 1
	case v >= 0.2:
		return 1.05
	}
	return 1.12 // a stranger with no word of it
}

// HireInterpreter: someone at the inn who'll interpret for you today.
func (w *World) HireInterpreter(s *Settlement) string {
	p := w.Player
	k := w.Realm.K(s.Kingdom)
	if k == nil {
		return ""
	}
	lang := w.tongueOf(k.Name)
	if lang == common {
		return "They speak Common here."
	}
	if w.interpreting(lang) {
		return "Your interpreter's still with you today."
	}
	fee := 3
	if p.Coins < fee {
		return fmt.Sprintf("An interpreter wants %d coins for the day.", fee)
	}
	p.Coins -= fee
	p.P.InterpLang, p.P.InterpDay = lang, w.today1()
	names := []string{"a schoolmaster's widow", "an old soldier who served in Hearthmoor", "a merchant's clerk", "a young scribe from the temple school"}
	who := names[int(hash01(fmt.Sprintf("interp:%s:%d", s.Name, w.dayIndex()))*float64(len(names)))%len(names)]
	w.learnTongue(p, lang, 0.01) // you pick a word or two up from them
	return fmt.Sprintf("For %d coins %s will go about with you today and put your words into %s and theirs into Common.", fee, who, lang)
}

// envoyTongue: how much warmer (or cooler) the court's answer comes by
// how the letter's message is put to them.
func (w *World) envoyTongue(court string) (float64, string) {
	k := w.Realm.K(court)
	if k == nil {
		return 1, ""
	}
	lang := w.tongueOf(k.Name)
	if lang == common {
		return 1, ""
	}
	switch {
	case w.profOf(w.Player, lang) >= 0.5:
		return 1.5, fmt.Sprintf(" You give the message in %s, and the court warms to an envoy who took the trouble.", lang)
	case w.interpreting(lang):
		return 1, " Your interpreter puts it to them fairly."
	}
	return 0.6, " A clerk puts it into " + lang + " haltingly, and something's lost on the way."
}

// tongueLine: the town's tongue, and how you stand in it (for the menu).
func (w *World) tongueLine(s *Settlement) string {
	k := w.Realm.K(s.Kingdom)
	if k == nil {
		return ""
	}
	lang := w.tongueOf(k.Name)
	if lang == common {
		return ""
	}
	if w.interpreting(lang) {
		return "They speak " + lang + " here; your interpreter is with you."
	}
	return fmt.Sprintf("They speak %s here; yours: %s.", lang, strings.ToLower(langLevel(w.profOf(w.Player, lang))))
}
