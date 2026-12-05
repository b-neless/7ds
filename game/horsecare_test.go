package game

import (
	"strings"
	"testing"
)

func TestHorseCare(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Coins = horsePrice
	w.BuyHorse(w.ByName["Gil Barrow"])
	h := w.myHorse()
	hs := h.Horse
	if hs.Bond <= 0 || w.hungryDays(hs) != 0 {
		t.Fatal("a new horse should come fed and a little used to you")
	}
	slow := w.horseSpeed(hs)

	// a treat and a brushing, once a day each, build trust
	p.Inv.Add(IApple, 3)
	apples := p.Inv.Count(IApple)
	b := hs.Bond
	if msg := w.FeedHorse(p, h); !strings.Contains(msg, "apple") || hs.Bond <= b || p.Inv.Count(IApple) != apples-1 {
		t.Fatalf("feeding: %q (bond %.0f)", msg, hs.Bond)
	}
	b = hs.Bond
	w.FeedHorse(p, h)
	if hs.Bond != b {
		t.Fatal("a second apple the same day still builds trust")
	}
	w.BrushHorse(p, h)
	if hs.Bond <= b {
		t.Fatal("brushing didn't help")
	}
	b = hs.Bond
	w.BrushHorse(p, h)
	if hs.Bond != b {
		t.Fatal("brushing twice a day counts twice")
	}
	// riding builds it too, and a trusting horse runs faster
	w.rideBond(h, 600)
	if hs.Bond <= b || w.horseSpeed(hs) <= slow {
		t.Fatal("trust doesn't make her faster")
	}

	// she grazes on grass in the warm seasons
	gx, gy := -1, -1
	for y := 30; y < w.Over.H-5 && gx < 0; y++ {
		for x := 30; x < w.Over.W-5; x++ {
			if w.Over.At(x, y) == TGrass && w.Over.Walkable(x, y) && w.Over.BldAt(x, y) < 0 {
				gx, gy = x, y
				break
			}
		}
	}
	h.Map = w.Over
	h.X, h.Y = tileCenter(gx, gy)
	hs.FedDay = w.today1() - 2
	w.horsesDay()
	if w.hungryDays(hs) != 0 {
		t.Fatal("a horse on grass in spring should graze")
	}

	// neglected for days, kept on the cobbles, she won't carry you
	cx, cy := tileCenter(64, 43)
	h.X, h.Y = cx, cy
	hs.Bond = 30
	hs.FedDay = w.today1() - 5
	w.Teleport(p, w.Over, cx-20, cy)
	if msg := w.Mount(p, h); msg == "" || p.Riding == h {
		t.Fatal("a starving horse let you up")
	}
	if w.horseSpeed(hs) >= 0.85 {
		t.Fatal("hunger doesn't slow her")
	}
	w.horsesDay()
	if hs.Bond >= 30 {
		t.Fatal("neglect costs nothing")
	}
	w.FeedHorse(p, h)
	if msg := w.Mount(p, h); msg != "" {
		t.Fatalf("fed, she still refuses: %q", msg)
	}
	w.Dismount(p)

	// the menu offers what she needs
	hm := &HorseMenu{Horse: h}
	hm.Update(g)
	feedAt := -1
	for i, it := range hm.l.items {
		if strings.HasPrefix(it, "Feed her") {
			feedAt = i
		}
	}
	if hm.l.items[0] != "Ride" || feedAt < 0 || hm.l.items[len(hm.l.items)-1] != "Done" {
		t.Fatalf("horse menu: %v", hm.l.items)
	}

	// and it all survives a save
	bond := hs.Bond
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	h2 := g.W.myHorse()
	if h2 == nil || h2.Horse.Bond != bond || h2.Horse.FedDay != g.W.today1() {
		t.Fatal("the horse's care wasn't saved")
	}
}
