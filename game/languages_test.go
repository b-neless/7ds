package game

import (
	"strings"
	"testing"
)

// Other kingdoms have their own tongues; a line in one comes through only
// as far as you know it, the same foreign word for the same word every
// time, names always; a pilgrim with little Common answers a greeting
// but not a hard question; talking and lessons teach you; the scholar
// close by puts in a translation; the pilgrim goes at evening and isn't
// saved.
func TestTonguesAndThePilgrim(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	home := w.Realm.Home()
	if w.tongueOf(home.Kingdom) != common {
		t.Fatal("Hearthmoor doesn't speak Common")
	}
	ft := w.foreignTongues()
	if len(ft) < 2 {
		t.Fatalf("only %v foreign tongues", ft)
	}
	lang := ft[0]
	line := "Good morning, Marta. The road from the mountains was long and cold."
	none := heardIn(line, lang, 0)
	if none == line || !strings.Contains(none, "Marta") {
		t.Fatalf("knowing nothing: %q", none)
	}
	if heardIn(line, lang, 1) != line {
		t.Fatal("fluent and still foreign")
	}
	if heardIn("the road", lang, 0) != heardIn("the road", lang, 0) || foreignWord(lang, "road") != foreignWord(lang, "road") {
		t.Fatal("the same word came out differently")
	}
	some := heardIn(line, lang, 0.5)
	if some == none || some == line {
		t.Fatalf("half the tongue: %q", some)
	}
	// the pilgrim
	w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
	for !w.pilgrimToday() {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
	w.pilgrimTick()
	pg := w.Pilgrim
	if pg == nil || pg.NPC.Langs == nil || w.profOf(pg, common) >= 0.6 {
		t.Fatal("no pilgrim, or one fluent in Common")
	}
	pg.NPC.Langs = map[string]float64{lang: 1, common: 0.2}
	w.Teleport(pg, w.Over, p.X+TS, p.Y)
	pg.Sleeping = false
	// keep the scholar out of earshot for now
	var scholar *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleScholar {
			scholar = a
		}
	}
	if scholar != nil {
		w.Teleport(scholar, w.Over, p.X+40*TS, p.Y)
	}
	hello, _ := w.Converse(pg, "Hello there!")
	hard, _ := w.Converse(pg, "What do you make of the war between the kingdoms?")
	if hello == "" || hard == "" {
		t.Fatal("no answer at all")
	}
	plain, _ := w.converseCore(pg, "What do you make of the war between the kingdoms?")
	if hard == plain {
		t.Fatalf("understood a hard question with a fifth of Common: %q", hard)
	}
	// learning by talking, and by lessons once a day
	before := p.P.Langs[lang]
	for i := 0; i < 10; i++ {
		w.Converse(pg, "Hello")
	}
	if p.P.Langs[lang] <= before {
		t.Fatal("talking taught nothing")
	}
	pg.NPC.R(p.ID).Aff = 20
	mid := p.P.Langs[lang]
	w.Converse(pg, "Will you teach me your language?")
	if p.P.Langs[lang] < mid+0.02 {
		t.Fatal("a lesson taught nothing")
	}
	after := p.P.Langs[lang]
	if reply, _ := w.Converse(pg, "Teach me your language"); p.P.Langs[lang] > after+0.01 || !strings.Contains(reply, "enough") {
		t.Fatalf("two lessons in a day: %q", reply)
	}
	// the scholar translates, if she knows it
	if scholar != nil && w.profOf(scholar, lang) > 0.45 {
		w.Teleport(scholar, w.Over, p.X, p.Y+TS)
		scholar.Sleeping = false
		reply, _ := w.Converse(pg, "Hello!")
		if !strings.Contains(reply, "("+firstName(scholar.Name)+":") {
			t.Fatalf("the scholar stood by and didn't translate: %q", reply)
		}
	}
	// gone by evening, and not saved
	w.Clock = float64(int(w.Clock/1440))*1440 + 18*60 + 5
	w.pilgrimTick()
	if pg.NPC.Act == nil || pg.NPC.Act.Label != "on the road" {
		t.Fatal("the pilgrim stayed into the evening")
	}
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	for _, ns := range sd.NPCs {
		if ns.Name == pg.Name {
			t.Fatal("the pilgrim was saved as a villager")
		}
	}
	if len(w.tonguesRows(p)) < 2 {
		t.Fatal("the sheet doesn't list the tongue you learnt")
	}
}
