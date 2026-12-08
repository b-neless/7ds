package game

import (
	"encoding/json"
	"strings"
	"testing"
)

// A child learns the tongue of their place (WORLD BIRTH §18): people out in
// the realm speak their own kingdom's tongue (with some Common if their
// work brings them to it); a child born there learns that tongue by
// hearing it, not Common, understands those round them in it, and finds
// the valley's Common as foreign as a valley child would find theirs.
func TestAChildLearnsTheirPlacesTongue(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		s := placeOf(w, p)
		return s != nil && w.tongueOf(s.Kingdom) != common
	})
	w := g.W
	p := w.Player
	mo, lp := checkBornAbroad(t, w, "")
	tongue := w.tongueOf(lp.Facts.S.Kingdom)
	if w.homeTongue(p) != tongue || w.mainTongue(mo) != tongue || w.profOf(mo, tongue) < 1 {
		t.Fatalf("the mother doesn't speak her place's tongue (%s): %s", tongue, w.mainTongue(mo))
	}
	if l := w.regionLangs(lp.Facts.S.Kingdom, "trader", 5); l[common] < 0.6 {
		t.Fatal("a travelling trader without Common")
	}
	if l := w.regionLangs(w.Realm.Home().Kingdom, "", 5); len(l) != 1 || l[common] != 1 {
		t.Fatal("the home kingdom's people don't speak Common")
	}
	// kept over a save and load, like everything else about them
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(sd)
	var sd2 SaveData
	if err := json.Unmarshal(b, &sd2); err != nil {
		t.Fatal(err)
	}
	g2 := NewGame(DefaultSettings(), t.TempDir(), nil)
	if err := g2.loadSave(&sd2); err != nil {
		t.Fatal(err)
	}
	if mo2 := g2.W.actorByID(mo.ID); mo2 == nil || g2.W.mainTongue(mo2) != tongue {
		t.Fatal("after a load the mother forgot her tongue")
	}
	// an older save's people of the realm: their tongues given them on load
	mo.NPC.Langs = nil
	w.realmTongues()
	if w.mainTongue(mo) != tongue {
		t.Fatal("an older save's realm folk speak Common")
	}
	// two years of hearing it: their tongue, not Common
	p.P.BornAt -= 2 * DaysPerYear * 1440 * growScale(p) // (controlled: two, to understand)
	p.Sleeping = false
	for i := 0; i < 400; i++ {
		w.hearLine(p, mo, "Mama! Look, milk.", 3)
	}
	if p.P.Langs[tongue] <= 0.1 || p.P.Langs[common] > 0 {
		t.Fatalf("learnt %s %.2f and Common %.2f from hearing their mother", tongue, p.P.Langs[tongue], p.P.Langs[common])
	}
	if heard := w.babyHears("Mama milk look", tongue); heard == "~ ~ ~" {
		t.Fatal("understands nothing of home's tongue")
	}
	if heard := w.babyHears("Mama milk look", common); heard != "~ ~ ~" {
		t.Fatalf("a baby of %s understands Common: %q", tongue, heard)
	}
	// at five: home's tongue plainly, the valley's Common not at all
	p.P.BornAt -= 3 * DaysPerYear * 1440 * growScale(p)
	p.P.Langs[tongue] = 0.9 // (controlled: five years of hearing it)
	var valley *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Region == "" && a.NPC.Langs == nil && a.NPC.Role != RoleChild && a.NPC.Role != RoleScholar && !a.NPC.Dead && !a.Removed {
			valley = a
			break
		}
	}
	if valley == nil {
		t.Fatal("no one of the valley")
	}
	line := "Good morning to you, little one, and welcome."
	if got := w.heardBy(mo, line); got != line {
		t.Fatalf("their own mother's words come through as %q", got)
	}
	if got := w.heardBy(valley, line); got == line || strings.Contains(got, "morning") {
		t.Fatalf("Common comes through plainly to a child of %s: %q", tongue, got)
	}
	reply, _ := w.Converse(valley, "What is your name?")
	if reply == "" || strings.Contains(reply, "understand") || strings.Contains(reply, "name") {
		t.Fatalf("a talk in Common went plainly: %q", reply)
	}
	// lessons: a teacher teaches a tongue they know that the child didn't
	// grow up in: for a child of the realm, a scholar's Common
	sch := &Actor{NPC: &NPC{Langs: map[string]float64{tongue: 1, common: 0.7}}}
	if l := w.studyTongueWith(sch); l != common {
		t.Fatalf("a scholar with Common teaches a child of %s %q", tongue, l)
	}
	if l := w.studyTongueWith(&Actor{NPC: &NPC{Langs: map[string]float64{tongue: 1}}}); l != "" {
		t.Fatalf("a teacher taught %q, a tongue they don't know", l)
	}
	// and Common can be learnt, by hearing it, like any tongue
	before := p.P.Langs[common]
	for i := 0; i < 50; i++ {
		w.hearLine(p, valley, line, 3)
	}
	if p.P.Langs[common] <= before {
		t.Fatal("a child of the realm can't learn Common by hearing it")
	}
}
