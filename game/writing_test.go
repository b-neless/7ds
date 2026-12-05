package game

import (
	"strings"
	"testing"
)

func TestWritingLetters(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Coins = 10
	hettie, gil, lark := w.ByName["Hettie Crumb"], w.ByName["Gil Barrow"], w.ByName["Lark"]
	// a friendly note warms a friendship
	hr := hettie.NPC.R(p.ID)
	hr.Fam, hr.Aff = 30, 20
	if msg := w.SendLetter(hettie, LNote); !strings.Contains(msg, "morning") || p.Coins != 10-postage {
		t.Fatalf("sending: %q", msg)
	}
	if msg := w.SendLetter(hettie, LNote); !strings.Contains(msg, "already") {
		t.Fatal("two letters to the same person at once")
	}
	// an apology soothes a real grievance
	gr := gil.NPC.R(p.ID)
	gr.Fam, gr.Aff, gr.Resent = 30, -10, 30
	gil.NPC.Remember(w, MemInsult, p.ID, 0.7, "called my pigs ugly")
	w.SendLetter(gil, LApology)
	// a love letter to someone who isn't interested
	lr := lark.NPC.R(p.ID)
	lr.Fam, lr.Attract, lr.Aff = 30, 0, 30
	lark.NPC.Spouse = 0
	w.SendLetter(lark, LLove)
	haff, gaff, laff := hr.Aff, gr.Aff, lr.Aff
	w.Clock += 1440
	w.lettersDay()
	if hr.Aff <= haff {
		t.Fatal("the note did nothing")
	}
	if gr.Aff <= gaff || gr.Resent >= 30 || gil.NPC.RecallAbout(p.ID, MemApology) == nil {
		t.Fatal("the apology didn't soothe Gil")
	}
	if lr.Aff >= laff {
		t.Fatal("an unwanted love letter didn't embarrass anyone")
	}
	if len(p.P.Outbox) != 0 {
		t.Fatal("letters still waiting to be read")
	}
	// they write back
	w.Clock += 1440
	w.postMorning()
	replies := 0
	for _, m := range p.P.Post {
		if m.Subject == "Re: your letter" {
			replies++
		}
	}
	if replies != 3 {
		t.Fatalf("%d replies", replies)
	}
	// the writing desk is reachable from your letters
	lm := &LetterMenu{}
	g.UI.open(lm)
	g.In.SetAction(1<<0, false)
	wm := &WriteMenu{}
	wm.Update(g)
	if len(wm.people) == 0 {
		t.Fatal("nobody to write to")
	}
}
