package game

import "testing"

func TestSnowDays(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	for w.Season() != 3 {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 13*60
	x, y := tileCenter(60, 44)
	w.Teleport(p, w.Over, x, y)
	if !w.snowy(p) {
		t.Fatal("no snow underfoot in winter")
	}
	fly := func() {
		for i := 0; i < 120 && len(w.Snowballs) > 0; i++ {
			w.updateSnowballs(tick)
		}
	}
	place := func(a *Actor) {
		a.Sleeping, a.KO, a.Seat = false, false, nil
		w.Teleport(a, w.Over, x+60, y)
		a.BubbleT = 0
		a.NPC.GestureT = 0
	}
	away := func(a *Actor) { w.Teleport(a, w.Over, x+40*TS, y+40*TS) }

	// a child loves it and throws one back
	bea := w.ByName["Bea Ironvale"]
	place(bea)
	aff := bea.NPC.R(p.ID).Aff
	p.Dir = DirRight
	w.ThrowSnowball(p, nil)
	for i := 0; i < 120 && len(w.Snowballs) > 0 && w.Snowballs[0].From == p; i++ {
		w.updateSnowballs(tick)
	}
	if bea.NPC.R(p.ID).Aff <= aff {
		t.Fatal("Bea didn't enjoy the snowball")
	}
	back := false
	for _, s := range w.Snowballs {
		back = back || s.From == bea
	}
	if !back {
		t.Fatal("Bea didn't throw one back")
	}
	fly()
	away(bea)

	// a grumpy grown-up minds
	oswin := w.ByName["Oswin Pell"]
	place(oswin)
	oswin.NPC.Emo.Happy, oswin.NPC.Tipsy = 0, 0
	aff = oswin.NPC.R(p.ID).Aff
	w.ThrowSnowball(p, oswin)
	fly()
	if oswin.NPC.R(p.ID).Aff >= aff {
		t.Fatal("Oswin didn't mind a snowball down his collar")
	}
	away(oswin)

	// children build snowmen, three at most, and the thaw takes them
	for i := 0; i < 6; i++ {
		bx, by := tileCenter(52+i*3, 47)
		w.Teleport(bea, w.Over, bx, by)
		w.buildSnowman(bea)
	}
	count := func() int {
		n := 0
		for _, o := range g.W.Over.Objects {
			if o.Kind == OSnowman && !o.Hidden {
				n++
			}
		}
		return n
	}
	if count() != 3 {
		t.Fatalf("%d snowmen", count())
	}
	// they're still there after loading
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if count() != 3 {
		t.Fatalf("%d snowmen after loading", count())
	}
	gm := &GestureMenu{}
	gm.Update(g)
	if gm.l.items[len(gm.l.items)-1] != "Throw a snowball" {
		t.Fatal("no snowball on the gesture menu in winter")
	}
	for w.Season() == 3 {
		w.Clock += 1440
	}
	w.snowDay()
	if count() != 0 {
		t.Fatal("the snowmen survived the thaw")
	}
}
