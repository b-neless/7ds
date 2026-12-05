package game

import "testing"

func TestGestures(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	w.Clock = 11 * 60
	x, y := tileCenter(64, 43)
	w.Teleport(p, w.Over, x, y)
	place := func(a *Actor, dx float64) {
		a.Sleeping, a.KO, a.Seat = false, false, nil
		w.Teleport(a, w.Over, x+dx, y+8)
		a.BubbleT = 0
	}
	far := func(a *Actor) { w.Teleport(a, w.Over, x+40*TS, y+40*TS) }
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == w.Over {
			far(a)
		}
	}

	// a wave to a friend is waved back, and only counts once an hour
	hettie := w.ByName["Hettie Crumb"]
	place(hettie, 30)
	r := hettie.NPC.R(p.ID)
	r.Fam, r.Aff = 30, 10
	if w.Gesture(p, GWave) != 1 || r.Aff != 11 || hettie.BubbleT <= 0 {
		t.Fatalf("no wave back (aff %.1f)", r.Aff)
	}
	hettie.BubbleT = 0
	w.Gesture(p, GWave)
	if r.Aff != 11 {
		t.Fatal("waving all afternoon keeps warming her")
	}
	far(hettie)

	// elders like a bow
	aldo := w.ByName["Brother Aldo"]
	place(aldo, -30)
	before := aldo.NPC.R(p.ID).Respect
	w.Gesture(p, GBow)
	if aldo.NPC.R(p.ID).Respect <= before {
		t.Fatal("Brother Aldo doesn't appreciate a bow")
	}
	far(aldo)

	// a rude gesture is remembered
	tobin := w.ByName["Tobin Reed"]
	place(tobin, 30)
	aff := tobin.NPC.R(p.ID).Aff
	w.Gesture(p, GRude)
	if tobin.NPC.R(p.ID).Aff >= aff || tobin.NPC.RecallAbout(p.ID, MemInsult) == nil {
		t.Fatal("a rude gesture is shrugged off")
	}
	far(tobin)

	// a wink goes to the nearest grown-up, never a child
	bea, lark := w.ByName["Bea Ironvale"], w.ByName["Lark"]
	place(bea, 16)
	place(lark, 40)
	lark.NPC.Spouse = 0
	lr := lark.NPC.R(p.ID)
	lr.Attract = 30
	bear := bea.NPC.R(p.ID)
	bf, ba := bear.Aff, bear.Attract
	w.Gesture(p, GWink)
	if lr.Attract <= 30 {
		t.Fatal("the wink didn't land with someone sweet on you")
	}
	if bear.Aff != bf || bear.Attract != ba || bea.BubbleT > 0 {
		t.Fatal("a wink reached a child")
	}
	far(bea)
	far(lark)

	// at a funeral, laughter goes down very badly
	nan := w.ByName["Nanette Fairweather"]
	place(hettie, 30)
	hettie.NPC.GestureT = 0
	c := &Ceremony{Kind: "funeral", Day: w.dayIndex(), Hour: 10.5, Who: []int{nan.ID}, Names: "Nobody in particular"}
	w.Ceremonies = append(w.Ceremonies, c)
	gx, gy := w.graveOf(c)
	w.Teleport(p, w.Over, gx, gy)
	w.Teleport(hettie, w.Over, gx+24, gy)
	hettie.BubbleT = 0
	aff = r.Aff
	if !w.moodAt(p).funeral {
		t.Fatal("the funeral wasn't noticed")
	}
	w.Gesture(p, GLaugh)
	if r.Aff > aff-9 {
		t.Fatalf("laughing at a funeral cost only %.1f", aff-r.Aff)
	}

	// dancing at the Kettle of an evening is fun for everyone
	w.Ceremonies = nil
	w.Clock = 20 * 60
	tav := w.BuildingByKind(BTavern)
	cx, cy := tav.Center()
	w.Teleport(p, tav.Map, cx, cy)
	w.Teleport(hettie, tav.Map, cx+20, cy)
	hettie.NPC.GestureT = 0
	hettie.BubbleT = 0
	hettie.NPC.Needs[NFun] = 20
	if !w.moodAt(p).festive {
		t.Fatal("an evening at the Kettle isn't festive")
	}
	w.Gesture(p, GDance)
	if hettie.NPC.Needs[NFun] <= 20 {
		t.Fatal("dancing at the Kettle did nothing")
	}
}
