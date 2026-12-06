package game

import "testing"

// Reserved people nod more than they speak; housemates at home don't
// greet each other; where four are already talking a passer-by keeps
// quiet; two quiet people seldom start a conversation.
func TestNotEveryoneTalks(t *testing.T) {
	w := newTestWorld(t)
	var a, b *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && x.Kind == KNPC && x.NPC.Role != RoleChild {
			if a == nil {
				a = x
			} else if x.NPC.Home != a.NPC.Home {
				b = x
				break
			}
		}
	}
	quiet := func(social float64) int {
		a.NPC.Tr.Social = social
		n := 0
		for i := 0; i < 400; i++ {
			if w.quietGreeting(a, b) {
				n++
			}
		}
		return n
	}
	if q, s := quiet(0.1), quiet(0.9); q < 150 || s > 50 {
		t.Fatalf("reserved nodded %d of 400, sociable %d", q, s)
	}
	// housemates at home
	var mate *Actor
	for _, x := range w.Actors {
		if x != a && x.NPC != nil && x.NPC.Home == a.NPC.Home && a.NPC.Home != nil {
			mate = x
		}
	}
	if mate != nil {
		cx, cy := a.NPC.Home.Center()
		w.Teleport(a, a.NPC.Home.Map, cx, cy)
		a.NPC.Tr.Social = 0.9
		if !w.quietGreeting(a, mate) {
			t.Fatal("housemates greeted each other at home")
		}
	}
	// a crowd already talking
	a.NPC.Tr.Social = 0.9
	x, y := w.openMeadow(60, 40, 10, 6)
	px, py := tileCenter(x+3, y+3)
	w.Teleport(a, w.Over, px, py)
	talkers := 0
	for _, c := range w.Actors {
		if c != a && c.NPC != nil && talkers < 4 {
			w.Teleport(c, w.Over, px+float64(talkers+1)*TS, py)
			c.Say("...", 5)
			talkers++
		}
	}
	if !w.quietGreeting(a, b) || w.chatDamp(a, b) > 0.5 {
		t.Fatal("a passer-by chimed in among four already talking")
	}
	// two quiet people
	for _, c := range w.Actors {
		c.BubbleT = 0
	}
	a.NPC.Tr.Social, b.NPC.Tr.Social = 0.2, 0.2
	if w.chatDamp(a, b) >= 0.5 {
		t.Fatal("two quiet people as chatty as any")
	}
}
