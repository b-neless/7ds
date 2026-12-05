package game

import (
	"strings"
	"testing"
)

// Spoken aloud: the one you name answers, not whoever's nearest; a
// whisper carries a couple of steps and a shout across the village; a
// question to "anyone" gets one answer; a wall cuts how far you're heard;
// a shout at night wakes sleepers who don't thank you; nobody answers in
// the empty woods; villagers follow "he" and "she" back to who you were
// just talking about.
func TestSpeakingAloud(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	m := w.Over
	x, y := w.openMeadow(60, 40, 10, 6)
	px, py := tileCenter(x+2, y+3)
	w.Teleport(p, m, px, py)
	p.Dir = DirRight
	marta, bram := w.ByName["Marta Hollis"], w.ByName["Bram Ironvale"]
	for _, a := range w.Actors {
		if a.NPC != nil && a != marta && a != bram && a.Map == m && dist(a.X, a.Y, px, py) < 40*TS {
			a.Removed = true // just the two of them about
		}
	}
	place := func(a *Actor, dx, dy float64) {
		w.Teleport(a, m, px+dx*TS, py+dy*TS)
		a.Sleeping = false
	}
	place(marta, 3, 0)
	place(bram, 2, 1)
	who, lines := w.SpeakAloud(p, "Marta, how are you?", VSay)
	if who != marta || len(lines) < 2 {
		t.Fatalf("named Marta, %v answered: %v", who, lines)
	}
	// by her trade
	if who, _ := w.SpeakAloud(p, "Blacksmith, any news?", VSay); who != bram {
		t.Fatalf("called the blacksmith, %v answered", who)
	}
	// a whisper doesn't carry to four steps
	place(marta, 4, 0)
	if who, _ := w.SpeakAloud(p, "Marta, a secret...", VWhisper); who == marta {
		t.Fatal("heard a whisper four steps off")
	}
	// one answer to a group question
	place(marta, 2, -1)
	who, lines = w.SpeakAloud(p, "Does anyone know where Gil is?", VSay)
	if who == nil || len(lines) != 2 {
		t.Fatalf("a question to anyone: %v %v", who, lines)
	}
	// distance and volume
	place(bram, 20, 0)
	heard := func(vol int) bool {
		for _, h := range w.hearersOf(p, vol) {
			if h.a == bram {
				return true
			}
		}
		return false
	}
	if heard(VSay) || !heard(VShout) {
		t.Fatal("twenty steps off: heard a plain word, or not a shout")
	}
	// at night a shout wakes people up and they don't like it
	place(bram, 5, 0)
	bram.Sleeping = true
	aff := bram.NPC.R(p.ID).Aff
	w.Clock = float64(int(w.Clock/1440))*1440 + 23*60
	w.SpeakAloud(p, "HELLO VILLAGE", VSay)
	if bram.NPC.R(p.ID).Aff >= aff {
		t.Fatal("shouting at midnight bothered nobody")
	}
	bram.Sleeping = false
	// through a wall
	found := false
	for ty := 3; ty < m.H-3 && !found; ty++ {
		for tx := 3; tx < m.W-3 && !found; tx++ {
			if m.At(tx, ty) == TWall && m.Walkable(tx, ty-2) && m.Walkable(tx, ty+2) && m.At(tx, ty-1) != TDoorway && m.At(tx, ty+1) != TDoorway {
				ax, ay := tileCenter(tx, ty+2)
				w.Teleport(p, m, ax, ay)
				bx, by := tileCenter(tx, ty-2)
				w.Teleport(bram, m, bx, by)
				found = !w.LineOfSight(m, ax, ay, bx, by)
			}
		}
	}
	if found && (heard(VSay) || !heard(VShout)) {
		t.Fatal("a wall made no difference")
	}
	// the empty woods
	for _, a := range w.Actors {
		if a.NPC != nil {
			a.Removed = true
		}
	}
	if _, lines := w.SpeakAloud(p, "Hello?", VCall); !strings.Contains(strings.Join(lines, " "), "No answer") {
		t.Fatalf("calling to nobody: %v", lines)
	}
	marta.Removed = false
	// who "he" is
	gil := w.ByName["Gil Barrow"]
	gil.Removed = false
	w.Converse(marta, "Where is Gil?")
	if in, who := w.Understand(newUtter("Is he married?"), marta); who != gil || in != IAboutPerson {
		t.Fatalf("'he' after asking about Gil: %v %v", in, who)
	}
}
