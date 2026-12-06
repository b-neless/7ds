package game

import (
	"strings"
	"testing"
)

// Every new movement has a body of its own; the menu has shelves and
// quick slots; gestures move people; touch is only welcome where it's
// welcome; and villagers gesture on their own.
func TestEmotesAndTouch(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
	// each new movement draws differently from standing still
	sh := NewSheet(p.Sheet.Look)
	idle := sh.Frame(AnIdle, DirDown, 0, HNone)
	for an := AnNod; an < NumAnims; an++ {
		if animFrames[an] == 0 {
			t.Fatalf("animation %d has no frames", an)
		}
		f := sh.Frame(an, DirDown, 0, HNone)
		f2 := sh.Frame(an, DirDown, animFrames[an]-1, HNone)
		same := true
		for i := range f.Pix {
			if f.Pix[i] != idle.Pix[i] || f2.Pix[i] != idle.Pix[i] {
				same = false
				break
			}
		}
		if same && an != AnShakeHead && an != AnSmile {
			t.Errorf("animation %d looks just like standing", an)
		}
	}
	// the menu: shelves, and quick slots
	m := &GestureMenu{}
	g.UI.open(m)
	m.Update(g)
	if len(m.ids) < 20 {
		t.Fatalf("only %d gestures on the first shelf", len(m.ids))
	}
	togglePin(p.P, GNod)
	togglePin(p.P, GClap)
	if quickSlot(p.P, GClap) != 1 {
		t.Fatal("pinning didn't make a quick slot")
	}
	g.UI.reset()

	x, y := tileCenter(64, 43)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirRight
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == w.Over {
			w.Teleport(a, w.Over, x+40*TS, y+40*TS)
		}
	}
	place := func(a *Actor) {
		a.Sleeping, a.KO, a.Seat, a.NPC.Act = false, false, nil, nil
		w.Teleport(a, w.Over, x+TS, y)
		a.BubbleT, a.AnimLock = 0, 0
		a.NPC.GestureT = 0
	}
	away := func(a *Actor) { w.Teleport(a, w.Over, x+40*TS, y+40*TS) }

	// a nod is acknowledged
	hettie := w.ByName["Hettie Crumb"]
	place(hettie)
	r := hettie.NPC.R(p.ID)
	r.Fam, r.Aff = 30, 30
	if w.Gesture(p, GNod) != 1 || hettie.Anim != AnNod {
		t.Fatal("a nod went unacknowledged")
	}
	// a friend comes to you in tears, and to a beckon
	hettie.NPC.GestureT = 0
	w.Teleport(hettie, w.Over, x+4*TS, y)
	w.Gesture(p, GCry)
	if hettie.NPC.Act == nil || hettie.NPC.Act.Target != p {
		t.Fatal("a friend didn't come over to someone crying")
	}
	// pointing turns heads
	place(hettie)
	hettie.Dir = DirLeft
	p.Dir = DirDown
	w.Gesture(p, GPoint)
	if hettie.Dir != DirDown {
		t.Fatal("pointing didn't turn her head")
	}
	p.Dir = DirRight
	// anger makes the timid step back
	place(hettie)
	r.Aff, r.Fam = 0, 0
	hettie.NPC.Tr.Brave = 0.1
	fear := hettie.NPC.Emo.Fear
	w.Gesture(p, GAngry)
	if hettie.NPC.Emo.Fear <= fear {
		t.Fatal("anger frightened nobody")
	}
	// touch: a handshake with anyone civil; a kiss only between willing adults
	place(hettie)
	r.Aff, r.Fam = 5, 2
	if msg := w.withSomeone(p, hettie, GHandshake); !strings.Contains(msg, "shake hands") || r.Fam < 5 {
		t.Fatalf("no handshake: %q", msg)
	}
	aff := r.Aff
	if msg := w.withSomeone(p, hettie, GKiss); !strings.Contains(msg, "No") || r.Aff >= aff {
		t.Fatalf("a kiss from an acquaintance was welcome: %q", msg)
	}
	if msg := w.withSomeone(p, hettie, GHoldHands); !strings.Contains(msg, "no") {
		t.Fatalf("held hands with an acquaintance: %q", msg)
	}
	r.Romance, r.Aff = RomCourting, 60
	hettie.NPC.Spouse = 0
	if msg := w.withSomeone(p, hettie, GKiss); !strings.Contains(msg, "kisses you back") {
		t.Fatalf("courting, and no kiss: %q", msg)
	}
	r.Romance = 0
	// never with a child
	var kid *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleChild && !a.Removed {
			kid = a
			break
		}
	}
	if kid != nil {
		place(kid)
		kr := kid.NPC.R(p.ID)
		kr.Aff, kr.Fam = 90, 90
		if msg := w.withSomeone(p, kid, GKiss); !strings.Contains(msg, "not something") {
			t.Fatalf("a kiss with a child: %q", msg)
		}
		if msg := w.withSomeone(p, kid, GHighFive); !strings.Contains(msg, "Smack") && !strings.Contains(msg, "slaps") {
			t.Fatalf("a child wouldn't high-five: %q", msg)
		}
		away(kid)
	}
	// comfort for someone low
	place(hettie)
	r.Aff = 30
	hettie.NPC.Low = 0.6
	if msg := w.withSomeone(p, hettie, GComfort); hettie.NPC.Low >= 0.6 || !strings.Contains(msg, "Thank you") {
		t.Fatalf("comfort didn't help: %q", msg)
	}
	hettie.NPC.Low = 0

	// on their own: tired people yawn, the cold shiver, danger startles
	place(hettie)
	hettie.NPC.Needs[NEnergy] = 5
	hettie.NPC.StretchDay = w.Day() + 1
	yawned := false
	for i := 0; i < 40 && !yawned; i++ {
		hettie.NPC.gestT, hettie.AnimLock = -100, 0
		w.ambientGesture(hettie)
		yawned = hettie.Anim == AnYawn
	}
	if !yawned {
		t.Fatal("a worn-out villager never yawned")
	}
	hettie.NPC.Needs[NEnergy] = 80
	hettie.NPC.gestT, hettie.AnimLock = -100, 0
	wolf := w.SpawnWolf(w.Over, x+3*TS, y, false, false, false)
	if wolf != nil {
		w.ambientGesture(hettie)
		if hettie.Anim != AnFear {
			t.Fatal("a wolf close by startled nobody")
		}
		wolf.Removed = true
	}
}
