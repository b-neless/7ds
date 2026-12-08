package game

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// Tongues. Hearthmoor speaks Common, and so does everyone in Thistledown;
// every other kingdom of the realm has its own tongue. Now and then a
// pilgrim from one of them comes up the east road and spends the day in
// the village, knowing little Common. Talk with them and you understand
// what you can: the words you know come through and the rest is their
// own speech, the same foreign word for the same word every time, so it
// can be learnt by ear. Every exchange teaches you a little, and a friendly
// one will teach you more if you ask ("teach me your language"), once a
// day. As you learn, they understand you better too, since you speak it
// to them. Some villagers know other tongues: the scholar reads several,
// the caravan master trades in the neighbours' tongues; if one is close
// by while you talk, they put in a translation, with the gaps and slips
// their own knowledge leaves.
//
// How well you know a tongue: unknown, a few words, some, conversational,
// fluent. The character sheet lists yours.

const common = "Common"

// tongueOf: a kingdom's tongue.
func (w *World) tongueOf(kingdom string) string {
	r := w.Realm
	if r == nil {
		return common
	}
	if h := r.Home(); h != nil && h.Kingdom == kingdom {
		return common
	}
	base := strings.ToLower(kingdom)
	cut := min(len(base), 5)
	for cut > 3 && strings.ContainsRune("aeiouy", rune(base[cut-1])) {
		cut--
	}
	return capFirst(base[:cut]) + "ish"
}

