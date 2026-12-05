package game

import (
	"strings"
	"testing"
)

func hasOpt(g *Game, npc *Actor, prefix string) bool {
	for _, o := range g.talkOptions(npc) {
		if strings.HasPrefix(o.label, prefix) {
			return true
		}
	}
	return false
}

func TestThePost(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	hettie, marta := w.ByName["Hettie Crumb"], w.ByName["Marta Hollis"]
	marta.Sleeping = false

	// help Hettie; her thanks comes the next morning
	q := w.offerQuest("Hettie Crumb", "flour")
	if q == nil {
		t.Fatal("no flour request")
	}
	w.QuestTalk(hettie)
	p.Inv.Add(IFlour, 2)
	if s, _ := w.QuestTalk(hettie); q.State != QDone {
		t.Fatalf("request not done: %q", s)
	}
	if len(w.postWaiting()) != 0 {
		t.Fatal("the thank-you note shouldn't arrive the same day")
	}
	if hasOpt(g, marta, "Any post") {
		t.Fatal("Marta offers post before any has come")
	}
	w.Clock += 1440
	w.postMorning()
	wait := w.postWaiting()
	if len(wait) != 1 || p.P.Post[wait[0]].From != hettie.Name {
		t.Fatalf("expected Hettie's letter, have %d waiting", len(wait))
	}
	if !strings.Contains(p.P.Post[wait[0]].Body, "flour") {
		t.Fatalf("the note doesn't say what for: %q", p.P.Post[wait[0]].Body)
	}
	// no house yet, so Marta has it
	if !hasOpt(g, marta, "Any post for me? (1)") {
		t.Fatal("Marta should be keeping the letter")
	}
	bread := p.Inv.Count(IBread)
	if msg := w.openLetter(wait[0]); !strings.Contains(msg, "bread") || p.Inv.Count(IBread) != bread+2 {
		t.Fatalf("the gift didn't come with the letter (%q)", msg)
	}
	if len(w.postWaiting()) != 0 || hasOpt(g, marta, "Any post") {
		t.Fatal("an opened letter is still waiting")
	}

	// a family recipe from a good friend
	if w.knowsRecipe(ISweetPlait) {
		t.Fatal("the family recipe shouldn't be known yet")
	}
	cm := &CraftMenu{St: StOven}
	cm.Update(g)
	for _, r := range cm.recs {
		if r.Out == ISweetPlait {
			t.Fatal("the oven offers a recipe nobody taught you")
		}
	}
	r := hettie.NPC.R(p.ID)
	r.Aff, r.Fam = 70, 60
	for i := 0; i < 40 && w.postOnce("recipe:Sweet plait") == 0; i++ {
		w.Clock += 1440
		w.postMorning()
	}
	var rec int = -1
	for _, i := range w.postWaiting() {
		if p.P.Post[i].Recipe == ISweetPlait {
			rec = i
		}
	}
	if rec < 0 {
		t.Fatal("no recipe letter from a close friend in forty mornings")
	}
	w.openLetter(rec)
	if !w.knowsRecipe(ISweetPlait) {
		t.Fatal("reading the recipe didn't teach it")
	}
	cm.Update(g)
	found := false
	for _, r := range cm.recs {
		found = found || r.Out == ISweetPlait
	}
	if !found {
		t.Fatal("the oven doesn't offer the recipe once learnt")
	}
	for _, i := range w.postWaiting() {
		w.openLetter(i)
	}

	// a house of your own gets a post box by the door
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	box := w.mailbox()
	if box == nil || !w.boxBy(box, cottage) {
		t.Fatal("no post box by the cottage door")
	}
	tx, ty := box.TX, box.TY
	if lbl := w.objectAction(p, box); lbl != "Check the post" {
		t.Fatalf("empty box label %q", lbl)
	}
	// friends invite you to their wedding, by hand
	tobin := w.ByName["Tobin Reed"]
	tobin.NPC.Spouse, hettie.NPC.Spouse = 0, 0
	w.Marry(tobin, hettie)
	wait = w.postWaiting()
	if len(wait) != 1 || !strings.Contains(p.P.Post[wait[0]].Body, "married") {
		t.Fatalf("no wedding invitation (%d waiting)", len(wait))
	}
	if lbl := w.objectAction(p, box); lbl != "Check the post (1)" || box.Art != mailboxArt[1] {
		t.Fatalf("the box doesn't show a waiting letter (%q)", lbl)
	}
	if hasOpt(g, marta, "Any post") {
		t.Fatal("with a house of your own the post goes to your box")
	}
	if w.UseObject(p, box) != "post" {
		t.Fatal("the box doesn't open the letters")
	}

	// guild news is filed as it's read
	n := len(p.P.Post)
	w.letterNote("The Lantern Society", "Welcome.", 0)
	if len(p.P.Post) != n+1 || !p.P.Post[n].Opened {
		t.Fatal("a guild letter wasn't filed")
	}

	// the journal keeps opened letters; everything survives a save
	jm := &JournalMenu{tab: jtLetters}
	if rows := jm.rows(g); len(rows) < 3 || !strings.Contains(strings.Join(rows, "|"), "Hettie") {
		t.Fatalf("journal letters: %v", rows)
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	if len(p.P.Post) != n+1 || len(w.postWaiting()) != 1 || !w.knowsRecipe(ISweetPlait) {
		t.Fatalf("the post wasn't saved (%d letters, %d waiting)", len(p.P.Post), len(w.postWaiting()))
	}
	box = w.mailbox()
	if box == nil || box.TX != tx || box.TY != ty || box.Art != mailboxArt[1] {
		t.Fatal("the post box wasn't back after loading")
	}
}