// foreignTongues: the realm's other tongues, in kingdom order.
func (w *World) foreignTongues() []string {
	var out []string
	seen := map[string]bool{common: true}
	if w.Realm == nil {
		return nil
	}
	for _, k := range w.Realm.Kingdoms {
		if t := w.tongueOf(k.Name); !seen[t] && !k.Fallen {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

func hash01(s string) float64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return float64(h.Sum64()%1000003) / 1000003
}

// tongueSyllables: the sounds of a tongue.
func tongueSyllables(lang string) []string {
	families := [][]string{
		{"kar", "dun", "vek", "tor", "gra", "bru", "osk", "hal", "zed", "rok"},
		{"ela", "lis", "ori", "ane", "sil", "vae", "mir", "eth", "lun", "ira"},
		{"ta", "mo", "ki", "su", "ra", "no", "ha", "chi", "ke", "yo"},
		{"ost", "vra", "jel", "nik", "dov", "sha", "pre", "lav", "zor", "mek"},
	}
	return families[int(hash01(lang+"#fam")*float64(len(families)))]
}

// foreignWord: what a word is in a tongue (always the same).
func foreignWord(lang, word string) string {
	syl := tongueSyllables(lang)
	n := 1 + len(word)/4
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(syl[int(hash01(lang+"|"+strings.ToLower(word)+"|"+itoa(i))*float64(len(syl)))])
	}
	return b.String()
}

// profOf: how well someone knows a tongue (0..1).
func (w *World) profOf(a *Actor, lang string) float64 {
	if a == nil {
		return 0
	}
	if a.P != nil {
		if lang == common && !bornInWorld(a) {
			return 1
		}
		return a.P.Langs[lang] // a born life learns even its own tongue by hearing it (infant_play.go)
	}
	n := a.NPC
	if n == nil {
		return 0
	}
	if n.Langs != nil {
		return n.Langs[lang]
	}
	if lang == common {
		return 1
	}
	ft := w.foreignTongues()
	if len(ft) == 0 {
		return 0
	}
	switch {
	case n.Role == RoleScholar:
		// reads the two tongues furthest off well, a third a little
		for i, t := range ft {
			if t == lang {
				return []float64{0.75, 0.7, 0.35, 0.2, 0.2, 0.2}[min(i, 5)]
			}
		}
	case n.Title == "Caravan master":
		for i, t := range ft {
			if t == lang && i < 3 {
				return 0.6
			}
		}
	}
	return 0
}

// mainTongue: the tongue someone speaks best (an NPC's own).
func (w *World) mainTongue(a *Actor) string {
	if a.NPC == nil || a.NPC.Langs == nil {
		return common
	}
	best, bv := common, w.profOf(a, common)
	for l, v := range a.NPC.Langs {
		if v > bv || v == bv && l < best {
			best, bv = l, v
		}
	}
	return best
}

// shared: how well two people can talk, in the tongue they share best.
func (w *World) shared(a, b *Actor) (string, float64) {
	best, bv := common, math.Min(w.profOf(a, common), w.profOf(b, common))
	langs := append([]string{}, w.foreignTongues()...)
	for _, l := range langs {
		if v := math.Min(w.profOf(a, l), w.profOf(b, l)); v > bv {
			best, bv = l, v
		}
	}
	return best, bv
}

// langLevel: words for how well.
func langLevel(v float64) string {
	switch {
	case v < 0.1:
		return "unknown"
	case v < 0.35:
		return "a few words"
	case v < 0.6:
		return "some"
	case v < 0.85:
		return "conversational"
	}
	return "fluent"
}

// heardIn: a line spoken in a tongue, as someone with this much of it
// hears it: the words they know come through, the rest is foreign; names
// always come through.
func heardIn(text, lang string, prof float64) string {
	if prof >= 0.97 {
		return text
	}
	words := strings.Fields(text)
	for i, wd := range words {
		start, end := 0, len(wd)
		for start < end && !unicode.IsLetter(rune(wd[start])) {
			start++
		}
		for end > start && !unicode.IsLetter(rune(wd[end-1])) {
			end--
		}
		core := wd[start:end]
		if core == "" {
			continue
		}
		if i > 0 && unicode.IsUpper(rune(core[0])) {
			continue // a name
		}
		d := hash01(lang + ":" + strings.ToLower(core))
		if len(core) <= 3 {
			d *= 0.5 // the little words come first
		}
		if d < prof*1.1-0.05 {
			continue
		}
		f := foreignWord(lang, core)
		if unicode.IsUpper(rune(core[0])) {
			f = capFirst(f)
		}
		words[i] = wd[:start] + f + wd[end:]
	}
	return strings.Join(words, " ")
}

// interpreterFor: someone close by who could put a tongue into Common.
func (w *World) interpreterFor(speaker *Actor, lang string) *Actor {
	p := w.Player
	var best *Actor
	bv := 0.45
	for _, a := range w.Actors {
		if a == speaker || a.NPC == nil || a.Removed || a.Sleeping || a.NPC.Dead || a.Map != speaker.Map {
			continue
		}
		if dist(a.X, a.Y, p.X, p.Y) > 6*TS {
			continue
		}
		if v := w.profOf(a, lang); v > bv && w.profOf(a, w.homeTongue(p)) >= 0.9 {
			best, bv = a, v
		}
	}
	return best
}

// translated: an interpreter's Common for a line, with the gaps their
// knowledge leaves.
func translated(text, lang string, prof float64) string {
	words := strings.Fields(text)
	var out []string
	missed := false
	for _, wd := range words {
		if hash01(lang+"~"+strings.ToLower(wd)) > prof*1.25 {
			if !missed {
				out = append(out, "something")
			}
			missed = true
			continue
		}
		missed = false
		out = append(out, wd)
	}
	return strings.Join(out, " ")
}

// limitedIntent: what can be got across with little shared tongue.
func limitedIntent(in Intent, prof float64) bool {
	if prof >= 0.5 {
		return true
	}
	switch in {
	case IGreet, IBye, IThanks:
		return prof >= 0.1
	case ITrade, IName, IWherePlace, IMood:
		return prof >= 0.25
	}
	return false
}

// languageLesson: asked to teach their tongue.
func (w *World) languageLesson(npc *Actor) string {
	p := w.Player
	lang := w.mainTongue(npc)
	if lang == w.homeTongue(p) {
		return "" // (the tongue you grew up in: nothing to teach)
	}
	if npc.NPC.R(p.ID).Aff < 5 {
		return "*shakes head*"
	}
	key := "lesson:" + npc.Name
	if p.P.PostOnce == nil {
		p.P.PostOnce = map[string]int{}
	}
	if p.P.PostOnce[key] == w.today1() {
		return "*laughs, holds up a hand: enough for today*"
	}
	p.P.PostOnce[key] = w.today1()
	before := p.P.Langs[lang]
	w.learnTongue(p, lang, 0.04)
	npc.NPC.R(p.ID).Aff = math.Min(100, npc.NPC.R(p.ID).Aff+1)
	return fmt.Sprintf("*points at things and names them, slowly, and has you say them back* (%s: %s to %s)", lang, langLevel(before), langLevel(p.P.Langs[lang]))
}

// learnTongue: a little more of it.
func (w *World) learnTongue(p *Actor, lang string, amt float64) {
	if p.P == nil || lang == common && !bornInWorld(p) {
		return
	}
	if p.P.Langs == nil {
		p.P.Langs = map[string]float64{}
	}
	before := p.P.Langs[lang]
	p.P.Langs[lang] = math.Min(1, before+amt*(1-before*0.5))
	if langLevel(before) != langLevel(p.P.Langs[lang]) {
		w.Toast(fmt.Sprintf("Your %s: %s.", lang, langLevel(p.P.Langs[lang])), 0xd0e0f0)
	}
}

// ---- the pilgrim

const pilgrimEvery = 9 // days

// pilgrimToday: a foreign pilgrim's day in the valley.
func (w *World) pilgrimToday() bool { return w.dayIndex()%pilgrimEvery == 4 }

// pilgrimTick (each minute): in mid-morning, out by early evening.
func (w *World) pilgrimTick() {
	h := w.Hour()
	pg := w.Pilgrim
	if pg != nil && pg.Removed {
		w.Pilgrim = nil
		return
	}
	if pg == nil {
		if w.pilgrimToday() && h >= 10 && h < 15 && w.Weather.Kind != WStorm && len(w.foreignTongues()) > 0 {
			w.spawnPilgrim()
		}
		return
	}
	if (h >= 18 || !w.pilgrimToday()) && (pg.NPC.Act == nil || pg.NPC.Act.Label != "on the road") {
		x, y := tileCenter(OverW-1, 45)
		act := newAct(ActTravel, "on the road", goTo(w.Over, x, y), fxS(func(w *World, a *Actor) bool {
			a.Removed = true
			return true
		}))
		act.Interruptible = false
		w.SetActivity(pg, act)
	}
}

// spawnPilgrim: up the east road, from a far kingdom.
func (w *World) spawnPilgrim() {
	ft := w.foreignTongues()
	day := w.dayIndex()
	lang := ft[day/pilgrimEvery%len(ft)]
	var from *Kingdom
	for _, k := range w.Realm.Kingdoms {
		if w.tongueOf(k.Name) == lang {
			from = k
			break
		}
	}
	syl := tongueSyllables(lang)
	nm := func(salt string, n int) string {
		var b strings.Builder
		for i := 0; i < n; i++ {
			b.WriteString(syl[int(hash01(lang+salt+itoa(day)+itoa(i))*float64(len(syl)))])
		}
		return capFirst(b.String())
	}
	name := nm("first", 2) + " " + nm("last", 2)
	l := Look{Race: Human, Build: 1, Skin: 0xd8a878, Hair: HairLong, HairC: 0x3a2a1a, Eye: 0x6a5a3a, Top: TopRobe, C1: 0x8a6a3a, C2: 0x4a3a2a, Hat: HatHood, HatC: 0x6a5a48, Pants: 0x4a3a2e, Boots: 0x2a2020, Height: 1}
	a := &Actor{ID: w.NewID(), Name: name, Kind: KNPC, Map: w.Over, Speed: 40, Inv: NewInv(), Coins: 12, Size: 5}
	a.Sheet = NewSheet(l)
	a.MaxHP, a.HP = 40, 40
	home := "a far country"
	if from != nil {
		home = from.Capital + " in " + from.Name
	}
	n := &NPC{Role: RoleTraveller, Title: "Pilgrim", Pron: "they", Tr: Traits{Social: 0.6, Cheer: 0.6, Brave: 0.5, Curious: 0.9}, Rel: map[int]*Rel{}, Knows: map[int]bool{}, Told: map[int]map[int]bool{}, Greeted: map[int]float64{},
		Bio: "A pilgrim from " + home + ", walking the roads to see the old shrines. Speaks " + lang + ", and only a little Common."}
	n.Langs = map[string]float64{lang: 1, common: 0.12 + hash01(name)*0.3}
	n.Sched = []Block{{0, 24, ActLeisure}}
	for i := range n.Needs {
		n.Needs[i] = 70
	}
	a.NPC = n
	a.X, a.Y = tileCenter(OverW-2, 45)
	for _, ev := range w.Events {
		if ev.Kind == EvRealm && ev.Day >= w.Day()-20 {
			n.Knows[ev.ID] = true // what the road's heard
		}
	}
	w.Actors = append(w.Actors, a)
	w.ByName[a.Name] = a
	w.Pilgrim = a
	if p := w.Player; p != nil && p.Map == w.Over {
		w.Toast("A pilgrim has come up the east road, in a foreign cloak.", 0xe0d0b0)
	}
}

// tonguesRows: for the character sheet.
func (w *World) tonguesRows(p *Actor) []string {
	rows := []string{"Common  fluent"}
	for _, l := range w.foreignTongues() {
		if v := p.P.Langs[l]; v > 0 {
			rows = append(rows, fmt.Sprintf("%s  %s", l, langLevel(v)))
		}
	}
	return rows
}
